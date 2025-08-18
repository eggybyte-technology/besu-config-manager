package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/eggybyte-technology/besu-config-generator/internal/config"
)

// FileSystemStorage implements storage using local filesystem
type FileSystemStorage struct {
	outputDir string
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
	if err := f.ensureDir(f.outputDir); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	genesisFile := filepath.Join(f.outputDir, "genesis.json")
	if err := os.WriteFile(genesisFile, []byte(genesis), 0644); err != nil {
		return fmt.Errorf("failed to write genesis file: %v", err)
	}

	fmt.Printf("Genesis file written to: %s\n", genesisFile)
	return nil
}

// StoreNodeConfig stores a node configuration to files
func (f *FileSystemStorage) StoreNodeConfig(nodeConfig *config.NodeConfig) error {
	nodeDir := filepath.Join(f.outputDir, "nodes", fmt.Sprintf("%s-%s", nodeConfig.NodeType, nodeConfig.NodeName))
	if err := f.ensureDir(nodeDir); err != nil {
		return fmt.Errorf("failed to create node directory: %v", err)
	}

	// Store node configuration as JSON
	nodeData, err := json.MarshalIndent(nodeConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal node config: %v", err)
	}

	nodeFile := filepath.Join(nodeDir, "node.json")
	if err := os.WriteFile(nodeFile, nodeData, 0644); err != nil {
		return fmt.Errorf("failed to write node file: %v", err)
	}

	// Store besu configuration as TOML
	configData := f.generateTOMLConfig(nodeConfig.Config)
	configFile := filepath.Join(nodeDir, "config.toml")
	if err := os.WriteFile(configFile, []byte(configData), 0644); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}

	// Store configuration as JSON
	configJSONData, err := json.MarshalIndent(nodeConfig.Config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}

	configJSONFile := filepath.Join(nodeDir, "config.json")
	if err := os.WriteFile(configJSONFile, configJSONData, 0644); err != nil {
		return fmt.Errorf("failed to write config JSON file: %v", err)
	}

	// Store keys
	keyFiles := map[string]string{
		"private-key": nodeConfig.PrivateKey,
		"public-key":  nodeConfig.PublicKey,
		"address":     nodeConfig.Address,
		"enode":       nodeConfig.Enode,
	}

	for filename, content := range keyFiles {
		keyFile := filepath.Join(nodeDir, filename)
		if err := os.WriteFile(keyFile, []byte(content), 0600); err != nil {
			return fmt.Errorf("failed to write %s file: %v", filename, err)
		}
	}

	fmt.Printf("Node configuration written to: %s\n", nodeDir)
	return nil
}

// StoreBootnodes stores the bootnode list to files
func (f *FileSystemStorage) StoreBootnodes(bootnodes []string) error {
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

	fmt.Printf("Bootnodes written to: %s and %s\n", bootnodesJSONFile, bootnodesStringFile)
	return nil
}

// StoreNetworkInfo stores the network information to a file
func (f *FileSystemStorage) StoreNetworkInfo(networkInfo *config.NetworkInfo) error {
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
