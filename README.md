# 🎮 WoT Blitz UI Tool

**Professional IDE for modding World of Tanks Blitz UI layouts and graphics**

[![Build & Release](https://github.com/HoangHong08/WotB-Ui-Tool/workflows/Build%20&%20Release/badge.svg)](https://github.com/HoangHong08/WotB-Ui-Tool/actions)
[![Code Quality](https://github.com/HoangHong08/WotB-Ui-Tool/workflows/Code%20Quality/badge.svg)](https://github.com/HoangHong08/WotB-Ui-Tool/actions)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## ✨ Features

- 🔒 **DVPL Format Support** - Encrypt/decrypt game files (LZ4 compression + CRC32 validation)
- 📝 **YAML Editor** - Syntax highlighting, validation, real-time preview
- 🎨 **Asset Preview** - WebP sprite sheets, atlas metadata, animation sequences
- 📐 **3-Pane Interface** - File Explorer | Code Editor | Inspector
- ⚡ **In-Memory Processing** - No temporary files, fast operations
- 🖥️ **Cross-Platform** - Windows, macOS, Linux (x86_64, ARM64)
- 🚀 **Professional Build** - DEB packages, multi-platform installers

---

## 🚀 Quick Start (30 seconds)

### Prerequisites
- **Go** 1.21+, **Node.js** 18+, **Wails** v2, **ImageMagick**

```bash
# Clone & build
git clone https://github.com/HoangHong08/WotB-Ui-Tool.git
cd WotB-Ui-Tool
cp your-icon.png icon.png
make setup-icons
make build

# Run
./build/bin/wot-blitz-mod-studio

# Package for Linux
make deb && sudo dpkg -i wot-blitz-mod-studio_*.deb
```

---

## 📖 Documentation

- **[Complete Build Guide](build/BUILD_GUIDE.md)** - Detailed instructions
- **[Icon & Build Setup](ICON_BUILD_SETUP.md)** - Quick reference
- **[Git & Workflow Status](GIT_PUSH_WORKFLOW_STATUS.md)** - CI/CD details

---

## 🖥️ Platform-Specific Builds

### Windows (AMD64)
```bash
make setup-icons
wails build -platform windows/amd64 -clean
# Output: build/bin/wot-blitz-mod-studio.exe (~150MB)
```

### macOS (Intel + Apple Silicon)
```bash
make setup-icons
wails build -platform darwin/amd64 -clean    # Intel
wails build -platform darwin/arm64 -clean    # Apple Silicon
# Output: build/bin/wot-blitz-mod-studio.app (~180MB each)
```

### Linux (AMD64)
```bash
sudo apt-get install libgtk-3-dev libwebkit2gtk-4.0-dev imagemagick
make setup-icons
wails build -platform linux/amd64 -clean
# Output: build/bin/wot-blitz-mod-studio (~80MB)

# Create DEB package
make deb
# Install: sudo dpkg -i wot-blitz-mod-studio_1.0.0_amd64.deb
```

### Linux (ARM64 / Raspberry Pi)
```bash
# Ubuntu 20.04+ ARM64
sudo apt-get install libgtk-3-dev libwebkit2gtk-4.0-dev imagemagick
make setup-icons
wails build -platform linux/arm64 -clean
# Output: build/bin/wot-blitz-mod-studio (~75MB)

make deb ARCH=arm64
# Install: sudo dpkg -i wot-blitz-mod-studio_1.0.0_arm64.deb
```

---

## 🚀 GitHub Actions CI/CD

### Automatic Multi-Platform Builds

**Trigger:** Push tag (e.g., `v1.0.0`)
```bash
git tag v1.0.0
git push origin v1.0.0
```

**Builds automatically:**
- 🐧 Linux AMD64 → DEB package
- 🐧 Linux ARM64 → DEB package  
- 🪟 Windows x64 → EXE executable
- 🍎 macOS x64 → DMG bundle
- 🍎 macOS ARM64 → DMG bundle

**Release created with:**
- All binaries attached
- Installation instructions
- Change notes

### Workflows
- **[build-release.yml](.github/workflows/build-release.yml)** - Multi-platform CI/CD
- **[code-quality.yml](.github/workflows/code-quality.yml)** - Linting, testing, security

---

## 💻 Development

```bash
# Setup
git clone https://github.com/HoangHong08/WotB-Ui-Tool.git
cd WotB-Ui-Tool
npm install --prefix frontend
go mod download

# Development mode (hot reload)
make dev

# Run tests
make test

# Code quality checks
make lint
```

---

## 🐛 Installation

### Windows
1. Download `wot-blitz-mod-studio.exe` from [GitHub Releases](https://github.com/HoangHong08/WotB-Ui-Tool/releases)
2. Run executable

### macOS
1. Download `wot-blitz-mod-studio.dmg` from [GitHub Releases](https://github.com/HoangHong08/WotB-Ui-Tool/releases)
2. Open DMG → Drag to Applications → Launch

### Linux (Debian/Ubuntu)
```bash
wget https://github.com/HoangHong08/WotB-Ui-Tool/releases/download/v1.0.0/wot-blitz-mod-studio_1.0.0_amd64.deb
sudo dpkg -i wot-blitz-mod-studio_1.0.0_amd64.deb
wot-blitz-mod-studio
```

### Linux (ARM64)
```bash
wget https://github.com/HoangHong08/WotB-Ui-Tool/releases/download/v1.0.0/wot-blitz-mod-studio_1.0.0_arm64.deb
sudo dpkg -i wot-blitz-mod-studio_1.0.0_arm64.deb
```

---

## 🔧 Troubleshooting

### Build Issues

**ImageMagick not found:**
```bash
sudo apt-get install imagemagick        # Debian/Ubuntu
brew install imagemagick                # macOS
choco install imagemagick               # Windows
```

**GTK/WebKit missing (Linux):**
```bash
sudo apt-get install libgtk-3-dev libwebkit2gtk-4.0-dev
```

**Go version mismatch:**
```bash
go version                              # Check
# Download from https://golang.org/dl/ or use package manager
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

### Runtime Issues

**App won't start (Linux):**
```bash
ldd ./build/bin/wot-blitz-mod-studio    # Check missing libs
sudo apt-get install libssl3 ca-certificates
```

**Permission denied:**
```bash
chmod +x ./build/bin/wot-blitz-mod-studio
```

---

## 📋 Makefile Targets

```bash
make help              # Show all targets
make setup-icons       # Generate platform icons
make build             # Build for current platform
make build-all         # Build for all platforms
make test              # Run unit tests
make lint              # Code quality checks
make clean             # Clean artifacts
make deb               # Create Linux DEB package
make dev               # Development mode
```

---

## 🔗 Resources

- [Wails Docs](https://wails.io)
- [Go Docs](https://golang.org/doc)
- [Svelte Docs](https://svelte.dev)
- [GitHub Actions](https://docs.github.com/en/actions)

---

## 📄 License

MIT License - see [LICENSE](LICENSE)

---

## 📞 Support

- **Issues:** [GitHub Issues](https://github.com/HoangHong08/WotB-Ui-Tool/issues)
- **Email:** hoanghongg28@gmail.com

---

**Made with ❤️ for the WoT Blitz modding community**
