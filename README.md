# AuctionSimulator

A Go-based concurrent auction simulator that runs **40 auctions simultaneously**, each with **100 simulated bidders**, and measures execution time while standardizing CPU and RAM resources.

## Features

- **Concurrency**: 40 auction goroutines run in parallel, each spawning 100 bidder goroutines (4,000 total).
- **Timeout-Based Auctions**: Each auction uses `context.WithTimeout` to enforce a configurable deadline (default: 2 seconds).
- **Bidder Simulation**: Bidders randomly decide whether to bid (70% chance), simulate network latency (0–1800ms), and compute bids from item attributes.
- **Resource Standardization**: Docker Compose limits (2 vCPU, 512MB RAM) combined with Go runtime variables (`GOMAXPROCS`, `GOMEMLIMIT`).
- **Execution Metrics**: Accurately measures wall-clock time from first auction start to last auction completion.
- **JSON Output**: Each auction generates a detailed result file in the `output/` directory.

## Directory Structure

```
AuctionSimulator/
├── cmd/auctionSimulator/main.go   # Entry point & coordinator
├── internal/
│   ├── auction/
│   │   ├── auction.go             # Auction lifecycle & winner calculation
│   │   └── item.go                # 20-attribute item generation
│   ├── bidder/bidder.go           # Bidder simulation logic
│   ├── config/config.go           # Environment-based configuration
│   ├── metrics/timer.go           # Execution time tracking
│   └── models/models.go          # Shared types (Item, Bid, Result)
├── output/                        # Generated auction result files
├── exampleOutput/                 # Pre-generated sample files
├── Dockerfile                     # Multi-stage build
├── docker-compose.yml             # Resource constraints (vCPU/RAM)
├── Makefile                       # Helper commands
└── go.mod
```

## Quick Start

### Prerequisites

- **Go 1.21+** (for local run)
- **Docker & Docker Compose** (for resource-constrained run)

### Option 1: Run Locally

```bash
# Build and run
make run

# Or directly with Go
go run ./cmd/auctionSimulator/
```

### Option 2: Run with Docker (Resource Standardization)

```bash
# Build and run with 2 vCPU + 512MB RAM limits
make docker-run

# Or manually
docker compose up --build
```

### Clean Up

```bash
make clean
```

## Configuration

All settings are configurable via environment variables:

| Variable              | Default    | Description                   |
| --------------------- | ---------- | ----------------------------- |
| `CONCURRENT_AUCTIONS` | `40`       | Number of concurrent auctions |
| `BIDDERS_PER_AUCTION` | `100`      | Number of bidders per auction |
| `AUCTION_TIMEOUT`     | `2s`       | Timeout duration per auction  |
| `OUTPUT_DIR`          | `./output` | Directory for result files    |
| `GOMAXPROCS`          | `2`        | Go scheduler OS thread limit  |
| `GOMEMLIMIT`          | `450MiB`   | Go GC soft memory limit       |

## Sample Output

Each auction generates a JSON file (`output/auctionResult{id}.json`):

```json
{
  "auctionId": 1,
  "itemAttributes": [0.46, 0.56, 0.58, 0.79, 0.51, ...],
  "totalBidsReceived": 68,
  "winner": {
    "bidderId": "bidder-82",
    "bidAmount": 1401.11,
    "receivedAtMs": 747
  },
  "status": "closedTimeout"
}
```

## Resource Standardization Strategy

Two-layer approach to ensure consistent, reproducible performance:

1. **OS-Level (Docker Compose)**: Hard limits on CPU (`2.0`) and memory (`512M`) via `deploy.resources.limits`.
2. **Application-Level (Go Runtime)**:
   - `GOMAXPROCS=2` — Tells the Go scheduler to use exactly 2 OS threads.
   - `GOMEMLIMIT=450MiB` — Soft GC limit below the Docker hard limit to prevent OOM kills.

## How It Works

1. **Main Coordinator** loads config, starts the timer, and launches 40 auction goroutines.
2. **Each Auction** generates a 20-attribute item, creates a timeout context, and spawns 100 bidder goroutines.
3. **Each Bidder** decides whether to bid (70% chance), sleeps to simulate latency, computes a bid from item attributes, and sends it via a buffered channel.
4. **Bid Collection** continues until all bidders finish or the timeout expires.
5. **Winner Determination** selects the highest bid, and results are written to JSON.
6. **Timer Report** prints the total execution duration after all auctions complete.
