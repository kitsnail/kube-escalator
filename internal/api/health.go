package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// HealthAPI handles health-related API endpoints
type HealthAPI struct {
	configProvider ConfigProvider
	alertStore    AlertStore
	notifier      Notifier
	silencer      DynamicSilencer
	inhibitor     DynamicInhibitor
	logger        *zap.Logger
	startTime     time.Time
}

// AlertStore defines interface for alert statistics
type AlertStore interface {
	GetStats() map[string]interface{}
}

// NewHealthAPI creates a new HealthAPI instance
func NewHealthAPI(provider ConfigProvider, logger *zap.Logger) *HealthAPI {
	return &HealthAPI{
		configProvider: provider,
		logger:        logger,
		startTime:     time.Now(),
	}
}

// SetStartTime sets the application start time
func (a *HealthAPI) SetStartTime(startTime time.Time) {
	a.startTime = startTime
}

// SetAlertStore sets the alert store
func (a *HealthAPI) SetAlertStore(store AlertStore) {
	a.alertStore = store
}

// SetNotifier sets the notifier for health checks
func (a *HealthAPI) SetNotifier(notifier Notifier) {
	a.notifier = notifier
}

// SetSilencer sets the silencer for health checks
func (a *HealthAPI) SetSilencer(silencer DynamicSilencer) {
	a.silencer = silencer
}

// SetInhibitor sets the inhibitor for health checks
func (a *HealthAPI) SetInhibitor(inhibitor DynamicInhibitor) {
	a.inhibitor = inhibitor
}

// GetHealth returns system health status
// GET /api/v1/health
func (a *HealthAPI) GetHealth(c *gin.Context) {
	health := map[string]interface{}{
		"status": "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"uptime": time.Since(a.startTime).String(),
		"version": "1.0.0",
	}

	// Component health checks
	components := make(map[string]interface{})

	// Configuration status
	components["config"] = map[string]interface{}{
		"status": "ok",
		"routes_count": len(a.configProvider.GetRoutes()),
		"receivers_count": len(a.configProvider.GetReceivers()),
		"templates_count": len(a.configProvider.GetTemplates()),
		"silences_count": len(a.configProvider.GetSilences()),
		"inhibit_rules_count": len(a.configProvider.GetInhibitRules()),
	}

	// Alert store status
	if a.alertStore != nil {
		stats := a.alertStore.GetStats()
		components["alert_store"] = map[string]interface{}{
			"status": "ok",
			"alerts_total": stats["total"],
			"alerts_firing": stats["firing"],
			"alerts_resolved": stats["resolved"],
		}
	} else {
		components["alert_store"] = map[string]interface{}{
			"status": "not_configured",
		}
	}

	// Notifier status
	if a.notifier != nil {
		components["notifier"] = map[string]interface{}{
			"status": "ok",
		}
	} else {
		components["notifier"] = map[string]interface{}{
			"status": "not_configured",
		}
	}

	// Silencer status
	if a.silencer != nil {
		rules := a.silencer.GetRules()
		now := time.Now()
		activeCount := 0
		for _, r := range rules {
			if r.IsActive(now) {
				activeCount++
			}
		}
		components["silencer"] = map[string]interface{}{
			"status": "ok",
			"total_rules": len(rules),
			"active_rules": activeCount,
		}
	} else {
		components["silencer"] = map[string]interface{}{
			"status": "not_configured",
		}
	}

	// Inhibitor status
	if a.inhibitor != nil {
		rules := a.inhibitor.GetRules()
		components["inhibitor"] = map[string]interface{}{
			"status": "ok",
			"total_rules": len(rules),
		}
	} else {
		components["inhibitor"] = map[string]interface{}{
			"status": "not_configured",
		}
	}

	health["components"] = components

	c.JSON(http.StatusOK, health)
}

// GetLiveness returns liveness probe result
// GET /api/v1/health/live
func (a *HealthAPI) GetLiveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// GetReadiness returns readiness probe result
// GET /api/v1/health/ready
func (a *HealthAPI) GetReadiness(c *gin.Context) {
	ready := true
	unreadyComponents := make([]string, 0)

	// Check if config is loaded
	if len(a.configProvider.GetRoutes()) == 0 {
		ready = false
		unreadyComponents = append(unreadyComponents, "no_routes_configured")
	}

	if len(a.configProvider.GetReceivers()) == 0 {
		ready = false
		unreadyComponents = append(unreadyComponents, "no_receivers_configured")
	}

	if ready {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusServiceUnavailable, gin.H{
		"status": "not_ready",
		"timestamp": time.Now().Format(time.RFC3339),
		"unready_components": unreadyComponents,
	})
}
