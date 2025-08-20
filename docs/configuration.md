# Configuration Reference

Complete configuration reference for Besu Config Manager.

## 🎯 Overview

The Besu Config Manager supports comprehensive configuration through environment variables, command-line flags, and default settings. This reference covers all available options for customizing the service behavior.

## 🔧 Core Configuration

### Application Mode

| Variable | Description | Default | Options |
|----------|-------------|---------|---------|
| `RUN_MODE` | Application runtime mode | `kubernetes` | `standalone`, `kubernetes`, `debug` |
| `PORT` | HTTP server port | `8080` | `1-65535` |
| `GIN_MODE` | Web framework mode | `release` | `debug`, `release`, `test` |

#### Mode Aliases

The following aliases are supported for `RUN_MODE`:
- **Standalone**: `standalone`, `debug`, `local`, `filesystem`
- **Kubernetes**: `kubernetes`, `k8s`, `cluster`

### Storage Configuration

#### Standalone Mode

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `OUTPUT_DIR` | Output directory for configurations | `/tmp/besu-configs` | `./local-output`, `/opt/besu` |

#### Kubernetes Mode

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `NAMESPACE` | Kubernetes namespace | `default` | `besu-chain`, `blockchain` |
| `KUBECONFIG` | Path to kubeconfig file | (auto-detect) | `~/.kube/config` |
| `IN_CLUSTER` | Running inside K8s cluster | (auto-detect) | `true`, `false` |

## 🌐 Network Configuration

### Chain Defaults

| Variable | Description | Default | Range/Options |
|----------|-------------|---------|---------------|
| `BESU_DEFAULT_CHAIN_ID` | Default blockchain chain ID | `1337` | `1-9999999999` |
| `BESU_DEFAULT_CONSENSUS` | Default consensus mechanism | `qbft` | `qbft`, `ibft2`, `clique` |
| `BESU_DEFAULT_BLOCK_PERIOD` | Default block time in seconds | `2` | `1-3600` |
| `BESU_DEFAULT_EPOCH_LENGTH` | Default epoch length for consensus | `30000` | `1-1000000` |
| `BESU_DEFAULT_REQUEST_TIMEOUT` | Default consensus request timeout | `10` | `1-300` |

### Node Networking

| Variable | Description | Default | Range |
|----------|-------------|---------|-------|
| `BESU_DEFAULT_P2P_PORT` | Default P2P communication port | `30303` | `1024-65535` |
| `BESU_DEFAULT_RPC_HTTP_PORT` | Default HTTP RPC port | `8545` | `1024-65535` |
| `BESU_DEFAULT_RPC_WS_PORT` | Default WebSocket RPC port | `8546` | `1024-65535` |
| `BESU_DEFAULT_METRICS_PORT` | Default metrics port | `9545` | `1024-65535` |
| `BESU_DEFAULT_DATA_PATH` | Default data directory path | `/data` | Any valid path |

### Network Security

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `BESU_DEFAULT_HOST_ALLOWLIST` | Default host allowlist | `*` | `localhost,*.example.com` |
| `BESU_DEFAULT_CORS_ORIGINS` | Default CORS origins | `*` | `https://*.example.com` |
| `BESU_ENABLE_DISCOVERY` | Enable P2P discovery | `true` | `true`, `false` |
| `BESU_ENABLE_BOOTNODES` | Enable bootnode configuration | `true` | `true`, `false` |

## 💰 Zero-Gas Network Configuration

### Gas Price Settings

| Variable | Description | Default | Range |
|----------|-------------|---------|-------|
| `BESU_ENABLE_ZERO_GAS_PRICE` | Enable zero gas price networks | `true` | `true`, `false` |
| `BESU_DEFAULT_MIN_GAS_PRICE` | Default minimum gas price | `0` | `0-9999999999999999999` |
| `BESU_DEFAULT_TARGET_GAS_LIMIT` | Default target gas limit | `0x1fffffffffffff` | Hex string |

### Transaction Pool

| Variable | Description | Default | Range |
|----------|-------------|---------|-------|
| `BESU_DEFAULT_TX_POOL_MAX_SIZE` | Default transaction pool size | `4096` | `100-100000` |
| `BESU_DEFAULT_TX_POOL_RETENTION` | Default pool retention hours | `24` | `1-168` |

## 🔄 Dynamic Node Management Configuration

### Node Validation Settings

| Variable | Description | Default | Options |
|----------|-------------|---------|---------|
| `BESU_ENABLE_DYNAMIC_NODES` | Enable dynamic node management | `true` | `true`, `false` |
| `BESU_VALIDATE_NODE_NAMES` | Validate node name uniqueness | `true` | `true`, `false` |
| `BESU_ALLOW_DUPLICATE_NODES` | Allow duplicate node configurations | `false` | `true`, `false` |

### Network Impact Configuration

| Variable | Description | Default | Options |
|----------|-------------|---------|---------|
| `BESU_AUTO_RESTART_POLICY` | Automatic restart policy for node changes | `manual` | `manual`, `auto`, `conditional` |
| `BESU_IMPACT_ANALYSIS_ENABLED` | Enable network impact analysis | `true` | `true`, `false` |
| `BESU_MAX_DOWNTIME_MINUTES` | Maximum acceptable downtime for changes | `10` | `1-120` |

### Operations History

| Variable | Description | Default | Range |
|----------|-------------|---------|-------|
| `BESU_OPERATIONS_HISTORY_SIZE` | Maximum operations to store in history | `1000` | `100-10000` |
| `BESU_OPERATIONS_RETENTION_DAYS` | Days to retain operation history | `30` | `1-365` |
| `BESU_ENABLE_AUDIT_LOGGING` | Enable detailed audit logging | `true` | `true`, `false` |

### Static Nodes Management

| Variable | Description | Default | Options |
|----------|-------------|---------|---------|
| `BESU_AUTO_UPDATE_STATIC_NODES` | Automatically update static-nodes.json | `true` | `true`, `false` |
| `BESU_STATIC_NODES_BACKUP` | Create backup before updating static nodes | `true` | `true`, `false` |
| `BESU_BOOTNODE_SYNC_INTERVAL` | Interval to sync bootnode configurations (seconds) | `300` | `60-3600` |

## 🛠️ Development Configuration

### Development Accounts

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `BESU_ENABLE_DEV_ACCOUNTS` | Enable development accounts | `true` | `true`, `false` |
| `BESU_DEFAULT_DEV_BALANCE` | Default balance for dev accounts | `0x200000000000000000000000000000000000000000000000000000000000000` | Hex string |

### Debug Features

| Variable | Description | Default | Options |
|----------|-------------|---------|---------|
| `GIN_MODE` | Gin framework logging mode | `release` | `debug`, `release`, `test` |

## 📋 Node Configuration Templates

### Bootnode Configuration

Default configuration for bootnode instances:

```toml
# Data and logging
data-path = "/data"
logging = "INFO"

# RPC configuration (limited for bootnodes)
rpc-http-enabled = true
rpc-ws-enabled = true
rpc-http-port = 8545
rpc-ws-port = 8546
rpc-http-api = ["NET", "ETH"]
rpc-ws-api = ["NET", "ETH"]

# P2P networking
p2p-enabled = true
p2p-port = 30303
discovery-enabled = true

# Mining disabled for bootnodes
miner-enabled = false

# Zero gas price configuration
min-gas-price = 0
target-gas-limit = 0x1fffffffffffff
```

### Validator Configuration

Default configuration for validator nodes:

```toml
# Data and logging
data-path = "/data"
logging = "INFO"

# Enhanced RPC for validators
rpc-http-enabled = true
rpc-ws-enabled = true
rpc-http-port = 8545
rpc-ws-port = 8546
rpc-http-api = ["ETH", "NET", "WEB3", "QBFT"]
rpc-ws-api = ["ETH", "NET", "WEB3", "QBFT"]

# P2P networking
p2p-enabled = true
p2p-port = 30303
discovery-enabled = true

# Mining enabled for block production
miner-enabled = true
block-creation-rate = 2

# Metrics and monitoring
metrics-enabled = true
metrics-port = 9545
```

### Member Node Configuration

Default configuration for member (non-validator) nodes:

```toml
# Data and logging
data-path = "/data"
logging = "INFO"

# Standard RPC configuration
rpc-http-enabled = true
rpc-ws-enabled = true
rpc-http-port = 8545
rpc-ws-port = 8546
rpc-http-api = ["ETH", "NET", "WEB3"]
rpc-ws-api = ["ETH", "NET", "WEB3"]

# P2P networking
p2p-enabled = true
p2p-port = 30303
discovery-enabled = true

# Mining disabled for members
miner-enabled = false

# Transaction pool configuration
tx-pool-max-size = 4096
tx-pool-retention-hours = 24
```

### RPC Node Configuration

Default configuration for dedicated RPC nodes:

```toml
# Data and logging
data-path = "/data"
logging = "INFO"

# Full RPC API access
rpc-http-enabled = true
rpc-ws-enabled = true
rpc-http-port = 8545
rpc-ws-port = 8546
rpc-http-api = ["ETH", "NET", "WEB3", "DEBUG", "TRACE", "TXPOOL", "ADMIN"]
rpc-ws-api = ["ETH", "NET", "WEB3", "DEBUG", "TRACE", "TXPOOL"]

# Enhanced transaction pool for RPC load
tx-pool-max-size = 8192
tx-pool-retention-hours = 24

# P2P networking
p2p-enabled = true
p2p-port = 30303
discovery-enabled = true

# Mining disabled for RPC nodes
miner-enabled = false
```

## 🔍 Consensus-Specific Configuration

### QBFT Configuration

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

#### QBFT Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `QBFT_BLOCK_PERIOD` | Block time in seconds | `2` |
| `QBFT_EPOCH_LENGTH` | Blocks per epoch | `30000` |
| `QBFT_REQUEST_TIMEOUT` | Request timeout | `10` |

### IBFT2 Configuration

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

### Clique Configuration

```json
{
  "clique": {
    "period": 2,
    "epoch": 30000
  }
}
```

## 🚀 Performance Tuning

### Memory Configuration

| Parameter | Description | Default | Production |
|-----------|-------------|---------|------------|
| Transaction Pool Size | Max transactions in pool | `4096` | `8192-16384` |
| Pool Retention | Hours to keep transactions | `24` | `12-48` |
| Fast Sync Min Peers | Minimum peers for fast sync | `1` | `3-5` |

### Network Performance

| Parameter | Description | Default | High-Load |
|-----------|-------------|---------|-----------|
| Max Peers | Maximum connected peers | `25` | `50-100` |
| Discovery Refresh | Peer discovery refresh rate | `30s` | `15s` |
| Connection Timeout | Peer connection timeout | `60s` | `30s` |

## 🔐 Security Configuration

### Network Security

```bash
# Restrict host access
BESU_DEFAULT_HOST_ALLOWLIST="localhost,api.example.com"

# Limit CORS origins
BESU_DEFAULT_CORS_ORIGINS="https://app.example.com,https://admin.example.com"

# Disable unnecessary APIs in production
BESU_PRODUCTION_RPC_APIS="ETH,NET,WEB3"
```

### Access Control

```bash
# Disable development features in production
BESU_ENABLE_DEV_ACCOUNTS=false
BESU_ENABLE_ZERO_GAS_PRICE=false
GIN_MODE=release

# Set minimum gas price for production
BESU_DEFAULT_MIN_GAS_PRICE=1000000000
```

### Dynamic Node Management Security

```bash
# Secure dynamic node management
BESU_VALIDATE_NODE_NAMES=true
BESU_ALLOW_DUPLICATE_NODES=false
BESU_ENABLE_AUDIT_LOGGING=true

# Network change policies
BESU_AUTO_RESTART_POLICY=manual
BESU_MAX_DOWNTIME_MINUTES=5
```

## 📊 Monitoring Configuration

### Metrics and Logging

| Variable | Description | Default | Options |
|----------|-------------|---------|---------|
| `METRICS_ENABLED` | Enable Prometheus metrics | `true` | `true`, `false` |
| `LOG_LEVEL` | Application log level | `INFO` | `DEBUG`, `INFO`, `WARN`, `ERROR` |
| `LOG_FORMAT` | Log output format | `text` | `text`, `json` |

### Health Check Configuration

```bash
# Health check endpoint configuration
HEALTH_CHECK_TIMEOUT=5s
HEALTH_CHECK_INTERVAL=30s
HEALTH_CHECK_RETRIES=3
```

## 🌍 Environment-Specific Examples

### Development Environment

```bash
# Development configuration
RUN_MODE=standalone
OUTPUT_DIR=./local-output
GIN_MODE=debug
BESU_ENABLE_ZERO_GAS_PRICE=true
BESU_ENABLE_DEV_ACCOUNTS=true
BESU_DEFAULT_CHAIN_ID=1337
BESU_DEFAULT_CONSENSUS=qbft
BESU_DEFAULT_BLOCK_PERIOD=2

# Dynamic node management (development)
BESU_ENABLE_DYNAMIC_NODES=true
BESU_AUTO_RESTART_POLICY=auto
BESU_OPERATIONS_HISTORY_SIZE=100
```

### Testing Environment

```bash
# Testing configuration
RUN_MODE=standalone
OUTPUT_DIR=/tmp/besu-test
GIN_MODE=release
BESU_ENABLE_ZERO_GAS_PRICE=true
BESU_ENABLE_DEV_ACCOUNTS=false
BESU_DEFAULT_CHAIN_ID=3333
BESU_DEFAULT_CONSENSUS=qbft
BESU_DEFAULT_BLOCK_PERIOD=1

# Dynamic node management (testing)
BESU_ENABLE_DYNAMIC_NODES=true
BESU_AUTO_RESTART_POLICY=conditional
BESU_IMPACT_ANALYSIS_ENABLED=true
```

### Production Environment

```bash
# Production configuration
RUN_MODE=kubernetes
NAMESPACE=besu-production
GIN_MODE=release
BESU_ENABLE_ZERO_GAS_PRICE=false
BESU_ENABLE_DEV_ACCOUNTS=false
BESU_DEFAULT_CHAIN_ID=8888
BESU_DEFAULT_CONSENSUS=qbft
BESU_DEFAULT_BLOCK_PERIOD=5
BESU_DEFAULT_MIN_GAS_PRICE=1000000000
BESU_DEFAULT_HOST_ALLOWLIST="api.example.com,rpc.example.com"
BESU_DEFAULT_CORS_ORIGINS="https://app.example.com"

# Dynamic node management (production)
BESU_ENABLE_DYNAMIC_NODES=true
BESU_AUTO_RESTART_POLICY=manual
BESU_MAX_DOWNTIME_MINUTES=5
BESU_VALIDATE_NODE_NAMES=true
BESU_ENABLE_AUDIT_LOGGING=true
BESU_OPERATIONS_RETENTION_DAYS=90
```

## 🔄 Dynamic Configuration

### Runtime Configuration Updates

Some configurations can be updated at runtime through environment variables:

#### Hot-Reloadable Settings
- Log level changes
- Metrics collection
- CORS origins (with restart)
- Host allowlist (with restart)

#### Restart Required
- Consensus mechanism changes
- Port changes
- Storage mode changes
- Major network settings

### Configuration Validation

The service validates configuration on startup:

```go
// Example validation rules
- Chain ID must be positive
- Block period must be >= 1 second
- Ports must be in valid range (1024-65535)
- Consensus must be supported (qbft, ibft2, clique)
- Addresses must be valid Ethereum addresses
```

## 📝 Configuration Templates

### Docker Environment File

```bash
# .env file for Docker deployment
RUN_MODE=standalone
OUTPUT_DIR=/app/output
PORT=8080
GIN_MODE=release

# Network settings
BESU_DEFAULT_CHAIN_ID=1337
BESU_DEFAULT_CONSENSUS=qbft
BESU_DEFAULT_BLOCK_PERIOD=2

# Zero gas configuration
BESU_ENABLE_ZERO_GAS_PRICE=true
BESU_DEFAULT_MIN_GAS_PRICE=0

# Development settings
BESU_ENABLE_DEV_ACCOUNTS=true

# Dynamic node management
BESU_ENABLE_DYNAMIC_NODES=true
BESU_AUTO_RESTART_POLICY=conditional
```

### Kubernetes ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: besu-config
data:
  RUN_MODE: "kubernetes"
  NAMESPACE: "besu-chain"
  GIN_MODE: "release"
  BESU_DEFAULT_CHAIN_ID: "1337"
  BESU_DEFAULT_CONSENSUS: "qbft"
  BESU_DEFAULT_BLOCK_PERIOD: "2"
  BESU_ENABLE_ZERO_GAS_PRICE: "true"
  BESU_DEFAULT_MIN_GAS_PRICE: "0"
  # Dynamic node management
  BESU_ENABLE_DYNAMIC_NODES: "true"
  BESU_AUTO_RESTART_POLICY: "manual"
  BESU_VALIDATE_NODE_NAMES: "true"
  BESU_ENABLE_AUDIT_LOGGING: "true"
```

## 🆘 Troubleshooting Configuration

### Common Configuration Issues

1. **Invalid Chain ID**: Must be positive integer
2. **Port Conflicts**: Ensure ports are available and in valid range
3. **Consensus Mismatch**: Verify consensus mechanism is supported
4. **Storage Permissions**: Check output directory permissions
5. **Kubernetes Access**: Verify RBAC permissions for ConfigMaps
6. **Dynamic Node Conflicts**: Check for duplicate node names

### Debug Configuration

```bash
# Enable debug mode for troubleshooting
GIN_MODE=debug
LOG_LEVEL=DEBUG
LOG_FORMAT=json

# Dynamic node management debugging
BESU_ENABLE_AUDIT_LOGGING=true
BESU_OPERATIONS_HISTORY_SIZE=1000

# Check configuration endpoint
curl http://localhost:8080/debug/config
```

### Configuration Validation

```bash
# Validate configuration before deployment
./besu-config-manager --validate-config

# Check specific settings
curl http://localhost:8080/info
``` 