# Besu Config Manager

A comprehensive configuration manager for Hyperledger Besu blockchain networks supporting **QBFT**, **IBFT2**, and **Clique** consensus mechanisms with **dynamic node management** and zero-gas private network capabilities.

🚀 **Enterprise-grade blockchain network management with real-time dynamic node operations!**

## 🆕 Key Features

### Core Capabilities
- **Multi-Consensus Support**: QBFT (recommended), IBFT2, and Clique consensus mechanisms
- **Zero-Gas Networks**: Development-friendly networks with free transactions
- **Enterprise Security**: Production-ready with comprehensive security controls
- **Kubernetes Native**: Full ConfigMap and Secret integration for cloud-native deployments

### 🔄 Dynamic Node Management
- **Real-time Node Operations**: Add/remove nodes without network rebuilds
- **Smart Impact Analysis**: Automatic calculation of required restarts and network impact
- **Operations Audit Trail**: Complete history of all network changes with timestamps
- **Static Nodes Auto-sync**: Automatic maintenance of static-nodes.json across the network
- **Topology Visualization**: Real-time network topology with node status tracking

### 🎯 Network Impact Matrix

| Node Type | Add Impact | Remove Impact | Required Actions |
|-----------|------------|---------------|------------------|
| **Bootnode** | Minimal | Minimal | Update static-nodes.json, restart bootnodes only |
| **Validator** | High | High | Update genesis.json + static-nodes.json, restart entire network |
| **Member** | Minimal | Minimal | Update static-nodes.json, restart bootnodes only |
| **RPC** | Minimal | Minimal | Update static-nodes.json, restart bootnodes only |

## 🏗️ Architecture Overview

```mermaid
flowchart TD
    subgraph "Client Layer"
        CLI[CLI Interface]
        API[REST API Client]
        HELM[Helm Charts]
    end
    
    subgraph "API Layer"
        HTTP[HTTP Server<br/>Gin Framework]
        AUTH[Request Validation]
        RATE[Rate Limiting]
    end
    
    subgraph "Core Services"
        GEN[Genesis Generator]
        CONFIG[Node Config Manager]
        CRYPTO[Cryptographic Services]
        DYNAMIC[Dynamic Node Manager]
        AUDIT[Audit Logger]
    end
    
    subgraph "Storage Layer"
        K8S[Kubernetes ConfigMaps]
        FS[Filesystem Storage]
        TOPO[Network Topology]
        OPS[Operations History]
    end
    
    CLI --> HTTP
    API --> HTTP
    HELM --> HTTP
    
    HTTP --> AUTH
    AUTH --> RATE
    RATE --> GEN
    RATE --> CONFIG
    RATE --> CRYPTO
    RATE --> DYNAMIC
    
    GEN --> K8S
    GEN --> FS
    CONFIG --> TOPO
    DYNAMIC --> OPS
    DYNAMIC --> AUDIT
    
    K8S --> TOPO
    FS --> OPS
```

## 🚀 Quick Start

### Option 1: Kubernetes Deployment (Recommended)

```bash
# Deploy with Helm
helm install eggybyte-chain ./helm/eggybyte-chain \
  --namespace eggybyte-chain \
  --create-namespace \
  --set global.chainId=1337 \
  --set global.consensus=qbft

# Verify deployment
kubectl get pods -n eggybyte-chain
kubectl logs -f deployment/eggybyte-chain-besu-config-manager -n eggybyte-chain
```

### Option 2: Docker Standalone

```bash
# Run with Docker
docker run -d \
  --name besu-config-manager \
  -p 8080:8080 \
  -e RUN_MODE=standalone \
  -e OUTPUT_DIR=/app/output \
  -v $(pwd)/besu-configs:/app/output \
  eggybyte/besu-config-manager:latest

# Generate a zero-gas QBFT network
curl -X POST http://localhost:8080/api/v1/genesis \
  -H "Content-Type: application/json" \
  -d '{"chainId": 1337, "consensus": "qbft", "blockPeriod": 2}'
```

### Option 3: Local Binary

```bash
# Build from source
./scripts/build-binary.sh

# Run in standalone mode
export RUN_MODE=standalone
export OUTPUT_DIR=./local-output
export BESU_ENABLE_DYNAMIC_NODES=true
./archives/besu-config-manager-local
```

## 🔧 Dynamic Node Management

### Adding Nodes

```bash
# Add a new validator (requires full network restart)
curl -X POST http://localhost:8080/api/v1/nodes/add \
  -H "Content-Type: application/json" \
  -d '{
    "nodeType": "validator",
    "nodeName": "new-validator",
    "count": 1
  }'

# Add multiple member nodes (minimal impact)
curl -X POST http://localhost:8080/api/v1/nodes/add \
  -H "Content-Type: application/json" \
  -d '{
    "nodeType": "member", 
    "nodeName": "member-batch",
    "count": 3
  }'
```

### Network Topology

```bash
# Get current network topology
curl http://localhost:8080/api/v1/topology

# View operations history
curl http://localhost:8080/api/v1/operations

# Get static nodes configuration
curl http://localhost:8080/api/v1/static-nodes
```

### Impact Analysis

```bash
# Preview impact before making changes
curl "http://localhost:8080/api/v1/impact?nodeType=validator&operation=add"

# Response includes required actions and downtime estimation
{
  "requiresGenesisUpdate": true,
  "requiresAllNodesRestart": true,
  "estimatedDowntime": "5-10 minutes",
  "recommendedActions": [
    "Update genesis.json with new validator set",
    "Restart entire network"
  ]
}
```

## 📁 Output Structure

### Kubernetes Mode
Configurations stored in ConfigMaps:
- `besu-genesis` - Genesis block configuration
- `besu-network-topology` - Real-time network topology
- `besu-operations-history` - Complete audit trail
- `besu-static-nodes` - Current static-nodes.json
- `besu-bootnode-{name}-{index}` - Individual node configs

### Standalone Mode
```
output/
├── genesis.json              # Genesis block configuration
├── network-topology.json     # Network topology with all nodes
├── operations-history.json   # Complete operations audit trail
├── static-nodes.json         # Current static nodes list
└── nodes/
    ├── bootnode-bootnode-0/
    │   ├── config.toml       # Besu configuration
    │   ├── private-key       # Node private key
    │   ├── address           # Ethereum address
    │   └── enode             # P2P discovery URL
    ├── validator-validator-0/
    └── member-member-0/
```

## 🔒 Zero-Gas Private Network Features

- **Free Transactions**: `baseFeePerGas = 0x0` for development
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

### Testing
```bash
# Run comprehensive tests
./scripts/test-binary.sh

# Test Docker deployment
./scripts/test-docker.sh
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default | Mode |
|----------|-------------|---------|------|
| `RUN_MODE` | Application mode | `kubernetes` | `standalone`, `kubernetes` |
| `PORT` | HTTP server port | `8080` | All |
| `NAMESPACE` | Kubernetes namespace | `default` | Kubernetes |
| `OUTPUT_DIR` | Output directory | `/tmp/besu-configs` | Standalone |
| `BESU_DEFAULT_CHAIN_ID` | Default chain ID | `1337` | All |
| `BESU_DEFAULT_CONSENSUS` | Default consensus | `qbft` | All |
| `BESU_ENABLE_ZERO_GAS_PRICE` | Enable zero gas networks | `true` | All |
| `BESU_ENABLE_DYNAMIC_NODES` | Enable dynamic management | `true` | All |
| `BESU_AUTO_RESTART_POLICY` | Restart policy | `manual` | All |
| `BESU_VALIDATE_NODE_NAMES` | Validate node names | `true` | All |
| `BESU_ENABLE_AUDIT_LOGGING` | Enable audit logs | `true` | All |

### Consensus Configuration

#### QBFT (Recommended)
```json
{
  "qbft": {
    "blockperiodseconds": 2,
    "epochlength": 30000,
    "requesttimeoutseconds": 10,
    "validators": ["0x..."]
  }
}
```

#### IBFT2 (Legacy)
```json
{
  "ibft2": {
    "blockperiodseconds": 2,
    "epochlength": 30000,
    "requesttimeoutseconds": 10,
    "validators": ["0x..."]
  }
}
```

#### Clique (Ethereum Compatible)
```json
{
  "clique": {
    "period": 2,
    "epoch": 30000
  }
}
```

## 📚 API Documentation

### Core Endpoints
- `GET /health` - Health check and system status
- `GET /info` - Application information and version
- `POST /api/v1/genesis` - Generate genesis configuration
- `POST /api/v1/nodes/add` - Add nodes dynamically
- `POST /api/v1/nodes/remove` - Remove nodes
- `GET /api/v1/topology` - Get network topology
- `GET /api/v1/operations` - Operations history
- `GET /api/v1/static-nodes` - Current static nodes

### Dynamic Management Endpoints
- `GET /api/v1/impact` - Calculate operation impact
- `POST /api/v1/bootnode-config` - Generate bootnode config
- `POST /api/v1/validator-config` - Generate validator config
- `POST /api/v1/member-config` - Generate member config
- `POST /api/v1/rpc-config` - Generate RPC config

## 🎯 Use Cases

1. **Development Networks**: Rapid blockchain prototyping with zero-gas transactions
2. **CI/CD Testing**: Automated blockchain testing pipelines with dynamic scaling
3. **Private Consortiums**: Enterprise blockchain networks with controlled access
4. **Educational Environments**: Learning and experimentation platforms
5. **Production Deployment**: Scalable private network infrastructure with operational governance

## 🔄 Dynamic Operations Workflow

```bash
# 1. Check current network status
curl http://localhost:8080/api/v1/topology

# 2. Analyze impact of planned change
curl "http://localhost:8080/api/v1/impact?nodeType=member&operation=add"

# 3. Execute the change
curl -X POST http://localhost:8080/api/v1/nodes/add \
  -d '{"nodeType": "member", "nodeName": "new-member", "count": 1}'

# 4. Verify operation completion
curl http://localhost:8080/api/v1/operations

# 5. Check updated topology
curl http://localhost:8080/api/v1/topology
```

## 🚦 Best Practices

### 1. Node Addition Strategy
- **Members/RPC**: Can be added during business hours (minimal impact)
- **Validators**: Schedule during maintenance windows (requires full restart)
- **Bootnodes**: Plan during low-traffic periods (affects discovery)

### 2. Network Monitoring
- Monitor operations history for unusual activity
- Set up alerts for failed dynamic operations
- Regular topology consistency checks

### 3. Security Considerations
- Enable audit logging for all dynamic operations
- Validate node names to prevent conflicts
- Use manual restart policy for production environments

## 🏷️ Version Information

- **Current Version**: 1.0.0
- **Go Version**: 1.24.5
- **Besu Compatibility**: 25.7.0+
- **Kubernetes**: 1.19+

## 📄 Documentation

- **[API Reference](./docs/api.md)** - Complete API documentation
- **[Configuration Guide](./docs/configuration.md)** - All configuration options
- **[Deployment Guide](./docs/deployment.md)** - Production deployment instructions
- **[Implementation Details](./docs/implementation.md)** - Technical architecture details

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

## 🆘 Support

For issues and questions:
- Create an issue on GitHub
- Check existing documentation
- Review the API examples in `/docs/api.md` 