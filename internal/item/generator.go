package item

import (
	"auction-simulator/internal/config"
	"fmt"
	"math/rand"
	"time"
)

//Itemcategory reprsents different types of items

type Itemcategory struct {
	Name          string
	BasePrice     float64
	PriceVariance float64
	ItemNames     []string
}

var itemCategories = []Itemcategory{
	{
		Name:          "Electronics",
		BasePrice:     500.0,
		PriceVariance: 1000.0,
		ItemNames: []string{
			"Smartphone", "Laptop", "Tablet", "Smart Watch", "Wireless Headphones",
			"Gaming Console", "Digital Camera", "Smart TV", "Bluetooth Speaker", "E-Reader",
		},
	},
	{
		Name:          "Vehicles",
		BasePrice:     15000.0,
		PriceVariance: 20000.0,
		ItemNames: []string{
			"Sedan Car", "SUV", "Motorcycle", "Electric Bike", "Truck",
			"Convertible", "Hatchback", "Sports Car", "Van", "ATV",
		},
	},
	{
		Name:          "Jewelry",
		BasePrice:     200.0,
		PriceVariance: 800.0,
		ItemNames: []string{
			"Diamond Ring", "Gold Necklace", "Silver Bracelet", "Pearl Earrings", "Ruby Pendant",
			"Emerald Ring", "Platinum Watch", "Sapphire Brooch", "Gold Chain", "Diamond Earrings",
		},
	},
	{
		Name:          "Art",
		BasePrice:     1000.0,
		PriceVariance: 5000.0,
		ItemNames: []string{
			"Oil Painting", "Sculpture", "Photography Print", "Watercolor", "Digital Art",
			"Abstract Painting", "Portrait", "Landscape Painting", "Modern Art", "Vintage Print",
		},
	},
	{
		Name:          "Collectibles",
		BasePrice:     100.0,
		PriceVariance: 400.0,
		ItemNames: []string{
			"Vintage Coin", "Comic Book", "Trading Card", "Antique Toy", "Stamp Collection",
			"Baseball Card", "Action Figure", "Vinyl Record", "Vintage Poster", "Rare Book",
		},
	},
}

// ItemGenerator handles the creation of auction items
type ItemGenerator struct {
	rand *rand.Rand
}

// NewItemGenerator creates a new item generator with a random seed
func NewItemGenerator() *ItemGenerator {
	source := rand.NewSource(time.Now().UnixNano())
	return &ItemGenerator{
		rand: rand.New(source),
	}
}

// NewItemGeneratorWithSeed creates a new item with item generator with a specific seed for reproducible results
func NewItemGeneratorWithSeed(seed int64) *ItemGenerator {
	source := rand.NewSource(seed)
	return &ItemGenerator{
		rand: rand.New(source),
	}
}

// GenerateItems creates the specified number of random auction items
func (ig *ItemGenerator) GenerateItems(count int) []*AuctionItem {
	items := make([]*AuctionItem, count)
	for i := 0; i < count; i++ {
		items[i] = ig.generateSingleItem(i + 1)
	}
	return items
}

// GenerateAuctionItems creates exactly 40 items for the auction simulation
func (ig *ItemGenerator) GenerateAuctionItems() []*AuctionItem {
	return ig.GenerateItems(config.NumAuctions)
}

// GenerateSingleItem creates a single auction with iteme with random attributes
func (ig *ItemGenerator) generateSingleItem(id int) *AuctionItem {
	//Selecting a random category
	category := itemCategories[ig.rand.Intn(len(itemCategories))]

	//Selecting a random item name from the category
	itemName := category.ItemNames[ig.rand.Intn(len(category.ItemNames))]

	//Generate base price with variance
	basePrice := category.BasePrice + (ig.rand.Float64()-0.5)*category.PriceVariance
	if basePrice < 10.0 {
		basePrice = 10.0
	}

	//Generating 20 random attributes
	var attributes [config.NumAttributes]float64
	for i := 0; i < config.NumAttributes; i++ {
		attributes[i] = ig.generateAttribute(i, category.Name)
	}

	return NewAuctionItem(id, itemName, attributes, basePrice, category.Name)
}

// generateAttribute creates a single attribute value based on attribute index and category
func (ig *ItemGenerator) generateAttribute(index int, category string) float64 {
	switch index {
	case 0:
		return ig.rand.Float64() * 100
	case 1:
		return ig.rand.Float64() * 10
	case 2:
		return ig.rand.Float64() * 100
	case 3:
		return ig.rand.Float64() * 100
	case 4:
		return ig.rand.Float64() * 100
	case 5:
		return ig.rand.Float64() * 50
	case 6:
		return ig.rand.Float64() * 10
	case 7:
		return ig.rand.Float64() * 100
	case 8:
		return ig.rand.Float64() * 100
	case 9:
		return ig.rand.Float64() * 100
	case 10:
		return ig.rand.Float64() * 100
	case 11:
		return ig.rand.Float64() * 100
	case 12:
		return ig.rand.Float64() * 100
	case 13:
		return ig.rand.Float64() * 50
	case 14:
		return ig.rand.Float64() * 100
	case 15:
		return ig.rand.Float64() * 100
	case 16:
		return ig.rand.Float64() * 100
	case 17:
		return ig.rand.Float64() * 100
	case 18:
		return ig.rand.Float64() * 100
	case 19:
		return ig.rand.Float64() * 100
	default:
		return ig.rand.Float64() * 100
	}
}

// GenerateItemsWithDetails creates items and prints their details
func (ig *ItemGenerator) GenerateItemsWithDetails(count int) []*AuctionItem {
	items := ig.GenerateItems(count)

	fmt.Printf("Generated %d auction items:\n", len(items))
	fmt.Println("----------------------------------------")

	for _, item := range items {
		fmt.Printf("ID: %d | %s | %s | Base Price: $%.2f\n",
			item.ID, item.Name, item.Category, item.BasePrice)

		fmt.Print("Attributes: [")
		for i, attr := range item.Attributes {
			if i == len(item.Attributes)-1 {
				fmt.Printf("%.1f", attr)
			} else {
				fmt.Printf("%.1f, ", attr)
			}
		}
		fmt.Println("]")
		fmt.Println("----------------------------------------")
	}

	return items
}

func GetAttributeDescription(index int) string {
	descriptions := []string{
		"Quality Score (0-100)",
		"Age/Condition (0-10, 10=newest)",
		"Rarity Score (0-100)",
		"Brand Value (0-100)",
		"Market Demand (0-100)",
		"Size/Weight Factor (0-50)",
		"Color Preference (0-10)",
		"Material Quality (0-100)",
		"Historical Significance (0-100)",
		"Authenticity Score (0-100)",
		"Functionality (0-100)",
		"Aesthetic Appeal (0-100)",
		"Investment Potential (0-100)",
		"Maintenance Cost (0-50, lower=better)",
		"Availability (0-100, lower=rarer)",
		"Technology Level (0-100)",
		"Cultural Value (0-100)",
		"Utility Score (0-100)",
		"Prestige Factor (0-100)",
		"Risk Factor (0-100, lower=better)",
	}

	if index >= 0 && index < len(descriptions) {
		return descriptions[index]
	}
	return fmt.Sprintf("Attribute %d (0-100)", index)
}
