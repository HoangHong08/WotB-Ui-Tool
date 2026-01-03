# Makefile for WoT Blitz UI Tool Build

.PHONY: help setup-icons build build-all test lint clean deb run

BINARY_NAME=wot-blitz-mod-studio
VERSION?=1.0.0
PLATFORM?=linux/amd64
ARCH?=amd64

help:
	@echo "WoT Blitz UI Tool - Build System"
	@echo "=================================="
	@echo ""
	@echo "Available targets:"
	@echo "  make setup-icons    - Generate platform icons"
	@echo "  make build          - Build for current platform"
	@echo "  make build-all      - Build for all platforms"
	@echo "  make test           - Run unit tests"
	@echo "  make lint           - Run code quality checks"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make deb            - Create Linux DEB package"
	@echo "  make run            - Run application"
	@echo ""

setup-icons:
	@echo "🎨 Setting up icons..."
	@bash build/scripts/setup-icons.sh
	@echo ""

build: setup-icons
	@echo "🔨 Building for $(PLATFORM)..."
	@bash build/scripts/build.sh
	@echo ""

build-all: setup-icons
	@echo "🔨 Building for all platforms..."
	@echo "  → Linux AMD64"
	@wails build -platform linux/amd64 -clean
	@echo "  → Linux ARM64"
	@wails build -platform linux/arm64 -clean
	@echo "  → Windows AMD64"
	@wails build -platform windows/amd64 -clean
	@echo "  → macOS AMD64"
	@wails build -platform darwin/amd64 -clean
	@echo "  → macOS ARM64"
	@wails build -platform darwin/arm64 -clean
	@echo ""

test:
	@echo "🧪 Running tests..."
	@go test -v -race -coverprofile=coverage.out ./backend/...
	@echo ""
	@echo "📊 Coverage:"
	@go tool cover -func=coverage.out | tail -n 1
	@echo ""

lint:
	@echo "🔍 Running linter..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@golangci-lint run ./backend/... --timeout 5m
	@echo ""

clean:
	@echo "🧹 Cleaning up..."
	@rm -rf build/bin
	@rm -rf build/windows/icon.ico
	@rm -rf build/darwin/icon.icns build/darwin/icon.iconset
	@rm -rf build/linux/share/pixmaps/*.png
	@rm -f coverage.out coverage.html
	@rm -f wot-blitz-mod-studio_*.deb
	@echo "✅ Clean complete"
	@echo ""

deb: build
	@echo "📦 Creating Linux DEB package..."
	@mkdir -p build/linux/usr/bin
	@cp build/bin/wot-blitz-mod-studio build/linux/usr/bin/ || echo "Binary not found"
	@mkdir -p build/linux/usr/share/applications
	@mkdir -p build/linux/usr/share/pixmaps
	@cp build/linux/share/applications/wotb-ui-tool.desktop build/linux/usr/share/applications/ || true
	@cp build/linux/share/pixmaps/*.png build/linux/usr/share/pixmaps/ || true
	@dpkg-deb --build build/linux $(BINARY_NAME)_$(VERSION)_$(ARCH).deb
	@echo "✅ Package created: $(BINARY_NAME)_$(VERSION)_$(ARCH).deb"
	@echo ""

run:
	@echo "🚀 Running application..."
	@if [ -f "build/bin/$(BINARY_NAME)" ]; then \
		./build/bin/$(BINARY_NAME); \
	else \
		echo "Binary not found. Run 'make build' first."; \
		exit 1; \
	fi

# Development helpers
dev-frontend:
	@cd frontend && npm run dev

dev-backend:
	@wails dev

dev: setup-icons
	@echo "🔧 Starting development environment..."
	@echo "Frontend: http://localhost:5173"
	@echo "Backend: http://localhost:34115"
	@wails dev
