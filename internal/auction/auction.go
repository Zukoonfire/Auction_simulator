package auction

import (
	"auction-simulator/internal/bidder"
	"auction-simulator/internal/config"
	"auction-simulator/internal/item"
	"fmt"
	"sync"
	"time"
)

// Auction represents a single auction instance
type Auction struct {
	ID        int                  `json:"id"`
	Item      *item.AuctionItem    `json:"item"`
	Bids      []*bidder.Bid        `json:"bids"`
	Winner    *bidder.Bid          `json:"winner,omitempty"`
	Status    config.AuctionStatus `json:"status"`
	Timeout   time.Duration        `json:"timeout"`
	StartTime time.Time            `json:"start_time"`
	EndTime   time.Time            `json:"end_time"`
	mutex     sync.RWMutex         `json:"-"`
	bidChan   chan *bidder.Bid     `json:"-"`
	closeChan chan bool            `json:"-"`
}

// NewAuction creates a new auction instance
func NewAuction(id int, auctionItem *item.AuctionItem, timeout time.Duration) *Auction {
	return &Auction{
		ID:        id,
		Item:      auctionItem,
		Bids:      make([]*bidder.Bid, 0),
		Status:    config.StatusPending,
		Timeout:   timeout,
		bidChan:   make(chan *bidder.Bid, config.NumBidders),
		closeChan: make(chan bool, 1),
	}
}

// Start begins the auction and handles bid collection with timeout
func (a *Auction) Start() {
	a.mutex.Lock()
	a.Status = config.StatusActive
	a.StartTime = time.Now()
	a.mutex.Unlock()
	//Starting timeout timer
	timeoutTimer := time.NewTimer(a.Timeout)

	//Bid Collection
	go func() {
		for {
			select {
			case bid := <-a.bidChan:
				a.addBid(bid)
			case <-timeoutTimer.C:
				a.closeAuction()
				return
			case <-a.closeChan:
				timeoutTimer.Stop()
				return
			}
		}
	}()
}

// SubmitBid accepts a bid for this auction
func (a *Auction) SubmitBid(bid *bidder.Bid) error {
	a.mutex.RLock()
	status := a.Status
	a.mutex.RUnlock()

	if status != config.StatusActive {
		return fmt.Errorf("auction %d is not active(status : %s)", a.ID, status)
	}
	if bid.AuctionID != a.ID {
		return fmt.Errorf("bid auction ID %d does not match auction ID %d", bid.AuctionID, a.ID)
	}

	select {
	case a.bidChan <- bid:
		return nil
	default:
		return fmt.Errorf("auction %d bid channel is full", a.ID)
	}
}

// addBid adds a bid to the auction
func (a *Auction) addBid(bid *bidder.Bid) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if a.Status == config.StatusActive {
		a.Bids = append(a.Bids, bid)
	}
}

// CloseAuction closes the auction and determines the winner
func (a *Auction) closeAuction() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.Status = config.StatusCompleted
	a.EndTime = time.Now()

	//Determining winner
	a.Winner = a.findHighestBid()

	//Closing Signal
	select {
	case a.closeChan <- true:
	default:

	}
}

// findHighestBid returns the bid with the highest amount
func (a *Auction) findHighestBid() *bidder.Bid {
	if len(a.Bids) == 0 {
		return nil
	}

	var highest *bidder.Bid
	for _, bid := range a.Bids {
		if highest == nil || bid.Amount > highest.Amount {
			highest = bid
		}
	}
	return highest
}

// GetResult returns the current auction state
func (a *Auction) GetResult() AuctionResult {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	result := AuctionResult{
		AuctionID: a.ID,
		ItemID:    a.Item.ID,
		ItemName:  a.Item.Name,
		Status:    a.Status,
		StartTime: a.StartTime,
		EndTime:   a.EndTime,
		TotalBids: len(a.Bids),
		Bids:      make([]*bidder.Bid, len(a.Bids)),
	}
	copy(result.Bids, a.Bids)
	if a.Winner != nil {
		result.WinnerID = &a.Winner.BidderID
		result.WinningBid = &a.Winner.Amount
	}
	return result
}

// IsCompleted returns true if the auction has finished
func (a *Auction) IsCompleted() bool {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.Status == config.StatusCompleted || a.Status == config.StatusCanceled
}

// String returns a string representation of the auction
func (a *Auction) String() string {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	winnerInfo := "No winner"
	if a.Winner != nil {
		winnerInfo = fmt.Sprintf("Winner:Bid %d with $%.2f", a.Winner.BidderID, a.Winner.Amount)
	}

	return fmt.Sprintf("Auction[ID=%d,Item=%s,Status=%s,Bids=%d,%s]", a.ID, a.Item.Name, a.Status, len(a.Bids), winnerInfo)
}
