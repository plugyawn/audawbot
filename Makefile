.PHONY: build run test clean setup deps python-deps lint fmt

# Binary name
BINARY=mogdaw
VERSION=0.1.0

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt

# Directories
CMD_DIR=./cmd/mogdaw
BUILD_DIR=./build
PYTHON_DIR=./scripts/python

# Build flags
LDFLAGS=-ldflags "-X main.Version=$(VERSION)"

all: deps build

build:
	@echo "Building $(BINARY)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) $(CMD_DIR)

run: build
	@$(BUILD_DIR)/$(BINARY)

test:
	@echo "Running Go tests..."
	$(GOTEST) -v ./...
	@echo "Running Python tests..."
	cd $(PYTHON_DIR) && python -m pytest -v

test-go:
	$(GOTEST) -v ./...

test-python:
	cd $(PYTHON_DIR) && python -m pytest -v

deps:
	@echo "Downloading Go dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

python-deps:
	@echo "Installing Python dependencies..."
	pip install -r $(PYTHON_DIR)/requirements.txt

setup: deps python-deps
	@echo "Setup complete!"

lint:
	@echo "Linting Go code..."
	golangci-lint run ./...
	@echo "Linting Python code..."
	cd $(PYTHON_DIR) && ruff check .

fmt:
	@echo "Formatting Go code..."
	$(GOFMT) -s -w .
	@echo "Formatting Python code..."
	cd $(PYTHON_DIR) && ruff format .

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out
	@find . -type f -name "*.pyc" -delete
	@find . -type d -name "__pycache__" -delete

# Development helpers
dev: build
	@$(BUILD_DIR)/$(BINARY) --debug

# Check Sonic Pi connection
check-sonicpi:
	@echo "Checking Sonic Pi MCP connection..."
	@curl -s http://localhost:4557/osc/status || echo "Sonic Pi not running"

# Generate spectrograms for testing
test-audio:
	@echo "Running audio pipeline test..."
	cd $(PYTHON_DIR) && python -c "from audio_analyzer import analyze_audio; print(analyze_audio('test.wav'))"
