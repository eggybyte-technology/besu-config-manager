package genesis

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/eggybyte-technology/besu-config-generator/internal/config"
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
	BaseFeePerGas string                `json:"baseFeePerGas,omitempty"`
	Alloc         map[string]*AllocItem `json:"alloc"`
}

// ChainConfig represents the chain configuration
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
	LondonBlock         int64         `json:"londonBlock"`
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

// QBFTConfig represents QBFT consensus configuration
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

// GenerateGenesis creates a genesis file based on the configuration
func GenerateGenesis(cfg *config.GenesisConfig) (*BesuGenesis, error) {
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
			LondonBlock:         0,
		},
		Nonce:         "0x0",
		Timestamp:     "0x0",
		GasLimit:      "0x1fffffffffffff",
		Difficulty:    "0x1",
		Mixhash:       "0x63746963616c2062797a616e74696e65206661756c7420746f6c6572616e6365",
		Coinbase:      "0x0000000000000000000000000000000000000000",
		BaseFeePerGas: "0x0",
		Alloc:         make(map[string]*AllocItem),
	}

	// Configure consensus mechanism
	switch strings.ToLower(cfg.Consensus) {
	case "ibft2":
		genesis.Config.IBFT2 = &IBFT2Config{
			BlockPeriodSeconds: cfg.BlockPeriod,
			EpochLength:        30000,
			RequestTimeout:     10,
			Validators:         cfg.InitialValidators,
		}

		// Generate extra data for IBFT2
		extraData, err := generateIBFT2ExtraData(cfg.InitialValidators)
		if err != nil {
			return nil, fmt.Errorf("failed to generate IBFT2 extra data: %v", err)
		}
		genesis.ExtraData = extraData

	case "qbft":
		genesis.Config.QBFT = &QBFTConfig{
			BlockPeriodSeconds: cfg.BlockPeriod,
			EpochLength:        30000,
			RequestTimeout:     10,
			Validators:         cfg.InitialValidators,
		}

		// Generate extra data for QBFT
		extraData, err := generateQBFTExtraData(cfg.InitialValidators)
		if err != nil {
			return nil, fmt.Errorf("failed to generate QBFT extra data: %v", err)
		}
		genesis.ExtraData = extraData

	case "clique":
		genesis.Config.Clique = &CliqueConfig{
			Period: cfg.BlockPeriod,
			Epoch:  30000,
		}

		// Generate extra data for Clique
		extraData, err := generateCliqueExtraData(cfg.InitialValidators)
		if err != nil {
			return nil, fmt.Errorf("failed to generate Clique extra data: %v", err)
		}
		genesis.ExtraData = extraData

	default:
		return nil, fmt.Errorf("unsupported consensus mechanism: %s", cfg.Consensus)
	}

	// Add allocations
	for address, balance := range cfg.Alloc {
		genesis.Alloc[address] = &AllocItem{
			Balance: balance,
		}
	}

	// Add default allocation for deployer if not specified
	if len(genesis.Alloc) == 0 {
		genesis.Alloc["0x627306090abaB3A6e1400e9345bC60c78a8BEf57"] = &AllocItem{
			Balance: "0x200000000000000000000000000000000000000000000000000000000000000",
		}
	}

	return genesis, nil
}

// generateIBFT2ExtraData generates the extra data field for IBFT2
func generateIBFT2ExtraData(validators []string) (string, error) {
	if len(validators) == 0 {
		return "", fmt.Errorf("at least one validator is required")
	}

	// IBFT2 extra data format:
	// 32 bytes of vanity data + validator addresses + 65 bytes of seal
	vanity := make([]byte, 32)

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

// generateQBFTExtraData generates the extra data field for QBFT
func generateQBFTExtraData(validators []string) (string, error) {
	if len(validators) == 0 {
		return "", fmt.Errorf("at least one validator is required")
	}

	// QBFT extra data format:
	// 32 bytes of vanity data + validator addresses + 65 bytes of seal
	vanity := make([]byte, 32)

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

// generateCliqueExtraData generates the extra data field for Clique
func generateCliqueExtraData(validators []string) (string, error) {
	if len(validators) == 0 {
		return "", fmt.Errorf("at least one validator is required")
	}

	// Clique extra data format:
	// 32 bytes of vanity data + validator addresses + 65 bytes of seal
	vanity := make([]byte, 32)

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

// ToJSON converts the genesis to JSON string
func (g *BesuGenesis) ToJSON() (string, error) {
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal genesis to JSON: %v", err)
	}
	return string(data), nil
}
