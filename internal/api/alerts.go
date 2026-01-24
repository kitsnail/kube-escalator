package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/internal/storage"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// AlertsAPI handles alert-related API endpoints
type AlertsAPI struct {
	store     *storage.Store
	silencer  DynamicSilencer
	logger    *zap.Logger
}

// DynamicSilencer defines interface for dynamic silence management
type DynamicSilencer interface {
	GetRules() []types.SilenceRule
	AddRule(rule types.SilenceRule) error
	RemoveRule(name string) error
}

// NewAlertsAPI creates a new AlertsAPI instance
func NewAlertsAPI(store *storage.Store, logger *zap.Logger) *AlertsAPI {
	return &AlertsAPI{
		store:  store,
		logger: logger,
	}
}

// SetSilencer sets the silencer for dynamic management
func (a *AlertsAPI) SetSilencer(silencer DynamicSilencer) {
	a.silencer = silencer
}

// GetAlerts retrieves alerts with filtering and pagination
// GET /api/v1/alerts
func (a *AlertsAPI) GetAlerts(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	// Parse filters
	filters := make(map[string]string)
	if status := c.Query("status"); status != "" {
		filters["status"] = status
	}
	if severity := c.Query("severity"); severity != "" {
		filters["severity"] = severity
	}
	if alertname := c.Query("alertname"); alertname != "" {
		filters["alertname"] = alertname
	}
	if instance := c.Query("instance"); instance != "" {
		filters["instance"] = instance
	}

	alerts, total := a.store.List(offset, pageSize, filters)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"alerts": alerts,
			"total":  total,
			"page":   page,
			"size":   pageSize,
		},
	})
}

// GetAlert retrieves a single alert by ID
// GET /api/v1/alerts/:id
func (a *AlertsAPI) GetAlert(c *gin.Context) {
	id := c.Param("id")

	alert := a.store.Get(id)
	if alert == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "alert not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   alert,
	})
}

// SilenceAlert creates a silence rule for a specific alert
// POST /api/v1/alerts/:id/silence
func (a *AlertsAPI) SilenceAlert(c *gin.Context) {
	id := c.Param("id")

	alert := a.store.Get(id)
	if alert == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "alert not found",
		})
		return
	}

	var req struct {
		Duration  string `json:"duration"`  // e.g., "1h", "30m", "24h"
		Comment   string `json:"comment"`
		CreatedBy string `json:"created_by"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Parse duration
	duration, err := time.ParseDuration(req.Duration)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid duration format",
		})
		return
	}

	// Create silence rule based on alert labels
	matchers := make([]types.Matcher, 0, len(alert.Alert.Labels))
	for k, v := range alert.Alert.Labels {
		matchers = append(matchers, types.Matcher{
			Key:      k,
			Operator: "=",
			Value:    v,
		})
	}

	silenceRule := types.SilenceRule{
		Name:      "silence-" + id + "-" + time.Now().Format("20060102150405"),
		Matchers:  matchers,
		StartTime: time.Now(),
		EndTime:   time.Now().Add(duration),
		Comment:   req.Comment,
		CreatedBy: req.CreatedBy,
	}

	if a.silencer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "silencer not available",
		})
		return
	}

	if err := a.silencer.AddRule(silenceRule); err != nil {
		a.logger.Error("failed to create silence rule", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create silence rule",
		})
		return
	}

	// Update alert status
	a.store.UpdateStatus(alert.Alert.Fingerprint, "silenced")

	a.logger.Info("alert silenced",
		zap.String("alert_id", id),
		zap.String("silence_name", silenceRule.Name),
		zap.Duration("duration", duration))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Alert silenced successfully",
		"data":    silenceRule,
	})
}

// GetAlertStats retrieves alert statistics
// GET /api/v1/alerts/stats
func (a *AlertsAPI) GetAlertStats(c *gin.Context) {
	stats := a.store.GetStats()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   stats,
	})
}

// GetAlertTrend retrieves alert trend data
// GET /api/v1/alerts/trend
func (a *AlertsAPI) GetAlertTrend(c *gin.Context) {
	hours := 24
	if h := c.Query("hours"); h != "" {
		if hVal, err := strconv.Atoi(h); err == nil && hVal > 0 && hVal <= 168 { // max 7 days
			hours = hVal
		}
	}

	trend := a.store.GetTrend(hours)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"trend": trend,
			"hours": hours,
		},
	})
}
