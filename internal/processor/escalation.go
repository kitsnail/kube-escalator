package processor

import (
	"sync"
	"time"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// EscalationManager manages alert escalations
type EscalationManager struct {
	trackedAlerts map[string]*escalationState
	mutex         sync.RWMutex
	logger        *zap.Logger
	notifyFunc    func(alert types.Alert, receiver string) error
	stopCh        chan struct{}
	wg            sync.WaitGroup
}

type escalationState struct {
	alert         types.Alert
	escalations   []types.Escalation
	currentLevel  int
	firstSeenAt   time.Time
	lastNotifiedAt time.Time
	timers        []*time.Timer
}

// NewEscalationManager creates a new escalation manager
func NewEscalationManager(
	notifyFunc func(alert types.Alert, receiver string) error,
	logger *zap.Logger,
) *EscalationManager {
	return &EscalationManager{
		trackedAlerts: make(map[string]*escalationState),
		logger:        logger,
		notifyFunc:    notifyFunc,
		stopCh:        make(chan struct{}),
	}
}

// TrackAlert starts tracking an alert for escalation
func (e *EscalationManager) TrackAlert(alert types.Alert, fingerprint string, escalations []types.Escalation) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	// Check if already tracking
	if _, exists := e.trackedAlerts[fingerprint]; exists {
		return
	}

	now := time.Now()
	state := &escalationState{
		alert:          alert,
		escalations:    escalations,
		currentLevel:   0,
		firstSeenAt:    now,
		lastNotifiedAt: now,
		timers:         make([]*time.Timer, 0),
	}

	e.trackedAlerts[fingerprint] = state

	// Schedule escalation timers
	for _, escalation := range escalations {
		timer := time.AfterFunc(escalation.After, func() {
			e.escalate(fingerprint, escalation)
		})
		state.timers = append(state.timers, timer)
	}

	e.logger.Info("tracking alert for escalation",
		zap.String("fingerprint", fingerprint),
		zap.String("alertname", alert.Labels["alertname"]),
		zap.Int("escalation_levels", len(escalations)))
}

// UntrackAlert stops tracking an alert (when resolved)
func (e *EscalationManager) UntrackAlert(fingerprint string) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	state, exists := e.trackedAlerts[fingerprint]
	if !exists {
		return
	}

	// Cancel all timers
	for _, timer := range state.timers {
		timer.Stop()
	}

	delete(e.trackedAlerts, fingerprint)

	e.logger.Info("stopped tracking alert",
		zap.String("fingerprint", fingerprint),
		zap.String("alertname", state.alert.Labels["alertname"]))
}

// escalate performs an escalation
func (e *EscalationManager) escalate(fingerprint string, escalation types.Escalation) {
	e.mutex.Lock()
	state, exists := e.trackedAlerts[fingerprint]
	if !exists {
		e.mutex.Unlock()
		return
	}

	state.currentLevel = escalation.Level
	state.lastNotifiedAt = time.Now()
	alert := state.alert
	e.mutex.Unlock()

	e.logger.Info("escalating alert",
		zap.String("fingerprint", fingerprint),
		zap.String("alertname", alert.Labels["alertname"]),
		zap.Int("level", escalation.Level),
		zap.String("receiver", escalation.Receiver))

	// Send escalation notification
	if e.notifyFunc != nil {
		if err := e.notifyFunc(alert, escalation.Receiver); err != nil {
			e.logger.Error("escalation notification failed",
				zap.String("fingerprint", fingerprint),
				zap.Int("level", escalation.Level),
				zap.Error(err))
		}
	}
}

// GetTrackedAlerts returns all currently tracked alerts
func (e *EscalationManager) GetTrackedAlerts() []types.Alert {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	alerts := make([]types.Alert, 0, len(e.trackedAlerts))
	for _, state := range e.trackedAlerts {
		alerts = append(alerts, state.alert)
	}

	return alerts
}

// Stop stops the escalation manager
func (e *EscalationManager) Stop() {
	close(e.stopCh)
	e.wg.Wait()

	e.mutex.Lock()
	defer e.mutex.Unlock()

	// Cancel all timers
	for _, state := range e.trackedAlerts {
		for _, timer := range state.timers {
			timer.Stop()
		}
	}
}

// GetStats returns escalation statistics
func (e *EscalationManager) GetStats() map[string]interface{} {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	levelCounts := make(map[int]int)
	for _, state := range e.trackedAlerts {
		levelCounts[state.currentLevel]++
	}

	return map[string]interface{}{
		"tracked_alerts":  len(e.trackedAlerts),
		"level_distribution": levelCounts,
	}
}
