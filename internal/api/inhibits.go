package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// InhibitsAPI handles inhibit rule-related API endpoints
type InhibitsAPI struct {
	configProvider ConfigProvider
	inhibitor      DynamicInhibitor
	logger         *zap.Logger
}

// DynamicInhibitor defines interface for dynamic inhibit rule management
type DynamicInhibitor interface {
	GetRules() []types.InhibitRule
	AddRule(rule types.InhibitRule) error
	RemoveRule(id string) error
}

// NewInhibitsAPI creates a new InhibitsAPI instance
func NewInhibitsAPI(provider ConfigProvider, logger *zap.Logger) *InhibitsAPI {
	return &InhibitsAPI{
		configProvider: provider,
		logger:        logger,
	}
}

// SetInhibitor sets inhibitor for dynamic management
func (a *InhibitsAPI) SetInhibitor(inhibitor DynamicInhibitor) {
	a.inhibitor = inhibitor
}

// GetInhibitRules retrieves all inhibit rules
// GET /api/v1/inhibit-rules
func (a *InhibitsAPI) GetInhibitRules(c *gin.Context) {
	if a.inhibitor != nil {
		rules := a.inhibitor.GetRules()
		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   rules,
		})
		return
	}

	// Fallback to config-based inhibit rules
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   a.configProvider.GetInhibitRules(),
	})
}

// GetInhibitRule retrieves a single inhibit rule by ID
// GET /api/v1/inhibit-rules/:id
func (a *InhibitsAPI) GetInhibitRule(c *gin.Context) {
	id := c.Param("id")

	if a.inhibitor != nil {
		rules := a.inhibitor.GetRules()
		for _, r := range rules {
			if generateRuleID(r) == id {
				c.JSON(http.StatusOK, gin.H{
					"status": "success",
					"data":   r,
				})
				return
			}
		}
	} else {
		rules := a.configProvider.GetInhibitRules()
		for _, r := range rules {
			if generateRuleID(r) == id {
				c.JSON(http.StatusOK, gin.H{
					"status": "success",
					"data":   r,
				})
				return
			}
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "inhibit rule not found",
	})
}

// CreateInhibitRule creates a new inhibit rule
// POST /api/v1/inhibit-rules
func (a *InhibitsAPI) CreateInhibitRule(c *gin.Context) {
	var rule types.InhibitRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Validate inhibit rule
	if len(rule.SourceMatchers) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "at least one source matcher is required",
		})
		return
	}

	if len(rule.TargetMatchers) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "at least one target matcher is required",
		})
		return
	}

	// Validate matchers
	for _, m := range rule.SourceMatchers {
		if err := validateMatcher(m); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid source matcher",
				"details": err.Error(),
			})
			return
		}
	}

	for _, m := range rule.TargetMatchers {
		if err := validateMatcher(m); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid target matcher",
				"details": err.Error(),
			})
			return
		}
	}

	if a.inhibitor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "dynamic inhibitor not available, please use config file",
		})
		return
	}

	// Check if rule already exists
	existingRules := a.inhibitor.GetRules()
	newRuleID := generateRuleID(rule)
	for _, r := range existingRules {
		if generateRuleID(r) == newRuleID {
			c.JSON(http.StatusConflict, gin.H{
				"error": "inhibit rule already exists",
			})
			return
		}
	}

	// Add rule
	if err := a.inhibitor.AddRule(rule); err != nil {
		a.logger.Error("failed to add inhibit rule", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to add inhibit rule",
		})
		return
	}

	a.logger.Info("inhibit rule created",
		zap.Int("source_matchers", len(rule.SourceMatchers)),
		zap.Int("target_matchers", len(rule.TargetMatchers)))

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Inhibit rule created successfully",
		"data":    rule,
	})
}

// DeleteInhibitRule deletes an inhibit rule
// DELETE /api/v1/inhibit-rules/:id
func (a *InhibitsAPI) DeleteInhibitRule(c *gin.Context) {
	id := c.Param("id")

	if a.inhibitor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "dynamic inhibitor not available, please use config file",
		})
		return
	}

	// Check if rule exists
	existingRules := a.inhibitor.GetRules()
	exists := false
	for _, r := range existingRules {
		if generateRuleID(r) == id {
			exists = true
			break
		}
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "inhibit rule not found",
		})
		return
	}

	// Remove rule
	if err := a.inhibitor.RemoveRule(id); err != nil {
		a.logger.Error("failed to remove inhibit rule", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to remove inhibit rule",
		})
		return
	}

	a.logger.Info("inhibit rule deleted",
		zap.String("id", id))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Inhibit rule deleted successfully",
	})
}

// validateMatcher validates a matcher
func validateMatcher(m types.Matcher) error {
	if m.Key == "" {
		return ErrInvalidMatcher{message: "matcher key is required"}
	}
	if m.Operator == "" {
		return ErrInvalidMatcher{message: "matcher operator is required"}
	}
	if m.Value == "" {
		return ErrInvalidMatcher{message: "matcher value is required"}
	}

	validOperators := map[string]bool{"=": true, "!=": true, "=~": true, "!~": true}
	if !validOperators[m.Operator] {
		return ErrInvalidMatcher{message: "invalid operator, must be =, !=, =~, or !~"}
	}

	return nil
}

// ErrInvalidMatcher represents an invalid matcher error
type ErrInvalidMatcher struct {
	message string
}

func (e ErrInvalidMatcher) Error() string {
	return e.message
}

// generateRuleID generates a unique ID for an inhibit rule
func generateRuleID(rule types.InhibitRule) string {
	// Create a deterministic ID based on rule content
	// In a production system, you might want a more robust ID generation
	sourceKey := ""
	for _, m := range rule.SourceMatchers {
		sourceKey += m.Key + m.Operator + m.Value + ";"
	}
	targetKey := ""
	for _, m := range rule.TargetMatchers {
		targetKey += m.Key + m.Operator + m.Value + ";"
	}
	equalKey := ""
	for _, e := range rule.Equal {
		equalKey += e + ","
	}

	return hashString(sourceKey + "|" + targetKey + "|" + equalKey)
}

// hashString creates a simple hash for rule ID
func hashString(s string) string {
	// Simple hash function for ID generation
	// In production, use a proper hash function like SHA256
	hash := uint32(0)
	for _, c := range s {
		hash = hash*31 + uint32(c)
	}
	return string(rune('a' + (hash % 26))) + string(rune('a' + ((hash >> 8) % 26))) + string(rune('a' + ((hash >> 16) % 26))) +
		string(rune('a' + ((hash >> 24) % 26)))
}
