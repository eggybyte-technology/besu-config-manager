package storage

import (
	"github.com/eggybyte-technology/besu-config-manager/internal/config"
)

// Storage defines the interface for configuration storage and node management
type Storage interface {
	// Basic configuration methods
	StoreGenesis(genesis string) error
	StoreNodeConfig(nodeConfig *config.NodeConfig) error
	StoreBootnodes(bootnodes []string) error
	StoreNetworkInfo(networkInfo *config.NetworkInfo) error
	GetNetworkInfo() (*config.NetworkInfo, error)

	// Dynamic node management methods
	StoreNetworkTopology(topology *config.NetworkTopology) error
	GetNetworkTopology() (*config.NetworkTopology, error)
	StoreNodeOperation(operation *config.NodeOperation) error
	GetNodeOperations() ([]*config.NodeOperation, error)
	RemoveNodeConfig(nodeType, nodeName string) error
	UpdateStaticNodes(enodes []string) error
	GetStaticNodes() ([]string, error)
}
