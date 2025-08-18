package storage

import (
	"github.com/eggybyte-technology/besu-config-generator/internal/config"
)

// Storage defines the interface for configuration storage
type Storage interface {
	// StoreGenesis stores the genesis configuration
	StoreGenesis(genesis string) error

	// StoreNodeConfig stores a node configuration
	StoreNodeConfig(nodeConfig *config.NodeConfig) error

	// StoreBootnodes stores the bootnode list
	StoreBootnodes(bootnodes []string) error

	// StoreNetworkInfo stores the network information
	StoreNetworkInfo(networkInfo *config.NetworkInfo) error

	// GetNetworkInfo retrieves the network information
	GetNetworkInfo() (*config.NetworkInfo, error)
}
