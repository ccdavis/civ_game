APP_NAME := kalyria
DIST_DIR := dist
GO       := go

.PHONY: all linux windows macos test vet clean help

help:
	@echo "Kalyria Multi-Target Build System"
	@echo "  make linux    - Build Linux CLI + Web binary ($(DIST_DIR)/kalyria-linux-amd64)"
	@echo "  make windows  - Build Windows 64-bit 1990s Win32 desktop app ($(DIST_DIR)/kalyria-win64.exe)"
	@echo "                  and Windows CLI/Web binary ($(DIST_DIR)/kalyria-cli-win64.exe)"
	@echo "  make macos    - Build macOS Apple Silicon & Intel AppKit desktop binaries and .app bundles"
	@echo "  make all      - Build all targets (linux, windows, macos)"
	@echo "  make test     - Run full Go test suite and cross-platform vet"
	@echo "  make clean    - Remove $(DIST_DIR)/"

all: linux windows macos

linux:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -o $(DIST_DIR)/kalyria-linux-amd64 ./cmd/kalyria

windows:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w -H windowsgui" -o $(DIST_DIR)/kalyria-win64.exe ./cmd/kalyria-desktop
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/kalyria-cli-win64.exe ./cmd/kalyria

macos:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/kalyria-macos-arm64 ./cmd/kalyria-desktop
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/kalyria-macos-amd64 ./cmd/kalyria-desktop
	@$(MAKE) --no-print-directory _macos_bundle ARCH=arm64 BIN=$(DIST_DIR)/kalyria-macos-arm64 BUNDLE=$(DIST_DIR)/Kalyria-arm64.app
	@$(MAKE) --no-print-directory _macos_bundle ARCH=amd64 BIN=$(DIST_DIR)/kalyria-macos-amd64 BUNDLE=$(DIST_DIR)/Kalyria-amd64.app

_macos_bundle:
	@rm -rf $(BUNDLE)
	@mkdir -p $(BUNDLE)/Contents/MacOS $(BUNDLE)/Contents/Resources
	@cp $(BIN) $(BUNDLE)/Contents/MacOS/Kalyria
	@chmod +x $(BUNDLE)/Contents/MacOS/Kalyria
	@printf '%s\n' \
		'<?xml version="1.0" encoding="UTF-8"?>' \
		'<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">' \
		'<plist version="1.0">' \
		'<dict>' \
		'  <key>CFBundleDevelopmentRegion</key><string>en</string>' \
		'  <key>CFBundleExecutable</key><string>Kalyria</string>' \
		'  <key>CFBundleIdentifier</key><string>com.kalyria.desktop</string>' \
		'  <key>CFBundleInfoDictionaryVersion</key><string>6.0</string>' \
		'  <key>CFBundleName</key><string>Kalyria</string>' \
		'  <key>CFBundlePackageType</key><string>APPL</string>' \
		'  <key>CFBundleShortVersionString</key><string>1.0</string>' \
		'  <key>CFBundleVersion</key><string>1</string>' \
		'  <key>LSMinimumSystemVersion</key><string>12.0</string>' \
		'  <key>NSHighResolutionCapable</key><true/>' \
		'</dict>' \
		'</plist>' > $(BUNDLE)/Contents/Info.plist

vet:
	$(GO) vet ./...
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) vet ./internal/desktop ./cmd/kalyria-desktop
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) vet ./internal/desktop ./cmd/kalyria-desktop

test: vet
	$(GO) test -count=1 ./...

clean:
	rm -rf $(DIST_DIR)
