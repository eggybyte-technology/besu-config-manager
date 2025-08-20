#!/bin/bash

# Docker Deployment Script for Besu Config Generator Testing
# This script deploys the Besu Config Generator as a Docker container
# It supports both standalone and local development modes
#
set -e

# Color codes for output formatting
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_NAME="besu-config-generator"
REGISTRY=${REGISTRY:-"eggybyte"}
VERSION=${VERSION:-"latest"}
CONTAINER_NAME="${PROJECT_NAME}-test"
DEFAULT_PORT="8080"
DEFAULT_MODE="standalone"
DOCKER_VOLUME_DIR="local-output"

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Image name
IMAGE_NAME="${REGISTRY}/${PROJECT_NAME}:${VERSION}"

# Parse command line arguments
MODE=$DEFAULT_MODE
PORT=$DEFAULT_PORT
DETACHED=false
LOGS=false
CLEANUP=true # Always cleanup by default
LOCAL_BINARY_PATH="./archives/besu-config-generator-local"
OUTPUT_DIR="$PROJECT_ROOT/$DOCKER_VOLUME_DIR"
LOG_LEVEL="info"

while [[ $# -gt 0 ]]; do
    case $1 in
        --mode)
            MODE="$2"
            shift 2
            ;;
        --port)
            PORT="$2"
            shift 2
            ;;
        --detached)
            DETACHED=true
            shift
            ;;
        --logs)
            LOGS=true
            shift
            ;;
        --no-cleanup)
            CLEANUP=false
            shift
            ;;
        --image)
            IMAGE_NAME="$2"
            shift 2
            ;;
        --output-dir)
            OUTPUT_DIR="$2"
            shift 2
            ;;
        --log-level)
            LOG_LEVEL="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Docker deployment script for Besu Config Generator"
            echo ""
            echo "Options:"
            echo "  --mode MODE             Deployment mode ('standalone' or 'local')"
            echo "  --port PORT             Host port to map to container's 8080 port"
            echo "  --detached              Run container in detached mode"
            echo "  --logs                  Follow container logs after starting"
            echo "  --no-cleanup            Do not clean up existing container before deploying"
            echo "  --image IMAGE           Specify a custom Docker image to use"
            echo "  --output-dir DIR        Specify a custom output directory for volume mounts"
            echo "  --log-level LEVEL       Set the log level (debug, info, warn, error)"
            echo "  --help                  Show this help message"
            echo ""
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

echo -e "${BLUE}=== Besu Config Generator Docker Deployment ===${NC}"
echo -e "${BLUE}Mode: ${NC}$MODE"
echo -e "${BLUE}Port: ${NC}$PORT"
echo -e "${BLUE}Log Level: ${NC}$LOG_LEVEL"
echo -e "${BLUE}Image: ${NC}$IMAGE_NAME"

cd "$PROJECT_ROOT"

# Cleanup existing container if requested
if [ "$CLEANUP" = true ]; then
    echo -e "${YELLOW}Cleaning up existing container...${NC}"
    if [ "$(docker ps -a -q -f name=^/${CONTAINER_NAME}$)" ]; then
        docker stop "$CONTAINER_NAME" >/dev/null 2>&1 || true
        docker rm "$CONTAINER_NAME" >/dev/null 2>&1 || true
        echo -e "${GREEN}✓ Container '$CONTAINER_NAME' removed.${NC}"
    else
        echo -e "${BLUE}Container '$CONTAINER_NAME' not found, skipping cleanup.${NC}"
    fi
fi

# Function to deploy in standalone mode
deploy_standalone() {
    echo -e "${YELLOW}Deploying in standalone mode...${NC}"

    # Ensure output directory exists
    mkdir -p "$OUTPUT_DIR"
    echo -e "${BLUE}Output directory: ${NC}$OUTPUT_DIR"

    # Docker run command
    DOCKER_CMD="docker run"
    DOCKER_CMD+=" --name $CONTAINER_NAME"
    DOCKER_CMD+=" -p ${PORT}:8080"
    DOCKER_CMD+=" -v ${OUTPUT_DIR}:/app/output"
    DOCKER_CMD+=" -e RUN_MODE=standalone"
    DOCKER_CMD+=" -e OUTPUT_DIR=/app/output"
    DOCKER_CMD+=" -e GIN_MODE=release"
    DOCKER_CMD+=" -e LOG_LEVEL=${LOG_LEVEL}"

    if [ "$DETACHED" = true ]; then
        DOCKER_CMD+=" -d"
    fi

    DOCKER_CMD+=" $IMAGE_NAME"

    echo -e "${BLUE}Executing: ${NC}$DOCKER_CMD"
    eval $DOCKER_CMD

    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Container started successfully!${NC}"
        if [ "$LOGS" = true ]; then
            echo -e "${YELLOW}Following container logs... (Press Ctrl+C to stop)${NC}"
            docker logs -f "$CONTAINER_NAME"
        fi
    else
        echo -e "${RED}✗ Failed to start container.${NC}"
        exit 1
    fi
}

# Function to run local binary
run_local() {
    echo -e "${YELLOW}Running local binary...${NC}"
    if [ ! -f "$LOCAL_BINARY_PATH" ]; then
        echo -e "${RED}✗ Local binary not found at $LOCAL_BINARY_PATH${NC}"
        echo -e "${YELLOW}Please build it first using: ./scripts/build-binary.sh${NC}"
        exit 1
    fi

    # Set environment variables
    export RUN_MODE=standalone
    export OUTPUT_DIR="$OUTPUT_DIR"
    export PORT="$PORT"
    export GIN_MODE=debug
    export LOG_LEVEL=${LOG_LEVEL}

    echo -e "${BLUE}Starting local server...${NC}"
    "$LOCAL_BINARY_PATH"
}

# Main deployment logic
case $MODE in
    standalone)
        deploy_standalone
        ;;
    local)
        run_local
        ;;
    *)
        echo -e "${RED}Invalid mode: $MODE${NC}"
        echo "Supported modes are 'standalone' or 'local'"
        exit 1
        ;;
esac

echo -e "${GREEN}🎉 Deployment completed!${NC}" 