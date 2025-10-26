.PHONY: setup build clean run stop test

# Setup the project
setup:
	@echo "Setting up Hybrid Tokenized Asset Registry..."
	./setup.sh

# Build all components
build:
	@echo "Building bridge service..."
	cd bridge && go build -o bridge-service main.go
	@echo "Building frontend..."
	cd frontend && npm run build

# Run the system
run:
	@echo "Starting system..."
	./run.sh

# Stop the system
stop:
	@echo "Stopping system..."
	pkill -f "bridge-service" || true
	pkill -f "react-scripts" || true

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bridge/bridge-service
	rm -rf frontend/build
	rm -rf frontend/node_modules
	rm -rf logs/*.log

# Run tests
test:
	@echo "Running tests..."
	cd bridge && go test ./...
	cd frontend && npm test

# Start Fabric network
fabric-up:
	cd fabric-network && ./network.sh up

# Stop Fabric network
fabric-down:
	cd fabric-network && ./network.sh down

# Docker commands
docker-build:
	docker-compose build

docker-up:
	docker-compose up

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# All targets
all: setup build

