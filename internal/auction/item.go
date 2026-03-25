package auction

import (
	"math/rand"

	"github.com/AdityaSinghRajawat/AuctionSimulator/internal/models"
)

// NewItem generates a new Item with the given auction ID.
// Each of the 20 attributes is a random float64 in the range [0.0, 1.0).
func NewItem(auctionID int) models.Item {
	var attributes [20]float64
	for i := range attributes {
		attributes[i] = rand.Float64()
	}
	return models.Item{
		ItemID:         models.NewItemID(auctionID),
		ItemAttributes: attributes,
	}
}
