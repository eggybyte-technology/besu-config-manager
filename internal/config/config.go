package config

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/logger"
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
	LogLevel   string  // Logging level (debug, info, warn, error, fatal)
	LogFormat  string  // Logging format (text, json)
	Logger     *logger.Logger
	// Network configuration
	DefaultChainID        int64  // Default chain ID for networks
	DefaultConsensus      string // Default consensus mechanism
	DefaultBlockPeriod    int    // Default block period in seconds
	DefaultEpochLength    int    // Default epoch length for consensus
	DefaultRequestTimeout int    // Default request timeout for consensus

	// Node configuration defaults
	DefaultP2PPort     int    // Default P2P port
	DefaultRPCHTTPPort int    // Default HTTP RPC port
	DefaultRPCWSPort   int    // Default WebSocket RPC port
	DefaultMetricsPort int    // Default metrics port
	DefaultDataPath    string // Default data path for nodes

	// Network security and performance
	DefaultMinGasPrice     int64 // Default minimum gas price (0 for free network)
	DefaultTargetGasLimit  int64 // Default target gas limit
	DefaultTxPoolMaxSize   int   // Default transaction pool max size
	DefaultTxPoolRetention int   // Default transaction pool retention hours

	// Discovery and networking
	EnableDiscovery      bool   // Enable P2P discovery
	EnableBootnodes      bool   // Enable bootnode configuration
	DefaultHostAllowlist string // Default host allowlist
	DefaultCORSOrigins   string // Default CORS origins

	// Development and testing
	EnableZeroGasPrice bool   // Enable zero gas price for free networks
	EnableDevAccounts  bool   // Enable development accounts with pre-allocated balance
	DefaultDevBalance  string // Default balance for development accounts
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

	// Set log level from environment variable
	cfg.LogLevel = getEnvOrDefault("LOG_LEVEL", "info")

	// Set log format from environment variable
	cfg.LogFormat = getEnvOrDefault("LOG_FORMAT", "text")

	// Apply Gin mode to the Gin framework
	if cfg.GinMode != "" {
		os.Setenv("GIN_MODE", cfg.GinMode)
	}

	// Load network configuration from environment variables
	cfg.DefaultChainID = getInt64EnvOrDefault("BESU_DEFAULT_CHAIN_ID", 1337)
	cfg.DefaultConsensus = getEnvOrDefault("BESU_DEFAULT_CONSENSUS", "qbft")
	cfg.DefaultBlockPeriod = getIntEnvOrDefault("BESU_DEFAULT_BLOCK_PERIOD", 2)
	cfg.DefaultEpochLength = getIntEnvOrDefault("BESU_DEFAULT_EPOCH_LENGTH", 30000)
	cfg.DefaultRequestTimeout = getIntEnvOrDefault("BESU_DEFAULT_REQUEST_TIMEOUT", 10)

	// Load node configuration defaults
	cfg.DefaultP2PPort = getIntEnvOrDefault("BESU_DEFAULT_P2P_PORT", 30303)
	cfg.DefaultRPCHTTPPort = getIntEnvOrDefault("BESU_DEFAULT_RPC_HTTP_PORT", 8545)
	cfg.DefaultRPCWSPort = getIntEnvOrDefault("BESU_DEFAULT_RPC_WS_PORT", 8546)
	cfg.DefaultMetricsPort = getIntEnvOrDefault("BESU_DEFAULT_METRICS_PORT", 9545)
	cfg.DefaultDataPath = getEnvOrDefault("BESU_DEFAULT_DATA_PATH", "/data")

	// Load network performance and security settings
	cfg.DefaultMinGasPrice = getInt64EnvOrDefault("BESU_DEFAULT_MIN_GAS_PRICE", 0) // Zero for free network
	cfg.DefaultTargetGasLimit = getInt64EnvOrDefault("BESU_DEFAULT_TARGET_GAS_LIMIT", 0x1fffffffffffff)
	cfg.DefaultTxPoolMaxSize = getIntEnvOrDefault("BESU_DEFAULT_TX_POOL_MAX_SIZE", 4096)
	cfg.DefaultTxPoolRetention = getIntEnvOrDefault("BESU_DEFAULT_TX_POOL_RETENTION", 24)

	// Load discovery and networking settings
	cfg.EnableDiscovery = getBoolEnvOrDefault("BESU_ENABLE_DISCOVERY", true)
	cfg.EnableBootnodes = getBoolEnvOrDefault("BESU_ENABLE_BOOTNODES", true)
	cfg.DefaultHostAllowlist = getEnvOrDefault("BESU_DEFAULT_HOST_ALLOWLIST", "*")
	cfg.DefaultCORSOrigins = getEnvOrDefault("BESU_DEFAULT_CORS_ORIGINS", "*")

	// Load development and testing settings
	cfg.EnableZeroGasPrice = getBoolEnvOrDefault("BESU_ENABLE_ZERO_GAS_PRICE", true)
	cfg.EnableDevAccounts = getBoolEnvOrDefault("BESU_ENABLE_DEV_ACCOUNTS", true)
	cfg.DefaultDevBalance = getEnvOrDefault("BESU_DEFAULT_DEV_BALANCE", "0x200000000000000000000000000000000000000000000000000000000000000")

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

	// Validate log level
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
		"fatal": true,
	}
	if !validLogLevels[strings.ToLower(c.LogLevel)] {
		return fmt.Errorf("invalid log level: %s", c.LogLevel)
	}

	// Validate log format
	validLogFormats := map[string]bool{
		"text": true,
		"json": true,
	}
	if !validLogFormats[strings.ToLower(c.LogFormat)] {
		return fmt.Errorf("invalid log format: %s", c.LogFormat)
	}

	// Validate consensus mechanism
	validConsensus := map[string]bool{
		"qbft":   true,
		"ibft2":  true,
		"clique": true,
	}
	if !validConsensus[c.DefaultConsensus] {
		return fmt.Errorf("invalid consensus mechanism: %s", c.DefaultConsensus)
	}

	// Validate network parameters
	if c.DefaultChainID <= 0 {
		return fmt.Errorf("invalid chain ID: %d", c.DefaultChainID)
	}

	if c.DefaultBlockPeriod <= 0 {
		return fmt.Errorf("invalid block period: %d", c.DefaultBlockPeriod)
	}

	return nil
}

// String returns a string representation of the configuration
func (c *Config) String() string {
	var builder strings.Builder
	v := reflect.ValueOf(*c)
	typeOfS := v.Type()

	builder.WriteString("\n")
	for i := 0; i < v.NumField(); i++ {
		field := typeOfS.Field(i)
		value := v.Field(i)
		builder.WriteString(fmt.Sprintf("  %-25s: %v", field.Name, value.Interface()))
	}

	return builder.String()
}

// GenesisConfig represents the genesis configuration
type GenesisConfig struct {
	ChainID           int64             `json:"chainId"`
	Consensus         string            `json:"consensus"`         // qbft, ibft2, clique
	BlockPeriod       int               `json:"blockPeriod"`       // Block time in seconds
	EpochLength       int               `json:"epochLength"`       // Epoch length for consensus
	RequestTimeout    int               `json:"requestTimeout"`    // Request timeout for consensus
	InitialValidators []string          `json:"initialValidators"` // Initial validator addresses
	Alloc             map[string]string `json:"alloc"`             // Pre-allocated accounts
	ExtraData         string            `json:"extraData"`         // Extra data for genesis block
	GasLimit          string            `json:"gasLimit"`          // Genesis gas limit
	Difficulty        string            `json:"difficulty"`        // Genesis difficulty

	// Zero gas network configuration
	IsZeroGasNetwork *bool `json:"isZeroGasNetwork,omitempty"` // Whether this is a zero gas network
	MinGasPrice      int64 `json:"minGasPrice"`                // Minimum gas price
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

	// Network properties
	IsZeroGasNetwork *bool `json:"isZeroGasNetwork"` // Whether this is a zero gas network
	BlockPeriod      int   `json:"blockPeriod"`      // Block time in seconds
	EpochLength      int   `json:"epochLength"`      // Epoch length
}

// ScaleRequest represents a request to scale nodes
type ScaleRequest struct {
	NodeType string `json:"nodeType"` // Type of nodes to scale (bootnode, validator, member, rpc)
	Count    int    `json:"count"`    // Number of nodes to add
}

// DefaultGenesisConfig returns a default genesis configuration suitable for development
func DefaultGenesisConfig() *GenesisConfig {
	return &GenesisConfig{
		ChainID:          1337,
		Consensus:        "qbft",
		BlockPeriod:      2,
		EpochLength:      30000,
		RequestTimeout:   10,
		Alloc:            make(map[string]string),
		GasLimit:         "0x1fffffffffffff",
		Difficulty:       "0x1",
		IsZeroGasNetwork: func() *bool { b := true; return &b }(), // Default to true
		MinGasPrice:      0,
	}
}

// DefaultNodeConfig returns a default node configuration template
// This configuration is suitable for development and testing environments based on Besu documentation
func DefaultNodeConfig(nodeType, nodeName string) map[string]interface{} {
	config := map[string]interface{}{
		// Data and logging configuration
		"data-path": "/data",
		"logging":   "INFO",

		// RPC configuration for API access
		"rpc-http-enabled":      true,
		"rpc-ws-enabled":        true,
		"rpc-http-cors-origins": []string{"*"},
		"host-allowlist":        []string{"*"},

		// P2P networking configuration
		"p2p-enabled":       true,
		"discovery-enabled": true,

		// Monitoring and metrics
		"metrics-enabled": true,

		// Zero fee network configuration for development
		"min-gas-price":           0,
		"tx-pool-max-size":        4096,
		"tx-pool-retention-hours": 24,

		// Gas limit configuration for private networks
		"target-gas-limit":  0x1fffffffffffff,
		"genesis-gas-limit": 0x1fffffffffffff,

		// Mining and block production
		"miner-enabled":       false,
		"miner-coinbase":      "0x0000000000000000000000000000000000000000",
		"block-creation-rate": 2,

		// Network permissions for private networks
		"permissions-nodes-config-file-enabled":    false,
		"permissions-accounts-config-file-enabled": false,

		// JSON-RPC API configuration
		"rpc-http-api": []string{"ETH", "NET", "WEB3"},
		"rpc-ws-api":   []string{"ETH", "NET", "WEB3"},

		// Privacy and permissioning (disabled for open development)
		"privacy-enabled": false,

		// Sync configuration for private networks
		"sync-mode": "FULL",

		// Fast sync settings
		"fast-sync-min-peers": 1,
	}

	// Node type specific configurations based on Besu documentation
	switch nodeType {
	case "bootnode":
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
		// Bootnodes typically don't need mining or full API access
		config["miner-enabled"] = false
		config["rpc-http-api"] = []string{"NET", "ETH"}
		config["rpc-ws-api"] = []string{"NET", "ETH"}

	case "validator":
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
		// Validators should have mining enabled for block production
		config["miner-enabled"] = true
		config["rpc-http-api"] = []string{"ETH", "NET", "WEB3", "QBFT"}
		config["rpc-ws-api"] = []string{"ETH", "NET", "WEB3", "QBFT"}

	case "member":
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
		// Members typically don't mine
		config["miner-enabled"] = false
		config["rpc-http-api"] = []string{"ETH", "NET", "WEB3"}
		config["rpc-ws-api"] = []string{"ETH", "NET", "WEB3"}

	case "rpc":
		config["rpc-http-port"] = 8545
		config["rpc-ws-port"] = 8546
		config["p2p-port"] = 30303
		config["metrics-port"] = 9545
		// RPC nodes don't mine but provide full API access
		config["miner-enabled"] = false
		// Enhanced RPC API for full blockchain interaction
		config["rpc-http-api"] = []string{"ETH", "NET", "WEB3", "DEBUG", "TRACE", "TXPOOL", "ADMIN"}
		config["rpc-ws-api"] = []string{"ETH", "NET", "WEB3", "DEBUG", "TRACE", "TXPOOL"}

		// RPC nodes may need higher limits for serving requests
		config["tx-pool-max-size"] = 8192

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

// Helper function to get integer environment variable or return default value
func getIntEnvOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// Helper function to get int64 environment variable or return default value
func getInt64EnvOrDefault(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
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

// Helper function to get boolean environment variable with default
func getBoolEnvOrDefault(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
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
