package storage

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
)

// MockStorage implements storage using in-memory simulation for debugging
// This is useful when running in kubernetes mode but without actual kubernetes access
type MockStorage struct {
	genesis     string
	nodes       map[string]*config.NodeConfig
	bootnodes   []string
	networkInfo *config.NetworkInfo
	topology    *config.NetworkTopology // NEW: Network topology for dynamic management
	operations  []*config.NodeOperation // NEW: Node operations history
	staticNodes []string                // NEW: Static nodes list
}

// NewMockStorage creates a new mock storage instance
func NewMockStorage() Storage {
	return &MockStorage{
		nodes: make(map[string]*config.NodeConfig),
	}
}

// StoreGenesis stores the genesis configuration in memory and logs the action
func (m *MockStorage) StoreGenesis(genesis string) error {
	m.genesis = genesis

	log.Printf("[MOCK] Genesis configuration stored in memory")
	log.Printf("[MOCK] Genesis size: %d bytes", len(genesis))

	// Pretty print genesis for debugging
	var genesisObj map[string]interface{}
	if err := json.Unmarshal([]byte(genesis), &genesisObj); err == nil {
		if chainId, ok := genesisObj["config"].(map[string]interface{})["chainId"]; ok {
			log.Printf("[MOCK] Genesis Chain ID: %v", chainId)
		}
		if extraData, ok := genesisObj["extraData"]; ok {
			log.Printf("[MOCK] Genesis Extra Data: %s", extraData)
		}
	}

	return nil
}

// StoreNodeConfig stores a node configuration in memory and logs the action
func (m *MockStorage) StoreNodeConfig(nodeConfig *config.NodeConfig) error {
	nodeKey := fmt.Sprintf("%s-%s", nodeConfig.NodeType, nodeConfig.NodeName)
	m.nodes[nodeKey] = nodeConfig

	log.Printf("[MOCK] Node configuration stored: %s", nodeKey)
	log.Printf("[MOCK] Node Type: %s, Validator: %t", nodeConfig.NodeType, nodeConfig.IsValidator)
	log.Printf("[MOCK] Node Address: %s", nodeConfig.Address)
	log.Printf("[MOCK] Node Enode: %s", shortenEnode(nodeConfig.Enode))

	// Log configuration summary
	if len(nodeConfig.Config) > 0 {
		configSummary := []string{}
		for key, value := range nodeConfig.Config {
			switch key {
			case "rpc-http-port", "rpc-ws-port", "p2p-port", "metrics-port":
				configSummary = append(configSummary, fmt.Sprintf("%s=%v", key, value))
			}
		}
		if len(configSummary) > 0 {
			log.Printf("[MOCK] Node Ports: %s", strings.Join(configSummary, ", "))
		}
	}

	return nil
}

// StoreBootnodes stores the bootnode list in memory and logs the action
func (m *MockStorage) StoreBootnodes(bootnodes []string) error {
	m.bootnodes = make([]string, len(bootnodes))
	copy(m.bootnodes, bootnodes)

	log.Printf("[MOCK] Bootnodes stored: %d nodes", len(bootnodes))

	for i, bootnode := range bootnodes {
		log.Printf("[MOCK] Bootnode %d: %s", i+1, shortenEnode(bootnode))
	}

	return nil
}

// StoreNetworkInfo stores the network information in memory and logs the action
func (m *MockStorage) StoreNetworkInfo(networkInfo *config.NetworkInfo) error {
	m.networkInfo = networkInfo

	log.Printf("[MOCK] Network information stored")
	log.Printf("[MOCK] Chain ID: %d, Consensus: %s", networkInfo.ChainID, networkInfo.Consensus)
	log.Printf("[MOCK] Total Nodes: %d", networkInfo.TotalNodes)
	log.Printf("[MOCK] Bootnodes: %d, Validators: %d, Members: %d, RPC Nodes: %d",
		len(networkInfo.Bootnodes),
		len(networkInfo.Validators),
		len(networkInfo.Members),
		len(networkInfo.RPCNodes))
	log.Printf("[MOCK] Network Status: %s", networkInfo.Status)

	return nil
}

// GetNetworkInfo retrieves the network information from memory
func (m *MockStorage) GetNetworkInfo() (*config.NetworkInfo, error) {
	if m.networkInfo == nil {
		// Auto-generate network info from stored nodes if not explicitly stored
		return m.generateNetworkInfo(), nil
	}

	log.Printf("[MOCK] Retrieved network information")
	return m.networkInfo, nil
}

// generateNetworkInfo creates network information from stored nodes
func (m *MockStorage) generateNetworkInfo() *config.NetworkInfo {
	networkInfo := &config.NetworkInfo{
		ChainID:    1337,   // Default chain ID
		Consensus:  "qbft", // Default consensus
		TotalNodes: len(m.nodes),
		Bootnodes:  []config.NodeConfig{},
		Validators: []config.NodeConfig{},
		Members:    []config.NodeConfig{},
		RPCNodes:   []config.NodeConfig{},
		Status:     "simulated",
		CreatedAt:  time.Now(),
	}

	// Categorize nodes by type
	for _, node := range m.nodes {
		switch node.NodeType {
		case "bootnode":
			networkInfo.Bootnodes = append(networkInfo.Bootnodes, *node)
		case "validator":
			networkInfo.Validators = append(networkInfo.Validators, *node)
		case "member":
			networkInfo.Members = append(networkInfo.Members, *node)
		case "rpc":
			networkInfo.RPCNodes = append(networkInfo.RPCNodes, *node)
		}
	}

	// Update total nodes count
	networkInfo.TotalNodes = len(networkInfo.Bootnodes) +
		len(networkInfo.Validators) +
		len(networkInfo.Members) +
		len(networkInfo.RPCNodes)

	log.Printf("[MOCK] Auto-generated network info: %d total nodes", networkInfo.TotalNodes)

	return networkInfo
}

// GetStoredGenesis returns the stored genesis configuration (for debugging)
func (m *MockStorage) GetStoredGenesis() string {
	return m.genesis
}

// GetStoredNodes returns all stored node configurations (for debugging)
func (m *MockStorage) GetStoredNodes() map[string]*config.NodeConfig {
	nodes := make(map[string]*config.NodeConfig)
	for key, node := range m.nodes {
		// Create a copy to prevent external modification
		nodeCopy := *node
		nodes[key] = &nodeCopy
	}
	return nodes
}

// GetStoredBootnodes returns the stored bootnode list (for debugging)
func (m *MockStorage) GetStoredBootnodes() []string {
	bootnodes := make([]string, len(m.bootnodes))
	copy(bootnodes, m.bootnodes)
	return bootnodes
}

// Clear removes all stored data (useful for testing)
func (m *MockStorage) Clear() {
	m.genesis = ""
	m.nodes = make(map[string]*config.NodeConfig)
	m.bootnodes = []string{}
	m.networkInfo = nil
	log.Printf("[MOCK] All stored data cleared")
}

// PrintSummary logs a summary of all stored data
func (m *MockStorage) PrintSummary() {
	log.Printf("[MOCK] ================ Storage Summary ================")

	if m.genesis != "" {
		log.Printf("[MOCK] Genesis: Stored (%d bytes)", len(m.genesis))
	} else {
		log.Printf("[MOCK] Genesis: Not stored")
	}

	log.Printf("[MOCK] Nodes: %d stored", len(m.nodes))
	for key, node := range m.nodes {
		log.Printf("[MOCK]   - %s: %s (%s)", key, node.Address, node.NodeType)
	}

	log.Printf("[MOCK] Bootnodes: %d stored", len(m.bootnodes))
	for i, bootnode := range m.bootnodes {
		log.Printf("[MOCK]   - Bootnode %d: %s", i+1, shortenEnode(bootnode))
	}

	if m.networkInfo != nil {
		log.Printf("[MOCK] Network Info: Stored (Chain ID: %d, Status: %s)",
			m.networkInfo.ChainID, m.networkInfo.Status)
	} else {
		log.Printf("[MOCK] Network Info: Auto-generated from nodes")
	}

	log.Printf("[MOCK] ===============================================")
}

// Helper function to shorten enode URLs for better logging
func shortenEnode(enode string) string {
	if len(enode) <= 50 {
		return enode
	}

	// Extract the public key part and IP:port
	parts := strings.Split(enode, "@")
	if len(parts) != 2 {
		return enode[:50] + "..."
	}

	publicKeyPart := parts[0]
	if len(publicKeyPart) > 25 {
		publicKeyPart = publicKeyPart[:25] + "..."
	}

	return publicKeyPart + "@" + parts[1]
}
