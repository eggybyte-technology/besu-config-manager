package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// RunMode represents the application runtime mode
type RunMode string

const (
	// ModeKubernetes runs the application in Kubernetes mode using ConfigMaps
	ModeKubernetes RunMode = "kubernetes"
	// ModeStandalone runs the application in standalone mode using filesystem storage
	ModeStandalone RunMode = "standalone"
	// ModeDebug is an alias for standalone mode for debugging purposes
	ModeDebug RunMode = "debug"
)

// Config holds the application configuration
type Config struct {
	Port       string  // HTTP server port
	Namespace  string  // Kubernetes namespace (used in kubernetes mode)
	RunMode    RunMode // Application runtime mode
	OutputDir  string  // Output directory for standalone mode
	KubeConfig string  // Path to kubeconfig file
	InCluster  bool    // Whether running inside Kubernetes cluster
	GinMode    string  // Gin web framework mode (debug, release, test)
}

// LoadConfig loads configuration from environment variables and flags
// This function provides comprehensive environment variable support for all configuration options
func LoadConfig(port, namespace, kubeconfig string) *Config {
	cfg := &Config{
		Port:       getEnvOrDefault("PORT", port),
		Namespace:  getEnvOrDefault("NAMESPACE", namespace),
		KubeConfig: getEnvOrDefault("KUBECONFIG", kubeconfig),
	}

	// Determine run mode from environment variable with support for multiple aliases
	runModeEnv := os.Getenv("RUN_MODE")
	switch runModeEnv {
	case "standalone", "debug", "local", "filesystem":
		cfg.RunMode = ModeStandalone
	case "kubernetes", "k8s", "cluster":
		cfg.RunMode = ModeKubernetes
	default:
		// Default to kubernetes mode if not specified
		cfg.RunMode = ModeKubernetes
	}

	// Set output directory for standalone mode with comprehensive path support
	cfg.OutputDir = getEnvOrDefault("OUTPUT_DIR", "/tmp/besu-configs")

	// Expand common path shortcuts
	if cfg.OutputDir == "." {
		cfg.OutputDir = "./output"
	} else if cfg.OutputDir == "~" {
		if homeDir, err := os.UserHomeDir(); err == nil {
			cfg.OutputDir = homeDir + "/besu-configs"
		}
	}

	// Check if running in cluster with multiple environment variable options
	cfg.InCluster = getBoolEnv("IN_CLUSTER") || getBoolEnv("KUBERNETES_SERVICE_HOST") != false

	// Set Gin mode from environment variable
	cfg.GinMode = getEnvOrDefault("GIN_MODE", "release")

	// Apply Gin mode to the Gin framework
	if cfg.GinMode != "" {
		os.Setenv("GIN_MODE", cfg.GinMode)
	}

	return cfg
}

// IsKubernetesMode returns true if running in Kubernetes mode
func (c *Config) IsKubernetesMode() bool {
	return c.RunMode == ModeKubernetes
}

// IsStandaloneMode returns true if running in standalone mode
func (c *Config) IsStandaloneMode() bool {
	return c.RunMode == ModeStandalone || c.RunMode == ModeDebug
}

// IsDebugMode returns true if running in debug mode (alias for standalone)
func (c *Config) IsDebugMode() bool {
	return c.RunMode == ModeDebug || c.GinMode == "debug"
}

// GetServerAddress returns the full server address including port
func (c *Config) GetServerAddress() string {
	return ":" + c.Port
}

// GetOutputPath returns the absolute output path for standalone mode
func (c *Config) GetOutputPath() string {
	if !c.IsStandaloneMode() {
		return ""
	}

	// Convert relative paths to absolute paths
	if !isAbsolutePath(c.OutputDir) {
		if cwd, err := os.Getwd(); err == nil {
			return cwd + "/" + c.OutputDir
		}
	}

	return c.OutputDir
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Validate port number
	if port, err := strconv.Atoi(c.Port); err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port number: %s", c.Port)
	}

	// Validate output directory for standalone mode
	if c.IsStandaloneMode() && c.OutputDir == "" {
		return fmt.Errorf("output directory is required for standalone mode")
	}

	// Validate namespace for kubernetes mode
	if c.IsKubernetesMode() && c.Namespace == "" {
		return fmt.Errorf("namespace is required for kubernetes mode")
	}

	return nil
}

// String returns a string representation of the configuration
func (c *Config) String() string {
	return fmt.Sprintf("Config{Port:%s, RunMode:%s, Namespace:%s, OutputDir:%s, GinMode:%s}",
		c.Port, c.RunMode, c.Namespace, c.OutputDir, c.GinMode)
}

// GenesisConfig represents the genesis configuration
type GenesisConfig struct {
	ChainID           int64             `json:"chainId"`
	Consensus         string            `json:"consensus"`         // qbft, ibft2, clique
	BlockPeriod       int               `json:"blockPeriod"`       // Block time in seconds
	InitialValidators []string          `json:"initialValidators"` // Initial validator addresses
	Alloc             map[string]string `json:"alloc"`             // Pre-allocated accounts
	ExtraData         string            `json:"extraData"`         // Extra data for genesis block
}

// NodeConfig represents a besu node configuration
type NodeConfig struct {
	NodeType    string                 `json:"nodeType"`    // bootnode, validator, member, rpc
	NodeName    string                 `json:"nodeName"`    // Unique node identifier
	PrivateKey  string                 `json:"privateKey"`  // Node private key (hex)
	PublicKey   string                 `json:"publicKey"`   // Node public key (hex)
	Address     string                 `json:"address"`     // Node Ethereum address
	Enode       string                 `json:"enode"`       // Node enode URL
	IsValidator bool                   `json:"isValidator"` // Whether this node is a validator
	Bootnodes   []string               `json:"bootnodes"`   // List of bootnode enodes
	Config      map[string]interface{} `json:"config"`      // Besu configuration parameters
}

// NetworkInfo represents the overall network information
type NetworkInfo struct {
	ChainID    int64          `json:"chainId"`    // Network chain ID
	Consensus  string         `json:"consensus"`  // Consensus mechanism
	TotalNodes int            `json:"totalNodes"` // Total number of nodes
	Bootnodes  []NodeConfig   `json:"bootnodes"`  // Bootnode configurations
	Validators []NodeConfig   `json:"validators"` // Validator configurations
	Members    []NodeConfig   `json:"members"`    // Member node configurations
	RPCNodes   []NodeConfig   `json:"rpcNodes"`   // RPC node configurations
	Genesis    *GenesisConfig `json:"genesis"`    // Genesis configuration
	Status     string         `json:"status"`     // Network status
	CreatedAt  time.Time      `json:"createdAt"`  // Network creation timestamp
}

// ScaleRequest represents a request to scale nodes
type ScaleRequest struct {
	NodeType string `json:"nodeType"` // Type of nodes to scale (bootnode, validator, member, rpc)
	Count    int    `json:"count"`    // Number of nodes to add
}

// DefaultGenesisConfig returns a default genesis configuration suitable for development
func DefaultGenesisConfig() *GenesisConfig {
	return &GenesisConfig{
		ChainID:     1337,
		Consensus:   "qbft",
		BlockPeriod: 2,
		Alloc:       make(map[string]string),
	}
}

// DefaultNodeConfig returns a default node configuration template
// This configuration is suitable for development and testing environments
func DefaultNodeConfig(nodeType, nodeName string) map[string]interface{} {
	config := map[string]interface{}{
		// Data and logging
		"data-path": "/data",
		"logging":   "INFO",

		// RPC configuration
		"rpc-http-enabled":      true,
		"rpc-ws-enabled":        true,
		"rpc-http-cors-origins": []string{"*"},
		"host-allowlist":        []string{"*"},

		// P2P networking
		"p2p-enabled":       true,
		"discovery-enabled": true,

		// Monitoring
		"metrics-enabled": true,

		// Zero fee network configuration for development
		"min-gas-price":           0,
		"tx-pool-max-size":        4096,
		"tx-pool-retention-hours": 24,

		// Mining configuration (for development)
		"miner-enabled":       false,
		"miner-coinbase":      "0x0000000000000000000000000000000000000000",
		"target-gas-limit":    0x1fffffffffffff,
		"genesis-gas-limit":   0x1fffffffffffff,
		"block-creation-rate": 2,
	}

	// Node type specific configurations
	switch nodeType {
	case "bootnode":
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
		// Bootnodes typically don't need mining
		config["miner-enabled"] = false

	case "validator":
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
		// Validators should have mining enabled for block production
		config["miner-enabled"] = true

	case "member":
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
		// Members typically don't mine
		config["miner-enabled"] = false

	case "rpc":
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
		// RPC nodes don't mine
		config["miner-enabled"] = false
		// RPC nodes should have enhanced RPC configuration
		config["rpc-http-api"] = []string{"ETH", "NET", "WEB3", "DEBUG", "TRACE", "TXPOOL"}
		config["rpc-ws-api"] = []string{"ETH", "NET", "WEB3", "DEBUG", "TRACE", "TXPOOL"}

	default:
		// Default ports for unknown node types
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
	}

	return config
}

// Helper function to get environment variable or return default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Helper function to get boolean environment variable
func getBoolEnv(key string) bool {
	value := os.Getenv(key)
	if value == "" {
		return false
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		// Consider non-empty values as true for compatibility
		return value != "0" && value != "false" && value != "False" && value != "FALSE"
	}

	return boolValue
}

// Helper function to check if path is absolute
func isAbsolutePath(path string) bool {
	if len(path) == 0 {
		return false
	}

	// Unix absolute path
	if path[0] == '/' {
		return true
	}

	// Windows absolute path
	if len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/') {
		return true
	}

	return false
}
