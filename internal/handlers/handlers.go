package handlers

import (
	"fmt"
	"net/http"

	"github.com/eggybyte-technology/besu-config-generator/internal/config"
	"github.com/eggybyte-technology/besu-config-generator/internal/crypto"
	"github.com/eggybyte-technology/besu-config-generator/internal/genesis"
	"github.com/eggybyte-technology/besu-config-generator/internal/storage"
	"github.com/gin-gonic/gin"
)

// Handler contains the HTTP handlers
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

// GenerateGenesis handles genesis generation requests
func (h *Handler) GenerateGenesis(c *gin.Context) {
	var req config.GenesisConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		// Use default config if no request body
		req = *config.DefaultGenesisConfig()
	}

	// Generate genesis
	gen, err := genesis.GenerateGenesis(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate genesis: %v", err)})
		return
	}

	// Convert to JSON
	genesisJSON, err := gen.ToJSON()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to convert genesis to JSON: %v", err)})
		return
	}

	// Store in ConfigMap
	if err := h.storage.StoreGenesis(genesisJSON); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to store genesis: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Genesis generated and stored successfully",
		"genesis": gen,
	})
}

// GenerateNodeKeys handles node key generation requests
func (h *Handler) GenerateNodeKeys(c *gin.Context) {
	nodeType := c.PostForm("nodeType")
	nodeName := c.PostForm("nodeName")

	if nodeType == "" || nodeName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nodeType and nodeName are required"})
		return
	}

	// Generate key pair
	keyPair, err := crypto.GenerateKeyPair()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate keys: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"nodeType":   nodeType,
		"nodeName":   nodeName,
		"privateKey": keyPair.PrivateKey,
		"publicKey":  keyPair.PublicKey,
		"address":    keyPair.Address,
	})
}

// GenerateBootnodeConfig handles bootnode configuration generation
func (h *Handler) GenerateBootnodeConfig(c *gin.Context) {
	var req struct {
		NodeName string `json:"nodeName"`
		Count    int    `json:"count"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		req.NodeName = "bootnode"
		req.Count = 1
	}

	var bootnodes []string
	var nodeConfigs []config.NodeConfig

	for i := 0; i < req.Count; i++ {
		nodeName := fmt.Sprintf("%s-%d", req.NodeName, i)

		// Generate key pair
		keyPair, err := crypto.GenerateKeyPair()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate keys for %s: %v", nodeName, err)})
			return
		}

		// Generate enode
		serviceName := fmt.Sprintf("besu-%s", nodeName)
		enode := crypto.GenerateEnode(keyPair.PublicKey, serviceName, 30303)
		bootnodes = append(bootnodes, enode)

		// Create node config
		nodeConfig := &config.NodeConfig{
			NodeType:    "bootnode",
			NodeName:    nodeName,
			PrivateKey:  keyPair.PrivateKey,
			PublicKey:   keyPair.PublicKey,
			Address:     keyPair.Address,
			Enode:       enode,
			IsValidator: false,
			Bootnodes:   []string{}, // Bootnodes don't need other bootnodes
			Config:      config.DefaultNodeConfig("bootnode", nodeName),
		}

		nodeConfigs = append(nodeConfigs, *nodeConfig)

		// Store node config
		if err := h.storage.StoreNodeConfig(nodeConfig); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to store config for %s: %v", nodeName, err)})
			return
		}
	}

	// Store bootnodes list
	if err := h.storage.StoreBootnodes(bootnodes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to store bootnodes: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Bootnode configurations generated successfully",
		"bootnodes":   bootnodes,
		"nodeConfigs": nodeConfigs,
	})
}

// GenerateValidatorConfig handles validator configuration generation
func (h *Handler) GenerateValidatorConfig(c *gin.Context) {
	var req struct {
		NodeName  string   `json:"nodeName"`
		Count     int      `json:"count"`
		Bootnodes []string `json:"bootnodes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if req.NodeName == "" {
		req.NodeName = "validator"
	}
	if req.Count == 0 {
		req.Count = 1
	}

	var nodeConfigs []config.NodeConfig

	for i := 0; i < req.Count; i++ {
		nodeName := fmt.Sprintf("%s-%d", req.NodeName, i)

		// Generate key pair
		keyPair, err := crypto.GenerateKeyPair()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate keys for %s: %v", nodeName, err)})
			return
		}

		// Generate enode
		serviceName := fmt.Sprintf("besu-%s", nodeName)
		enode := crypto.GenerateEnode(keyPair.PublicKey, serviceName, 30303)

		// Create node config
		nodeConfig := &config.NodeConfig{
			NodeType:    "validator",
			NodeName:    nodeName,
			PrivateKey:  keyPair.PrivateKey,
			PublicKey:   keyPair.PublicKey,
			Address:     keyPair.Address,
			Enode:       enode,
			IsValidator: true,
			Bootnodes:   req.Bootnodes,
			Config:      config.DefaultNodeConfig("validator", nodeName),
		}

		nodeConfigs = append(nodeConfigs, *nodeConfig)

		// Store node config
		if err := h.storage.StoreNodeConfig(nodeConfig); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to store config for %s: %v", nodeName, err)})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Validator configurations generated successfully",
		"nodeConfigs": nodeConfigs,
	})
}

// GenerateMemberConfig handles member node configuration generation
func (h *Handler) GenerateMemberConfig(c *gin.Context) {
	var req struct {
		NodeName  string   `json:"nodeName"`
		Count     int      `json:"count"`
		Bootnodes []string `json:"bootnodes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if req.NodeName == "" {
		req.NodeName = "member"
	}
	if req.Count == 0 {
		req.Count = 1
	}

	var nodeConfigs []config.NodeConfig

	for i := 0; i < req.Count; i++ {
		nodeName := fmt.Sprintf("%s-%d", req.NodeName, i)

		// Generate key pair
		keyPair, err := crypto.GenerateKeyPair()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate keys for %s: %v", nodeName, err)})
			return
		}

		// Generate enode
		serviceName := fmt.Sprintf("besu-%s", nodeName)
		enode := crypto.GenerateEnode(keyPair.PublicKey, serviceName, 30303)

		// Create node config
		nodeConfig := &config.NodeConfig{
			NodeType:    "member",
			NodeName:    nodeName,
			PrivateKey:  keyPair.PrivateKey,
			PublicKey:   keyPair.PublicKey,
			Address:     keyPair.Address,
			Enode:       enode,
			IsValidator: false,
			Bootnodes:   req.Bootnodes,
			Config:      config.DefaultNodeConfig("member", nodeName),
		}

		nodeConfigs = append(nodeConfigs, *nodeConfig)

		// Store node config
		if err := h.storage.StoreNodeConfig(nodeConfig); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to store config for %s: %v", nodeName, err)})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Member configurations generated successfully",
		"nodeConfigs": nodeConfigs,
	})
}

// GenerateRPCConfig handles RPC node configuration generation
func (h *Handler) GenerateRPCConfig(c *gin.Context) {
	var req struct {
		NodeName  string   `json:"nodeName"`
		Count     int      `json:"count"`
		Bootnodes []string `json:"bootnodes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if req.NodeName == "" {
		req.NodeName = "rpc"
	}
	if req.Count == 0 {
		req.Count = 1
	}

	var nodeConfigs []config.NodeConfig

	for i := 0; i < req.Count; i++ {
		nodeName := fmt.Sprintf("%s-%d", req.NodeName, i)

		// Generate key pair
		keyPair, err := crypto.GenerateKeyPair()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate keys for %s: %v", nodeName, err)})
			return
		}

		// Generate enode
		serviceName := fmt.Sprintf("besu-%s", nodeName)
		enode := crypto.GenerateEnode(keyPair.PublicKey, serviceName, 30303)

		// Create node config
		nodeConfig := &config.NodeConfig{
			NodeType:    "rpc",
			NodeName:    nodeName,
			PrivateKey:  keyPair.PrivateKey,
			PublicKey:   keyPair.PublicKey,
			Address:     keyPair.Address,
			Enode:       enode,
			IsValidator: false,
			Bootnodes:   req.Bootnodes,
			Config:      config.DefaultNodeConfig("rpc", nodeName),
		}

		nodeConfigs = append(nodeConfigs, *nodeConfig)

		// Store node config
		if err := h.storage.StoreNodeConfig(nodeConfig); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to store config for %s: %v", nodeName, err)})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "RPC configurations generated successfully",
		"nodeConfigs": nodeConfigs,
	})
}

// GetNetworkInfo handles network information requests
func (h *Handler) GetNetworkInfo(c *gin.Context) {
	networkInfo, err := h.storage.GetNetworkInfo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to get network info: %v", err)})
		return
	}

	if networkInfo == nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "Network not initialized",
			"status":  "not_initialized",
		})
		return
	}

	c.JSON(http.StatusOK, networkInfo)
}

// ScaleNodes handles node scaling requests
func (h *Handler) ScaleNodes(c *gin.Context) {
	var req config.ScaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Get current network info to determine bootnodes
	networkInfo, err := h.storage.GetNetworkInfo()
	if err != nil || networkInfo == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Network not initialized. Generate genesis and bootnodes first."})
		return
	}

	var bootnodes []string
	for _, bootnode := range networkInfo.Bootnodes {
		bootnodes = append(bootnodes, bootnode.Enode)
	}

	var nodeConfigs []config.NodeConfig

	for i := 0; i < req.Count; i++ {
		// Get current count of this node type for naming
		currentCount := 0
		switch req.NodeType {
		case "bootnode":
			currentCount = len(networkInfo.Bootnodes)
		case "validator":
			currentCount = len(networkInfo.Validators)
		case "member":
			currentCount = len(networkInfo.Members)
		case "rpc":
			currentCount = len(networkInfo.RPCNodes)
		}

		nodeName := fmt.Sprintf("%s-%d", req.NodeType, currentCount+i)

		// Generate key pair
		keyPair, err := crypto.GenerateKeyPair()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate keys for %s: %v", nodeName, err)})
			return
		}

		// Generate enode
		serviceName := fmt.Sprintf("besu-%s", nodeName)
		enode := crypto.GenerateEnode(keyPair.PublicKey, serviceName, 30303)

		// Create node config
		nodeConfig := &config.NodeConfig{
			NodeType:    req.NodeType,
			NodeName:    nodeName,
			PrivateKey:  keyPair.PrivateKey,
			PublicKey:   keyPair.PublicKey,
			Address:     keyPair.Address,
			Enode:       enode,
			IsValidator: req.NodeType == "validator",
			Bootnodes:   bootnodes,
			Config:      config.DefaultNodeConfig(req.NodeType, nodeName),
		}

		nodeConfigs = append(nodeConfigs, *nodeConfig)

		// Store node config
		if err := h.storage.StoreNodeConfig(nodeConfig); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to store config for %s: %v", nodeName, err)})
			return
		}

		// Update bootnodes list if scaling bootnodes
		if req.NodeType == "bootnode" {
			bootnodes = append(bootnodes, enode)
		}
	}

	// Update bootnodes ConfigMap if we scaled bootnodes
	if req.NodeType == "bootnode" {
		if err := h.storage.StoreBootnodes(bootnodes); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to update bootnodes: %v", err)})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Successfully scaled %d %s nodes", req.Count, req.NodeType),
		"nodeConfigs": nodeConfigs,
	})
}
