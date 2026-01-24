package processor

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sync"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// Inhibitor handles alert inhibition based on rules
// When a source alert is firing, it can inhibit target alerts
type Inhibitor struct {
	rules       []types.InhibitRule
	activeAlerts map[string]types.Alert // fingerprint -> alert
	mutex       sync.RWMutex
	logger      *zap.Logger
}

// NewInhibitor creates a new inhibitor
func NewInhibitor(rules []types.InhibitRule, logger *zap.Logger) *Inhibitor {
	return &Inhibitor{
		rules:       rules,
		activeAlerts: make(map[string]types.Alert),
		logger:      logger,
	}
}

// RegisterAlert registers an active alert for inhibition checking
func (i *Inhibitor) RegisterAlert(alert types.Alert, fingerprint string) {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	i.activeAlerts[fingerprint] = alert
}

// UnregisterAlert removes an alert from active alerts
func (i *Inhibitor) UnregisterAlert(fingerprint string) {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	delete(i.activeAlerts, fingerprint)
}

// ShouldInhibit checks if an alert should be inhibited by another active alert
func (i *Inhibitor) ShouldInhibit(alert types.Alert) (bool, string) {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	for _, rule := range i.rules {
		// Find active source alerts that match
		for fingerprint, sourceAlert := range i.activeAlerts {
			if sourceAlert.Status != "firing" {
				continue
			}

			// Check if source matches
			if !i.matchesMatchers(sourceAlert, rule.SourceMatchers) {
				continue
			}

			// Check if target (current alert) matches
			if !i.matchesMatchers(alert, rule.TargetMatchers) {
				continue
			}

			// Check equal labels
			if !i.equalLabels(sourceAlert, alert, rule.Equal) {
				continue
			}

			i.logger.Info("alert inhibited",
				zap.String("target_alert", alert.Labels["alertname"]),
				zap.String("source_alert", sourceAlert.Labels["alertname"]),
				zap.String("source_fingerprint", fingerprint))

			return true, sourceAlert.Labels["alertname"]
		}
	}

	return false, ""
}

// matchesMatchers checks if an alert matches a list of matchers
func (i *Inhibitor) matchesMatchers(alert types.Alert, matchers []types.Matcher) bool {
	for _, matcher := range matchers {
		if !i.matchLabel(matcher, alert.Labels) {
			return false
		}
	}
	return true
}

// matchLabel checks if a matcher matches alert labels
func (i *Inhibitor) matchLabel(matcher types.Matcher, labels map[string]string) bool {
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
			i.logger.Error("invalid regex pattern", zap.String("pattern", matcher.Value), zap.Error(err))
			return false
		}
		return re.MatchString(value)
	case "!~":
		re, err := regexp.Compile(matcher.Value)
		if err != nil {
			i.logger.Error("invalid regex pattern", zap.String("pattern", matcher.Value), zap.Error(err))
			return false
		}
		return !re.MatchString(value)
	default:
		return false
	}
}

// equalLabels checks if specified labels are equal between two alerts
func (i *Inhibitor) equalLabels(alert1, alert2 types.Alert, equalLabels []string) bool {
	for _, label := range equalLabels {
		val1, ok1 := alert1.Labels[label]
		val2, ok2 := alert2.Labels[label]

		// Both must exist and be equal
		if !ok1 || !ok2 || val1 != val2 {
			return false
		}
	}
	return true
}

// UpdateRules updates inhibit rules dynamically
func (i *Inhibitor) UpdateRules(rules []types.InhibitRule) {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	i.rules = rules
	i.logger.Info("inhibit rules updated", zap.Int("count", len(rules)))
}

// GetStats returns inhibitor statistics
func (i *Inhibitor) GetStats() map[string]interface{} {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	return map[string]interface{}{
		"inhibit_rules": len(i.rules),
		"active_alerts": len(i.activeAlerts),
	}
}

// GetRules returns all inhibit rules
func (i *Inhibitor) GetRules() []types.InhibitRule {
	i.mutex.RLock()
	defer i.mutex.RUnlock()
	return i.rules
}

// AddRule adds a new inhibit rule dynamically
func (i *Inhibitor) AddRule(rule types.InhibitRule) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	// Check if rule already exists
	ruleID := i.generateRuleID(rule)
	for _, r := range i.rules {
		if i.generateRuleID(r) == ruleID {
			return fmt.Errorf("inhibit rule already exists")
		}
	}

	i.rules = append(i.rules, rule)
	i.logger.Info("inhibit rule added dynamically",
		zap.Int("source_matchers", len(rule.SourceMatchers)),
		zap.Int("target_matchers", len(rule.TargetMatchers)))
	return nil
}

// RemoveRule removes an inhibit rule dynamically
func (i *Inhibitor) RemoveRule(id string) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	for index, rule := range i.rules {
		if i.generateRuleID(rule) == id {
			i.rules = append(i.rules[:index], i.rules[index+1:]...)
			i.logger.Info("inhibit rule removed dynamically", zap.String("id", id))
			return nil
		}
	}

	return fmt.Errorf("inhibit rule with id '%s' not found", id)
}

// generateRuleID generates a unique ID for an inhibit rule
func (i *Inhibitor) generateRuleID(rule types.InhibitRule) string {
	// Create a deterministic ID based on rule content
	sourceKey := ""
	for _, m := range rule.SourceMatchers {
		sourceKey += m.Key + m.Operator + m.Value + ";"
	}
	targetKey := ""
	for _, m := range rule.TargetMatchers {
		targetKey += m.Key + m.Operator + m.Value + ";"
	}
	equalKey := ""
	for _, e := range rule.Equal {
		equalKey += e + ","
	}

	// Hash combined string for a consistent ID
	h := sha256.New()
	h.Write([]byte(sourceKey + "|" + targetKey + "|" + equalKey))
	hash := h.Sum(nil)
	return hex.EncodeToString(hash[:8]) // Use first 8 bytes for shorter ID
}
