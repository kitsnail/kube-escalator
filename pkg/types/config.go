package types

import "time"

// Config represents the application configuration
type Config struct {
	Server       ServerConfig    `yaml:"server"`
	Log          LogConfig       `yaml:"log"`
	Routes       []Route         `yaml:"routes"`
	Receivers    []Receiver      `yaml:"receivers"`
	Templates    []Template      `yaml:"templates"`
	Silences     []SilenceRule   `yaml:"silences"`      // Phase 3
	InhibitRules []InhibitRule   `yaml:"inhibit_rules"` // Phase 3
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

// LogConfig represents logging configuration
type LogConfig struct {
	Level  string `yaml:"level"`  // debug, info, warn, error
	Format string `yaml:"format"` // json, console
}

// Route represents a routing rule
type Route struct {
	Name        string       `yaml:"name"`
	Matchers    []Matcher    `yaml:"matchers"`
	Receiver    string       `yaml:"receiver"` // Name of the receiver
	Escalations []Escalation `yaml:"escalations"` // Phase 3: Escalation levels
}

// Matcher represents a label matcher
type Matcher struct {
	Key      string `yaml:"key"`
	Operator string `yaml:"operator"` // =, !=, =~, !~
	Value    string `yaml:"value"`
}

// Receiver represents a notification receiver
type Receiver struct {
	Name       string   `yaml:"name"`
	Type       string   `yaml:"type"`        // feishu, wecom, dingtalk
	WebhookURL string   `yaml:"webhook_url"` // Can contain env var like ${VAR}
	Secret     string   `yaml:"secret"`      // DingTalk sign secret (optional)
	Template   string   `yaml:"template"`    // Template name
	AtAll      bool     `yaml:"at_all"`
	AtUsers    []string `yaml:"at_users"`
}

// Template represents a message template
type Template struct {
	Name    string `yaml:"name"`
	Content string `yaml:"content"` // Go template content
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 30 * time.Second
	}
	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 30 * time.Second
	}
	if c.Log.Level == "" {
		c.Log.Level = "info"
	}
	if c.Log.Format == "" {
		c.Log.Format = "json"
	}
	return nil
}

// SilenceRule represents a silence rule
type SilenceRule struct {
	Name      string    `yaml:"name"`
	Matchers  []Matcher `yaml:"matchers"`
	StartTime time.Time `yaml:"start_time"`
	EndTime   time.Time `yaml:"end_time"`
	Comment   string    `yaml:"comment"`
	CreatedBy string    `yaml:"created_by"`
}

// IsActive checks if a silence rule is currently active
func (s *SilenceRule) IsActive(now time.Time) bool {
	return now.After(s.StartTime) && now.Before(s.EndTime)
}

// InhibitRule represents an inhibition rule
type InhibitRule struct {
	SourceMatchers []Matcher `yaml:"source_matchers"`
	TargetMatchers []Matcher `yaml:"target_matchers"`
	Equal          []string  `yaml:"equal"` // Labels that must be equal
}

// Escalation represents an escalation level
type Escalation struct {
	Level    int           `yaml:"level"`
	After    time.Duration `yaml:"after"`
	Receiver string        `yaml:"receiver"`
}
