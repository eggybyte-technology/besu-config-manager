#!/bin/bash

# This script cleans up all resources created by the Besu Config Generator
# It stops and removes Docker containers, deletes generated configuration files, and cleans up build artifacts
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
CONTAINER_NAME="${PROJECT_NAME}-test"
DOCKER_VOLUME_DIR="local-output"
K8S_NAMESPACE="besu-system"

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Parse command line arguments
CLEAN_DOCKER=true
CLEAN_FILES=true
CLEAN_K8S=false
FORCE_CLEAN=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --docker)
            CLEAN_DOCKER=true
            shift
            ;;
        --files)
            CLEAN_FILES=true
            shift
            ;;
        --k8s)
            CLEAN_K8S=true
            shift
            ;;
        --all)
            CLEAN_DOCKER=true
            CLEAN_FILES=true
            CLEAN_K8S=true
            shift
            ;;
        --force)
            FORCE_CLEAN=true
            shift
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Cleanup script for Besu Config Generator"
            echo ""
            echo "Options:"
            echo "  --docker      Clean Docker containers and volumes (default: true)"
            echo "  --files       Clean generated files (default: true)"
            echo "  --k8s         Clean Kubernetes resources"
            echo "  --all         Clean all resources (Docker, files, k8s)"
            echo "  --force       Force cleanup without prompting"
            echo "  --help        Show this help message"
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

echo -e "${BLUE}=== Besu Config Generator Cleanup Script ===${NC}"

# Confirmation prompt
if [ "$FORCE_CLEAN" = false ]; then
    read -p "This will delete Docker containers, volumes, and generated files. Are you sure? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${YELLOW}Cleanup cancelled by user.${NC}"
        exit 0
    fi
fi

cd "$PROJECT_ROOT"

# Clean Docker resources
if [ "$CLEAN_DOCKER" = true ]; then
    echo -e "${YELLOW}--- Cleaning Docker Resources ---${NC}"

    # Stop and remove the specific test container
    if [ "$(docker ps -a -q -f name=^/${CONTAINER_NAME}$)" ]; then
        echo -e "${BLUE}Stopping and removing container: $CONTAINER_NAME${NC}"
        docker stop "$CONTAINER_NAME" >/dev/null 2>&1 || true
        docker rm "$CONTAINER_NAME" >/dev/null 2>&1 || true
        echo -e "${GREEN}✓ Container $CONTAINER_NAME removed.${NC}"
    else
        echo -e "${BLUE}Container $CONTAINER_NAME not found, skipping.${NC}"
    fi

    # Remove dangling images
    echo -e "${BLUE}Removing dangling Docker images...${NC}"
    docker image prune -f
    echo -e "${GREEN}✓ Dangling images removed.${NC}"
fi

# Clean generated files
if [ "$CLEAN_FILES" = true ]; then
    echo -e "${YELLOW}--- Cleaning Generated Files ---${NC}"

    # Remove local output directory
    if [ -d "$DOCKER_VOLUME_DIR" ]; then
        echo -e "${BLUE}Removing local output directory: $DOCKER_VOLUME_DIR/${NC}"
        rm -rf "$DOCKER_VOLUME_DIR"
        echo -e "${GREEN}✓ Directory $DOCKER_VOLUME_DIR removed.${NC}"
    else
        echo -e "${BLUE}Directory $DOCKER_VOLUME_DIR not found, skipping.${NC}"
    fi

    # Remove build artifacts
    echo -e "${BLUE}Removing build archives...${NC}"
    rm -rf archives/
    echo -e "${GREEN}✓ Archives removed.${NC}"
fi

# Clean Kubernetes resources
if [ "$CLEAN_K8S" = true ]; then
    echo -e "${YELLOW}--- Cleaning Kubernetes Resources ---${NC}"
    if kubectl get namespace "$K8S_NAMESPACE" >/dev/null 2>&1; then
        echo -e "${BLUE}Deleting Kubernetes namespace: $K8S_NAMESPACE${NC}"
        kubectl delete namespace "$K8S_NAMESPACE"
        echo -e "${GREEN}✓ Namespace $K8S_NAMESPACE deleted.${NC}"
    else
        echo -e "${BLUE}Namespace $K8S_NAMESPACE not found, skipping.${NC}"
    fi
fi

echo ""
echo -e "${GREEN}🎉 Cleanup completed successfully!${NC}" 