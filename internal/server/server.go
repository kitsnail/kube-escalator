package server

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kitsnail/kube-escalator/internal/metrics"
	"github.com/kitsnail/kube-escalator/internal/notifier"
	"github.com/kitsnail/kube-escalator/internal/processor"
	"github.com/kitsnail/kube-escalator/internal/router"
	"github.com/kitsnail/kube-escalator/internal/server/web"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

// Server represents the HTTP server
type Server struct {
	config             *types.Config
	router             *router.Router
	notifierManager    *notifier.Manager
	deduplicator       *processor.Deduplicator
	silencer           *processor.Silencer
	inhibitor          *processor.Inhibitor
	escalationManager  *processor.EscalationManager
	logger             *zap.Logger
	httpServer         *http.Server
}

// NewServer creates a new HTTP server
func NewServer(
	config *types.Config,
	alertRouter *router.Router,
	notifierManager *notifier.Manager,
	deduplicator *processor.Deduplicator,
	silencer *processor.Silencer,
	inhibitor *processor.Inhibitor,
	escalationManager *processor.EscalationManager,
	logger *zap.Logger,
) *Server {
	srv := &Server{
		config:          config,
		router:          alertRouter,
		notifierManager: notifierManager,
		deduplicator:    deduplicator,
		silencer:        silencer,
		inhibitor:       inhibitor,
		logger:          logger,
	}

	// Initialize escalation manager with callback if configured
	hasEscalations := false
	for _, route := range config.Routes {
		if len(route.Escalations) > 0 {
			hasEscalations = true
			break
		}
	}

	if hasEscalations {
		srv.escalationManager = processor.NewEscalationManager(
			func(alert types.Alert, receiverName string) error {
				// Find receiver config
				var receiver *types.Receiver
				for _, r := range config.Receivers {
					if r.Name == receiverName {
						receiver = &r
						break
					}
				}
				if receiver == nil {
					return fmt.Errorf("escalation receiver %s not found", receiverName)
				}

				// Find template
				var tmpl types.Template
				for _, t := range config.Templates {
					if t.Name == receiver.Template {
						tmpl = t
						break
					}
				}

				// Send escalated notification
				return srv.notifierManager.Send(alert, *receiver, tmpl)
			},
			logger,
		)
	}

	return srv
}

// Start starts the HTTP server
func (s *Server) Start() error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Disable Gin's redirect behavior
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false

	// Middleware
	r.Use(gin.Recovery())
	r.Use(s.loggingMiddleware())

	// API Routes
	apiV1 := r.Group("/api/v1")
	{
		apiV1.POST("/alerts", s.handleAlerts)
	}

	// Health and Metrics
	r.GET("/healthz", s.handleHealthz)
	r.GET("/readyz", s.handleReadyz)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Web UI
	if staticFS, err := web.GetFS(); err == nil {
		s.logger.Info("serving web UI", zap.Bool("embedded", web.IsEmbedded()))

		// Verify index.html exists
		if _, err := staticFS.Open("index.html"); err != nil {
			s.logger.Error("index.html not found in embedded filesystem", zap.Error(err))
		} else {
			s.logger.Info("index.html successfully found in embedded filesystem")
		}

		// Serve Next.js static assets
		nextFS, _ := fs.Sub(staticFS, "_next")
		r.GET("/_next/*filepath", func(c *gin.Context) {
			// Strip /_next prefix
			filepath := c.Param("filepath")
			c.FileFromFS(filepath, http.FS(nextFS))
		})

		// Serve static files via NoRoute (must be registered after all other routes)
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path

			// Skip API routes
			if len(path) >= 4 && path[:4] == "/api" {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}

			filepath := path[1:] // Remove leading /
			if filepath == "" {
				filepath = "index.html"
			}

			// Helper to get extension safely
			getExt := func(p string) string {
				if len(p) < 5 {
					return ""
				}
				for i := len(p) - 1; i >= 0; i-- {
					if p[i] == '.' {
						return p[i:]
					}
				}
				return ""
			}

			// Try to open file
			file, err := staticFS.Open(filepath)
			if err != nil {
				// For HTML routes that don't exist, try appending .html
				if _, statErr := staticFS.Open(filepath + ".html"); statErr == nil {
					file, err = staticFS.Open(filepath + ".html")
				}
				if err != nil {
					c.String(http.StatusNotFound, "404 page not found")
					return
				}
			}
			defer file.Close()

			stat, err := file.Stat()
			if err != nil {
				c.String(http.StatusInternalServerError, "500 internal server error")
				return
			}

			// Determine content type
			ct := "application/octet-stream"
			ext := getExt(filepath)
			switch ext {
			case ".html", ".htm":
				ct = "text/html; charset=utf-8"
			case ".js", ".mjs":
				ct = "text/javascript; charset=utf-8"
			case ".css":
				ct = "text/css; charset=utf-8"
			case ".ico":
				ct = "image/x-icon"
			case ".svg":
				ct = "image/svg+xml"
			case ".woff", ".woff2":
				ct = "font/woff2"
			case ".ttf":
				ct = "font/ttf"
			case ".json":
				ct = "application/json"
			case ".txt":
				ct = "text/plain; charset=utf-8"
			}

			c.DataFromReader(http.StatusOK, stat.Size(), ct, file, nil)
		})
	} else {
		s.logger.Warn("web UI not available", zap.Error(err))
	}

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
	// Phase 2: Check deduplication
	if s.deduplicator != nil && !s.deduplicator.ShouldProcess(alert) {
		s.logger.Debug("alert deduplicated",
			zap.String("alertname", alert.Labels["alertname"]),
			zap.String("fingerprint", alert.Fingerprint))
		return nil
	}

	// Phase 3: Check if alert should be silenced
	if s.silencer != nil {
		silenced, rule := s.silencer.ShouldSilence(alert)
		if silenced {
			s.logger.Info("alert silenced",
				zap.String("alertname", alert.Labels["alertname"]),
				zap.String("silence_rule", rule))
			return nil
		}
	}

	// Phase 3: Check if alert should be inhibited
	if s.inhibitor != nil {
		inhibited, reason := s.inhibitor.ShouldInhibit(alert)
		if inhibited {
			s.logger.Info("alert inhibited",
				zap.String("alertname", alert.Labels["alertname"]),
				zap.String("reason", reason))
			return nil
		}

		// Register this alert for potential inhibition of future alerts
		s.inhibitor.RegisterAlert(alert, alert.Fingerprint)
	}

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

	// Send notification using manager
	if err := s.notifierManager.Send(alert, *receiver, tmpl); err != nil {
		return fmt.Errorf("notification failed: %w", err)
	}

	// Phase 3: Track alert for escalation if configured
	if s.escalationManager != nil {
		// Find matching route with escalations
		for _, route := range s.config.Routes {
			if len(route.Escalations) > 0 && route.Receiver == receiver.Name {
				// Use alert fingerprint for tracking
				fingerprint := alert.Fingerprint
				if fingerprint == "" {
					// Generate a simple fingerprint if not present
					fingerprint = fmt.Sprintf("%s-%s", alert.Labels["alertname"], alert.Labels["instance"])
				}
				s.escalationManager.TrackAlert(alert, fingerprint, route.Escalations)
				break
			}
		}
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
