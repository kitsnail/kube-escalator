package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// SilencesAPI handles silence-related API endpoints
type SilencesAPI struct {
	configProvider ConfigProvider
	silencer      DynamicSilencer
	logger        *zap.Logger
}

// NewSilencesAPI creates a new SilencesAPI instance
func NewSilencesAPI(provider ConfigProvider, logger *zap.Logger) *SilencesAPI {
	return &SilencesAPI{
		configProvider: provider,
		logger:        logger,
	}
}

// SetSilencer sets the silencer for dynamic management
func (a *SilencesAPI) SetSilencer(silencer DynamicSilencer) {
	a.silencer = silencer
}

// GetSilences retrieves all silence rules
// GET /api/v1/silences
func (a *SilencesAPI) GetSilences(c *gin.Context) {
	includeExpired := c.DefaultQuery("include_expired", "false") == "true"

	if a.silencer != nil {
		rules := a.silencer.GetRules()
		if includeExpired {
			c.JSON(http.StatusOK, gin.H{
				"status": "success",
				"data":   rules,
			})
			return
		}

		// Filter to only active rules
		now := time.Now()
		active := make([]types.SilenceRule, 0)
		for _, rule := range rules {
			if rule.IsActive(now) {
				active = append(active, rule)
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   active,
		})
		return
	}

	// Fallback to config-based silences
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   a.configProvider.GetSilences(),
	})
}

// GetSilence retrieves a single silence rule by name
// GET /api/v1/silences/:name
func (a *SilencesAPI) GetSilence(c *gin.Context) {
	name := c.Param("name")

	if a.silencer != nil {
		rules := a.silencer.GetRules()
		for _, r := range rules {
			if r.Name == name {
				c.JSON(http.StatusOK, gin.H{
					"status": "success",
					"data":   r,
				})
				return
			}
		}
	} else {
		rules := a.configProvider.GetSilences()
		for _, r := range rules {
			if r.Name == name {
				c.JSON(http.StatusOK, gin.H{
					"status": "success",
					"data":   r,
				})
				return
			}
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "silence rule not found",
	})
}

// CreateSilence creates a new silence rule
// POST /api/v1/silences
func (a *SilencesAPI) CreateSilence(c *gin.Context) {
	var rule types.SilenceRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Validate silence rule
	if rule.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "silence name is required",
		})
		return
	}

	if len(rule.Matchers) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "at least one matcher is required",
		})
		return
	}

	if rule.StartTime.IsZero() {
		rule.StartTime = time.Now()
	}

	if rule.EndTime.IsZero() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "end_time is required",
		})
		return
	}

	if rule.EndTime.Before(rule.StartTime) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "end_time must be after start_time",
		})
		return
	}

	if rule.CreatedBy == "" {
		rule.CreatedBy = "api-user"
	}

	if a.silencer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "dynamic silencer not available, please use config file",
		})
		return
	}

	// Check if rule already exists
	existingRules := a.silencer.GetRules()
	for _, r := range existingRules {
		if r.Name == rule.Name {
			c.JSON(http.StatusConflict, gin.H{
				"error": "silence rule with this name already exists",
			})
			return
		}
	}

	// Add rule
	if err := a.silencer.AddRule(rule); err != nil {
		a.logger.Error("failed to add silence rule", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to add silence rule",
		})
		return
	}

	a.logger.Info("silence rule created",
		zap.String("name", rule.Name),
		zap.String("created_by", rule.CreatedBy))

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Silence rule created successfully",
		"data":    rule,
	})
}

// DeleteSilence deletes a silence rule
// DELETE /api/v1/silences/:name
func (a *SilencesAPI) DeleteSilence(c *gin.Context) {
	name := c.Param("name")

	if a.silencer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "dynamic silencer not available, please use config file",
		})
		return
	}

	// Check if rule exists
	existingRules := a.silencer.GetRules()
	exists := false
	for _, r := range existingRules {
		if r.Name == name {
			exists = true
			break
		}
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "silence rule not found",
		})
		return
	}

	// Remove rule
	if err := a.silencer.RemoveRule(name); err != nil {
		a.logger.Error("failed to remove silence rule", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to remove silence rule",
		})
		return
	}

	a.logger.Info("silence rule deleted", zap.String("name", name))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Silence rule deleted successfully",
	})
}

// ExpiredSilences returns expired silence rules
// GET /api/v1/silences/expired
func (a *SilencesAPI) ExpiredSilences(c *gin.Context) {
	if a.silencer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "dynamic silencer not available",
		})
		return
	}

	now := time.Now()
	expired := make([]types.SilenceRule, 0)
	rules := a.silencer.GetRules()

	for _, rule := range rules {
		if !rule.IsActive(now) {
			expired = append(expired, rule)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   expired,
	})
}

// GetSilenceStats returns silence statistics
// GET /api/v1/silences/stats
func (a *SilencesAPI) GetSilenceStats(c *gin.Context) {
	if a.silencer != nil {
		rules := a.silencer.GetRules()
		now := time.Now()

		total := len(rules)
		activeCount := 0
		for _, rule := range rules {
			if rule.IsActive(now) {
				activeCount++
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data": gin.H{
				"total":  total,
				"active": activeCount,
			},
		})
		return
	}

	// Fallback to config-based stats
	rules := a.configProvider.GetSilences()
	now := time.Now()

	total := len(rules)
	activeCount := 0
	for _, rule := range rules {
		if rule.IsActive(now) {
			activeCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"total":  total,
			"active": activeCount,
		},
	})
}
