.PHONY: build test clean install

# Build variables
BINARY_NAME=authinfo
BUILD_DIR=build
PLATFORMS=linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-w -s -X main.version=$(VERSION)"

# Default target
build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .

# Build for current platform
build-local:
	go build $(LDFLAGS) -o $(BINARY_NAME) .

# Build for all platforms
build-all:
	@mkdir -p $(BUILD_DIR)
	@for platform in $(PLATFORMS); do \
		GOOS=$$(echo $$platform | cut -d'/' -f1); \
		GOARCH=$$(echo $$platform | cut -d'/' -f2); \
		output_name=$(BUILD_DIR)/$(BINARY_NAME)-$$GOOS-$$GOARCH; \
		if [ $$GOOS = "windows" ]; then output_name=$${output_name}.exe; fi; \
		echo "Building $$output_name..."; \
		GOOS=$$GOOS GOARCH=$$GOARCH go build $(LDFLAGS) -o $$output_name .; \
	done

# Test the application
test:
	go test -v ./...

# Run all tests with coverage
test-coverage:
	go test -v -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with race detection
test-race:
	go test -v -race ./...

# Run benchmarks
test-bench:
	go test -v -bench=. -benchmem ./...

# Run only unit tests (exclude integration tests)
test-unit:
	go test -v -short ./...

# Run only integration tests
test-integration:
	go test -v -run="Integration" ./...

# Run tests for edge cases
test-edge-cases:
	go test -v -run="EdgeCases" ./...

# Comprehensive test suite
test-all: test-unit test-integration test-race test-bench
	@echo "All tests completed successfully!"

# Run basic functionality tests
test-basic: build-local
	@echo "Testing help command..."
	./$(BINARY_NAME) --help
	@echo "Testing list-files command..."
	./$(BINARY_NAME) --list-files

# Install to system
install: build-local
	sudo cp $(BINARY_NAME) /usr/local/bin/

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY_NAME)

# Create test authinfo files
create-test-files:
	@mkdir -p test
	@echo 'machine github.com login testuser password "test password with spaces" port 443' > test/authinfo
	@echo 'machine api.service.com login apiuser password secretkey' >> test/authinfo
	@echo 'default password fallback-password' >> test/authinfo
	@echo "Created test/authinfo with sample entries"

# Test with sample files
test-samples: build-local create-test-files
	@echo "Testing with sample authinfo file..."
	./$(BINARY_NAME) -f test/authinfo github.com
	@echo ""
	@echo "Testing single field extraction..."
	./$(BINARY_NAME) -f test/authinfo github.com -F password
	@echo ""
	@echo "Testing JSON output..."
	./$(BINARY_NAME) -f test/authinfo api.service.com -o json
	@echo ""
	@echo "Testing with different hostname..."
	./$(BINARY_NAME) -f test/authinfo test-server.com -o json

# Create encrypted test file
create-encrypted-test: create-test-files
	@echo "testpassword" | gpg --batch --yes --passphrase-fd 0 --symmetric --cipher-algo AES256 --output test/authinfo.gpg test/authinfo
	@echo "Created test/authinfo.gpg (password: testpassword)"

# Note: GPG testing requires manual passphrase entry
test-gpg: build-local create-encrypted-test
	@echo "Testing GPG decryption (you'll need to enter 'testpassword')..."
	./$(BINARY_NAME) -f test/authinfo.gpg github.com