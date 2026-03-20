BINARY_NAME=cubox
BUILD_DIR=build
# User-level install without Go on PATH at runtime: make install-prefix PREFIX=~/.local
PREFIX ?= $(HOME)/.local

all: build

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) cubox.go

# Install via Go toolchain → $(go env GOPATH)/bin or $GOBIN (add that dir to PATH).
# go install names the binary after the module path (…/cubox-cli); add cubox → cubox-cli symlink.
install:
	go install -ldflags "-s -w" .
	@BIN="$$(go env GOBIN)"; BIN="$${BIN:-$$(go env GOPATH)/bin}"; \
	if [ -f "$$BIN/cubox-cli" ]; then ln -sf "$$BIN/cubox-cli" "$$BIN/cubox"; fi

# Copy binary to $(PREFIX)/bin (e.g. ~/.local/bin); add PREFIX/bin to PATH in your shell
install-prefix: build
	@mkdir -p $(PREFIX)/bin
	install -m 0755 $(BUILD_DIR)/$(BINARY_NAME) $(PREFIX)/bin/$(BINARY_NAME)
	@echo "Installed $(PREFIX)/bin/$(BINARY_NAME) — ensure $(PREFIX)/bin is on your PATH"

clean:
	@rm -rf $(BUILD_DIR)

release:
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)_darwin_amd64 cubox.go
	GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)_darwin_arm64 cubox.go
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)_linux_amd64 cubox.go
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)_windows_amd64.exe cubox.go

.PHONY: all build install install-prefix clean release
