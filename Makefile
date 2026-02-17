.PHONY: build test clean install run help

# Default target
all: build

# Build the binary
build:
	@echo "Building granit..."
	@go build -o granit ./cmd/granit
	@echo "✓ Build complete: ./granit"

# Run tests
test:
	@echo "Running tests..."
	@go test -short -timeout 30s ./...
	@echo "✓ Tests complete"

# Run all tests including integration tests
test-all:
	@echo "Running all tests (including integration)..."
	@go test -timeout 60s ./...
	@echo "✓ All tests complete"

# Run tests with verbose output
test-verbose:
	@echo "Running tests with verbose output..."
	@go test -short -v -timeout 30s ./...

# Run tests with race detector
test-race:
	@echo "Running tests with race detector..."
	@go test -short -race -timeout 30s ./...
	@echo "✓ Tests complete"

# Run go vet
vet:
	@echo "Running go vet..."
	@go vet ./...
	@echo "✓ Vet complete"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@go clean
	@rm -f granit
	@echo "✓ Clean complete"

# Install to GOPATH/bin
install:
	@echo "Installing granit..."
	@go install ./cmd/granit
	@echo "✓ Installed to $(shell go env GOPATH)/bin/granit"

# Run the binary with help
run:
	@./granit help

# Show help
help:
	@echo "granit - Makefile targets:"
	@echo "  make build      - Build the binary"
	@echo "  make test       - Run unit tests (fast)"
	@echo "  make test-all   - Run all tests including integration tests"
	@echo "  make test-verbose - Run tests with verbose output"
	@echo "  make test-race  - Run tests with race detector"
	@echo "  make vet        - Run go vet"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make install    - Install to GOPATH/bin"
	@echo "  make run        - Run granit help"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make install    - Install to GOPATH/bin"
	@echo "  make run        - Run the binary with help"
	@echo "  make help       - Show this help message"

