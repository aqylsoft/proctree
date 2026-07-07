.PHONY: build test lint clean install run

BINARY_NAME := proctree
BUILD_DIR := ./bin
CMD_PATH := ./cmd/proctree

# Build flags
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

## build: Build the binary
build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)

## test: Run tests
test:
	go test -v -race ./...

## test-cover: Run tests with coverage
test-cover:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

## lint: Run go vet
lint:
	go vet ./...

## fix: Run go fix
fix:
	go fix ./...

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

## install: Install binary to /usr/local/bin
install: build
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

## run: Build and run with sudo
run: build
	sudo $(BUILD_DIR)/$(BINARY_NAME)

## deps: Download dependencies
deps:
	go mod download
	go mod tidy

## fmt: Format code
fmt:
	go fmt ./...

## vet: Run go vet
vet:
	go vet ./...

## help: Show this help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'
