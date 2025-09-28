package auction

import (
	"auction-simulator/internal/bidder"
	"auction-simulator/internal/config"
	"time"
)

// AuctionResult holds the complete result of an auction
type AuctionResult struct {
	AuctionID  int                  `json:"auction_id"`
	ItemID     int                  `json:"item_id"`
	ItemName   string               `json:"item_name"`
	Status     config.AuctionStatus `json:"status"`
	StartTime  time.Time            `json:"start_time"`
	EndTime    time.Time            `json:"end_time"`
	Duration   time.Duration        `json:"duration"`
	TotalBids  int                  `json:"total_bids"`
	WinnerID   *int                 `json:"winner_id,omitempty"`
	WinningBid *float64             `json:"winning_bid,omitempty"`
	Bids       []*bidder.Bid        `json:"bids"`
}

// CalculateDuration calculates and sets the duration of the auction
func (ar *AuctionResult) CalculateDuration() {
	if !ar.StartTime.IsZero() && !ar.EndTime.IsZero() {
		ar.Duration = ar.EndTime.Sub(ar.StartTime)
	}
}

// HasWinner returns true if the auction has a winner
func (ar *AuctionResult) HasWinner() bool {
	return ar.WinnerID != nil && ar.WinningBid != nil
}

// GetBidderIDs returns a slice of unique bidder IDs who participated
func (ar *AuctionResult) GetBidderIDs() []int {
	bidderMap := make(map[int]bool)
	for _, bid := range ar.Bids {
		bidderMap[bid.BidderID] = true
	}

	bidders := make([]int, 0, len(bidderMap))
	for bidderID := range bidderMap {
		bidders = append(bidders, bidderID)
	}
	return bidders
}

// GetHighestBid returns the highest bid amount, or 0 if no bids
func (ar *AuctionResult) GetHighestBid() float64 {
	if ar.WinningBid != nil {
		return *ar.WinningBid
	}
	return 0
}

// SimulationResult holds the results of the entire simulation
type SimulationResult struct {
	TotalAuctions     int             `json:"total_auctions"`
	CompletedAuctions int             `json:"completed_auctions"`
	TotalBidders      int             `json:"total_bidders"`
	StartTime         time.Time       `json:"start_time"`
	EndTime           time.Time       `json:"end_time"`
	TotalDuration     time.Duration   `json:"total_duration"`
	AuctionResults    []AuctionResult `json:"auction_results"`
	Summary           ResultSummary   `json:"summary"`
}

// ResultSummary provides aggregate statistics
type ResultSummary struct {
	TotalBids           int     `json:"total_bids"`
	AuctionsWithBids    int     `json:"auctions_with_bids"`
	AuctionsWithoutBids int     `json:"auctions_without_bids"`
	AverageWinningBid   float64 `json:"average_winning_bid"`
	HighestWinningBid   float64 `json:"highest_winning_bid"`
	LowestWinningBid    float64 `json:"lowest_winning_bid"`
	TotalRevenue        float64 `json:"total_revenue"`
}

// CalculateSummary computes the summary statistics
func (sr *SimulationResult) CalculateSummary() {
	var totalBids int
	var auctionsWithBids int
	var totalWinningBids float64
	var winningBidsCount int
	var highestBid float64
	var lowestBid float64
	var totalRevenue float64

	for _, result := range sr.AuctionResults {
		totalBids += result.TotalBids

		if result.TotalBids > 0 {
			auctionsWithBids++
		}

		if result.HasWinner() {
			winningBid := *result.WinningBid
			totalWinningBids += winningBid
			totalRevenue += winningBid
			winningBidsCount++

			if winningBidsCount == 1 || winningBid > highestBid {
				highestBid = winningBid
			}
			if winningBidsCount == 1 || winningBid < lowestBid {
				lowestBid = winningBid
			}
		}
	}

	sr.Summary = ResultSummary{
		TotalBids:           totalBids,
		AuctionsWithBids:    auctionsWithBids,
		AuctionsWithoutBids: sr.TotalAuctions - auctionsWithBids,
		TotalRevenue:        totalRevenue,
		HighestWinningBid:   highestBid,
		LowestWinningBid:    lowestBid,
	}

	if winningBidsCount > 0 {
		sr.Summary.AverageWinningBid = totalWinningBids / float64(winningBidsCount)
	}
}
