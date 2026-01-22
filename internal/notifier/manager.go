package notifier

import (
	"fmt"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// Manager manages multiple notification channels
type Manager struct {
	notifiers      map[string]Notifier
	templateEngine *TemplateEngine
	logger         *zap.Logger
}

// NewManager creates a new notification manager
func NewManager(templates []types.Template, logger *zap.Logger) (*Manager, error) {
	templateEngine, err := NewTemplateEngine(templates)
	if err != nil {
		return nil, fmt.Errorf("failed to create template engine: %w", err)
	}

	manager := &Manager{
		notifiers:      make(map[string]Notifier),
		templateEngine: templateEngine,
		logger:         logger,
	}

	// Register all notifiers
	manager.notifiers["feishu"] = NewFeishuNotifier(templateEngine, logger)
	manager.notifiers["wecom"] = NewWeChatWorkNotifier(templateEngine, logger)
	manager.notifiers["dingtalk"] = NewDingTalkNotifier(templateEngine, logger)

	return manager, nil
}

// Send sends an alert using the appropriate notifier
func (m *Manager) Send(alert types.Alert, receiver types.Receiver, tmpl types.Template) error {
	notifier, ok := m.notifiers[receiver.Type]
	if !ok {
		return fmt.Errorf("unknown notifier type: %s", receiver.Type)
	}

	return notifier.Send(alert, receiver, tmpl)
}

// GetNotifier returns a notifier by type
func (m *Manager) GetNotifier(notifierType string) (Notifier, error) {
	notifier, ok := m.notifiers[notifierType]
	if !ok {
		return nil, fmt.Errorf("unknown notifier type: %s", notifierType)
	}
	return notifier, nil
}
