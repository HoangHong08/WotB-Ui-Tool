#!/bin/bash
# Build script for WoT Blitz UI Tool
# Supports: Windows, macOS, Linux

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
VERSION="1.0.0"

# Color codes
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}================================${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

cd "$PROJECT_ROOT"

# Check if icon source exists
if [ ! -f "icon.png" ]; then
    print_error "Icon source not found: icon.png"
    print_info "Please place icon.png in the project root directory"
    exit 1
fi

# Generate icons
print_header "Step 1: Generating Icons"

if command -v go &> /dev/null; then
    if [ -f "$SCRIPT_DIR/icon-generator.go" ]; then
        print_info "Running icon generator..."
        go run "$SCRIPT_DIR/icon-generator.go" "icon.png"
        print_success "Icons generated"
    else
        print_error "icon-generator.go not found"
        exit 1
    fi
else
    print_error "Go not installed"
    exit 1
fi

# Verify Wails is installed
print_header "Step 2: Checking Dependencies"

if ! command -v wails &> /dev/null; then
    print_error "Wails CLI not found. Install with: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
    exit 1
fi

print_success "Wails CLI found: $(wails --version)"

# Get OS
OS=$(uname -s)
ARCH=$(uname -m)

case "$OS" in
    Linux)
        PLATFORM="linux/amd64"
        if [ "$ARCH" == "aarch64" ]; then
            PLATFORM="linux/arm64"
        fi
        print_info "Target: Linux ($ARCH)"
        ;;
    Darwin)
        if [ "$ARCH" == "arm64" ]; then
            PLATFORM="darwin/arm64"
        else
            PLATFORM="darwin/amd64"
        fi
        print_info "Target: macOS ($ARCH)"
        ;;
    MINGW64_NT* | MSYS_NT*)
        PLATFORM="windows/amd64"
        print_info "Target: Windows"
        ;;
    *)
        print_error "Unsupported OS: $OS"
        exit 1
        ;;
esac

# Build
print_header "Step 3: Building Application"

print_info "Building for $PLATFORM..."
wails build -platform "$PLATFORM" -clean

if [ $? -eq 0 ]; then
    print_success "Build completed successfully"
else
    print_error "Build failed"
    exit 1
fi

# Output location
print_header "Step 4: Build Complete"

case "$OS" in
    Linux)
        OUTPUT_DIR="build/bin"
        if [ -d "$OUTPUT_DIR" ]; then
            BINARY=$(find "$OUTPUT_DIR" -name "wot-blitz-mod-studio" -o -name "wot-blitz-mod-studio-*" | head -n 1)
            if [ -n "$BINARY" ]; then
                print_success "Binary: $BINARY"
                print_success "Size: $(du -h "$BINARY" | cut -f1)"
            fi
        fi
        ;;
    Darwin)
        OUTPUT_DIR="build/bin"
        if [ -d "$OUTPUT_DIR" ]; then
            print_success "App bundle: $OUTPUT_DIR/wot-blitz-mod-studio.app"
        fi
        ;;
    MINGW64_NT* | MSYS_NT*)
        OUTPUT_DIR="build/bin"
        if [ -f "$OUTPUT_DIR/wot-blitz-mod-studio.exe" ]; then
            print_success "Executable: $OUTPUT_DIR/wot-blitz-mod-studio.exe"
        fi
        ;;
esac

print_info "Frontend: npm run build required"
print_info "Icons: build/windows/icon.ico, build/darwin/icon.icns"
