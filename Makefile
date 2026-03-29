.PHONY: all build build-all clean test install uninstall

BIN_DIR := bin
BINARY_NAME := hyas
PREFIX ?= /usr/local
INSTALL_BIN_DIR := $(PREFIX)/bin

# Target platforms
PLATFORMS := \
	linux/amd64 \
	linux/arm64 \
	darwin/amd64 \
	darwin/arm64

all: build

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY_NAME) main.go

build-all:
	@mkdir -p $(BIN_DIR)
	@for platform in $(PLATFORMS); do \
		os=$$(echo $$platform | cut -d/ -f1); \
		arch=$$(echo $$platform | cut -d/ -f2); \
		output_name=$(BINARY_NAME)-$$os-$$arch; \
		echo "Building for $$os/$$arch..."; \
		GOOS=$$os GOARCH=$$arch go build -o $(BIN_DIR)/$$output_name main.go; \
	done

clean:
	rm -rf $(BIN_DIR)

test:
	go test ./pkg/...

install: build
	mkdir -p $(DESTDIR)$(INSTALL_BIN_DIR)
	install -m 0755 $(BIN_DIR)/$(BINARY_NAME) $(DESTDIR)$(INSTALL_BIN_DIR)/$(BINARY_NAME)
