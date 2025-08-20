package handlers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
	"github.com/eggybyte-technology/besu-config-manager/internal/crypto"
	"github.com/eggybyte-technology/besu-config-manager/internal/genesis"
	"github.com/eggybyte-technology/besu-config-manager/internal/storage"
	"github.com/gin-gonic/gin"
)

// Handler holds the application configuration and storage backend
type Handler struct {
	config  *config.Config
	storage storage.Storage
}

// NewHandler creates a new handler instance
func NewHandler(cfg *config.Config, storage storage.Storage) *Handler {
	return &Handler{
		config:  cfg,
		storage: storage,
	}
}

// RegisterRoutes registers all the API routes for the service
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	// Add middleware for logging and recovery
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Add CORS middleware for development
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check endpoint for monitoring
	router.GET("/health", h.HealthCheck)

	// System information endpoint
	router.GET("/info", h.GetSystemInfo)

	// API v1 group
	api := router.Group("/api/v1")
	{
		// Original configuration generation endpoints
		api.POST("/genesis", h.GenerateGenesis)
		api.POST("/node-keys", h.GenerateNodeKeys)
		api.POST("/bootnode-config", h.GenerateBootnodeConfig)
		api.POST("/validator-config", h.GenerateValidatorConfig)
		api.POST("/member-config", h.GenerateMemberConfig)
		api.POST("/rpc-config", h.GenerateRPCConfig)
		api.GET("/network-info", h.GetNetworkInfo)
		api.POST("/scale-nodes", h.ScaleNodes)

		// NEW: Dynamic node management endpoints
		api.POST("/nodes/add", h.AddNode)
		api.POST("/nodes/remove", h.RemoveNode)
		api.GET("/topology", h.GetNetworkTopology)
		api.GET("/operations", h.GetNodeOperations)
		api.GET("/static-nodes", h.GetStaticNodes)
		api.GET("/impact", h.CalculateNetworkImpact)
	}

	// Debug endpoints (only available in debug mode)
	if h.config.IsDebugMode() {
		debug := router.Group("/debug")
		{
			debug.GET("/config", h.GetDebugConfig)
			debug.GET("/storage", h.GetDebugStorage)
			debug.GET("/default-genesis", h.GetDefaultGenesis)
		}
	}
}

// HealthCheck returns the health status of the service
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"mode":      h.config.RunMode,
		"version":   getVersion(),
		"timestamp": time.Now().UTC(),
	})
}

// GetSystemInfo returns system and configuration information
func (h *Handler) GetSystemInfo(c *gin.Context) {
	h.config.Logger.Info("System info endpoint called")

	info := gin.H{
		"application": "besu-config-manager",
		"version":     getVersion(),
		"mode":        h.config.RunMode,
		"port":        h.config.Port,
		"ginMode":     h.config.GinMode,
	}

	if h.config.IsKubernetesMode() {
		info["namespace"] = h.config.Namespace
		info["inCluster"] = h.config.InCluster
	} else {
		info["outputDir"] = h.config.GetOutputPath()
	}

	c.JSON(http.StatusOK, info)
}

// GetDebugConfig returns the current application configuration
func (h *Handler) GetDebugConfig(c *gin.Context) {
	h.config.Logger.Info("Debug config endpoint called")
	c.JSON(http.StatusOK, gin.H{
		"config": h.config,
	})
}

// GetDebugStorage returns information about the storage backend
func (h *Handler) GetDebugStorage(c *gin.Context) {
	h.config.Logger.Info("Debug storage endpoint called")
	// In a real application, you might want to provide more detailed storage info
	// For now, we just indicate the storage type based on run mode
	storageType := "kubernetes"
	if h.config.IsStandaloneMode() {
		storageType = "filesystem"
	}

	c.JSON(http.StatusOK, gin.H{
		"type": storageType,
		"path": h.config.GetOutputPath(),
	})
}

// GetDefaultGenesis returns the default genesis configuration
func (h *Handler) GetDefaultGenesis(c *gin.Context) {
	h.config.Logger.Info("Default genesis endpoint called")
	c.JSON(http.StatusOK, config.DefaultGenesisConfig())
}

// GenerateGenesis handles genesis generation requests
func (h *Handler) GenerateGenesis(c *gin.Context) {
	startTime := time.Now()
	h.config.Logger.Info("Genesis generation request received")

	var req config.GenesisConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		h.config.Logger.Error("Invalid genesis request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	h.config.Logger.Debug("Deserialized genesis request: %+v", req)
	bindingTime := time.Since(startTime)
	h.config.Logger.Debug("JSON binding took: %v", bindingTime)

	h.config.Logger.Debug("Genesis request validation started for chainId: %d", req.ChainID)
	// Validate genesis configuration
	if err := genesis.ValidateGenesis(&req); err != nil {
		h.config.Logger.Error("Genesis validation failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
		return
	}

	validationTime := time.Since(startTime) - bindingTime
	h.config.Logger.Debug("Validation took: %v", validationTime)

	h.config.Logger.Debug("Genesis generation started for consensus: %s", req.Consensus)
	// Generate genesis from request
	gen, err := genesis.GenerateGenesis(&req)
	if err != nil {
		h.config.Logger.Error("Failed to generate genesis: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate genesis", "details": err.Error()})
		return
	}

	generationTime := time.Since(startTime) - bindingTime - validationTime
	h.config.Logger.Debug("Genesis generation took: %v", generationTime)

	// Convert genesis to JSON
	genesisJSON, err := gen.ToJSON()
	if err != nil {
		h.config.Logger.Error("Failed to marshal genesis to JSON: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal genesis JSON", "details": err.Error()})
		return
	}

	marshalTime := time.Since(startTime) - bindingTime - validationTime - generationTime
	h.config.Logger.Debug("JSON marshaling took: %v", marshalTime)

	// Store genesis
	h.config.Logger.Debug("Storing genesis configuration")
	if err := h.storage.StoreGenesis(genesisJSON); err != nil {
		h.config.Logger.Error("Failed to store genesis: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store genesis", "details": err.Error()})
		return
	}

	totalTime := time.Since(startTime)
	storageTime := totalTime - bindingTime - validationTime - generationTime - marshalTime
	h.config.Logger.Debug("Storage operation took: %v", storageTime)

	h.config.Logger.Info("Genesis generated and stored successfully for chainId: %d (total time: %v)", req.ChainID, totalTime)
	c.JSON(http.StatusOK, gin.H{
		"message":   "Genesis generated and stored successfully",
		"genesis":   gen,
		"timestamp": time.Now().UTC(),
		"stats": gin.H{
			"totalTime":      totalTime.String(),
			"bindingTime":    bindingTime.String(),
			"validationTime": validationTime.String(),
			"generationTime": generationTime.String(),
			"marshalTime":    marshalTime.String(),
			"storageTime":    storageTime.String(),
		},
	})
}

// GenerateNodeKeys handles node key generation requests
func (h *Handler) GenerateNodeKeys(c *gin.Context) {
	h.config.Logger.Info("Node key generation request received")
	nodeType := c.PostForm("nodeType")
	nodeName := c.PostForm("nodeName")

	if nodeType == "" || nodeName == "" {
		h.config.Logger.Error("Invalid node key request: nodeType and nodeName are required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "nodeType and nodeName are required"})
		return
	}

	h.config.Logger.Debug("Generating keys for node %s of type %s", nodeName, nodeType)
	// Generate key pair
	keyPair, err := crypto.GenerateKeyPair()
	if err != nil {
		h.config.Logger.Error("Failed to generate key pair: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate key pair", "details": err.Error()})
		return
	}

	h.config.Logger.Info("Successfully generated keys for node %s", nodeName)
	c.JSON(http.StatusOK, gin.H{
		"nodeType":   nodeType,
		"nodeName":   nodeName,
		"privateKey": keyPair.PrivateKey,
		"publicKey":  keyPair.PublicKey,
		"address":    keyPair.Address,
		"timestamp":  time.Now().UTC(),
	})
}

// GenerateBootnodeConfig handles bootnode configuration generation
func (h *Handler) GenerateBootnodeConfig(c *gin.Context) {
	h.config.Logger.Info("Bootnode configuration request received")
	var req struct {
		NodeName string `json:"nodeName"`
		Count    int    `json:"count"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.config.Logger.Error("Invalid bootnode config request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	if req.Count <= 0 {
		h.config.Logger.Error("Invalid count for bootnodes: %d", req.Count)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Count must be positive"})
		return
	}

	h.config.Logger.Debug("Generating %d bootnodes with prefix %s", req.Count, req.NodeName)
	var bootnodes []string
	var nodeConfigs []*config.NodeConfig
	for i := 0; i < req.Count; i++ {
		nodeName := fmt.Sprintf("%s-%d", req.NodeName, i)
		h.config.Logger.Debug("Generating bootnode %s", nodeName)
		nodeConfig, err := h.generateAndStoreNode("bootnode", nodeName, nil)
		if err != nil {
			h.config.Logger.Error("Failed to generate bootnode %s: %v", nodeName, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate bootnode %s", nodeName), "details": err.Error()})
			return
		}
		bootnodes = append(bootnodes, nodeConfig.Enode)
		nodeConfigs = append(nodeConfigs, nodeConfig)
	}

	// Store bootnode enodes
	h.config.Logger.Debug("Storing bootnode enode list")
	if err := h.storage.StoreBootnodes(bootnodes); err != nil {
		h.config.Logger.Error("Failed to store bootnodes: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store bootnodes", "details": err.Error()})
		return
	}

	h.config.Logger.Info("Successfully generated and stored %d bootnodes", req.Count)
	c.JSON(http.StatusOK, gin.H{
		"message":     "Bootnode configurations generated successfully",
		"bootnodes":   bootnodes,
		"nodeConfigs": nodeConfigs,
		"timestamp":   time.Now().UTC(),
	})
}

// GenerateValidatorConfig handles validator configuration generation
func (h *Handler) GenerateValidatorConfig(c *gin.Context) {
	h.config.Logger.Info("Validator configuration request received")
	var req struct {
		NodeName  string   `json:"nodeName"`
		Count     int      `json:"count"`
		Bootnodes []string `json:"bootnodes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.config.Logger.Error("Invalid validator config request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	if req.Count <= 0 {
		h.config.Logger.Error("Invalid count for validators: %d", req.Count)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Count must be positive"})
		return
	}

	// If bootnodes are not provided, try to get them from storage
	if len(req.Bootnodes) == 0 {
		h.config.Logger.Debug("Bootnodes not provided, attempting to retrieve from storage")
		networkInfo, err := h.storage.GetNetworkInfo()
		if err == nil && len(networkInfo.Bootnodes) > 0 {
			for _, bn := range networkInfo.Bootnodes {
				req.Bootnodes = append(req.Bootnodes, bn.Enode)
			}
			h.config.Logger.Debug("Found %d bootnodes in storage", len(req.Bootnodes))
		} else {
			h.config.Logger.Warn("No bootnodes found in storage, proceeding without them")
		}
	}

	h.config.Logger.Debug("Generating %d validators with prefix %s", req.Count, req.NodeName)
	var nodeConfigs []*config.NodeConfig
	for i := 0; i < req.Count; i++ {
		nodeName := fmt.Sprintf("%s-%d", req.NodeName, i)
		h.config.Logger.Debug("Generating validator %s", nodeName)
		nodeConfig, err := h.generateAndStoreNode("validator", nodeName, req.Bootnodes)
		if err != nil {
			h.config.Logger.Error("Failed to generate validator %s: %v", nodeName, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate validator %s", nodeName), "details": err.Error()})
			return
		}
		nodeConfigs = append(nodeConfigs, nodeConfig)
	}

	h.config.Logger.Info("Successfully generated and stored %d validators", req.Count)
	c.JSON(http.StatusOK, gin.H{
		"message":     "Validator configurations generated successfully",
		"nodeConfigs": nodeConfigs,
		"timestamp":   time.Now().UTC(),
	})
}

// GenerateMemberConfig handles member node configuration generation
func (h *Handler) GenerateMemberConfig(c *gin.Context) {
	h.config.Logger.Info("Member configuration request received")
	var req struct {
		NodeName  string   `json:"nodeName"`
		Count     int      `json:"count"`
		Bootnodes []string `json:"bootnodes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.config.Logger.Error("Invalid member config request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	if req.Count <= 0 {
		h.config.Logger.Error("Invalid count for members: %d", req.Count)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Count must be positive"})
		return
	}

	// If bootnodes are not provided, try to get them from storage
	if len(req.Bootnodes) == 0 {
		h.config.Logger.Debug("Bootnodes not provided, attempting to retrieve from storage")
		networkInfo, err := h.storage.GetNetworkInfo()
		if err == nil && len(networkInfo.Bootnodes) > 0 {
			for _, bn := range networkInfo.Bootnodes {
				req.Bootnodes = append(req.Bootnodes, bn.Enode)
			}
			h.config.Logger.Debug("Found %d bootnodes in storage", len(req.Bootnodes))
		} else {
			h.config.Logger.Warn("No bootnodes found in storage, proceeding without them")
		}
	}

	h.config.Logger.Debug("Generating %d members with prefix %s", req.Count, req.NodeName)
	var nodeConfigs []*config.NodeConfig
	for i := 0; i < req.Count; i++ {
		nodeName := fmt.Sprintf("%s-%d", req.NodeName, i)
		h.config.Logger.Debug("Generating member %s", nodeName)
		nodeConfig, err := h.generateAndStoreNode("member", nodeName, req.Bootnodes)
		if err != nil {
			h.config.Logger.Error("Failed to generate member %s: %v", nodeName, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate member %s", nodeName), "details": err.Error()})
			return
		}
		nodeConfigs = append(nodeConfigs, nodeConfig)
	}

	h.config.Logger.Info("Successfully generated and stored %d members", req.Count)
	c.JSON(http.StatusOK, gin.H{
		"message":     "Member configurations generated successfully",
		"nodeConfigs": nodeConfigs,
		"timestamp":   time.Now().UTC(),
	})
}

// GenerateRPCConfig handles RPC node configuration generation
func (h *Handler) GenerateRPCConfig(c *gin.Context) {
	h.config.Logger.Info("RPC configuration request received")
	var req struct {
		NodeName  string   `json:"nodeName"`
		Count     int      `json:"count"`
		Bootnodes []string `json:"bootnodes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.config.Logger.Error("Invalid RPC config request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	if req.Count <= 0 {
		h.config.Logger.Error("Invalid count for RPC nodes: %d", req.Count)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Count must be positive"})
		return
	}

	// If bootnodes are not provided, try to get them from storage
	if len(req.Bootnodes) == 0 {
		h.config.Logger.Debug("Bootnodes not provided, attempting to retrieve from storage")
		networkInfo, err := h.storage.GetNetworkInfo()
		if err == nil && len(networkInfo.Bootnodes) > 0 {
			for _, bn := range networkInfo.Bootnodes {
				req.Bootnodes = append(req.Bootnodes, bn.Enode)
			}
			h.config.Logger.Debug("Found %d bootnodes in storage", len(req.Bootnodes))
		} else {
			h.config.Logger.Warn("No bootnodes found in storage, proceeding without them")
		}
	}

	h.config.Logger.Debug("Generating %d RPC nodes with prefix %s", req.Count, req.NodeName)
	var nodeConfigs []*config.NodeConfig
	for i := 0; i < req.Count; i++ {
		nodeName := fmt.Sprintf("%s-%d", req.NodeName, i)
		h.config.Logger.Debug("Generating RPC node %s", nodeName)
		nodeConfig, err := h.generateAndStoreNode("rpc", nodeName, req.Bootnodes)
		if err != nil {
			h.config.Logger.Error("Failed to generate RPC node %s: %v", nodeName, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate RPC node %s", nodeName), "details": err.Error()})
			return
		}
		nodeConfigs = append(nodeConfigs, nodeConfig)
	}

	h.config.Logger.Info("Successfully generated and stored %d RPC nodes", req.Count)
	c.JSON(http.StatusOK, gin.H{
		"message":     "RPC configurations generated successfully",
		"nodeConfigs": nodeConfigs,
		"timestamp":   time.Now().UTC(),
	})
}

// GetNetworkInfo handles network information requests
func (h *Handler) GetNetworkInfo(c *gin.Context) {
	h.config.Logger.Info("Network info request received")
	networkInfo, err := h.storage.GetNetworkInfo()
	if err != nil {
		h.config.Logger.Error("Failed to get network info: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get network info", "details": err.Error()})
		return
	}

	h.config.Logger.Info("Successfully retrieved network info")
	c.JSON(http.StatusOK, networkInfo)
}

// ScaleNodes handles node scaling requests
func (h *Handler) ScaleNodes(c *gin.Context) {
	h.config.Logger.Info("Node scaling request received")
	var req config.ScaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.config.Logger.Error("Invalid scale request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	if req.Count <= 0 {
		h.config.Logger.Error("Invalid count for scaling: %d", req.Count)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Count must be positive"})
		return
	}

	h.config.Logger.Debug("Scaling %d nodes of type %s", req.Count, req.NodeType)
	networkInfo, err := h.storage.GetNetworkInfo()
	if err != nil {
		h.config.Logger.Error("Failed to get network info for scaling: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get network info for scaling", "details": err.Error()})
		return
	}

	var bootnodes []string
	if len(networkInfo.Bootnodes) > 0 {
		for _, bn := range networkInfo.Bootnodes {
			bootnodes = append(bootnodes, bn.Enode)
		}
		h.config.Logger.Debug("Using %d existing bootnodes for scaled nodes", len(bootnodes))
	} else {
		h.config.Logger.Warn("No bootnodes found in network, scaled nodes will have no bootnodes")
	}

	var nodeConfigs []*config.NodeConfig
	for i := 0; i < req.Count; i++ {
		// Determine node index based on existing nodes of the same type
		var nodeIndex int
		switch req.NodeType {
		case "validator":
			nodeIndex = len(networkInfo.Validators) + i
		case "member":
			nodeIndex = len(networkInfo.Members) + i
		case "rpc":
			nodeIndex = len(networkInfo.RPCNodes) + i
		case "bootnode":
			nodeIndex = len(networkInfo.Bootnodes) + i
		default:
			h.config.Logger.Error("Unsupported node type for scaling: %s", req.NodeType)
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Unsupported node type: %s", req.NodeType)})
			return
		}

		nodeName := fmt.Sprintf("%s-%d", req.NodeType, nodeIndex)
		h.config.Logger.Debug("Generating scaled node %s", nodeName)
		nodeConfig, err := h.generateAndStoreNode(req.NodeType, nodeName, bootnodes)
		if err != nil {
			h.config.Logger.Error("Failed to generate scaled node %s: %v", nodeName, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate scaled node %s", nodeName), "details": err.Error()})
			return
		}
		nodeConfigs = append(nodeConfigs, nodeConfig)
	}

	h.config.Logger.Info("Successfully scaled %d %s nodes", req.Count, req.NodeType)
	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Successfully scaled %d %s nodes", req.Count, req.NodeType),
		"nodeConfigs": nodeConfigs,
		"timestamp":   time.Now().UTC(),
	})
}

// generateAndStoreNode is a helper function to generate and store a node configuration
func (h *Handler) generateAndStoreNode(nodeType, nodeName string, bootnodes []string) (*config.NodeConfig, error) {
	h.config.Logger.Debug("Starting node generation for %s-%s", nodeType, nodeName)

	h.config.Logger.Debug("Generating key pair for node %s", nodeName)
	keyPair, err := crypto.GenerateKeyPair()
	if err != nil {
		h.config.Logger.Error("Key pair generation failed for %s: %v", nodeName, err)
		return nil, fmt.Errorf("key pair generation failed: %v", err)
	}
	h.config.Logger.Debug("Key pair generated successfully for %s (address: %s)", nodeName, keyPair.Address)

	// For now, let's assume a simple naming convention for host
	host := fmt.Sprintf("besu-%s-%s", nodeType, nodeName)
	h.config.Logger.Debug("Generating enode for %s with host %s", nodeName, host)
	enode := crypto.GenerateEnode(keyPair.PublicKey, host, 30303)
	h.config.Logger.Debug("Enode generated for %s: %s", nodeName, enode[:50]+"...")

	nodeConfig := &config.NodeConfig{
		NodeType:    nodeType,
		NodeName:    nodeName,
		PrivateKey:  keyPair.PrivateKey,
		PublicKey:   keyPair.PublicKey,
		Address:     keyPair.Address,
		Enode:       enode,
		IsValidator: nodeType == "validator",
		Bootnodes:   bootnodes,
		Config:      config.DefaultNodeConfig(nodeType, nodeName),
	}

	h.config.Logger.Debug("Storing node configuration for %s-%s", nodeType, nodeName)
	if err := h.storage.StoreNodeConfig(nodeConfig); err != nil {
		h.config.Logger.Error("Failed to store node config for %s-%s: %v", nodeType, nodeName, err)
		return nil, fmt.Errorf("failed to store node config: %v", err)
	}
	h.config.Logger.Debug("Node configuration stored successfully for %s-%s", nodeType, nodeName)

	return nodeConfig, nil
}

// Helper to get version string
func getVersion() string {
	if version := os.Getenv("VERSION"); version != "" {
		return version
	}
	return "dev"
}
