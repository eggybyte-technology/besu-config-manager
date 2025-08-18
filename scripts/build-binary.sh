#!/bin/bash

# Build script for Besu Config Generator - Binary Builds Only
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
GIT_COMMIT=$(git rev-parse HEAD 2>/dev/null || echo "unknown")
GIT_BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")

# Get the script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ARCHIVES_DIR="$PROJECT_ROOT/archives"

# Parse command line arguments
PLATFORMS=""
SKIP_TESTS=false
CLEAN_FIRST=true

while [[ $# -gt 0 ]]; do
    case $1 in
        --platforms)
            PLATFORMS="$2"
            shift 2
            ;;
        --skip-tests)
            SKIP_TESTS=true
            shift
            ;;
        --no-clean)
            CLEAN_FIRST=false
            shift
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Binary build script for Besu Config Generator"
            echo ""
            echo "Options:"
            echo "  --platforms PLATFORMS    Comma-separated list of platforms (e.g., linux/amd64,darwin/arm64)"
            echo "  --skip-tests            Skip running tests before build"
            echo "  --no-clean              Don't clean archives directory first"
            echo "  --help                  Show this help message"
            echo ""
            echo "Environment Variables:"
            echo "  VERSION                 Build version (default: git describe)"
            echo "  CGO_ENABLED            Enable/disable CGO (default: 0)"
            echo ""
            echo "Default platforms: linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

echo -e "${BLUE}=== Besu Config Generator Binary Build Script ===${NC}"
echo -e "${BLUE}Project: ${NC}$PROJECT_NAME"
echo -e "${BLUE}Version: ${NC}$VERSION"
echo -e "${BLUE}Build Time: ${NC}$BUILD_TIME"
echo -e "${BLUE}Go Version: ${NC}$GO_VERSION"
echo -e "${BLUE}Git Commit: ${NC}$GIT_COMMIT"
echo -e "${BLUE}Git Branch: ${NC}$GIT_BRANCH"
echo -e "${BLUE}Project Root: ${NC}$PROJECT_ROOT"
echo -e "${BLUE}Archives Directory: ${NC}$ARCHIVES_DIR"
echo ""

# Ensure we're in the project root directory
cd "$PROJECT_ROOT"

# Check Go installation
if ! command -v go >/dev/null 2>&1; then
    echo -e "${RED}✗ Go is not installed or not in PATH${NC}"
    exit 1
fi

# Ensure archives directory exists
mkdir -p "$ARCHIVES_DIR"

# Clean previous builds if requested
if [ "$CLEAN_FIRST" = true ]; then
    echo -e "${YELLOW}Cleaning previous builds...${NC}"
    rm -rf "$ARCHIVES_DIR"/*
fi

# Build flags with comprehensive metadata
LDFLAGS="-w -s"
LDFLAGS="$LDFLAGS -X 'main.Version=$VERSION'"
LDFLAGS="$LDFLAGS -X 'main.BuildTime=$BUILD_TIME'"
LDFLAGS="$LDFLAGS -X 'main.GoVersion=$GO_VERSION'"
LDFLAGS="$LDFLAGS -X 'main.GitCommit=$GIT_COMMIT'"
LDFLAGS="$LDFLAGS -X 'main.GitBranch=$GIT_BRANCH'"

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
    
    CGO_ENABLED=${CGO_ENABLED:-0} GOOS=$goos GOARCH=$goarch go build \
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
        
        # Make binary executable on Unix-like systems
        if [ "$goos" != "windows" ]; then
            chmod +x "$output_path"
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

# Run tests unless skipped
if [ "$SKIP_TESTS" = false ]; then
    echo -e "${YELLOW}Running tests...${NC}"
    go test ./... -v
    if [ $? -ne 0 ]; then
        echo -e "${RED}✗ Tests failed${NC}"
        exit 1
    fi
    echo -e "${GREEN}✓ All tests passed${NC}"
fi

# Determine platforms to build
if [ -n "$PLATFORMS" ]; then
    # Custom platforms specified
    IFS=',' read -ra PLATFORM_ARRAY <<< "$PLATFORMS"
else
    # Default platforms
    PLATFORM_ARRAY=(
        "linux/amd64"
        "linux/arm64"
        "darwin/amd64"
        "darwin/arm64"
        "windows/amd64"
    )
fi

# Build for specified platforms
echo -e "${YELLOW}Building binaries for platforms: ${PLATFORM_ARRAY[*]}${NC}"
echo ""

build_failed=false
for platform in "${PLATFORM_ARRAY[@]}"; do
    IFS='/' read -r goos goarch <<< "$platform"
    if ! build_binary "$goos" "$goarch"; then
        build_failed=true
    fi
done

# Create a local development binary (current platform)
echo -e "${YELLOW}Creating local development binary...${NC}"
local_binary="$ARCHIVES_DIR/${PROJECT_NAME}-local$(if [[ "$OSTYPE" == "msys" || "$OSTYPE" == "cygwin" ]]; then echo ".exe"; fi)"
go build -ldflags "$LDFLAGS" -o "$local_binary" .

if [ $? -eq 0 ]; then
    # Make it executable
    chmod +x "$local_binary"
    local_size=$(du -h "$local_binary" | cut -f1)
    echo -e "${GREEN}✓ Local development binary created: $local_binary (${local_size})${NC}"
else
    echo -e "${RED}✗ Failed to create local development binary${NC}"
    build_failed=true
fi

# Create build info file
echo -e "${YELLOW}Creating build info file...${NC}"
cat > "$ARCHIVES_DIR/build-info.json" << EOF
{
  "project": "$PROJECT_NAME",
  "version": "$VERSION",
  "buildTime": "$BUILD_TIME",
  "goVersion": "$GO_VERSION",
  "gitCommit": "$GIT_COMMIT",
  "gitBranch": "$GIT_BRANCH",
  "buildHost": "$(hostname)",
  "buildUser": "$(whoami)",
  "platforms": [
$(IFS=','; printf '    "%s"' "${PLATFORM_ARRAY[*]}" | sed 's/,/,\n    /g')
  ]
}
EOF

# Create version file for easy access
echo "$VERSION" > "$ARCHIVES_DIR/VERSION"

# List all built files
echo ""
echo -e "${BLUE}=== Build Summary ===${NC}"
if [ "$build_failed" = true ]; then
    echo -e "${RED}⚠ Some builds failed!${NC}"
else
    echo -e "${GREEN}✓ All builds completed successfully!${NC}"
fi

echo -e "${GREEN}Built binaries:${NC}"
ls -la "$ARCHIVES_DIR" | grep -E '\.(exe|)$' || echo "No binaries found"

echo ""
echo -e "${BLUE}Checksums:${NC}"
ls -la "$ARCHIVES_DIR" | grep '\.sha256$' || echo "No checksums found"

echo ""
echo -e "${BLUE}Build artifacts:${NC}"
echo -e "  📁 $ARCHIVES_DIR"
echo -e "  📄 build-info.json - Build metadata"
echo -e "  📄 VERSION - Version string"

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

if [ "$build_failed" = true ]; then
    exit 1
fi 