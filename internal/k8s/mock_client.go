package k8s

import (
	"log"
)

// MockClient provides a mock implementation for non-Kubernetes environments
type MockClient struct{}

// NewMockClient creates a new mock Kubernetes client
func NewMockClient() *Client {
	log.Println("🔧 Running in standalone mode - using mock Kubernetes client")
	return &Client{
		Clientset: nil, // No real client in mock mode
	}
}

// IsMockMode checks if the client is running in mock mode
func (c *Client) IsMockMode() bool {
	return c.Clientset == nil
}

// MockOperation logs a mock operation for debugging
func (c *Client) MockOperation(operation, resource string) {
	if c.IsMockMode() {
		log.Printf("🎭 MOCK: %s %s (would execute in Kubernetes mode)", operation, resource)
	}
}
