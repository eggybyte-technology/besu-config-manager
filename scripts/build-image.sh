#!/bin/bash

# Docker Image Build and Push Script for Besu Config Generator
# This script builds Docker images for multiple architectures and pushes to registry

set -e

# Color codes for output formatting
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_NAME="besu-config-generator"
REGISTRY=${REGISTRY:-"eggybyte"}  # Default registry, can be overridden
VERSION=${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Image tags
IMAGE_NAME="${REGISTRY}/${PROJECT_NAME}"
TAG_VERSION="${IMAGE_NAME}:${VERSION}"
TAG_LATEST="${IMAGE_NAME}:latest"

# Parse command line arguments
PUSH_IMAGE=${PUSH_IMAGE:-false}
BUILD_MULTIARCH=${BUILD_MULTIARCH:-false}
NO_CACHE=${NO_CACHE:-false}

while [[ $# -gt 0 ]]; do
    case $1 in
        --push)
            PUSH_IMAGE=true
            shift
            ;;
        --multi-arch)
            BUILD_MULTIARCH=true
            shift
            ;;
        --no-cache)
            NO_CACHE=true
            shift
            ;;
        --registry)
            REGISTRY="$2"
            IMAGE_NAME="${REGISTRY}/${PROJECT_NAME}"
            TAG_VERSION="${IMAGE_NAME}:${VERSION}"
            TAG_LATEST="${IMAGE_NAME}:latest"
            shift 2
            ;;
        --version)
            VERSION="$2"
            TAG_VERSION="${IMAGE_NAME}:${VERSION}"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --push              Push images to registry after building"
            echo "  --multi-arch        Build multi-architecture images (linux/amd64,linux/arm64)"
            echo "  --no-cache          Build without using Docker cache"
            echo "  --registry REGISTRY Set Docker registry (default: eggybyte)"
            echo "  --version VERSION   Set image version tag (default: git describe)"
            echo "  --help              Show this help message"
            echo ""
            echo "Environment Variables:"
            echo "  REGISTRY            Docker registry name (default: eggybyte)"
            echo "  VERSION             Image version (default: git describe)"
            echo "  PUSH_IMAGE          Push after build (default: false)"
            echo "  BUILD_MULTIARCH     Build multi-arch (default: false)"
            echo "  NO_CACHE            No cache build (default: false)"
            echo ""
            echo "Examples:"
            echo "  $0                                    # Build local image"
            echo "  $0 --push                           # Build and push to registry"
            echo "  $0 --multi-arch --push              # Build multi-arch and push"
            echo "  $0 --registry myregistry.io/myorg   # Use custom registry"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

echo -e "${BLUE}=== Docker Image Build Script ===${NC}"
echo -e "${BLUE}Project: ${NC}$PROJECT_NAME"
echo -e "${BLUE}Registry: ${NC}$REGISTRY"
echo -e "${BLUE}Version: ${NC}$VERSION"
echo -e "${BLUE}Build Time: ${NC}$BUILD_TIME"
echo -e "${BLUE}Project Root: ${NC}$PROJECT_ROOT"
echo -e "${BLUE}Image Tags: ${NC}$TAG_VERSION, $TAG_LATEST"
echo -e "${BLUE}Push to Registry: ${NC}$PUSH_IMAGE"
echo -e "${BLUE}Multi-Architecture: ${NC}$BUILD_MULTIARCH"
echo -e "${BLUE}No Cache: ${NC}$NO_CACHE"
echo ""

# Ensure we're in the project root directory
cd "$PROJECT_ROOT"

# Check if Docker is running
if ! docker info >/dev/null 2>&1; then
    echo -e "${RED}✗ Docker is not running or not accessible${NC}"
    exit 1
fi

# Build arguments
BUILD_ARGS="--build-arg VERSION=${VERSION} --build-arg BUILD_TIME=${BUILD_TIME}"

if [ "$NO_CACHE" = true ]; then
    BUILD_ARGS="$BUILD_ARGS --no-cache"
fi

# Function to build and optionally push single architecture image
build_single_arch() {
    echo -e "${YELLOW}Building single architecture Docker image...${NC}"
    
    # Build the image
    docker build $BUILD_ARGS \
        -t "$TAG_VERSION" \
        -t "$TAG_LATEST" \
        .
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Successfully built Docker image${NC}"
        
        # Show image details
        echo -e "${BLUE}Image details:${NC}"
        docker images | grep "$PROJECT_NAME" | head -2
        
        if [ "$PUSH_IMAGE" = true ]; then
            echo -e "${YELLOW}Pushing images to registry...${NC}"
            
            docker push "$TAG_VERSION"
            if [ $? -eq 0 ]; then
                echo -e "${GREEN}✓ Successfully pushed $TAG_VERSION${NC}"
            else
                echo -e "${RED}✗ Failed to push $TAG_VERSION${NC}"
                return 1
            fi
            
            docker push "$TAG_LATEST"
            if [ $? -eq 0 ]; then
                echo -e "${GREEN}✓ Successfully pushed $TAG_LATEST${NC}"
            else
                echo -e "${RED}✗ Failed to push $TAG_LATEST${NC}"
                return 1
            fi
        fi
    else
        echo -e "${RED}✗ Failed to build Docker image${NC}"
        return 1
    fi
}

# Function to build and optionally push multi-architecture image
build_multi_arch() {
    echo -e "${YELLOW}Building multi-architecture Docker image...${NC}"
    
    # Check if buildx is available
    if ! docker buildx version >/dev/null 2>&1; then
        echo -e "${RED}✗ Docker buildx is not available. Multi-arch builds require buildx.${NC}"
        return 1
    fi
    
    # Create a new builder instance if it doesn't exist
    BUILDER_NAME="besu-config-generator-builder"
    if ! docker buildx ls | grep -q "$BUILDER_NAME"; then
        echo -e "${YELLOW}Creating buildx builder instance...${NC}"
        docker buildx create --name "$BUILDER_NAME" --use
        docker buildx inspect --bootstrap
    else
        echo -e "${YELLOW}Using existing buildx builder instance...${NC}"
        docker buildx use "$BUILDER_NAME"
    fi
    
    # Build platforms
    PLATFORMS="linux/amd64,linux/arm64"
    
    # Prepare buildx command
    BUILDX_CMD="docker buildx build"
    BUILDX_CMD="$BUILDX_CMD --platform $PLATFORMS"
    BUILDX_CMD="$BUILDX_CMD $BUILD_ARGS"
    BUILDX_CMD="$BUILDX_CMD -t $TAG_VERSION"
    BUILDX_CMD="$BUILDX_CMD -t $TAG_LATEST"
    
    if [ "$PUSH_IMAGE" = true ]; then
        BUILDX_CMD="$BUILDX_CMD --push"
    else
        BUILDX_CMD="$BUILDX_CMD --load"
    fi
    
    BUILDX_CMD="$BUILDX_CMD ."
    
    echo -e "${BLUE}Executing: $BUILDX_CMD${NC}"
    eval $BUILDX_CMD
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Successfully built multi-architecture Docker images${NC}"
        
        if [ "$PUSH_IMAGE" = true ]; then
            echo -e "${GREEN}✓ Images pushed to registry for platforms: $PLATFORMS${NC}"
        fi
    else
        echo -e "${RED}✗ Failed to build multi-architecture Docker images${NC}"
        return 1
    fi
}

# Create .dockerignore if it doesn't exist
if [ ! -f .dockerignore ]; then
    echo -e "${YELLOW}Creating .dockerignore file...${NC}"
    cat > .dockerignore << 'EOF'
# Git
.git
.gitignore

# Documentation
*.md
docs/

# Development files
.env
.env.local
.env.*.local

# IDE
.vscode/
.idea/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db

# Logs
*.log
logs/

# Dependencies
vendor/

# Build artifacts
archives/
scripts/
*.tmp

# Test files
*_test.go
test/
testdata/

# CI/CD
.github/
.gitlab-ci.yml
Jenkinsfile

# Docker
docker-compose*.yml
EOF
fi

# Verify Dockerfile exists
if [ ! -f "Dockerfile" ]; then
    echo -e "${RED}✗ Dockerfile not found in project root${NC}"
    exit 1
fi

# Build based on configuration
if [ "$BUILD_MULTIARCH" = true ]; then
    build_multi_arch
else
    build_single_arch
fi

# Summary
echo ""
echo -e "${BLUE}=== Build Summary ===${NC}"
echo -e "${GREEN}✓ Docker image build completed successfully!${NC}"
echo ""
echo -e "${YELLOW}Built images:${NC}"
echo -e "  $TAG_VERSION"
echo -e "  $TAG_LATEST"
echo ""

if [ "$PUSH_IMAGE" = true ]; then
    echo -e "${YELLOW}Images available in registry:${NC}"
    echo -e "  $TAG_VERSION"
    echo -e "  $TAG_LATEST"
    echo ""
    echo -e "${YELLOW}Pull the image:${NC}"
    echo -e "  docker pull $TAG_VERSION"
else
    echo -e "${YELLOW}To run the image locally:${NC}"
    echo -e "  docker run -p 8080:8080 -e RUN_MODE=standalone $TAG_VERSION"
    echo ""
    echo -e "${YELLOW}To push to registry:${NC}"
    echo -e "  $0 --push"
fi 