package bidder

import (
	"auction-simulator/internal/item"
	"math"
	"math/rand"
	"strings"
	"time"
)

// ConservativeStrategy:-Bids carefully on high-quality, low-risk items
type ConservativeStrategy struct {
	MaxBudgetPerItem float64
	QualityThreshold float64
	RiskTolerance    float64
	rand             *rand.Rand
}

func NewConservativeStrategy(maxBudget, qualityThreshold, riskTolerance float64) *ConservativeStrategy {
	return &ConservativeStrategy{
		MaxBudgetPerItem: maxBudget,
		QualityThreshold: qualityThreshold,
		RiskTolerance:    riskTolerance,
		rand:             rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (cs *ConservativeStrategy) ShouldBid(item *item.AuctionItem) bool {
	quality := item.Attributes[0]
	riskFactor := item.Attributes[19]

	return quality >= cs.QualityThreshold && riskFactor <= cs.RiskTolerance
}

func (cs *ConservativeStrategy) CalculateBidAmount(item *item.AuctionItem) float64 {
	basePrice := item.BasePrice
	quality := item.Attributes[0]
	authenticity := item.Attributes[9]

	// Conservative bidders bid slightly above base price for quality items
	multiplier := 1.0 + (quality/100)*0.3 + (authenticity/100)*0.2
	bidAmount := basePrice * multiplier

	if bidAmount > cs.MaxBudgetPerItem {
		bidAmount = cs.MaxBudgetPerItem
	}

	variance := (cs.rand.Float64() - 0.5) * 0.1
	return bidAmount * (1 + variance)
}

// AggressiveStrategy - Bids high on rare and prestigious items
type AggressiveStrategy struct {
	MaxBudgetPerItem  float64
	RarityThreshold   float64
	PrestigeThreshold float64
	rand              *rand.Rand
}

func NewAggressiveStrategy(maxBudget, rarityThreshold, prestigeThreshold float64) *AggressiveStrategy {
	return &AggressiveStrategy{
		MaxBudgetPerItem:  maxBudget,
		RarityThreshold:   rarityThreshold,
		PrestigeThreshold: prestigeThreshold,
		rand:              rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (as *AggressiveStrategy) ShouldBid(item *item.AuctionItem) bool {
	rarity := item.Attributes[2]
	prestige := item.Attributes[18]

	return rarity >= as.RarityThreshold || prestige >= as.PrestigeThreshold
}

func (as *AggressiveStrategy) CalculateBidAmount(item *item.AuctionItem) float64 {
	basePrice := item.BasePrice
	rarity := item.Attributes[2]
	prestige := item.Attributes[18]
	investment := item.Attributes[12]

	// Aggressive bidders pay premium for rare/prestigious items
	multiplier := 1.5 + (rarity/100)*0.8 + (prestige/100)*0.6 + (investment/100)*0.4
	bidAmount := basePrice * multiplier

	if bidAmount > as.MaxBudgetPerItem {
		bidAmount = as.MaxBudgetPerItem
	}

	variance := (as.rand.Float64() - 0.5) * 0.3
	return bidAmount * (1 + variance)
}

// CategorySpecialistStrategy - Only bids on specific item categories
type CategorySpecialistStrategy struct {
	PreferredCategories []string
	MaxBudgetPerItem    float64
	ExpertiseBonus      float64
	rand                *rand.Rand
}

func NewCategorySpecialistStrategy(categories []string, maxBudget, expertiseBonus float64) *CategorySpecialistStrategy {
	return &CategorySpecialistStrategy{
		PreferredCategories: categories,
		MaxBudgetPerItem:    maxBudget,
		ExpertiseBonus:      expertiseBonus,
		rand:                rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (css *CategorySpecialistStrategy) ShouldBid(item *item.AuctionItem) bool {
	for _, category := range css.PreferredCategories {
		if strings.EqualFold(item.Category, category) {
			// Specialists bid more often in their category
			return css.rand.Float64() < 0.8
		}
	}
	return false
}

func (css *CategorySpecialistStrategy) CalculateBidAmount(item *item.AuctionItem) float64 {
	basePrice := item.BasePrice
	quality := item.Attributes[0]
	brandValue := item.Attributes[3]
	marketDemand := item.Attributes[4]

	// Specialists can evaluate items better in their category
	multiplier := 1.2 + css.ExpertiseBonus + (quality/100)*0.4 + (brandValue/100)*0.3 + (marketDemand/100)*0.2
	bidAmount := basePrice * multiplier

	if bidAmount > css.MaxBudgetPerItem {
		bidAmount = css.MaxBudgetPerItem
	}

	variance := (css.rand.Float64() - 0.5) * 0.1
	return bidAmount * (1 + variance)
}

// RandomStrategy - Bids randomly on random items
type RandomStrategy struct {
	MaxBudgetPerItem float64
	BidProbability   float64
	rand             *rand.Rand
}

func NewRandomStrategy(maxBudget, bidProbability float64) *RandomStrategy {
	return &RandomStrategy{
		MaxBudgetPerItem: maxBudget,
		BidProbability:   bidProbability,
		rand:             rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (rs *RandomStrategy) ShouldBid(item *item.AuctionItem) bool {
	return rs.rand.Float64() < rs.BidProbability
}

func (rs *RandomStrategy) CalculateBidAmount(item *item.AuctionItem) float64 {
	basePrice := item.BasePrice

	// Random bidders use simple logic: base price + random multiplier
	multiplier := 0.8 + rs.rand.Float64()*0.8
	bidAmount := basePrice * multiplier

	if bidAmount > rs.MaxBudgetPerItem {
		bidAmount = rs.MaxBudgetPerItem
	}

	return bidAmount
}

// ValueInvestorStrategy - Looks for undervalued items with high investment potential
type ValueInvestorStrategy struct {
	MaxBudgetPerItem    float64
	InvestmentThreshold float64
	MaxRiskTolerance    float64
	ValueThreshold      float64
	rand                *rand.Rand
}

func NewValueInvestorStrategy(maxBudget, investmentThreshold, maxRisk, valueThreshold float64) *ValueInvestorStrategy {
	return &ValueInvestorStrategy{
		MaxBudgetPerItem:    maxBudget,
		InvestmentThreshold: investmentThreshold,
		MaxRiskTolerance:    maxRisk,
		ValueThreshold:      valueThreshold,
		rand:                rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (vis *ValueInvestorStrategy) ShouldBid(item *item.AuctionItem) bool {
	investment := item.Attributes[12]
	risk := item.Attributes[19]
	quality := item.Attributes[0]

	// Look for high investment potential, low risk, good quality
	valueScore := investment + quality - risk

	return investment >= vis.InvestmentThreshold &&
		risk <= vis.MaxRiskTolerance &&
		valueScore >= vis.ValueThreshold
}

func (vis *ValueInvestorStrategy) CalculateBidAmount(item *item.AuctionItem) float64 {
	basePrice := item.BasePrice
	investment := item.Attributes[12]
	quality := item.Attributes[0]
	risk := item.Attributes[19]
	authenticity := item.Attributes[9]

	// Value investors calculate intrinsic value
	intrinsicValue := basePrice * (1 + (investment/100)*0.5 + (quality/100)*0.3 + (authenticity/100)*0.2 - (risk/100)*0.3)

	// Bid slightly below intrinsic value for margin of safety
	bidAmount := intrinsicValue * 0.85

	if bidAmount > vis.MaxBudgetPerItem {
		bidAmount = vis.MaxBudgetPerItem
	}

	// Value investors have low variance
	variance := (vis.rand.Float64() - 0.5) * 0.05
	return math.Max(bidAmount*(1+variance), basePrice*0.5)
}

// ImpulseBuyerStrategy - Bids quickly on items that catch their attention
type ImpulseBuyerStrategy struct {
	MaxBudgetPerItem   float64
	AttentionThreshold float64
	ImpulseMultiplier  float64
	rand               *rand.Rand
}

func NewImpulseBuyerStrategy(maxBudget, attentionThreshold, impulseMultiplier float64) *ImpulseBuyerStrategy {
	return &ImpulseBuyerStrategy{
		MaxBudgetPerItem:   maxBudget,
		AttentionThreshold: attentionThreshold,
		ImpulseMultiplier:  impulseMultiplier,
		rand:               rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (ibs *ImpulseBuyerStrategy) ShouldBid(item *item.AuctionItem) bool {
	aesthetic := item.Attributes[11] // Aesthetic Appeal
	prestige := item.Attributes[18]  // Prestige Factor

	attentionScore := (aesthetic + prestige) / 2
	return attentionScore >= ibs.AttentionThreshold
}

func (ibs *ImpulseBuyerStrategy) CalculateBidAmount(item *item.AuctionItem) float64 {
	basePrice := item.BasePrice
	aesthetic := item.Attributes[11]
	prestige := item.Attributes[18]

	// Impulse buyers overpay for appealing items
	emotionalMultiplier := 1.0 + (aesthetic/100)*ibs.ImpulseMultiplier + (prestige/100)*ibs.ImpulseMultiplier
	bidAmount := basePrice * emotionalMultiplier

	if bidAmount > ibs.MaxBudgetPerItem {
		bidAmount = ibs.MaxBudgetPerItem
	}

	// High variance due to emotional decision making
	variance := (ibs.rand.Float64() - 0.5) * 0.4
	return bidAmount * (1 + variance)
}

// StrategyFactory creates different types of strategies
type StrategyFactory struct {
	rand *rand.Rand
}

func NewStrategyFactory() *StrategyFactory {
	return &StrategyFactory{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// CreateRandomStrategy creates a random strategy for a bidder
func (sf *StrategyFactory) CreateRandomStrategy(bidderID int, budget float64) BiddingStrategy {
	strategies := []int{0, 1, 2, 3, 4, 5} // 6 different strategy types
	strategyType := strategies[sf.rand.Intn(len(strategies))]

	maxBudgetPerItem := budget * (0.1 + sf.rand.Float64()*0.4) // 10-50% of total budget per item

	switch strategyType {
	case 0:
		return NewConservativeStrategy(maxBudgetPerItem, 60+sf.rand.Float64()*30, 30+sf.rand.Float64()*20)
	case 1:
		return NewAggressiveStrategy(maxBudgetPerItem, 50+sf.rand.Float64()*40, 60+sf.rand.Float64()*30)
	case 2:
		categories := [][]string{
			{"Electronics"}, {"Vehicles"}, {"Jewelry"}, {"Art"}, {"Collectibles"},
			{"Electronics", "Art"}, {"Vehicles", "Collectibles"},
		}
		selectedCategories := categories[sf.rand.Intn(len(categories))]
		return NewCategorySpecialistStrategy(selectedCategories, maxBudgetPerItem, sf.rand.Float64()*0.3)
	case 3:
		return NewRandomStrategy(maxBudgetPerItem, 0.2+sf.rand.Float64()*0.4)
	case 4:
		return NewValueInvestorStrategy(maxBudgetPerItem, 60+sf.rand.Float64()*30, 40+sf.rand.Float64()*20, 120+sf.rand.Float64()*60)
	case 5:
		return NewImpulseBuyerStrategy(maxBudgetPerItem, 60+sf.rand.Float64()*30, 0.3+sf.rand.Float64()*0.4)
	default:
		return NewRandomStrategy(maxBudgetPerItem, 0.3)
	}
}

// GetStrategyName returns a human-readable name for debugging
func GetStrategyName(strategy BiddingStrategy) string {
	switch strategy.(type) {
	case *ConservativeStrategy:
		return "Conservative"
	case *AggressiveStrategy:
		return "Aggressive"
	case *CategorySpecialistStrategy:
		return "Category Specialist"
	case *RandomStrategy:
		return "Random"
	case *ValueInvestorStrategy:
		return "Value Investor"
	case *ImpulseBuyerStrategy:
		return "Impulse Buyer"
	default:
		return "Unknown"
	}
}
