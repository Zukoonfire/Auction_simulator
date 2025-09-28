package item

import (
	"auction-simulator/internal/config"
	"fmt"
)

// AuctionItem represents an item being auctioned with 20 attributes
type AuctionItem struct {
	ID         int                           `json:"id"`
	Name       string                        `json:"name"`
	Attributes [config.NumAttributes]float64 `json:"attributes"`
	BasePrice  float64                       `json:"base_price"`
	Category   string                        `json:"category"`
}

// NewAuction creates a new auction item with the given ID
func NewAuctionItem(id int, name string, attributes [config.NumAttributes]float64, basePrice float64, category string) *AuctionItem {
	return &AuctionItem{
		ID:         id,
		Name:       name,
		Attributes: attributes,
		BasePrice:  basePrice,
		Category:   category,
	}
}

// String returns a string representation of the auction item
func (ai *AuctionItem) String() string {
	return fmt.Sprintf("Item[ID=%d,Name=%s,Category=%s,BasePrice=%.2f]", ai.ID, ai.Name, ai.Category, ai.BasePrice)
}

// GetAttribute returns the value of the attribute at the given index
func (ai *AuctionItem) GetAttribute(index int) (float64, error) {
	if index < 0 || index >= config.NumAttributes {
		return 0, fmt.Errorf("attribute index %d out of range [0,%d]", index, config.NumAttributes)
	}
	return ai.Attributes[index], nil
}

// GetAllAttributes returns a copy of all attributes
func (ai *AuctionItem) GetAllAttributes() [config.NumAttributes]float64 {
	return ai.Attributes
}
