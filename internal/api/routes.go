package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// RoutesAPI handles route-related API endpoints
type RoutesAPI struct {
	configProvider ConfigProvider
	logger        *zap.Logger
}

// NewRoutesAPI creates a new RoutesAPI instance
func NewRoutesAPI(provider ConfigProvider, logger *zap.Logger) *RoutesAPI {
	return &RoutesAPI{
		configProvider: provider,
		logger:        logger,
	}
}

// GetRoutes retrieves all routes
// GET /api/v1/routes
func (a *RoutesAPI) GetRoutes(c *gin.Context) {
	routes := a.configProvider.GetRoutes()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   routes,
	})
}

// GetRoute retrieves a single route by name
// GET /api/v1/routes/:name
func (a *RoutesAPI) GetRoute(c *gin.Context) {
	name := c.Param("name")

	routes := a.configProvider.GetRoutes()
	for _, r := range routes {
		if r.Name == name {
			c.JSON(http.StatusOK, gin.H{
				"status": "success",
				"data":   r,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "route not found",
	})
}

// CreateRoute creates a new route
// POST /api/v1/routes
func (a *RoutesAPI) CreateRoute(c *gin.Context) {
	var route types.Route
	if err := c.ShouldBindJSON(&route); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Validate route
	if route.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "route name is required",
		})
		return
	}

	if route.Receiver == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "receiver is required",
		})
		return
	}

	// Check if route already exists
	routes := a.configProvider.GetRoutes()
	for _, r := range routes {
		if r.Name == route.Name {
			c.JSON(http.StatusConflict, gin.H{
				"error": "route with this name already exists",
			})
			return
		}
	}

	// Validate receiver exists
	receivers := a.configProvider.GetReceivers()
	receiverExists := false
	for _, r := range receivers {
		if r.Name == route.Receiver {
			receiverExists = true
			break
		}
	}
	if !receiverExists {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "receiver does not exist",
		})
		return
	}

	// Validate escalation receivers
	for _, esc := range route.Escalations {
		escReceiverExists := false
		for _, r := range receivers {
			if r.Name == esc.Receiver {
				escReceiverExists = true
				break
			}
		}
		if !escReceiverExists {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "escalation receiver does not exist",
			})
			return
		}

		// Validate escalation level
		if esc.Level <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "escalation level must be greater than 0",
			})
			return
		}

		if esc.After <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "escalation after duration must be greater than 0",
			})
			return
		}
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for actual config update logic
	a.logger.Info("route created (config update needed)",
		zap.String("name", route.Name),
		zap.String("receiver", route.Receiver))

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Route created successfully (config file update required)",
		"data":    route,
	})
}

// UpdateRoute updates an existing route
// PUT /api/v1/routes/:name
func (a *RoutesAPI) UpdateRoute(c *gin.Context) {
	name := c.Param("name")

	var route types.Route
	if err := c.ShouldBindJSON(&route); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Ensure name matches
	if route.Name != name {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "route name in path does not match body",
		})
		return
	}

	// Validate receiver exists
	if route.Receiver != "" {
		receivers := a.configProvider.GetReceivers()
		receiverExists := false
		for _, r := range receivers {
			if r.Name == route.Receiver {
				receiverExists = true
				break
			}
		}
		if !receiverExists {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "receiver does not exist",
			})
			return
		}
	}

	// Validate escalation receivers
	for _, esc := range route.Escalations {
		receivers := a.configProvider.GetReceivers()
		escReceiverExists := false
		for _, r := range receivers {
			if r.Name == esc.Receiver {
				escReceiverExists = true
				break
			}
		}
		if !escReceiverExists {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "escalation receiver does not exist",
			})
			return
		}

		// Validate escalation level
		if esc.Level <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "escalation level must be greater than 0",
			})
			return
		}

		if esc.After <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "escalation after duration must be greater than 0",
			})
			return
		}
	}

	// Check if route exists
	routes := a.configProvider.GetRoutes()
	exists := false
	for _, r := range routes {
		if r.Name == name {
			exists = true
			break
		}
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "route not found",
		})
		return
	}

	// Check if new name conflicts with another route
	if route.Name != name {
		for _, r := range routes {
			if r.Name == route.Name {
				c.JSON(http.StatusConflict, gin.H{
					"error": "route with new name already exists",
				})
				return
			}
		}
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for actual config update logic
	a.logger.Info("route updated (config update needed)",
		zap.String("name", route.Name),
		zap.String("receiver", route.Receiver))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Route updated successfully (config file update required)",
		"data":    route,
	})
}

// DeleteRoute deletes a route
// DELETE /api/v1/routes/:name
func (a *RoutesAPI) DeleteRoute(c *gin.Context) {
	name := c.Param("name")

	// Check if route exists
	routes := a.configProvider.GetRoutes()
	exists := false
	for _, r := range routes {
		if r.Name == name {
			exists = true
			break
		}
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "route not found",
		})
		return
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for actual config update logic
	a.logger.Info("route deleted (config update needed)",
		zap.String("name", name))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Route deleted successfully (config file update required)",
	})
}
