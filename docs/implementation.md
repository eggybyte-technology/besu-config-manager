# Implementation Details

Technical implementation details and architecture of Besu Config Manager.

## 🏗️ Architecture Overview

The Besu Config Manager follows a modular, microservice-oriented architecture designed for high availability, scalability, and maintainability.

```mermaid
graph TB
    subgraph "Client Layer"
        CLI[CLI Interface]
        API[REST API Client]
        UI[Web UI]
    end
    
    subgraph "API Layer"
        HTTP[HTTP Server]
        AUTH[Authentication]
        VALID[Validation]
    end
    
    subgraph "Service Layer"
        GEN[Genesis Generator]
        CONFIG[Config Manager]
        CRYPTO[Crypto Service]
        DYNAMIC[Dynamic Node Manager]
    end
    
    subgraph "Storage Layer"
        K8S[Kubernetes ConfigMaps]
        FS[File System]
        CACHE[In-Memory Cache]
    end
    
    CLI --> HTTP
    API --> HTTP
    UI --> HTTP
    
    HTTP --> AUTH
    AUTH --> VALID
    VALID --> GEN
    VALID --> CONFIG
    VALID --> CRYPTO
    VALID --> DYNAMIC
    
    GEN --> K8S
    GEN --> FS
    CONFIG --> K8S
    CONFIG --> FS
    CRYPTO --> CACHE
    DYNAMIC --> K8S
    DYNAMIC --> CACHE
```

## 🔧 Core Components

### 1. HTTP Server (Gin Framework)

**Location**: `internal/handlers/handlers.go`

```go
// Server configuration with middleware stack
func SetupRouter() *gin.Engine {
    router := gin.New()
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    router.Use(securityHeadersMiddleware())
    
    // API versioning
    v1 := router.Group("/api/v1")
    
    // Core endpoints
    v1.POST("/genesis", handleGenerateGenesis)
    v1.POST("/config", handleGenerateConfig)
    v1.GET("/health", handleHealth)
    
    // Dynamic management endpoints
    v1.GET("/topology", handleGetTopology)
    v1.POST("/nodes/add", handleAddNodes)
    v1.DELETE("/nodes/remove", handleRemoveNodes)
    v1.GET("/operations", handleGetOperations)
    v1.GET("/static-nodes", handleGetStaticNodes)
    
    return router
}
```

**Key Features**:
- Graceful shutdown handling
- Request/response logging
- Panic recovery
- CORS support
- Security headers
- Request validation
- Rate limiting

### 2. Genesis Generator

**Location**: `internal/genesis/generator.go`

```go
type Generator struct {
    storage    storage.Interface
    logger     *logrus.Logger
    validator  *Validator
}

func (g *Generator) GenerateGenesis(req GenesisRequest) (*Genesis, error) {
    // Validate request parameters
    if err := g.validator.ValidateGenesisRequest(req); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }
    
    // Generate accounts and allocations
    accounts, err := g.generateAccounts(req)
    if err != nil {
        return nil, fmt.Errorf("account generation failed: %w", err)
    }
    
    // Create consensus configuration
    consensus, err := g.createConsensusConfig(req)
    if err != nil {
        return nil, fmt.Errorf("consensus config failed: %w", err)
    }
    
    // Build genesis structure
    genesis := &Genesis{
        Config:      createChainConfig(req),
        Nonce:       "0x0",
        Timestamp:   "0x5ddf8f13",
        ExtraData:   consensus.ExtraData,
        GasLimit:    req.GasLimit,
        Difficulty:  "0x1",
        Mixhash:     "0x0000000000000000000000000000000000000000000000000000000000000000",
        Coinbase:    "0x0000000000000000000000000000000000000000",
        Alloc:       accounts,
    }
    
    return genesis, nil
}
```

**Consensus Support**:
- **QBFT**: Istanbul-style consensus with validators
- **Clique**: Proof-of-Authority with signers
- **IBFT**: Legacy Istanbul BFT

### 3. Configuration Manager

**Location**: `internal/config/config.go`

```go
type Config struct {
    // Core settings
    RunMode      string `mapstructure:"RUN_MODE"`
    Port         string `mapstructure:"PORT"`
    OutputDir    string `mapstructure:"OUTPUT_DIR"`
    Namespace    string `mapstructure:"NAMESPACE"`
    
    // Besu-specific settings
    ChainID      int64  `mapstructure:"BESU_DEFAULT_CHAIN_ID"`
    Consensus    string `mapstructure:"BESU_DEFAULT_CONSENSUS"`
    BlockPeriod  int    `mapstructure:"BESU_DEFAULT_BLOCK_PERIOD"`
    
    // Zero-gas configuration
    EnableZeroGas  bool   `mapstructure:"BESU_ENABLE_ZERO_GAS_PRICE"`
    MinGasPrice    string `mapstructure:"BESU_DEFAULT_MIN_GAS_PRICE"`
    
    // Dynamic node management
    EnableDynamicNodes    bool   `mapstructure:"BESU_ENABLE_DYNAMIC_NODES"`
    AutoRestartPolicy     string `mapstructure:"BESU_AUTO_RESTART_POLICY"`
    ValidateNodeNames     bool   `mapstructure:"BESU_VALIDATE_NODE_NAMES"`
    EnableAuditLogging    bool   `mapstructure:"BESU_ENABLE_AUDIT_LOGGING"`
    MaxDowntimeMinutes    int    `mapstructure:"BESU_MAX_DOWNTIME_MINUTES"`
    OperationsRetentionDays int  `mapstructure:"BESU_OPERATIONS_RETENTION_DAYS"`
}

func LoadConfig() (*Config, error) {
    viper.AutomaticEnv()
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    
    // Set defaults
    setDefaults()
    
    // Bind environment variables
    bindEnvVars()
    
    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }
    
    // Validate configuration
    if err := validateConfig(&config); err != nil {
        return nil, fmt.Errorf("config validation failed: %w", err)
    }
    
    return &config, nil
}
```

### 4. Storage Abstraction

**Location**: `internal/storage/interface.go`

```go
type Interface interface {
    // Core operations
    Store(key string, data []byte) error
    Retrieve(key string) ([]byte, error)
    List(prefix string) ([]string, error)
    Delete(key string) error
    Exists(key string) bool
}

type ExtendedInterface interface {
    Interface
    
    // Dynamic management operations
    StoreTopology(topology *NetworkTopology) error
    GetTopology() (*NetworkTopology, error)
    UpdateTopology(updates map[string]interface{}) error
    
    StoreOperation(operation *Operation) error
    GetOperations(filter OperationFilter) ([]*Operation, error)
    GetOperation(id string) (*Operation, error)
    
    StoreStaticNodes(nodes []string) error
    GetStaticNodes() ([]string, error)
    UpdateStaticNodes(nodes []string) error
}
```

**Implementation Types**:

#### ConfigMap Storage (Kubernetes)
```go
type ConfigMapStorage struct {
    client    kubernetes.Interface
    namespace string
    logger    *logrus.Logger
}

func (c *ConfigMapStorage) Store(key string, data []byte) error {
    configMap := &v1.ConfigMap{
        ObjectMeta: metav1.ObjectMeta{
            Name:      key,
            Namespace: c.namespace,
            Labels: map[string]string{
                "app":       "besu-config-manager",
                "component": "generated-config",
                "managed":   "true",
            },
        },
        Data: map[string]string{
            "config.json": string(data),
            "timestamp":   time.Now().Format(time.RFC3339),
        },
    }
    
    _, err := c.client.CoreV1().ConfigMaps(c.namespace).Create(
        context.TODO(), configMap, metav1.CreateOptions{})
    if err != nil {
        if errors.IsAlreadyExists(err) {
            _, err = c.client.CoreV1().ConfigMaps(c.namespace).Update(
                context.TODO(), configMap, metav1.UpdateOptions{})
        }
    }
    
    return err
}
```

#### File System Storage (Standalone)
```go
type FileSystemStorage struct {
    baseDir string
    logger  *logrus.Logger
    mutex   sync.RWMutex
}

func (f *FileSystemStorage) Store(key string, data []byte) error {
    f.mutex.Lock()
    defer f.mutex.Unlock()
    
    filePath := filepath.Join(f.baseDir, key+".json")
    
    // Ensure directory exists
    if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
        return fmt.Errorf("failed to create directory: %w", err)
    }
    
    // Create metadata
    metadata := FileMetadata{
        Key:       key,
        Timestamp: time.Now(),
        Size:      len(data),
        Checksum:  sha256Sum(data),
    }
    
    // Write data file
    if err := ioutil.WriteFile(filePath, data, 0644); err != nil {
        return fmt.Errorf("failed to write file: %w", err)
    }
    
    // Write metadata file
    metadataPath := filePath + ".meta"
    metadataData, _ := json.Marshal(metadata)
    if err := ioutil.WriteFile(metadataPath, metadataData, 0644); err != nil {
        f.logger.Warnf("Failed to write metadata: %v", err)
    }
    
    return nil
}
```

### 5. Cryptographic Services

**Location**: `internal/crypto/keys.go`

```go
type KeyService struct {
    cache  map[string]*CachedKey
    mutex  sync.RWMutex
    logger *logrus.Logger
}

type KeyPair struct {
    PrivateKey string `json:"privateKey"`
    PublicKey  string `json:"publicKey"`
    Address    string `json:"address"`
}

func (k *KeyService) GenerateKeyPair() (*KeyPair, error) {
    // Generate ECDSA private key
    privateKey, err := crypto.GenerateKey()
    if err != nil {
        return nil, fmt.Errorf("failed to generate private key: %w", err)
    }
    
    // Derive public key
    publicKey := privateKey.Public().(*ecdsa.PublicKey)
    
    // Calculate Ethereum address
    address := crypto.PubkeyToAddress(*publicKey)
    
    // Convert to hex strings
    privateKeyHex := hex.EncodeToString(crypto.FromECDSA(privateKey))
    publicKeyHex := hex.EncodeToString(crypto.FromECDSAPub(publicKey))
    addressHex := address.Hex()
    
    keyPair := &KeyPair{
        PrivateKey: "0x" + privateKeyHex,
        PublicKey:  "0x" + publicKeyHex,
        Address:    addressHex,
    }
    
    // Cache for potential reuse
    k.cacheKeyPair(keyPair)
    
    return keyPair, nil
}

func (k *KeyService) cacheKeyPair(keyPair *KeyPair) {
    k.mutex.Lock()
    defer k.mutex.Unlock()
    
    cachedKey := &CachedKey{
        KeyPair:   keyPair,
        CreatedAt: time.Now(),
        UsedCount: 0,
    }
    
    k.cache[keyPair.Address] = cachedKey
    
    // Cleanup old entries
    k.cleanupCache()
}
```

## 🔄 Dynamic Node Management Implementation

### 1. Network Topology Management

**Location**: `internal/config/node_manager.go`

```go
type NodeManager struct {
    storage   storage.ExtendedInterface
    validator *NodeValidator
    logger    *logrus.Logger
    config    *Config
}

type NetworkTopology struct {
    ChainID         int64                    `json:"chainId"`
    Consensus       string                   `json:"consensus"`
    TotalNodes      int                      `json:"totalNodes"`
    Bootnodes       map[string]*NodeInfo     `json:"bootnodes"`
    Validators      map[string]*NodeInfo     `json:"validators"`
    Members         map[string]*NodeInfo     `json:"members"`
    RpcNodes        map[string]*NodeInfo     `json:"rpcNodes"`
    NetworkStatus   string                   `json:"networkStatus"`
    LastUpdated     time.Time                `json:"lastUpdated"`
    RequiredRestarts []string                `json:"requiredRestarts,omitempty"`
}

type NodeInfo struct {
    NodeName    string            `json:"nodeName"`
    NodeType    string            `json:"nodeType"`
    EnodeURL    string            `json:"enodeUrl"`
    PrivateKey  string            `json:"privateKey"`
    PublicKey   string            `json:"publicKey"`
    Address     string            `json:"address"`
    Status      string            `json:"status"`
    CreatedAt   time.Time         `json:"createdAt"`
    LastSeen    time.Time         `json:"lastSeen"`
    Metadata    map[string]string `json:"metadata,omitempty"`
}

func (nm *NodeManager) AddNodes(req AddNodesRequest) (*AddNodesResponse, error) {
    // Validate request
    if err := nm.validator.ValidateAddNodesRequest(req); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }
    
    // Get current topology
    topology, err := nm.storage.GetTopology()
    if err != nil {
        return nil, fmt.Errorf("failed to get topology: %w", err)
    }
    
    // Ensure topology is initialized
    if topology == nil {
        topology = nm.createEmptyTopology()
    }
    
    var addedNodes []*NodeInfo
    var operations []*Operation
    
    // Generate nodes based on request
    for i := 0; i < req.Count; i++ {
        nodeName := nm.generateNodeName(req.NodeType, req.NodeName, i)
        
        // Check for naming conflicts
        if nm.nodeExists(topology, nodeName) {
            if !req.AllowConflicts {
                return nil, fmt.Errorf("node %s already exists", nodeName)
            }
            nodeName = nm.generateUniqueNodeName(req.NodeType, req.NodeName, i)
        }
        
        // Generate cryptographic materials
        keyPair, err := nm.generateNodeKeys()
        if err != nil {
            return nil, fmt.Errorf("failed to generate keys for node %s: %w", nodeName, err)
        }
        
        // Create node info
        nodeInfo := &NodeInfo{
            NodeName:   nodeName,
            NodeType:   req.NodeType,
            EnodeURL:   nm.generateEnodeURL(keyPair.PublicKey, nodeName),
            PrivateKey: keyPair.PrivateKey,
            PublicKey:  keyPair.PublicKey,
            Address:    keyPair.Address,
            Status:     "pending",
            CreatedAt:  time.Now(),
            LastSeen:   time.Now(),
            Metadata:   req.Metadata,
        }
        
        // Add to appropriate collection
        nm.addNodeToTopology(topology, nodeInfo)
        addedNodes = append(addedNodes, nodeInfo)
        
        // Create operation record
        operation := &Operation{
            ID:          nm.generateOperationID(),
            Type:        "add_node",
            NodeName:    nodeName,
            NodeType:    req.NodeType,
            Status:      "pending",
            RequestedAt: time.Now(),
            RequestedBy: req.RequestedBy,
            Details: map[string]interface{}{
                "nodeType": req.NodeType,
                "metadata": req.Metadata,
            },
        }
        operations = append(operations, operation)
    }
    
    // Update network status
    topology.TotalNodes += len(addedNodes)
    topology.LastUpdated = time.Now()
    topology.NetworkStatus = "updating"
    
    // Determine restart requirements
    restartNodes := nm.calculateRestartRequirements(topology, req.NodeType)
    topology.RequiredRestarts = restartNodes
    
    // Store updated topology
    if err := nm.storage.StoreTopology(topology); err != nil {
        return nil, fmt.Errorf("failed to store topology: %w", err)
    }
    
    // Store operations
    for _, op := range operations {
        if err := nm.storage.StoreOperation(op); err != nil {
            nm.logger.Errorf("Failed to store operation %s: %v", op.ID, err)
        }
    }
    
    // Update static nodes
    if err := nm.updateStaticNodes(topology); err != nil {
        nm.logger.Errorf("Failed to update static nodes: %v", err)
    }
    
    // Trigger audit logging if enabled
    if nm.config.EnableAuditLogging {
        nm.auditNodeOperation("add_nodes", req, addedNodes)
    }
    
    return &AddNodesResponse{
        AddedNodes:       addedNodes,
        TotalNodes:       topology.TotalNodes,
        RequiredRestarts: restartNodes,
        Operations:       operations,
    }, nil
}
```

### 2. Operations History and Audit

**Location**: `internal/handlers/node_management.go`

```go
type Operation struct {
    ID          string                 `json:"id"`
    Type        string                 `json:"type"`
    NodeName    string                 `json:"nodeName,omitempty"`
    NodeType    string                 `json:"nodeType,omitempty"`
    Status      string                 `json:"status"`
    RequestedAt time.Time              `json:"requestedAt"`
    RequestedBy string                 `json:"requestedBy,omitempty"`
    CompletedAt *time.Time             `json:"completedAt,omitempty"`
    Error       string                 `json:"error,omitempty"`
    Details     map[string]interface{} `json:"details,omitempty"`
}

type OperationFilter struct {
    NodeName   string    `json:"nodeName,omitempty"`
    NodeType   string    `json:"nodeType,omitempty"`
    Type       string    `json:"type,omitempty"`
    Status     string    `json:"status,omitempty"`
    StartTime  time.Time `json:"startTime,omitempty"`
    EndTime    time.Time `json:"endTime,omitempty"`
    Limit      int       `json:"limit,omitempty"`
    Offset     int       `json:"offset,omitempty"`
}

func (h *Handlers) handleGetOperations(c *gin.Context) {
    var filter OperationFilter
    
    // Parse query parameters
    if nodeName := c.Query("nodeName"); nodeName != "" {
        filter.NodeName = nodeName
    }
    if nodeType := c.Query("nodeType"); nodeType != "" {
        filter.NodeType = nodeType
    }
    if opType := c.Query("type"); opType != "" {
        filter.Type = opType
    }
    if status := c.Query("status"); status != "" {
        filter.Status = status
    }
    
    // Parse time range
    if startTime := c.Query("startTime"); startTime != "" {
        if t, err := time.Parse(time.RFC3339, startTime); err == nil {
            filter.StartTime = t
        }
    }
    if endTime := c.Query("endTime"); endTime != "" {
        if t, err := time.Parse(time.RFC3339, endTime); err == nil {
            filter.EndTime = t
        }
    }
    
    // Parse pagination
    if limit := c.Query("limit"); limit != "" {
        if l, err := strconv.Atoi(limit); err == nil && l > 0 {
            filter.Limit = l
        }
    }
    if offset := c.Query("offset"); offset != "" {
        if o, err := strconv.Atoi(offset); err == nil && o >= 0 {
            filter.Offset = o
        }
    }
    
    // Set defaults
    if filter.Limit == 0 {
        filter.Limit = 50
    }
    
    // Get operations from storage
    operations, err := h.storage.GetOperations(filter)
    if err != nil {
        h.logger.Errorf("Failed to get operations: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error":     "Failed to retrieve operations",
            "timestamp": time.Now().Format(time.RFC3339),
        })
        return
    }
    
    // Count total operations (for pagination)
    totalOps, err := h.storage.CountOperations(filter)
    if err != nil {
        h.logger.Errorf("Failed to count operations: %v", err)
        totalOps = len(operations) // Fallback
    }
    
    c.JSON(http.StatusOK, gin.H{
        "operations": operations,
        "total":      totalOps,
        "limit":      filter.Limit,
        "offset":     filter.Offset,
        "timestamp":  time.Now().Format(time.RFC3339),
    })
}
```

### 3. Static Nodes Management

```go
func (nm *NodeManager) updateStaticNodes(topology *NetworkTopology) error {
    var staticNodes []string
    
    // Collect all active nodes
    allNodes := make(map[string]*NodeInfo)
    
    // Add bootnodes
    for _, node := range topology.Bootnodes {
        if node.Status == "active" || node.Status == "pending" {
            allNodes[node.NodeName] = node
        }
    }
    
    // Add validators
    for _, node := range topology.Validators {
        if node.Status == "active" || node.Status == "pending" {
            allNodes[node.NodeName] = node
        }
    }
    
    // Add members
    for _, node := range topology.Members {
        if node.Status == "active" || node.Status == "pending" {
            allNodes[node.NodeName] = node
        }
    }
    
    // Add RPC nodes
    for _, node := range topology.RpcNodes {
        if node.Status == "active" || node.Status == "pending" {
            allNodes[node.NodeName] = node
        }
    }
    
    // Build static nodes list
    for _, node := range allNodes {
        if node.EnodeURL != "" {
            staticNodes = append(staticNodes, node.EnodeURL)
        }
    }
    
    // Sort for consistency
    sort.Strings(staticNodes)
    
    // Store updated static nodes
    if err := nm.storage.StoreStaticNodes(staticNodes); err != nil {
        return fmt.Errorf("failed to store static nodes: %w", err)
    }
    
    nm.logger.Infof("Updated static nodes list with %d nodes", len(staticNodes))
    return nil
}
```

### 4. Node Validation and Constraints

```go
type NodeValidator struct {
    config *Config
    logger *logrus.Logger
}

func (v *NodeValidator) ValidateAddNodesRequest(req AddNodesRequest) error {
    // Validate node type
    validTypes := []string{"validator", "bootnode", "member", "rpc"}
    if !contains(validTypes, req.NodeType) {
        return fmt.Errorf("invalid node type: %s, must be one of: %v", req.NodeType, validTypes)
    }
    
    // Validate count
    if req.Count <= 0 {
        return fmt.Errorf("count must be greater than 0")
    }
    if req.Count > 50 { // Reasonable limit
        return fmt.Errorf("count cannot exceed 50 nodes per request")
    }
    
    // Validate node name if provided
    if req.NodeName != "" && v.config.ValidateNodeNames {
        if err := v.validateNodeName(req.NodeName); err != nil {
            return fmt.Errorf("invalid node name: %w", err)
        }
    }
    
    // Validate metadata
    if len(req.Metadata) > 10 {
        return fmt.Errorf("metadata cannot have more than 10 entries")
    }
    
    for key, value := range req.Metadata {
        if len(key) > 64 {
            return fmt.Errorf("metadata key '%s' is too long (max 64 characters)", key)
        }
        if len(value) > 256 {
            return fmt.Errorf("metadata value for key '%s' is too long (max 256 characters)", key)
        }
    }
    
    return nil
}

func (v *NodeValidator) validateNodeName(name string) error {
    // Check length
    if len(name) < 3 || len(name) > 63 {
        return fmt.Errorf("name must be between 3 and 63 characters")
    }
    
    // Check format (DNS-compatible)
    validName := regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)
    if !validName.MatchString(name) {
        return fmt.Errorf("name must be lowercase alphanumeric with optional hyphens")
    }
    
    // Check for reserved names
    reserved := []string{"admin", "root", "system", "besu", "ethereum"}
    for _, r := range reserved {
        if strings.Contains(name, r) {
            return fmt.Errorf("name cannot contain reserved word: %s", r)
        }
    }
    
    return nil
}
```

### 5. Auto-Restart Policy Implementation

```go
func (nm *NodeManager) calculateRestartRequirements(topology *NetworkTopology, nodeType string) []string {
    var restartNodes []string
    
    switch nm.config.AutoRestartPolicy {
    case "none":
        return nil
        
    case "conditional":
        // Only restart if necessary for consensus
        if nodeType == "validator" && topology.Consensus == "qbft" {
            // For QBFT, existing validators need to restart to recognize new validators
            for nodeName := range topology.Validators {
                restartNodes = append(restartNodes, nodeName)
            }
        }
        
    case "selective":
        // Restart only critical nodes
        if nodeType == "validator" || nodeType == "bootnode" {
            for nodeName := range topology.Bootnodes {
                restartNodes = append(restartNodes, nodeName)
            }
        }
        
    case "all":
        // Restart all nodes
        for nodeName := range topology.Bootnodes {
            restartNodes = append(restartNodes, nodeName)
        }
        for nodeName := range topology.Validators {
            restartNodes = append(restartNodes, nodeName)
        }
        for nodeName := range topology.Members {
            restartNodes = append(restartNodes, nodeName)
        }
        
    case "manual":
    default:
        // No automatic restarts
        return nil
    }
    
    return restartNodes
}
```

### 6. Audit Logging System

```go
type AuditLogger struct {
    logger *logrus.Logger
    file   *os.File
    mutex  sync.Mutex
}

type AuditEvent struct {
    Timestamp   time.Time              `json:"timestamp"`
    EventType   string                 `json:"eventType"`
    Actor       string                 `json:"actor,omitempty"`
    NodeName    string                 `json:"nodeName,omitempty"`
    NodeType    string                 `json:"nodeType,omitempty"`
    Action      string                 `json:"action"`
    Status      string                 `json:"status"`
    Details     map[string]interface{} `json:"details,omitempty"`
    RequestID   string                 `json:"requestId,omitempty"`
}

func (nm *NodeManager) auditNodeOperation(action string, request interface{}, nodes []*NodeInfo) {
    if !nm.config.EnableAuditLogging {
        return
    }
    
    for _, node := range nodes {
        event := AuditEvent{
            Timestamp: time.Now(),
            EventType: "node_operation",
            NodeName:  node.NodeName,
            NodeType:  node.NodeType,
            Action:    action,
            Status:    "completed",
            Details: map[string]interface{}{
                "nodeAddress": node.Address,
                "request":     request,
            },
            RequestID: nm.generateRequestID(),
        }
        
        nm.logAuditEvent(event)
    }
}

func (nm *NodeManager) logAuditEvent(event AuditEvent) {
    eventJSON, err := json.Marshal(event)
    if err != nil {
        nm.logger.Errorf("Failed to marshal audit event: %v", err)
        return
    }
    
    // Log to structured logger
    nm.logger.WithFields(logrus.Fields{
        "eventType": event.EventType,
        "action":    event.Action,
        "nodeName":  event.NodeName,
        "nodeType":  event.NodeType,
        "status":    event.Status,
    }).Info("Node operation audit")
    
    // Log to audit file if configured
    if nm.auditFile != nil {
        nm.auditMutex.Lock()
        defer nm.auditMutex.Unlock()
        
        nm.auditFile.WriteString(string(eventJSON) + "\n")
        nm.auditFile.Sync()
    }
}
```

## 🔐 Security Implementation

### 1. Request Validation

```go
type SecurityMiddleware struct {
    rateLimiter *rate.Limiter
    config      *Config
}

func (s *SecurityMiddleware) ValidationMiddleware() gin.HandlerFunc {
    return gin.HandlerFunc(func(c *gin.Context) {
        // Rate limiting
        if !s.rateLimiter.Allow() {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded",
            })
            c.Abort()
            return
        }
        
        // Content-Type validation for POST/PUT
        if c.Request.Method == "POST" || c.Request.Method == "PUT" {
            contentType := c.GetHeader("Content-Type")
            if !strings.Contains(contentType, "application/json") {
                c.JSON(http.StatusUnsupportedMediaType, gin.H{
                    "error": "Content-Type must be application/json",
                })
                c.Abort()
                return
            }
        }
        
        // Request size validation
        if c.Request.ContentLength > 1024*1024 { // 1MB limit
            c.JSON(http.StatusRequestEntityTooLarge, gin.H{
                "error": "Request too large",
            })
            c.Abort()
            return
        }
        
        c.Next()
    })
}
```

### 2. Input Sanitization

```go
func sanitizeInput(input string) string {
    // Remove potential script injections
    input = html.EscapeString(input)
    
    // Remove non-printable characters
    reg := regexp.MustCompile(`[^\x20-\x7E]`)
    input = reg.ReplaceAllString(input, "")
    
    // Trim whitespace
    input = strings.TrimSpace(input)
    
    return input
}

func validateJSONStructure(data []byte, maxDepth int) error {
    var obj interface{}
    if err := json.Unmarshal(data, &obj); err != nil {
        return fmt.Errorf("invalid JSON: %w", err)
    }
    
    if err := validateDepth(obj, 0, maxDepth); err != nil {
        return fmt.Errorf("JSON too complex: %w", err)
    }
    
    return nil
}

func validateDepth(obj interface{}, currentDepth, maxDepth int) error {
    if currentDepth > maxDepth {
        return fmt.Errorf("maximum depth exceeded")
    }
    
    switch v := obj.(type) {
    case map[string]interface{}:
        for _, value := range v {
            if err := validateDepth(value, currentDepth+1, maxDepth); err != nil {
                return err
            }
        }
    case []interface{}:
        for _, value := range v {
            if err := validateDepth(value, currentDepth+1, maxDepth); err != nil {
                return err
            }
        }
    }
    
    return nil
}
```

## 🚀 Performance Optimizations

### 1. Caching Strategy

```go
type CacheManager struct {
    memCache    *sync.Map
    ttlCache    *cache.Cache
    lockManager *LockManager
}

func (c *CacheManager) GetWithTTL(key string, ttl time.Duration, fetcher func() (interface{}, error)) (interface{}, error) {
    // Check memory cache first
    if value, ok := c.memCache.Load(key); ok {
        return value, nil
    }
    
    // Check TTL cache
    if value, found := c.ttlCache.Get(key); found {
        c.memCache.Store(key, value)
        return value, nil
    }
    
    // Acquire lock to prevent cache stampede
    lock := c.lockManager.GetLock(key)
    lock.Lock()
    defer lock.Unlock()
    
    // Double-check after acquiring lock
    if value, found := c.ttlCache.Get(key); found {
        c.memCache.Store(key, value)
        return value, nil
    }
    
    // Fetch fresh data
    value, err := fetcher()
    if err != nil {
        return nil, err
    }
    
    // Cache the result
    c.ttlCache.Set(key, value, ttl)
    c.memCache.Store(key, value)
    
    return value, nil
}
```

### 2. Connection Pooling

```go
type K8sClientPool struct {
    clients   chan kubernetes.Interface
    maxSize   int
    createFn  func() (kubernetes.Interface, error)
    closeFn   func(kubernetes.Interface) error
}

func NewK8sClientPool(maxSize int) *K8sClientPool {
    return &K8sClientPool{
        clients: make(chan kubernetes.Interface, maxSize),
        maxSize: maxSize,
        createFn: func() (kubernetes.Interface, error) {
            config, err := rest.InClusterConfig()
            if err != nil {
                return nil, err
            }
            return kubernetes.NewForConfig(config)
        },
    }
}

func (p *K8sClientPool) Get() (kubernetes.Interface, error) {
    select {
    case client := <-p.clients:
        return client, nil
    default:
        return p.createFn()
    }
}

func (p *K8sClientPool) Put(client kubernetes.Interface) {
    select {
    case p.clients <- client:
    default:
        // Pool is full, close the client
        if p.closeFn != nil {
            p.closeFn(client)
        }
    }
}
```

### 3. Batch Operations

```go
func (nm *NodeManager) AddNodesBatch(requests []AddNodesRequest) (*BatchAddResponse, error) {
    var responses []*AddNodesResponse
    var errors []error
    var mutex sync.Mutex
    var wg sync.WaitGroup
    
    // Process requests in parallel batches
    batchSize := 5
    for i := 0; i < len(requests); i += batchSize {
        end := i + batchSize
        if end > len(requests) {
            end = len(requests)
        }
        
        batch := requests[i:end]
        wg.Add(1)
        
        go func(batch []AddNodesRequest) {
            defer wg.Done()
            
            for _, req := range batch {
                resp, err := nm.AddNodes(req)
                
                mutex.Lock()
                if err != nil {
                    errors = append(errors, err)
                } else {
                    responses = append(responses, resp)
                }
                mutex.Unlock()
            }
        }(batch)
    }
    
    wg.Wait()
    
    return &BatchAddResponse{
        Responses: responses,
        Errors:    errors,
        Total:     len(requests),
        Successful: len(responses),
        Failed:    len(errors),
    }, nil
}
```

## 📊 Monitoring and Metrics

### 1. Prometheus Metrics

```go
var (
    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "besu_config_manager_request_duration_seconds",
            Help: "Request duration in seconds",
        },
        []string{"method", "endpoint", "status"},
    )
    
    nodeOperations = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "besu_node_operations_total",
            Help: "Total number of node operations",
        },
        []string{"operation", "node_type", "status"},
    )
    
    topologyUpdates = prometheus.NewCounter(
        prometheus.CounterOpts{
            Name: "besu_topology_updates_total",
            Help: "Total number of network topology updates",
        },
    )
    
    activeNodes = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "besu_active_nodes",
            Help: "Number of active nodes by type",
        },
        []string{"node_type"},
    )
)

func init() {
    prometheus.MustRegister(requestDuration)
    prometheus.MustRegister(nodeOperations)
    prometheus.MustRegister(topologyUpdates)
    prometheus.MustRegister(activeNodes)
}
```

### 2. Health Checks

```go
type HealthChecker struct {
    storage storage.Interface
    k8s     kubernetes.Interface
    config  *Config
}

type HealthStatus struct {
    Status      string                 `json:"status"`
    Timestamp   time.Time              `json:"timestamp"`
    Version     string                 `json:"version"`
    Uptime      time.Duration          `json:"uptime"`
    Components  map[string]ComponentHealth `json:"components"`
}

type ComponentHealth struct {
    Status  string        `json:"status"`
    Latency time.Duration `json:"latency,omitempty"`
    Error   string        `json:"error,omitempty"`
}

func (h *HealthChecker) CheckHealth() *HealthStatus {
    startTime := time.Now()
    components := make(map[string]ComponentHealth)
    overallStatus := "healthy"
    
    // Check storage connectivity
    storageStart := time.Now()
    if err := h.checkStorage(); err != nil {
        components["storage"] = ComponentHealth{
            Status:  "unhealthy",
            Latency: time.Since(storageStart),
            Error:   err.Error(),
        }
        overallStatus = "unhealthy"
    } else {
        components["storage"] = ComponentHealth{
            Status:  "healthy",
            Latency: time.Since(storageStart),
        }
    }
    
    // Check Kubernetes connectivity (if applicable)
    if h.config.RunMode == "kubernetes" {
        k8sStart := time.Now()
        if err := h.checkKubernetes(); err != nil {
            components["kubernetes"] = ComponentHealth{
                Status:  "unhealthy",
                Latency: time.Since(k8sStart),
                Error:   err.Error(),
            }
            overallStatus = "degraded"
        } else {
            components["kubernetes"] = ComponentHealth{
                Status:  "healthy",
                Latency: time.Since(k8sStart),
            }
        }
    }
    
    // Check dynamic management
    dynamicStart := time.Now()
    if err := h.checkDynamicManagement(); err != nil {
        components["dynamic_management"] = ComponentHealth{
            Status:  "unhealthy",
            Latency: time.Since(dynamicStart),
            Error:   err.Error(),
        }
        if overallStatus == "healthy" {
            overallStatus = "degraded"
        }
    } else {
        components["dynamic_management"] = ComponentHealth{
            Status:  "healthy",
            Latency: time.Since(dynamicStart),
        }
    }
    
    return &HealthStatus{
        Status:     overallStatus,
        Timestamp:  time.Now(),
        Version:    version.GetVersion(),
        Uptime:     time.Since(startTime),
        Components: components,
    }
}

func (h *HealthChecker) checkDynamicManagement() error {
    // Test topology retrieval
    if _, err := h.storage.(storage.ExtendedInterface).GetTopology(); err != nil {
        return fmt.Errorf("topology check failed: %w", err)
    }
    
    // Test operations history
    filter := OperationFilter{Limit: 1}
    if _, err := h.storage.(storage.ExtendedInterface).GetOperations(filter); err != nil {
        return fmt.Errorf("operations check failed: %w", err)
    }
    
    return nil
}
```

## 🧪 Testing Strategy

### 1. Unit Tests

```go
func TestNodeManager_AddNodes(t *testing.T) {
    tests := []struct {
        name          string
        request       AddNodesRequest
        setupTopology *NetworkTopology
        expectError   bool
        expectedCount int
    }{
        {
            name: "add single validator",
            request: AddNodesRequest{
                NodeType: "validator",
                Count:    1,
            },
            setupTopology: &NetworkTopology{
                ChainID:    1337,
                Consensus:  "qbft",
                TotalNodes: 0,
                Validators: make(map[string]*NodeInfo),
            },
            expectError:   false,
            expectedCount: 1,
        },
        {
            name: "invalid node type",
            request: AddNodesRequest{
                NodeType: "invalid",
                Count:    1,
            },
            expectError: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup mock storage
            mockStorage := &storage.MockExtended{}
            if tt.setupTopology != nil {
                mockStorage.On("GetTopology").Return(tt.setupTopology, nil)
                mockStorage.On("StoreTopology", mock.Anything).Return(nil)
                mockStorage.On("StoreOperation", mock.Anything).Return(nil)
                mockStorage.On("StoreStaticNodes", mock.Anything).Return(nil)
            }
            
            // Create node manager
            config := &Config{EnableDynamicNodes: true}
            nm := NewNodeManager(mockStorage, NewNodeValidator(config), logrus.New(), config)
            
            // Execute test
            response, err := nm.AddNodes(tt.request)
            
            // Verify results
            if tt.expectError {
                assert.Error(t, err)
                assert.Nil(t, response)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, response)
                assert.Len(t, response.AddedNodes, tt.expectedCount)
            }
            
            mockStorage.AssertExpectations(t)
        })
    }
}
```

### 2. Integration Tests

```go
func TestIntegration_DynamicNodeManagement(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }
    
    // Setup test environment
    testNamespace := "besu-test-" + generateRandomString(8)
    k8sClient := setupTestKubernetes(t, testNamespace)
    defer cleanupTestNamespace(t, k8sClient, testNamespace)
    
    // Create storage
    storage := storage.NewConfigMapStorage(k8sClient, testNamespace, logrus.New())
    
    // Create service
    config := &Config{
        RunMode:           "kubernetes",
        Namespace:         testNamespace,
        EnableDynamicNodes: true,
    }
    service := NewNodeManager(storage, NewNodeValidator(config), logrus.New(), config)
    
    // Test adding nodes
    addRequest := AddNodesRequest{
        NodeType: "validator",
        Count:    2,
        Metadata: map[string]string{
            "environment": "test",
        },
    }
    
    response, err := service.AddNodes(addRequest)
    require.NoError(t, err)
    require.Len(t, response.AddedNodes, 2)
    
    // Verify topology
    topology, err := storage.GetTopology()
    require.NoError(t, err)
    assert.Equal(t, 2, topology.TotalNodes)
    assert.Len(t, topology.Validators, 2)
    
    // Test operations history
    operations, err := storage.GetOperations(OperationFilter{})
    require.NoError(t, err)
    assert.Len(t, operations, 2)
    
    // Test static nodes
    staticNodes, err := storage.GetStaticNodes()
    require.NoError(t, err)
    assert.Len(t, staticNodes, 2)
}
```

### 3. Load Testing

```go
func TestLoad_ConcurrentNodeOperations(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping load test")
    }
    
    // Setup
    storage := storage.NewMockExtended()
    service := setupTestNodeManager(storage)
    
    // Load test parameters
    concurrency := 10
    operationsPerWorker := 100
    
    var wg sync.WaitGroup
    results := make(chan error, concurrency*operationsPerWorker)
    
    // Start workers
    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            
            for j := 0; j < operationsPerWorker; j++ {
                request := AddNodesRequest{
                    NodeType: "member",
                    NodeName: fmt.Sprintf("worker-%d-node-%d", workerID, j),
                    Count:    1,
                }
                
                _, err := service.AddNodes(request)
                results <- err
            }
        }(i)
    }
    
    // Wait for completion
    wg.Wait()
    close(results)
    
    // Analyze results
    var errors []error
    for err := range results {
        if err != nil {
            errors = append(errors, err)
        }
    }
    
    errorRate := float64(len(errors)) / float64(concurrency*operationsPerWorker)
    t.Logf("Error rate: %.2f%% (%d/%d)", errorRate*100, len(errors), concurrency*operationsPerWorker)
    
    // Assert acceptable error rate
    assert.Less(t, errorRate, 0.01, "Error rate should be less than 1%")
}
```

## 🔄 Error Handling and Recovery

### 1. Graceful Error Handling

```go
type ErrorHandler struct {
    logger *logrus.Logger
    config *Config
}

type BusinessError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

func (e BusinessError) Error() string {
    return e.Message
}

func (h *ErrorHandler) HandleError(c *gin.Context, err error) {
    var statusCode int
    var response gin.H
    
    switch e := err.(type) {
    case BusinessError:
        statusCode = h.getStatusCodeForBusinessError(e.Code)
        response = gin.H{
            "error":   e.Message,
            "code":    e.Code,
            "details": e.Details,
        }
        
    case *json.SyntaxError:
        statusCode = http.StatusBadRequest
        response = gin.H{
            "error": "Invalid JSON format",
            "code":  "INVALID_JSON",
        }
        
    case *ValidationError:
        statusCode = http.StatusBadRequest
        response = gin.H{
            "error": e.Message,
            "code":  "VALIDATION_ERROR",
            "fields": e.Fields,
        }
        
    default:
        statusCode = http.StatusInternalServerError
        response = gin.H{
            "error": "Internal server error",
            "code":  "INTERNAL_ERROR",
        }
        
        // Log unexpected errors
        h.logger.WithError(err).Error("Unexpected error occurred")
    }
    
    response["timestamp"] = time.Now().Format(time.RFC3339)
    c.JSON(statusCode, response)
}
```

### 2. Circuit Breaker Pattern

```go
type CircuitBreaker struct {
    name          string
    maxFailures   int
    resetTimeout  time.Duration
    state         CircuitState
    failures      int
    lastFailTime  time.Time
    mutex         sync.RWMutex
}

type CircuitState int

const (
    StateClosed CircuitState = iota
    StateOpen
    StateHalfOpen
)

func (cb *CircuitBreaker) Execute(operation func() error) error {
    cb.mutex.Lock()
    defer cb.mutex.Unlock()
    
    if cb.state == StateOpen {
        if time.Since(cb.lastFailTime) > cb.resetTimeout {
            cb.state = StateHalfOpen
            cb.failures = 0
        } else {
            return fmt.Errorf("circuit breaker is open")
        }
    }
    
    err := operation()
    
    if err != nil {
        cb.onFailure()
        return err
    }
    
    cb.onSuccess()
    return nil
}

func (cb *CircuitBreaker) onSuccess() {
    cb.failures = 0
    cb.state = StateClosed
}

func (cb *CircuitBreaker) onFailure() {
    cb.failures++
    cb.lastFailTime = time.Now()
    
    if cb.failures >= cb.maxFailures {
        cb.state = StateOpen
    }
}
```

## 📈 Performance Benchmarks

### 1. Throughput Benchmarks

```go
func BenchmarkNodeManager_AddNodes(b *testing.B) {
    storage := storage.NewMockExtended()
    service := setupBenchmarkNodeManager(storage)
    
    request := AddNodesRequest{
        NodeType: "member",
        Count:    1,
    }
    
    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            _, err := service.AddNodes(request)
            if err != nil {
                b.Fatal(err)
            }
        }
    })
}

func BenchmarkStorage_ConfigMapOperations(b *testing.B) {
    if testing.Short() {
        b.Skip("Skipping benchmark")
    }
    
    // Setup real Kubernetes client for realistic benchmarks
    client := setupBenchmarkKubernetes(b)
    storage := storage.NewConfigMapStorage(client, "benchmark", logrus.New())
    
    data := []byte(`{"test": "data"}`)
    
    b.Run("Store", func(b *testing.B) {
        for i := 0; i < b.N; i++ {
            key := fmt.Sprintf("benchmark-%d", i)
            if err := storage.Store(key, data); err != nil {
                b.Fatal(err)
            }
        }
    })
    
    b.Run("Retrieve", func(b *testing.B) {
        for i := 0; i < b.N; i++ {
            key := fmt.Sprintf("benchmark-%d", i%1000) // Reuse keys
            _, err := storage.Retrieve(key)
            if err != nil {
                b.Fatal(err)
            }
        }
    })
}
```

## 🔧 Configuration Management

### 1. Environment-Specific Configs

```go
// configs/development.yaml
server:
  port: 8080
  gin_mode: debug
  
besu:
  default_chain_id: 1337
  default_consensus: qbft
  enable_zero_gas_price: true
  enable_dev_accounts: true
  
dynamic_nodes:
  enabled: true
  auto_restart_policy: conditional
  validate_node_names: false
  enable_audit_logging: true
  max_downtime_minutes: 10

// configs/production.yaml
server:
  port: 8080
  gin_mode: release
  
besu:
  default_chain_id: 8888
  default_consensus: qbft
  enable_zero_gas_price: false
  enable_dev_accounts: false
  
dynamic_nodes:
  enabled: true
  auto_restart_policy: manual
  validate_node_names: true
  enable_audit_logging: true
  max_downtime_minutes: 2
  operations_retention_days: 90
```

This comprehensive implementation provides a robust, scalable, and secure foundation for dynamic Besu node management with extensive monitoring, validation, and operational capabilities. 