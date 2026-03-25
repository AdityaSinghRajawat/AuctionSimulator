package bidder

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/AdityaSinghRajawat/AuctionSimulator/internal/models"
)

// Simulate runs a single bidder's decision process as a goroutine.
//
// The bidder:
//  1. Receives the 20-attribute item.
//  2. Randomly decides whether to bid (70% chance of bidding).
//  3. Sleeps for a random duration (0–1800ms) to simulate network latency.
//  4. If the context hasn't expired, computes a bid amount from the item
//     attributes and sends it on the bids channel.
func Simulate(
	ctx context.Context,
	bidderID int,
	item models.Item,
	auctionStart time.Time,
	bids chan<- models.Bid,
) {
	// 30% chance of choosing not to bid at all
	if rand.Float64() < 0.30 {
		return
	}

	// Simulate network latency: sleep 0–1800ms
	// (Max is less than the 2s timeout so most bids have a chance to arrive)
	latency := time.Duration(rand.Intn(1800)) * time.Millisecond
	select {
	case <-time.After(latency):
		// Latency elapsed, proceed to bid
	case <-ctx.Done():
		// Auction timed out while waiting — bid is dropped
		return
	}

	// Compute bid: sum all 20 attributes × random multiplier (50–150)
	var sum float64
	for _, attr := range item.ItemAttributes {
		sum += attr
	}
	multiplier := 50.0 + rand.Float64()*100.0 // range [50, 150)
	bidAmount := sum * multiplier

	bid := models.Bid{
		BidderID:     fmt.Sprintf("bidder-%d", bidderID),
		BidAmount:    math.Round(bidAmount*100) / 100, // Round to 2 decimal places
		ReceivedAtMs: time.Since(auctionStart).Milliseconds(),
	}

	// Send bid, but respect context cancellation
	select {
	case bids <- bid:
	case <-ctx.Done():
	}
}
