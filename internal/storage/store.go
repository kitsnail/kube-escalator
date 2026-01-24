package storage

import (
	"sync"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// AlertRecord represents a stored alert with metadata
type AlertRecord struct {
	ID         string      `json:"id"`
	Alert      types.Alert `json:"alert"`
	Receiver   string      `json:"receiver"`
	Status     string      `json:"status"` // firing, resolved, silenced, inhibited
	ProcessedAt time.Time  `json:"processed_at"`
}

// Store manages alert history storage
type Store struct {
	alerts     []AlertRecord
	maxSize    int
	mu         sync.RWMutex
	logger     *zap.Logger
}

// NewStore creates a new alert store
func NewStore(maxSize int, logger *zap.Logger) *Store {
	return &Store{
		alerts:  make([]AlertRecord, 0),
		maxSize: maxSize,
		logger:  logger,
	}
}

// Add adds an alert to the store
func (s *Store) Add(alert types.Alert, receiver string, status string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	record := AlertRecord{
		ID:          generateID(),
		Alert:       alert,
		Receiver:    receiver,
		Status:      status,
		ProcessedAt: time.Now(),
	}

	s.alerts = append(s.alerts, record)

	// Trim to max size
	if len(s.alerts) > s.maxSize {
		s.alerts = s.alerts[len(s.alerts)-s.maxSize:]
	}

	s.logger.Debug("alert stored",
		zap.String("id", record.ID),
		zap.String("alertname", alert.Labels["alertname"]),
		zap.String("status", status))

	return record.ID
}

// UpdateStatus updates the status of an alert
func (s *Store) UpdateStatus(fingerprint string, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := len(s.alerts) - 1; i >= 0; i-- {
		if s.alerts[i].Alert.Fingerprint == fingerprint {
			s.alerts[i].Status = status
			s.logger.Debug("alert status updated",
				zap.String("fingerprint", fingerprint),
				zap.String("status", status))
			break
		}
	}
}

// Get retrieves an alert by ID
func (s *Store) Get(id string) *AlertRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, alert := range s.alerts {
		if alert.ID == id {
			return &alert
		}
	}
	return nil
}

// List retrieves alerts with filtering and pagination
func (s *Store) List(offset, limit int, filters map[string]string) ([]AlertRecord, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Filter alerts
	filtered := s.filterAlerts(filters)

	total := len(filtered)

	// Apply pagination
	if offset >= len(filtered) {
		return []AlertRecord{}, total
	}

	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[offset:end], total
}

// GetStats returns alert statistics
func (s *Store) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := make(map[string]interface{})

	total := len(s.alerts)
	stats["total"] = total

	firing := 0
	resolved := 0
	silenced := 0
	inhibited := 0

	for _, record := range s.alerts {
		switch record.Status {
		case "firing":
			firing++
		case "resolved":
			resolved++
		case "silenced":
			silenced++
		case "inhibited":
			inhibited++
		}
	}

	stats["firing"] = firing
	stats["resolved"] = resolved
	stats["silenced"] = silenced
	stats["inhibited"] = inhibited

	return stats
}

// GetTrend returns alert trend data for the last N hours
func (s *Store) GetTrend(hours int) []map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	trend := make([]map[string]interface{}, 0, hours)

	// Create time buckets
	for i := hours - 1; i >= 0; i-- {
		bucketStart := time.Now().Add(-time.Duration(i) * time.Hour).Truncate(time.Hour)
		bucketEnd := bucketStart.Add(time.Hour)

		trend = append(trend, map[string]interface{}{
			"timestamp": bucketStart.Format("2006-01-02T15:04:05Z"),
			"firing":    0,
			"resolved":  0,
		})

		// Count alerts in this bucket
		for _, record := range s.alerts {
			if record.ProcessedAt.After(bucketStart) && record.ProcessedAt.Before(bucketEnd) {
				if record.Status == "firing" {
					trend[len(trend)-1]["firing"] = trend[len(trend)-1]["firing"].(int) + 1
				} else if record.Status == "resolved" {
					trend[len(trend)-1]["resolved"] = trend[len(trend)-1]["resolved"].(int) + 1
				}
			}
		}
	}

	return trend
}

// filterAlerts applies filters to the alert list
func (s *Store) filterAlerts(filters map[string]string) []AlertRecord {
	filtered := make([]AlertRecord, 0)

	for _, record := range s.alerts {
		match := true

		for key, value := range filters {
			if key == "status" {
				if record.Status != value {
					match = false
					break
				}
			} else {
				// Check labels
				if labelValue, ok := record.Alert.Labels[key]; !ok || labelValue != value {
					match = false
					break
				}
			}
		}

		if match {
			filtered = append(filtered, record)
		}
	}

	// Reverse to show newest first
	for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
		filtered[i], filtered[j] = filtered[j], filtered[i]
	}

	return filtered
}

// generateID generates a unique ID for an alert record
func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString generates a random string of given length
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}
