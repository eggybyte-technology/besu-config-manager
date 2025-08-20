package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
)

// FileSystemStorage implements storage using local filesystem
type FileSystemStorage struct {
	outputDir string
	mutex     sync.Mutex
}

// NewFileSystemStorage creates a new filesystem storage instance
func NewFileSystemStorage(outputDir string) Storage {
	return &FileSystemStorage{
		outputDir: outputDir,
	}
}

// ensureDir creates directory if it doesn't exist
func (f *FileSystemStorage) ensureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// StoreGenesis stores the genesis configuration to a file
func (f *FileSystemStorage) StoreGenesis(genesis string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if err := f.ensureDir(f.outputDir); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	genesisFile := filepath.Join(f.outputDir, "genesis.json")
	if err := os.WriteFile(genesisFile, []byte(genesis), 0644); err != nil {
		return fmt.Errorf("failed to write genesis file: %v", err)
	}

	// Try to parse genesis to extract basic network info
	var genesisData map[string]interface{}
	chainId := int64(1337)
	consensus := "qbft"

	if err := json.Unmarshal([]byte(genesis), &genesisData); err == nil {
		if config, ok := genesisData["config"].(map[string]interface{}); ok {
			if cid, ok := config["chainId"].(float64); ok {
				chainId = int64(cid)
			}
			// Determine consensus from config
			if _, hasQBFT := config["qbft"]; hasQBFT {
				consensus = "qbft"
			} else if _, hasIBFT2 := config["ibft2"]; hasIBFT2 {
				consensus = "ibft2"
			} else if _, hasClique := config["clique"]; hasClique {
				consensus = "clique"
			}
		}
	}

	// Create minimal initial network info
	networkInfo := &config.NetworkInfo{
		ChainID:          chainId,
		Consensus:        consensus,
		Status:           "initializing",
		CreatedAt:        time.Now(),
		IsZeroGasNetwork: func() *bool { b := true; return &b }(),
		BlockPeriod:      2,
		EpochLength:      30000,
		TotalNodes:       0,
		Bootnodes:        []config.NodeConfig{},
		Validators:       []config.NodeConfig{},
		Members:          []config.NodeConfig{},
		RPCNodes:         []config.NodeConfig{},
	}

	// Store network info synchronously to ensure consistency
	if err := f.storeNetworkInfoUnsafe(networkInfo); err != nil {
		fmt.Printf("Warning: Failed to store initial network info: %v\n", err)
	}

	fmt.Printf("Genesis file written to: %s\n", genesisFile)
	return nil
}

// StoreNodeConfig stores a node configuration to files
func (f *FileSystemStorage) StoreNodeConfig(nodeConfig *config.NodeConfig) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	nodeDir := filepath.Join(f.outputDir, "nodes", fmt.Sprintf("%s-%s", nodeConfig.NodeType, nodeConfig.NodeName))
	if err := f.ensureDir(nodeDir); err != nil {
		return fmt.Errorf("failed to create node directory: %v", err)
	}

	// Prepare all file operations before writing
	configData := f.generateTOMLConfig(nodeConfig.Config)

	nodeData, err := json.MarshalIndent(nodeConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal node config: %v", err)
	}

	// Batch file operations for better performance
	files := map[string][]byte{
		"config.toml": []byte(configData),
		"private-key": []byte(nodeConfig.PrivateKey),
		"public-key":  []byte(nodeConfig.PublicKey),
		"address":     []byte(nodeConfig.Address),
		"enode":       []byte(nodeConfig.Enode),
		"node.json":   nodeData,
	}

	// Write all files at once
	for filename, content := range files {
		filePath := filepath.Join(nodeDir, filename)
		perm := os.FileMode(0644)
		if filename == "private-key" {
			perm = 0600 // More restrictive for private keys
		}

		if err := os.WriteFile(filePath, content, perm); err != nil {
			return fmt.Errorf("failed to write %s file: %v", filename, err)
		}
	}

	// Update network info using unsafe method (we already hold the lock)
	if err := f.updateNetworkInfoWithNodeUnsafe(nodeConfig); err != nil {
		// Log error but don't fail the main operation
		fmt.Printf("Warning: Failed to update network info: %v\n", err)
	}

	fmt.Printf("Node configuration written to: %s\n", nodeDir)
	return nil
}

// updateNetworkInfoWithNode updates network info with a new node
func (f *FileSystemStorage) updateNetworkInfoWithNode(nodeConfig *config.NodeConfig) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return f.updateNetworkInfoWithNodeUnsafe(nodeConfig)
}

// updateNetworkInfoWithNodeUnsafe updates network info with a new node without locking
func (f *FileSystemStorage) updateNetworkInfoWithNodeUnsafe(nodeConfig *config.NodeConfig) error {
	networkInfo, err := f.getNetworkInfoUnsafe()
	if err != nil {
		return fmt.Errorf("failed to get network info for update: %v", err)
	}
	if networkInfo == nil {
		networkInfo = &config.NetworkInfo{} // Should be initialized by genesis
	}

	switch nodeConfig.NodeType {
	case "bootnode":
		networkInfo.Bootnodes = append(networkInfo.Bootnodes, *nodeConfig)
	case "validator":
		networkInfo.Validators = append(networkInfo.Validators, *nodeConfig)
	case "member":
		networkInfo.Members = append(networkInfo.Members, *nodeConfig)
	case "rpc":
		networkInfo.RPCNodes = append(networkInfo.RPCNodes, *nodeConfig)
	}
	networkInfo.TotalNodes++

	return f.storeNetworkInfoUnsafe(networkInfo)
}

// getNetworkInfoUnsafe retrieves network info without locking (internal use)
func (f *FileSystemStorage) getNetworkInfoUnsafe() (*config.NetworkInfo, error) {
	networkFile := filepath.Join(f.outputDir, "network.json")

	if _, err := os.Stat(networkFile); os.IsNotExist(err) {
		return nil, nil // Network not initialized yet
	}

	data, err := os.ReadFile(networkFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read network file: %v", err)
	}

	var networkInfo config.NetworkInfo
	if err := json.Unmarshal(data, &networkInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal network info: %v", err)
	}

	return &networkInfo, nil
}

// storeNetworkInfoUnsafe stores network info without locking (internal use)
func (f *FileSystemStorage) storeNetworkInfoUnsafe(networkInfo *config.NetworkInfo) error {
	if err := f.ensureDir(f.outputDir); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	networkData, err := json.MarshalIndent(networkInfo, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal network info: %v", err)
	}

	networkFile := filepath.Join(f.outputDir, "network.json")
	if err := os.WriteFile(networkFile, networkData, 0644); err != nil {
		return fmt.Errorf("failed to write network file: %v", err)
	}

	return nil
}

// StoreBootnodes stores the bootnode list to files
func (f *FileSystemStorage) StoreBootnodes(bootnodes []string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if err := f.ensureDir(f.outputDir); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	// Store as JSON
	bootnodesJSON, err := json.MarshalIndent(bootnodes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal bootnodes: %v", err)
	}

	bootnodesJSONFile := filepath.Join(f.outputDir, "bootnodes.json")
	if err := os.WriteFile(bootnodesJSONFile, bootnodesJSON, 0644); err != nil {
		return fmt.Errorf("failed to write bootnodes JSON file: %v", err)
	}

	// Store as comma-separated string
	bootnodesString := strings.Join(bootnodes, ",")
	bootnodesStringFile := filepath.Join(f.outputDir, "bootnodes.txt")
	if err := os.WriteFile(bootnodesStringFile, []byte(bootnodesString), 0644); err != nil {
		return fmt.Errorf("failed to write bootnodes string file: %v", err)
	}

	// Note: Network info is updated by StoreNodeConfig for each bootnode,
	// so we don't need to update it again here to avoid redundant operations

	fmt.Printf("Bootnodes written to: %s and %s\n", bootnodesJSONFile, bootnodesStringFile)
	return nil
}

// StoreNetworkInfo stores the network information to a file
func (f *FileSystemStorage) StoreNetworkInfo(networkInfo *config.NetworkInfo) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if err := f.ensureDir(f.outputDir); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	networkData, err := json.MarshalIndent(networkInfo, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal network info: %v", err)
	}

	networkFile := filepath.Join(f.outputDir, "network.json")
	if err := os.WriteFile(networkFile, networkData, 0644); err != nil {
		return fmt.Errorf("failed to write network file: %v", err)
	}

	fmt.Printf("Network info written to: %s\n", networkFile)
	return nil
}

// GetNetworkInfo retrieves the network information from file
func (f *FileSystemStorage) GetNetworkInfo() (*config.NetworkInfo, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	networkFile := filepath.Join(f.outputDir, "network.json")

	if _, err := os.Stat(networkFile); os.IsNotExist(err) {
		return nil, nil // Network not initialized yet
	}

	data, err := os.ReadFile(networkFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read network file: %v", err)
	}

	var networkInfo config.NetworkInfo
	if err := json.Unmarshal(data, &networkInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal network info: %v", err)
	}

	return &networkInfo, nil
}

// generateTOMLConfig converts the config map to TOML format
func (f *FileSystemStorage) generateTOMLConfig(config map[string]interface{}) string {
	toml := ""

	for key, value := range config {
		switch v := value.(type) {
		case string:
			toml += fmt.Sprintf("%s=\"%s\"\n", key, v)
		case int:
			toml += fmt.Sprintf("%s=%d\n", key, v)
		case bool:
			toml += fmt.Sprintf("%s=%t\n", key, v)
		case []string:
			toml += fmt.Sprintf("%s=[", key)
			for i, item := range v {
				if i > 0 {
					toml += ","
				}
				toml += fmt.Sprintf("\"%s\"", item)
			}
			toml += "]\n"
		default:
			// For other types, convert to string
			toml += fmt.Sprintf("%s=\"%v\"\n", key, v)
		}
	}

	return toml
}
