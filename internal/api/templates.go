package api

import (
	"bytes"
	"net/http"
	"text/template"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// TemplatesAPI handles template-related API endpoints
type TemplatesAPI struct {
	configProvider ConfigProvider
	logger        *zap.Logger
}

// NewTemplatesAPI creates a new TemplatesAPI instance
func NewTemplatesAPI(provider ConfigProvider, logger *zap.Logger) *TemplatesAPI {
	return &TemplatesAPI{
		configProvider: provider,
		logger:        logger,
	}
}

// GetTemplates retrieves all templates
// GET /api/v1/templates
func (a *TemplatesAPI) GetTemplates(c *gin.Context) {
	templates := a.configProvider.GetTemplates()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   templates,
	})
}

// GetTemplate retrieves a single template by name
// GET /api/v1/templates/:name
func (a *TemplatesAPI) GetTemplate(c *gin.Context) {
	name := c.Param("name")

	templates := a.configProvider.GetTemplates()
	for _, t := range templates {
		if t.Name == name {
			c.JSON(http.StatusOK, gin.H{
				"status": "success",
				"data":   t,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "template not found",
	})
}

// CreateTemplate creates a new template
// POST /api/v1/templates
func (a *TemplatesAPI) CreateTemplate(c *gin.Context) {
	var tmpl types.Template
	if err := c.ShouldBindJSON(&tmpl); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Validate template
	if tmpl.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "template name is required",
		})
		return
	}

	if tmpl.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "template content is required",
		})
		return
	}

	// Validate Go template syntax
	if err := validateTemplate(tmpl.Content); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid template syntax",
			"details": err.Error(),
		})
		return
	}

	// Check if template already exists
	templates := a.configProvider.GetTemplates()
	for _, t := range templates {
		if t.Name == tmpl.Name {
			c.JSON(http.StatusConflict, gin.H{
				"error": "template with this name already exists",
			})
			return
		}
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for actual config update logic
	a.logger.Info("template created (config update needed)",
		zap.String("name", tmpl.Name))

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Template created successfully (config file update required)",
		"data":    tmpl,
	})
}

// UpdateTemplate updates an existing template
// PUT /api/v1/templates/:name
func (a *TemplatesAPI) UpdateTemplate(c *gin.Context) {
	name := c.Param("name")

	var tmpl types.Template
	if err := c.ShouldBindJSON(&tmpl); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Ensure name matches
	if tmpl.Name != name {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "template name in path does not match body",
		})
		return
	}

	// Validate Go template syntax
	if tmpl.Content != "" {
		if err := validateTemplate(tmpl.Content); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid template syntax",
				"details": err.Error(),
			})
			return
		}
	}

	// Check if template exists
	templates := a.configProvider.GetTemplates()
	exists := false
	for _, t := range templates {
		if t.Name == name {
			exists = true
			break
		}
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "template not found",
		})
		return
	}

	// Check if new name conflicts with another template
	if tmpl.Name != name {
		for _, t := range templates {
			if t.Name == tmpl.Name {
				c.JSON(http.StatusConflict, gin.H{
					"error": "template with new name already exists",
				})
				return
			}
		}
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for actual config update logic
	a.logger.Info("template updated (config update needed)",
		zap.String("name", tmpl.Name))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Template updated successfully (config file update required)",
		"data":    tmpl,
	})
}

// DeleteTemplate deletes a template
// DELETE /api/v1/templates/:name
func (a *TemplatesAPI) DeleteTemplate(c *gin.Context) {
	name := c.Param("name")

	// Check if template exists
	templates := a.configProvider.GetTemplates()
	exists := false
	for _, t := range templates {
		if t.Name == name {
			exists = true
			break
		}
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "template not found",
		})
		return
	}

	// Check if any receivers reference this template
	receivers := a.configProvider.GetReceivers()
	receiversUsing := make([]string, 0)
	for _, r := range receivers {
		if r.Template == name {
			receiversUsing = append(receiversUsing, r.Name)
		}
	}

	if len(receiversUsing) > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"error":     "template is in use by receivers",
			"receivers": receiversUsing,
		})
		return
	}

	// Note: In a real implementation, you would update the config file
	// This is a placeholder for actual config update logic
	a.logger.Info("template deleted (config update needed)",
		zap.String("name", name))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Template deleted successfully (config file update required)",
	})
}

// PreviewTemplate renders a template with sample data
// POST /api/v1/templates/preview
func (a *TemplatesAPI) PreviewTemplate(c *gin.Context) {
	var req struct {
		Template types.Template `json:"template"`
		Data     interface{}   `json:"data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Validate template syntax
	if err := validateTemplate(req.Template.Content); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid template syntax",
			"details": err.Error(),
		})
		return
	}

	// Render template
	rendered, err := renderTemplate(req.Template.Content, req.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to render template",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"content": rendered,
		},
	})
}

// validateTemplate validates Go template syntax
func validateTemplate(content string) error {
	_, err := template.New("preview").Parse(content)
	return err
}

// renderTemplate renders a template with the given data
func renderTemplate(content string, data interface{}) (string, error) {
	tmpl, err := template.New("preview").Parse(content)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// GetSampleData returns sample data for template preview
// GET /api/v1/templates/sample-data
func (a *TemplatesAPI) GetSampleData(c *gin.Context) {
	sampleData := map[string]interface{}{
		"Alert": map[string]interface{}{
			"Status":  "firing",
			"Labels": map[string]string{
				"alertname":  "HighMemoryUsage",
				"instance":   "pod-123",
				"namespace":  "production",
				"severity":   "critical",
				"pod":        "my-app-7d8f4b5c9-x9k2l",
			},
			"Annotations": map[string]string{
				"summary":     "High memory usage detected",
				"description": "Memory usage is above 80% threshold",
			},
			"StartsAt":    time.Now().Add(-5 * time.Minute).Format(time.RFC3339),
			"EndsAt":      time.Now().Add(55 * time.Minute).Format(time.RFC3339),
			"Fingerprint":  "abc123def456",
		},
		"CommonLabels": map[string]string{
			"alertname":  "HighMemoryUsage",
			"namespace":  "production",
		},
		"CommonAnnotations": map[string]string{
			"summary": "High memory usage alert",
		},
		"Receiver": "production-alerts",
		"ExternalURL": "http://prometheus.example.com",
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   sampleData,
	})
}
