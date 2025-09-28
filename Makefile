# Auction Simulator Makefile

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=auction-simulator
MAIN_PATH=./cmd/simulator

# Build targets
.PHONY: all build clean test run help setup

all: clean build

build:
	@echo "🔨 Building auction simulator..."
	$(GOBUILD) -o $(BINARY_NAME) -v $(MAIN_PATH)
	@echo "✅ Build complete: $(BINARY_NAME)"

clean:
	@echo "🧹 Cleaning up..."
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -rf output/
	@echo "✅ Clean complete"

test:
	@echo "🧪 Running tests..."
	$(GOTEST) -v ./...

run: build
	@echo "🚀 Running auction simulator..."
	./$(BINARY_NAME)

run-detailed: build
	@echo "🚀 Running auction simulator with detailed output..."
	./$(BINARY_NAME) -details

run-quick: build
	@echo "🚀 Running quick simulation (30s timeout)..."
	./$(BINARY_NAME) -timeout=30s

run-custom: build
	@echo "🚀 Running custom simulation..."
	./$(BINARY_NAME) -timeout=3m -output=./custom-results -details

setup:
	@echo "⚙️  Setting up project dependencies..."
	$(GOMOD) tidy
	$(GOMOD) download
	@echo "✅ Setup complete"

# Development targets
dev-run: 
	@echo "🔧 Running in development mode..."
	$(GOCMD) run $(MAIN_PATH) -details

dev-race:
	@echo "🔧 Running with race detection..."
	$(GOCMD) run -race $(MAIN_PATH)

# Utility targets
fmt:
	@echo "📝 Formatting code..."
	$(GOCMD) fmt ./...

vet:
	@echo "🔍 Vetting code..."
	$(GOCMD) vet ./...

lint:
	@echo "🔍 Linting code..."
	golangci-lint run

# Output management
clean-output:
	@echo "🗑️  Cleaning output directory..."
	rm -rf output/
	@echo "✅ Output cleaned"

view-results:
	@echo "📂 Opening results directory..."
	@if [ -d "output" ]; then \
		ls -la output/results/; \
		echo "📊 Recent results:"; \
		ls -t output/results/ | head -5; \
	else \
		echo "❌ No output directory found. Run 'make run' first."; \
	fi

# Help
help:
	@echo "🏛️  Auction Simulator - Available Commands:"
	@echo ""
	@echo "🔨 Build Commands:"
	@echo "  make build        - Build the simulator binary"
	@echo "  make clean        - Clean build artifacts and output"
	@echo "  make setup        - Setup project dependencies"
	@echo ""
	@echo "🚀 Run Commands:"
	@echo "  make run          - Run the complete simulation"
	@echo "  make run-detailed - Run with detailed output"
	@echo "  make run-quick    - Run with 30s timeout"
	@echo "  make run-custom   - Run with custom settings"
	@echo ""
	@echo "🔧 Development Commands:"
	@echo "  make dev-run      - Run in development mode"
	@echo "  make dev-race     - Run with race detection"
	@echo "  make test         - Run all tests"
	@echo "  make fmt          - Format code"
	@echo "  make vet          - Vet code"
	@echo ""
	@echo "📂 Utility Commands:"
	@echo "  make clean-output - Clean output directory"
	@echo "  make view-results - View recent results"
	@echo "  make help         - Show this help"
	@echo ""
	@echo "📖 Examples:"
	@echo "  make clean && make run-detailed"
	@echo "  make setup && make dev-run"