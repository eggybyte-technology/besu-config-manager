package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/eggybyte-technology/besu-config-generator/internal/config"
	"github.com/eggybyte-technology/besu-config-generator/internal/handlers"
	"github.com/eggybyte-technology/besu-config-generator/internal/k8s"
	"github.com/eggybyte-technology/besu-config-generator/internal/storage"
	"github.com/gin-gonic/gin"
)

func main() {
	var (
		port       = flag.String("port", "8080", "HTTP server port")
		namespace  = flag.String("namespace", "default", "Kubernetes namespace")
		kubeconfig = flag.String("kubeconfig", "", "Path to kubeconfig file")
	)
	flag.Parse()

	// Initialize configuration from environment variables and flags
	cfg := config.LoadConfig(*port, *namespace, *kubeconfig)

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	log.Printf("Starting besu-config-generator with configuration: %s", cfg.String())

	var storageBackend storage.Storage

	if cfg.IsKubernetesMode() {
		log.Printf("Running in Kubernetes mode")

		// Initialize Kubernetes client for ConfigMap storage
		k8sClient, err := k8s.NewClient(*kubeconfig)
		if err != nil {
			log.Printf("Warning: Failed to create Kubernetes client: %v", err)
			log.Printf("Falling back to mock storage for simulation")
			log.Printf("To run in true standalone mode, set RUN_MODE=standalone")

			// Use mock storage when Kubernetes is not available
			storageBackend = storage.NewMockStorage()
		} else {
			// Validate the specified namespace
			if err := k8sClient.ValidateNamespace(*namespace); err != nil {
				log.Printf("Warning: Namespace validation failed: %v", err)
				log.Printf("Proceeding anyway - namespace will be created if it doesn't exist")
			}

			// Initialize ConfigMap storage backend for Kubernetes environment
			storageBackend = storage.NewConfigMapStorage(k8sClient, *namespace)
			log.Printf("Using Kubernetes ConfigMap storage in namespace: %s", *namespace)
		}
	} else {
		log.Printf("Running in standalone mode")

		// Initialize filesystem storage backend for standalone/debug mode
		storageBackend = storage.NewFileSystemStorage(cfg.OutputDir)
		log.Printf("Using filesystem storage, output directory: %s", cfg.GetOutputPath())

		// Ensure output directory exists for standalone mode
		if err := os.MkdirAll(cfg.GetOutputPath(), 0755); err != nil {
			log.Fatalf("Failed to create output directory: %v", err)
		}
	}

	// Initialize HTTP handlers with configuration and storage backend
	handler := handlers.NewHandler(cfg, storageBackend)

	// Configure Gin web framework mode
	gin.SetMode(cfg.GinMode)
	r := gin.Default()

	// Add middleware for logging and recovery
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Add CORS middleware for development
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check endpoint for monitoring and load balancer health checks
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"mode":      cfg.RunMode,
			"version":   getVersion(),
			"timestamp": time.Now().UTC(),
		})
	})

	// System information endpoint
	r.GET("/info", func(c *gin.Context) {
		info := gin.H{
			"application": "besu-config-generator",
			"version":     getVersion(),
			"mode":        cfg.RunMode,
			"port":        cfg.Port,
			"ginMode":     cfg.GinMode,
		}

		if cfg.IsKubernetesMode() {
			info["namespace"] = cfg.Namespace
			info["inCluster"] = cfg.InCluster
		} else {
			info["outputDir"] = cfg.GetOutputPath()
		}

		c.JSON(http.StatusOK, info)
	})

	// Configuration generation API endpoints
	api := r.Group("/api/v1")
	{
		api.POST("/genesis", handler.GenerateGenesis)
		api.POST("/node-keys", handler.GenerateNodeKeys)
		api.POST("/bootnode-config", handler.GenerateBootnodeConfig)
		api.POST("/validator-config", handler.GenerateValidatorConfig)
		api.POST("/member-config", handler.GenerateMemberConfig)
		api.POST("/rpc-config", handler.GenerateRPCConfig)
		api.GET("/network-info", handler.GetNetworkInfo)
		api.POST("/scale-nodes", handler.ScaleNodes)
	}

	// Debug endpoints (only available in debug mode)
	if cfg.IsDebugMode() {
		debug := r.Group("/debug")
		{
			debug.GET("/config", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"config": cfg,
				})
			})

			debug.GET("/storage", func(c *gin.Context) {
				// If using mock storage, provide additional debug information
				if mockStorage, ok := storageBackend.(*storage.MockStorage); ok {
					c.JSON(http.StatusOK, gin.H{
						"type":      "mock",
						"genesis":   mockStorage.GetStoredGenesis() != "",
						"nodes":     len(mockStorage.GetStoredNodes()),
						"bootnodes": len(mockStorage.GetStoredBootnodes()),
					})
				} else {
					c.JSON(http.StatusOK, gin.H{
						"type": "filesystem",
						"path": cfg.GetOutputPath(),
					})
				}
			})
		}
	}

	// Print startup information
	printStartupInfo(cfg)

	log.Printf("Starting besu-config-generator server on %s", cfg.GetServerAddress())
	if err := r.Run(cfg.GetServerAddress()); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// getVersion returns the application version (can be set at build time)
func getVersion() string {
	if version := os.Getenv("VERSION"); version != "" {
		return version
	}
	return "dev"
}

// printStartupInfo displays useful information about the running configuration
func printStartupInfo(cfg *config.Config) {
	log.Printf("")
	log.Printf("==========================================")
	log.Printf("  Besu Config Generator Started")
	log.Printf("==========================================")
	log.Printf("Mode:           %s", cfg.RunMode)
	log.Printf("Port:           %s", cfg.Port)
	log.Printf("Gin Mode:       %s", cfg.GinMode)

	if cfg.IsKubernetesMode() {
		log.Printf("Namespace:      %s", cfg.Namespace)
		log.Printf("In Cluster:     %v", cfg.InCluster)
	} else {
		log.Printf("Output Dir:     %s", cfg.GetOutputPath())
	}

	log.Printf("")
	log.Printf("Available endpoints:")
	log.Printf("  Health:       http://localhost:%s/health", cfg.Port)
	log.Printf("  Info:         http://localhost:%s/info", cfg.Port)
	log.Printf("  API:          http://localhost:%s/api/v1/", cfg.Port)

	if cfg.IsDebugMode() {
		log.Printf("  Debug:        http://localhost:%s/debug/", cfg.Port)
	}

	log.Printf("")
	log.Printf("Example usage:")
	log.Printf("  curl http://localhost:%s/health", cfg.Port)
	log.Printf("  curl -X POST http://localhost:%s/api/v1/genesis \\", cfg.Port)
	log.Printf("    -H 'Content-Type: application/json' \\")
	log.Printf("    -d '{\"chainId\": 1337, \"consensus\": \"qbft\"}'")
	log.Printf("==========================================")
	log.Printf("")
}
