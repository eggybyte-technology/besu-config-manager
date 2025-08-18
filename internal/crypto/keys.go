package crypto

import (
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/crypto/secp256k1"
)

// KeyPair represents a public/private key pair
type KeyPair struct {
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
	Address    string `json:"address"`
}

// GenerateKeyPair generates a new ECDSA key pair
func GenerateKeyPair() (*KeyPair, error) {
	// Generate private key
	privateKeyECDSA, err := ecdsa.GenerateKey(secp256k1.S256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %v", err)
	}

	// Convert private key to hex string (without 0x prefix)
	privateKeyBytes := crypto.FromECDSA(privateKeyECDSA)
	privateKeyHex := hex.EncodeToString(privateKeyBytes)

	// Get public key
	publicKeyECDSA := &privateKeyECDSA.PublicKey
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	publicKeyHex := hex.EncodeToString(publicKeyBytes)

	// Get address
	address := crypto.PubkeyToAddress(*publicKeyECDSA)

	return &KeyPair{
		PrivateKey: privateKeyHex,
		PublicKey:  publicKeyHex,
		Address:    address.Hex(),
	}, nil
}

// GenerateEnode creates an enode string from public key and host
func GenerateEnode(publicKey, host string, port int) string {
	// Remove 0x prefix if present
	publicKey = strings.TrimPrefix(publicKey, "0x")

	// For besu, we need the uncompressed public key without the 04 prefix
	if strings.HasPrefix(publicKey, "04") {
		publicKey = publicKey[2:]
	}

	return fmt.Sprintf("enode://%s@%s:%d", publicKey, host, port)
}

// ValidatePrivateKey validates a private key string
func ValidatePrivateKey(privateKeyHex string) error {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	if len(privateKeyHex) != 64 {
		return fmt.Errorf("private key must be 64 characters long")
	}

	_, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return fmt.Errorf("invalid private key format: %v", err)
	}

	return nil
}

// PublicKeyFromPrivate derives public key from private key
func PublicKeyFromPrivate(privateKeyHex string) (string, error) {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("invalid private key format: %v", err)
	}

	privateKeyECDSA, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to convert to ECDSA key: %v", err)
	}

	publicKeyECDSA := &privateKeyECDSA.PublicKey
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)

	return hex.EncodeToString(publicKeyBytes), nil
}

// AddressFromPrivate derives address from private key
func AddressFromPrivate(privateKeyHex string) (string, error) {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("invalid private key format: %v", err)
	}

	privateKeyECDSA, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to convert to ECDSA key: %v", err)
	}

	address := crypto.PubkeyToAddress(privateKeyECDSA.PublicKey)

	return address.Hex(), nil
}
