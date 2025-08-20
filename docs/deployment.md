# Deployment Guide

Production deployment guide for Besu Config Manager with Helm Charts.

## 🎯 Deployment Overview

The Besu Config Manager supports comprehensive blockchain network deployment with **dynamic node management** capabilities. Our Helm chart provides a complete, production-ready blockchain infrastructure.

### Architecture Components

- **besu-config-manager**: Persistent service for dynamic blockchain configuration
- **Genesis Generator**: Creates and manages blockchain genesis configuration
- **Dynamic Node Management**: Real-time node addition/removal capabilities
- **Bootnode Services**: Network discovery and peer management
- **Validator Nodes**: Consensus participation and block production
- **Member Nodes**: Transaction processing without validation rights
- **RPC Nodes**: External API access with full Ethereum JSON-RPC compatibility

## 🚀 Quick Deployment

### Prerequisites

- Kubernetes cluster (1.19+)
- Helm 3.x
- kubectl configured and connected to your cluster
- RBAC permissions for ConfigMap and Secret operations

### Basic Deployment

```bash
# Clone the repository
git clone https://github.com/eggybyte-technology/crypto.git
cd crypto

# Deploy eggybyte-chain with default settings
helm install eggybyte-chain ./helm/eggybyte-chain \
  --namespace eggybyte-chain \
  --create-namespace \
  --set global.chainId=1337 \
  --set global.consensus=qbft

# Verify deployment
kubectl get pods -n eggybyte-chain
kubectl get services -n eggybyte-chain
```

### Custom Configuration Deployment

```bash
# Deploy with custom values
helm install eggybyte-chain ./helm/eggybyte-chain \
  --namespace production-blockchain \
  --create-namespace \
  --values custom-values.yaml \
  --set global.chainId=8888 \
  --set global.consensus=qbft \
  --set global.isZeroGasNetwork=false \
  --set validators.count=7 \
  --set members.count=3
```

## 📋 Deployment Process

### 1. Service Initialization Sequence

The deployment follows a carefully orchestrated sequence:

```
1. besu-config-manager (Deployment) - Starts immediately
2. besu-config-manager-wait (Job, weight: 5) - Waits for service ready
3. genesis-generator (Job, weight: 10) - Creates genesis configuration
4. bootnode-config-job (Job, weight: 20) - Configures discovery nodes
5. validator-config-job (Job, weight: 30) - Configures consensus nodes
6. member-config-job (Job, weight: 40) - Configures member nodes
7. rpc-config-job (Job, weight: 50) - Configures RPC access nodes
8. Node StatefulSets - Start after configurations are ready
```

### 2. Configuration Storage

All configurations are stored in Kubernetes ConfigMaps:

```bash
# View generated configurations
kubectl get configmaps -n eggybyte-chain | grep besu

# Examples of created ConfigMaps:
# besu-genesis                    - Genesis block configuration
# besu-network-topology          - Real-time network topology
# besu-operations-history        - Complete operations audit trail
# besu-static-nodes              - Current static-nodes.json
# besu-bootnode-{name}-{index}   - Individual bootnode configs
# besu-validator-{name}-{index}  - Individual validator configs
```

### 3. Dynamic Management Verification

```bash
# Get besu-config-manager service endpoint
BESU_CONFIG_MANAGER=$(kubectl get service eggybyte-chain-besu-config-manager -n eggybyte-chain -o jsonpath='{.spec.clusterIP}')

# Port forward for local access
kubectl port-forward service/eggybyte-chain-besu-config-manager 8080:8080 -n eggybyte-chain

# Test dynamic management endpoints
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/topology
curl http://localhost:8080/api/v1/operations
```

## ⚙️ Configuration Options

### Global Configuration

```yaml
global:
  namespace: "eggybyte-chain"
  chainId: 1337                    # Unique blockchain identifier
  consensus: "qbft"               # qbft, ibft2, or clique
  blockPeriod: 2                  # Block time in seconds
  epochLength: 30000              # Consensus epoch length
  requestTimeout: 10              # Consensus request timeout
  
  # Zero gas network for development
  isZeroGasNetwork: true          # Enable free transactions
  minGasPrice: 0                  # Minimum gas price (0 for free)
  
  ports:
    p2p: 30303                    # P2P communication port
    rpc: 8545                     # HTTP RPC port
    ws: 8546                      # WebSocket RPC port
    metrics: 9545                 # Prometheus metrics port
```

### besu-config-manager Configuration

```yaml
besuConfigManager:
  enabled: true
  name: eggybyte-chain-besu-config-manager
  image:
    repository: eggybyte/besu-config-manager
    tag: "latest"
    pullPolicy: Always
  
  service:
    type: ClusterIP
    port: 8080
  
  env:
    RUN_MODE: "kubernetes"
    GIN_MODE: "release"
    BESU_ENABLE_DYNAMIC_NODES: "true"
    BESU_AUTO_RESTART_POLICY: "manual"
    BESU_VALIDATE_NODE_NAMES: "true"
    BESU_ENABLE_AUDIT_LOGGING: "true"
  
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: 500m
      memory: 512Mi
```

### Node Configuration

```yaml
# Bootnode configuration
bootnodes:
  enabled: true
  count: 2                        # Number of bootnode instances
  image:
    repository: hyperledger/besu
    tag: "25.7.0"
  resources:
    requests:
      cpu: 100m
      memory: 1Gi
    limits:
      cpu: 500m
      memory: 2Gi
  storage:
    size: "10Gi"

# Validator configuration
validators:
  enabled: true
  count: 4                        # Number of validator nodes
  resources:
    requests:
      cpu: 200m
      memory: 1.5Gi
    limits:
      cpu: 1000m
      memory: 3Gi
  storage:
    size: "20Gi"

# Member node configuration
members:
  enabled: true
  count: 2                        # Number of member nodes
  storage:
    size: "15Gi"

# RPC node configuration
rpcNodes:
  enabled: true
  count: 1                        # Number of RPC nodes
  service:
    type: LoadBalancer            # External access
  storage:
    size: "25Gi"
```

### Dynamic Node Management Configuration

```yaml
dynamicNodeManagement:
  enabled: true
  
  # Network impact analysis
  impactAnalysis:
    enabled: true
    maxDowntimeMinutes: 10
  
  # Operations history
  operationsHistory:
    enabled: true
    maxSize: 1000
    retentionDays: 30
  
  # Static nodes management
  staticNodes:
    autoUpdate: true
    backup: true
    syncInterval: 300
  
  # Node validation
  validation:
    uniqueNames: true
    allowDuplicates: false
```

## 🚀 Production Deployment

### 1. Production Values Configuration

Create `production-values.yaml`:

```yaml
global:
  namespace: "blockchain-production"
  chainId: 8888
  consensus: "qbft"
  isZeroGasNetwork: false
  minGasPrice: 1000000000

besuConfigManager:
  env:
    GIN_MODE: "release"
    BESU_AUTO_RESTART_POLICY: "manual"
    BESU_ENABLE_AUDIT_LOGGING: "true"
    BESU_OPERATIONS_RETENTION_DAYS: "90"

validators:
  count: 7
  resources:
    requests:
      cpu: 500m
      memory: 2Gi
    limits:
      cpu: 2000m
      memory: 4Gi
  storage:
    size: "100Gi"
    storageClass: "fast-ssd"

members:
  count: 5
  storage:
    size: "50Gi"
    storageClass: "fast-ssd"

rpcNodes:
  count: 2
  service:
    type: LoadBalancer
    annotations:
      service.beta.kubernetes.io/aws-load-balancer-type: nlb
  storage:
    size: "100Gi"
    storageClass: "fast-ssd"

# Security configuration
securityContext:
  runAsNonRoot: true
  runAsUser: 1000
  runAsGroup: 1000
  fsGroup: 1000

# Resource limits
containerSecurityContext:
  allowPrivilegeEscalation: false
  readOnlyRootFilesystem: false
  runAsNonRoot: true
  capabilities:
    drop:
      - ALL

# Monitoring
monitoring:
  enabled: true
  prometheus:
    enabled: true
    serviceMonitor:
      enabled: true
      interval: 30s
```

### 2. Deploy Production Environment

```bash
# Deploy production blockchain
helm install blockchain-prod ./helm/eggybyte-chain \
  --namespace blockchain-production \
  --create-namespace \
  --values production-values.yaml \
  --timeout 20m

# Verify production deployment
kubectl get all -n blockchain-production
kubectl logs -f deployment/eggybyte-chain-besu-config-manager -n blockchain-production
```

### 3. Production Health Checks

```bash
# Check all pods are running
kubectl get pods -n blockchain-production

# Check service endpoints
kubectl get services -n blockchain-production

# Test dynamic management
kubectl exec deployment/eggybyte-chain-besu-config-manager -n blockchain-production -- \
  curl -s http://localhost:8080/health

# Verify network topology
kubectl exec deployment/eggybyte-chain-besu-config-manager -n blockchain-production -- \
  curl -s http://localhost:8080/api/v1/topology
```

## 🔧 Troubleshooting

### Common Issues

#### 1. besu-config-manager Pod Restarts

```bash
# Check pod status
kubectl get pods -n eggybyte-chain | grep besu-config-manager

# View pod logs
kubectl logs deployment/eggybyte-chain-besu-config-manager -n eggybyte-chain

# Check events
kubectl get events -n eggybyte-chain --sort-by='.lastTimestamp'

# Common fixes:
# - Ensure RBAC permissions are correct
# - Check resource limits
# - Verify environment variables
```

#### 2. Configuration Job Failures

```bash
# Check job status
kubectl get jobs -n eggybyte-chain

# View job logs
kubectl logs job/genesis-generator -n eggybyte-chain
kubectl logs job/bootnode-node-config-job -n eggybyte-chain

# Common fixes:
# - Ensure besu-config-manager service is ready
# - Check network connectivity between pods
# - Verify ConfigMap permissions
```

#### 3. Node Connection Issues

```bash
# Check node logs
kubectl logs sts/eggybyte-chain-bootnode -n eggybyte-chain
kubectl logs sts/eggybyte-chain-validator -n eggybyte-chain

# Check network policies
kubectl get networkpolicies -n eggybyte-chain

# Check static nodes configuration
kubectl get configmap besu-static-nodes -n eggybyte-chain -o yaml
```

### Debug Commands

```bash
# Get all resources
kubectl get all -n eggybyte-chain

# Check ConfigMaps
kubectl get configmaps -n eggybyte-chain | grep besu

# View specific configuration
kubectl get configmap besu-network-topology -n eggybyte-chain -o yaml

# Test service connectivity
kubectl run test-pod --image=busybox --rm -it -- \
  wget -qO- http://eggybyte-chain-besu-config-manager.eggybyte-chain.svc.cluster.local:8080/health

# Check resource usage
kubectl top pods -n eggybyte-chain
```

## 🚀 Dynamic Operations in Production

### Adding Nodes Dynamically

```bash
# Port forward to access API
kubectl port-forward service/eggybyte-chain-besu-config-manager 8080:8080 -n eggybyte-chain

# Add new member nodes (minimal impact)
curl -X POST http://localhost:8080/api/v1/nodes/add \
  -H "Content-Type: application/json" \
  -d '{
    "nodeType": "member",
    "nodeName": "production-member",
    "count": 2
  }'

# Check impact before adding validators
curl "http://localhost:8080/api/v1/impact?nodeType=validator&operation=add"

# Add validators (requires full network restart)
curl -X POST http://localhost:8080/api/v1/nodes/add \
  -H "Content-Type: application/json" \
  -d '{
    "nodeType": "validator", 
    "nodeName": "production-validator",
    "count": 1
  }'
```

### Monitoring Operations

```bash
# View operations history
curl http://localhost:8080/api/v1/operations

# Check current network topology
curl http://localhost:8080/api/v1/topology

# View static nodes configuration
curl http://localhost:8080/api/v1/static-nodes
```

## 📊 Monitoring & Observability

### Prometheus Metrics

Enable Prometheus monitoring:

```yaml
monitoring:
  enabled: true
  prometheus:
    enabled: true
    serviceMonitor:
      enabled: true
      interval: 30s
```

Key metrics to monitor:
- `besu_node_operations_total` - Total node operations
- `besu_topology_updates_total` - Network topology changes
- `besu_active_nodes` - Active nodes by type
- HTTP request metrics for API usage

### Grafana Dashboards

Example queries for monitoring:
- Node operation rate: `rate(besu_node_operations_total[5m])`
- Network changes: `increase(besu_topology_updates_total[1h])`
- Active node count: `besu_active_nodes`

## 🔐 Security Best Practices

### Network Security

```yaml
networkPolicy:
  enabled: true
  ingress:
    enabled: true
    rules:
      - from:
        - namespaceSelector:
            matchLabels:
              name: eggybyte-chain
        ports:
        - protocol: TCP
          port: 8080
  egress:
    enabled: true
    rules:
      - to: []
        ports:
        - protocol: TCP
          port: 443
```

### RBAC Configuration

The chart includes minimal required permissions:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: eggybyte-chain
rules:
- apiGroups: [""]
  resources: ["configmaps", "secrets"]
  verbs: ["get", "list", "create", "update", "patch", "delete"]
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list", "watch"]
```

## 🔄 Backup & Recovery

### ConfigMap Backup

```bash
# Backup all besu configurations
kubectl get configmaps -n eggybyte-chain -l app=eggybyte-chain -o yaml > besu-backup.yaml

# Backup specific configurations
kubectl get configmap besu-genesis -n eggybyte-chain -o yaml > genesis-backup.yaml
kubectl get configmap besu-network-topology -n eggybyte-chain -o yaml > topology-backup.yaml
```

### Disaster Recovery

```bash
# Restore from backup
kubectl apply -f besu-backup.yaml -n eggybyte-chain

# Restart besu-config-manager to reload
kubectl rollout restart deployment/eggybyte-chain-besu-config-manager -n eggybyte-chain

# Verify restoration
kubectl exec deployment/eggybyte-chain-besu-config-manager -n eggybyte-chain -- \
  curl -s http://localhost:8080/api/v1/topology
```

## 📈 Scaling Recommendations

### Horizontal Scaling

```yaml
# Auto-scaling configuration
nodeScaling:
  autoScaling:
    enabled: true
    minReplicas: 1
    maxReplicas: 10
    targetCPUUtilization: 80
```

### Resource Planning

| Component | CPU Request | Memory Request | Storage |
|-----------|-------------|----------------|---------|
| besu-config-manager | 100m | 128Mi | - |
| Bootnode | 100m | 1Gi | 10Gi |
| Validator | 200m | 1.5Gi | 20Gi |
| Member | 100m | 1Gi | 15Gi |
| RPC | 200m | 1.5Gi | 25Gi |

### Load Testing

```bash
# Test API load
hey -n 1000 -c 10 -m GET http://localhost:8080/api/v1/topology

# Test node addition load
for i in {1..10}; do
  curl -X POST http://localhost:8080/api/v1/nodes/add \
    -H "Content-Type: application/json" \
    -d "{\"nodeType\": \"member\", \"nodeName\": \"load-test-$i\", \"count\": 1}"
done
```

This deployment guide provides comprehensive instructions for deploying and managing the Besu blockchain network with dynamic node management capabilities. The configuration supports both development and production environments with proper security, monitoring, and operational procedures. 