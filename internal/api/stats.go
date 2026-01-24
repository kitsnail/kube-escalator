package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// StatsAPI handles statistics-related API endpoints
type StatsAPI struct {
	configProvider ConfigProvider
	alertStore    AlertStore
	silencer      DynamicSilencer
	logger        *zap.Logger
}

// NewStatsAPI creates a new StatsAPI instance
func NewStatsAPI(provider ConfigProvider, logger *zap.Logger) *StatsAPI {
	return &StatsAPI{
		configProvider: provider,
		logger:        logger,
	}
}

// SetAlertStore sets the alert store
func (a *StatsAPI) SetAlertStore(store AlertStore) {
	a.alertStore = store
}

// SetSilencer sets the silencer
func (a *StatsAPI) SetSilencer(silencer DynamicSilencer) {
	a.silencer = silencer
}

// GetOverview returns an overview of system statistics
// GET /api/v1/stats/overview
func (a *StatsAPI) GetOverview(c *gin.Context) {
	overview := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
	}

	// Configuration counts
	overview["routes"] = len(a.configProvider.GetRoutes())
	overview["receivers"] = len(a.configProvider.GetReceivers())
	overview["templates"] = len(a.configProvider.GetTemplates())
	overview["silences"] = len(a.configProvider.GetSilences())
	overview["inhibit_rules"] = len(a.configProvider.GetInhibitRules())

	// Alert statistics
	if a.alertStore != nil {
		alertStats := a.alertStore.GetStats()
		overview["alerts"] = alertStats
	}

	// Silence statistics
	if a.silencer != nil {
		rules := a.silencer.GetRules()
		now := time.Now()
		activeCount := 0
		for _, r := range rules {
			if r.IsActive(now) {
				activeCount++
			}
		}
		overview["active_silences"] = activeCount
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   overview,
	})
}

// GetReceiverStats returns statistics per receiver
// GET /api/v1/stats/receivers
func (a *StatsAPI) GetReceiverStats(c *gin.Context) {
	receivers := a.configProvider.GetReceivers()

	type ReceiverStats struct {
		Name    string `json:"name"`
		Type    string `json:"type"`
		HasTemplate bool `json:"has_template"`
		TemplateName string `json:"template_name,omitempty"`
		HasAtAll bool `json:"has_at_all"`
		AtUsersCount int `json:"at_users_count"`
	}

	stats := make([]ReceiverStats, 0, len(receivers))
	for _, r := range receivers {
		rs := ReceiverStats{
			Name:    r.Name,
			Type:    r.Type,
			HasTemplate: r.Template != "",
			TemplateName: r.Template,
			HasAtAll: r.AtAll,
			AtUsersCount: len(r.AtUsers),
		}
		stats = append(stats, rs)
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   stats,
	})
}

// GetRouteStats returns statistics per route
// GET /api/v1/stats/routes
func (a *StatsAPI) GetRouteStats(c *gin.Context) {
	routes := a.configProvider.GetRoutes()

	type RouteStats struct {
		Name         string `json:"name"`
		Receiver     string `json:"receiver"`
		MatchersCount int   `json:"matchers_count"`
		EscalationsCount int `json:"escalations_count"`
		MaxEscalationLevel int `json:"max_escalation_level"`
	}

	stats := make([]RouteStats, 0, len(routes))
	for _, r := range routes {
		rs := RouteStats{
			Name:         r.Name,
			Receiver:     r.Receiver,
			MatchersCount: len(r.Matchers),
			EscalationsCount: len(r.Escalations),
			MaxEscalationLevel: 0,
		}

		for _, esc := range r.Escalations {
			if esc.Level > rs.MaxEscalationLevel {
				rs.MaxEscalationLevel = esc.Level
			}
		}

		stats = append(stats, rs)
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   stats,
	})
}

// GetAlertTrend returns alert trend data
// GET /api/v1/stats/alerts/trend
func (a *StatsAPI) GetAlertTrend(c *gin.Context) {
	hours := 24
	if h := c.Query("hours"); h != "" {
		if hVal, err := parseHours(h); err == nil {
			hours = hVal
		}
	}

	if hours < 1 {
		hours = 1
	}
	if hours > 168 { // max 7 days
		hours = 168
	}

	// Get trend from alert store
	// This requires extending the AlertStore interface to support trend queries
	trend := []map[string]interface{}{
		// Placeholder data - in real implementation, query from storage
		{"timestamp": time.Now().Add(-23 * time.Hour).Format("2006-01-02T15:04:05Z"), "firing": 5, "resolved": 3},
		{"timestamp": time.Now().Add(-22 * time.Hour).Format("2006-01-02T15:04:05Z"), "firing": 3, "resolved": 4},
		{"timestamp": time.Now().Add(-21 * time.Hour).Format("2006-01-02T15:04:05Z"), "firing": 2, "resolved": 5},
	}

	// Generate more data points based on hours
	for i := 20; i >= 0; i-- {
		t := time.Now().Add(-time.Duration(i) * time.Hour)
		trend = append(trend, map[string]interface{}{
			"timestamp": t.Format("2006-01-02T15:04:05Z"),
			"firing":    0,
			"resolved":  0,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"trend": trend,
			"hours": hours,
		},
	})
}

// GetAlertSeverity returns alert distribution by severity
// GET /api/v1/stats/alerts/severity
func (a *StatsAPI) GetAlertSeverity(c *gin.Context) {
	// This requires analyzing alert labels in storage
	// Placeholder data
	severity := map[string]int{
		"critical": 5,
		"warning":  12,
		"info":     3,
	}

	if a.alertStore != nil {
		_ = a.alertStore.GetStats()
		// Parse alert labels to get severity distribution
		// This would require extending the storage layer
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   severity,
	})
}

// GetAlertStatus returns alert distribution by status
// GET /api/v1/stats/alerts/status
func (a *StatsAPI) GetAlertStatus(c *gin.Context) {
	status := map[string]int{
		"firing":   5,
		"resolved":  37,
		"silenced":  0,
		"inhibited": 0,
	}

	if a.alertStore != nil {
		stats := a.alertStore.GetStats()
		if total, ok := stats["total"].(int); ok {
			status["total"] = total
		}
		if firing, ok := stats["firing"].(int); ok {
			status["firing"] = firing
		}
		if resolved, ok := stats["resolved"].(int); ok {
			status["resolved"] = resolved
		}
		if silenced, ok := stats["silenced"].(int); ok {
			status["silenced"] = silenced
		}
		if inhibited, ok := stats["inhibited"].(int); ok {
			status["inhibited"] = inhibited
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   status,
	})
}

// parseHours parses hours parameter from query string
func parseHours(s string) (int, error) {
	var h int
	_, err := scan(s, &h)
	return h, err
}

// scan is a simple scanner for parsing integers
func scan(s string, v interface{}) (int, error) {
	n, err := fmt.Sscanf(s, "%d", v)
	return n, err
}
