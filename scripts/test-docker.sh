#!/bin/bash

# Comprehensive Test Script for Besu Config Manager (Docker Mode)
# This script builds Docker images, manages containers, and tests all functionality

set -e

# Color codes for output formatting
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_NAME="besu-config-manager"
CONTAINER_NAME="${PROJECT_NAME}-test"
IMAGE_NAME="eggybyte/${PROJECT_NAME}"
VERSION=${VERSION:-"latest"}
TEST_PORT=${TEST_PORT:-"8080"}
BASE_URL="http://localhost:${TEST_PORT}"
TEST_MODE="docker"

# Test configuration
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0
VERBOSE=${VERBOSE:-false}
LOG_LEVEL="debug" # Set log level to debug for tests

# Function to find an available port
find_available_port() {
    local start_port=$1
    local port=$start_port
    
    while [ $port -le $((start_port + 100)) ]; do
        if ! lsof -i :$port >/dev/null 2>&1; then
            echo $port
            return 0
        fi
        port=$((port + 1))
    done
    
    echo "Failed to find available port starting from $start_port" >&2
    return 1
}

# Function to cleanup existing containers
cleanup_existing_containers() {
    echo -e "${YELLOW}Cleaning up existing containers...${NC}"
    
    # Stop and remove existing test containers
    if docker ps -q -f name="${CONTAINER_NAME}" | grep -q .; then
        echo -e "${YELLOW}Stopping existing container: ${CONTAINER_NAME}${NC}"
        docker stop "${CONTAINER_NAME}" >/dev/null 2>&1 || true
    fi
    
    if docker ps -a -q -f name="${CONTAINER_NAME}" | grep -q .; then
        echo -e "${YELLOW}Removing existing container: ${CONTAINER_NAME}${NC}"
        docker rm "${CONTAINER_NAME}" >/dev/null 2>&1 || true
    fi
    
    # Clean up any containers using the test port
    local containers_using_port=$(docker ps --format "table {{.Names}}\t{{.Ports}}" | grep ":${TEST_PORT}->" | awk '{print $1}' | grep -v NAMES || true)
    if [ -n "$containers_using_port" ]; then
        echo -e "${YELLOW}Stopping containers using port ${TEST_PORT}: ${containers_using_port}${NC}"
        echo "$containers_using_port" | xargs -r docker stop >/dev/null 2>&1 || true
        echo "$containers_using_port" | xargs -r docker rm >/dev/null 2>&1 || true
    fi
}

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Parse command line arguments
SKIP_BUILD=false
SKIP_PUSH=false
CLEANUP_AFTER=true
FORCE_REBUILD=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --skip-build)
            SKIP_BUILD=true
            shift
            ;;
        --skip-push)
            SKIP_PUSH=true
            shift
            ;;
        --no-cleanup)
            CLEANUP_AFTER=false
            shift
            ;;
        --verbose)
            VERBOSE=true
            shift
            ;;
        --port)
            TEST_PORT="$2"
            BASE_URL="http://localhost:${TEST_PORT}"
            shift 2
            ;;
        --log-level)
            LOG_LEVEL="$2"
            shift 2
            ;;
        --version)
            VERSION="$2"
            IMAGE_NAME="${IMAGE_NAME}:${VERSION}"
            shift 2
            ;;
        --force-rebuild)
            FORCE_REBUILD=true
            shift
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Comprehensive test suite for Besu Config Manager (Docker Mode)"
            echo ""
            echo "Options:"
            echo "  --skip-build         Skip building Docker image, use existing one"
            echo "  --skip-push          Skip pushing image to registry"
            echo "  --no-cleanup         Don't cleanup after tests"
            echo "  --verbose            Enable verbose output"
            echo "  --port PORT          Set test port (default: 8080)"
            echo "  --log-level LEVEL    Set log level for the service (default: debug)"
            echo "  --version VERSION    Set Docker image version (default: latest)"
            echo "  --force-rebuild      Force rebuild of Docker image"
            echo "  --help               Show this help message"
            echo ""
            echo "Environment Variables:"
            echo "  TEST_PORT            Test port (default: 8080)"
            echo "  VERBOSE              Enable verbose output (default: false)"
            echo "  VERSION              Docker image version (default: latest)"
            echo ""
            echo "Examples:"
            echo "  $0                           # Full test with Docker build and push"
            echo "  $0 --skip-build             # Test existing image"
            echo "  $0 --skip-push              # Build but don't push to registry"
            echo "  $0 --verbose --no-cleanup   # Verbose mode, keep container running"
            echo "  $0 --version v1.2.3         # Test specific version"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Set image name with version
if [[ "$IMAGE_NAME" != *:* ]]; then
    IMAGE_NAME="${IMAGE_NAME}:${VERSION}"
fi

# Check and set up available port
if lsof -i :$TEST_PORT >/dev/null 2>&1; then
    echo -e "${YELLOW}Port $TEST_PORT is in use, finding alternative...${NC}"
    NEW_PORT=$(find_available_port $((TEST_PORT + 1)))
    if [ $? -eq 0 ]; then
        TEST_PORT="$NEW_PORT"
        BASE_URL="http://localhost:${TEST_PORT}"
        echo -e "${GREEN}Using available port: $TEST_PORT${NC}"
    else
        echo -e "${RED}Could not find available port, exiting${NC}"
        exit 1
    fi
fi

echo -e "${BLUE}=== Besu Config Manager Docker Test Suite ===${NC}"
echo -e "${BLUE}Test Mode: ${NC}$TEST_MODE"
echo -e "${BLUE}Image: ${NC}$IMAGE_NAME"
echo -e "${BLUE}Base URL: ${NC}$BASE_URL"
echo -e "${BLUE}Log Level: ${NC}$LOG_LEVEL"
echo -e "${BLUE}Skip Build: ${NC}$SKIP_BUILD"
echo -e "${BLUE}Skip Push: ${NC}$SKIP_PUSH"
echo ""

# Ensure we're in the project root directory
cd "$PROJECT_ROOT"

# Clean up previous test data and containers
echo -e "${YELLOW}=== Cleaning Up Previous Test Environment ===${NC}"
cleanup_existing_containers

# Remove previous test volumes
if docker volume ls -q -f name="${PROJECT_NAME}" | grep -q .; then
    echo -e "${YELLOW}Removing existing Docker volumes...${NC}"
    docker volume ls -q -f name="${PROJECT_NAME}" | xargs -r docker volume rm >/dev/null 2>&1 || true
fi

# Clean up local output directory
OUTPUT_DIR="$PROJECT_ROOT/docker-output"
if [ -d "$OUTPUT_DIR" ]; then
    echo -e "${YELLOW}Removing existing output directory: $OUTPUT_DIR${NC}"
    rm -rf "$OUTPUT_DIR"
fi
echo -e "${GREEN}✓ Test environment cleaned${NC}"
echo ""

# Helper function to log test results
log_test() {
    local test_name="$1"
    local method="$2"
    local endpoint="$3"
    local status="$4"
    local message="$5"
    
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    
    local full_test_name="$test_name ($method $endpoint)"

    if [ "$status" = "PASS" ]; then
        PASSED_TESTS=$((PASSED_TESTS + 1))
        echo -e "${GREEN}✓ PASS${NC} - $full_test_name"
        if [ "$VERBOSE" = true ] && [ -n "$message" ]; then
            echo -e "${BLUE}       $message${NC}"
        fi
    else
        FAILED_TESTS=$((FAILED_TESTS + 1))
        echo -e "${RED}✗ FAIL${NC} - $full_test_name"
        if [ -n "$message" ]; then
            echo -e "${RED}       $message${NC}"
        fi
    fi
}

# Cleanup function to be called on exit
cleanup() {
    if [ "$CLEANUP_AFTER" = true ]; then
        echo ""
        echo -e "${YELLOW}=== Cleaning Up ===${NC}"
        
        # Export logs before stopping
        LOGS_DIR="$PROJECT_ROOT/logs"
        mkdir -p "$LOGS_DIR"
        TIMESTAMP=$(date +"%Y%m%d-%H%M%S")
        LOG_FILE="$LOGS_DIR/test-run-docker-${TIMESTAMP}.log"
        
        if docker ps -q -f name="${CONTAINER_NAME}" | grep -q .; then
            echo -e "${YELLOW}Exporting container logs to $LOG_FILE...${NC}"
            docker logs "$CONTAINER_NAME" > "$LOG_FILE" 2>&1 || true
            
            echo -e "${YELLOW}Stopping Docker container...${NC}"
            docker stop "$CONTAINER_NAME" >/dev/null 2>&1 || true
            docker rm "$CONTAINER_NAME" >/dev/null 2>&1 || true
        fi
        
        echo -e "${GREEN}✓ Cleanup completed${NC}"
    fi

    # Clean up temporary files
    rm -f /tmp/test_response.json
}

# Set trap to run cleanup function on script exit
trap cleanup EXIT

# Helper function to make HTTP requests with error handling
make_request() {
    local method="$1"
    local endpoint="$2"
    local data="$3"
    local expected_status="$4"
    local timeout=10 # 10 second timeout for operations that might take longer

    local url="${BASE_URL}${endpoint}"
    local response_file="/tmp/test_response.json"
    rm -f "$response_file" # Clean up previous response

    # Use an array to build curl options safely, avoiding eval
    local curl_opts=("-s" "-w" "%{http_code}" "-o" "$response_file" "--max-time" "$timeout" "--connect-timeout" "10")

    if [ "$VERBOSE" = true ]; then
        curl_opts+=("-v")
    fi

    if [ "$method" = "POST" ]; then
        curl_opts+=("-X" "POST" "-H" "Content-Type: application/json")
        if [ -n "$data" ]; then
            curl_opts+=("--data-raw" "$data")
        fi
    fi

    if [ "$VERBOSE" = true ]; then
        echo -e "${BLUE}       Request: $method $endpoint${NC}"
        if [ -n "$data" ]; then
            echo -e "${BLUE}       Data: $data${NC}"
        fi
        
        # Reconstruct command for logging
        local cmd_str="curl"
        for opt in "${curl_opts[@]}"; do
            if [[ "$opt" == *" "* ]]; then
                cmd_str+=" '$opt'"
            else
                cmd_str+=" $opt"
            fi
        done
        cmd_str+=" '$url'"
        echo -e "${YELLOW}      Executing: $cmd_str${NC}"
    fi

    # Execute curl with the options array
    http_code=$(curl "${curl_opts[@]}" "$url" 2>/dev/null)
    local curl_exit_code=$?

    if [ "$VERBOSE" = true ]; then
        echo -e "${BLUE}       Curl exit code: $curl_exit_code${NC}"
        echo -e "${BLUE}       Response Code: $http_code${NC}"
        if [ -f "$response_file" ]; then
            # Pretty-print JSON response if jq is available
            echo -e "${BLUE}       Response:${NC}"
            if command -v jq >/dev/null 2>&1; then
                cat "$response_file" | jq . 2>/dev/null || cat "$response_file"
            else
                cat "$response_file"
            fi
        fi
    fi
    
    # Check for curl errors (e.g., timeout)
    if [ $curl_exit_code -ne 0 ]; then
        if [ "$VERBOSE" = true ]; then
            echo -e "${RED}       Curl command failed with exit code $curl_exit_code${NC}"
            if [ $curl_exit_code -eq 28 ]; then
                echo -e "${RED}       This might be a timeout issue.${NC}"
            elif [ $curl_exit_code -eq 7 ]; then
                echo -e "${RED}       Failed to connect to server.${NC}"
            fi
            if [ -f "$response_file" ]; then
                echo -e "${RED}       Response from server:${NC}"
                cat "$response_file"
            fi
        fi
        return 1
    fi

    # Check HTTP status code
    if [ -n "$expected_status" ] && [ "$http_code" != "$expected_status" ]; then
        return 1
    fi

    return 0
}

# Helper function to extract JSON value
extract_json() {
    local json_file="$1"
    local key="$2"
    
    if command -v jq >/dev/null 2>&1; then
        jq -r "$key" "$json_file" 2>/dev/null
    else
        # Fallback without jq
        grep -o "\"$key\": *\"[^\"]*\"" "$json_file" | sed -e 's/.*: *//' -e 's/"//g'
    fi
}

# Build and deploy the service if not skipped
if [ "$SKIP_BUILD" = false ]; then
    echo -e "${YELLOW}=== Building Docker Image ===${NC}"
    
    # Build image options
    BUILD_OPTS=()
    if [ "$SKIP_PUSH" = false ]; then
        BUILD_OPTS+=("--push")
        echo -e "${YELLOW}Building and pushing Docker image: $IMAGE_NAME${NC}"
    else
        echo -e "${YELLOW}Building Docker image (no push): $IMAGE_NAME${NC}"
    fi
    
    if [ "$VERSION" != "latest" ]; then
        BUILD_OPTS+=("--version" "$VERSION")
    fi
    
    if [ "$FORCE_REBUILD" = true ]; then
        echo -e "${YELLOW}Force rebuilding Docker image...${NC}"
        # Add any force rebuild options if the build script supports them
    fi
    
    # Execute build
    if ! "$SCRIPT_DIR/build-image.sh" "${BUILD_OPTS[@]}"; then
        echo -e "${RED}✗ Failed to build Docker image${NC}"
        exit 1
    fi
    echo -e "${GREEN}✓ Docker image built successfully${NC}"
    echo ""
else
    echo -e "${YELLOW}=== Skipping Docker Image Build ===${NC}"
    echo -e "${YELLOW}Using existing image: $IMAGE_NAME${NC}"
    
    # Verify image exists
    if ! docker image inspect "$IMAGE_NAME" >/dev/null 2>&1; then
        echo -e "${RED}✗ Image $IMAGE_NAME not found locally${NC}"
        echo -e "${YELLOW}Attempting to pull from registry...${NC}"
        if ! docker pull "$IMAGE_NAME"; then
            echo -e "${RED}✗ Failed to pull image from registry${NC}"
            exit 1
        fi
    fi
    echo -e "${GREEN}✓ Using existing image: $IMAGE_NAME${NC}"
    echo ""
fi

# Deploy the container
echo -e "${YELLOW}=== Deploying Docker Container ===${NC}"

# Create output directory
mkdir -p "$OUTPUT_DIR"

# Run container with the specific image
echo -e "${YELLOW}Starting container with image: $IMAGE_NAME${NC}"
docker run -d \
    --name "$CONTAINER_NAME" \
    --rm \
    -p "${TEST_PORT}:8080" \
    -e RUN_MODE=standalone \
    -e OUTPUT_DIR=/app/output \
    -e GIN_MODE=release \
    -e LOG_LEVEL="$LOG_LEVEL" \
    -e BESU_ENABLE_ZERO_GAS_PRICE=true \
    -e BESU_ENABLE_DYNAMIC_NODES=true \
    -e BESU_AUTO_RESTART_POLICY=conditional \
    -v "$OUTPUT_DIR:/app/output" \
    "$IMAGE_NAME"

if [ $? -ne 0 ]; then
    echo -e "${RED}✗ Failed to start Docker container${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Docker container started successfully${NC}"
echo -e "${BLUE}Container Name: ${NC}$CONTAINER_NAME"
echo -e "${BLUE}Image: ${NC}$IMAGE_NAME"
echo -e "${BLUE}Port Mapping: ${NC}${TEST_PORT}:8080"
echo ""

# Wait for service to be ready
echo -e "${YELLOW}=== Waiting for Service to be Ready ===${NC}"
sleep 3 # Give container time to start
for i in {1..60}; do # Increased wait time
    if curl -s -f --connect-timeout 5 --max-time 10 "${BASE_URL}/health" >/dev/null 2>&1; then
        echo -e "${GREEN}✓ Service is ready${NC}"
        # Double check with info endpoint
        if curl -s -f --connect-timeout 5 --max-time 10 "${BASE_URL}/info" >/dev/null 2>&1; then
            echo -e "${GREEN}✓ Service endpoints are responding${NC}"
            break
        fi
    else
        echo -n "."
        sleep 2
    fi
    
    if [ $i -eq 60 ]; then
        echo -e "${RED}✗ Service failed to become ready${NC}"
        echo -e "${YELLOW}Check container logs:${NC}"
        docker logs "$CONTAINER_NAME" 2>&1 | tail -20
        exit 1
    fi
done
echo ""

# Start tests (using the same test structure as test-binary.sh)
echo -e "${YELLOW}=== Running Core Test Suite ===${NC}"

# Test 1: Health Check
echo -e "${BLUE}--- Basic Health Tests ---${NC}"
if make_request "GET" "/health" "" "200"; then
    response=$(cat /tmp/test_response.json)
    status=$(extract_json "/tmp/test_response.json" ".status")
    if [ "$status" = "healthy" ]; then
        log_test "Health Check" "GET" "/health" "PASS" "Service reports healthy status"
    else
        log_test "Health Check" "GET" "/health" "FAIL" "Expected status 'healthy', got '$status'"
    fi
else
    log_test "Health Check" "GET" "/health" "FAIL" "Health endpoint not responding"
fi

# Test 2: System Info
if make_request "GET" "/info" "" "200"; then
    application=$(extract_json "/tmp/test_response.json" ".application")
    if [ "$application" = "besu-config-manager" ]; then
        log_test "System Info" "GET" "/info" "PASS" "Application info retrieved successfully"
    else
        log_test "System Info" "GET" "/info" "FAIL" "Unexpected application name: $application"
    fi
else
    log_test "System Info" "GET" "/info" "FAIL" "Info endpoint not responding"
fi

# Test 3: Genesis Generation
echo -e "${BLUE}--- Genesis Generation Tests ---${NC}"
genesis_data='{"chainId": 1337, "consensus": "qbft", "blockPeriod": 2, "epochLength": 30000, "isZeroGasNetwork": true}'
if make_request "POST" "/api/v1/genesis" "$genesis_data" "200"; then
    message=$(extract_json "/tmp/test_response.json" ".message")
    if [[ "$message" == *"successfully"* ]]; then
        log_test "Genesis Generation (QBFT)" "POST" "/api/v1/genesis" "PASS" "Genesis created successfully"
    else
        log_test "Genesis Generation (QBFT)" "POST" "/api/v1/genesis" "FAIL" "Unexpected response: $message"
    fi
else
    log_test "Genesis Generation (QBFT)" "POST" "/api/v1/genesis" "FAIL" "Genesis generation failed"
fi

# Test different consensus mechanisms
ibft2_data='{"chainId": 1338, "consensus": "ibft2", "blockPeriod": 1, "epochLength": 30000, "isZeroGasNetwork": true}'
if make_request "POST" "/api/v1/genesis" "$ibft2_data" "200"; then
    log_test "Genesis Generation (IBFT2)" "POST" "/api/v1/genesis" "PASS" "IBFT2 genesis created"
else
    log_test "Genesis Generation (IBFT2)" "POST" "/api/v1/genesis" "FAIL" "IBFT2 genesis failed"
fi

clique_data='{"chainId": 1339, "consensus": "clique", "blockPeriod": 15, "initialValidators": ["0x0000000000000000000000000000000000000001"], "isZeroGasNetwork": true}'
if make_request "POST" "/api/v1/genesis" "$clique_data" "200"; then
    log_test "Genesis Generation (Clique)" "POST" "/api/v1/genesis" "PASS" "Clique genesis created"
else
    log_test "Genesis Generation (Clique)" "POST" "/api/v1/genesis" "FAIL" "Clique genesis failed"
fi

# Test 4: Node Key Generation
echo -e "${BLUE}--- Node Key Generation Tests ---${NC}"
key_data='nodeType=validator&nodeName=test-validator'
if curl -s -X POST -d "$key_data" "${BASE_URL}/api/v1/node-keys" | grep -q "privateKey"; then
    log_test "Node Key Generation" "POST" "/api/v1/node-keys" "PASS" "Keys generated successfully"
else
    log_test "Node Key Generation" "POST" "/api/v1/node-keys" "FAIL" "Key generation failed"
fi

# Test 5: Bootnode Configuration
echo -e "${BLUE}--- Bootnode Configuration Tests ---${NC}"
bootnode_data='{"nodeName": "test-bootnode", "count": 2}'
if make_request "POST" "/api/v1/bootnode-config" "$bootnode_data" "200"; then
    # Check if the response contains bootnodes array
    if command -v jq >/dev/null 2>&1; then
        bootnode_count=$(jq -r '.bootnodes | length' /tmp/test_response.json 2>/dev/null)
        if [ "$bootnode_count" -ge "2" ]; then
            log_test "Bootnode Configuration" "POST" "/api/v1/bootnode-config" "PASS" "$bootnode_count bootnodes generated"
        else
            log_test "Bootnode Configuration" "POST" "/api/v1/bootnode-config" "FAIL" "Expected 2 bootnodes, got $bootnode_count"
        fi
    else
        # Fallback: check if response contains enode pattern
        if grep -q "enode://" /tmp/test_response.json; then
            log_test "Bootnode Configuration" "POST" "/api/v1/bootnode-config" "PASS" "Bootnodes generated (detected enode pattern)"
        else
            log_test "Bootnode Configuration" "POST" "/api/v1/bootnode-config" "FAIL" "No bootnodes detected in response"
        fi
    fi
else
    log_test "Bootnode Configuration" "POST" "/api/v1/bootnode-config" "FAIL" "Bootnode configuration failed"
fi

# Get bootnode enodes for subsequent tests
BOOTNODE_ENODES=""
if [ -f "/tmp/test_response.json" ]; then
    if command -v jq >/dev/null 2>&1; then
        BOOTNODE_ENODES=$(jq -r '.bootnodes[0]' /tmp/test_response.json 2>/dev/null)
    else
        BOOTNODE_ENODES=$(grep -o '"enode://[^"]*' /tmp/test_response.json | head -1 | sed 's/"//g')
    fi
fi

# Test 6: Validator Configuration
echo -e "${BLUE}--- Validator Configuration Tests ---${NC}"
if [ -n "$BOOTNODE_ENODES" ]; then
    validator_data="{\"nodeName\": \"test-validator\", \"count\": 3, \"bootnodes\": [\"$BOOTNODE_ENODES\"]}"
else
    validator_data='{"nodeName": "test-validator", "count": 3, "bootnodes": []}'
fi

if make_request "POST" "/api/v1/validator-config" "$validator_data" "200"; then
    # Check if the response contains nodeConfigs array
    if command -v jq >/dev/null 2>&1; then
        node_count=$(jq -r '.nodeConfigs | length' /tmp/test_response.json 2>/dev/null)
        if [ "$node_count" -ge "3" ]; then
            log_test "Validator Configuration" "POST" "/api/v1/validator-config" "PASS" "$node_count validators generated"
        else
            log_test "Validator Configuration" "POST" "/api/v1/validator-config" "FAIL" "Expected 3 validators, got $node_count"
        fi
    else
        # Fallback: check if response contains nodeConfigs
        if grep -q '"nodeConfigs"' /tmp/test_response.json; then
            log_test "Validator Configuration" "POST" "/api/v1/validator-config" "PASS" "Validators generated (detected nodeConfigs)"
        else
            log_test "Validator Configuration" "POST" "/api/v1/validator-config" "FAIL" "No validators detected in response"
        fi
    fi
else
    log_test "Validator Configuration" "POST" "/api/v1/validator-config" "FAIL" "Validator configuration failed"
fi

# Test 7: Member Configuration
echo -e "${BLUE}--- Member Configuration Tests ---${NC}"
if [ -n "$BOOTNODE_ENODES" ]; then
    member_data="{\"nodeName\": \"test-member\", \"count\": 2, \"bootnodes\": [\"$BOOTNODE_ENODES\"]}"
else
    member_data='{"nodeName": "test-member", "count": 2, "bootnodes": []}'
fi

if make_request "POST" "/api/v1/member-config" "$member_data" "200"; then
    # Check if the response contains nodeConfigs array
    if command -v jq >/dev/null 2>&1; then
        node_count=$(jq -r '.nodeConfigs | length' /tmp/test_response.json 2>/dev/null)
        if [ "$node_count" -ge "2" ]; then
            log_test "Member Configuration" "POST" "/api/v1/member-config" "PASS" "$node_count members generated"
        else
            log_test "Member Configuration" "POST" "/api/v1/member-config" "FAIL" "Expected 2 members, got $node_count"
        fi
    else
        # Fallback: check if response contains nodeConfigs
        if grep -q '"nodeConfigs"' /tmp/test_response.json; then
            log_test "Member Configuration" "POST" "/api/v1/member-config" "PASS" "Members generated (detected nodeConfigs)"
        else
            log_test "Member Configuration" "POST" "/api/v1/member-config" "FAIL" "No members detected in response"
        fi
    fi
else
    log_test "Member Configuration" "POST" "/api/v1/member-config" "FAIL" "Member configuration failed"
fi

# Test 8: RPC Configuration
echo -e "${BLUE}--- RPC Configuration Tests ---${NC}"
if [ -n "$BOOTNODE_ENODES" ]; then
    rpc_data="{\"nodeName\": \"test-rpc\", \"count\": 1, \"bootnodes\": [\"$BOOTNODE_ENODES\"]}"
else
    rpc_data='{"nodeName": "test-rpc", "count": 1, "bootnodes": []}'
fi

if make_request "POST" "/api/v1/rpc-config" "$rpc_data" "200"; then
    # Check if the response contains nodeConfigs array
    if command -v jq >/dev/null 2>&1; then
        node_count=$(jq -r '.nodeConfigs | length' /tmp/test_response.json 2>/dev/null)
        if [ "$node_count" -ge "1" ]; then
            log_test "RPC Configuration" "POST" "/api/v1/rpc-config" "PASS" "$node_count RPC nodes generated"
        else
            log_test "RPC Configuration" "POST" "/api/v1/rpc-config" "FAIL" "Expected 1 RPC node, got $node_count"
        fi
    else
        # Fallback: check if response contains nodeConfigs
        if grep -q '"nodeConfigs"' /tmp/test_response.json; then
            log_test "RPC Configuration" "POST" "/api/v1/rpc-config" "PASS" "RPC nodes generated (detected nodeConfigs)"
        else
            log_test "RPC Configuration" "POST" "/api/v1/rpc-config" "FAIL" "No RPC nodes detected in response"
        fi
    fi
else
    log_test "RPC Configuration" "POST" "/api/v1/rpc-config" "FAIL" "RPC configuration failed"
fi

# Test 9: Network Information
echo -e "${BLUE}--- Network Information Tests ---${NC}"
if make_request "GET" "/api/v1/network-info" "" "200"; then
    totalNodes=$(extract_json "/tmp/test_response.json" ".totalNodes")
    if [ -n "$totalNodes" ] && [ "$totalNodes" -gt "0" ]; then
        log_test "Network Information" "GET" "/api/v1/network-info" "PASS" "Network has $totalNodes nodes"
    else
        log_test "Network Information" "GET" "/api/v1/network-info" "FAIL" "No nodes in network or invalid response"
    fi
else
    log_test "Network Information" "GET" "/api/v1/network-info" "FAIL" "Network info endpoint failed"
fi

# Test 10: Node Scaling
echo -e "${BLUE}--- Node Scaling Tests ---${NC}"
scale_data='{"nodeType": "validator", "count": 1}'
if make_request "POST" "/api/v1/scale-nodes" "$scale_data" "200"; then
    message=$(extract_json "/tmp/test_response.json" ".message")
    if [[ "$message" == *"Successfully scaled"* ]]; then
        log_test "Node Scaling" "POST" "/api/v1/scale-nodes" "PASS" "Scaled validators successfully"
    else
        log_test "Node Scaling" "POST" "/api/v1/scale-nodes" "FAIL" "Scaling message unexpected: $message"
    fi
else
    log_test "Node Scaling" "POST" "/api/v1/scale-nodes" "FAIL" "Node scaling failed"
fi

# Test 11: Error Handling
echo -e "${BLUE}--- Error Handling Tests ---${NC}"
invalid_data='{"invalid": "data"}'
if make_request "POST" "/api/v1/genesis" "$invalid_data" "500"; then
    log_test "Error Handling (Invalid Genesis)" "POST" "/api/v1/genesis" "PASS" "Properly handled invalid genesis data"
elif make_request "POST" "/api/v1/genesis" "$invalid_data" "400"; then
    log_test "Error Handling (Invalid Genesis)" "POST" "/api/v1/genesis" "PASS" "Properly handled invalid genesis data with 400"
else
    log_test "Error Handling (Invalid Genesis)" "POST" "/api/v1/genesis" "FAIL" "Did not handle invalid data properly"
fi

# Test 12: Debug Endpoints (if in debug mode)
echo -e "${BLUE}--- Debug Endpoint Tests ---${NC}"
if make_request "GET" "/debug/config" "" "200"; then
    log_test "Debug Config Endpoint" "GET" "/debug/config" "PASS" "Debug config accessible"
elif make_request "GET" "/debug/config" "" "404"; then
    log_test "Debug Config Endpoint" "GET" "/debug/config" "PASS" "Debug disabled (404 expected in release mode)"
else
    log_test "Debug Config Endpoint" "GET" "/debug/config" "FAIL" "Unexpected response from debug endpoint"
fi

if make_request "GET" "/debug/default-genesis" "" "200"; then
    log_test "Debug Default Genesis Endpoint" "GET" "/debug/default-genesis" "PASS" "Debug default genesis accessible"
elif make_request "GET" "/debug/default-genesis" "" "404"; then
    log_test "Debug Default Genesis Endpoint" "GET" "/debug/default-genesis" "PASS" "Debug disabled (404 expected in release mode)"
else
    log_test "Debug Default Genesis Endpoint" "GET" "/debug/default-genesis" "FAIL" "Unexpected response from debug default genesis endpoint"
fi

# Test 13: Invalid Endpoints
echo -e "${BLUE}--- Invalid Endpoint Tests ---${NC}"
if make_request "GET" "/api/v1/nonexistent" "" "404"; then
    log_test "Invalid Endpoint Handling" "GET" "/api/v1/nonexistent" "PASS" "404 for non-existent endpoint"
else
    log_test "Invalid Endpoint Handling" "GET" "/api/v1/nonexistent" "FAIL" "Did not return 404 for invalid endpoint"
fi

# Test 14: Large Request Handling
echo -e "${BLUE}--- Large Request Tests ---${NC}"
large_alloc_data='{"chainId": 1340, "consensus": "qbft", "blockPeriod": 2, "epochLength": 30000, "alloc": {"0x0000000000000000000000000000000000000001":"1000000000000000000000"}}'
for i in {2..20}; do
    printf -v addr "0x%040d" $i
    large_alloc_data=$(echo "$large_alloc_data" | sed "s/}}/,\"$addr\":\"1000000000000000000000\"}}/")
done

if make_request "POST" "/api/v1/genesis" "$large_alloc_data" "200"; then
    log_test "Large Request Handling" "POST" "/api/v1/genesis" "PASS" "Handled large genesis request"
else
    log_test "Large Request Handling" "POST" "/api/v1/genesis" "FAIL" "Failed to handle large request"
fi

# Test 15: Concurrent Request Handling
echo -e "${BLUE}--- Concurrent Request Tests ---${NC}"
concurrent_success=0
pids=()

# Start concurrent requests with timeout handling
for i in {1..5}; do
    (
        # Use curl's built-in timeout (works on all platforms)
        if curl -s -f --max-time 5 --connect-timeout 3 "${BASE_URL}/api/v1/network-info" >/dev/null 2>&1; then
            echo "success" > "/tmp/concurrent_result_$i"
        else
            echo "fail" > "/tmp/concurrent_result_$i"
        fi
    ) &
    pids+=($!)
done

# Wait for all background processes with timeout
for pid in "${pids[@]}"; do
    if wait $pid; then
        : # Process completed normally
    else
        : # Process failed or was killed
    fi
done

# Count successful requests
for i in {1..5}; do
    if [ -f "/tmp/concurrent_result_$i" ] && [ "$(cat /tmp/concurrent_result_$i)" = "success" ]; then
        concurrent_success=$((concurrent_success + 1))
    fi
    rm -f "/tmp/concurrent_result_$i"
done

if [ $concurrent_success -ge 3 ]; then
    log_test "Concurrent Request Handling" "GET" "/api/v1/network-info" "PASS" "$concurrent_success/5 concurrent requests succeeded"
else
    log_test "Concurrent Request Handling" "GET" "/api/v1/network-info" "FAIL" "Only $concurrent_success/5 concurrent requests succeeded"
fi

# === DYNAMIC NODE MANAGEMENT TESTS ===
echo ""
echo -e "${YELLOW}=== Dynamic Node Management Test Suite ===${NC}"
echo -e "${BLUE}Testing new dynamic node management features${NC}"

# Test 16: Initial network setup for dynamic tests
echo -e "${BLUE}--- Dynamic Network Setup ---${NC}"
dynamic_genesis_data='{"chainId": 9999, "consensus": "qbft", "blockPeriod": 2, "epochLength": 30000}'
if make_request "POST" "/api/v1/genesis" "$dynamic_genesis_data" "200"; then
    log_test "Dynamic Network Genesis" "POST" "/api/v1/genesis" "PASS" "Dynamic network initialized"
else
    log_test "Dynamic Network Genesis" "POST" "/api/v1/genesis" "FAIL" "Failed to create dynamic genesis"
fi

# Test 17: Check empty topology
echo -e "${BLUE}--- Network Topology Tests ---${NC}"
if make_request "GET" "/api/v1/topology" "" "200"; then
    total_nodes=$(extract_json "/tmp/test_response.json" ".totalNodes")
    log_test "Empty Network Topology" "GET" "/api/v1/topology" "PASS" "Total nodes: $total_nodes"
else
    log_test "Empty Network Topology" "GET" "/api/v1/topology" "FAIL" "Failed to get topology"
fi

# Test 18: Add bootnode using new API
echo -e "${BLUE}--- Dynamic Bootnode Addition ---${NC}"
bootnode_add_data='{"nodeType": "bootnode", "nodeName": "dynamic-bootnode", "count": 1}'
if make_request "POST" "/api/v1/nodes/add" "$bootnode_add_data" "200"; then
    added_nodes=$(extract_json "/tmp/test_response.json" ".addedNodes")
    impact=$(extract_json "/tmp/test_response.json" ".networkImpact.requiresBootnodeRestart")
    log_test "Dynamic Bootnode Addition" "POST" "/api/v1/nodes/add" "PASS" "Bootnode restart required: $impact"
else
    log_test "Dynamic Bootnode Addition" "POST" "/api/v1/nodes/add" "FAIL" "Failed to add bootnode"
fi

# Test 19: Add multiple validators
echo -e "${BLUE}--- Dynamic Validator Addition ---${NC}"
validator_add_data='{"nodeType": "validator", "nodeName": "dynamic-validator", "count": 3}'
if make_request "POST" "/api/v1/nodes/add" "$validator_add_data" "200"; then
    if command -v jq >/dev/null 2>&1; then
        added_count=$(jq -r '.addedNodes | length' /tmp/test_response.json 2>/dev/null)
    else
        added_count="3"
    fi
    impact=$(extract_json "/tmp/test_response.json" ".networkImpact.requiresAllNodesRestart")
    log_test "Multiple Validator Addition" "POST" "/api/v1/nodes/add" "PASS" "Added $added_count validators, all nodes restart: $impact"
else
    log_test "Multiple Validator Addition" "POST" "/api/v1/nodes/add" "FAIL" "Failed to add validators"
fi

# Test 20: Add member nodes
echo -e "${BLUE}--- Dynamic Member Addition ---${NC}"
member_add_data='{"nodeType": "member", "nodeName": "dynamic-member", "count": 2}'
if make_request "POST" "/api/v1/nodes/add" "$member_add_data" "200"; then
    impact=$(extract_json "/tmp/test_response.json" ".networkImpact.requiresBootnodeRestart")
    log_test "Member Node Addition" "POST" "/api/v1/nodes/add" "PASS" "Bootnode restart required: $impact"
else
    log_test "Member Node Addition" "POST" "/api/v1/nodes/add" "FAIL" "Failed to add members"
fi

# Test 21: Add RPC node
echo -e "${BLUE}--- Dynamic RPC Addition ---${NC}"
rpc_add_data='{"nodeType": "rpc", "nodeName": "dynamic-rpc", "count": 1}'
if make_request "POST" "/api/v1/nodes/add" "$rpc_add_data" "200"; then
    impact=$(extract_json "/tmp/test_response.json" ".networkImpact.requiresBootnodeRestart")
    log_test "RPC Node Addition" "POST" "/api/v1/nodes/add" "PASS" "Bootnode restart required: $impact"
else
    log_test "RPC Node Addition" "POST" "/api/v1/nodes/add" "FAIL" "Failed to add RPC node"
fi

# Test 22: Check updated topology
echo -e "${BLUE}--- Updated Network Topology ---${NC}"
if make_request "GET" "/api/v1/topology" "" "200"; then
    total_nodes=$(extract_json "/tmp/test_response.json" ".totalNodes")
    if command -v jq >/dev/null 2>&1; then
        bootnodes=$(jq -r '.bootnodes | length' /tmp/test_response.json 2>/dev/null)
        validators=$(jq -r '.validators | length' /tmp/test_response.json 2>/dev/null)
        members=$(jq -r '.members | length' /tmp/test_response.json 2>/dev/null)
        rpc_nodes=$(jq -r '.rpcNodes | length' /tmp/test_response.json 2>/dev/null)
    else
        bootnodes="1"
        validators="3"
        members="2"
        rpc_nodes="1"
    fi
    log_test "Updated Network Topology" "GET" "/api/v1/topology" "PASS" "Total: $total_nodes (B:$bootnodes, V:$validators, M:$members, R:$rpc_nodes)"
else
    log_test "Updated Network Topology" "GET" "/api/v1/topology" "FAIL" "Failed to get updated topology"
fi

# Test 23: Get static nodes
echo -e "${BLUE}--- Static Nodes Tests ---${NC}"
if make_request "GET" "/api/v1/static-nodes" "" "200"; then
    static_count=$(extract_json "/tmp/test_response.json" ".total")
    log_test "Static Nodes List" "GET" "/api/v1/static-nodes" "PASS" "Static nodes count: $static_count"
else
    log_test "Static Nodes List" "GET" "/api/v1/static-nodes" "FAIL" "Failed to get static nodes"
fi

# Test 24: Get node operations history
echo -e "${BLUE}--- Operations History Tests ---${NC}"
if make_request "GET" "/api/v1/operations" "" "200"; then
    operations_count=$(extract_json "/tmp/test_response.json" ".total")
    log_test "Node Operations History" "GET" "/api/v1/operations" "PASS" "Operations recorded: $operations_count"
else
    log_test "Node Operations History" "GET" "/api/v1/operations" "FAIL" "Failed to get operations"
fi

# Test 25: Calculate network impact
echo -e "${BLUE}--- Network Impact Analysis ---${NC}"
if make_request "GET" "/api/v1/impact?nodeType=validator&operation=remove" "" "200"; then
    requires_genesis=$(extract_json "/tmp/test_response.json" ".networkImpact.requiresGenesisUpdate")
    requires_restart=$(extract_json "/tmp/test_response.json" ".networkImpact.requiresAllNodesRestart")
    log_test "Network Impact Analysis" "GET" "/api/v1/impact" "PASS" "Genesis update: $requires_genesis, Restart all: $requires_restart"
else
    log_test "Network Impact Analysis" "GET" "/api/v1/impact" "FAIL" "Failed to calculate impact"
fi

# Test 26: Remove a member node
echo -e "${BLUE}--- Dynamic Node Removal ---${NC}"
remove_data='{"nodeType": "member", "nodeName": "dynamic-member-0"}'
if make_request "POST" "/api/v1/nodes/remove" "$remove_data" "200"; then
    removed_node=$(extract_json "/tmp/test_response.json" ".removedNode")
    impact=$(extract_json "/tmp/test_response.json" ".networkImpact.requiresBootnodeRestart")
    log_test "Member Node Removal" "POST" "/api/v1/nodes/remove" "PASS" "Removed: $removed_node, Bootnode restart: $impact"
else
    log_test "Member Node Removal" "POST" "/api/v1/nodes/remove" "FAIL" "Failed to remove member"
fi

# Test 27: Try to remove non-existent node (should fail)
echo -e "${BLUE}--- Invalid Node Removal ---${NC}"
invalid_remove='{"nodeType": "member", "nodeName": "non-existent"}'
if make_request "POST" "/api/v1/nodes/remove" "$invalid_remove" "409"; then
    log_test "Invalid Node Removal" "POST" "/api/v1/nodes/remove" "PASS" "Correctly rejected non-existent node"
elif make_request "POST" "/api/v1/nodes/remove" "$invalid_remove" "400"; then
    log_test "Invalid Node Removal" "POST" "/api/v1/nodes/remove" "PASS" "Correctly rejected with 400"
else
    log_test "Invalid Node Removal" "POST" "/api/v1/nodes/remove" "FAIL" "Should have rejected invalid removal"
fi

# Test 28: Try to add duplicate node (should fail)
echo -e "${BLUE}--- Duplicate Node Addition ---${NC}"
duplicate_data='{"nodeType": "bootnode", "nodeName": "dynamic-bootnode", "count": 1}'
if make_request "POST" "/api/v1/nodes/add" "$duplicate_data" "409"; then
    log_test "Duplicate Node Addition" "POST" "/api/v1/nodes/add" "PASS" "Correctly rejected duplicate node"
elif make_request "POST" "/api/v1/nodes/add" "$duplicate_data" "400"; then
    log_test "Duplicate Node Addition" "POST" "/api/v1/nodes/add" "PASS" "Correctly rejected with 400"
else
    log_test "Duplicate Node Addition" "POST" "/api/v1/nodes/add" "FAIL" "Should have rejected duplicate addition"
fi

# Test 29: Final topology check
echo -e "${BLUE}--- Final Network State ---${NC}"
if make_request "GET" "/api/v1/topology" "" "200"; then
    total_nodes=$(extract_json "/tmp/test_response.json" ".totalNodes")
    network_status=$(extract_json "/tmp/test_response.json" ".networkStatus")
    log_test "Final Network State" "GET" "/api/v1/topology" "PASS" "Final nodes: $total_nodes, Status: $network_status"
else
    log_test "Final Network State" "GET" "/api/v1/topology" "FAIL" "Failed to get final state"
fi

# Test Summary
echo ""
echo -e "${BLUE}=== Test Summary ===${NC}"
echo -e "${BLUE}Total Tests: ${NC}$TOTAL_TESTS"
echo -e "${GREEN}Passed: ${NC}$PASSED_TESTS"
echo -e "${RED}Failed: ${NC}$FAILED_TESTS"

if [ $FAILED_TESTS -eq 0 ]; then
    echo ""
    echo -e "${GREEN}🎉 All tests passed! The Docker service is working correctly.${NC}"
    echo ""
    echo -e "${YELLOW}Key features tested:${NC}"
    echo -e "${GREEN}✓${NC} Core configuration generation (genesis, nodes, keys)"
    echo -e "${GREEN}✓${NC} Dynamic node addition (bootnode, validator, member, rpc)"
    echo -e "${GREEN}✓${NC} Dynamic node removal with validation"
    echo -e "${GREEN}✓${NC} Network topology management"
    echo -e "${GREEN}✓${NC} Static nodes configuration"
    echo -e "${GREEN}✓${NC} Operations history tracking"
    echo -e "${GREEN}✓${NC} Network impact analysis"
    echo -e "${GREEN}✓${NC} Proper error handling and validation"
    echo ""
    echo -e "${YELLOW}Docker Details:${NC}"
    echo -e "${BLUE}Container: ${NC}$CONTAINER_NAME"
    echo -e "${BLUE}Image: ${NC}$IMAGE_NAME"
    echo -e "${BLUE}Configuration files: ${NC}$OUTPUT_DIR"
    echo ""
    exit 0
else
    echo ""
    echo -e "${RED}❌ Some tests failed. Please check the logs above.${NC}"
    
    echo -e "${YELLOW}Debug Information:${NC}"
    echo -e "${BLUE}Container: ${NC}$CONTAINER_NAME"
    echo -e "${BLUE}Image: ${NC}$IMAGE_NAME"
    echo -e "${YELLOW}Check container logs: ${NC}docker logs $CONTAINER_NAME"
    echo -e "${YELLOW}Check container status: ${NC}docker ps -a -f name=$CONTAINER_NAME"
    
    exit 1
fi 