# Besu Config Generator

A comprehensive configuration generator for Hyperledger Besu blockchain networks supporting QBFT, IBFT2, and Clique consensus mechanisms with zero-gas private network capabilities.

## 🏗️ Architecture Overview

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP API      │    │  Configuration  │    │   Storage       │
│                 │    │   Generator     │    │   Backend       │
│ • REST endpoints│───▶│                 │───▶│                 │
│ • JSON requests │    │ • Genesis gen   │    │ • Kubernetes    │
│ • Validation    │    │ • Key creation  │    │ • Filesystem    │
│                 │    │ • Node configs  │    │ • Mock (dev)    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│    Crypto       │    │   Consensus     │    │    Network      │
│   Operations    │    │  Algorithms     │    │   Topology      │
│                 │    │                 │    │                 │
│ • ECDSA keys    │    │ • QBFT config   │    │ • Bootnodes     │
│ • Address gen   │    │ • IBFT2 setup   │    │ • Validators    │
│ • Enode URLs    │    │ • Clique params │    │ • Members/RPC   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 🔧 Core Algorithms & Processes

### 1. **Cryptographic Key Generation**
- **Algorithm**: ECDSA with secp256k1 curve
- **Process**: 
  - Generate 256-bit private key using crypto/rand
  - Derive public key via elliptic curve multiplication
  - Create Ethereum address from public key hash (Keccak256)
  - Format as enode:// URL for P2P discovery

### 2. **Consensus Configuration**
- **QBFT (Recommended)**: Byzantine Fault Tolerant with instant finality
  - Block period: 2s (configurable)
  - Epoch length: 30000 blocks
  - Request timeout: 10s
  - Validator set in genesis extra data
  
- **IBFT2**: Legacy Istanbul BFT implementation
- **Clique**: Proof of Authority for Ethereum compatibility

### 3. **Genesis Block Generation**
- **Zero-Gas Network**: BaseFeePerGas = 0x0, London fork enabled
- **Allocation Strategy**: Pre-funded development accounts
- **Gas Limits**: Maximum for private networks (0x1fffffffffffff)
- **Extra Data**: Consensus-specific validator encoding

### 4. **Network Topology Management**
- **Bootnode Discovery**: Static node registration for network entry
- **Validator Set**: Byzantine fault tolerant node selection  
- **Member Nodes**: Transaction processing without validation rights
- **RPC Nodes**: External API access points with enhanced APIs

## 🚀 Quick Start

### Option 1: Docker Deployment (Recommended)
```bash
# Build and deploy with volume mounts
./scripts/build-image.sh --push
./scripts/deploy-docker.sh --mode standalone --detached

# Generate a zero-gas QBFT network
curl -X POST http://localhost:8080/api/v1/genesis \
  -H "Content-Type: application/json" \
  -d '{"chainId": 1337, "consensus": "qbft", "blockPeriod": 2}'

# Create validator nodes
curl -X POST http://localhost:8080/api/v1/validator-config \
  -H "Content-Type: application/json" \
  -d '{"nodeName": "validator", "count": 4}'
```

### Option 2: Local Binary
```bash
# Build for current platform
./scripts/build-binary.sh

# Run in standalone mode
export RUN_MODE=standalone
export OUTPUT_DIR=./local-output
./archives/besu-config-generator-local
```

## 📋 Configuration Modes

### 🔹 Standalone Mode (Development)
- **Storage**: Local filesystem
- **Use Case**: Development, testing, CI/CD
- **Output**: Files in configurable directory
- **Benefits**: No external dependencies, full control

### 🔹 Kubernetes Mode (Production)
- **Storage**: ConfigMaps and Secrets
- **Use Case**: Production deployments
- **Output**: K8s resources for node deployment
- **Benefits**: Cloud-native, scalable, persistent

### 🔹 Simulation Mode (Debug)
- **Storage**: In-memory mock
- **Use Case**: Testing without K8s cluster
- **Output**: Logged operations
- **Benefits**: No setup required, fast iteration

## 🌐 API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | System health and status |
| `/api/v1/genesis` | POST | Generate genesis configuration |
| `/api/v1/bootnode-config` | POST | Create bootnode configurations |
| `/api/v1/validator-config` | POST | Generate validator nodes |
| `/api/v1/member-config` | POST | Create member nodes |
| `/api/v1/rpc-config` | POST | Setup RPC nodes |
| `/api/v1/network-info` | GET | Network topology overview |
| `/api/v1/scale-nodes` | POST | Scale existing node types |

## ⚙️ Environment Variables

### Core Configuration
```bash
# Application mode
RUN_MODE=standalone|kubernetes|debug

# Network defaults
BESU_DEFAULT_CHAIN_ID=1337
BESU_DEFAULT_CONSENSUS=qbft
BESU_DEFAULT_BLOCK_PERIOD=2

# Zero-gas network settings
BESU_ENABLE_ZERO_GAS_PRICE=true
BESU_DEFAULT_MIN_GAS_PRICE=0

# Node networking
BESU_DEFAULT_P2P_PORT=30303
BESU_DEFAULT_RPC_HTTP_PORT=8545
BESU_ENABLE_DISCOVERY=true
```

### Development Settings
```bash
# Enable development features
BESU_ENABLE_DEV_ACCOUNTS=true
BESU_DEFAULT_DEV_BALANCE=0x200000000000000000000000000000000000000000000000000000000000000

# Output configuration
OUTPUT_DIR=./local-output
GIN_MODE=debug
```

## 📁 Output Structure

```
local-output/
├── genesis.json              # Genesis block configuration
├── bootnodes.json            # Bootnode enode URLs
├── network.json              # Complete network topology
└── nodes/
    ├── bootnode-bootnode-0/
    │   ├── config.toml       # Besu configuration
    │   ├── private-key       # Node private key
    │   └── enode             # P2P discovery URL
    ├── validator-validator-0/
    └── member-member-0/
```

## 🔒 Zero-Gas Private Network Features

- **Free Transactions**: No gas fees for development
- **Instant Finality**: QBFT consensus with 2-second blocks
- **Pre-funded Accounts**: Multiple development accounts with large balances
- **Full API Access**: Complete Ethereum JSON-RPC compatibility
- **Private Discovery**: Closed network with controlled node access

## 🛠️ Build & Deploy Scripts

### Binary Building
```bash
# Multi-platform binary builds
./scripts/build-binary.sh --platforms linux/amd64,darwin/arm64

# Skip tests for faster builds
./scripts/build-binary.sh --skip-tests
```

### Docker Images
```bash
# Multi-architecture images (linux/amd64, linux/arm64)
./scripts/build-image.sh --push

# Single architecture build
./scripts/build-image.sh --single-arch
```

### Deployment
```bash
# Full Docker deployment with volumes
./scripts/deploy-docker.sh --detached --logs

# Local binary with custom output
./scripts/deploy-docker.sh --local --output-dir ./custom-output
```

## 📚 Documentation

- **[API Documentation](./docs/api.md)** - Complete API reference
- **[Implementation Guide](./docs/implementation.md)** - Technical details
- **[Deployment Guide](./docs/deployment.md)** - Production setup
- **[Configuration Reference](./docs/configuration.md)** - All options

## 🎯 Use Cases

1. **Development Networks**: Rapid blockchain prototyping
2. **CI/CD Testing**: Automated blockchain testing pipelines  
3. **Private Consortiums**: Enterprise blockchain networks
4. **Educational Environments**: Blockchain learning and experimentation
5. **Production Deployment**: Scalable private network infrastructure

## 🔄 Workflow Example

```bash
# 1. Generate network genesis
curl -X POST localhost:8080/api/v1/genesis \
  -d '{"chainId": 1337, "consensus": "qbft"}'

# 2. Create bootnodes for discovery
curl -X POST localhost:8080/api/v1/bootnode-config \
  -d '{"nodeName": "bootnode", "count": 2}'

# 3. Add validators for consensus
curl -X POST localhost:8080/api/v1/validator-config \
  -d '{"nodeName": "validator", "count": 4}'

# 4. Deploy member nodes
curl -X POST localhost:8080/api/v1/member-config \
  -d '{"nodeName": "member", "count": 2}'

# 5. Check network status
curl localhost:8080/api/v1/network-info
```

## 📄 License

MIT License - see [LICENSE](LICENSE) for details. 