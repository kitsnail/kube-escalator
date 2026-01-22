package notifier

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/kitsnail/kube-escalator/internal/metrics"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// DingTalkNotifier implements DingTalk notifications
type DingTalkNotifier struct {
	logger         *zap.Logger
	templateEngine *TemplateEngine
	httpClient     *http.Client
}

// NewDingTalkNotifier creates a new DingTalk notifier
func NewDingTalkNotifier(templateEngine *TemplateEngine, logger *zap.Logger) *DingTalkNotifier {
	return &DingTalkNotifier{
		logger:         logger,
		templateEngine: templateEngine,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Name returns the notifier name
func (d *DingTalkNotifier) Name() string {
	return "dingtalk"
}

// Send sends an alert to DingTalk
func (d *DingTalkNotifier) Send(alert types.Alert, receiver types.Receiver, tmpl types.Template) error {
	// Render message using template
	content, err := d.templateEngine.Render(tmpl.Name, alert)
	if err != nil {
		d.logger.Error("failed to render template",
			zap.String("template", tmpl.Name),
			zap.Error(err))
		metrics.AlertsSentTotal.WithLabelValues("dingtalk", "failed").Inc()
		return err
	}

	// Build DingTalk message
	message := d.buildMessage(content, receiver)

	// Build webhook URL with signature (if secret is provided)
	webhookURL := receiver.WebhookURL
	if receiver.Secret != "" {
		webhookURL, err = d.signURL(receiver.WebhookURL, receiver.Secret)
		if err != nil {
			metrics.AlertsSentTotal.WithLabelValues("dingtalk", "failed").Inc()
			return fmt.Errorf("failed to sign URL: %w", err)
		}
	}

	// Send HTTP request
	payload, err := json.Marshal(message)
	if err != nil {
		metrics.AlertsSentTotal.WithLabelValues("dingtalk", "failed").Inc()
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequest("POST", webhookURL, bytes.NewBuffer(payload))
	if err != nil {
		metrics.AlertsSentTotal.WithLabelValues("dingtalk", "failed").Inc()
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := d.httpClient.Do(req)
	if err != nil {
		d.logger.Error("failed to send dingtalk notification",
			zap.String("receiver", receiver.Name),
			zap.Error(err))
		metrics.AlertsSentTotal.WithLabelValues("dingtalk", "failed").Inc()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		d.logger.Error("dingtalk API returned error",
			zap.String("receiver", receiver.Name),
			zap.Int("status_code", resp.StatusCode))
		metrics.AlertsSentTotal.WithLabelValues("dingtalk", "failed").Inc()
		return fmt.Errorf("dingtalk API error: status %d", resp.StatusCode)
	}

	d.logger.Info("alert sent to dingtalk",
		zap.String("receiver", receiver.Name),
		zap.String("alertname", alert.Labels["alertname"]))
	metrics.AlertsSentTotal.WithLabelValues("dingtalk", "success").Inc()

	return nil
}

// buildMessage builds a DingTalk message payload
func (d *DingTalkNotifier) buildMessage(content string, receiver types.Receiver) map[string]interface{} {
	message := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]interface{}{
			"title": "告警通知",
			"text":  content,
		},
	}

	// Add @ mentions if configured
	at := make(map[string]interface{})
	if receiver.AtAll {
		at["isAtAll"] = true
	}
	if len(receiver.AtUsers) > 0 {
		at["atMobiles"] = receiver.AtUsers
	}
	if len(at) > 0 {
		message["at"] = at
	}

	return message
}

// signURL signs the webhook URL with timestamp and secret for DingTalk security
func (d *DingTalkNotifier) signURL(webhookURL, secret string) (string, error) {
	timestamp := time.Now().UnixMilli()
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	signedURL := fmt.Sprintf("%s&timestamp=%s&sign=%s",
		webhookURL,
		strconv.FormatInt(timestamp, 10),
		url.QueryEscape(signature))

	return signedURL, nil
}
