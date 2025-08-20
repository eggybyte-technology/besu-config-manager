package config

import (
	"fmt"
	"time"
)

// NodeManager defines the interface for managing blockchain nodes
type NodeManager interface {
	// AddNode adds a new node to the network
	AddNode(nodeType, nodeName string, bootnodes []string) (*NodeConfig, error)

	// RemoveNode removes a node from the network
	RemoveNode(nodeType, nodeName string) error

	// GetNetworkTopology returns the current network topology
	GetNetworkTopology() (*NetworkTopology, error)

	// UpdateBootnodes updates bootnode configurations across the network
	UpdateBootnodes() error

	// RestartRequiredNodes determines which nodes need restart after configuration changes
	RestartRequiredNodes(nodeType string) ([]string, error)
}

// NetworkTopology represents the complete network structure
type NetworkTopology struct {
	ChainID          int64                  `json:"chainId"`
	Consensus        string                 `json:"consensus"`
	TotalNodes       int                    `json:"totalNodes"`
	Bootnodes        map[string]*NodeConfig `json:"bootnodes"`
	Validators       map[string]*NodeConfig `json:"validators"`
	Members          map[string]*NodeConfig `json:"members"`
	RPCNodes         map[string]*NodeConfig `json:"rpcNodes"`
	Genesis          *GenesisConfig         `json:"genesis"`
	StaticNodes      []string               `json:"staticNodes"`     // Current static-nodes.json content
	BootnodeEnodes   []string               `json:"bootnodeEnodes"`  // Current bootnode enode list
	ValidatorEnodes  []string               `json:"validatorEnodes"` // Current validator enode list
	NetworkStatus    string                 `json:"networkStatus"`
	LastUpdated      time.Time              `json:"lastUpdated"`
	RequiredRestarts map[string][]string    `json:"requiredRestarts"` // nodeType -> list of node names
}

// NodeOperation represents a node management operation
type NodeOperation struct {
	Type            string    `json:"type"`     // add, remove, update
	NodeType        string    `json:"nodeType"` // bootnode, validator, member, rpc
	NodeName        string    `json:"nodeName"`
	Timestamp       time.Time `json:"timestamp"`
	Status          string    `json:"status"` // pending, completed, failed
	Message         string    `json:"message"`
	RequiredActions []string  `json:"requiredActions"` // restart_bootnodes, restart_all, update_genesis
}

// NetworkImpact describes the impact of node changes on the network
type NetworkImpact struct {
	RequiresGenesisUpdate     bool     `json:"requiresGenesisUpdate"`
	RequiresStaticNodesUpdate bool     `json:"requiresStaticNodesUpdate"`
	RequiresBootnodeRestart   bool     `json:"requiresBootnodeRestart"`
	RequiresAllNodesRestart   bool     `json:"requiresAllNodesRestart"`
	AffectedNodes             []string `json:"affectedNodes"`
	RecommendedActions        []string `json:"recommendedActions"`
}

// CalculateNetworkImpact determines the impact of node changes based on besu.md guidelines
func CalculateNetworkImpact(nodeType, operation string) *NetworkImpact {
	impact := &NetworkImpact{
		RequiresGenesisUpdate:     false,
		RequiresStaticNodesUpdate: false,
		RequiresBootnodeRestart:   false,
		RequiresAllNodesRestart:   false,
		AffectedNodes:             []string{},
		RecommendedActions:        []string{},
	}

	switch nodeType {
	case "bootnode":
		// Bootnode changes affect all nodes' static-nodes.json
		impact.RequiresStaticNodesUpdate = true
		impact.RequiresBootnodeRestart = true
		impact.AffectedNodes = []string{"all"}
		if operation == "add" {
			impact.RecommendedActions = []string{
				"Update static-nodes.json on all nodes",
				"Restart all bootnode instances",
				"No restart required for other nodes (p2p discovery will handle)",
			}
		} else {
			impact.RecommendedActions = []string{
				"Remove from static-nodes.json on all nodes",
				"Restart remaining bootnodes",
			}
		}

	case "validator":
		// Validator changes affect genesis.json and static-nodes.json
		impact.RequiresGenesisUpdate = true
		impact.RequiresStaticNodesUpdate = true
		impact.RequiresAllNodesRestart = true
		impact.AffectedNodes = []string{"all"}
		impact.RecommendedActions = []string{
			"Update genesis.json with new validator set",
			"Update static-nodes.json on all nodes",
			"Restart entire network (validators require genesis changes)",
		}

	case "member", "rpc":
		// Member/RPC changes only affect static-nodes.json, use p2p discovery
		impact.RequiresStaticNodesUpdate = true
		impact.RequiresBootnodeRestart = true // Only to update their static-nodes.json
		impact.AffectedNodes = []string{"bootnodes"}
		impact.RecommendedActions = []string{
			"Update static-nodes.json on bootnodes",
			"Restart bootnodes for p2p discovery updates",
			"Other nodes will discover via p2p discovery",
		}
	}

	return impact
}

// NodeLifecycleManager handles the complete lifecycle of nodes
// Note: Storage interface will be injected from storage package
type NodeLifecycleManager struct {
	config *Config
	// storage will be injected as interface{} and type-asserted when needed
}

// Note: Storage interface is defined in internal/storage/interface.go

// ValidateNodeOperation validates if a node operation is safe
func ValidateNodeOperation(operation *NodeOperation, topology *NetworkTopology) error {
	switch operation.Type {
	case "add":
		// Check if node name already exists
		if nodeExists(operation.NodeName, operation.NodeType, topology) {
			return fmt.Errorf("node %s of type %s already exists", operation.NodeName, operation.NodeType)
		}

	case "remove":
		// Check if node exists
		if !nodeExists(operation.NodeName, operation.NodeType, topology) {
			return fmt.Errorf("node %s of type %s does not exist", operation.NodeName, operation.NodeType)
		}

		// Validate removal constraints
		switch operation.NodeType {
		case "validator":
			if len(topology.Validators) <= 1 {
				return fmt.Errorf("cannot remove the last validator from the network")
			}
		case "bootnode":
			if len(topology.Bootnodes) <= 1 {
				return fmt.Errorf("cannot remove the last bootnode from the network")
			}
		}
	}

	return nil
}

// nodeExists checks if a node exists in the topology
func nodeExists(nodeName, nodeType string, topology *NetworkTopology) bool {
	switch nodeType {
	case "bootnode":
		_, exists := topology.Bootnodes[nodeName]
		return exists
	case "validator":
		_, exists := topology.Validators[nodeName]
		return exists
	case "member":
		_, exists := topology.Members[nodeName]
		return exists
	case "rpc":
		_, exists := topology.RPCNodes[nodeName]
		return exists
	}
	return false
}
