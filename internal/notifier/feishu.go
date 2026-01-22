package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/kitsnail/kube-escalator/internal/metrics"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// FeishuNotifier implements Feishu (Lark) notifications
type FeishuNotifier struct {
	logger         *zap.Logger
	templateEngine *TemplateEngine
	httpClient     *http.Client
}

// NewFeishuNotifier creates a new Feishu notifier
func NewFeishuNotifier(templateEngine *TemplateEngine, logger *zap.Logger) *FeishuNotifier {
	return &FeishuNotifier{
		logger:         logger,
		templateEngine: templateEngine,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Name returns the notifier name
func (f *FeishuNotifier) Name() string {
	return "feishu"
}

// Send sends an alert to Feishu
func (f *FeishuNotifier) Send(alert types.Alert, receiver types.Receiver, tmpl types.Template) error {
	// Render message using template
	content, err := f.templateEngine.Render(tmpl.Name, alert)
	if err != nil {
		f.logger.Error("failed to render template",
			zap.String("template", tmpl.Name),
			zap.Error(err))
		metrics.AlertsSentTotal.WithLabelValues("feishu", "failed").Inc()
		return err
	}

	// Build Feishu message
	message := f.buildMessage(content, receiver)

	// Send HTTP request
	payload, err := json.Marshal(message)
	if err != nil {
		metrics.AlertsSentTotal.WithLabelValues("feishu", "failed").Inc()
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequest("POST", receiver.WebhookURL, bytes.NewBuffer(payload))
	if err != nil {
		metrics.AlertsSentTotal.WithLabelValues("feishu", "failed").Inc()
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := f.httpClient.Do(req)
	if err != nil {
		f.logger.Error("failed to send feishu notification",
			zap.String("receiver", receiver.Name),
			zap.Error(err))
		metrics.AlertsSentTotal.WithLabelValues("feishu", "failed").Inc()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		f.logger.Error("feishu API returned error",
			zap.String("receiver", receiver.Name),
			zap.Int("status_code", resp.StatusCode))
		metrics.AlertsSentTotal.WithLabelValues("feishu", "failed").Inc()
		return fmt.Errorf("feishu API error: status %d", resp.StatusCode)
	}

	f.logger.Info("alert sent to feishu",
		zap.String("receiver", receiver.Name),
		zap.String("alertname", alert.Labels["alertname"]))
	metrics.AlertsSentTotal.WithLabelValues("feishu", "success").Inc()

	return nil
}

// buildMessage builds a Feishu message payload
func (f *FeishuNotifier) buildMessage(content string, receiver types.Receiver) map[string]interface{} {
	message := map[string]interface{}{
		"msg_type": "text",
		"content": map[string]interface{}{
			"text": content,
		},
	}

	// Add @ mentions if configured
	if receiver.AtAll {
		message["content"].(map[string]interface{})["text"] = content + "\n<at user_id=\"all\">所有人</at>"
	} else if len(receiver.AtUsers) > 0 {
		mentions := ""
		for _, userID := range receiver.AtUsers {
			mentions += fmt.Sprintf("<at user_id=\"%s\"></at>", userID)
		}
		message["content"].(map[string]interface{})["text"] = content + "\n" + mentions
	}

	return message
}
