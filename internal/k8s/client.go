package k8s

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Client wraps the Kubernetes clientset with additional functionality
type Client struct {
	Clientset *kubernetes.Clientset
	Config    *rest.Config
	InCluster bool
}

// NewClient creates a new Kubernetes client
// It attempts to connect to Kubernetes using various methods and provides helpful error messages
func NewClient(kubeconfigPath string) (*Client, error) {
	var config *rest.Config
	var err error
	var inCluster bool

	log.Printf("Attempting to create Kubernetes client...")

	// Method 1: Try in-cluster configuration first
	config, err = rest.InClusterConfig()
	if err == nil {
		log.Printf("Successfully created in-cluster Kubernetes config")
		inCluster = true
	} else {
		log.Printf("In-cluster config not available: %v", err)

		// Method 2: Try using provided kubeconfig path
		if kubeconfigPath != "" {
			log.Printf("Attempting to use kubeconfig from: %s", kubeconfigPath)
			config, err = clientcmd.BuildConfigFromFlags("", kubeconfigPath)
			if err == nil {
				log.Printf("Successfully loaded kubeconfig from: %s", kubeconfigPath)
			} else {
				log.Printf("Failed to load kubeconfig from %s: %v", kubeconfigPath, err)
			}
		}

		// Method 3: Try default kubeconfig locations
		if config == nil {
			defaultPaths := getDefaultKubeconfigPaths()
			for _, path := range defaultPaths {
				if _, fileErr := os.Stat(path); fileErr == nil {
					log.Printf("Attempting to use kubeconfig from: %s", path)
					config, err = clientcmd.BuildConfigFromFlags("", path)
					if err == nil {
						log.Printf("Successfully loaded kubeconfig from: %s", path)
						break
					} else {
						log.Printf("Failed to load kubeconfig from %s: %v", path, err)
					}
				}
			}
		}

		// Method 4: Try loading from KUBECONFIG environment variable
		if config == nil {
			if kubeconfigEnv := os.Getenv("KUBECONFIG"); kubeconfigEnv != "" {
				log.Printf("Attempting to use KUBECONFIG environment variable: %s", kubeconfigEnv)
				config, err = clientcmd.BuildConfigFromFlags("", kubeconfigEnv)
				if err == nil {
					log.Printf("Successfully loaded kubeconfig from KUBECONFIG env var")
				} else {
					log.Printf("Failed to load kubeconfig from KUBECONFIG env var: %v", err)
				}
			}
		}
	}

	// If we still don't have a config, return a comprehensive error
	if config == nil {
		return nil, createKubernetesConnectionError(err)
	}

	// Create the clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes clientset: %v\n\nThis usually indicates a configuration problem. Consider running in standalone mode with RUN_MODE=standalone", err)
	}

	client := &Client{
		Clientset: clientset,
		Config:    config,
		InCluster: inCluster,
	}

	// Test the connection
	if err := client.TestConnection(); err != nil {
		return nil, fmt.Errorf("kubernetes connection test failed: %v\n\nKubernetes is not accessible. Consider running in standalone mode with RUN_MODE=standalone", err)
	}

	log.Printf("Successfully connected to Kubernetes cluster")
	log.Printf("Kubernetes server version: %s", client.GetServerVersion())

	return client, nil
}

// TestConnection verifies that the Kubernetes client can connect to the cluster
func (c *Client) TestConnection() error {
	// Try to get server version as a connection test
	_, err := c.Clientset.Discovery().ServerVersion()
	if err != nil {
		return fmt.Errorf("failed to connect to Kubernetes API server: %v", err)
	}

	return nil
}

// GetServerVersion returns the Kubernetes server version
func (c *Client) GetServerVersion() string {
	version, err := c.Clientset.Discovery().ServerVersion()
	if err != nil {
		return "unknown"
	}
	return version.String()
}

// IsConnected checks if the client is still connected to Kubernetes
func (c *Client) IsConnected() bool {
	_, err := c.Clientset.Discovery().ServerVersion()
	return err == nil
}

// GetNamespaces returns a list of available namespaces (for debugging)
func (c *Client) GetNamespaces() ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	namespaces, err := c.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %v", err)
	}

	var names []string
	for _, ns := range namespaces.Items {
		names = append(names, ns.Name)
	}

	return names, nil
}

// ValidateNamespace checks if the specified namespace exists
func (c *Client) ValidateNamespace(namespace string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := c.Clientset.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("namespace '%s' not found or not accessible: %v", namespace, err)
	}

	return nil
}

// getDefaultKubeconfigPaths returns common kubeconfig file locations
func getDefaultKubeconfigPaths() []string {
	var paths []string

	// Add home directory kubeconfig
	if homeDir, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(homeDir, ".kube", "config"))
	}

	// Add current directory kubeconfig
	paths = append(paths, "./kubeconfig")
	paths = append(paths, "./config")
	paths = append(paths, "./.kube/config")

	return paths
}

// createKubernetesConnectionError creates a comprehensive error message when Kubernetes connection fails
func createKubernetesConnectionError(originalErr error) error {
	errorMsg := `Failed to connect to Kubernetes cluster.

Possible solutions:

1. Run in standalone mode (recommended for development/testing):
   export RUN_MODE=standalone
   
2. Ensure you have a valid kubeconfig file:
   - ~/.kube/config (default location)
   - Set KUBECONFIG environment variable
   - Use --kubeconfig flag
   
3. If running in a Kubernetes pod:
   - Ensure the pod has appropriate RBAC permissions
   - Check if the ServiceAccount has access to required resources
   
4. Verify Kubernetes cluster is accessible:
   kubectl cluster-info
   
5. For Docker development:
   Use the deploy script with --local flag:
   ./scripts/deploy-docker.sh --local

Original error: %v`

	return fmt.Errorf(errorMsg, originalErr)
}
