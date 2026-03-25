package main

import (
	"fmt"
	"sync"

	"github.com/AdityaSinghRajawat/AuctionSimulator/internal/auction"
	"github.com/AdityaSinghRajawat/AuctionSimulator/internal/config"
	"github.com/AdityaSinghRajawat/AuctionSimulator/internal/metrics"
)

func main() {
	// Load configuration from environment variables (with defaults)
	cfg := config.Load()

	fmt.Println("════════════════════════════════════════════════")
	fmt.Println("  AUCTION SIMULATOR — STARTING")
	fmt.Println("════════════════════════════════════════════════")
	fmt.Printf("  Concurrent Auctions : %d\n", cfg.ConcurrentAuctions)
	fmt.Printf("  Bidders per Auction  : %d\n", cfg.BiddersPerAuction)
	fmt.Printf("  Auction Timeout      : %s\n", cfg.AuctionTimeout)
	fmt.Printf("  Output Directory     : %s\n", cfg.OutputDir)
	fmt.Println("════════════════════════════════════════════════")
	fmt.Println()

	// Initialize execution timer
	timer := metrics.NewTimer()

	// Record start time and launch all auctions concurrently
	timer.Start()

	var wg sync.WaitGroup
	for i := 1; i <= cfg.ConcurrentAuctions; i++ {
		wg.Add(1)
		go func(auctionID int) {
			defer wg.Done()
			auction.Run(auctionID, cfg.BiddersPerAuction, cfg.AuctionTimeout, cfg.OutputDir)
		}(i)
	}

	// Wait for all auctions to complete
	wg.Wait()

	// Record end time and print report
	timer.Stop()
	fmt.Println()
	timer.Report()
}
