package bidder

import (
	"auction-simulator/internal/item"
	"fmt"
	"time"
)

// Bid represents a bid placed by a bidder
type Bid struct {
	BidderID  int       `json:"bidder_id"`
	AuctionID int       `json:"auction_id"`
	Amount    float64   `json:"amount"`
	Timestamp time.Time `json:"timestamp"`
}

// NewBid creates a new bid
func NewBid(bidderID, auctionID int, amount float64) *Bid {
	return &Bid{
		BidderID:  bidderID,
		AuctionID: auctionID,
		Amount:    amount,
		Timestamp: time.Now(),
	}
}

// String returns a string representation of the bid
func (b *Bid) String() string {
	return fmt.Sprintf("Bid[Bidder=%d,Auction=%d,Amount=%.2f,Time=%s]", b.BidderID, b.AuctionID, b.Amount, b.Timestamp.Format("15:04:05.000"))
}

// BiddingStrategy defines how a bidder decides to bid
type BiddingStrategy interface {
	ShouldBid(item *item.AuctionItem) bool
	CalculateBidAmount(item *item.AuctionItem) float64
}

// Bidder represents a participant in auctions
type Bidder struct {
	ID         int             `json:"id"`
	Name       string          `json:"name"`
	Strategy   BiddingStrategy `json:"-"`
	Budget     float64         `json:"budget"`
	TotalSpent float64         `json:"total_spent"`
	WonItems   []int           `json:"won_items"`
}

// NewBidder creates a new bidder with the given strategy
func NewBidder(id int, name string, strategy BiddingStrategy, budget float64) *Bidder {
	return &Bidder{
		ID:         id,
		Name:       name,
		Strategy:   strategy,
		Budget:     budget,
		TotalSpent: 0,
		WonItems:   make([]int, 0),
	}
}

// PlaceBid evaluates an item and places a bid if the strategy determines it should
func (b *Bidder) PlaceBid(auctionID int, item *item.AuctionItem) *Bid {
	if !b.Strategy.ShouldBid(item) {
		return nil
	}
	bidAmount := b.Strategy.CalculateBidAmount(item)
	//Check if bidder has enough budget
	if b.TotalSpent+bidAmount > b.Budget {
		return nil
	}
	return NewBid(b.ID, auctionID, bidAmount)
}

// AddWonItem records that this bidder won an item
func (b *Bidder) AddWonItem(itemID int, winningBid float64) {
	b.WonItems = append(b.WonItems, itemID)
	b.TotalSpent += winningBid
}

// String returns a string representation of the bidder
func (b *Bidder) String() string {
	return fmt.Sprintf("Bidder[ID=%d, Name=%s, Budget=%.2f, Spent=%.2f, Won=%d items]",
		b.ID, b.Name, b.Budget, b.TotalSpent, len(b.WonItems))
}
