# Deployment Guide

Production deployment guide for Besu Config Generator.

## 🎯 Deployment Overview

The Besu Config Generator supports multiple deployment modes optimized for different environments:

- **Standalone Mode**: For development, testing, and CI/CD pipelines
- **Kubernetes Mode**: For production environments with ConfigMap storage
- **Docker Mode**: For containerized environments with volume mounts

## 🚀 Quick Deployment

### Docker Compose (Recommended for Testing)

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
      - BESU_ENABLE_ZERO_GAS_PRICE=true
    volumes:
      - ./besu-configs:/app/output
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s
```

### Standalone Binary

```bash
# Download and run
wget https://github.com/eggybyte/besu-config-generator/releases/latest/download/besu-config-generator-linux-amd64
chmod +x besu-config-generator-linux-amd64

# Configure environment
export RUN_MODE=standalone
export OUTPUT_DIR=/opt/besu-configs
export PORT=8080

# Run service
./besu-config-generator-linux-amd64
```

## ☸️ Kubernetes Deployment

### Prerequisites

- Kubernetes cluster (1.19+)
- kubectl configured
- RBAC permissions for ConfigMap operations

### 1. Create Namespace

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: besu-system
  labels:
    name: besu-system
```

### 2. RBAC Configuration

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: besu-config-generator
  namespace: besu-system
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: besu-config-generator
rules:
- apiGroups: [""]
  resources: ["configmaps", "secrets"]
  verbs: ["get", "list", "create", "update", "patch", "delete"]
- apiGroups: [""]
  resources: ["namespaces"]
  verbs: ["get", "list"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: besu-config-generator
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: besu-config-generator
subjects:
- kind: ServiceAccount
  name: besu-config-generator
  namespace: besu-system
```

### 3. ConfigMap for Environment Variables

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: besu-config-generator-config
  namespace: besu-system
data:
  RUN_MODE: "kubernetes"
  GIN_MODE: "release"
  NAMESPACE: "besu-system"
  BESU_DEFAULT_CHAIN_ID: "1337"
  BESU_DEFAULT_CONSENSUS: "qbft"
  BESU_DEFAULT_BLOCK_PERIOD: "2"
  BESU_ENABLE_ZERO_GAS_PRICE: "true"
  BESU_DEFAULT_MIN_GAS_PRICE: "0"
```

### 4. Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: besu-config-generator
  namespace: besu-system
  labels:
    app: besu-config-generator
spec:
  replicas: 2
  selector:
    matchLabels:
      app: besu-config-generator
  template:
    metadata:
      labels:
        app: besu-config-generator
    spec:
      serviceAccountName: besu-config-generator
      containers:
      - name: besu-config-generator
        image: eggybyte/besu-config-generator:latest
        ports:
        - containerPort: 8080
          name: http
        envFrom:
        - configMapRef:
            name: besu-config-generator-config
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        securityContext:
          allowPrivilegeEscalation: false
          runAsNonRoot: true
          runAsUser: 1000
          readOnlyRootFilesystem: true
          capabilities:
            drop:
            - ALL
```

### 5. Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: besu-config-generator
  namespace: besu-system
  labels:
    app: besu-config-generator
spec:
  type: ClusterIP
  ports:
  - port: 80
    targetPort: 8080
    protocol: TCP
    name: http
  selector:
    app: besu-config-generator
```

### 6. Ingress (Optional)

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: besu-config-generator
  namespace: besu-system
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
spec:
  tls:
  - hosts:
    - besu-config.yourdomain.com
    secretName: besu-config-tls
  rules:
  - host: besu-config.yourdomain.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: besu-config-generator
            port:
              number: 80
```

### Deploy to Kubernetes

```bash
# Apply all configurations
kubectl apply -f namespace.yaml
kubectl apply -f rbac.yaml
kubectl apply -f configmap.yaml
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml
kubectl apply -f ingress.yaml

# Verify deployment
kubectl get pods -n besu-system
kubectl logs -f deployment/besu-config-generator -n besu-system
```

## 🔧 Production Configuration

### Environment Variables for Production

```bash
# Core settings
RUN_MODE=kubernetes
GIN_MODE=release
NAMESPACE=besu-production

# Network configuration
BESU_DEFAULT_CHAIN_ID=8888
BESU_DEFAULT_CONSENSUS=qbft
BESU_DEFAULT_BLOCK_PERIOD=5
BESU_DEFAULT_EPOCH_LENGTH=30000

# Security settings
BESU_ENABLE_ZERO_GAS_PRICE=false
BESU_DEFAULT_MIN_GAS_PRICE=1000000000
BESU_DEFAULT_HOST_ALLOWLIST=localhost,*.yourdomain.com
BESU_DEFAULT_CORS_ORIGINS=https://*.yourdomain.com

# Development features (disable in production)
BESU_ENABLE_DEV_ACCOUNTS=false
GIN_MODE=release
```

### Resource Requirements

#### Minimum Requirements
- **CPU**: 100m
- **Memory**: 128Mi
- **Storage**: 1Gi (for ConfigMaps)

#### Recommended for Production
- **CPU**: 500m
- **Memory**: 512Mi
- **Storage**: 10Gi
- **Replicas**: 2-3 for high availability

### Security Configuration

#### Pod Security Standards

```yaml
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 1000
    fsGroup: 1000
  containers:
  - name: besu-config-generator
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      runAsNonRoot: true
      runAsUser: 1000
      capabilities:
        drop:
        - ALL
```

#### Network Policies

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: besu-config-generator-netpol
  namespace: besu-system
spec:
  podSelector:
    matchLabels:
      app: besu-config-generator
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: besu-system
    ports:
    - protocol: TCP
      port: 8080
  egress:
  - to: []
    ports:
    - protocol: TCP
      port: 443  # HTTPS
    - protocol: TCP
      port: 53   # DNS
    - protocol: UDP
      port: 53   # DNS
```

## 📊 Monitoring & Observability

### Prometheus Metrics

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: besu-config-generator
  namespace: besu-system
spec:
  selector:
    matchLabels:
      app: besu-config-generator
  endpoints:
  - port: http
    path: /metrics
    interval: 30s
```

### Grafana Dashboard

Key metrics to monitor:

- **Request Rate**: HTTP requests per second
- **Response Time**: Request latency percentiles
- **Error Rate**: HTTP error responses
- **Resource Usage**: CPU and memory consumption
- **Storage Operations**: ConfigMap create/update operations

### Alerting Rules

```yaml
groups:
- name: besu-config-generator
  rules:
  - alert: BesuConfigGeneratorDown
    expr: up{job="besu-config-generator"} == 0
    for: 1m
    labels:
      severity: critical
    annotations:
      summary: "Besu Config Generator is down"
      
  - alert: HighErrorRate
    expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.1
    for: 2m
    labels:
      severity: warning
    annotations:
      summary: "High error rate detected"
```

### Logging Configuration

```yaml
spec:
  containers:
  - name: besu-config-generator
    env:
    - name: GIN_MODE
      value: "release"
    - name: LOG_LEVEL
      value: "info"
    - name: LOG_FORMAT
      value: "json"
```

## 🔄 CI/CD Integration

### GitHub Actions

```yaml
name: Deploy to Kubernetes
on:
  push:
    tags:
      - 'v*'

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Build and Push
      run: |
        docker build -t eggybyte/besu-config-generator:${{ github.ref_name }} .
        docker push eggybyte/besu-config-generator:${{ github.ref_name }}
    
    - name: Deploy to Kubernetes
      run: |
        kubectl set image deployment/besu-config-generator \
          besu-config-generator=eggybyte/besu-config-generator:${{ github.ref_name }} \
          -n besu-system
```

### GitLab CI

```yaml
deploy:
  stage: deploy
  image: kubectl:latest
  script:
    - kubectl apply -f k8s/
    - kubectl set image deployment/besu-config-generator 
        besu-config-generator=eggybyte/besu-config-generator:$CI_COMMIT_TAG
        -n besu-system
  only:
    - tags
```

## 🧪 Health Checks & Testing

### Health Check Configuration

```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 10
  timeoutSeconds: 5
  successThreshold: 1
  failureThreshold: 3

readinessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
  timeoutSeconds: 3
  successThreshold: 1
  failureThreshold: 3
```

### Smoke Tests

```bash
#!/bin/bash
# smoke-test.sh

ENDPOINT="http://besu-config-generator.besu-system.svc.cluster.local"

# Health check
curl -f "$ENDPOINT/health" || exit 1

# API test
curl -X POST "$ENDPOINT/api/v1/genesis" \
  -H "Content-Type: application/json" \
  -d '{"chainId": 1337, "consensus": "qbft"}' \
  -f || exit 1

echo "Smoke tests passed!"
```

## 🔐 Backup & Recovery

### ConfigMap Backup

```bash
#!/bin/bash
# backup-configs.sh

NAMESPACE="besu-system"
BACKUP_DIR="/backup/$(date +%Y%m%d)"

mkdir -p "$BACKUP_DIR"

# Backup all ConfigMaps
kubectl get configmaps -n "$NAMESPACE" -o yaml > "$BACKUP_DIR/configmaps.yaml"

# Backup specific besu configurations
kubectl get configmaps -n "$NAMESPACE" -l app=besu -o yaml > "$BACKUP_DIR/besu-configs.yaml"
```

### Disaster Recovery

```bash
#!/bin/bash
# restore-configs.sh

NAMESPACE="besu-system"
BACKUP_FILE="$1"

if [ -z "$BACKUP_FILE" ]; then
  echo "Usage: $0 <backup-file>"
  exit 1
fi

# Restore ConfigMaps
kubectl apply -f "$BACKUP_FILE" -n "$NAMESPACE"
```

## 🔧 Troubleshooting

### Common Issues

#### 1. ConfigMap Permission Errors
```bash
# Check RBAC permissions
kubectl auth can-i create configmaps --as=system:serviceaccount:besu-system:besu-config-generator

# View service account details
kubectl describe serviceaccount besu-config-generator -n besu-system
```

#### 2. Pod Startup Issues
```bash
# Check pod status
kubectl get pods -n besu-system
kubectl describe pod <pod-name> -n besu-system
kubectl logs <pod-name> -n besu-system
```

#### 3. Network Connectivity
```bash
# Test service connectivity
kubectl run test-pod --image=busybox --rm -it -- \
  wget -qO- http://besu-config-generator.besu-system.svc.cluster.local/health
```

### Debug Commands

```bash
# Get all resources
kubectl get all -n besu-system

# View events
kubectl get events -n besu-system --sort-by='.lastTimestamp'

# Check resource usage
kubectl top pods -n besu-system

# Exec into pod for debugging
kubectl exec -it deployment/besu-config-generator -n besu-system -- /bin/sh
```

## 📈 Scaling Considerations

### Horizontal Pod Autoscaler

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: besu-config-generator-hpa
  namespace: besu-system
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: besu-config-generator
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

### Load Testing

```bash
# Install hey load testing tool
go install github.com/rakyll/hey@latest

# Run load test
hey -n 1000 -c 10 -m POST -H "Content-Type: application/json" \
  -d '{"chainId": 1337, "consensus": "qbft"}' \
  http://besu-config.yourdomain.com/api/v1/genesis
```

## 🔒 Security Best Practices

1. **Use Read-Only Root Filesystem**: Prevents runtime modifications
2. **Run as Non-Root User**: Reduces attack surface
3. **Network Policies**: Restrict network traffic
4. **Resource Limits**: Prevent resource exhaustion
5. **Regular Updates**: Keep images and dependencies updated
6. **Secrets Management**: Use Kubernetes secrets for sensitive data
7. **RBAC**: Minimum required permissions
8. **TLS Termination**: Enable HTTPS in production 