# WoT Blitz UI Tool - Build & Packaging Guide

## 📁 Directory Structure

```
build/
├── scripts/
│   ├── icon-generator.go     # Go program to create icons
│   ├── setup-icons.sh         # Bash script to orchestrate icon generation
│   └── build.sh               # Build script for all platforms
├── windows/
│   └── icon.ico               # Windows multi-resolution icon
├── darwin/
│   ├── icon.icns              # macOS icon
│   └── icon.iconset/          # macOS icon source directory
└── linux/
    ├── DEBIAN/
    │   ├── control            # Debian package metadata
    │   ├── postinst           # Post-installation script
    │   └── prerm              # Pre-removal script
    └── share/
        ├── applications/
        │   └── wotb-ui-tool.desktop   # Desktop menu entry
        └── pixmaps/
            └── wotb-ui-tool*.png      # Multiple icon sizes
```

## 🎨 Icon Generation

### Prerequisites
```bash
# Install ImageMagick (all platforms)
sudo apt-get install imagemagick          # Linux
brew install imagemagick                  # macOS
choco install imagemagick                 # Windows (Chocolatey)
```

### Generate Icons

```bash
# Option 1: Using setup script
bash build/scripts/setup-icons.sh

# Option 2: Manual with Go
go run build/scripts/icon-generator.go icon.png

# Option 3: Using Make
make setup-icons
```

**Requirements:**
- Source image: `icon.png` (512x512 or larger)
- Supported formats: PNG, JPG, GIF
- ImageMagick `convert` command available

### Generated Files

| Platform | File | Size | Usage |
|----------|------|------|-------|
| Windows | `build/windows/icon.ico` | 16, 32, 48, 256px | Executable icon |
| macOS | `build/darwin/icon.icns` | Multi-res | App bundle icon |
| Linux | `build/linux/share/pixmaps/wotb-ui-tool*.png` | Multiple | Desktop & menu |

## 🔨 Building Application

### Prerequisites

```bash
# Install Go
curl -fsSL https://golang.org/dl/go1.21.0.linux-amd64.tar.gz | tar -xz -C /usr/local

# Install Node.js
curl -fsSL https://nodejs.org/dist/v18.0.0/node-v18.0.0-linux-x64.tar.xz | tar -xJ -C /usr/local

# Install Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Install dependencies (Linux only)
sudo apt-get install libgtk-3-dev libwebkit2gtk-4.0-dev
```

### Build Targets

```bash
# Setup icons first
bash build/scripts/setup-icons.sh

# Build for current platform
bash build/scripts/build.sh

# Or using Wails directly
wails build -platform linux/amd64 -clean
wails build -platform darwin/amd64 -clean
wails build -platform windows/amd64 -clean
```

## 📦 Linux DEB Package

### Create Debian Package

```bash
# After building application
mkdir -p build/linux/usr/bin
cp build/bin/wot-blitz-mod-studio build/linux/usr/bin/

# Create DEB
dpkg-deb --build build/linux wot-blitz-mod-studio_1.0.0_amd64.deb

# Verify
dpkg -I wot-blitz-mod-studio_1.0.0_amd64.deb
```

### Install Package

```bash
# Install
sudo dpkg -i wot-blitz-mod-studio_1.0.0_amd64.deb

# Launch
wot-blitz-mod-studio
# or from Applications menu

# Uninstall
sudo dpkg -r wot-blitz-mod-studio
```

### Package Contents

```
wot-blitz-mod-studio_1.0.0_amd64.deb
├── usr/bin/wot-blitz-mod-studio          # Binary
├── usr/share/applications/
│   └── wotb-ui-tool.desktop             # Desktop entry
├── usr/share/pixmaps/
│   ├── wotb-ui-tool.png                 # 256x256 icon
│   ├── wotb-ui-tool-16x16.png
│   ├── wotb-ui-tool-32x32.png
│   ├── wotb-ui-tool-64x64.png
│   ├── wotb-ui-tool-128x128.png
│   └── wotb-ui-tool-256x256.png
└── DEBIAN/
    ├── control                          # Package metadata
    ├── postinst                         # Post-install script
    └── prerm                            # Pre-removal script
```

## 🚀 GitHub Actions Workflows

### Automated Builds

The project includes two GitHub Actions workflows:

#### 1. Build & Release (`build-release.yml`)
- Triggers on: push to main/develop, tag creation
- Builds for:
  - Linux (amd64, arm64) → DEB packages
  - Windows (amd64) → EXE executable
  - macOS (amd64, arm64) → DMG bundle
- Artifacts uploaded to releases

**Usage:**
```bash
git tag v1.0.0
git push origin v1.0.0
# → Automatic build & release
```

#### 2. Code Quality (`code-quality.yml`)
- Runs on every push/PR
- Checks:
  - Go linting (golangci-lint)
  - Unit tests with coverage
  - Security scan (gosec)
- Reports to Codecov

### Manual Release

```bash
# Create and push tag
git tag -a v1.0.0 -m "Release version 1.0.0"
git push origin v1.0.0

# GitHub Actions will:
# 1. Build all platforms
# 2. Create GitHub Release
# 3. Upload all binaries
```

## 📋 Makefile Targets

```bash
make setup-icons      # Generate icons
make build           # Build for current platform
make build-all       # Build for all platforms
make test            # Run unit tests
make lint            # Run code quality checks
make deb             # Create Linux DEB package
make clean           # Clean build artifacts
```

## 🔧 Configuration Files

### wails.json
Main Wails configuration with icon paths and platform-specific settings.

### Desktop Entry (.desktop file)
For Linux integration:
- Application menu
- File type associations
- Localization support

### DEBIAN/control
Package metadata for apt repositories.

## ✅ Checklist

- [ ] Create `icon.png` (512x512+)
- [ ] Install ImageMagick
- [ ] Run `bash build/scripts/setup-icons.sh`
- [ ] Verify icons in `build/` directories
- [ ] Run `bash build/scripts/build.sh`
- [ ] Test application launch
- [ ] Create DEB package (Linux)
- [ ] Test installation on clean system
- [ ] Create git tag for release
- [ ] Push tag to trigger GitHub Actions

## 🐛 Troubleshooting

### ImageMagick not found
```bash
# Install ImageMagick
sudo apt-get install imagemagick

# Fix policy.xml if needed
sudo sed -i 's/rights="none"/rights="read|write"/' /etc/ImageMagick-6/policy.xml
```

### Wails build fails
```bash
# Update Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Install dependencies
sudo apt-get install libgtk-3-dev libwebkit2gtk-4.0-dev
```

### DEB installation issues
```bash
# Check dependencies
sudo apt-get install -f

# Fix broken packages
sudo dpkg --configure -a
```

## 📚 References

- [Wails Documentation](https://wails.io)
- [Debian Package Guide](https://www.debian.org/doc/manuals/debian-faq/ch-pkg_basics.en.html)
- [GitHub Actions](https://docs.github.com/en/actions)
- [ImageMagick](https://imagemagick.org/)
