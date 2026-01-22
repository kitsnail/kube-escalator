package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/internal/metrics"
	"github.com/kitsnail/kube-escalator/internal/notifier"
	"github.com/kitsnail/kube-escalator/internal/router"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

// Server represents the HTTP server
type Server struct {
	config         *types.Config
	router         *router.Router
	notifier       notifier.Notifier
	templateEngine *notifier.TemplateEngine
	logger         *zap.Logger
	httpServer     *http.Server
}

// NewServer creates a new HTTP server
func NewServer(
	config *types.Config,
	alertRouter *router.Router,
	notif notifier.Notifier,
	templateEngine *notifier.TemplateEngine,
	logger *zap.Logger,
) *Server {
	return &Server{
		config:         config,
		router:         alertRouter,
		notifier:       notif,
		templateEngine: templateEngine,
		logger:         logger,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Middleware
	r.Use(gin.Recovery())
	r.Use(s.loggingMiddleware())

	// Routes
	r.POST("/api/v1/alerts", s.handleAlerts)
	r.GET("/healthz", s.handleHealthz)
	r.GET("/readyz", s.handleReadyz)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	addr := fmt.Sprintf(":%d", s.config.Server.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
	}

	s.logger.Info("starting HTTP server", zap.String("addr", addr))
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down HTTP server")
	return s.httpServer.Shutdown(ctx)
}

// handleAlerts handles incoming alert webhooks
func (s *Server) handleAlerts(c *gin.Context) {
	start := time.Now()
	defer func() {
		metrics.AlertProcessingDuration.WithLabelValues("alerts").Observe(time.Since(start).Seconds())
	}()

	var alertMsg types.AlertMessage
	if err := c.ShouldBindJSON(&alertMsg); err != nil {
		s.logger.Error("failed to parse alert message", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	s.logger.Info("received alerts",
		zap.Int("count", len(alertMsg.Alerts)),
		zap.String("status", alertMsg.Status))

	metrics.AlertsReceivedTotal.Add(float64(len(alertMsg.Alerts)))

	// Process each alert
	processed := 0
	for _, alert := range alertMsg.Alerts {
		if err := s.processAlert(alert); err != nil {
			s.logger.Error("failed to process alert",
				zap.String("alertname", alert.Labels["alertname"]),
				zap.Error(err))
			continue
		}
		processed++
	}

	c.JSON(http.StatusOK, types.AlertResponse{
		Status:    "success",
		Message:   "Alerts received and processed",
		Processed: processed,
	})
}

// processAlert processes a single alert
func (s *Server) processAlert(alert types.Alert) error {
	// Route the alert
	receiver, err := s.router.Route(alert)
	if err != nil {
		return fmt.Errorf("routing failed: %w", err)
	}

	// Find template
	var tmpl types.Template
	for _, t := range s.config.Templates {
		if t.Name == receiver.Template {
			tmpl = t
			break
		}
	}

	// Send notification
	if err := s.notifier.Send(alert, *receiver, tmpl); err != nil {
		return fmt.Errorf("notification failed: %w", err)
	}

	return nil
}

// handleHealthz handles health check requests
func (s *Server) handleHealthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// handleReadyz handles readiness check requests
func (s *Server) handleReadyz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// loggingMiddleware logs HTTP requests
func (s *Server) loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		s.logger.Info("http request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("duration", duration))
	}
}
