package processor

import (
	"fmt"
	"regexp"
	"sync"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// Silencer handles alert silencing based on rules
type Silencer struct {
	rules  []types.SilenceRule
	mutex  sync.RWMutex
	logger *zap.Logger
}

// NewSilencer creates a new silencer
func NewSilencer(rules []types.SilenceRule, logger *zap.Logger) *Silencer {
	return &Silencer{
		rules:  rules,
		logger: logger,
	}
}

// ShouldSilence checks if an alert should be silenced
func (s *Silencer) ShouldSilence(alert types.Alert) (bool, string) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	now := time.Now()

	for _, rule := range s.rules {
		// Check if rule is active
		if !rule.IsActive(now) {
			continue
		}

		// Check if alert matches rule
		if s.matchesRule(alert, rule) {
			s.logger.Info("alert silenced",
				zap.String("alertname", alert.Labels["alertname"]),
				zap.String("silence_name", rule.Name),
				zap.String("reason", rule.Comment))
			return true, rule.Comment
		}
	}

	return false, ""
}

// matchesRule checks if an alert matches a silence rule
func (s *Silencer) matchesRule(alert types.Alert, rule types.SilenceRule) bool {
	for _, matcher := range rule.Matchers {
		if !s.matchLabel(matcher, alert.Labels) {
			return false
		}
	}
	return true
}

// matchLabel checks if a matcher matches alert labels
func (s *Silencer) matchLabel(matcher types.Matcher, labels map[string]string) bool {
	value, ok := labels[matcher.Key]
	if !ok {
		return false
	}

	switch matcher.Operator {
	case "=":
		return value == matcher.Value
	case "!=":
		return value != matcher.Value
	case "=~":
		re, err := regexp.Compile(matcher.Value)
		if err != nil {
			s.logger.Error("invalid regex pattern", zap.String("pattern", matcher.Value), zap.Error(err))
			return false
		}
		return re.MatchString(value)
	case "!~":
		re, err := regexp.Compile(matcher.Value)
		if err != nil {
			s.logger.Error("invalid regex pattern", zap.String("pattern", matcher.Value), zap.Error(err))
			return false
		}
		return !re.MatchString(value)
	default:
		return false
	}
}

// UpdateRules updates silence rules dynamically
func (s *Silencer) UpdateRules(rules []types.SilenceRule) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.rules = rules
	s.logger.Info("silence rules updated", zap.Int("count", len(rules)))
}

// GetActiveRules returns currently active silence rules
func (s *Silencer) GetActiveRules() []types.SilenceRule {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	now := time.Now()
	active := make([]types.SilenceRule, 0)

	for _, rule := range s.rules {
		if rule.IsActive(now) {
			active = append(active, rule)
		}
	}

	return active
}

// GetStats returns silencer statistics
func (s *Silencer) GetStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	now := time.Now()
	activeCount := 0
	for _, rule := range s.rules {
		if rule.IsActive(now) {
			activeCount++
		}
	}

	return map[string]interface{}{
		"total_rules":  len(s.rules),
		"active_rules": activeCount,
	}
}

// GetRules returns all silence rules
func (s *Silencer) GetRules() []types.SilenceRule {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.rules
}

// AddRule adds a new silence rule dynamically
func (s *Silencer) AddRule(rule types.SilenceRule) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Check if rule already exists
	for _, r := range s.rules {
		if r.Name == rule.Name {
			return fmt.Errorf("silence rule with name '%s' already exists", rule.Name)
		}
	}

	s.rules = append(s.rules, rule)
	s.logger.Info("silence rule added dynamically",
		zap.String("name", rule.Name),
		zap.String("created_by", rule.CreatedBy))
	return nil
}

// RemoveRule removes a silence rule dynamically
func (s *Silencer) RemoveRule(name string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, r := range s.rules {
		if r.Name == name {
			s.rules = append(s.rules[:i], s.rules[i+1:]...)
			s.logger.Info("silence rule removed dynamically",
				zap.String("name", name))
			return nil
		}
	}

	return fmt.Errorf("silence rule with name '%s' not found", name)
}

