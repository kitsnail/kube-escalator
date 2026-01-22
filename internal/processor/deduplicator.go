package processor

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// Deduplicator handles alert deduplication
type Deduplicator struct {
	cache  map[string]*alertCacheEntry
	mutex  sync.RWMutex
	logger *zap.Logger
	ttl    time.Duration
}

type alertCacheEntry struct {
	fingerprint string
	lastSeen    time.Time
	count       int
}

// NewDeduplicator creates a new deduplicator
func NewDeduplicator(ttl time.Duration, logger *zap.Logger) *Deduplicator {
	d := &Deduplicator{
		cache:  make(map[string]*alertCacheEntry),
		logger: logger,
		ttl:    ttl,
	}

	// Start cleanup goroutine
	go d.cleanup()

	return d
}

// ShouldProcess checks if an alert should be processed (not a duplicate)
func (d *Deduplicator) ShouldProcess(alert types.Alert) bool {
	fingerprint := d.generateFingerprint(alert)

	d.mutex.Lock()
	defer d.mutex.Unlock()

	entry, exists := d.cache[fingerprint]
	if !exists {
		// New alert
		d.cache[fingerprint] = &alertCacheEntry{
			fingerprint: fingerprint,
			lastSeen:    time.Now(),
			count:       1,
		}
		d.logger.Debug("new alert",
			zap.String("fingerprint", fingerprint),
			zap.String("alertname", alert.Labels["alertname"]))
		return true
	}

	// Update existing entry
	entry.lastSeen = time.Now()
	entry.count++

	d.logger.Debug("duplicate alert detected",
		zap.String("fingerprint", fingerprint),
		zap.String("alertname", alert.Labels["alertname"]),
		zap.Int("count", entry.count))

	return false
}

// generateFingerprint generates a unique fingerprint for an alert
func (d *Deduplicator) generateFingerprint(alert types.Alert) string {
	// Sort labels for consistent fingerprint
	keys := make([]string, 0, len(alert.Labels))
	for k := range alert.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build fingerprint data
	data := make(map[string]string)
	for _, k := range keys {
		data[k] = alert.Labels[k]
	}

	// Generate MD5 hash
	jsonData, _ := json.Marshal(data)
	hash := md5.Sum(jsonData)
	return fmt.Sprintf("%x", hash)
}

// cleanup periodically removes expired entries
func (d *Deduplicator) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		d.mutex.Lock()
		now := time.Now()
		for fp, entry := range d.cache {
			if now.Sub(entry.lastSeen) > d.ttl {
				delete(d.cache, fp)
				d.logger.Debug("cleaned up expired alert",
					zap.String("fingerprint", fp))
			}
		}
		d.mutex.Unlock()
	}
}

// GetStats returns deduplication statistics
func (d *Deduplicator) GetStats() map[string]interface{} {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	totalAlerts := 0
	for _, entry := range d.cache {
		totalAlerts += entry.count
	}

	return map[string]interface{}{
		"unique_alerts": len(d.cache),
		"total_seen":    totalAlerts,
	}
}
