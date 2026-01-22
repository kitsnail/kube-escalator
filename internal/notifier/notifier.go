package notifier

import (
	"bytes"
	"html/template"

	"github.com/kitsnail/kube-escalator/pkg/types"
)

// Notifier defines the interface for all notification channels
type Notifier interface {
	Send(alert types.Alert, receiver types.Receiver, tmpl types.Template) error
	Name() string
}

// TemplateEngine handles message template rendering
type TemplateEngine struct {
	templates map[string]*template.Template
}

// NewTemplateEngine creates a new template engine
func NewTemplateEngine(templates []types.Template) (*TemplateEngine, error) {
	engine := &TemplateEngine{
		templates: make(map[string]*template.Template),
	}

	for _, tmpl := range templates {
		t, err := template.New(tmpl.Name).Parse(tmpl.Content)
		if err != nil {
			return nil, err
		}
		engine.templates[tmpl.Name] = t
	}

	return engine, nil
}

// Render renders a template with alert data
func (e *TemplateEngine) Render(templateName string, alert types.Alert) (string, error) {
	tmpl, ok := e.templates[templateName]
	if !ok {
		// Return a default message if template not found
		return defaultMessage(alert), nil
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, alert); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// defaultMessage creates a default alert message
func defaultMessage(alert types.Alert) string {
	return alert.Annotations["summary"]
}
