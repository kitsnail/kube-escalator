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

// WeChatWorkNotifier implements WeChat Work (WeCom) notifications
type WeChatWorkNotifier struct {
	logger         *zap.Logger
	templateEngine *TemplateEngine
	httpClient     *http.Client
}

// NewWeChatWorkNotifier creates a new WeChat Work notifier
func NewWeChatWorkNotifier(templateEngine *TemplateEngine, logger *zap.Logger) *WeChatWorkNotifier {
	return &WeChatWorkNotifier{
		logger:         logger,
		templateEngine: templateEngine,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Name returns the notifier name
func (w *WeChatWorkNotifier) Name() string {
	return "wecom"
}

// Send sends an alert to WeChat Work
func (w *WeChatWorkNotifier) Send(alert types.Alert, receiver types.Receiver, tmpl types.Template) error {
	// Render message using template
	content, err := w.templateEngine.Render(tmpl.Name, alert)
	if err != nil {
		w.logger.Error("failed to render template",
			zap.String("template", tmpl.Name),
			zap.Error(err))
		metrics.AlertsSentTotal.WithLabelValues("wecom", "failed").Inc()
		return err
	}

	// Build WeChat Work message
	message := w.buildMessage(content, receiver)

	// Send HTTP request
	payload, err := json.Marshal(message)
	if err != nil {
		metrics.AlertsSentTotal.WithLabelValues("wecom", "failed").Inc()
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequest("POST", receiver.WebhookURL, bytes.NewBuffer(payload))
	if err != nil {
		metrics.AlertsSentTotal.WithLabelValues("wecom", "failed").Inc()
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := w.httpClient.Do(req)
	if err != nil {
		w.logger.Error("failed to send wecom notification",
			zap.String("receiver", receiver.Name),
			zap.Error(err))
		metrics.AlertsSentTotal.WithLabelValues("wecom", "failed").Inc()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		w.logger.Error("wecom API returned error",
			zap.String("receiver", receiver.Name),
			zap.Int("status_code", resp.StatusCode))
		metrics.AlertsSentTotal.WithLabelValues("wecom", "failed").Inc()
		return fmt.Errorf("wecom API error: status %d", resp.StatusCode)
	}

	w.logger.Info("alert sent to wecom",
		zap.String("receiver", receiver.Name),
		zap.String("alertname", alert.Labels["alertname"]))
	metrics.AlertsSentTotal.WithLabelValues("wecom", "success").Inc()

	return nil
}

// buildMessage builds a WeChat Work message payload
func (w *WeChatWorkNotifier) buildMessage(content string, receiver types.Receiver) map[string]interface{} {
	message := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]interface{}{
			"content": content,
		},
	}

	// Add @ mentions if configured
	if len(receiver.AtUsers) > 0 {
		mentionedList := receiver.AtUsers
		if receiver.AtAll {
			mentionedList = append(mentionedList, "@all")
		}
		message["markdown"].(map[string]interface{})["mentioned_list"] = mentionedList
	} else if receiver.AtAll {
		message["markdown"].(map[string]interface{})["mentioned_list"] = []string{"@all"}
	}

	return message
}
