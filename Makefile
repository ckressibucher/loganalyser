# Makefile for loganalyser

# Variables
BINARY_NAME=loganalyser
MAIN_PACKAGE=./cmd/loganalyser
COVERAGE_FILE=coverage.out
COVERAGE_HTML=coverage.html

# Build flags
LDFLAGS=-ldflags "-s -w"
BUILD_FLAGS=-trimpath

# Default target
.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: build
build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	@go build $(BUILD_FLAGS) $(LDFLAGS) -o $(BINARY_NAME) $(MAIN_PACKAGE)

.PHONY: install
install: ## Install the binary to $GOPATH/bin
	@echo "Installing $(BINARY_NAME)..."
	@go install $(BUILD_FLAGS) $(LDFLAGS) $(MAIN_PACKAGE)

.PHONY: run
run: build ## Build and run with example config
	@echo "Running $(BINARY_NAME)..."
	@./$(BINARY_NAME) my_pipelines/gc_pause_analysis.toml examples/gc-2159934-2025-12-17_21-18-56.log

.PHONY: test
test: ## Run tests
	@echo "Running tests..."
	@go test ./...

.PHONY: test-verbose
test-verbose: ## Run tests with verbose output
	@echo "Running tests with verbose output..."
	@go test -v ./...

.PHONY: test-race
test-race: ## Run tests with race detector
	@echo "Running tests with race detector..."
	@go test -race ./...

.PHONY: test-cover
test-cover: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -cover ./...

.PHONY: test-cover-profile
test-cover-profile: ## Run tests and generate coverage profile
	@echo "Running tests and generating coverage profile..."
	@go test -coverprofile=$(COVERAGE_FILE) ./...
	@go tool cover -func=$(COVERAGE_FILE)

.PHONY: test-cover-html
test-cover-html: test-cover-profile ## Generate HTML coverage report
	@echo "Generating HTML coverage report..."
	@go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "Coverage report generated: $(COVERAGE_HTML)"

.PHONY: fmt
fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...

.PHONY: vet
vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

.PHONY: lint
lint: vet ## Run linters (vet + fmt check)
	@echo "Checking code formatting..."
	@if [ $$(gofmt -l . | wc -l) -gt 0 ]; then \
		echo "Code is not formatted. Run 'make fmt' to fix."; \
		gofmt -l .; \
		exit 1; \
	fi

.PHONY: mod-tidy
mod-tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	@go mod tidy

.PHONY: mod-verify
mod-verify: ## Verify go modules
	@echo "Verifying go modules..."
	@go mod verify

.PHONY: mod-download
mod-download: ## Download go modules
	@echo "Downloading go modules..."
	@go mod download

.PHONY: clean
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -f $(BINARY_NAME)
	@rm -f $(COVERAGE_FILE)
	@rm -f $(COVERAGE_HTML)
	@go clean ./...

.PHONY: clean-all
clean-all: clean ## Clean all artifacts including test cache
	@echo "Cleaning test cache..."
	@go clean -testcache

.PHONY: check
check: fmt vet test ## Run fmt, vet, and test (common pre-commit check)

.PHONY: ci
ci: mod-verify lint test-race test-cover-profile ## Run CI checks (verify, lint, test with race, coverage)

