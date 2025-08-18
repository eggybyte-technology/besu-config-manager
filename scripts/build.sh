#!/bin/bash

# Build script for Besu Config Generator
# This script builds the Go application for multiple platforms and stores binaries in the archives folder

set -e

# Color codes for output formatting
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_NAME="besu-config-generator"
VERSION=${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GO_VERSION=$(go version | awk '{print $3}')

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ARCHIVES_DIR="$PROJECT_ROOT/archives"

echo -e "${BLUE}=== Besu Config Generator Build Script ===${NC}"
echo -e "${BLUE}Project: ${NC}$PROJECT_NAME"
echo -e "${BLUE}Version: ${NC}$VERSION"
echo -e "${BLUE}Build Time: ${NC}$BUILD_TIME"
echo -e "${BLUE}Go Version: ${NC}$GO_VERSION"
echo -e "${BLUE}Project Root: ${NC}$PROJECT_ROOT"
echo -e "${BLUE}Archives Directory: ${NC}$ARCHIVES_DIR"
echo ""

# Ensure we're in the project root directory
cd "$PROJECT_ROOT"

# Ensure archives directory exists
mkdir -p "$ARCHIVES_DIR"

# Clean previous builds
echo -e "${YELLOW}Cleaning previous builds...${NC}"
rm -rf "$ARCHIVES_DIR"/*

# Build flags
LDFLAGS="-w -s -X 'main.Version=$VERSION' -X 'main.BuildTime=$BUILD_TIME' -X 'main.GoVersion=$GO_VERSION'"

# Build function
build_binary() {
    local goos=$1
    local goarch=$2
    local ext=""
    
    if [ "$goos" = "windows" ]; then
        ext=".exe"
    fi
    
    local output_name="${PROJECT_NAME}-${goos}-${goarch}${ext}"
    local output_path="$ARCHIVES_DIR/$output_name"
    
    echo -e "${YELLOW}Building for ${goos}/${goarch}...${NC}"
    
    CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build \
        -a -installsuffix cgo \
        -ldflags "$LDFLAGS" \
        -o "$output_path" \
        .
    
    if [ $? -eq 0 ]; then
        # Get file size
        local size=$(du -h "$output_path" | cut -f1)
        echo -e "${GREEN}✓ Successfully built $output_name (${size})${NC}"
        
        # Create checksum
        if command -v sha256sum >/dev/null 2>&1; then
            sha256sum "$output_path" > "${output_path}.sha256"
        elif command -v shasum >/dev/null 2>&1; then
            shasum -a 256 "$output_path" > "${output_path}.sha256"
        fi
    else
        echo -e "${RED}✗ Failed to build for ${goos}/${goarch}${NC}"
        return 1
    fi
}

# Download dependencies
echo -e "${YELLOW}Downloading dependencies...${NC}"
go mod download
go mod tidy

# Run tests
echo -e "${YELLOW}Running tests...${NC}"
go test ./... -v

# Build for different platforms
echo -e "${YELLOW}Building binaries for multiple platforms...${NC}"

# Linux builds
build_binary "linux" "amd64"
build_binary "linux" "arm64"

# macOS builds  
build_binary "darwin" "amd64"
build_binary "darwin" "arm64"

# Windows builds
build_binary "windows" "amd64"

# Create a local development binary (current platform)
echo -e "${YELLOW}Creating local development binary...${NC}"
local_binary="$ARCHIVES_DIR/${PROJECT_NAME}-local$(if [[ "$OSTYPE" == "msys" || "$OSTYPE" == "cygwin" ]]; then echo ".exe"; fi)"
go build -ldflags "$LDFLAGS" -o "$local_binary" .

if [ $? -eq 0 ]; then
    # Make it executable
    chmod +x "$local_binary"
    echo -e "${GREEN}✓ Local development binary created: $local_binary${NC}"
else
    echo -e "${RED}✗ Failed to create local development binary${NC}"
    exit 1
fi

# Create build info file
echo -e "${YELLOW}Creating build info file...${NC}"
cat > "$ARCHIVES_DIR/build-info.json" << EOF
{
  "project": "$PROJECT_NAME",
  "version": "$VERSION",
  "buildTime": "$BUILD_TIME",
  "goVersion": "$GO_VERSION",
  "commit": "$(git rev-parse HEAD 2>/dev/null || echo "unknown")",
  "branch": "$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")",
  "buildHost": "$(hostname)",
  "buildUser": "$(whoami)"
}
EOF

# List all built files
echo -e "${BLUE}=== Build Summary ===${NC}"
echo -e "${GREEN}Built binaries:${NC}"
ls -la "$ARCHIVES_DIR"

echo ""
echo -e "${GREEN}✓ Build completed successfully!${NC}"
echo -e "${BLUE}Binaries are available in: $ARCHIVES_DIR${NC}"
echo ""
echo -e "${YELLOW}To run the local binary:${NC}"
echo -e "  $local_binary --help"
echo ""
echo -e "${YELLOW}For standalone mode (filesystem storage):${NC}"
echo -e "  export RUN_MODE=standalone"
echo -e "  export OUTPUT_DIR=./output"
echo -e "  $local_binary"
echo ""
echo -e "${YELLOW}For kubernetes mode:${NC}"
echo -e "  export RUN_MODE=kubernetes"
echo -e "  $local_binary --namespace=your-namespace" 