package genesis

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
	"github.com/eggybyte-technology/besu-config-manager/internal/logger"
	"github.com/ethereum/go-ethereum/common"
)

// BesuGenesis represents a Besu genesis file structure
type BesuGenesis struct {
	Config        *ChainConfig          `json:"config"`
	Nonce         string                `json:"nonce"`
	Timestamp     string                `json:"timestamp"`
	ExtraData     string                `json:"extraData"`
	GasLimit      string                `json:"gasLimit"`
	Difficulty    string                `json:"difficulty"`
	Mixhash       string                `json:"mixHash"`
	Coinbase      string                `json:"coinbase"`
	BaseFeePerGas *string               `json:"baseFeePerGas,omitempty"`
	Alloc         map[string]*AllocItem `json:"alloc"`
}

// ChainConfig represents the chain configuration based on Besu requirements
type ChainConfig struct {
	ChainID             int64         `json:"chainId"`
	HomesteadBlock      int64         `json:"homesteadBlock"`
	EIP150Block         int64         `json:"eip150Block"`
	EIP155Block         int64         `json:"eip155Block"`
	EIP158Block         int64         `json:"eip158Block"`
	ByzantiumBlock      int64         `json:"byzantiumBlock"`
	ConstantinopleBlock int64         `json:"constantinopleBlock"`
	PetersburgBlock     int64         `json:"petersburgBlock"`
	IstanbulBlock       int64         `json:"istanbulBlock"`
	BerlinBlock         int64         `json:"berlinBlock"`
	LondonBlock         *int64        `json:"londonBlock,omitempty"`
	IBFT2               *IBFT2Config  `json:"ibft2,omitempty"`
	QBFT                *QBFTConfig   `json:"qbft,omitempty"`
	Clique              *CliqueConfig `json:"clique,omitempty"`
}

// IBFT2Config represents IBFT2 consensus configuration
type IBFT2Config struct {
	BlockPeriodSeconds int      `json:"blockperiodseconds"`
	EpochLength        int      `json:"epochlength"`
	RequestTimeout     int      `json:"requesttimeoutseconds"`
	Validators         []string `json:"validators"`
}

// QBFTConfig represents QBFT consensus configuration based on Besu documentation
type QBFTConfig struct {
	BlockPeriodSeconds int      `json:"blockperiodseconds"`
	EpochLength        int      `json:"epochlength"`
	RequestTimeout     int      `json:"requesttimeoutseconds"`
	Validators         []string `json:"validators"`
}

// CliqueConfig represents Clique consensus configuration
type CliqueConfig struct {
	Period int `json:"period"`
	Epoch  int `json:"epoch"`
}

// AllocItem represents an allocation in the genesis
type AllocItem struct {
	Balance string            `json:"balance"`
	Code    string            `json:"code,omitempty"`
	Storage map[string]string `json:"storage,omitempty"`
}

// GenerateGenesis creates a genesis file based on the configuration according to Besu best practices
func GenerateGenesis(cfg *config.GenesisConfig) (*BesuGenesis, error) {
	logger.Log.Info("Starting genesis generation for chainId: %d, consensus: %s", cfg.ChainID, cfg.Consensus)

	// Apply defaults if not specified
	if cfg.BlockPeriod == 0 {
		cfg.BlockPeriod = 2
		logger.Log.Debug("BlockPeriod not set, defaulting to %d", cfg.BlockPeriod)
	}
	if cfg.EpochLength == 0 {
		cfg.EpochLength = 30000
		logger.Log.Debug("EpochLength not set, defaulting to %d", cfg.EpochLength)
	}
	if cfg.RequestTimeout == 0 {
		cfg.RequestTimeout = 10
		logger.Log.Debug("RequestTimeout not set, defaulting to %d", cfg.RequestTimeout)
	}
	if cfg.GasLimit == "" {
		cfg.GasLimit = "0x1fffffffffffff" // Very high gas limit for private networks
		logger.Log.Debug("GasLimit not set, defaulting to %s", cfg.GasLimit)
	}
	if cfg.Difficulty == "" {
		cfg.Difficulty = "0x1" // Low difficulty for private networks
		logger.Log.Debug("Difficulty not set, defaulting to %s", cfg.Difficulty)
	}

	genesis := &BesuGenesis{
		Config: &ChainConfig{
			ChainID:             cfg.ChainID,
			HomesteadBlock:      0,
			EIP150Block:         0,
			EIP155Block:         0,
			EIP158Block:         0,
			ByzantiumBlock:      0,
			ConstantinopleBlock: 0,
			PetersburgBlock:     0,
			IstanbulBlock:       0,
			BerlinBlock:         0,
		},
		Nonce:      "0x0",
		Timestamp:  "0x0",
		GasLimit:   cfg.GasLimit,
		Difficulty: cfg.Difficulty,
		Mixhash:    "0x63746963616c2062797a616e74696e65206661756c7420746f6c6572616e6365",
		Coinbase:   "0x0000000000000000000000000000000000000000",
		Alloc:      make(map[string]*AllocItem),
	}

	// Configure baseFeePerGas for London hard fork compatibility
	isZeroGas := true
	if cfg.IsZeroGasNetwork != nil {
		isZeroGas = *cfg.IsZeroGasNetwork
		logger.Log.Debug("IsZeroGasNetwork explicitly set to: %t", isZeroGas)
	} else {
		logger.Log.Debug("IsZeroGasNetwork not specified, defaulting to: %t", isZeroGas)
	}

	if isZeroGas {
		// For zero gas networks, set baseFeePerGas to 0
		logger.Log.Debug("Zero gas network enabled, setting baseFeePerGas to 0 and enabling London fork at block 0")
		baseFee := "0x0"
		genesis.BaseFeePerGas = &baseFee
		genesis.Config.LondonBlock = &[]int64{0}[0] // Enable London at block 0
	} else {
		// For non-zero gas networks, omit baseFeePerGas to disable London fork
		logger.Log.Debug("Zero gas network disabled, London fork will be disabled")
		genesis.BaseFeePerGas = nil
		// Don't set LondonBlock to keep it disabled
	}

	// Configure consensus mechanism according to Besu documentation
	logger.Log.Debug("Configuring consensus mechanism: %s", cfg.Consensus)
	switch strings.ToLower(cfg.Consensus) {
	case "ibft2":
		logger.Log.Debug("Setting up IBFT2 consensus with %d validators", len(cfg.InitialValidators))
		genesis.Config.IBFT2 = &IBFT2Config{
			BlockPeriodSeconds: cfg.BlockPeriod,
			EpochLength:        cfg.EpochLength,
			RequestTimeout:     cfg.RequestTimeout,
			Validators:         cfg.InitialValidators,
		}

		// Generate extra data for IBFT2
		extraData, err := generateIBFT2ExtraData(cfg.InitialValidators)
		if err != nil {
			logger.Log.Error("Failed to generate IBFT2 extra data: %v", err)
			return nil, fmt.Errorf("failed to generate IBFT2 extra data: %v", err)
		}
		genesis.ExtraData = extraData

	case "qbft":
		logger.Log.Debug("Setting up QBFT consensus with %d validators", len(cfg.InitialValidators))
		genesis.Config.QBFT = &QBFTConfig{
			BlockPeriodSeconds: cfg.BlockPeriod,
			EpochLength:        cfg.EpochLength,
			RequestTimeout:     cfg.RequestTimeout,
			Validators:         cfg.InitialValidators,
		}

		// Generate extra data for QBFT according to Besu specifications
		extraData, err := generateQBFTExtraData(cfg.InitialValidators)
		if err != nil {
			logger.Log.Error("Failed to generate QBFT extra data: %v", err)
			return nil, fmt.Errorf("failed to generate QBFT extra data: %v", err)
		}
		genesis.ExtraData = extraData

	case "clique":
		logger.Log.Debug("Setting up Clique consensus with %d validators", len(cfg.InitialValidators))
		genesis.Config.Clique = &CliqueConfig{
			Period: cfg.BlockPeriod,
			Epoch:  cfg.EpochLength,
		}

		// Generate extra data for Clique
		extraData, err := generateCliqueExtraData(cfg.InitialValidators)
		if err != nil {
			logger.Log.Error("Failed to generate Clique extra data: %v", err)
			return nil, fmt.Errorf("failed to generate Clique extra data: %v", err)
		}
		genesis.ExtraData = extraData

	default:
		logger.Log.Error("Unsupported consensus mechanism: %s", cfg.Consensus)
		return nil, fmt.Errorf("unsupported consensus mechanism: %s (supported: qbft, ibft2, clique)", cfg.Consensus)
	}

	// Add allocations from configuration
	logger.Log.Debug("Processing %d allocations from request", len(cfg.Alloc))
	for address, balance := range cfg.Alloc {
		genesis.Alloc[address] = &AllocItem{
			Balance: balance,
		}
	}

	// Add default allocation for development if no allocations specified
	if len(genesis.Alloc) == 0 {
		logger.Log.Debug("No allocations provided, adding default development accounts")
		// Default development account with large balance for testing
		defaultDevAccount := "0x627306090abaB3A6e1400e9345bC60c78a8BEf57"
		defaultBalance := "0x200000000000000000000000000000000000000000000000000000000000000" // Very large balance

		genesis.Alloc[defaultDevAccount] = &AllocItem{
			Balance: defaultBalance,
		}

		// Add additional development accounts for convenience
		devAccounts := []string{
			"0xf17f52151EbEF6C7334FAD080c5704D77216b732",
			"0xC5fdf4076b8F3A5357c5E395ab970B5B54098Fef",
			"0x821aEa9a577a9b44299B9c15c88cf3087F3b5544",
		}

		for _, account := range devAccounts {
			genesis.Alloc[account] = &AllocItem{
				Balance: "0x1000000000000000000000000000000000000000000000000000000000000", // Smaller but still large balance
			}
		}
		logger.Log.Info("Added %d default development accounts", len(devAccounts)+1)
	}

	logger.Log.Info("Genesis configuration generated successfully for chainId: %d with %d allocated accounts", cfg.ChainID, len(genesis.Alloc))
	return genesis, nil
}

// generateIBFT2ExtraData generates the extra data field for IBFT2 according to specifications
func generateIBFT2ExtraData(validators []string) (string, error) {
	if len(validators) == 0 {
		logger.Log.Warn("No validators provided for IBFT2, using default validator for development")
		// Use a default validator address for development purposes
		validators = []string{"0x627306090abaB3A6e1400e9345bC60c78a8BEf57"}
	}

	// IBFT2 extra data format:
	// 32 bytes of vanity data + validator addresses + 65 bytes of seal
	vanity := make([]byte, 32)
	copy(vanity, []byte("Besu IBFT2 Genesis Block"))

	var validatorBytes []byte
	for _, validator := range validators {
		if !strings.HasPrefix(validator, "0x") {
			validator = "0x" + validator
		}

		if !common.IsHexAddress(validator) {
			return "", fmt.Errorf("invalid validator address: %s", validator)
		}

		addr := common.HexToAddress(validator)
		validatorBytes = append(validatorBytes, addr.Bytes()...)
	}

	// 65 bytes of seal (empty for genesis)
	seal := make([]byte, 65)

	extraData := append(vanity, validatorBytes...)
	extraData = append(extraData, seal...)

	return "0x" + hex.EncodeToString(extraData), nil
}

// generateQBFTExtraData generates the extra data field for QBFT according to Besu specifications
func generateQBFTExtraData(validators []string) (string, error) {
	if len(validators) == 0 {
		logger.Log.Warn("No validators provided for QBFT, using default validator for development")
		// Use a default validator address for development purposes
		validators = []string{"0x627306090abaB3A6e1400e9345bC60c78a8BEf57"}
	}

	// QBFT extra data format (similar to IBFT2 but with QBFT-specific requirements):
	// 32 bytes of vanity data + validator addresses + 65 bytes of seal
	vanity := make([]byte, 32)
	copy(vanity, []byte("Besu QBFT Genesis Block"))

	var validatorBytes []byte
	for _, validator := range validators {
		if !strings.HasPrefix(validator, "0x") {
			validator = "0x" + validator
		}

		if !common.IsHexAddress(validator) {
			return "", fmt.Errorf("invalid validator address: %s", validator)
		}

		addr := common.HexToAddress(validator)
		validatorBytes = append(validatorBytes, addr.Bytes()...)
	}

	// 65 bytes of seal (empty for genesis block)
	seal := make([]byte, 65)

	extraData := append(vanity, validatorBytes...)
	extraData = append(extraData, seal...)

	return "0x" + hex.EncodeToString(extraData), nil
}

// generateCliqueExtraData generates the extra data field for Clique
func generateCliqueExtraData(validators []string) (string, error) {
	if len(validators) == 0 {
		logger.Log.Warn("No validators provided for Clique, using default validator for development")
		// Use a default validator address for development purposes
		validators = []string{"0x627306090abaB3A6e1400e9345bC60c78a8BEf57"}
	}

	// Clique extra data format:
	// 32 bytes of vanity data + validator addresses + 65 bytes of seal
	vanity := make([]byte, 32)
	copy(vanity, []byte("Besu Clique Genesis Block"))

	var validatorBytes []byte
	for _, validator := range validators {
		if !strings.HasPrefix(validator, "0x") {
			validator = "0x" + validator
		}

		if !common.IsHexAddress(validator) {
			return "", fmt.Errorf("invalid validator address: %s", validator)
		}

		addr := common.HexToAddress(validator)
		validatorBytes = append(validatorBytes, addr.Bytes()...)
	}

	// 65 bytes of seal (empty for genesis)
	seal := make([]byte, 65)

	extraData := append(vanity, validatorBytes...)
	extraData = append(extraData, seal...)

	return "0x" + hex.EncodeToString(extraData), nil
}

// ToJSON converts the genesis to JSON string with proper formatting
func (g *BesuGenesis) ToJSON() (string, error) {
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		logger.Log.Error("Failed to marshal genesis to JSON: %v", err)
		return "", fmt.Errorf("failed to marshal genesis to JSON: %v", err)
	}
	return string(data), nil
}

// ValidateGenesis validates the genesis configuration according to Besu requirements
func ValidateGenesis(cfg *config.GenesisConfig) error {
	// Validate chain ID
	if cfg.ChainID <= 0 {
		return fmt.Errorf("chain ID must be positive, got: %d", cfg.ChainID)
	}

	// Validate consensus mechanism
	validConsensus := map[string]bool{
		"qbft":   true,
		"ibft2":  true,
		"clique": true,
	}
	if !validConsensus[strings.ToLower(cfg.Consensus)] {
		return fmt.Errorf("unsupported consensus mechanism: %s", cfg.Consensus)
	}

	// Validate block period
	if cfg.BlockPeriod < 1 {
		return fmt.Errorf("block period must be at least 1 second, got: %d", cfg.BlockPeriod)
	}

	// Validate epoch length for QBFT and IBFT2
	if (strings.ToLower(cfg.Consensus) == "qbft" || strings.ToLower(cfg.Consensus) == "ibft2") && cfg.EpochLength < 1 {
		return fmt.Errorf("epoch length must be at least 1 for %s consensus", cfg.Consensus)
	}

	// Validate validator addresses
	for _, validator := range cfg.InitialValidators {
		if validator != "" && !common.IsHexAddress(validator) {
			return fmt.Errorf("invalid validator address: %s", validator)
		}
	}

	// Validate allocation addresses
	for address := range cfg.Alloc {
		if !common.IsHexAddress(address) {
			return fmt.Errorf("invalid allocation address: %s", address)
		}
	}

	return nil
}
