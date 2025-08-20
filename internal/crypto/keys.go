package crypto

import (
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/eggybyte-technology/besu-config-manager/internal/logger"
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
	logger.Log.Debug("Generating new ECDSA key pair")
	// Generate private key
	privateKeyECDSA, err := ecdsa.GenerateKey(secp256k1.S256(), rand.Reader)
	if err != nil {
		logger.Log.Error("Failed to generate ECDSA private key: %v", err)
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

	logger.Log.Debug("Successfully generated key pair for address %s", address.Hex())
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

	enode := fmt.Sprintf("enode://%s@%s:%d", publicKey, host, port)
	logger.Log.Debug("Generated enode: %s", enode)
	return enode
}

// ValidatePrivateKey validates a private key string
func ValidatePrivateKey(privateKeyHex string) error {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	if len(privateKeyHex) != 64 {
		err := fmt.Errorf("private key must be 64 characters long, but got %d", len(privateKeyHex))
		logger.Log.Error("Private key validation failed: %v", err)
		return err
	}

	_, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		logger.Log.Error("Invalid private key hex format: %v", err)
		return fmt.Errorf("invalid private key format: %v", err)
	}

	logger.Log.Debug("Private key validated successfully")
	return nil
}

// PublicKeyFromPrivate derives public key from private key
func PublicKeyFromPrivate(privateKeyHex string) (string, error) {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		logger.Log.Error("Failed to decode private key hex: %v", err)
		return "", fmt.Errorf("invalid private key format: %v", err)
	}

	privateKeyECDSA, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		logger.Log.Error("Failed to convert private key to ECDSA: %v", err)
		return "", fmt.Errorf("failed to convert to ECDSA key: %v", err)
	}

	publicKeyECDSA := &privateKeyECDSA.PublicKey
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)

	publicKeyHex := hex.EncodeToString(publicKeyBytes)
	logger.Log.Debug("Derived public key from private key")
	return publicKeyHex, nil
}

// AddressFromPrivate derives address from private key
func AddressFromPrivate(privateKeyHex string) (string, error) {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		logger.Log.Error("Failed to decode private key hex for address derivation: %v", err)
		return "", fmt.Errorf("invalid private key format: %v", err)
	}

	privateKeyECDSA, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		logger.Log.Error("Failed to convert private key to ECDSA for address derivation: %v", err)
		return "", fmt.Errorf("failed to convert to ECDSA key: %v", err)
	}

	address := crypto.PubkeyToAddress(privateKeyECDSA.PublicKey)

	addressHex := address.Hex()
	logger.Log.Debug("Derived address %s from private key", addressHex)
	return addressHex, nil
}
