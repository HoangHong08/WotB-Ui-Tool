#!/bin/bash
# Setup icons for all platforms
# Prerequisites: ImageMagick (convert command)

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SOURCE_ICON="$PROJECT_ROOT/icon.png"

# Color codes
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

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

print_warn() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

cd "$PROJECT_ROOT"

print_header "Icon Setup - WoT Blitz UI Tool"

# Check if source icon exists
if [ ! -f "$SOURCE_ICON" ]; then
    print_error "Icon source not found: $SOURCE_ICON"
    print_info "Please place icon.png (512x512 or larger) in project root"
    exit 1
fi

print_success "Source icon found: $(du -h $SOURCE_ICON | cut -f1)"

# Check ImageMagick
if ! command -v convert &> /dev/null; then
    print_error "ImageMagick not found"
    print_info "Install with: sudo apt-get install imagemagick"
    exit 1
fi

print_success "ImageMagick found"

# Setup icon directories
print_info "Creating directories..."
mkdir -p build/windows
mkdir -p build/darwin
mkdir -p build/linux/share/pixmaps

# Run icon generator
print_info "Running icon generator..."
if go run "$SCRIPT_DIR/icon-generator.go" "$SOURCE_ICON"; then
    print_success "All platform icons generated"
else
    print_error "Icon generation failed"
    exit 1
fi

# Verify files
print_info "Verifying generated files..."

MISSING=0

if [ -f "build/windows/icon.ico" ]; then
    print_success "Windows icon: $(du -h build/windows/icon.ico | cut -f1)"
else
    print_error "Windows icon not found"
    MISSING=1
fi

if [ -f "build/linux/share/pixmaps/wotb-ui-tool.png" ]; then
    print_success "Linux icons: $(ls build/linux/share/pixmaps/wotb-ui-tool*.png | wc -l) files"
else
    print_error "Linux icons not found"
    MISSING=1
fi

if [ -f "build/darwin/icon.icns" ]; then
    print_success "macOS icon: $(du -h build/darwin/icon.icns | cut -f1)"
elif [ -d "build/darwin/icon.iconset" ]; then
    print_warn "macOS iconset created (requires macOS to generate ICNS)"
else
    print_info "macOS ICNS will be generated on macOS build"
fi

echo ""
if [ $MISSING -eq 0 ]; then
    print_success "Icon setup complete!"
else
    print_error "Some icons are missing"
    exit 1
fi

echo ""
print_info "Next steps:"
echo "  1. Update wails.json with icon paths"
echo "  2. Run: make build"
echo "  3. For Linux DEB: make deb"
