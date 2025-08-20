package storage

import (
	"fmt"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
)

// Extended methods for MockStorage to support node management

// StoreNetworkTopology stores the complete network topology in memory
func (m *MockStorage) StoreNetworkTopology(topology *config.NetworkTopology) error {
	topology.LastUpdated = time.Now()
	m.topology = topology
	fmt.Printf("Mock: Network topology stored\n")
	return nil
}

// GetNetworkTopology retrieves the network topology from memory
func (m *MockStorage) GetNetworkTopology() (*config.NetworkTopology, error) {
	if m.topology != nil {
		return m.topology, nil
	}

	// Build from network info if topology doesn't exist
	return m.buildTopologyFromNetworkInfo()
}

// buildTopologyFromNetworkInfo creates topology from existing network info
func (m *MockStorage) buildTopologyFromNetworkInfo() (*config.NetworkTopology, error) {
	networkInfo := m.generateNetworkInfo()

	// Convert NetworkInfo to NetworkTopology
	topology := &config.NetworkTopology{
		ChainID:          networkInfo.ChainID,
		Consensus:        networkInfo.Consensus,
		TotalNodes:       networkInfo.TotalNodes,
		Bootnodes:        make(map[string]*config.NodeConfig),
		Validators:       make(map[string]*config.NodeConfig),
		Members:          make(map[string]*config.NodeConfig),
		RPCNodes:         make(map[string]*config.NodeConfig),
		Genesis:          networkInfo.Genesis,
		NetworkStatus:    networkInfo.Status,
		LastUpdated:      time.Now(),
		RequiredRestarts: make(map[string][]string),
	}

	// Convert slices to maps for better access
	for _, node := range networkInfo.Bootnodes {
		topology.Bootnodes[node.NodeName] = &node
		topology.BootnodeEnodes = append(topology.BootnodeEnodes, node.Enode)
	}
	for _, node := range networkInfo.Validators {
		topology.Validators[node.NodeName] = &node
		topology.ValidatorEnodes = append(topology.ValidatorEnodes, node.Enode)
	}
	for _, node := range networkInfo.Members {
		topology.Members[node.NodeName] = &node
	}
	for _, node := range networkInfo.RPCNodes {
		topology.RPCNodes[node.NodeName] = &node
	}

	// Build static nodes list
	topology.StaticNodes = append(topology.StaticNodes, topology.BootnodeEnodes...)
	topology.StaticNodes = append(topology.StaticNodes, topology.ValidatorEnodes...)

	m.topology = topology
	return topology, nil
}

// StoreNodeOperation stores a node operation record in memory
func (m *MockStorage) StoreNodeOperation(operation *config.NodeOperation) error {
	operation.Timestamp = time.Now()
	m.operations = append(m.operations, operation)
	fmt.Printf("Mock: Node operation stored: %s %s-%s\n", operation.Type, operation.NodeType, operation.NodeName)
	return nil
}

// GetNodeOperations retrieves all node operations from memory
func (m *MockStorage) GetNodeOperations() ([]*config.NodeOperation, error) {
	var operations []*config.NodeOperation
	for _, op := range m.operations {
		operations = append(operations, op)
	}
	return operations, nil
}

// RemoveNodeConfig removes a node configuration from memory
func (m *MockStorage) RemoveNodeConfig(nodeType, nodeName string) error {
	nodeKey := fmt.Sprintf("%s-%s", nodeType, nodeName)
	nodeExists := false

	// Remove from nodes map
	if _, exists := m.nodes[nodeKey]; exists {
		delete(m.nodes, nodeKey)
		nodeExists = true
		fmt.Printf("Mock: Node configuration removed from storage: %s\n", nodeKey)
	}

	// Update topology if it exists (regardless of node storage existence)
	removed := false
	if m.topology != nil {
		switch nodeType {
		case "bootnode":
			if _, exists := m.topology.Bootnodes[nodeName]; exists {
				delete(m.topology.Bootnodes, nodeName)
				removed = true
			}
		case "validator":
			if _, exists := m.topology.Validators[nodeName]; exists {
				delete(m.topology.Validators, nodeName)
				removed = true
			}
		case "member":
			if _, exists := m.topology.Members[nodeName]; exists {
				delete(m.topology.Members, nodeName)
				removed = true
			}
		case "rpc":
			if _, exists := m.topology.RPCNodes[nodeName]; exists {
				delete(m.topology.RPCNodes, nodeName)
				removed = true
			}
		}

		if removed {
			m.topology.TotalNodes--
			fmt.Printf("Mock: Node removed from topology: %s-%s\n", nodeType, nodeName)
		}
	}

	// Return error only if node exists in neither storage nor topology
	if !nodeExists && !removed {
		return fmt.Errorf("node configuration does not exist: %s", nodeKey)
	}

	return nil
}

// UpdateStaticNodes updates the static-nodes.json content in memory
func (m *MockStorage) UpdateStaticNodes(enodes []string) error {
	m.staticNodes = make([]string, len(enodes))
	copy(m.staticNodes, enodes)
	fmt.Printf("Mock: Static nodes updated with %d enodes\n", len(enodes))
	return nil
}

// GetStaticNodes retrieves the current static-nodes.json content from memory
func (m *MockStorage) GetStaticNodes() ([]string, error) {
	if m.staticNodes == nil {
		return []string{}, nil
	}

	// Return a copy to prevent external modification
	result := make([]string, len(m.staticNodes))
	copy(result, m.staticNodes)
	return result, nil
}

// Add new fields to MockStorage structure (this should be in mock.go)
// Adding them here as comments for reference:
//
// type MockStorage struct {
// 	genesis      string
// 	nodes        map[string]*config.NodeConfig
// 	bootnodes    []string
// 	networkInfo  *config.NetworkInfo
// 	topology     *config.NetworkTopology    // NEW
// 	operations   []*config.NodeOperation    // NEW
// 	staticNodes  []string                   // NEW
// }
