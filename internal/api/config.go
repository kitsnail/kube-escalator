package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/internal/config"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// ConfigAPI handles configuration-related API endpoints
type ConfigAPI struct {
	loader     *config.Loader
	configPath string
	logger     *zap.Logger
	reloadFunc func() (*types.Config, error)
}

// NewConfigAPI creates a new ConfigAPI instance
func NewConfigAPI(loader *config.Loader, configPath string, logger *zap.Logger) *ConfigAPI {
	return &ConfigAPI{
		loader:     loader,
		configPath: configPath,
		logger:     logger,
	}
}

// SetReloadFunc sets the function to call for config reload
func (a *ConfigAPI) SetReloadFunc(fn func() (*types.Config, error)) {
	a.reloadFunc = fn
}

// GetConfig returns the current configuration
// GET /api/v1/config
func (a *ConfigAPI) GetConfig(c *gin.Context) {
	if a.loader == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "config loader not initialized",
		})
		return
	}

	cfg, err := a.loader.Load()
	if err != nil {
		a.logger.Error("failed to load config", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("failed to load config: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   cfg,
	})
}

// ReloadConfig reloads the configuration from file
// POST /api/v1/config/reload
func (a *ConfigAPI) ReloadConfig(c *gin.Context) {
	if a.reloadFunc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "config reload not available",
		})
		return
	}

	cfg, err := a.reloadFunc()
	if err != nil {
		a.logger.Error("failed to reload config", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("failed to reload config: %v", err),
		})
		return
	}

	a.logger.Info("configuration reloaded successfully")
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Configuration reloaded successfully",
		"data":    cfg,
	})
}

// ValidateConfig validates a configuration without applying it
// POST /api/v1/config/validate
func (a *ConfigAPI) ValidateConfig(c *gin.Context) {
	var cfg types.Config
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("invalid request body: %v", err),
		})
		return
	}

	if err := cfg.Validate(); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "error",
			"valid":   false,
			"message": fmt.Sprintf("configuration is invalid: %v", err),
		})
		return
	}

	// Additional validation checks
	if len(cfg.Routes) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"status":  "error",
			"valid":   false,
			"message": "at least one route must be defined",
		})
		return
	}

	if len(cfg.Receivers) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"status":  "error",
			"valid":   false,
			"message": "at least one receiver must be defined",
		})
		return
	}

	// Check if route receivers exist
	receiverMap := make(map[string]bool)
	for _, r := range cfg.Receivers {
		receiverMap[r.Name] = true
	}

	for _, route := range cfg.Routes {
		if !receiverMap[route.Receiver] {
			c.JSON(http.StatusOK, gin.H{
				"status":  "error",
				"valid":   false,
				"message": fmt.Sprintf("route '%s' references unknown receiver '%s'", route.Name, route.Receiver),
			})
			return
		}

		// Check escalation receivers
		for _, esc := range route.Escalations {
			if !receiverMap[esc.Receiver] {
				c.JSON(http.StatusOK, gin.H{
					"status":  "error",
					"valid":   false,
					"message": fmt.Sprintf("escalation in route '%s' references unknown receiver '%s'", route.Name, esc.Receiver),
				})
				return
			}
		}
	}

	// Check if template references exist
	if len(cfg.Templates) > 0 {
		templateMap := make(map[string]bool)
		for _, t := range cfg.Templates {
			templateMap[t.Name] = true
		}

		for _, r := range cfg.Receivers {
			if r.Template != "" && !templateMap[r.Template] {
				c.JSON(http.StatusOK, gin.H{
					"status":  "error",
					"valid":   false,
					"message": fmt.Sprintf("receiver '%s' references unknown template '%s'", r.Name, r.Template),
				})
				return
			}
		}
	}

	a.logger.Info("configuration validated successfully")
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"valid":   true,
		"message": "Configuration is valid",
	})
}

// GetStats returns configuration statistics
// GET /api/v1/config/stats
func (a *ConfigAPI) GetStats(c *gin.Context) {
	if a.loader == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "config loader not initialized",
		})
		return
	}

	cfg, err := a.loader.Load()
	if err != nil {
		a.logger.Error("failed to load config", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("failed to load config: %v", err),
		})
		return
	}

	stats := map[string]interface{}{
		"routes_count":        len(cfg.Routes),
		"receivers_count":     len(cfg.Receivers),
		"templates_count":     len(cfg.Templates),
		"silences_count":      len(cfg.Silences),
		"inhibit_rules_count": len(cfg.InhibitRules),
		"server_port":         cfg.Server.Port,
		"log_level":           cfg.Log.Level,
		"loaded_at":           time.Now().Format(time.RFC3339),
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   stats,
	})
}
