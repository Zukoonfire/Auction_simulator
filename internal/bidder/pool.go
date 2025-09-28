package bidder

import (
	"auction-simulator/internal/config"
	"fmt"
	"math/rand"
	"time"
)

// BidderPool manages the creation and organization of bidders
type BidderPool struct {
	bidders []*Bidder
	factory *StrategyFactory
}

// NewBidderPool creates a new bidder pool
func NewBidderPool() *BidderPool {
	return &BidderPool{
		bidders: make([]*Bidder, 0, config.NumBidders),
		factory: NewStrategyFactory(),
	}
}

// CreateBidders generates all 100 bidders with diverse strategies and budgets
func (bp *BidderPool) CreateBidders() []*Bidder {
	fmt.Printf("👥 Creating %d bidders with diverse strategies...\n", config.NumBidders)

	// Using deterministic seed for reproducible results (optional)
	rand.Seed(time.Now().UnixNano())

	for i := 1; i <= config.NumBidders; i++ {
		bidder := bp.createSingleBidder(i)
		bp.bidders = append(bp.bidders, bidder)
	}

	bp.printBidderSummary()
	return bp.bidders
}

// createSingleBidder creates a single bidder with random characteristics
func (bp *BidderPool) createSingleBidder(id int) *Bidder {
	// Generating random budget (realistic range)
	budget := bp.generateBudget()

	// Generating bidder name
	name := bp.generateBidderName(id)

	// Creating random strategy
	strategy := bp.factory.CreateRandomStrategy(id, budget)

	return NewBidder(id, name, strategy, budget)
}

// generateBudget creates a realistic budget distribution
func (bp *BidderPool) generateBudget() float64 {
	// Creating a diverse budget distribution
	budgetTypes := []struct {
		min    float64
		max    float64
		weight float64
	}{
		{500, 2000, 0.3},
		{2000, 10000, 0.4},
		{10000, 50000, 0.25},
		{50000, 200000, 0.05},
	}

	// Select budget category based on weights
	r := rand.Float64()
	var cumWeight float64

	for _, bt := range budgetTypes {
		cumWeight += bt.weight
		if r <= cumWeight {
			return bt.min + rand.Float64()*(bt.max-bt.min)
		}
	}

	// Default to medium budget
	return 2000 + rand.Float64()*8000
}

// generateBidderName creates interesting bidder names
func (bp *BidderPool) generateBidderName(id int) string {
	prefixes := []string{
		"Collector", "Investor", "Enthusiast", "Dealer", "Trader",
		"Buyer", "Hunter", "Seeker", "Expert", "Specialist",
		"Curator", "Connoisseur", "Agent", "Merchant", "Patron",
	}

	suffixes := []string{
		"Alpha", "Beta", "Gamma", "Delta", "Epsilon",
		"Prime", "Elite", "Pro", "Master", "Champion",
		"Ace", "Star", "Legend", "Hero", "Titan",
		"Phoenix", "Dragon", "Eagle", "Lion", "Wolf",
	}

	prefix := prefixes[rand.Intn(len(prefixes))]
	suffix := suffixes[rand.Intn(len(suffixes))]

	return fmt.Sprintf("%s_%s_%d", prefix, suffix, id)
}

// printBidderSummary displays a summary of created bidders
func (bp *BidderPool) printBidderSummary() {
	strategyCount := make(map[string]int)
	totalBudget := 0.0
	minBudget := bp.bidders[0].Budget
	maxBudget := bp.bidders[0].Budget

	for _, bidder := range bp.bidders {
		strategyName := GetStrategyName(bidder.Strategy)
		strategyCount[strategyName]++

		totalBudget += bidder.Budget
		if bidder.Budget < minBudget {
			minBudget = bidder.Budget
		}
		if bidder.Budget > maxBudget {
			maxBudget = bidder.Budget
		}
	}

	avgBudget := totalBudget / float64(len(bp.bidders))

	fmt.Println("\n📊 BIDDER POOL SUMMARY:")
	fmt.Printf("   ├─ Total Bidders: %d\n", len(bp.bidders))
	fmt.Printf("   ├─ Average Budget: $%.2f\n", avgBudget)
	fmt.Printf("   ├─ Budget Range: $%.2f - $%.2f\n", minBudget, maxBudget)
	fmt.Printf("   └─ Total Budget Pool: $%.2f\n", totalBudget)

	fmt.Println("\n🎯 STRATEGY DISTRIBUTION:")
	for strategy, count := range strategyCount {
		percentage := float64(count) / float64(len(bp.bidders)) * 100
		fmt.Printf("   ├─ %-20s: %2d bidders (%.1f%%)\n", strategy, count, percentage)
	}
	fmt.Println()
}

// GetBidders returns the list of created bidders
func (bp *BidderPool) GetBidders() []*Bidder {
	return bp.bidders
}

// GetBidderByID returns a specific bidder by ID
func (bp *BidderPool) GetBidderByID(id int) *Bidder {
	for _, bidder := range bp.bidders {
		if bidder.ID == id {
			return bidder
		}
	}
	return nil
}

// GetBiddersByStrategy returns all bidders using a specific strategy type
func (bp *BidderPool) GetBiddersByStrategy(strategyName string) []*Bidder {
	var result []*Bidder

	for _, bidder := range bp.bidders {
		if GetStrategyName(bidder.Strategy) == strategyName {
			result = append(result, bidder)
		}
	}

	return result
}

// GetTopBiddersByBudget returns the top N bidders by budget
func (bp *BidderPool) GetTopBiddersByBudget(n int) []*Bidder {
	if n > len(bp.bidders) {
		n = len(bp.bidders)
	}

	// Create a copy and sort by budget
	bidders := make([]*Bidder, len(bp.bidders))
	copy(bidders, bp.bidders)

	// Sort by budget (descending)
	for i := 0; i < len(bidders)-1; i++ {
		for j := i + 1; j < len(bidders); j++ {
			if bidders[i].Budget < bidders[j].Budget {
				bidders[i], bidders[j] = bidders[j], bidders[i]
			}
		}
	}

	return bidders[:n]
}

// PrintBidderDetails prints detailed information about all bidders
func (bp *BidderPool) PrintBidderDetails() {
	fmt.Println("\n📋 DETAILED BIDDER INFORMATION:")
	fmt.Println("ID  | Name                    | Strategy          | Budget")
	fmt.Println("----+-------------------------+-------------------+-----------")

	for _, bidder := range bp.bidders {
		strategyName := GetStrategyName(bidder.Strategy)
		fmt.Printf("%-3d | %-23s | %-17s | $%8.2f\n",
			bidder.ID, bidder.Name, strategyName, bidder.Budget)
	}
	fmt.Println()
}
