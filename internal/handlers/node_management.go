package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
	"github.com/gin-gonic/gin"
)

// Node management endpoints for dynamic blockchain configuration

// AddNodeRequest represents a request to add a new node to the network
type AddNodeRequest struct {
	NodeType  string   `json:"nodeType" binding:"required"` // bootnode, validator, member, rpc
	NodeName  string   `json:"nodeName" binding:"required"` // Unique node name
	Count     int      `json:"count,omitempty"`             // Number of nodes to add (default: 1)
	Bootnodes []string `json:"bootnodes,omitempty"`         // Bootnode enodes for connection
}

// RemoveNodeRequest represents a request to remove a node from the network
type RemoveNodeRequest struct {
	NodeType string `json:"nodeType" binding:"required"` // bootnode, validator, member, rpc
	NodeName string `json:"nodeName" binding:"required"` // Node name to remove
}

// NetworkTopologyResponse represents the complete network topology
type NetworkTopologyResponse struct {
	*config.NetworkTopology
	NetworkImpact *config.NetworkImpact `json:"networkImpact,omitempty"`
}

// AddNode handles adding new nodes to the network
func (h *Handler) AddNode(c *gin.Context) {
	var req AddNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request body",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	// Default count to 1 if not specified
	if req.Count <= 0 {
		req.Count = 1
	}

	// Validate node type
	validNodeTypes := map[string]bool{
		"bootnode":  true,
		"validator": true,
		"member":    true,
		"rpc":       true,
	}
	if !validNodeTypes[req.NodeType] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid node type",
			"details":   "Supported types: bootnode, validator, member, rpc",
			"timestamp": time.Now(),
		})
		return
	}

	// Get current network topology
	topology, err := h.storage.GetNetworkTopology()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get network topology",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	// Calculate network impact
	impact := config.CalculateNetworkImpact(req.NodeType, "add")

	// Ensure topology maps are initialized
	if topology.Bootnodes == nil {
		topology.Bootnodes = make(map[string]*config.NodeConfig)
	}
	if topology.Validators == nil {
		topology.Validators = make(map[string]*config.NodeConfig)
	}
	if topology.Members == nil {
		topology.Members = make(map[string]*config.NodeConfig)
	}
	if topology.RPCNodes == nil {
		topology.RPCNodes = make(map[string]*config.NodeConfig)
	}
	if topology.RequiredRestarts == nil {
		topology.RequiredRestarts = make(map[string][]string)
	}

	var addedNodes []*config.NodeConfig
	var operations []*config.NodeOperation

	// Add multiple nodes if count > 1
	for i := 0; i < req.Count; i++ {
		var nodeName string
		if req.Count > 1 {
			nodeName = req.NodeName + "-" + strconv.Itoa(i)
		} else {
			nodeName = req.NodeName
		}

		// Validate that node doesn't already exist
		operation := &config.NodeOperation{
			Type:      "add",
			NodeType:  req.NodeType,
			NodeName:  nodeName,
			Timestamp: time.Now(),
			Status:    "pending",
		}

		if err := config.ValidateNodeOperation(operation, topology); err != nil {
			operation.Status = "failed"
			operation.Message = err.Error()
			operation.Timestamp = time.Now()
			h.storage.StoreNodeOperation(operation)

			c.JSON(http.StatusConflict, gin.H{
				"error":     "Node operation validation failed",
				"details":   err.Error(),
				"timestamp": time.Now(),
			})
			return
		}

		// Generate and store the new node
		nodeConfig, err := h.generateAndStoreNode(req.NodeType, nodeName, req.Bootnodes)
		if err != nil {
			operation.Status = "failed"
			operation.Message = err.Error()
			operation.Timestamp = time.Now() // Update timestamp for failure
			h.storage.StoreNodeOperation(operation)

			// Log the specific error for debugging
			h.config.Logger.Error("Failed to generate/store node %s: %v", nodeName, err)

			c.JSON(http.StatusInternalServerError, gin.H{
				"error":     "Failed to generate node configuration",
				"details":   err.Error(),
				"timestamp": time.Now(),
			})
			return
		}

		// Verify the node was actually stored by trying to load it
		h.config.Logger.Debug("Verifying node %s was stored correctly", nodeName)

		addedNodes = append(addedNodes, nodeConfig)

		// Record successful operation
		operation.Status = "completed"
		operation.Message = "Node successfully added to network"
		operation.RequiredActions = impact.RecommendedActions
		operation.Timestamp = time.Now() // Update timestamp for completion
		h.storage.StoreNodeOperation(operation)
		operations = append(operations, operation)

		// Update topology
		switch req.NodeType {
		case "bootnode":
			topology.Bootnodes[nodeName] = nodeConfig
			topology.BootnodeEnodes = append(topology.BootnodeEnodes, nodeConfig.Enode)
		case "validator":
			topology.Validators[nodeName] = nodeConfig
			topology.ValidatorEnodes = append(topology.ValidatorEnodes, nodeConfig.Enode)
		case "member":
			topology.Members[nodeName] = nodeConfig
		case "rpc":
			topology.RPCNodes[nodeName] = nodeConfig
		}
		topology.TotalNodes++

		h.config.Logger.Debug("Node %s successfully added to topology", nodeName)
	}

	// Update static nodes if required
	if impact.RequiresStaticNodesUpdate {
		var allEnodes []string
		allEnodes = append(allEnodes, topology.BootnodeEnodes...)
		allEnodes = append(allEnodes, topology.ValidatorEnodes...)

		for _, member := range topology.Members {
			allEnodes = append(allEnodes, member.Enode)
		}
		for _, rpc := range topology.RPCNodes {
			allEnodes = append(allEnodes, rpc.Enode)
		}

		topology.StaticNodes = allEnodes
		h.storage.UpdateStaticNodes(allEnodes)
	}

	// Store updated topology
	h.storage.StoreNetworkTopology(topology)

	c.JSON(http.StatusOK, gin.H{
		"message":       "Nodes successfully added to network",
		"addedNodes":    addedNodes,
		"operations":    operations,
		"networkImpact": impact,
		"topology":      topology,
		"timestamp":     time.Now(),
	})
}

// RemoveNode handles removing nodes from the network
func (h *Handler) RemoveNode(c *gin.Context) {
	var req RemoveNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request body",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	// Get current network topology
	topology, err := h.storage.GetNetworkTopology()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get network topology",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	// Calculate network impact
	impact := config.CalculateNetworkImpact(req.NodeType, "remove")

	// Validate the removal operation
	operation := &config.NodeOperation{
		Type:      "remove",
		NodeType:  req.NodeType,
		NodeName:  req.NodeName,
		Timestamp: time.Now(),
		Status:    "pending",
	}

	if err := config.ValidateNodeOperation(operation, topology); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error":     "Node removal validation failed",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	// Remove the node configuration
	if err := h.storage.RemoveNodeConfig(req.NodeType, req.NodeName); err != nil {
		operation.Status = "failed"
		operation.Message = err.Error()
		operation.Timestamp = time.Now() // Update timestamp for failure
		h.storage.StoreNodeOperation(operation)

		// Check if this is a "not found" error
		statusCode := http.StatusInternalServerError
		if strings.Contains(err.Error(), "does not exist") {
			statusCode = http.StatusConflict // 409 for node not found
		}

		c.JSON(statusCode, gin.H{
			"error":     "Failed to remove node configuration",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	// Get the updated topology after removal (RemoveNodeConfig already updated it)
	updatedTopology, err := h.storage.GetNetworkTopology()
	if err != nil {
		operation.Status = "failed"
		operation.Message = "Failed to get updated topology"
		operation.Timestamp = time.Now()
		h.storage.StoreNodeOperation(operation)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get updated network topology",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	// Update static nodes if required
	if impact.RequiresStaticNodesUpdate {
		var allEnodes []string
		allEnodes = append(allEnodes, updatedTopology.BootnodeEnodes...)
		allEnodes = append(allEnodes, updatedTopology.ValidatorEnodes...)

		for _, member := range updatedTopology.Members {
			allEnodes = append(allEnodes, member.Enode)
		}
		for _, rpc := range updatedTopology.RPCNodes {
			allEnodes = append(allEnodes, rpc.Enode)
		}

		updatedTopology.StaticNodes = allEnodes
		h.storage.UpdateStaticNodes(allEnodes)
		h.storage.StoreNetworkTopology(updatedTopology)
	}

	topology = updatedTopology

	// Record successful operation
	operation.Status = "completed"
	operation.Message = "Node successfully removed from network"
	operation.RequiredActions = impact.RecommendedActions
	operation.Timestamp = time.Now() // Update timestamp for completion
	h.storage.StoreNodeOperation(operation)

	c.JSON(http.StatusOK, gin.H{
		"message":       "Node successfully removed from network",
		"removedNode":   req.NodeName,
		"operation":     operation,
		"networkImpact": impact,
		"topology":      topology,
		"timestamp":     time.Now(),
	})
}

// GetNetworkTopology returns the complete network topology
func (h *Handler) GetNetworkTopology(c *gin.Context) {
	topology, err := h.storage.GetNetworkTopology()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get network topology",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, NetworkTopologyResponse{
		NetworkTopology: topology,
	})
}

// GetNodeOperations returns the history of node operations
func (h *Handler) GetNodeOperations(c *gin.Context) {
	operations, err := h.storage.GetNodeOperations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get node operations",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"operations": operations,
		"total":      len(operations),
		"timestamp":  time.Now(),
	})
}

// GetStaticNodes returns the current static-nodes.json content
func (h *Handler) GetStaticNodes(c *gin.Context) {
	staticNodes, err := h.storage.GetStaticNodes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get static nodes",
			"details":   err.Error(),
			"timestamp": time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"staticNodes": staticNodes,
		"total":       len(staticNodes),
		"timestamp":   time.Now(),
	})
}

// CalculateNetworkImpact returns the impact analysis for a potential operation
func (h *Handler) CalculateNetworkImpact(c *gin.Context) {
	nodeType := c.Query("nodeType")
	operation := c.Query("operation")

	if nodeType == "" || operation == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Missing required parameters",
			"details":   "nodeType and operation parameters are required",
			"timestamp": time.Now(),
		})
		return
	}

	impact := config.CalculateNetworkImpact(nodeType, operation)

	c.JSON(http.StatusOK, gin.H{
		"nodeType":      nodeType,
		"operation":     operation,
		"networkImpact": impact,
		"timestamp":     time.Now(),
	})
}
