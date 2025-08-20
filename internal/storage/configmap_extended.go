package storage

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/eggybyte-technology/besu-config-manager/internal/config"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Extended methods for ConfigMapStorage to support node management

// StoreNetworkTopology stores the complete network topology in a ConfigMap
func (s *ConfigMapStorage) StoreNetworkTopology(topology *config.NetworkTopology) error {
	topology.LastUpdated = time.Now()

	topologyData, err := json.MarshalIndent(topology, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal network topology: %v", err)
	}

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "besu-network-topology",
			Namespace: s.namespace,
			Labels: map[string]string{
				"app":       "besu-config-manager",
				"component": "network-topology",
			},
		},
		Data: map[string]string{
			"network-topology.json": string(topologyData),
		},
	}

	return s.createOrUpdateConfigMap(configMap)
}

// GetNetworkTopology retrieves the network topology from ConfigMap
func (s *ConfigMapStorage) GetNetworkTopology() (*config.NetworkTopology, error) {
	configMap, err := s.k8sClient.Clientset.CoreV1().ConfigMaps(s.namespace).Get(
		nil, "besu-network-topology", metav1.GetOptions{})

	if err != nil {
		if errors.IsNotFound(err) {
			// If topology doesn't exist, build from network info
			return s.buildTopologyFromNetworkInfo()
		}
		return nil, fmt.Errorf("failed to get network topology ConfigMap: %v", err)
	}

	topologyData, exists := configMap.Data["network-topology.json"]
	if !exists {
		return nil, fmt.Errorf("network topology data not found in ConfigMap")
	}

	var topology config.NetworkTopology
	if err := json.Unmarshal([]byte(topologyData), &topology); err != nil {
		return nil, fmt.Errorf("failed to unmarshal network topology: %v", err)
	}

	return &topology, nil
}

// buildTopologyFromNetworkInfo creates topology from existing network info
func (s *ConfigMapStorage) buildTopologyFromNetworkInfo() (*config.NetworkTopology, error) {
	networkInfo, err := s.GetNetworkInfo()
	if err != nil {
		return nil, err
	}

	if networkInfo == nil {
		// Return empty topology with proper initialization and store it
		emptyTopology := &config.NetworkTopology{
			ChainID:          1337,
			Consensus:        "qbft",
			TotalNodes:       0,
			Bootnodes:        make(map[string]*config.NodeConfig),
			Validators:       make(map[string]*config.NodeConfig),
			Members:          make(map[string]*config.NodeConfig),
			RPCNodes:         make(map[string]*config.NodeConfig),
			StaticNodes:      []string{},
			BootnodeEnodes:   []string{},
			ValidatorEnodes:  []string{},
			NetworkStatus:    "initializing",
			LastUpdated:      time.Now(),
			RequiredRestarts: make(map[string][]string),
		}

		// Store the initial empty topology
		if err := s.StoreNetworkTopology(emptyTopology); err != nil {
			fmt.Printf("Warning: failed to store initial topology: %v\n", err)
		}

		return emptyTopology, nil
	}

	// Convert NetworkInfo to NetworkTopology
	topology := &config.NetworkTopology{
		ChainID:          networkInfo.ChainID,
		Consensus:        networkInfo.Consensus,
		TotalNodes:       networkInfo.TotalNodes,
		Bootnodes:        make(map[string]*config.NodeConfig),
		Validators:       make(map[string]*config.NodeConfig),
		Members:          make(map[string]*config.NodeConfig),
		RPCNodes:         make(map[string]*config.NodeConfig),
		Genesis:          networkInfo.Genesis,
		NetworkStatus:    networkInfo.Status,
		LastUpdated:      time.Now(),
		RequiredRestarts: make(map[string][]string),
	}

	// Convert slices to maps for better access
	for _, node := range networkInfo.Bootnodes {
		topology.Bootnodes[node.NodeName] = &node
		topology.BootnodeEnodes = append(topology.BootnodeEnodes, node.Enode)
	}
	for _, node := range networkInfo.Validators {
		topology.Validators[node.NodeName] = &node
		topology.ValidatorEnodes = append(topology.ValidatorEnodes, node.Enode)
	}
	for _, node := range networkInfo.Members {
		topology.Members[node.NodeName] = &node
	}
	for _, node := range networkInfo.RPCNodes {
		topology.RPCNodes[node.NodeName] = &node
	}

	// Build static nodes list
	topology.StaticNodes = append(topology.StaticNodes, topology.BootnodeEnodes...)
	topology.StaticNodes = append(topology.StaticNodes, topology.ValidatorEnodes...)

	// Store the built topology
	s.StoreNetworkTopology(topology)

	return topology, nil
}

// StoreNodeOperation stores a node operation record in a ConfigMap
func (s *ConfigMapStorage) StoreNodeOperation(operation *config.NodeOperation) error {
	operation.Timestamp = time.Now()

	operationData, err := json.MarshalIndent(operation, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal node operation: %v", err)
	}

	// Create ConfigMap name with timestamp and operation details
	configMapName := fmt.Sprintf("besu-operation-%s-%s-%s-%s",
		operation.Timestamp.Format("20060102-150405"),
		operation.Type,
		operation.NodeType,
		operation.NodeName)

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      configMapName,
			Namespace: s.namespace,
			Labels: map[string]string{
				"app":            "besu-config-manager",
				"component":      "node-operation",
				"operation-type": operation.Type,
				"node-type":      operation.NodeType,
			},
		},
		Data: map[string]string{
			"operation.json": string(operationData),
		},
	}

	return s.createOrUpdateConfigMap(configMap)
}

// GetNodeOperations retrieves all node operations from ConfigMaps
func (s *ConfigMapStorage) GetNodeOperations() ([]*config.NodeOperation, error) {
	configMaps, err := s.k8sClient.Clientset.CoreV1().ConfigMaps(s.namespace).List(
		nil, metav1.ListOptions{
			LabelSelector: "app=besu-config-manager,component=node-operation",
		})

	if err != nil {
		return nil, fmt.Errorf("failed to list node operation ConfigMaps: %v", err)
	}

	var operations []*config.NodeOperation
	for _, configMap := range configMaps.Items {
		operationData, exists := configMap.Data["operation.json"]
		if !exists {
			continue
		}

		var operation config.NodeOperation
		if err := json.Unmarshal([]byte(operationData), &operation); err != nil {
			continue // Skip invalid operations
		}

		operations = append(operations, &operation)
	}

	return operations, nil
}

// RemoveNodeConfig removes a node configuration from Kubernetes
func (s *ConfigMapStorage) RemoveNodeConfig(nodeType, nodeName string) error {
	configMapName := fmt.Sprintf("besu-%s-%s", nodeType, nodeName)
	configMapExists := false

	// Try to delete the ConfigMap
	err := s.k8sClient.Clientset.CoreV1().ConfigMaps(s.namespace).Delete(
		nil, configMapName, metav1.DeleteOptions{})

	if err != nil {
		if !errors.IsNotFound(err) {
			return fmt.Errorf("failed to delete node ConfigMap: %v", err)
		}
		// ConfigMap doesn't exist
	} else {
		configMapExists = true
		fmt.Printf("ConfigMap removed: %s\n", configMapName)
	}

	// Also try to delete the Secret if it exists
	secretName := fmt.Sprintf("besu-%s-%s-keys", nodeType, nodeName)
	s.k8sClient.Clientset.CoreV1().Secrets(s.namespace).Delete(
		nil, secretName, metav1.DeleteOptions{})

	// Update network topology to remove the node (regardless of ConfigMap existence)
	topology, err := s.GetNetworkTopology()
	if err == nil && topology != nil {
		removed := false
		switch nodeType {
		case "bootnode":
			if _, exists := topology.Bootnodes[nodeName]; exists {
				delete(topology.Bootnodes, nodeName)
				removed = true
			}
		case "validator":
			if _, exists := topology.Validators[nodeName]; exists {
				delete(topology.Validators, nodeName)
				removed = true
			}
		case "member":
			if _, exists := topology.Members[nodeName]; exists {
				delete(topology.Members, nodeName)
				removed = true
			}
		case "rpc":
			if _, exists := topology.RPCNodes[nodeName]; exists {
				delete(topology.RPCNodes, nodeName)
				removed = true
			}
		}

		if removed {
			topology.TotalNodes--
			s.StoreNetworkTopology(topology)
			fmt.Printf("Node removed from topology: %s-%s\n", nodeType, nodeName)
		} else if !configMapExists {
			// Neither ConfigMap nor topology entry exists
			return fmt.Errorf("node configuration does not exist: %s-%s", nodeType, nodeName)
		}
	}

	return nil
}

// UpdateStaticNodes updates the static-nodes.json ConfigMap
func (s *ConfigMapStorage) UpdateStaticNodes(enodes []string) error {
	staticNodesData, err := json.MarshalIndent(enodes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal static nodes: %v", err)
	}

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "besu-static-nodes",
			Namespace: s.namespace,
			Labels: map[string]string{
				"app":       "besu-config-manager",
				"component": "static-nodes",
			},
		},
		Data: map[string]string{
			"static-nodes.json": string(staticNodesData),
		},
	}

	return s.createOrUpdateConfigMap(configMap)
}

// GetStaticNodes retrieves the current static-nodes.json content from ConfigMap
func (s *ConfigMapStorage) GetStaticNodes() ([]string, error) {
	configMap, err := s.k8sClient.Clientset.CoreV1().ConfigMaps(s.namespace).Get(
		nil, "besu-static-nodes", metav1.GetOptions{})

	if err != nil {
		if errors.IsNotFound(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to get static nodes ConfigMap: %v", err)
	}

	staticNodesData, exists := configMap.Data["static-nodes.json"]
	if !exists {
		return []string{}, nil
	}

	var staticNodes []string
	if err := json.Unmarshal([]byte(staticNodesData), &staticNodes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal static nodes: %v", err)
	}

	return staticNodes, nil
}
