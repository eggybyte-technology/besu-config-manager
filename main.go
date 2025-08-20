package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
	"github.com/eggybyte-technology/besu-config-manager/internal/handlers"
	"github.com/eggybyte-technology/besu-config-manager/internal/k8s"
	"github.com/eggybyte-technology/besu-config-manager/internal/logger"
	"github.com/eggybyte-technology/besu-config-manager/internal/storage"
	"github.com/gin-gonic/gin"
)

// Global variables for version and build information
var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig("8080", "default", "")

	// Initialize logger
	logger.Init(cfg.LogLevel, cfg.LogFormat)
	cfg.Logger = logger.Log

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		logger.Log.Fatal("Configuration validation failed: %v", err)
	}

	// Print startup information
	printStartupInfo(cfg)

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	// Create storage backend
	var storageBackend storage.Storage
	// var err error

	if cfg.IsStandaloneMode() {
		logger.Log.Info("Running in standalone mode with filesystem storage")
		storageBackend = storage.NewFileSystemStorage(cfg.GetOutputPath())
	} else if cfg.IsKubernetesMode() {
		logger.Log.Info("Running in Kubernetes mode with ConfigMap storage")
		k8sClient, err := k8s.NewClient(cfg.KubeConfig)
		if err != nil {
			logger.Log.Fatal("Failed to create Kubernetes client: %v", err)
		}

		if err := k8sClient.TestConnection(); err != nil {
			logger.Log.Fatal("Failed to connect to Kubernetes cluster: %v", err)
		}
		logger.Log.Info("Successfully connected to Kubernetes cluster (version: %s)", k8sClient.GetServerVersion())

		storageBackend = storage.NewConfigMapStorage(k8sClient, cfg.Namespace)
	} else {
		logger.Log.Fatal("Invalid run mode specified: %s", cfg.RunMode)
	}

	// Create Gin router
	router := gin.Default()
	handler := handlers.NewHandler(cfg, storageBackend)
	handler.RegisterRoutes(router)

	// Create HTTP server
	srv := &http.Server{
		Addr:           cfg.GetServerAddress(),
		Handler:        router,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1MB
	}

	// Start server in a goroutine
	go func() {
		logger.Log.Info("Starting server on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Info("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the requests it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("Server forced to shutdown: %v", err)
	}

	logger.Log.Info("Server exiting")
}

func getVersion() string {
	return fmt.Sprintf("%s", Version)
}

func printStartupInfo(cfg *config.Config) {
	logger.Log.Info("Besu Config Manager")
	logger.Log.Info("---------------------")
	logger.Log.Info("Version: %s", getVersion())
	logger.Log.Info("Run Mode: %s", cfg.RunMode)
	logger.Log.Info("Log Level: %s", cfg.LogLevel)
	logger.Log.Info("Server Port: %s", cfg.Port)

	if cfg.IsStandaloneMode() {
		logger.Log.Info("Output Directory: %s", cfg.GetOutputPath())
	} else if cfg.IsKubernetesMode() {
		logger.Log.Info("Kubernetes Namespace: %s", cfg.Namespace)
	}
	logger.Log.Info("---------------------")
}
