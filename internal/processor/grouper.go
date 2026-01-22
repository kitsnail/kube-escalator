package processor

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// Grouper handles alert grouping
type Grouper struct {
	groups      map[string]*alertGroup
	mutex       sync.RWMutex
	logger      *zap.Logger
	groupWait   time.Duration
	flushFunc   func([]types.Alert) error
	stopCh      chan struct{}
	wg          sync.WaitGroup
}

type alertGroup struct {
	key    string
	alerts []types.Alert
	timer  *time.Timer
}

// NewGrouper creates a new grouper
func NewGrouper(groupWait time.Duration, flushFunc func([]types.Alert) error, logger *zap.Logger) *Grouper {
	g := &Grouper{
		groups:    make(map[string]*alertGroup),
		logger:    logger,
		groupWait: groupWait,
		flushFunc: flushFunc,
		stopCh:    make(chan struct{}),
	}

	return g
}

// AddAlert adds an alert to a group
func (g *Grouper) AddAlert(alert types.Alert, groupBy []string) {
	groupKey := g.generateGroupKey(alert, groupBy)

	g.mutex.Lock()
	defer g.mutex.Unlock()

	group, exists := g.groups[groupKey]
	if !exists {
		// Create new group
		group = &alertGroup{
			key:    groupKey,
			alerts: []types.Alert{alert},
		}
		g.groups[groupKey] = group

		// Start timer to flush group
		group.timer = time.AfterFunc(g.groupWait, func() {
			g.flushGroup(groupKey)
		})

		g.logger.Debug("created new alert group",
			zap.String("group_key", groupKey),
			zap.Duration("group_wait", g.groupWait))
	} else {
		// Add to existing group
		group.alerts = append(group.alerts, alert)
		g.logger.Debug("added alert to existing group",
			zap.String("group_key", groupKey),
			zap.Int("group_size", len(group.alerts)))
	}
}

// generateGroupKey generates a group key based on groupBy labels
func (g *Grouper) generateGroupKey(alert types.Alert, groupBy []string) string {
	if len(groupBy) == 0 {
		// No grouping, use a default key
		return "default"
	}

	// Sort groupBy for consistency
	sortedKeys := make([]string, len(groupBy))
	copy(sortedKeys, groupBy)
	sort.Strings(sortedKeys)

	// Build group key from label values
	parts := make([]string, 0, len(sortedKeys))
	for _, key := range sortedKeys {
		value, ok := alert.Labels[key]
		if !ok {
			value = "<none>"
		}
		parts = append(parts, fmt.Sprintf("%s=%s", key, value))
	}

	return strings.Join(parts, ",")
}

// flushGroup flushes a group and sends notifications
func (g *Grouper) flushGroup(groupKey string) {
	g.mutex.Lock()
	group, exists := g.groups[groupKey]
	if !exists {
		g.mutex.Unlock()
		return
	}

	// Remove group from map
	delete(g.groups, groupKey)
	alerts := group.alerts
	g.mutex.Unlock()

	g.logger.Info("flushing alert group",
		zap.String("group_key", groupKey),
		zap.Int("alert_count", len(alerts)))

	// Call flush function
	if g.flushFunc != nil {
		if err := g.flushFunc(alerts); err != nil {
			g.logger.Error("failed to flush alert group",
				zap.String("group_key", groupKey),
				zap.Error(err))
		}
	}
}

// Stop stops the grouper and flushes all pending groups
func (g *Grouper) Stop() {
	close(g.stopCh)
	g.wg.Wait()

	// Flush all remaining groups
	g.mutex.Lock()
	defer g.mutex.Unlock()

	for groupKey := range g.groups {
		g.flushGroup(groupKey)
	}
}

// GetStats returns grouping statistics
func (g *Grouper) GetStats() map[string]interface{} {
	g.mutex.RLock()
	defer g.mutex.RUnlock()

	totalAlerts := 0
	for _, group := range g.groups {
		totalAlerts += len(group.alerts)
	}

	return map[string]interface{}{
		"active_groups": len(g.groups),
		"pending_alerts": totalAlerts,
	}
}
