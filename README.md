# Besu Config Generator

A comprehensive configuration generator for Hyperledger Besu blockchain nodes that supports both Kubernetes and standalone deployment modes. This tool generates genesis configurations, node configurations, cryptographic keys, and manages network topology for Besu blockchain networks.

## Features

- 🔧 **Multiple Deployment Modes**: Kubernetes, Standalone, and Simulation modes
- 🌐 **Consensus Support**: QBFT, IBFT2, and Clique consensus mechanisms  
- 🔑 **Key Management**: Automatic generation of cryptographic keys and addresses
- 📊 **Node Types**: Bootnode, Validator, Member, and RPC node configurations
- 🐳 **Docker Support**: Full containerization with multi-architecture builds
- 🔄 **Network Scaling**: Dynamic node scaling and management
- 📋 **Configuration Formats**: JSON and TOML output formats
- 🛡️ **Environment Variables**: Comprehensive configuration via environment variables
- 🎯 **Development Tools**: Built-in debug endpoints and simulation mode

## Quick Start

### 1. Build the Project

```bash
# Build for current platform
./scripts/build.sh

# Build Docker image
./scripts/build-image.sh

# Clean up artifacts
./scripts/clean.sh
```

### 2. Run in Standalone Mode (Recommended for Development)

```bash
# Using built binary
export RUN_MODE=standalone
export OUTPUT_DIR=./output
./archives/besu-config-generator-local

# Using Docker
./scripts/deploy-docker.sh --local --mode standalone

# Using Docker with pre-built image
./scripts/deploy-docker.sh --mode standalone
```

### 3. Generate Network Configuration

```bash
# Health check
curl http://localhost:8080/health

# Generate genesis configuration
curl -X POST http://localhost:8080/api/v1/genesis \
  -H "Content-Type: application/json" \
  -d '{
    "chainId": 1337,
    "consensus": "qbft",
    "blockPeriod": 2
  }'

# Generate bootnode configuration
curl -X POST http://localhost:8080/api/v1/bootnode-config \
  -H "Content-Type: application/json" \
  -d '{
    "nodeName": "bootnode",
    "count": 2
  }'
```

## Deployment Modes

### 1. Standalone Mode (File System Storage)

Best for development, testing, and debugging. Configurations are saved to local files.

**Environment Variables:**
```bash
RUN_MODE=standalone
OUTPUT_DIR=/path/to/output    # Default: /tmp/besu-configs
GIN_MODE=debug               # Default: release
PORT=8080                    # Default: 8080
```

**Usage:**
```bash
# Method 1: Local binary
export RUN_MODE=standalone
export OUTPUT_DIR=./output
./archives/besu-config-generator-local

# Method 2: Docker with volume mount
docker run -p 8080:8080 \
  -e RUN_MODE=standalone \
  -e OUTPUT_DIR=/app/output \
  -v $(pwd)/output:/app/output \
  eggybyte/besu-config-generator:latest

# Method 3: Deploy script
./scripts/deploy-docker.sh --mode standalone --output-dir ./output
```

### 2. Kubernetes Mode (ConfigMap Storage)

Production mode using Kubernetes ConfigMaps for configuration storage.

**Environment Variables:**
```bash
RUN_MODE=kubernetes
NAMESPACE=besu-chain         # Default: default
KUBECONFIG=/path/to/config   # Optional
IN_CLUSTER=true              # Default: auto-detect
```

**Usage:**
```bash
# In-cluster deployment
kubectl apply -f k8s-manifests/

# Local development with kubectl access
export RUN_MODE=kubernetes
export NAMESPACE=besu-chain
./archives/besu-config-generator-local --namespace=besu-chain

# Docker with kubeconfig
docker run -p 8080:8080 \
  -e RUN_MODE=kubernetes \
  -e NAMESPACE=besu-chain \
  -v ~/.kube/config:/root/.kube/config \
  eggybyte/besu-config-generator:latest
```

### 3. Simulation Mode (Mock Storage)

Development mode that simulates Kubernetes behavior without requiring actual Kubernetes access.

**Automatic Fallback:** When `RUN_MODE=kubernetes` but Kubernetes is not accessible, the application automatically falls back to simulation mode.

```bash
# Forced simulation (kubernetes mode without k8s access)
export RUN_MODE=kubernetes
# Don't provide KUBECONFIG or ensure k8s is not accessible
./archives/besu-config-generator-local
```

## Build Scripts

### `./scripts/build.sh`

Builds the Go application for multiple platforms and stores binaries in the `archives/` folder.

**Features:**
- Multi-platform builds (Linux, macOS, Windows)
- Build information embedding
- Checksum generation
- Local development binary

**Usage:**
```bash
# Standard build
./scripts/build.sh

# With custom version
VERSION=v1.0.0 ./scripts/build.sh
```

**Output:**
```
archives/
├── besu-config-generator-linux-amd64
├── besu-config-generator-linux-arm64
├── besu-config-generator-darwin-amd64
├── besu-config-generator-darwin-arm64
├── besu-config-generator-windows-amd64.exe
├── besu-config-generator-local
├── build-info.json
└── *.sha256 files
```

### `./scripts/build-image.sh`

Builds Docker images with support for multi-architecture builds and registry push.

**Features:**
- Single and multi-architecture builds
- Automatic Docker registry push
- Build argument support
- Buildx integration

**Usage:**
```bash
# Build local image
./scripts/build-image.sh

# Build and push to registry
./scripts/build-image.sh --push

# Multi-architecture build and push
./scripts/build-image.sh --multi-arch --push

# Custom registry
./scripts/build-image.sh --registry myregistry.io/myorg --push

# No cache build
./scripts/build-image.sh --no-cache
```

### `./scripts/deploy-docker.sh`

Deploys the service to Docker for local testing and development.

**Features:**
- Local binary and Docker image deployment
- Environment configuration
- Volume mounting for standalone mode
- Interactive and detached modes

**Usage:**
```bash
# Deploy with default settings
./scripts/deploy-docker.sh

# Deploy in detached mode with logs
./scripts/deploy-docker.sh --detached --logs

# Use local binary instead of Docker
./scripts/deploy-docker.sh --local

# Build image before deploying
./scripts/deploy-docker.sh --build

# Custom configuration
./scripts/deploy-docker.sh \
  --mode standalone \
  --port 9090 \
  --output-dir /tmp/besu-output

# Kubernetes simulation mode
./scripts/deploy-docker.sh --mode kubernetes
```

### `./scripts/clean.sh`

Cleans up build artifacts, Docker containers, and development files.

**Features:**
- Selective cleanup options
- Docker container and image cleanup
- Go cache cleanup
- Confirmation prompts

**Usage:**
```bash
# Default cleanup (archives, output, containers)
./scripts/clean.sh

# Clean everything
./scripts/clean.sh --all

# Clean specific components
./scripts/clean.sh --archives-only
./scripts/clean.sh --docker-only
./scripts/clean.sh --images
./scripts/clean.sh --cache

# Force cleanup without confirmation
./scripts/clean.sh --force --all
```

## API Endpoints

### Core Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Health check and system status |
| `/info` | GET | Application and configuration information |

### Configuration Generation

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/genesis` | POST | Generate genesis block configuration |
| `/api/v1/node-keys` | POST | Generate cryptographic keys for a node |
| `/api/v1/bootnode-config` | POST | Generate bootnode configurations |
| `/api/v1/validator-config` | POST | Generate validator node configurations |
| `/api/v1/member-config` | POST | Generate member node configurations |
| `/api/v1/rpc-config` | POST | Generate RPC node configurations |
| `/api/v1/scale-nodes` | POST | Scale existing node types |
| `/api/v1/network-info` | GET | Get current network topology |

### Debug Endpoints (Debug Mode Only)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/debug/config` | GET | View current configuration |
| `/debug/storage` | GET | View storage backend information |

## Configuration Examples

### Genesis Configuration

```json
{
  "chainId": 1337,
  "consensus": "qbft",
  "blockPeriod": 2,
  "initialValidators": [],
  "alloc": {
    "0x1234...": "1000000000000000000000"
  }
}
```

### Bootnode Configuration

```json
{
  "nodeName": "bootnode",
  "count": 2
}
```

### Validator Configuration

```json
{
  "nodeName": "validator",
  "count": 4,
  "bootnodes": [
    "enode://abc123...@bootnode-0:30303",
    "enode://def456...@bootnode-1:30303"
  ]
}
```

## Environment Variables Reference

| Variable | Description | Default | Examples |
|----------|-------------|---------|----------|
| `RUN_MODE` | Application mode | `kubernetes` | `standalone`, `kubernetes`, `debug` |
| `OUTPUT_DIR` | Output directory (standalone) | `/tmp/besu-configs` | `./output`, `/app/data` |
| `NAMESPACE` | Kubernetes namespace | `default` | `besu-chain`, `blockchain` |
| `PORT` | HTTP server port | `8080` | `9090`, `3000` |
| `GIN_MODE` | Web framework mode | `release` | `debug`, `test` |
| `KUBECONFIG` | Kubeconfig file path | (auto-detect) | `~/.kube/config` |
| `IN_CLUSTER` | Running in K8s cluster | (auto-detect) | `true`, `false` |

### Environment Variable Aliases

The application supports multiple aliases for flexibility:

- **RUN_MODE**: `standalone`, `debug`, `local`, `filesystem` → `standalone`
- **RUN_MODE**: `kubernetes`, `k8s`, `cluster` → `kubernetes`

## Output Structure

### Standalone Mode Output

```
output/
├── genesis.json                    # Genesis block configuration
├── bootnodes.json                  # Bootnode list (JSON)
├── bootnodes.txt                   # Bootnode list (comma-separated)
├── network.json                    # Network topology information
└── nodes/                          # Node configurations
    ├── bootnode-bootnode-0/
    │   ├── node.json              # Complete node information
    │   ├── config.toml            # Besu configuration (TOML)
    │   ├── config.json            # Besu configuration (JSON)
    │   ├── private-key            # Node private key
    │   ├── public-key             # Node public key
    │   ├── address                # Node address
    │   └── enode                  # Node enode URL
    ├── validator-validator-0/
    └── ...
```

### Kubernetes Mode Output

Configurations are stored in ConfigMaps:

- `besu-genesis` - Genesis configuration
- `besu-bootnodes` - Bootnode information
- `besu-network-info` - Network topology
- `besu-{nodeType}-{nodeName}` - Individual node configurations

## Development

### Prerequisites

- Go 1.21+ 
- Docker (for containerized development)
- kubectl (for Kubernetes deployment)

### Local Development Setup

```bash
# Clone the repository
git clone <repository-url>
cd besu-config-generator

# Install dependencies
go mod download

# Build the project
./scripts/build.sh

# Run in standalone mode
export RUN_MODE=standalone
export GIN_MODE=debug
export OUTPUT_DIR=./output
./archives/besu-config-generator-local

# Or use the deploy script
./scripts/deploy-docker.sh --local --mode standalone
```

### Testing

```bash
# Run unit tests
go test ./...

# Run with coverage
go test -cover ./...

# Build and test Docker image
./scripts/build-image.sh
./scripts/deploy-docker.sh --build

# Test health endpoint
curl http://localhost:8080/health

# Test configuration generation
curl -X POST http://localhost:8080/api/v1/genesis \
  -H "Content-Type: application/json" \
  -d '{"chainId": 1337, "consensus": "qbft"}'
```

### Debug Mode

Enable debug mode for additional endpoints and verbose logging:

```bash
export GIN_MODE=debug
export RUN_MODE=debug  # Alias for standalone

# Access debug endpoints
curl http://localhost:8080/debug/config
curl http://localhost:8080/debug/storage
```

## Production Deployment

### Kubernetes Deployment

1. **Create namespace:**
   ```bash
   kubectl create namespace besu-chain
   ```

2. **Deploy the application:**
   ```bash
   kubectl apply -f k8s-manifests/ -n besu-chain
   ```

3. **Verify deployment:**
   ```bash
   kubectl get pods -n besu-chain
   kubectl logs deployment/besu-config-generator -n besu-chain
   ```

### Docker Compose

```yaml
version: '3.8'
services:
  besu-config-generator:
    image: eggybyte/besu-config-generator:latest
    ports:
      - "8080:8080"
    environment:
      - RUN_MODE=standalone
      - OUTPUT_DIR=/app/output
      - GIN_MODE=release
    volumes:
      - ./output:/app/output
    restart: unless-stopped
```

## Troubleshooting

### Common Issues

1. **Kubernetes connection fails:**
   ```bash
   # Solution: Use standalone mode
   export RUN_MODE=standalone
   ```

2. **Permission denied on output directory:**
   ```bash
   # Solution: Check directory permissions
   chmod 755 /path/to/output
   ```

3. **Docker build fails:**
   ```bash
   # Solution: Clean Docker cache
   docker system prune -f
   ./scripts/build-image.sh --no-cache
   ```

4. **Port already in use:**
   ```bash
   # Solution: Use different port
   export PORT=9090
   ./scripts/deploy-docker.sh --port 9090
   ```

### Debug Information

```bash
# Check configuration
curl http://localhost:8080/debug/config

# Check storage backend
curl http://localhost:8080/debug/storage

# View application logs
docker logs besu-config-generator-test

# Check built artifacts
ls -la archives/
```

## Security Considerations

- Private keys are generated automatically and should be handled securely
- In production, use Kubernetes secrets for sensitive data
- Configure proper network security and access controls
- Consider using HTTPS in production environments
- Restrict debug endpoints in production

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite: `go test ./...`
6. Build and test Docker image: `./scripts/build-image.sh`
7. Submit a pull request

## License

This project is licensed under the MIT License. See the LICENSE file for details.

## Support

For issues and questions:

1. Check the troubleshooting section
2. Review the debug endpoints
3. Check application logs
4. Open an issue on GitHub

## Changelog

### Latest Features

- ✅ Enhanced environment variable configuration
- ✅ Comprehensive build and deployment scripts
- ✅ Mock storage for Kubernetes simulation
- ✅ Multi-platform binary builds
- ✅ Docker multi-architecture support
- ✅ Debug endpoints and development tools
- ✅ Automatic fallback mechanisms
- ✅ Improved error handling and logging 