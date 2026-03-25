# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy module files first for better layer caching
COPY go.mod ./
# go.sum may not exist yet (no external dependencies)
COPY go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary (static, no CGO)
RUN CGO_ENABLED=0 GOOS=linux go build -o /auction-simulator ./cmd/auctionSimulator/

# Runtime stage (minimal image)
FROM alpine:3.19

WORKDIR /app

# Copy binary from builder
COPY --from=builder /auction-simulator .

# Create output directory
RUN mkdir -p /app/output

# Default environment variables
ENV CONCURRENT_AUCTIONS=40
ENV BIDDERS_PER_AUCTION=100
ENV AUCTION_TIMEOUT=2s
ENV OUTPUT_DIR=/app/output

# Go runtime resource controls (aligned with docker-compose limits)
ENV GOMAXPROCS=2
ENV GOMEMLIMIT=450MiB

ENTRYPOINT ["./auction-simulator"]
