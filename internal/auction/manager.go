package auction

import (
	"auction-simulator/internal/bidder"
	"auction-simulator/internal/config"
	"auction-simulator/internal/item"
	"fmt"
	"sync"
	"time"
)

// AuctionManager coordinates multiple concurrent auctions
type AuctionManager struct {
	auctions []*Auction
	bidders  []*bidder.Bidder
	results  []AuctionResult

	// Timing and metrics
	startTime         time.Time
	endTime           time.Time
	firstAuctionStart time.Time
	lastAuctionEnd    time.Time

	// Synchronization
	mutex          sync.RWMutex
	wg             sync.WaitGroup
	completedCount int

	// Configuration
	auctionTimeout     time.Duration
	bidProcessingDelay time.Duration
}

// NewAuctionManager creates a new auction manager
func NewAuctionManager(items []*item.AuctionItem, bidders []*bidder.Bidder, timeout time.Duration) *AuctionManager {
	if len(items) != config.NumAuctions {
		panic(fmt.Sprintf("Expected %d items, got %d", config.NumAuctions, len(items)))
	}

	if len(bidders) != config.NumBidders {
		panic(fmt.Sprintf("Expected %d bidders, got %d", config.NumBidders, len(bidders)))
	}

	// Creating auctions for each item
	auctions := make([]*Auction, config.NumAuctions)
	for i, auctionItem := range items {
		auctions[i] = NewAuction(i+1, auctionItem, timeout)
	}

	return &AuctionManager{
		auctions:           auctions,
		bidders:            bidders,
		results:            make([]AuctionResult, 0, config.NumAuctions),
		auctionTimeout:     timeout,
		bidProcessingDelay: config.BidProcessingTime,
	}
}

// StartSimulation runs all auctions concurrently and manages the entire simulation
func (am *AuctionManager) StartSimulation() *SimulationResult {
	fmt.Printf("🚀 Starting auction simulation with %d auctions and %d bidders...\n",
		len(am.auctions), len(am.bidders))

	am.startTime = time.Now()

	// Starting all auctions concurrently
	am.startAllAuctions()

	// Starting bidding process for all bidders
	am.startBiddingProcess()

	// Waiting for all auctions to complete
	am.waitForCompletion()

	am.endTime = time.Now()

	// Collecting and processing results
	return am.generateSimulationResult()
}

// startAllAuctions starts all 40 auctions concurrently
func (am *AuctionManager) startAllAuctions() {
	fmt.Printf("📢 Starting %d concurrent auctions...\n", len(am.auctions))

	am.firstAuctionStart = time.Now()

	for i, auction := range am.auctions {
		am.wg.Add(1)

		go func(auctionIndex int, auc *Auction) {
			defer am.wg.Done()

			fmt.Printf("🏛️  Auction %d started - Item: %s\n", auc.ID, auc.Item.Name)

			// Starting the auction
			auc.Start()

			// Waiting for auction to complete
			for !auc.IsCompleted() {
				time.Sleep(10 * time.Millisecond)
			}

			// Recording completion
			am.recordAuctionCompletion(auc)

			fmt.Printf("✅ Auction %d completed - %s\n", auc.ID, am.getAuctionSummary(auc))

		}(i, auction)
	}
}

// startBiddingProcess manages bidder interactions with all auctions
func (am *AuctionManager) startBiddingProcess() {
	fmt.Printf("👥 Starting bidding process for %d bidders...\n", len(am.bidders))

	// Giving auctions a moment to start
	time.Sleep(50 * time.Millisecond)

	for _, bidderInstance := range am.bidders {
		go am.processBidderActions(bidderInstance)
	}
}

// processBidderActions handles a single bidder's interactions with all auctions
func (am *AuctionManager) processBidderActions(b *bidder.Bidder) {
	// Each bidder evaluates all auctions and decides where to bid
	for _, auction := range am.auctions {
		// Adding processing delay to simulate real bidder thinking time
		time.Sleep(am.bidProcessingDelay)

		// Skipping if auction is already completed
		if auction.IsCompleted() {
			continue
		}

		// Bidder evaluates the item and decides whether to bid
		bid := b.PlaceBid(auction.ID, auction.Item)

		if bid != nil {
			err := auction.SubmitBid(bid)
			if err == nil {
				fmt.Printf("💰 Bidder %d bid $%.2f on Auction %d (%s)\n",
					b.ID, bid.Amount, auction.ID, auction.Item.Name)
			}
		}
	}
}

// recordAuctionCompletion safely records when an auction completes
func (am *AuctionManager) recordAuctionCompletion(auction *Auction) {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	am.completedCount++

	// Updating last auction end time
	if auction.EndTime.After(am.lastAuctionEnd) {
		am.lastAuctionEnd = auction.EndTime
	}

	// Updating bidder records if there's a winner
	result := auction.GetResult()
	if result.HasWinner() {
		for _, b := range am.bidders {
			if b.ID == *result.WinnerID {
				b.AddWonItem(result.ItemID, *result.WinningBid)
				break
			}
		}
	}
}

// waitForCompletion waits for all auctions to finish
func (am *AuctionManager) waitForCompletion() {
	fmt.Println(" Waiting for all auctions to complete...")

	// Waiting for all auction goroutines to finish
	am.wg.Wait()

	fmt.Printf(" All %d auctions completed!\n", len(am.auctions))
}

// generateSimulationResult collects and organizes all results
func (am *AuctionManager) generateSimulationResult() *SimulationResult {
	fmt.Println(" Generating simulation results...")

	// Collecting all auction results
	auctionResults := make([]AuctionResult, len(am.auctions))
	completedAuctions := 0

	for i, auction := range am.auctions {
		result := auction.GetResult()
		result.CalculateDuration()
		auctionResults[i] = result

		if result.Status == config.StatusCompleted {
			completedAuctions++
		}
	}

	// Creating simulation result
	simResult := &SimulationResult{
		TotalAuctions:     len(am.auctions),
		CompletedAuctions: completedAuctions,
		TotalBidders:      len(am.bidders),
		StartTime:         am.firstAuctionStart,
		EndTime:           am.lastAuctionEnd,
		TotalDuration:     am.lastAuctionEnd.Sub(am.firstAuctionStart),
		AuctionResults:    auctionResults,
	}

	// Calculating summary statistics
	simResult.CalculateSummary()

	return simResult
}

// getAuctionSummary returns a brief summary of an auction result
func (am *AuctionManager) getAuctionSummary(auction *Auction) string {
	result := auction.GetResult()

	if result.HasWinner() {
		return fmt.Sprintf("Winner: Bidder %d, Amount: $%.2f, Bids: %d",
			*result.WinnerID, *result.WinningBid, result.TotalBids)
	}

	return fmt.Sprintf("No winner, Bids: %d", result.TotalBids)
}

// GetLiveStatus returns current simulation status (for monitoring)
func (am *AuctionManager) GetLiveStatus() map[string]interface{} {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	activeAuctions := 0
	totalBids := 0

	for _, auction := range am.auctions {
		if auction.Status == config.StatusActive {
			activeAuctions++
		}
		result := auction.GetResult()
		totalBids += result.TotalBids
	}

	return map[string]interface{}{
		"active_auctions":    activeAuctions,
		"completed_auctions": am.completedCount,
		"total_bids":         totalBids,
		"elapsed_time":       time.Since(am.firstAuctionStart).String(),
	}
}

// PrintLiveStatus prints current simulation status to console
func (am *AuctionManager) PrintLiveStatus() {
	status := am.GetLiveStatus()
	fmt.Printf(" Status: Active: %d, Completed: %d, Total Bids: %d, Elapsed: %s\n",
		status["active_auctions"], status["completed_auctions"],
		status["total_bids"], status["elapsed_time"])
}

// GetAuctionDetails returns detailed information about a specific auction
func (am *AuctionManager) GetAuctionDetails(auctionID int) (*Auction, error) {
	if auctionID < 1 || auctionID > len(am.auctions) {
		return nil, fmt.Errorf("auction ID %d out of range [1, %d]", auctionID, len(am.auctions))
	}

	return am.auctions[auctionID-1], nil
}

// GetBidderDetails returns detailed information about a specific bidder
func (am *AuctionManager) GetBidderDetails(bidderID int) (*bidder.Bidder, error) {
	if bidderID < 1 || bidderID > len(am.bidders) {
		return nil, fmt.Errorf("bidder ID %d out of range [1, %d]", bidderID, len(am.bidders))
	}

	for _, b := range am.bidders {
		if b.ID == bidderID {
			return b, nil
		}
	}

	return nil, fmt.Errorf("bidder with ID %d not found", bidderID)
}

// ForceStopSimulation forcefully stops all running auctions
func (am *AuctionManager) ForceStopSimulation() {
	fmt.Println(" Force stopping simulation...")

	for _, auction := range am.auctions {
		if auction.Status == config.StatusActive {
			auction.mutex.Lock()
			auction.Status = config.StatusCanceled
			auction.EndTime = time.Now()
			auction.mutex.Unlock()

			// Signal closure
			select {
			case auction.closeChan <- true:
			default:
			}
		}
	}

	am.endTime = time.Now()
	fmt.Println(" Simulation force stopped!")
}
