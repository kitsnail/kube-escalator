package processor

import (
	"testing"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

func TestSilencer_ShouldSilence(t *testing.T) {
	logger := zap.NewNop()

	now := time.Now()
	rules := []types.SilenceRule{
		{
			Name: "maintenance-silence",
			Matchers: []types.Matcher{
				{Key: "alertname", Operator: "=~", Value: "Disk.*"},
			},
			StartTime: now.Add(-1 * time.Hour),
			EndTime:   now.Add(1 * time.Hour),
			Comment:   "Maintenance window",
		},
		{
			Name: "expired-silence",
			Matchers: []types.Matcher{
				{Key: "alertname", Operator: "=", Value: "OldAlert"},
			},
			StartTime: now.Add(-2 * time.Hour),
			EndTime:   now.Add(-1 * time.Hour),
			Comment:   "Expired",
		},
	}

	silencer := NewSilencer(rules, logger)

	tests := []struct {
		name        string
		alert       types.Alert
		shouldSilence bool
	}{
		{
			name: "matching active silence",
			alert: types.Alert{
				Labels: map[string]string{
					"alertname": "DiskFull",
				},
			},
			shouldSilence: true,
		},
		{
			name: "no matching silence",
			alert: types.Alert{
				Labels: map[string]string{
					"alertname": "HighCPU",
				},
			},
			shouldSilence: false,
		},
		{
			name: "expired silence",
			alert: types.Alert{
				Labels: map[string]string{
					"alertname": "OldAlert",
				},
			},
			shouldSilence: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			silenced, _ := silencer.ShouldSilence(tt.alert)
			if silenced != tt.shouldSilence {
				t.Errorf("ShouldSilence() = %v, want %v", silenced, tt.shouldSilence)
			}
		})
	}
}

func TestSilencer_GetActiveRules(t *testing.T) {
	logger := zap.NewNop()

	now := time.Now()
	rules := []types.SilenceRule{
		{
			Name:      "active-rule",
			StartTime: now.Add(-1 * time.Hour),
			EndTime:   now.Add(1 * time.Hour),
		},
		{
			Name:      "expired-rule",
			StartTime: now.Add(-2 * time.Hour),
			EndTime:   now.Add(-1 * time.Hour),
		},
		{
			Name:      "future-rule",
			StartTime: now.Add(1 * time.Hour),
			EndTime:   now.Add(2 * time.Hour),
		},
	}

	silencer := NewSilencer(rules, logger)
	activeRules := silencer.GetActiveRules()

	if len(activeRules) != 1 {
		t.Errorf("Expected 1 active rule, got %d", len(activeRules))
	}

	if len(activeRules) > 0 && activeRules[0].Name != "active-rule" {
		t.Errorf("Expected active rule name 'active-rule', got '%s'", activeRules[0].Name)
	}
}

func TestInhibitor_ShouldInhibit(t *testing.T) {
	logger := zap.NewNop()

	rules := []types.InhibitRule{
		{
			SourceMatchers: []types.Matcher{
				{Key: "alertname", Operator: "=", Value: "NodeDown"},
			},
			TargetMatchers: []types.Matcher{
				{Key: "alertname", Operator: "=~", Value: "Pod.*"},
			},
			Equal: []string{"node"},
		},
	}

	inhibitor := NewInhibitor(rules, logger)

	// Register source alert (NodeDown)
	sourceAlert := types.Alert{
		Status: "firing",
		Labels: map[string]string{
			"alertname": "NodeDown",
			"node":      "node-1",
		},
	}
	inhibitor.RegisterAlert(sourceAlert, "source-fp")

	tests := []struct {
		name          string
		alert         types.Alert
		shouldInhibit bool
	}{
		{
			name: "matching target on same node",
			alert: types.Alert{
				Labels: map[string]string{
					"alertname": "PodCrash",
					"node":      "node-1",
				},
			},
			shouldInhibit: true,
		},
		{
			name: "matching target on different node",
			alert: types.Alert{
				Labels: map[string]string{
					"alertname": "PodCrash",
					"node":      "node-2",
				},
			},
			shouldInhibit: false,
		},
		{
			name: "non-matching target",
			alert: types.Alert{
				Labels: map[string]string{
					"alertname": "HighCPU",
					"node":      "node-1",
				},
			},
			shouldInhibit: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inhibited, _ := inhibitor.ShouldInhibit(tt.alert)
			if inhibited != tt.shouldInhibit {
				t.Errorf("ShouldInhibit() = %v, want %v", inhibited, tt.shouldInhibit)
			}
		})
	}
}

func TestInhibitor_GetStats(t *testing.T) {
	logger := zap.NewNop()
	rules := []types.InhibitRule{
		{
			SourceMatchers: []types.Matcher{
				{Key: "alertname", Operator: "=", Value: "Test"},
			},
			TargetMatchers: []types.Matcher{},
			Equal:          []string{},
		},
	}

	inhibitor := NewInhibitor(rules, logger)

	alert1 := types.Alert{Status: "firing", Labels: map[string]string{"alertname": "Alert1"}}
	alert2 := types.Alert{Status: "firing", Labels: map[string]string{"alertname": "Alert2"}}

	inhibitor.RegisterAlert(alert1, "fp1")
	inhibitor.RegisterAlert(alert2, "fp2")

	stats := inhibitor.GetStats()

	if stats["inhibit_rules"].(int) != 1 {
		t.Errorf("Expected 1 inhibit rule, got %d", stats["inhibit_rules"])
	}

	if stats["active_alerts"].(int) != 2 {
		t.Errorf("Expected 2 active alerts, got %d", stats["active_alerts"])
	}
}
