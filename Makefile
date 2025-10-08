.PHONY: build test lint clean install help

# Variables
BINARY_DIR=bin
GO=go
GOLINT=golangci-lint

# Default target
all: build

## help: Show this help message
help:
	@echo 'Usage:'
	@echo '  make [target]'
	@echo ''
	@echo 'Targets:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## build: Build all CLI tools
build:
	@echo "Building CLI tools..."
	@mkdir -p $(BINARY_DIR)
	@$(GO) build -o $(BINARY_DIR)/grf-tool ./cmd/grf-tool
	@$(GO) build -o $(BINARY_DIR)/sprite-tool ./cmd/sprite-tool
	@$(GO) build -o $(BINARY_DIR)/grf-create ./cmd/grf-create
	@$(GO) build -o $(BINARY_DIR)/pal-tool ./cmd/pal-tool
	@echo "✓ Build complete! Binaries in $(BINARY_DIR)/"

## test: Run all tests
test:
	@echo "Running tests..."
	@$(GO) test -v -race -cover ./pkg/...
	@echo "✓ Tests complete!"

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	@$(GO) test -v -race -coverprofile=coverage.out ./pkg/...
	@$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report generated: coverage.html"

## lint: Run linter
lint:
	@echo "Running linter..."
	@$(GOLINT) run ./...
	@echo "✓ Lint complete!"

## fmt: Format code
fmt:
	@echo "Formatting code..."
	@$(GO) fmt ./...
	@echo "✓ Format complete!"

## vet: Run go vet
vet:
	@echo "Running go vet..."
	@$(GO) vet ./...
	@echo "✓ Vet complete!"

## install: Install CLI tools to GOPATH/bin
install:
	@echo "Installing CLI tools..."
	@$(GO) install ./cmd/grf-tool
	@$(GO) install ./cmd/sprite-tool
	@$(GO) install ./cmd/pal-tool
	@echo "✓ Tools installed!"

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BINARY_DIR)
	@rm -f coverage.out coverage.html
	@echo "✓ Clean complete!"

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	@$(GO) mod download
	@$(GO) mod tidy
	@echo "✓ Dependencies updated!"

## check: Run all checks (fmt, vet, lint, test)
check: fmt vet lint test
	@echo "✓ All checks passed!"
