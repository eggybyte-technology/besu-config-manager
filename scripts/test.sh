#!/bin/bash

# Comprehensive Test Script for Besu Config Generator
# This script tests all functionality of the besu-config-generator service

set -e

# Color codes for output formatting
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_NAME="besu-config-generator"
CONTAINER_NAME="${PROJECT_NAME}-test"
TEST_PORT=${TEST_PORT:-"8080"}
BASE_URL="http://localhost:${TEST_PORT}"
TEST_MODE=${TEST_MODE:-"docker"}

# Test configuration
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0
VERBOSE=${VERBOSE:-false}

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Parse command line arguments
SKIP_DEPLOY=false
CLEANUP_AFTER=true
USE_LOCAL=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --skip-deploy)
            SKIP_DEPLOY=true
            shift
            ;;
        --no-cleanup)
            CLEANUP_AFTER=false
            shift
            ;;
        --local)
            USE_LOCAL=true
            TEST_MODE="local"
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
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Comprehensive test suite for Besu Config Generator"
            echo ""
            echo "Options:"
            echo "  --skip-deploy        Skip deployment, test existing service"
            echo "  --no-cleanup         Don't cleanup after tests"
            echo "  --local              Test local binary instead of Docker"
            echo "  --verbose            Enable verbose output"
            echo "  --port PORT          Set test port (default: 8080)"
            echo "  --help               Show this help message"
            echo ""
            echo "Environment Variables:"
            echo "  TEST_PORT            Test port (default: 8080)"
            echo "  TEST_MODE            Test mode: docker|local (default: docker)"
            echo "  VERBOSE              Enable verbose output (default: false)"
            echo ""
            echo "Examples:"
            echo "  $0                           # Full test with Docker deployment"
            echo "  $0 --skip-deploy            # Test existing service"
            echo "  $0 --local                  # Test local binary"
            echo "  $0 --verbose --no-cleanup   # Verbose mode, keep containers"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

echo -e "${BLUE}=== Besu Config Generator Test Suite ===${NC}"
echo -e "${BLUE}Test Mode: ${NC}$TEST_MODE"
echo -e "${BLUE}Base URL: ${NC}$BASE_URL"
echo -e "${BLUE}Container: ${NC}$CONTAINER_NAME"
echo -e "${BLUE}Verbose: ${NC}$VERBOSE"
echo ""

# Ensure we're in the project root directory
cd "$PROJECT_ROOT"

# Helper function to log test results
log_test() {
    local test_name="$1"
    local status="$2"
    local message="$3"
    
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    
    if [ "$status" = "PASS" ]; then
        PASSED_TESTS=$((PASSED_TESTS + 1))
        echo -e "${GREEN}✓ PASS${NC} - $test_name"
        if [ "$VERBOSE" = true ] && [ -n "$message" ]; then
            echo -e "${BLUE}       $message${NC}"
        fi
    else
        FAILED_TESTS=$((FAILED_TESTS + 1))
        echo -e "${RED}✗ FAIL${NC} - $test_name"
        if [ -n "$message" ]; then
            echo -e "${RED}       $message${NC}"
        fi
    fi
}

# Helper function to make HTTP requests with error handling
make_request() {
    local method="$1"
    local endpoint="$2"
    local data="$3"
    local expected_status="$4"
    
    local url="${BASE_URL}${endpoint}"
    local curl_cmd="curl -s -w '%{http_code}' -o /tmp/test_response.json"
    
    if [ "$method" = "POST" ]; then
        curl_cmd="$curl_cmd -X POST -H 'Content-Type: application/json'"
        if [ -n "$data" ]; then
            curl_cmd="$curl_cmd -d '$data'"
        fi
    fi
    
    curl_cmd="$curl_cmd '$url'"
    
    if [ "$VERBOSE" = true ]; then
        echo -e "${BLUE}       Request: $method $endpoint${NC}"
        if [ -n "$data" ]; then
            echo -e "${BLUE}       Data: $data${NC}"
        fi
    fi
    
    local http_code
    http_code=$(eval $curl_cmd)
    
    if [ "$VERBOSE" = true ]; then
        echo -e "${BLUE}       Response Code: $http_code${NC}"
        if [ -f "/tmp/test_response.json" ]; then
            echo -e "${BLUE}       Response: $(cat /tmp/test_response.json)${NC}"
        fi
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
        grep -o "\"$key\":[^,}]*" "$json_file" | sed 's/.*://; s/["}]//g' | xargs
    fi
}

# Deploy the service if not skipped
if [ "$SKIP_DEPLOY" = false ]; then
    echo -e "${YELLOW}=== Deploying Service for Testing ===${NC}"
    
    if [ "$USE_LOCAL" = true ]; then
        echo -e "${YELLOW}Starting local binary in background...${NC}"
        "$SCRIPT_DIR/deploy-docker.sh" --local --mode standalone --port "$TEST_PORT" --detached &
        DEPLOY_PID=$!
        
        # Wait for deployment to complete
        sleep 10
    else
        echo -e "${YELLOW}Deploying Docker container...${NC}"
        "$SCRIPT_DIR/deploy-docker.sh" --mode standalone --port "$TEST_PORT" --detached
        
        if [ $? -ne 0 ]; then
            echo -e "${RED}✗ Failed to deploy service${NC}"
            exit 1
        fi
    fi
    
    echo -e "${GREEN}✓ Service deployed successfully${NC}"
    echo ""
fi

# Wait for service to be ready
echo -e "${YELLOW}=== Waiting for Service to be Ready ===${NC}"
for i in {1..30}; do
    if curl -s -f "${BASE_URL}/health" >/dev/null 2>&1; then
        echo -e "${GREEN}✓ Service is ready${NC}"
        break
    else
        echo -n "."
        sleep 2
    fi
    
    if [ $i -eq 30 ]; then
        echo -e "${RED}✗ Service failed to become ready${NC}"
        exit 1
    fi
done
echo ""

# Start tests
echo -e "${YELLOW}=== Running Test Suite ===${NC}"

# Test 1: Health Check
echo -e "${BLUE}--- Basic Health Tests ---${NC}"
if make_request "GET" "/health" "" "200"; then
    response=$(cat /tmp/test_response.json)
    status=$(extract_json "/tmp/test_response.json" ".status")
    if [ "$status" = "healthy" ]; then
        log_test "Health Check" "PASS" "Service reports healthy status"
    else
        log_test "Health Check" "FAIL" "Expected status 'healthy', got '$status'"
    fi
else
    log_test "Health Check" "FAIL" "Health endpoint not responding"
fi

# Test 2: System Info
if make_request "GET" "/info" "" "200"; then
    application=$(extract_json "/tmp/test_response.json" ".application")
    if [ "$application" = "besu-config-generator" ]; then
        log_test "System Info" "PASS" "Application info retrieved successfully"
    else
        log_test "System Info" "FAIL" "Unexpected application name: $application"
    fi
else
    log_test "System Info" "FAIL" "Info endpoint not responding"
fi

# Test 3: Genesis Generation
echo -e "${BLUE}--- Genesis Generation Tests ---${NC}"
genesis_data='{"chainId": 1337, "consensus": "qbft", "blockPeriod": 2}'
if make_request "POST" "/api/v1/genesis" "$genesis_data" "200"; then
    message=$(extract_json "/tmp/test_response.json" ".message")
    if [[ "$message" == *"successfully"* ]]; then
        log_test "Genesis Generation (QBFT)" "PASS" "Genesis created successfully"
    else
        log_test "Genesis Generation (QBFT)" "FAIL" "Unexpected response: $message"
    fi
else
    log_test "Genesis Generation (QBFT)" "FAIL" "Genesis generation failed"
fi

# Test different consensus mechanisms
ibft2_data='{"chainId": 1338, "consensus": "ibft2", "blockPeriod": 1}'
if make_request "POST" "/api/v1/genesis" "$ibft2_data" "200"; then
    log_test "Genesis Generation (IBFT2)" "PASS" "IBFT2 genesis created"
else
    log_test "Genesis Generation (IBFT2)" "FAIL" "IBFT2 genesis failed"
fi

clique_data='{"chainId": 1339, "consensus": "clique", "blockPeriod": 15}'
if make_request "POST" "/api/v1/genesis" "$clique_data" "200"; then
    log_test "Genesis Generation (Clique)" "PASS" "Clique genesis created"
else
    log_test "Genesis Generation (Clique)" "FAIL" "Clique genesis failed"
fi

# Test 4: Node Key Generation
echo -e "${BLUE}--- Node Key Generation Tests ---${NC}"
key_data='nodeType=validator&nodeName=test-validator'
if curl -s -X POST -d "$key_data" "${BASE_URL}/api/v1/node-keys" | grep -q "privateKey"; then
    log_test "Node Key Generation" "PASS" "Keys generated successfully"
else
    log_test "Node Key Generation" "FAIL" "Key generation failed"
fi

# Test 5: Bootnode Configuration
echo -e "${BLUE}--- Bootnode Configuration Tests ---${NC}"
bootnode_data='{"nodeName": "test-bootnode", "count": 2}'
if make_request "POST" "/api/v1/bootnode-config" "$bootnode_data" "200"; then
    bootnodes=$(extract_json "/tmp/test_response.json" ".bootnodes")
    if [ -n "$bootnodes" ] && [ "$bootnodes" != "null" ]; then
        log_test "Bootnode Configuration" "PASS" "2 bootnodes generated"
    else
        log_test "Bootnode Configuration" "FAIL" "No bootnodes generated"
    fi
else
    log_test "Bootnode Configuration" "FAIL" "Bootnode configuration failed"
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
    nodeConfigs=$(extract_json "/tmp/test_response.json" ".nodeConfigs")
    if [ -n "$nodeConfigs" ] && [ "$nodeConfigs" != "null" ]; then
        log_test "Validator Configuration" "PASS" "3 validators generated"
    else
        log_test "Validator Configuration" "FAIL" "No validators generated"
    fi
else
    log_test "Validator Configuration" "FAIL" "Validator configuration failed"
fi

# Test 7: Member Configuration
echo -e "${BLUE}--- Member Configuration Tests ---${NC}"
if [ -n "$BOOTNODE_ENODES" ]; then
    member_data="{\"nodeName\": \"test-member\", \"count\": 2, \"bootnodes\": [\"$BOOTNODE_ENODES\"]}"
else
    member_data='{"nodeName": "test-member", "count": 2, "bootnodes": []}'
fi

if make_request "POST" "/api/v1/member-config" "$member_data" "200"; then
    log_test "Member Configuration" "PASS" "2 members generated"
else
    log_test "Member Configuration" "FAIL" "Member configuration failed"
fi

# Test 8: RPC Configuration
echo -e "${BLUE}--- RPC Configuration Tests ---${NC}"
if [ -n "$BOOTNODE_ENODES" ]; then
    rpc_data="{\"nodeName\": \"test-rpc\", \"count\": 1, \"bootnodes\": [\"$BOOTNODE_ENODES\"]}"
else
    rpc_data='{"nodeName": "test-rpc", "count": 1, "bootnodes": []}'
fi

if make_request "POST" "/api/v1/rpc-config" "$rpc_data" "200"; then
    log_test "RPC Configuration" "PASS" "1 RPC node generated"
else
    log_test "RPC Configuration" "FAIL" "RPC configuration failed"
fi

# Test 9: Network Information
echo -e "${BLUE}--- Network Information Tests ---${NC}"
if make_request "GET" "/api/v1/network-info" "" "200"; then
    totalNodes=$(extract_json "/tmp/test_response.json" ".totalNodes")
    if [ -n "$totalNodes" ] && [ "$totalNodes" -gt "0" ]; then
        log_test "Network Information" "PASS" "Network has $totalNodes nodes"
    else
        log_test "Network Information" "FAIL" "No nodes in network or invalid response"
    fi
else
    log_test "Network Information" "FAIL" "Network info endpoint failed"
fi

# Test 10: Node Scaling
echo -e "${BLUE}--- Node Scaling Tests ---${NC}"
scale_data='{"nodeType": "validator", "count": 1}'
if make_request "POST" "/api/v1/scale-nodes" "$scale_data" "200"; then
    message=$(extract_json "/tmp/test_response.json" ".message")
    if [[ "$message" == *"Successfully scaled"* ]]; then
        log_test "Node Scaling" "PASS" "Scaled validators successfully"
    else
        log_test "Node Scaling" "FAIL" "Scaling message unexpected: $message"
    fi
else
    log_test "Node Scaling" "FAIL" "Node scaling failed"
fi

# Test 11: Error Handling
echo -e "${BLUE}--- Error Handling Tests ---${NC}"
invalid_data='{"invalid": "data"}'
if make_request "POST" "/api/v1/genesis" "$invalid_data" "500"; then
    log_test "Error Handling (Invalid Genesis)" "PASS" "Properly handled invalid genesis data"
elif make_request "POST" "/api/v1/genesis" "$invalid_data" "400"; then
    log_test "Error Handling (Invalid Genesis)" "PASS" "Properly handled invalid genesis data with 400"
else
    log_test "Error Handling (Invalid Genesis)" "FAIL" "Did not handle invalid data properly"
fi

# Test 12: Debug Endpoints (if in debug mode)
echo -e "${BLUE}--- Debug Endpoint Tests ---${NC}"
if make_request "GET" "/debug/config" "" "200"; then
    log_test "Debug Config Endpoint" "PASS" "Debug config accessible"
elif make_request "GET" "/debug/config" "" "404"; then
    log_test "Debug Config Endpoint" "PASS" "Debug disabled (404 expected in release mode)"
else
    log_test "Debug Config Endpoint" "FAIL" "Unexpected response from debug endpoint"
fi

# Test 13: Invalid Endpoints
echo -e "${BLUE}--- Invalid Endpoint Tests ---${NC}"
if make_request "GET" "/api/v1/nonexistent" "" "404"; then
    log_test "Invalid Endpoint Handling" "PASS" "404 for non-existent endpoint"
else
    log_test "Invalid Endpoint Handling" "FAIL" "Did not return 404 for invalid endpoint"
fi

# Test 14: Large Request Handling
echo -e "${BLUE}--- Large Request Tests ---${NC}"
large_alloc_data='{"chainId": 1340, "consensus": "qbft", "alloc": {}}'
for i in {1..100}; do
    large_alloc_data=$(echo "$large_alloc_data" | sed "s/}/,\"account$i\":\"1000000000000000000000\"}/")
done

if make_request "POST" "/api/v1/genesis" "$large_alloc_data" "200"; then
    log_test "Large Request Handling" "PASS" "Handled large genesis request"
else
    log_test "Large Request Handling" "FAIL" "Failed to handle large request"
fi

# Test 15: Concurrent Request Handling
echo -e "${BLUE}--- Concurrent Request Tests ---${NC}"
concurrent_success=0
for i in {1..5}; do
    genesis_concurrent='{"chainId": '$((1400 + i))', "consensus": "qbft", "blockPeriod": 2}'
    if make_request "POST" "/api/v1/genesis" "$genesis_concurrent" "200" >/dev/null 2>&1; then
        concurrent_success=$((concurrent_success + 1))
    fi &
done
wait

if [ $concurrent_success -ge 3 ]; then
    log_test "Concurrent Request Handling" "PASS" "$concurrent_success/5 concurrent requests succeeded"
else
    log_test "Concurrent Request Handling" "FAIL" "Only $concurrent_success/5 concurrent requests succeeded"
fi

# Cleanup
if [ "$CLEANUP_AFTER" = true ] && [ "$SKIP_DEPLOY" = false ]; then
    echo ""
    echo -e "${YELLOW}=== Cleaning Up ===${NC}"
    
    if [ "$USE_LOCAL" = true ] && [ -n "$DEPLOY_PID" ]; then
        echo -e "${YELLOW}Stopping local binary...${NC}"
        kill $DEPLOY_PID 2>/dev/null || true
        wait $DEPLOY_PID 2>/dev/null || true
    else
        echo -e "${YELLOW}Stopping Docker container...${NC}"
        docker stop "$CONTAINER_NAME" >/dev/null 2>&1 || true
        docker rm "$CONTAINER_NAME" >/dev/null 2>&1 || true
    fi
    
    echo -e "${GREEN}✓ Cleanup completed${NC}"
fi

# Clean up temporary files
rm -f /tmp/test_response.json

# Test Summary
echo ""
echo -e "${BLUE}=== Test Summary ===${NC}"
echo -e "${BLUE}Total Tests: ${NC}$TOTAL_TESTS"
echo -e "${GREEN}Passed: ${NC}$PASSED_TESTS"
echo -e "${RED}Failed: ${NC}$FAILED_TESTS"

if [ $FAILED_TESTS -eq 0 ]; then
    echo ""
    echo -e "${GREEN}🎉 All tests passed! The service is working correctly.${NC}"
    exit 0
else
    echo ""
    echo -e "${RED}❌ Some tests failed. Please check the logs above.${NC}"
    
    if [ "$TEST_MODE" = "docker" ]; then
        echo -e "${YELLOW}Check container logs: ${NC}docker logs $CONTAINER_NAME"
    fi
    
    exit 1
fi 