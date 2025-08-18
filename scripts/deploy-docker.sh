#!/bin/bash

# Docker Deployment Script for Besu Config Generator Testing
# This script deploys the service to Docker for local testing and development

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
REGISTRY=${REGISTRY:-"eggybyte"}
VERSION=${VERSION:-"latest"}
IMAGE_NAME="${REGISTRY}/${PROJECT_NAME}:${VERSION}"

# Default configuration
RUN_MODE=${RUN_MODE:-"standalone"}
OUTPUT_DIR=${OUTPUT_DIR:-"./output"}
PORT=${PORT:-"8080"}
GIN_MODE=${GIN_MODE:-"debug"}

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Parse command line arguments
DETACHED=false
BUILD_FIRST=false
USE_LOCAL_BINARY=false
REMOVE_EXISTING=true
SHOW_LOGS=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --detached|-d)
            DETACHED=true
            shift
            ;;
        --build)
            BUILD_FIRST=true
            shift
            ;;
        --local)
            USE_LOCAL_BINARY=true
            shift
            ;;
        --keep-existing)
            REMOVE_EXISTING=false
            shift
            ;;
        --logs)
            SHOW_LOGS=true
            shift
            ;;
        --mode)
            RUN_MODE="$2"
            shift 2
            ;;
        --port)
            PORT="$2"
            shift 2
            ;;
        --output-dir)
            OUTPUT_DIR="$2"
            shift 2
            ;;
        --image)
            IMAGE_NAME="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --detached, -d          Run container in detached mode"
            echo "  --build                 Build image before deploying"
            echo "  --local                 Use local binary instead of Docker image"
            echo "  --keep-existing         Don't remove existing container"
            echo "  --logs                  Show container logs after deployment"
            echo "  --mode MODE             Set run mode (standalone|kubernetes) [default: standalone]"
            echo "  --port PORT             Set HTTP port [default: 8080]"
            echo "  --output-dir DIR        Set output directory [default: ./output]"
            echo "  --image IMAGE           Use custom Docker image [default: eggybyte/besu-config-generator:latest]"
            echo "  --help                  Show this help message"
            echo ""
            echo "Environment Variables:"
            echo "  RUN_MODE                Application run mode (default: standalone)"
            echo "  OUTPUT_DIR              Output directory (default: ./output)"
            echo "  PORT                    HTTP port (default: 8080)"
            echo "  GIN_MODE                Gin framework mode (default: debug)"
            echo "  REGISTRY                Docker registry (default: eggybyte)"
            echo "  VERSION                 Image version (default: latest)"
            echo ""
            echo "Examples:"
            echo "  $0                                  # Deploy in standalone mode"
            echo "  $0 --detached --logs              # Deploy detached and show logs"
            echo "  $0 --build --mode kubernetes      # Build and deploy in kubernetes simulation mode"
            echo "  $0 --local                        # Use local binary instead of Docker"
            echo "  $0 --port 9090 --output-dir /tmp  # Custom port and output directory"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

echo -e "${BLUE}=== Docker Deployment Script ===${NC}"
echo -e "${BLUE}Project: ${NC}$PROJECT_NAME"
echo -e "${BLUE}Container Name: ${NC}$CONTAINER_NAME"
echo -e "${BLUE}Image: ${NC}$IMAGE_NAME"
echo -e "${BLUE}Run Mode: ${NC}$RUN_MODE"
echo -e "${BLUE}Port: ${NC}$PORT"
echo -e "${BLUE}Output Directory: ${NC}$OUTPUT_DIR"
echo -e "${BLUE}Detached: ${NC}$DETACHED"
echo -e "${BLUE}Use Local Binary: ${NC}$USE_LOCAL_BINARY"
echo ""

# Ensure we're in the project root directory
cd "$PROJECT_ROOT"

# Function to cleanup existing container
cleanup_existing() {
    if [ "$REMOVE_EXISTING" = true ]; then
        if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
            echo -e "${YELLOW}Removing existing container: $CONTAINER_NAME${NC}"
            docker stop "$CONTAINER_NAME" >/dev/null 2>&1 || true
            docker rm "$CONTAINER_NAME" >/dev/null 2>&1 || true
        fi
    fi
}

# Function to deploy using local binary
deploy_local() {
    echo -e "${YELLOW}Deploying using local binary...${NC}"
    
    # Find local binary
    LOCAL_BINARY="$PROJECT_ROOT/archives/${PROJECT_NAME}-local"
    if [[ "$OSTYPE" == "msys" || "$OSTYPE" == "cygwin" ]]; then
        LOCAL_BINARY="${LOCAL_BINARY}.exe"
    fi
    
    if [ ! -f "$LOCAL_BINARY" ]; then
        echo -e "${RED}✗ Local binary not found at: $LOCAL_BINARY${NC}"
        echo -e "${YELLOW}Run the build script first: ./scripts/build.sh${NC}"
        exit 1
    fi
    
    # Ensure output directory exists
    mkdir -p "$OUTPUT_DIR"
    
    # Set environment variables and run
    export RUN_MODE="$RUN_MODE"
    export OUTPUT_DIR="$(cd "$OUTPUT_DIR" && pwd)"  # Convert to absolute path
    export GIN_MODE="$GIN_MODE"
    
    echo -e "${GREEN}Starting local binary with configuration:${NC}"
    echo -e "${BLUE}  RUN_MODE: ${NC}$RUN_MODE"
    echo -e "${BLUE}  OUTPUT_DIR: ${NC}$OUTPUT_DIR"
    echo -e "${BLUE}  GIN_MODE: ${NC}$GIN_MODE"
    echo -e "${BLUE}  PORT: ${NC}$PORT"
    echo ""
    
    "$LOCAL_BINARY" --port="$PORT"
}

# Function to deploy using Docker
deploy_docker() {
    echo -e "${YELLOW}Deploying using Docker...${NC}"
    
    # Build image if requested
    if [ "$BUILD_FIRST" = true ]; then
        echo -e "${YELLOW}Building Docker image first...${NC}"
        "$SCRIPT_DIR/build-image.sh"
        if [ $? -ne 0 ]; then
            echo -e "${RED}✗ Failed to build Docker image${NC}"
            exit 1
        fi
    fi
    
    # Check if image exists
    if ! docker image inspect "$IMAGE_NAME" >/dev/null 2>&1; then
        echo -e "${RED}✗ Docker image not found: $IMAGE_NAME${NC}"
        echo -e "${YELLOW}Build the image first with: ./scripts/build-image.sh${NC}"
        echo -e "${YELLOW}Or use --build flag to build automatically${NC}"
        exit 1
    fi
    
    # Cleanup existing container
    cleanup_existing
    
    # Create output directory
    OUTPUT_DIR_ABSOLUTE="$(cd "$(dirname "$OUTPUT_DIR")" && pwd)/$(basename "$OUTPUT_DIR")"
    mkdir -p "$OUTPUT_DIR_ABSOLUTE"
    
    # Prepare Docker run command
    DOCKER_CMD="docker run"
    
    # Container name
    DOCKER_CMD="$DOCKER_CMD --name $CONTAINER_NAME"
    
    # Port mapping
    DOCKER_CMD="$DOCKER_CMD -p ${PORT}:8080"
    
    # Environment variables
    DOCKER_CMD="$DOCKER_CMD -e RUN_MODE=$RUN_MODE"
    DOCKER_CMD="$DOCKER_CMD -e GIN_MODE=$GIN_MODE"
    DOCKER_CMD="$DOCKER_CMD -e OUTPUT_DIR=/app/output"
    
    # Volume mounts for standalone mode
    if [ "$RUN_MODE" = "standalone" ]; then
        DOCKER_CMD="$DOCKER_CMD -v ${OUTPUT_DIR_ABSOLUTE}:/app/output"
    fi
    
    # Run mode
    if [ "$DETACHED" = true ]; then
        DOCKER_CMD="$DOCKER_CMD -d"
    else
        DOCKER_CMD="$DOCKER_CMD -it --rm"
    fi
    
    # Image
    DOCKER_CMD="$DOCKER_CMD $IMAGE_NAME"
    
    echo -e "${BLUE}Executing: $DOCKER_CMD${NC}"
    echo ""
    
    # Run the container
    eval $DOCKER_CMD
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Container started successfully${NC}"
        
        if [ "$DETACHED" = true ]; then
            echo -e "${BLUE}Container is running in detached mode${NC}"
            echo -e "${YELLOW}View logs: ${NC}docker logs -f $CONTAINER_NAME"
            echo -e "${YELLOW}Stop container: ${NC}docker stop $CONTAINER_NAME"
            
            # Wait a moment for container to start
            sleep 2
            
            # Check if container is still running
            if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
                echo -e "${GREEN}✓ Container is running successfully${NC}"
            else
                echo -e "${RED}✗ Container failed to start${NC}"
                echo -e "${YELLOW}Check logs: ${NC}docker logs $CONTAINER_NAME"
                return 1
            fi
        fi
    else
        echo -e "${RED}✗ Failed to start container${NC}"
        return 1
    fi
}

# Function to show service information
show_service_info() {
    echo ""
    echo -e "${BLUE}=== Service Information ===${NC}"
    echo -e "${GREEN}Service URL: ${NC}http://localhost:$PORT"
    echo -e "${GREEN}Health Check: ${NC}http://localhost:$PORT/health"
    echo -e "${GREEN}API Base: ${NC}http://localhost:$PORT/api/v1"
    echo ""
    echo -e "${YELLOW}Available API Endpoints:${NC}"
    echo -e "  POST /api/v1/genesis              - Generate genesis configuration"
    echo -e "  POST /api/v1/node-keys            - Generate node keys"
    echo -e "  POST /api/v1/bootnode-config      - Generate bootnode configuration"
    echo -e "  POST /api/v1/validator-config     - Generate validator configuration"
    echo -e "  POST /api/v1/member-config        - Generate member configuration"
    echo -e "  POST /api/v1/rpc-config           - Generate RPC configuration"
    echo -e "  GET  /api/v1/network-info         - Get network information"
    echo -e "  POST /api/v1/scale-nodes          - Scale nodes"
    echo ""
    echo -e "${YELLOW}Example requests:${NC}"
    echo -e "  # Health check"
    echo -e "  curl http://localhost:$PORT/health"
    echo ""
    echo -e "  # Generate genesis"
    echo -e "  curl -X POST http://localhost:$PORT/api/v1/genesis \\"
    echo -e "    -H 'Content-Type: application/json' \\"
    echo -e "    -d '{\"chainId\": 1337, \"consensus\": \"qbft\", \"blockPeriod\": 2}'"
    echo ""
    
    if [ "$RUN_MODE" = "standalone" ]; then
        echo -e "${YELLOW}Output files will be saved to: ${NC}$OUTPUT_DIR"
    else
        echo -e "${YELLOW}Kubernetes simulation mode: Configurations will be mocked${NC}"
    fi
}

# Check if Docker is running (only if not using local binary)
if [ "$USE_LOCAL_BINARY" = false ]; then
    if ! docker info >/dev/null 2>&1; then
        echo -e "${RED}✗ Docker is not running or not accessible${NC}"
        exit 1
    fi
fi

# Deploy based on configuration
if [ "$USE_LOCAL_BINARY" = true ]; then
    deploy_local
else
    deploy_docker
    
    # Show logs if requested and running detached
    if [ "$DETACHED" = true ] && [ "$SHOW_LOGS" = true ]; then
        echo ""
        echo -e "${YELLOW}Container logs:${NC}"
        docker logs -f "$CONTAINER_NAME" &
        LOGS_PID=$!
        
        # Set up trap to kill logs when script exits
        trap "kill $LOGS_PID 2>/dev/null || true" EXIT
        
        # Wait a moment then show service info
        sleep 3
        show_service_info
        
        # Keep showing logs
        wait $LOGS_PID
    elif [ "$DETACHED" = true ]; then
        show_service_info
    fi
fi

# Show service info if not using detached mode with logs
if [ "$DETACHED" = false ] || ([ "$DETACHED" = true ] && [ "$SHOW_LOGS" = false ]); then
    show_service_info
fi 