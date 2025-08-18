#!/bin/bash

# Cleanup Script for Besu Config Generator
# This script removes built artifacts, Docker containers, and cleans up the development environment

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

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Parse command line arguments
CLEAN_ARCHIVES=true
CLEAN_OUTPUT=true
CLEAN_DOCKER=true
CLEAN_IMAGES=false
CLEAN_CACHE=false
CLEAN_ALL=false
FORCE=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --archives-only)
            CLEAN_ARCHIVES=true
            CLEAN_OUTPUT=false
            CLEAN_DOCKER=false
            CLEAN_IMAGES=false
            CLEAN_CACHE=false
            shift
            ;;
        --output-only)
            CLEAN_ARCHIVES=false
            CLEAN_OUTPUT=true
            CLEAN_DOCKER=false
            CLEAN_IMAGES=false
            CLEAN_CACHE=false
            shift
            ;;
        --docker-only)
            CLEAN_ARCHIVES=false
            CLEAN_OUTPUT=false
            CLEAN_DOCKER=true
            CLEAN_IMAGES=false
            CLEAN_CACHE=false
            shift
            ;;
        --images)
            CLEAN_IMAGES=true
            shift
            ;;
        --cache)
            CLEAN_CACHE=true
            shift
            ;;
        --all)
            CLEAN_ALL=true
            CLEAN_ARCHIVES=true
            CLEAN_OUTPUT=true
            CLEAN_DOCKER=true
            CLEAN_IMAGES=true
            CLEAN_CACHE=true
            shift
            ;;
        --force)
            FORCE=true
            shift
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --archives-only      Clean only built archives"
            echo "  --output-only        Clean only output files"
            echo "  --docker-only        Clean only Docker containers"
            echo "  --images             Also remove Docker images"
            echo "  --cache              Clean Go build cache and modules"
            echo "  --all                Clean everything (archives, output, Docker, images, cache)"
            echo "  --force              Don't ask for confirmation"
            echo "  --help               Show this help message"
            echo ""
            echo "Default behavior:"
            echo "  - Cleans archives, output files, and Docker containers"
            echo "  - Preserves Docker images and Go cache"
            echo ""
            echo "Examples:"
            echo "  $0                   # Clean archives, output, and containers"
            echo "  $0 --all             # Clean everything"
            echo "  $0 --images          # Also remove Docker images"
            echo "  $0 --archives-only   # Only remove built binaries"
            echo "  $0 --force --all     # Clean everything without confirmation"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

echo -e "${BLUE}=== Cleanup Script for Besu Config Generator ===${NC}"
echo -e "${BLUE}Project Root: ${NC}$PROJECT_ROOT"
echo ""
echo -e "${YELLOW}Cleanup plan:${NC}"

# Show what will be cleaned
if [ "$CLEAN_ARCHIVES" = true ]; then
    echo -e "  ${GREEN}✓${NC} Built archives and binaries"
fi

if [ "$CLEAN_OUTPUT" = true ]; then
    echo -e "  ${GREEN}✓${NC} Output files and configurations"
fi

if [ "$CLEAN_DOCKER" = true ]; then
    echo -e "  ${GREEN}✓${NC} Docker containers"
fi

if [ "$CLEAN_IMAGES" = true ]; then
    echo -e "  ${GREEN}✓${NC} Docker images"
fi

if [ "$CLEAN_CACHE" = true ]; then
    echo -e "  ${GREEN}✓${NC} Go build cache and modules"
fi

echo ""

# Confirmation prompt
if [ "$FORCE" = false ]; then
    echo -e "${YELLOW}Are you sure you want to proceed? [y/N]${NC}"
    read -r response
    if [[ ! "$response" =~ ^[Yy]$ ]]; then
        echo -e "${BLUE}Cleanup cancelled.${NC}"
        exit 0
    fi
fi

echo -e "${YELLOW}Starting cleanup...${NC}"
echo ""

# Ensure we're in the project root directory
cd "$PROJECT_ROOT"

# Function to clean archives
clean_archives() {
    echo -e "${YELLOW}Cleaning built archives...${NC}"
    
    if [ -d "archives" ]; then
        rm -rf archives/*
        echo -e "${GREEN}✓ Removed all files from archives/directory${NC}"
    else
        echo -e "${BLUE}  No archives directory found${NC}"
    fi
}

# Function to clean output files
clean_output() {
    echo -e "${YELLOW}Cleaning output files...${NC}"
    
    # Common output directories
    OUTPUT_DIRS=("output" "tmp" ".tmp" "data")
    
    for dir in "${OUTPUT_DIRS[@]}"; do
        if [ -d "$dir" ]; then
            rm -rf "$dir"
            echo -e "${GREEN}✓ Removed $dir/ directory${NC}"
        fi
    done
    
    # Clean any *.json, *.toml config files in root
    if ls *.json >/dev/null 2>&1; then
        rm -f *.json
        echo -e "${GREEN}✓ Removed JSON files from root directory${NC}"
    fi
    
    if ls *.toml >/dev/null 2>&1; then
        rm -f *.toml
        echo -e "${GREEN}✓ Removed TOML files from root directory${NC}"
    fi
    
    # Clean any temporary files
    find . -name "*.tmp" -type f -delete 2>/dev/null || true
    find . -name ".DS_Store" -type f -delete 2>/dev/null || true
    
    echo -e "${GREEN}✓ Cleaned temporary and output files${NC}"
}

# Function to clean Docker containers
clean_docker() {
    echo -e "${YELLOW}Cleaning Docker containers...${NC}"
    
    # Check if Docker is available
    if ! command -v docker >/dev/null 2>&1; then
        echo -e "${BLUE}  Docker not available, skipping container cleanup${NC}"
        return
    fi
    
    if ! docker info >/dev/null 2>&1; then
        echo -e "${BLUE}  Docker not running, skipping container cleanup${NC}"
        return
    fi
    
    # Stop and remove project containers
    if docker ps -a --format '{{.Names}}' | grep -q "$PROJECT_NAME"; then
        echo -e "${YELLOW}  Stopping and removing project containers...${NC}"
        docker ps -a --format '{{.Names}}' | grep "$PROJECT_NAME" | xargs -r docker stop >/dev/null 2>&1 || true
        docker ps -a --format '{{.Names}}' | grep "$PROJECT_NAME" | xargs -r docker rm >/dev/null 2>&1 || true
        echo -e "${GREEN}✓ Removed project containers${NC}"
    else
        echo -e "${BLUE}  No project containers found${NC}"
    fi
    
    # Clean up any dangling containers
    DANGLING_CONTAINERS=$(docker ps -a -q -f status=exited 2>/dev/null || true)
    if [ -n "$DANGLING_CONTAINERS" ]; then
        echo -e "${YELLOW}  Removing exited containers...${NC}"
        echo "$DANGLING_CONTAINERS" | xargs -r docker rm >/dev/null 2>&1 || true
        echo -e "${GREEN}✓ Removed exited containers${NC}"
    fi
}

# Function to clean Docker images
clean_images() {
    echo -e "${YELLOW}Cleaning Docker images...${NC}"
    
    # Check if Docker is available
    if ! command -v docker >/dev/null 2>&1; then
        echo -e "${BLUE}  Docker not available, skipping image cleanup${NC}"
        return
    fi
    
    if ! docker info >/dev/null 2>&1; then
        echo -e "${BLUE}  Docker not running, skipping image cleanup${NC}"
        return
    fi
    
    # Remove project images
    PROJECT_IMAGES=$(docker images --format "{{.Repository}}:{{.Tag}}" | grep "$PROJECT_NAME" 2>/dev/null || true)
    if [ -n "$PROJECT_IMAGES" ]; then
        echo -e "${YELLOW}  Removing project images...${NC}"
        echo "$PROJECT_IMAGES" | xargs -r docker rmi -f >/dev/null 2>&1 || true
        echo -e "${GREEN}✓ Removed project images${NC}"
    else
        echo -e "${BLUE}  No project images found${NC}"
    fi
    
    # Clean up dangling images
    DANGLING_IMAGES=$(docker images -q -f dangling=true 2>/dev/null || true)
    if [ -n "$DANGLING_IMAGES" ]; then
        echo -e "${YELLOW}  Removing dangling images...${NC}"
        echo "$DANGLING_IMAGES" | xargs -r docker rmi >/dev/null 2>&1 || true
        echo -e "${GREEN}✓ Removed dangling images${NC}"
    fi
    
    # Remove buildx cache if requested and in all mode
    if [ "$CLEAN_ALL" = true ]; then
        echo -e "${YELLOW}  Cleaning buildx cache...${NC}"
        docker buildx prune -f >/dev/null 2>&1 || true
        echo -e "${GREEN}✓ Cleaned buildx cache${NC}"
    fi
}

# Function to clean Go cache and modules
clean_cache() {
    echo -e "${YELLOW}Cleaning Go cache and modules...${NC}"
    
    # Check if Go is available
    if ! command -v go >/dev/null 2>&1; then
        echo -e "${BLUE}  Go not available, skipping cache cleanup${NC}"
        return
    fi
    
    # Clean Go build cache
    go clean -cache
    echo -e "${GREEN}✓ Cleaned Go build cache${NC}"
    
    # Clean Go module cache
    go clean -modcache
    echo -e "${GREEN}✓ Cleaned Go module cache${NC}"
    
    # Clean test cache
    go clean -testcache
    echo -e "${GREEN}✓ Cleaned Go test cache${NC}"
    
    # Remove vendor directory if it exists
    if [ -d "vendor" ]; then
        rm -rf vendor
        echo -e "${GREEN}✓ Removed vendor/ directory${NC}"
    fi
}

# Execute cleanup functions based on configuration
if [ "$CLEAN_ARCHIVES" = true ]; then
    clean_archives
    echo ""
fi

if [ "$CLEAN_OUTPUT" = true ]; then
    clean_output
    echo ""
fi

if [ "$CLEAN_DOCKER" = true ]; then
    clean_docker
    echo ""
fi

if [ "$CLEAN_IMAGES" = true ]; then
    clean_images
    echo ""
fi

if [ "$CLEAN_CACHE" = true ]; then
    clean_cache
    echo ""
fi

# Final summary
echo -e "${BLUE}=== Cleanup Summary ===${NC}"
echo -e "${GREEN}✓ Cleanup completed successfully!${NC}"

if [ "$CLEAN_ALL" = true ]; then
    echo -e "${YELLOW}All artifacts have been removed.${NC}"
    echo -e "${YELLOW}To rebuild everything:${NC}"
    echo -e "  1. Run: ./scripts/build.sh"
    echo -e "  2. Run: ./scripts/build-image.sh"
    echo -e "  3. Deploy: ./scripts/deploy-docker.sh"
else
    echo -e "${YELLOW}Partial cleanup completed.${NC}"
    echo -e "${YELLOW}Use --all flag for complete cleanup.${NC}"
fi

echo ""
echo -e "${BLUE}Project is now clean and ready for fresh development.${NC}" 