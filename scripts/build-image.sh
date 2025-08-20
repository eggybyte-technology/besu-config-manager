#!/bin/bash

# Docker Image Build and Push Script for Besu Config Generator
# This script builds Docker images for multiple architectures (linux/amd64, linux/arm64) and pushes to registry

set -e

# Color codes for output formatting
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_NAME="besu-config-manager"
REGISTRY=${REGISTRY:-"eggybyte"}
VERSION=${VERSION:-"latest"}

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Image name
IMAGE_NAME="${REGISTRY}/${PROJECT_NAME}:${VERSION}"
LATEST_IMAGE_NAME="${REGISTRY}/${PROJECT_NAME}:latest"

# Parse command line arguments
PUSH=true
SINGLE_ARCH=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --push)
            PUSH=true
            shift
            ;;
        --single-arch)
            SINGLE_ARCH=true
            shift
            ;;
        --version)
            VERSION="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Docker image build script for Besu Config Generator"
            echo ""
            echo "Options:"
            echo "  --push                Push image to registry after building"
            echo "  --single-arch         Build for a single architecture (amd64)"
            echo "  --version VERSION     Set a custom version for the image"
            echo "  --help                Show this help message"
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

echo -e "${BLUE}=== Besu Config Generator Docker Image Build ===${NC}"
echo -e "${BLUE}Image: ${NC}$IMAGE_NAME"
echo -e "${BLUE}Push to registry: ${NC}$PUSH"
echo -e "${BLUE}Single Architecture: ${NC}$SINGLE_ARCH"
echo ""

cd "$PROJECT_ROOT"

# Use Docker Buildx for multi-architecture builds
if [ "$SINGLE_ARCH" = false ]; then
    echo -e "${YELLOW}Setting up Docker Buildx for multi-architecture build...${NC}"
    if ! docker buildx inspect besu-builder >/dev/null 2>&1; then
        docker buildx create --name besu-builder --use
    else
        docker buildx use besu-builder
    fi
    BUILD_CMD="docker buildx build --platform linux/amd64,linux/arm64 --no-cache"
else
    echo -e "${YELLOW}Using standard Docker build for single architecture...${NC}"
    BUILD_CMD="docker build --no-cache"
fi

# Add push flag if requested
if [ "$PUSH" = true ]; then
    BUILD_CMD+=" --push"
fi

# Build and tag the image
BUILD_CMD+=" -t $IMAGE_NAME -t $LATEST_IMAGE_NAME ."

echo -e "${BLUE}Executing build command:${NC}"
echo -e "$BUILD_CMD"
eval $BUILD_CMD

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Docker image built successfully!${NC}"
else
    echo -e "${RED}✗ Failed to build Docker image.${NC}"
    exit 1
fi

if [ "$PUSH" = true ]; then
    echo -e "${GREEN}✓ Image pushed to registry: $IMAGE_NAME${NC}"
fi

echo -e "${GREEN}🎉 Build process completed!${NC}" 