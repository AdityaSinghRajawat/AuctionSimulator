package models

import "fmt"

// Item represents an auction item with 20 randomly generated attributes.
// This type is shared between the auction and bidder packages.
type Item struct {
	ItemID         string      `json:"itemId"`
	ItemAttributes [20]float64 `json:"itemAttributes"`
}

// Bid represents a single bid submitted by a bidder.
type Bid struct {
	BidderID     string  `json:"bidderId"`
	BidAmount    float64 `json:"bidAmount"`
	ReceivedAtMs int64   `json:"receivedAtMs"` // Milliseconds since auction start
}

// WinnerInfo contains details about the winning bid.
type WinnerInfo struct {
	BidderID     string  `json:"bidderId"`
	BidAmount    float64 `json:"bidAmount"`
	ReceivedAtMs int64   `json:"receivedAtMs"`
}

// Result holds the final outcome of a single auction, written to the output file.
type Result struct {
	AuctionID         int         `json:"auctionId"`
	ItemAttributes    [20]float64 `json:"itemAttributes"`
	TotalBidsReceived int         `json:"totalBidsReceived"`
	Winner            *WinnerInfo `json:"winner"` // nil if no bids received
	Status            string      `json:"status"` // "closedTimeout" or "closedNoBids"
}

// NewItem generates a new Item for the given auction ID.
// Attribute values are not set here — the caller is responsible for populating them.
func NewItemID(auctionID int) string {
	return fmt.Sprintf("item-%d", auctionID)
}
