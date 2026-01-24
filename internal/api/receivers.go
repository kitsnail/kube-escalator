package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// ReceiversAPI handles receiver-related API endpoints
type ReceiversAPI struct {
	configProvider ConfigProvider
	notifier      Notifier
	logger        *zap.Logger
}

// ConfigProvider provides access to the current configuration
type ConfigProvider interface {
	GetReceivers() []types.Receiver
	GetRoutes() []types.Route
	GetTemplates() []types.Template
	GetSilences() []types.SilenceRule
	GetInhibitRules() []types.InhibitRule
}

// Notifier interface for sending test notifications
type Notifier interface {
	SendTest(receiver types.Receiver) error
}

// NewReceiversAPI creates a new ReceiversAPI instance
func NewReceiversAPI(provider ConfigProvider, logger *zap.Logger) *ReceiversAPI {
	return &ReceiversAPI{
		configProvider: provider,
		logger:        logger,
	}
}

// SetNotifier sets the notifier for testing
func (a *ReceiversAPI) SetNotifier(notifier Notifier) {
	a.notifier = notifier
}

// GetReceivers retrieves all receivers
// GET /api/v1/receivers
func (a *ReceiversAPI) GetReceivers(c *gin.Context) {
	receivers := a.configProvider.GetReceivers()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   receivers,
	})
}

// GetReceiver retrieves a single receiver by name
// GET /api/v1/receivers/:name
func (a *ReceiversAPI) GetReceiver(c *gin.Context) {
	name := c.Param("name")

	receivers := a.configProvider.GetReceivers()
	for _, r := range receivers {
		if r.Name == name {
			c.JSON(http.StatusOK, gin.H{
				"status": "success",
				"data":   r,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "receiver not found",
	})
}

// CreateReceiver creates a new receiver
// POST /api/v1/receivers
func (a *ReceiversAPI) CreateReceiver(c *gin.Context) {
	var receiver types.Receiver
	if err := c.ShouldBindJSON(&receiver); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Validate receiver
	if receiver.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "receiver name is required",
		})
		return
	}

	if receiver.Type == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "receiver type is required (feishu, wecom, dingtalk)",
		})
		return
	}

	if receiver.WebhookURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "webhook_url is required",
		})
		return
	}

	// Validate receiver type
	validTypes := map[string]bool{"feishu": true, "wecom": true, "dingtalk": true}
	if !validTypes[receiver.Type] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid receiver type, must be feishu, wecom, or dingtalk",
		})
		return
	}

	// Check if receiver already exists
	receivers := a.configProvider.GetReceivers()
	for _, r := range receivers {
		if r.Name == receiver.Name {
			c.JSON(http.StatusConflict, gin.H{
				"error": "receiver with this name already exists",
			})
			return
		}
	}

	// Validate template if specified
	if receiver.Template != "" {
		templates := a.configProvider.GetTemplates()
		templateExists := false
		for _, t := range templates {
			if t.Name == receiver.Template {
				templateExists = true
				break
			}
		}
		if !templateExists {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "referenced template does not exist",
			})
			return
		}
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for the actual config update logic
	a.logger.Info("receiver created (config update needed)",
		zap.String("name", receiver.Name),
		zap.String("type", receiver.Type))

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Receiver created successfully (config file update required)",
		"data":    receiver,
	})
}

// UpdateReceiver updates an existing receiver
// PUT /api/v1/receivers/:name
func (a *ReceiversAPI) UpdateReceiver(c *gin.Context) {
	name := c.Param("name")

	var receiver types.Receiver
	if err := c.ShouldBindJSON(&receiver); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Ensure name matches
	if receiver.Name != name {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "receiver name in path does not match body",
		})
		return
	}

	// Validate receiver type
	if receiver.Type != "" {
		validTypes := map[string]bool{"feishu": true, "wecom": true, "dingtalk": true}
		if !validTypes[receiver.Type] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid receiver type, must be feishu, wecom, or dingtalk",
			})
			return
		}
	}

	// Validate template if specified
	if receiver.Template != "" {
		templates := a.configProvider.GetTemplates()
		templateExists := false
		for _, t := range templates {
			if t.Name == receiver.Template {
				templateExists = true
				break
			}
		}
		if !templateExists {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "referenced template does not exist",
			})
			return
		}
	}

	// Check if receiver exists
	receivers := a.configProvider.GetReceivers()
	exists := false
	for _, r := range receivers {
		if r.Name == name {
			exists = true
			break
		}
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "receiver not found",
		})
		return
	}

	// Check if new name conflicts with another receiver
	if receiver.Name != name {
		for _, r := range receivers {
			if r.Name == receiver.Name {
				c.JSON(http.StatusConflict, gin.H{
					"error": "receiver with new name already exists",
				})
				return
			}
		}
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for the actual config update logic
	a.logger.Info("receiver updated (config update needed)",
		zap.String("name", receiver.Name),
		zap.String("type", receiver.Type))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Receiver updated successfully (config file update required)",
		"data":    receiver,
	})
}

// DeleteReceiver deletes a receiver
// DELETE /api/v1/receivers/:name
func (a *ReceiversAPI) DeleteReceiver(c *gin.Context) {
	name := c.Param("name")

	// Check if receiver exists
	receivers := a.configProvider.GetReceivers()
	exists := false
	for _, r := range receivers {
		if r.Name == name {
			exists = true
			break
		}
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "receiver not found",
		})
		return
	}

	// Check if any routes reference this receiver
	routes := a.configProvider.GetRoutes()
	routesUsing := make([]string, 0)
	for _, route := range routes {
		if route.Receiver == name {
			routesUsing = append(routesUsing, route.Name)
		}
		for _, esc := range route.Escalations {
			if esc.Receiver == name {
				routesUsing = append(routesUsing, route.Name)
				break
			}
		}
	}

	if len(routesUsing) > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"error":   "receiver is in use by routes",
			"routes":  routesUsing,
		})
		return
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for the actual config update logic
	a.logger.Info("receiver deleted (config update needed)",
		zap.String("name", name))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Receiver deleted successfully (config file update required)",
	})
}

// TestReceiver sends a test notification to a receiver
// POST /api/v1/receivers/:name/test
func (a *ReceiversAPI) TestReceiver(c *gin.Context) {
	name := c.Param("name")

	if a.notifier == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "notifier not available",
		})
		return
	}

	// Find receiver
	var receiver *types.Receiver
	receivers := a.configProvider.GetReceivers()
	for i := range receivers {
		if receivers[i].Name == name {
			receiver = &receivers[i]
			break
		}
	}

	if receiver == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "receiver not found",
		})
		return
	}

	// Send test notification
	if err := a.notifier.SendTest(*receiver); err != nil {
		a.logger.Error("test notification failed",
			zap.String("receiver", name),
			zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to send test notification",
			"message": err.Error(),
		})
		return
	}

	a.logger.Info("test notification sent successfully",
		zap.String("receiver", name))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Test notification sent successfully",
	})
}
