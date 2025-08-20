# API Documentation

Complete API reference for Besu Config Manager service.

## Base URL

```
http://localhost:8080
```

## Authentication

No authentication required for local development. In production, consider implementing proper authentication mechanisms.

## Common Headers

```http
Content-Type: application/json
Accept: application/json
```

## Response Format

All API responses follow a consistent format:

### Success Response
```json
{
  "message": "Operation completed successfully",
  "data": { ... },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### Error Response
```json
{
  "error": "Error description",
  "details": "Additional error details",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Core Endpoints

### Health Check

Check service health and status.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "healthy",
  "mode": "standalone",
  "version": "v1.0.0",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### System Information

Get application and configuration information.

**Endpoint:** `GET /info`

**Response:**
```json
{
  "application": "besu-config-manager",
  "version": "v1.0.0",
  "mode": "standalone",
  "port": "8080",
  "ginMode": "debug",
  "outputDir": "/app/output"
}
```

## Configuration Generation APIs

### Generate Genesis Configuration

Create genesis block configuration for the blockchain network.

**Endpoint:** `POST /api/v1/genesis`

**Request Body:**
```json
{
  "chainId": 1337,
  "consensus": "qbft",
  "blockPeriod": 2,
  "epochLength": 30000,
  "requestTimeout": 10,
  "initialValidators": [
    "0x627306090abaB3A6e1400e9345bC60c78a8BEf57"
  ],
  "alloc": {
    "0x627306090abaB3A6e1400e9345bC60c78a8BEf57": "0x200000000000000000000000000000000000000000000000000000000000000"
  },
  "isZeroGasNetwork": true,
  "minGasPrice": 0
}
```

**Parameters:**
- `chainId` (number): Unique chain identifier
- `consensus` (string): Consensus mechanism (`qbft`, `ibft2`, `clique`)
- `blockPeriod` (number): Block time in seconds
- `epochLength` (number): Epoch length for consensus
- `requestTimeout` (number): Request timeout for consensus
- `initialValidators` (array): Initial validator addresses
- `alloc` (object): Pre-allocated account balances
- `isZeroGasNetwork` (boolean): Enable zero gas price
- `minGasPrice` (number): Minimum gas price

**Response:**
```json
{
  "message": "Genesis generated and stored successfully",
  "genesis": {
    "config": {
      "chainId": 1337,
      "qbft": {
        "blockperiodseconds": 2,
        "epochlength": 30000,
        "requesttimeoutseconds": 10,
        "validators": ["0x627306090abaB3A6e1400e9345bC60c78a8BEf57"]
      }
    },
    "gasLimit": "0x1fffffffffffff",
    "difficulty": "0x1",
    "extraData": "0x..."
  }
}
```

### Generate Node Keys

Generate cryptographic keys for a blockchain node.

**Endpoint:** `POST /api/v1/node-keys`

**Request Body (form-data):**
```
nodeType=validator
nodeName=validator-0
```

**Response:**
```json
{
  "nodeType": "validator",
  "nodeName": "validator-0",
  "privateKey": "0x1234567890abcdef...",
  "publicKey": "0x04abcdef1234567890...",
  "address": "0x627306090abaB3A6e1400e9345bC60c78a8BEf57"
}
```

### Generate Bootnode Configuration

Create bootnode configurations for network discovery.

**Endpoint:** `POST /api/v1/bootnode-config`

**Request Body:**
```json
{
  "nodeName": "bootnode",
  "count": 2
}
```

**Response:**
```json
{
  "message": "Bootnode configurations generated successfully",
  "bootnodes": [
    "enode://abc123...@besu-bootnode-0:30303",
    "enode://def456...@besu-bootnode-1:30303"
  ],
  "nodeConfigs": [
    {
      "nodeType": "bootnode",
      "nodeName": "bootnode-0",
      "privateKey": "0x...",
      "publicKey": "0x...",
      "address": "0x...",
      "enode": "enode://...@besu-bootnode-0:30303",
      "isValidator": false,
      "bootnodes": [],
      "config": {
        "data-path": "/data",
        "rpc-http-enabled": true,
        "p2p-port": 30303
      }
    }
  ]
}
```

### Generate Validator Configuration

Create validator node configurations for consensus participation.

**Endpoint:** `POST /api/v1/validator-config`

**Request Body:**
```json
{
  "nodeName": "validator",
  "count": 4,
  "bootnodes": [
    "enode://abc123...@besu-bootnode-0:30303"
  ]
}
```

**Response:**
```json
{
  "message": "Validator configurations generated successfully",
  "nodeConfigs": [
    {
      "nodeType": "validator",
      "nodeName": "validator-0",
      "privateKey": "0x...",
      "publicKey": "0x...",
      "address": "0x...",
      "enode": "enode://...@besu-validator-0:30303",
      "isValidator": true,
      "bootnodes": ["enode://..."],
      "config": {
        "miner-enabled": true,
        "rpc-http-api": ["ETH", "NET", "WEB3", "QBFT"]
      }
    }
  ]
}
```

### Generate Member Configuration

Create member node configurations for transaction processing.

**Endpoint:** `POST /api/v1/member-config`

**Request Body:**
```json
{
  "nodeName": "member",
  "count": 2,
  "bootnodes": [
    "enode://abc123...@besu-bootnode-0:30303"
  ]
}
```

**Response:**
```json
{
  "message": "Member configurations generated successfully",
  "nodeConfigs": [
    {
      "nodeType": "member",
      "nodeName": "member-0",
      "isValidator": false,
      "config": {
        "miner-enabled": false,
        "rpc-http-api": ["ETH", "NET", "WEB3"]
      }
    }
  ]
}
```

### Generate RPC Configuration

Create RPC node configurations for external API access.

**Endpoint:** `POST /api/v1/rpc-config`

**Request Body:**
```json
{
  "nodeName": "rpc",
  "count": 1,
  "bootnodes": [
    "enode://abc123...@besu-bootnode-0:30303"
  ]
}
```

**Response:**
```json
{
  "message": "RPC configurations generated successfully",
  "nodeConfigs": [
    {
      "nodeType": "rpc",
      "nodeName": "rpc-0",
      "isValidator": false,
      "config": {
        "miner-enabled": false,
        "rpc-http-api": ["ETH", "NET", "WEB3", "DEBUG", "TRACE", "TXPOOL", "ADMIN"],
        "tx-pool-max-size": 8192
      }
    }
  ]
}
```

### Get Network Information

Retrieve current network topology and status.

**Endpoint:** `GET /api/v1/network-info`

**Response:**
```json
{
  "chainId": 1337,
  "consensus": "qbft",
  "totalNodes": 8,
  "bootnodes": [
    {
      "nodeType": "bootnode",
      "nodeName": "bootnode-0",
      "address": "0x...",
      "enode": "enode://..."
    }
  ],
  "validators": [
    {
      "nodeType": "validator",
      "nodeName": "validator-0",
      "address": "0x...",
      "isValidator": true
    }
  ],
  "members": [],
  "rpcNodes": [],
  "status": "active",
  "createdAt": "2024-01-01T00:00:00Z",
  "isZeroGasNetwork": true,
  "blockPeriod": 2,
  "epochLength": 30000
}
```

### Scale Nodes

Add additional nodes to the existing network.

**Endpoint:** `POST /api/v1/scale-nodes`

**Request Body:**
```json
{
  "nodeType": "validator",
  "count": 2
}
```

**Response:**
```json
{
  "message": "Successfully scaled 2 validator nodes",
  "nodeConfigs": [
    {
      "nodeType": "validator",
      "nodeName": "validator-4",
      "address": "0x..."
    }
  ]
}
```

## Dynamic Node Management APIs

### Add Node

**POST** `/api/v1/nodes/add`

Add one or more nodes to the network dynamically.

#### Request Body
```json
{
  "nodeType": "validator",     // Required: bootnode, validator, member, rpc
  "nodeName": "my-validator",  // Required: Unique node name
  "count": 3,                  // Optional: Number of nodes to add (default: 1)
  "bootnodes": [               // Optional: Bootnode enodes for connection
    "enode://..."
  ]
}
```

#### Response
```json
{
  "message": "Nodes successfully added to network",
  "addedNodes": [
    {
      "nodeName": "my-validator-0",
      "nodeType": "validator",
      "address": "0x...",
      "enode": "enode://...",
      "config": { /* Besu configuration */ }
    }
  ],
  "operations": [
    {
      "type": "add",
      "nodeType": "validator",
      "nodeName": "my-validator-0",
      "status": "completed",
      "timestamp": "2025-08-20T06:22:13Z",
      "requiredActions": [
        "Update genesis.json with new validator set",
        "Restart entire network"
      ]
    }
  ],
  "networkImpact": {
    "requiresGenesisUpdate": true,
    "requiresAllNodesRestart": true,
    "requiresBootnodeRestart": true,
    "requiresStaticNodesUpdate": true,
    "recommendedActions": [...]
  },
  "topology": { /* Updated network topology */ }
}
```

### Remove Node

**POST** `/api/v1/nodes/remove`

Remove a node from the network.

#### Request Body
```json
{
  "nodeType": "member",        // Required: bootnode, validator, member, rpc
  "nodeName": "old-member"     // Required: Node name to remove
}
```

#### Response
```json
{
  "message": "Node successfully removed from network",
  "removedNode": "old-member",
  "operation": {
    "type": "remove",
    "nodeType": "member",
    "nodeName": "old-member",
    "status": "completed",
    "requiredActions": [
      "Update static-nodes.json on bootnodes",
      "Restart bootnode nodes only"
    ]
  },
  "networkImpact": { /* Impact analysis */ },
  "topology": { /* Updated topology */ }
}
```

### Get Network Topology

**GET** `/api/v1/topology`

Get the complete network topology with all nodes.

#### Response
```json
{
  "chainId": 9999,
  "consensus": "qbft",
  "totalNodes": 7,
  "bootnodes": {
    "bootnode-1": { /* NodeConfig */ }
  },
  "validators": {
    "validator-1": { /* NodeConfig */ },
    "validator-2": { /* NodeConfig */ }
  },
  "members": {
    "member-1": { /* NodeConfig */ }
  },
  "rpcNodes": {
    "rpc-1": { /* NodeConfig */ }
  },
  "staticNodes": [
    "enode://...",
    "enode://..."
  ],
  "bootnodeEnodes": ["enode://..."],
  "validatorEnodes": ["enode://..."],
  "networkStatus": "active",
  "lastUpdated": "2025-08-20T06:22:13Z",
  "requiredRestarts": {
    "bootnodes": ["bootnode-1"],
    "validators": [],
    "members": [],
    "rpcNodes": []
  }
}
```

### Get Operations History

**GET** `/api/v1/operations`

Get the complete history of node operations.

#### Response
```json
{
  "operations": [
    {
      "type": "add",
      "nodeType": "validator",
      "nodeName": "validator-1",
      "timestamp": "2025-08-20T06:22:13Z",
      "status": "completed",
      "message": "Node successfully added to network",
      "requiredActions": [...]
    }
  ],
  "total": 5
}
```

### Get Static Nodes

**GET** `/api/v1/static-nodes`

Get the current static-nodes.json content.

#### Response
```json
{
  "staticNodes": [
    "enode://...",
    "enode://..."
  ],
  "total": 7
}
```

### Calculate Network Impact

**GET** `/api/v1/impact?nodeType=validator&operation=remove`

Calculate the network impact of a potential operation before executing it.

#### Parameters
- `nodeType`: bootnode, validator, member, rpc
- `operation`: add, remove

#### Response
```json
{
  "nodeType": "validator",
  "operation": "remove",
  "networkImpact": {
    "requiresGenesisUpdate": true,
    "requiresAllNodesRestart": true,
    "requiresBootnodeRestart": true,
    "requiresStaticNodesUpdate": true,
    "recommendedActions": [
      "Update genesis.json with new validator set",
      "Update static-nodes.json on all nodes",
      "Restart entire network (validators require genesis changes)"
    ],
    "impactLevel": "high",
    "estimatedDowntime": "5-10 minutes"
  }
}
```

## Debug Endpoints

Available only when `GIN_MODE=debug`.

### Debug Configuration

View current application configuration.

**Endpoint:** `GET /debug/config`

**Response:**
```json
{
  "config": {
    "port": "8080",
    "runMode": "standalone",
    "outputDir": "./output",
    "ginMode": "debug"
  }
}
```

### Debug Storage

View storage backend information.

**Endpoint:** `GET /debug/storage`

**Response:**
```json
{
  "type": "filesystem",
  "path": "/app/output"
}
```

## Error Codes

| Status Code | Description |
|-------------|-------------|
| 200 | Success |
| 400 | Bad Request - Invalid input |
| 404 | Not Found - Endpoint not available |
| 409 | Conflict - Node already exists or validation failed |
| 500 | Internal Server Error |

## Rate Limiting

No rate limiting implemented in the current version.

## Examples

### Complete Network Setup

```bash
# 1. Generate genesis
curl -X POST http://localhost:8080/api/v1/genesis \
  -H "Content-Type: application/json" \
  -d '{
    "chainId": 1337,
    "consensus": "qbft",
    "blockPeriod": 2
  }'

# 2. Create bootnodes
curl -X POST http://localhost:8080/api/v1/bootnode-config \
  -H "Content-Type: application/json" \
  -d '{
    "nodeName": "bootnode",
    "count": 2
  }'

# 3. Create validators
curl -X POST http://localhost:8080/api/v1/validator-config \
  -H "Content-Type: application/json" \
  -d '{
    "nodeName": "validator",
    "count": 4,
    "bootnodes": []
  }'

# 4. Get network status
curl http://localhost:8080/api/v1/network-info
```

### Dynamic Node Management Examples

#### 1. Adding a New Validator

```bash
curl -X POST http://localhost:8080/api/v1/nodes/add \
  -H "Content-Type: application/json" \
  -d '{
    "nodeType": "validator",
    "nodeName": "new-validator",
    "count": 1
  }'
```

**Impact**: Requires updating genesis.json and restarting all nodes.

#### 2. Adding Multiple Members

```bash
curl -X POST http://localhost:8080/api/v1/nodes/add \
  -H "Content-Type: application/json" \
  -d '{
    "nodeType": "member",
    "nodeName": "member-batch",
    "count": 3
  }'
```

**Impact**: Only requires updating static-nodes.json and restarting bootnodes.

#### 3. Removing an RPC Node

```bash
curl -X POST http://localhost:8080/api/v1/nodes/remove \
  -H "Content-Type: application/json" \
  -d '{
    "nodeType": "rpc",
    "nodeName": "old-rpc"
  }'
```

**Impact**: Only requires updating static-nodes.json and restarting bootnodes.

#### 4. Network Impact Analysis

```bash
# Check impact before making changes
curl "http://localhost:8080/api/v1/impact?nodeType=validator&operation=add"
```

### Error Handling Example

```bash
# Invalid consensus mechanism
curl -X POST http://localhost:8080/api/v1/genesis \
  -H "Content-Type: application/json" \
  -d '{
    "chainId": 1337,
    "consensus": "invalid"
  }'

# Response:
{
  "error": "unsupported consensus mechanism: invalid (supported: qbft, ibft2, clique)",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Node Types & Impact Matrix

| Node Type | Add Impact | Remove Impact | Restart Requirements |
|-----------|------------|---------------|---------------------|
| **Bootnode** | Bootnode restart required | Bootnode restart required | Update static-nodes.json, restart bootnodes |
| **Validator** | All nodes restart required | All nodes restart required | Update genesis.json + static-nodes.json, restart all |
| **Member** | Bootnode restart required | Bootnode restart required | Update static-nodes.json, restart bootnodes only |
| **RPC** | Bootnode restart required | Bootnode restart required | Update static-nodes.json, restart bootnodes only |

## Best Practices

### 1. Member/RPC Node Changes (Minimal Impact)
- ✅ Can be done during business hours
- ✅ Only affects bootnode restart (~30 seconds)
- ✅ No genesis changes required

### 2. Validator Changes (High Impact)
- ⚠️ Should be planned during maintenance windows
- ⚠️ Requires full network restart
- ⚠️ Updates genesis.json

### 3. Bootnode Changes (Medium Impact)
- ⚠️ Affects network discovery
- ⚠️ Requires bootnode restart
- ⚠️ Plan during low-traffic periods 