.PHONY: build test clean install lint fmt vet tidy deps help

# Build configuration
BINARY_NAME=subnet-calc
BUILD_DIR=./bin
MAIN_FILE=./main.go

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOVET=$(GOCMD) vet

# Build flags
LDFLAGS=-ldflags="-s -w"
BUILD_FLAGS=-trimpath $(LDFLAGS)

# Default target
all: fmt vet test build

help: ## Show this help message
	@echo 'Usage: make <target>'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_FILE)

build-all: ## Build for multiple platforms
	@echo "Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_FILE)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_FILE)
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_FILE)
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_FILE)

test: ## Run tests
	@echo "Running tests..."
	$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-race: ## Run tests with race detection
	@echo "Running tests with race detection..."
	$(GOTEST) -v -race ./...

bench: ## Run benchmarks
	@echo "Running benchmarks..."
	$(GOTEST) -v -bench=. -benchmem ./...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) verify

tidy: ## Clean up dependencies
	@echo "Tidying up dependencies..."
	$(GOMOD) tidy

fmt: ## Format code
	@echo "Formatting code..."
	$(GOFMT) -s -w .

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

vet: ## Run go vet
	@echo "Running go vet..."
	$(GOVET) ./...

install: build ## Install the binary
	@echo "Installing $(BINARY_NAME)..."
	cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

run: ## Run the application
	@echo "Running $(BINARY_NAME)..."
	$(GOCMD) run $(MAIN_FILE) $(ARGS)

dev: ## Run in development mode with live reload (requires air)
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "air not installed. Install it with: go install github.com/cosmtrek/air@latest"; \
		$(GOCMD) run $(MAIN_FILE) $(ARGS); \
	fi

# CI targets
ci: deps fmt vet test ## Run CI pipeline

# Examples
examples: build ## Run example commands
	@echo "Running examples..."
	@echo "\n1. Basic subnet info:"
	$(BUILD_DIR)/$(BINARY_NAME) 192.168.1.0/24
	@echo "\n2. Split subnet:"
	$(BUILD_DIR)/$(BINARY_NAME) 192.168.1.0/24 --split /26
	@echo "\n3. Check overlap:"
	$(BUILD_DIR)/$(BINARY_NAME) --overlap "192.168.1.0/24,192.168.1.128/25"
	@echo "\n4. Calculate hosts:"
	$(BUILD_DIR)/$(BINARY_NAME) --calc-hosts 100
	@echo "\n5. VLSM calculation:"
	$(BUILD_DIR)/$(BINARY_NAME) --vlsm "192.168.0.0/16" --hosts "500,200,100,50"

.DEFAULT_GOAL := help