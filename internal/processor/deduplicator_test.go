package processor

import (
	"testing"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

func TestDeduplicator_ShouldProcess(t *testing.T) {
	logger := zap.NewNop()
	dedup := NewDeduplicator(5*time.Minute, logger)

	alert := types.Alert{
		Labels: map[string]string{
			"alertname": "HighCPU",
			"instance":  "node-1",
			"severity":  "critical",
		},
	}

	// First occurrence should be processed
	if !dedup.ShouldProcess(alert) {
		t.Error("First occurrence should be processed")
	}

	// Duplicate should not be processed
	if dedup.ShouldProcess(alert) {
		t.Error("Duplicate alert should not be processed")
	}

	// Different alert should be processed
	alert2 := types.Alert{
		Labels: map[string]string{
			"alertname": "HighMemory",
			"instance":  "node-1",
		},
	}

	if !dedup.ShouldProcess(alert2) {
		t.Error("Different alert should be processed")
	}
}

func TestDeduplicator_GenerateFingerprint(t *testing.T) {
	logger := zap.NewNop()
	dedup := NewDeduplicator(5*time.Minute, logger)

	alert1 := types.Alert{
		Labels: map[string]string{
			"alertname": "HighCPU",
			"instance":  "node-1",
		},
	}

	alert2 := types.Alert{
		Labels: map[string]string{
			"instance":  "node-1",
			"alertname": "HighCPU",
		},
	}

	// Same labels in different order should produce same fingerprint
	fp1 := dedup.generateFingerprint(alert1)
	fp2 := dedup.generateFingerprint(alert2)

	if fp1 != fp2 {
		t.Errorf("Fingerprints should be equal: %s != %s", fp1, fp2)
	}

	// Different labels should produce different fingerprint
	alert3 := types.Alert{
		Labels: map[string]string{
			"alertname": "HighMemory",
			"instance":  "node-1",
		},
	}

	fp3 := dedup.generateFingerprint(alert3)
	if fp1 == fp3 {
		t.Error("Different alerts should have different fingerprints")
	}
}

func TestDeduplicator_GetStats(t *testing.T) {
	logger := zap.NewNop()
	dedup := NewDeduplicator(5*time.Minute, logger)

	// Initially empty
	stats := dedup.GetStats()
	if stats["unique_alerts"].(int) != 0 {
		t.Errorf("Initial unique_alerts should be 0, got %d", stats["unique_alerts"])
	}

	// Add some alerts
	alert1 := types.Alert{Labels: map[string]string{"alertname": "Alert1"}}
	alert2 := types.Alert{Labels: map[string]string{"alertname": "Alert2"}}

	dedup.ShouldProcess(alert1)
	dedup.ShouldProcess(alert2)
	dedup.ShouldProcess(alert1) // duplicate

	stats = dedup.GetStats()
	if stats["unique_alerts"].(int) != 2 {
		t.Errorf("unique_alerts should be 2, got %d", stats["unique_alerts"])
	}
	if stats["total_seen"].(int) != 3 {
		t.Errorf("total_seen should be 3, got %d", stats["total_seen"])
	}
}
