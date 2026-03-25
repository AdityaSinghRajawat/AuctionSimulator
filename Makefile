.PHONY: build run clean docker-build docker-run

# Build the Go binary locally
build:
	@echo "Building auction-simulator..."
	go build -o bin/auction-simulator ./cmd/auctionSimulator/
	@echo "Done. Binary at bin/auction-simulator"

# Run the simulator locally
run: build
	@echo ""
	./bin/auction-simulator

# Clean up build artifacts and output files
clean:
	@echo "Cleaning up..."
	rm -rf bin/ output/
	@echo "Done."

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker compose build
	@echo "Done."

# Run via Docker Compose (with resource constraints)
docker-run:
	@echo "Running via Docker Compose (2 vCPU, 512MB RAM)..."
	docker compose up --build
	@echo "Done."

# Stop Docker containers
docker-stop:
	docker compose down
