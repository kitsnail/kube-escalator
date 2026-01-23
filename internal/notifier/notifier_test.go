package notifier

import (
	"testing"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

func TestTemplateEngine_Render(t *testing.T) {
	templates := []types.Template{
		{
			Name: "test-template",
			Content: `Alert: {{ .Labels.alertname }}
Severity: {{ .Labels.severity }}
Time: {{ .StartsAt.Format "2006-01-02" }}`,
		},
		{
			Name:    "simple",
			Content: `{{ .Labels.alertname }}`,
		},
	}

	engine, err := NewTemplateEngine(templates)
	if err != nil {
		t.Fatalf("Failed to create template engine: %v", err)
	}

	alert := types.Alert{
		Labels: map[string]string{
			"alertname": "HighCPU",
			"severity":  "critical",
		},
		StartsAt: time.Date(2024, 1, 22, 10, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name         string
		templateName string
		alert        types.Alert
		wantContains string
		wantErr      bool
	}{
		{
			name:         "render basic template",
			templateName: "test-template",
			alert:        alert,
			wantContains: "Alert: HighCPU",
			wantErr:      false,
		},
		{
			name:         "render simple template",
			templateName: "simple",
			alert:        alert,
			wantContains: "HighCPU",
			wantErr:      false,
		},
		{
			name:         "non-existent template returns default",
			templateName: "nonexistent",
			alert:        alert,
			wantContains: "",
			wantErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := engine.Render(tt.templateName, tt.alert)

			if tt.wantErr && err == nil {
				t.Error("Expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if tt.templateName != "nonexistent" && len(result) == 0 {
				t.Error("Expected non-empty result")
			}
		})
	}
}

func TestNewTemplateEngine_InvalidTemplate(t *testing.T) {
	templates := []types.Template{
		{
			Name:    "invalid",
			Content: `{{ .Labels.alertname `, // Unclosed template
		},
	}

	_, err := NewTemplateEngine(templates)
	if err == nil {
		t.Error("Expected error for invalid template, got nil")
	}
}

func TestNotifierManager(t *testing.T) {
	templates := []types.Template{
		{
			Name:    "test",
			Content: "{{ .Labels.alertname }}",
		},
	}

	logger := zap.NewNop()
	manager, err := NewManager(templates, logger)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	tests := []struct {
		name         string
		notifierType string
		wantErr      bool
	}{
		{
			name:         "get feishu notifier",
			notifierType: "feishu",
			wantErr:      false,
		},
		{
			name:         "get wecom notifier",
			notifierType: "wecom",
			wantErr:      false,
		},
		{
			name:         "get dingtalk notifier",
			notifierType: "dingtalk",
			wantErr:      false,
		},
		{
			name:         "unknown notifier type",
			notifierType: "unknown",
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notifier, err := manager.GetNotifier(tt.notifierType)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if notifier == nil {
				t.Error("Expected non-nil notifier")
			}
		})
	}
}
