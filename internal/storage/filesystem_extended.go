package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
)

// Extended methods for FileSystemStorage to support node management

// StoreNetworkTopology stores the complete network topology
func (f *FileSystemStorage) StoreNetworkTopology(topology *config.NetworkTopology) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if err := f.ensureDir(f.outputDir); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	topology.LastUpdated = time.Now()

	topologyData, err := json.MarshalIndent(topology, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal network topology: %v", err)
	}

	topologyFile := filepath.Join(f.outputDir, "network-topology.json")
	if err := os.WriteFile(topologyFile, topologyData, 0644); err != nil {
		return fmt.Errorf("failed to write network topology file: %v", err)
	}

	fmt.Printf("Network topology written to: %s\n", topologyFile)
	return nil
}

// GetNetworkTopology retrieves the network topology
func (f *FileSystemStorage) GetNetworkTopology() (*config.NetworkTopology, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return f.getNetworkTopologyUnsafe()
}

// getNetworkTopologyUnsafe retrieves the network topology without locking (internal use)
func (f *FileSystemStorage) getNetworkTopologyUnsafe() (*config.NetworkTopology, error) {
	topologyFile := filepath.Join(f.outputDir, "network-topology.json")

	if _, err := os.Stat(topologyFile); os.IsNotExist(err) {
		// If topology doesn't exist, create from current network info
		return f.buildTopologyFromNetworkInfo()
	}

	data, err := os.ReadFile(topologyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read network topology file: %v", err)
	}

	var topology config.NetworkTopology
	if err := json.Unmarshal(data, &topology); err != nil {
		return nil, fmt.Errorf("failed to unmarshal network topology: %v", err)
	}

	return &topology, nil
}

// buildTopologyFromNetworkInfo creates topology from existing network info
func (f *FileSystemStorage) buildTopologyFromNetworkInfo() (*config.NetworkTopology, error) {
	networkInfo, err := f.getNetworkInfoUnsafe()
	if err != nil {
		return nil, err
	}

	if networkInfo == nil {
		// Return empty topology with proper initialization and store it
		emptyTopology := &config.NetworkTopology{
			ChainID:          1337,
			Consensus:        "qbft",
			TotalNodes:       0,
			Bootnodes:        make(map[string]*config.NodeConfig),
			Validators:       make(map[string]*config.NodeConfig),
			Members:          make(map[string]*config.NodeConfig),
			RPCNodes:         make(map[string]*config.NodeConfig),
			StaticNodes:      []string{},
			BootnodeEnodes:   []string{},
			ValidatorEnodes:  []string{},
			NetworkStatus:    "initializing",
			LastUpdated:      time.Now(),
			RequiredRestarts: make(map[string][]string),
		}

		// Store the initial empty topology (using unsafe version to avoid deadlock)
		if err := f.storeNetworkTopologyUnsafe(emptyTopology); err != nil {
			fmt.Printf("Warning: failed to store initial topology: %v\n", err)
		}

		return emptyTopology, nil
	}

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

	return topology, nil
}

// storeNetworkTopologyUnsafe stores topology without locking (internal use)
func (f *FileSystemStorage) storeNetworkTopologyUnsafe(topology *config.NetworkTopology) error {
	if err := f.ensureDir(f.outputDir); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	topology.LastUpdated = time.Now()

	topologyData, err := json.MarshalIndent(topology, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal network topology: %v", err)
	}

	topologyFile := filepath.Join(f.outputDir, "network-topology.json")
	if err := os.WriteFile(topologyFile, topologyData, 0644); err != nil {
		return fmt.Errorf("failed to write network topology file: %v", err)
	}

	fmt.Printf("Network topology written to: %s\n", topologyFile)
	return nil
}

// StoreNodeOperation stores a node operation record
func (f *FileSystemStorage) StoreNodeOperation(operation *config.NodeOperation) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	operationsDir := filepath.Join(f.outputDir, "operations")
	if err := f.ensureDir(operationsDir); err != nil {
		return fmt.Errorf("failed to create operations directory: %v", err)
	}

	operation.Timestamp = time.Now()

	operationData, err := json.MarshalIndent(operation, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal node operation: %v", err)
	}

	// Create filename with timestamp and operation details
	filename := fmt.Sprintf("%s_%s_%s_%s.json",
		operation.Timestamp.Format("20060102_150405"),
		operation.Type,
		operation.NodeType,
		operation.NodeName)

	operationFile := filepath.Join(operationsDir, filename)
	if err := os.WriteFile(operationFile, operationData, 0644); err != nil {
		return fmt.Errorf("failed to write node operation file: %v", err)
	}

	fmt.Printf("Node operation recorded: %s\n", operationFile)
	return nil
}

// GetNodeOperations retrieves all node operations
func (f *FileSystemStorage) GetNodeOperations() ([]*config.NodeOperation, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	operationsDir := filepath.Join(f.outputDir, "operations")

	if _, err := os.Stat(operationsDir); os.IsNotExist(err) {
		return []*config.NodeOperation{}, nil
	}

	files, err := os.ReadDir(operationsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read operations directory: %v", err)
	}

	var operations []*config.NodeOperation
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".json") {
			continue
		}

		operationFile := filepath.Join(operationsDir, file.Name())
		data, err := os.ReadFile(operationFile)
		if err != nil {
			continue // Skip files that can't be read
		}

		var operation config.NodeOperation
		if err := json.Unmarshal(data, &operation); err != nil {
			continue // Skip invalid files
		}

		operations = append(operations, &operation)
	}

	return operations, nil
}

// RemoveNodeConfig removes a node configuration from storage
func (f *FileSystemStorage) RemoveNodeConfig(nodeType, nodeName string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	nodeDir := filepath.Join(f.outputDir, "nodes", fmt.Sprintf("%s-%s", nodeType, nodeName))
	nodeExists := false

	// Check if the node directory exists
	if _, err := os.Stat(nodeDir); err == nil {
		nodeExists = true
		// Remove the entire node directory
		if err := os.RemoveAll(nodeDir); err != nil {
			return fmt.Errorf("failed to remove node directory: %v", err)
		}
		fmt.Printf("Node directory removed: %s\n", nodeDir)
	}

	// Update network topology to remove the node (regardless of file existence)
	// Use unsafe version to avoid deadlock since we already hold the mutex
	topology, err := f.getNetworkTopologyUnsafe()
	if err == nil && topology != nil {
		removed := false
		switch nodeType {
		case "bootnode":
			if _, exists := topology.Bootnodes[nodeName]; exists {
				delete(topology.Bootnodes, nodeName)
				removed = true
			}
		case "validator":
			if _, exists := topology.Validators[nodeName]; exists {
				delete(topology.Validators, nodeName)
				removed = true
			}
		case "member":
			if _, exists := topology.Members[nodeName]; exists {
				delete(topology.Members, nodeName)
				removed = true
			}
		case "rpc":
			if _, exists := topology.RPCNodes[nodeName]; exists {
				delete(topology.RPCNodes, nodeName)
				removed = true
			}
		}

		if removed {
			topology.TotalNodes--

			// Update enode lists after removing the node
			f.updateEnodeListsAfterRemoval(topology, nodeType, nodeName)

			f.storeNetworkTopologyUnsafe(topology)
			fmt.Printf("Node removed from topology: %s-%s\n", nodeType, nodeName)
		} else if !nodeExists {
			// Neither file nor topology entry exists
			return fmt.Errorf("node configuration does not exist: %s-%s", nodeType, nodeName)
		}
	}

	return nil
}

// UpdateStaticNodes updates the static-nodes.json file
func (f *FileSystemStorage) UpdateStaticNodes(enodes []string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if err := f.ensureDir(f.outputDir); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	staticNodesData, err := json.MarshalIndent(enodes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal static nodes: %v", err)
	}

	staticNodesFile := filepath.Join(f.outputDir, "static-nodes.json")
	if err := os.WriteFile(staticNodesFile, staticNodesData, 0644); err != nil {
		return fmt.Errorf("failed to write static-nodes file: %v", err)
	}

	fmt.Printf("Static nodes updated: %s\n", staticNodesFile)
	return nil
}

// GetStaticNodes retrieves the current static-nodes.json content
func (f *FileSystemStorage) GetStaticNodes() ([]string, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	staticNodesFile := filepath.Join(f.outputDir, "static-nodes.json")

	if _, err := os.Stat(staticNodesFile); os.IsNotExist(err) {
		return []string{}, nil
	}

	data, err := os.ReadFile(staticNodesFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read static-nodes file: %v", err)
	}

	var staticNodes []string
	if err := json.Unmarshal(data, &staticNodes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal static nodes: %v", err)
	}

	return staticNodes, nil
}

// updateEnodeListsAfterRemoval updates enode lists and static nodes after removing a node
func (f *FileSystemStorage) updateEnodeListsAfterRemoval(topology *config.NetworkTopology, nodeType, nodeName string) {
	// Rebuild enode lists from scratch to ensure consistency
	topology.BootnodeEnodes = []string{}
	topology.ValidatorEnodes = []string{}
	topology.StaticNodes = []string{}

	// Rebuild bootnode enodes
	for _, node := range topology.Bootnodes {
		if node.Enode != "" {
			topology.BootnodeEnodes = append(topology.BootnodeEnodes, node.Enode)
		}
	}

	// Rebuild validator enodes
	for _, node := range topology.Validators {
		if node.Enode != "" {
			topology.ValidatorEnodes = append(topology.ValidatorEnodes, node.Enode)
		}
	}

	// Rebuild static nodes list
	topology.StaticNodes = append(topology.StaticNodes, topology.BootnodeEnodes...)
	topology.StaticNodes = append(topology.StaticNodes, topology.ValidatorEnodes...)

	// Add member enodes to static nodes
	for _, node := range topology.Members {
		if node.Enode != "" {
			topology.StaticNodes = append(topology.StaticNodes, node.Enode)
		}
	}

	// Add RPC enodes to static nodes
	for _, node := range topology.RPCNodes {
		if node.Enode != "" {
			topology.StaticNodes = append(topology.StaticNodes, node.Enode)
		}
	}
}
