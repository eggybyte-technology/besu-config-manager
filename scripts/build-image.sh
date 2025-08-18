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
PROJECT_NAME="besu-config-generator"
REGISTRY=${REGISTRY:-"eggybyte"}
VERSION=${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(git rev-parse HEAD 2>/dev/null || echo "unknown")
GIT_BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Image tags
IMAGE_NAME="${REGISTRY}/${PROJECT_NAME}"
TAG_VERSION="${IMAGE_NAME}:${VERSION}"
TAG_LATEST="${IMAGE_NAME}:latest"

# Parse command line arguments
PUSH_IMAGE=${PUSH_IMAGE:-false}
BUILD_MULTIARCH=${BUILD_MULTIARCH:-true}
NO_CACHE=${NO_CACHE:-false}
PLATFORMS=${PLATFORMS:-"linux/amd64,linux/arm64"}
BUILDER_NAME="besu-config-generator-builder"

while [[ $# -gt 0 ]]; do
    case $1 in
        --push)
            PUSH_IMAGE=true
            shift
            ;;
        --single-arch)
            BUILD_MULTIARCH=false
            PLATFORMS="linux/amd64"
            shift
            ;;
        --platforms)
            PLATFORMS="$2"
            shift 2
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
        --builder)
            BUILDER_NAME="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Docker image build script for Besu Config Generator"
            echo ""
            echo "Options:"
            echo "  --push                  Push images to registry after building"
            echo "  --single-arch           Build single architecture image (linux/amd64 only)"
            echo "  --platforms PLATFORMS   Comma-separated list of platforms (default: linux/amd64,linux/arm64)"
            echo "  --no-cache              Build without using Docker cache"
            echo "  --registry REGISTRY     Set Docker registry (default: eggybyte)"
            echo "  --version VERSION       Set image version tag (default: git describe)"
            echo "  --builder BUILDER       Set buildx builder name (default: besu-config-generator-builder)"
            echo "  --help                  Show this help message"
            echo ""
            echo "Environment Variables:"
            echo "  REGISTRY                Docker registry name (default: eggybyte)"
            echo "  VERSION                 Image version (default: git describe)"
            echo "  PUSH_IMAGE             Push after build (default: false)"
            echo "  BUILD_MULTIARCH        Build multi-arch (default: true)"
            echo "  NO_CACHE               No cache build (default: false)"
            echo "  PLATFORMS              Build platforms (default: linux/amd64,linux/arm64)"
            echo ""
            echo "Examples:"
            echo "  $0                                          # Build multi-arch images locally"
            echo "  $0 --push                                   # Build and push to registry"
            echo "  $0 --single-arch                           # Build single arch (amd64) only"
            echo "  $0 --platforms linux/amd64,linux/arm64     # Custom platforms"
            echo "  $0 --registry myregistry.io/myorg --push   # Use custom registry"
            echo "  $0 --no-cache --push                       # No cache build and push"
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
echo -e "${BLUE}Git Commit: ${NC}$GIT_COMMIT"
echo -e "${BLUE}Git Branch: ${NC}$GIT_BRANCH"
echo -e "${BLUE}Project Root: ${NC}$PROJECT_ROOT"
echo -e "${BLUE}Image Tags: ${NC}$TAG_VERSION, $TAG_LATEST"
echo -e "${BLUE}Platforms: ${NC}$PLATFORMS"
echo -e "${BLUE}Multi-Architecture: ${NC}$BUILD_MULTIARCH"
echo -e "${BLUE}Push to Registry: ${NC}$PUSH_IMAGE"
echo -e "${BLUE}No Cache: ${NC}$NO_CACHE"
echo ""

# Ensure we're in the project root directory
cd "$PROJECT_ROOT"

# Check if Docker is running
if ! docker info >/dev/null 2>&1; then
    echo -e "${RED}✗ Docker is not running or not accessible${NC}"
    echo -e "${YELLOW}Please start Docker and try again${NC}"
    exit 1
fi

# Build arguments with metadata
BUILD_ARGS="--build-arg VERSION=${VERSION}"
BUILD_ARGS="$BUILD_ARGS --build-arg BUILD_TIME=${BUILD_TIME}"
BUILD_ARGS="$BUILD_ARGS --build-arg GIT_COMMIT=${GIT_COMMIT}"
BUILD_ARGS="$BUILD_ARGS --build-arg GIT_BRANCH=${GIT_BRANCH}"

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
        docker images --format "table {{.Repository}}\t{{.Tag}}\t{{.Size}}\t{{.CreatedAt}}" | grep "$PROJECT_NAME" | head -3
        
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
        echo -e "${RED}✗ Docker buildx is not available${NC}"
        echo -e "${YELLOW}Multi-arch builds require Docker Buildx${NC}"
        echo -e "${YELLOW}Please install Docker Buildx or use --single-arch flag${NC}"
        return 1
    fi
    
    # Create or use existing builder instance
    if ! docker buildx ls | grep -q "$BUILDER_NAME"; then
        echo -e "${YELLOW}Creating buildx builder instance: $BUILDER_NAME${NC}"
        docker buildx create --name "$BUILDER_NAME" --use --bootstrap
        if [ $? -ne 0 ]; then
            echo -e "${RED}✗ Failed to create buildx builder${NC}"
            return 1
        fi
    else
        echo -e "${YELLOW}Using existing buildx builder instance: $BUILDER_NAME${NC}"
        docker buildx use "$BUILDER_NAME"
    fi
    
    # Ensure builder is running
    docker buildx inspect --bootstrap >/dev/null 2>&1
    
    # Prepare buildx command
    BUILDX_CMD="docker buildx build"
    BUILDX_CMD="$BUILDX_CMD --platform $PLATFORMS"
    BUILDX_CMD="$BUILDX_CMD $BUILD_ARGS"
    BUILDX_CMD="$BUILDX_CMD -t $TAG_VERSION"
    BUILDX_CMD="$BUILDX_CMD -t $TAG_LATEST"
    
    if [ "$PUSH_IMAGE" = true ]; then
        BUILDX_CMD="$BUILDX_CMD --push"
        echo -e "${YELLOW}Building and pushing multi-arch images...${NC}"
    else
        # For local builds, we need to specify output
        BUILDX_CMD="$BUILDX_CMD --load"
        echo -e "${YELLOW}Building multi-arch images locally...${NC}"
        echo -e "${BLUE}Note: Only one platform will be loaded locally (typically amd64)${NC}"
    fi
    
    BUILDX_CMD="$BUILDX_CMD ."
    
    echo -e "${BLUE}Executing: $BUILDX_CMD${NC}"
    eval $BUILDX_CMD
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Successfully built multi-architecture Docker images${NC}"
        
        if [ "$PUSH_IMAGE" = true ]; then
            echo -e "${GREEN}✓ Images pushed to registry for platforms: $PLATFORMS${NC}"
        else
            echo -e "${BLUE}✓ Multi-arch images built locally${NC}"
            # Show local images
            echo -e "${BLUE}Local images:${NC}"
            docker images --format "table {{.Repository}}\t{{.Tag}}\t{{.Size}}\t{{.CreatedAt}}" | grep "$PROJECT_NAME" | head -3
        fi
    else
        echo -e "${RED}✗ Failed to build multi-architecture Docker images${NC}"
        return 1
    fi
}

# Function to clean up buildx resources if needed
cleanup_buildx() {
    if [ "$BUILD_MULTIARCH" = true ] && docker buildx ls | grep -q "$BUILDER_NAME"; then
        echo -e "${YELLOW}Cleaning up buildx builder: $BUILDER_NAME${NC}"
        docker buildx rm "$BUILDER_NAME" >/dev/null 2>&1 || true
    fi
}

# Create .dockerignore if it doesn't exist
create_dockerignore() {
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
test-output/

# Output directories
output/
tmp/
data/

# CI/CD
.github/
.gitlab-ci.yml
Jenkinsfile

# Docker
docker-compose*.yml
EOF
    fi
}

# Verify Dockerfile exists
if [ ! -f "Dockerfile" ]; then
    echo -e "${RED}✗ Dockerfile not found in project root${NC}"
    echo -e "${YELLOW}Please ensure Dockerfile exists in: $PROJECT_ROOT${NC}"
    exit 1
fi

# Create dockerignore
create_dockerignore

# Set up trap for cleanup
trap cleanup_buildx EXIT

# Build based on configuration
if [ "$BUILD_MULTIARCH" = true ]; then
    build_multi_arch
    BUILD_SUCCESS=$?
else
    build_single_arch
    BUILD_SUCCESS=$?
fi

# Summary
echo ""
echo -e "${BLUE}=== Build Summary ===${NC}"

if [ $BUILD_SUCCESS -eq 0 ]; then
    echo -e "${GREEN}✓ Docker image build completed successfully!${NC}"
    echo ""
    echo -e "${YELLOW}Built images:${NC}"
    echo -e "  $TAG_VERSION"
    echo -e "  $TAG_LATEST"
    echo ""
    echo -e "${YELLOW}Platforms: ${NC}$PLATFORMS"
    
    if [ "$PUSH_IMAGE" = true ]; then
        echo ""
        echo -e "${YELLOW}Images available in registry:${NC}"
        echo -e "  $TAG_VERSION"
        echo -e "  $TAG_LATEST"
        echo ""
        echo -e "${YELLOW}Pull the image:${NC}"
        echo -e "  docker pull $TAG_VERSION"
        echo -e "  docker pull $TAG_LATEST"
    else
        echo ""
        echo -e "${YELLOW}To run the image locally:${NC}"
        echo -e "  docker run -p 8080:8080 -e RUN_MODE=standalone $TAG_VERSION"
        echo ""
        echo -e "${YELLOW}To push to registry later:${NC}"
        echo -e "  $0 --push"
    fi
    
    echo ""
    echo -e "${YELLOW}Docker deployment:${NC}"
    echo -e "  ./scripts/deploy-docker.sh --image $TAG_VERSION"
else
    echo -e "${RED}✗ Docker image build failed!${NC}"
    echo ""
    echo -e "${YELLOW}Troubleshooting:${NC}"
    echo -e "  1. Check Docker is running: docker info"
    echo -e "  2. Verify Dockerfile syntax: docker build --dry-run ."
    echo -e "  3. Try single-arch build: $0 --single-arch"
    echo -e "  4. Build without cache: $0 --no-cache"
    exit 1
fi 