package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kitsnail/kube-escalator/internal/config"
	"github.com/kitsnail/kube-escalator/internal/notifier"
	"github.com/kitsnail/kube-escalator/internal/router"
	"github.com/kitsnail/kube-escalator/internal/server"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	configPath = flag.String("config", "/etc/kube-escalator/config.yaml", "path to configuration file")
)

func main() {
	flag.Parse()

	// Initialize logger (placeholder, will be reconfigured based on config)
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	logger.Info("kube-escalator starting", zap.String("config", *configPath))

	// Load configuration
	loader := config.NewLoader(*configPath)
	cfg, err := loader.Load()
	if err != nil {
		logger.Fatal("failed to load configuration", zap.Error(err))
	}

	// Reconfigure logger based on config
	logger = initLogger(cfg)
	defer logger.Sync()

	logger.Info("configuration loaded successfully")

	// Initialize template engine
	templateEngine, err := notifier.NewTemplateEngine(cfg.Templates)
	if err != nil {
		logger.Fatal("failed to initialize template engine", zap.Error(err))
	}

	// Initialize notifier (Feishu only in Phase 1)
	feishuNotifier := notifier.NewFeishuNotifier(templateEngine, logger)

	// Initialize router
	alertRouter := router.NewRouter(cfg.Routes, cfg.Receivers, logger)

	// Initialize server
	srv := server.NewServer(cfg, alertRouter, feishuNotifier, templateEngine, logger)

	// Start server in a goroutine
	go func() {
		if err := srv.Start(); err != nil {
			logger.Fatal("server failed to start", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("server forced to shutdown", zap.Error(err))
	}

	logger.Info("server stopped")
}

// initLogger initializes logger based on configuration
func initLogger(cfg *types.Config) *zap.Logger {
	var zapConfig zap.Config

	if cfg.Log.Format == "console" {
		zapConfig = zap.NewDevelopmentConfig()
		zapConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		zapConfig = zap.NewProductionConfig()
	}

	// Set log level
	switch cfg.Log.Level {
	case "debug":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		zapConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	logger, err := zapConfig.Build()
	if err != nil {
		panic(err)
	}

	return logger
}
