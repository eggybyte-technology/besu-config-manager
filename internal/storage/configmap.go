package storage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/eggybyte-technology/besu-config-generator/internal/config"
	"github.com/eggybyte-technology/besu-config-generator/internal/k8s"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ConfigMapStorage implements storage using Kubernetes ConfigMaps
type ConfigMapStorage struct {
	k8sClient *k8s.Client
	namespace string
}

// NewConfigMapStorage creates a new ConfigMap storage instance
func NewConfigMapStorage(client *k8s.Client, namespace string) Storage {
	return &ConfigMapStorage{
		k8sClient: client,
		namespace: namespace,
	}
}

// StoreGenesis stores the genesis configuration in a ConfigMap
func (s *ConfigMapStorage) StoreGenesis(genesis string) error {
	configMapName := "besu-genesis"

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      configMapName,
			Namespace: s.namespace,
			Labels: map[string]string{
				"app":       "besu",
				"component": "genesis",
			},
		},
		Data: map[string]string{
			"genesis.json": genesis,
		},
	}

	return s.createOrUpdateConfigMap(configMap)
}

// StoreNodeConfig stores a node configuration in a ConfigMap
func (s *ConfigMapStorage) StoreNodeConfig(nodeConfig *config.NodeConfig) error {
	configMapName := fmt.Sprintf("besu-%s-%s", nodeConfig.NodeType, nodeConfig.NodeName)

	// Convert node config to JSON
	configData, err := json.MarshalIndent(nodeConfig.Config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal node config: %v", err)
	}

	nodeData, err := json.MarshalIndent(nodeConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal node info: %v", err)
	}

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      configMapName,
			Namespace: s.namespace,
			Labels: map[string]string{
				"app":       "besu",
				"component": "node-config",
				"node-type": nodeConfig.NodeType,
				"node-name": nodeConfig.NodeName,
			},
		},
		Data: map[string]string{
			"config.toml": s.generateTOMLConfig(nodeConfig.Config),
			"config.json": string(configData),
			"node.json":   string(nodeData),
			"private-key": nodeConfig.PrivateKey,
			"public-key":  nodeConfig.PublicKey,
			"address":     nodeConfig.Address,
			"enode":       nodeConfig.Enode,
		},
	}

	return s.createOrUpdateConfigMap(configMap)
}

// StoreBootnodes stores the bootnode list in a ConfigMap
func (s *ConfigMapStorage) StoreBootnodes(bootnodes []string) error {
	configMapName := "besu-bootnodes"

	bootnodesJSON, err := json.MarshalIndent(bootnodes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal bootnodes: %v", err)
	}

	// Create comma-separated string for easy consumption
	bootnodesString := ""
	for i, bootnode := range bootnodes {
		if i > 0 {
			bootnodesString += ","
		}
		bootnodesString += bootnode
	}

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      configMapName,
			Namespace: s.namespace,
			Labels: map[string]string{
				"app":       "besu",
				"component": "bootnodes",
			},
		},
		Data: map[string]string{
			"bootnodes.json":   string(bootnodesJSON),
			"bootnodes-string": bootnodesString,
		},
	}

	return s.createOrUpdateConfigMap(configMap)
}

// StoreNetworkInfo stores the network information
func (s *ConfigMapStorage) StoreNetworkInfo(networkInfo *config.NetworkInfo) error {
	configMapName := "besu-network-info"

	networkData, err := json.MarshalIndent(networkInfo, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal network info: %v", err)
	}

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      configMapName,
			Namespace: s.namespace,
			Labels: map[string]string{
				"app":       "besu",
				"component": "network-info",
			},
		},
		Data: map[string]string{
			"network.json": string(networkData),
		},
	}

	return s.createOrUpdateConfigMap(configMap)
}

// GetNetworkInfo retrieves the network information from ConfigMap
func (s *ConfigMapStorage) GetNetworkInfo() (*config.NetworkInfo, error) {
	configMapName := "besu-network-info"

	configMap, err := s.k8sClient.Clientset.CoreV1().ConfigMaps(s.namespace).Get(
		context.TODO(), configMapName, metav1.GetOptions{})
	if err != nil {
		if errors.IsNotFound(err) {
			return nil, nil // Network not initialized yet
		}
		return nil, fmt.Errorf("failed to get network info ConfigMap: %v", err)
	}

	networkData, exists := configMap.Data["network.json"]
	if !exists {
		return nil, fmt.Errorf("network.json not found in ConfigMap")
	}

	var networkInfo config.NetworkInfo
	if err := json.Unmarshal([]byte(networkData), &networkInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal network info: %v", err)
	}

	return &networkInfo, nil
}

// createOrUpdateConfigMap creates or updates a ConfigMap
func (s *ConfigMapStorage) createOrUpdateConfigMap(configMap *corev1.ConfigMap) error {
	_, err := s.k8sClient.Clientset.CoreV1().ConfigMaps(s.namespace).Create(
		context.TODO(), configMap, metav1.CreateOptions{})
	if err != nil {
		if errors.IsAlreadyExists(err) {
			// Update existing ConfigMap
			_, err = s.k8sClient.Clientset.CoreV1().ConfigMaps(s.namespace).Update(
				context.TODO(), configMap, metav1.UpdateOptions{})
			if err != nil {
				return fmt.Errorf("failed to update ConfigMap: %v", err)
			}
		} else {
			return fmt.Errorf("failed to create ConfigMap: %v", err)
		}
	}
	return nil
}

// generateTOMLConfig converts the config map to TOML format
func (s *ConfigMapStorage) generateTOMLConfig(config map[string]interface{}) string {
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
