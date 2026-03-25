package auction

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/AdityaSinghRajawat/AuctionSimulator/internal/bidder"
	"github.com/AdityaSinghRajawat/AuctionSimulator/internal/models"
)

// Run executes a single auction lifecycle:
//  1. Generates a 20-attribute item.
//  2. Creates a context with the configured timeout.
//  3. Launches N bidder goroutines that send bids over a shared buffered channel.
//  4. Collects bids until all bidders finish or timeout expires.
//  5. Determines the winner (highest bid) and writes the result to a JSON file.
func Run(auctionID int, numBidders int, timeout time.Duration, outputDir string) {
	// Step 1: Generate auction item
	item := NewItem(auctionID)

	// Step 2: Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Step 3: Launch bidder goroutines
	// Buffered channel prevents bidder goroutines from blocking if auction
	// finishes processing before all sends complete.
	bidsChan := make(chan models.Bid, numBidders)
	auctionStart := time.Now()

	var wg sync.WaitGroup
	for i := 1; i <= numBidders; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			bidder.Simulate(ctx, id, item, auctionStart, bidsChan)
		}(i)
	}

	// Close the channel once all bidders are done (or timed out).
	// This runs in a separate goroutine so the collector below isn't blocked.
	go func() {
		wg.Wait()
		close(bidsChan)
	}()

	// Step 4: Collect bids until channel is closed
	var allBids []models.Bid
	for bid := range bidsChan {
		allBids = append(allBids, bid)
	}

	// Step 5: Determine winner (highest bidAmount)
	var winner *models.WinnerInfo
	status := "closedTimeout"

	if len(allBids) == 0 {
		status = "closedNoBids"
	} else {
		best := allBids[0]
		for _, b := range allBids[1:] {
			if b.BidAmount > best.BidAmount {
				best = b
			}
		}
		winner = &models.WinnerInfo{
			BidderID:     best.BidderID,
			BidAmount:    best.BidAmount,
			ReceivedAtMs: best.ReceivedAtMs,
		}
	}

	result := models.Result{
		AuctionID:         auctionID,
		ItemAttributes:    item.ItemAttributes,
		TotalBidsReceived: len(allBids),
		Winner:            winner,
		Status:            status,
	}

	// Step 6: Write result to JSON file
	if err := writeResult(result, outputDir); err != nil {
		fmt.Fprintf(os.Stderr, "[Auction %d] Error writing result: %v\n", auctionID, err)
	}

	fmt.Printf("[Auction %2d] Completed — %d bids received", auctionID, len(allBids))
	if winner != nil {
		fmt.Printf(", Winner: %s ($%.2f)\n", winner.BidderID, winner.BidAmount)
	} else {
		fmt.Println(", No bids received")
	}
}

// writeResult marshals the auction result to a JSON file in the output directory.
func writeResult(result models.Result, outputDir string) error {
	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	filename := filepath.Join(outputDir, fmt.Sprintf("auctionResult%d.json", result.AuctionID))
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}
