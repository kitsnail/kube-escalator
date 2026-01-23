package config

import (
	"os"
	"testing"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
)

func TestLoader_Load(t *testing.T) {
	// Create a temporary config file
	content := `
server:
  port: 9090
  read_timeout: 60s
  write_timeout: 60s

log:
  level: debug
  format: console

routes:
  - name: test-route
    matchers:
      - key: severity
        operator: "="
        value: critical
    receiver: test-receiver

receivers:
  - name: test-receiver
    type: feishu
    webhook_url: https://example.com/webhook
    template: test-template

templates:
  - name: test-template
    content: "Test alert: {{ .Labels.alertname }}"
`

	tmpfile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	loader := NewLoader(tmpfile.Name())
	config, err := loader.Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Verify server config
	if config.Server.Port != 9090 {
		t.Errorf("Expected port 9090, got %d", config.Server.Port)
	}

	if config.Server.ReadTimeout != 60*time.Second {
		t.Errorf("Expected read timeout 60s, got %v", config.Server.ReadTimeout)
	}

	// Verify log config
	if config.Log.Level != "debug" {
		t.Errorf("Expected log level debug, got %s", config.Log.Level)
	}

	// Verify routes
	if len(config.Routes) != 1 {
		t.Errorf("Expected 1 route, got %d", len(config.Routes))
	}

	if len(config.Routes) > 0 && config.Routes[0].Name != "test-route" {
		t.Errorf("Expected route name test-route, got %s", config.Routes[0].Name)
	}

	// Verify receivers
	if len(config.Receivers) != 1 {
		t.Errorf("Expected 1 receiver, got %d", len(config.Receivers))
	}

	// Verify templates
	if len(config.Templates) != 1 {
		t.Errorf("Expected 1 template, got %d", len(config.Templates))
	}
}

func TestExpandEnvVars(t *testing.T) {
	// Set test environment variables
	os.Setenv("TEST_WEBHOOK", "https://test.com/webhook")
	os.Setenv("TEST_TOKEN", "secret-token")
	defer os.Unsetenv("TEST_WEBHOOK")
	defer os.Unsetenv("TEST_TOKEN")

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "single env var",
			input:    "webhook_url: ${TEST_WEBHOOK}",
			expected: "webhook_url: https://test.com/webhook",
		},
		{
			name:     "multiple env vars",
			input:    "url: ${TEST_WEBHOOK} token: ${TEST_TOKEN}",
			expected: "url: https://test.com/webhook token: secret-token",
		},
		{
			name:     "non-existent env var",
			input:    "value: ${NONEXISTENT}",
			expected: "value: ${NONEXISTENT}",
		},
		{
			name:     "mixed content",
			input:    "prefix ${TEST_TOKEN} suffix",
			expected: "prefix secret-token suffix",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := expandEnvVars(tt.input)
			if result != tt.expected {
				t.Errorf("expandEnvVars() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name   string
		setup  func() *types.Config
		verify func(*testing.T, *types.Config)
	}{
		{
			name: "sets default port",
			setup: func() *types.Config {
				return &types.Config{}
			},
			verify: func(t *testing.T, c *types.Config) {
				if c.Server.Port != 8080 {
					t.Errorf("Expected default port 8080, got %d", c.Server.Port)
				}
			},
		},
		{
			name: "sets default timeouts",
			setup: func() *types.Config {
				return &types.Config{}
			},
			verify: func(t *testing.T, c *types.Config) {
				if c.Server.ReadTimeout != 30*time.Second {
					t.Errorf("Expected default read timeout 30s, got %v", c.Server.ReadTimeout)
				}
				if c.Server.WriteTimeout != 30*time.Second {
					t.Errorf("Expected default write timeout 30s, got %v", c.Server.WriteTimeout)
				}
			},
		},
		{
			name: "sets default log level",
			setup: func() *types.Config {
				return &types.Config{}
			},
			verify: func(t *testing.T, c *types.Config) {
				if c.Log.Level != "info" {
					t.Errorf("Expected default log level info, got %s", c.Log.Level)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := tt.setup()
			if err := config.Validate(); err != nil {
				t.Errorf("Validate() returned error: %v", err)
			}
			tt.verify(t, config)
		})
	}
}
