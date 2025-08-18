# Besu Config Generator - Quick Start Guide

This guide shows you how to quickly get started with the enhanced besu-config-generator.

## 🚀 Quick Setup (2 minutes)

### 1. Build the Project
```bash
cd tools/besu-config-generator
./scripts/build.sh
```

### 2. Start in Development Mode
```bash
# Option A: Use local binary
export RUN_MODE=standalone
export OUTPUT_DIR=./output
./archives/besu-config-generator-local

# Option B: Use Docker deployment script  
./scripts/deploy-docker.sh --local --mode standalone
```

### 3. Generate a Complete Besu Network
```bash
# 1. Generate genesis configuration
curl -X POST http://localhost:8080/api/v1/genesis \
  -H "Content-Type: application/json" \
  -d '{
    "chainId": 1337,
    "consensus": "qbft",
    "blockPeriod": 2
  }'

# 2. Generate 2 bootnodes
curl -X POST http://localhost:8080/api/v1/bootnode-config \
  -H "Content-Type: application/json" \
  -d '{
    "nodeName": "bootnode", 
    "count": 2
  }'

# 3. Get bootnode enodes for validators
BOOTNODES=$(curl -s http://localhost:8080/api/v1/network-info | jq -r '.bootnodes[] | .enode' | tr '\n' ',' | sed 's/,$//')

# 4. Generate 4 validators
curl -X POST http://localhost:8080/api/v1/validator-config \
  -H "Content-Type: application/json" \
  -d "{
    \"nodeName\": \"validator\",
    \"count\": 4,
    \"bootnodes\": [\"$BOOTNODES\"]
  }"

# 5. Generate 2 RPC nodes
curl -X POST http://localhost:8080/api/v1/rpc-config \
  -H "Content-Type: application/json" \
  -d "{
    \"nodeName\": \"rpc\",
    \"count\": 2,
    \"bootnodes\": [\"$BOOTNODES\"]
  }"

# 6. Check your network
curl http://localhost:8080/api/v1/network-info
```

### 4. View Generated Files
```bash
ls -la output/
# Shows: genesis.json, bootnodes.json, network.json, nodes/
```

## 🐳 Docker Quick Start

### Build and Deploy with Docker
```bash
# Build Docker image
./scripts/build-image.sh

# Deploy in standalone mode
./scripts/deploy-docker.sh --mode standalone --detached --logs

# Test the deployment
curl http://localhost:8080/health
```

## ☸️ Kubernetes Mode

### For Production/Cluster Use
```bash
# Set environment variables
export RUN_MODE=kubernetes
export NAMESPACE=besu-chain

# Run with kubectl access
./archives/besu-config-generator-local --namespace=besu-chain

# Or fallback to simulation mode (no real k8s required)
# Just don't provide kubeconfig - it will auto-fallback
```

## 🔧 Common Use Cases

### 1. Development Network (QBFT)
```bash
# Start server
export RUN_MODE=standalone && ./archives/besu-config-generator-local &

# Generate complete network
curl -X POST localhost:8080/api/v1/genesis -H "Content-Type: application/json" -d '{"chainId":1337,"consensus":"qbft"}'
curl -X POST localhost:8080/api/v1/bootnode-config -H "Content-Type: application/json" -d '{"count":1}'
curl -X POST localhost:8080/api/v1/validator-config -H "Content-Type: application/json" -d '{"count":3}'
```

### 2. Testing Different Consensus
```bash
# IBFT2 Network
curl -X POST localhost:8080/api/v1/genesis -d '{"chainId":1337,"consensus":"ibft2","blockPeriod":1}'

# Clique Network  
curl -X POST localhost:8080/api/v1/genesis -d '{"chainId":1337,"consensus":"clique","blockPeriod":15}'
```

### 3. Scale Existing Network
```bash
# Add 2 more validators
curl -X POST localhost:8080/api/v1/scale-nodes -d '{"nodeType":"validator","count":2}'

# Add 1 more RPC node
curl -X POST localhost:8080/api/v1/scale-nodes -d '{"nodeType":"rpc","count":1}'
```

## 🛠️ Debugging

### Debug Mode
```bash
# Enable debug mode
export GIN_MODE=debug
export RUN_MODE=debug  # Alias for standalone

# Access debug endpoints
curl http://localhost:8080/debug/config
curl http://localhost:8080/debug/storage
```

### Check Application Status
```bash
# Health and system info
curl http://localhost:8080/health
curl http://localhost:8080/info

# Network information
curl http://localhost:8080/api/v1/network-info
```

### View Logs
```bash
# Local binary logs go to stdout
# Docker logs:
docker logs besu-config-generator-test

# Check output files
ls -la output/nodes/*/
```

## 🧹 Cleanup

```bash
# Clean everything
./scripts/clean.sh --all

# Clean just build artifacts
./scripts/clean.sh --archives-only

# Clean Docker containers/images
./scripts/clean.sh --docker-only --images
```

## 📁 Output Structure

After generating configurations, you'll see:

```
output/
├── genesis.json                    # Blockchain genesis configuration
├── bootnodes.json                  # Bootnode list (JSON format)
├── bootnodes.txt                   # Bootnode list (comma-separated)
├── network.json                    # Complete network information
└── nodes/                          # Individual node configurations
    ├── bootnode-bootnode-0/        # Bootnode configurations
    ├── validator-validator-0/      # Validator configurations  
    ├── validator-validator-1/      # (one folder per node)
    ├── rpc-rpc-0/                 # RPC node configurations
    └── ...
```

Each node folder contains:
- `node.json` - Complete node information
- `config.toml` - Besu configuration (TOML format)  
- `config.json` - Besu configuration (JSON format)
- `private-key` - Node private key
- `public-key` - Node public key
- `address` - Node Ethereum address
- `enode` - Node enode URL

## 🎯 Next Steps

1. **Use with Kubernetes**: Deploy your generated configurations with the besu-node Helm charts
2. **Customize**: Modify the default node configurations for your specific needs
3. **Scale**: Use the scale endpoints to dynamically add more nodes
4. **Monitor**: Integrate with the metrics endpoints (port 9545 by default)

## 💡 Tips

- Always generate bootnodes first, then use their enodes for other node types
- Use `RUN_MODE=standalone` for development and testing
- Use `RUN_MODE=kubernetes` for production deployments
- Enable debug mode (`GIN_MODE=debug`) for development
- Check `/debug/storage` endpoint to see what's stored
- Use the deploy script for easy Docker testing: `./scripts/deploy-docker.sh --help`

## 🔗 More Information

- See `README.md` for complete documentation
- Use `./scripts/build.sh --help` for build options
- Use `./archives/besu-config-generator-local --help` for runtime options 