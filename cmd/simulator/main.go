package main

import (
	"auction-simulator/internal/auction"
	"auction-simulator/internal/bidder"
	"auction-simulator/internal/config"
	"auction-simulator/internal/item"
	"auction-simulator/internal/metrics"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	// Parse command-line flags
	var (
		outputDir      = flag.String("output", "./output", "Output directory for results")
		auctionTimeout = flag.Duration("timeout", config.DefaultAuctionTimeout, "Auction timeout duration")
		showDetails    = flag.Bool("details", false, "Show detailed bidder and item information")
		seed           = flag.Int64("seed", 0, "Random seed for reproducible results (0 = random)")
	)
	flag.Parse()

	// Printing banner
	printBanner()

	// Initializing components
	fmt.Println("🔧 Initializing auction simulation components...")

	// Creating timer and resource monitor
	timer := metrics.NewTimer()
	resourceMonitor := metrics.NewResourceMonitor()
	reporter := metrics.NewReporter(*outputDir)

	// Starting monitoring
	timer.StartSimulation()
	resourceMonitor.StartMonitoring()

	// Generating auction items
	fmt.Println("🎁 Generating auction items...")
	itemGenerator := item.NewItemGenerator()
	if *seed != 0 {
		itemGenerator = item.NewItemGeneratorWithSeed(*seed)
		fmt.Printf("🌱 Using seed: %d for reproducible results\n", *seed)
	}

	var items []*item.AuctionItem
	if *showDetails {
		items = itemGenerator.GenerateItemsWithDetails(config.NumAuctions)
	} else {
		items = itemGenerator.GenerateAuctionItems()
		fmt.Printf("✅ Generated %d auction items\n", len(items))
	}

	// Creating bidder pool
	fmt.Println("👥 Creating bidder pool...")
	bidderPool := bidder.NewBidderPool()
	bidders := bidderPool.CreateBidders()

	if *showDetails {
		bidderPool.PrintBidderDetails()
	}

	// Creating auction manager
	fmt.Println("🏛️  Setting up auction manager...")
	auctionManager := auction.NewAuctionManager(items, bidders, *auctionTimeout)

	fmt.Printf("⚙️  Configuration:\n")
	fmt.Printf("   ├─ Auctions: %d\n", config.NumAuctions)
	fmt.Printf("   ├─ Bidders: %d\n", config.NumBidders)
	fmt.Printf("   ├─ Timeout: %v\n", *auctionTimeout)
	fmt.Printf("   └─ Output Dir: %s\n", *outputDir)
	fmt.Println()

	// Recording first auction start timing
	timer.MarkFirstAuctionStart()

	// Starting the simulation
	fmt.Println("🚀 STARTING AUCTION SIMULATION")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	simResult := auctionManager.StartSimulation()

	// Recording last auction end timing
	timer.MarkLastAuctionEnd()

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("🎯 SIMULATION COMPLETED!")

	// Stopping monitoring
	resourceMonitor.StopMonitoring()
	timer.EndSimulation()

	// Generating reports
	fmt.Println("\n📊 Generating comprehensive reports...")
	timingReport := timer.GenerateTimingReport()
	resourceReport := resourceMonitor.GetResourceReport()

	err := reporter.GenerateAllReports(simResult, timingReport, resourceReport, bidders)
	if err != nil {
		log.Fatalf("❌ Failed to generate reports: %v", err)
	}

	// Printing detailed reports to console
	timer.PrintTimingReport()
	resourceMonitor.PrintResourceReport()

	// Printing final summary
	fmt.Println("\n🎊 SIMULATION COMPLETE!")
	fmt.Printf("📁 All results saved to: %s\n", reporter.GetOutputDirectory())
	fmt.Printf("⏱️  Total execution time: %v\n", timer.GetTotalDuration())
	fmt.Printf("🏆 Auction phase duration: %v\n", timer.GetAuctionPhaseDuration())

	// Exit status based on compliance
	if !resourceReport.IsCompliant() {
		fmt.Println("⚠️  Warning: Resource limits exceeded")
		os.Exit(1)
	}

	fmt.Println("✅ Simulation completed successfully!")
}

func printBanner() {
	banner := `
╔══════════════════════════════════════════════════════════════════════════════╗
║                           🏛️  AUCTION SIMULATOR 🏛️                           ║
║                                                                              ║
║  🎯 Concurrent Auction System with Intelligent Bidding                      ║
║  📊 Performance Monitoring & Resource Standardization                       ║
║  ⏱️  Precise Timing Measurement & Comprehensive Reporting                    ║
║                                                                              ║
║  📋 Configuration:                                                           ║
║     • 40 Concurrent Auctions                                                ║
║     • 100 Intelligent Bidders                                               ║
║     • 20 Attributes per Item                                                ║
║     • Real-time Resource Monitoring                                         ║
║                                                                              ║
╚══════════════════════════════════════════════════════════════════════════════╝
`
	fmt.Println(banner)
}

// handlePanic recovers from panics and provides useful error information
func handlePanic() {
	if r := recover(); r != nil {
		fmt.Printf("💥 PANIC: %v\n", r)
		fmt.Println("❌ Simulation terminated unexpectedly")
		os.Exit(1)
	}
}

func init() {
	// Setting up panic recovery
	defer handlePanic()

	// Verifying configuration
	if config.NumAuctions <= 0 || config.NumBidders <= 0 || config.NumAttributes != 20 {
		log.Fatalf("❌ Invalid configuration: auctions=%d, bidders=%d, attributes=%d",
			config.NumAuctions, config.NumBidders, config.NumAttributes)
	}

	// Setting log flags for better debugging
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

// Example usage information
func printUsage() {
	fmt.Println("🔧 USAGE EXAMPLES:")
	fmt.Println("  # Basic simulation")
	fmt.Println("  go run cmd/simulator/main.go")
	fmt.Println()
	fmt.Println("  # Custom timeout and output directory")
	fmt.Println("  go run cmd/simulator/main.go -timeout=3m -output=./results")
	fmt.Println()
	fmt.Println("  # Show detailed information")
	fmt.Println("  go run cmd/simulator/main.go -details")
	fmt.Println()
	fmt.Println("  # Reproducible results with seed")
	fmt.Println("  go run cmd/simulator/main.go -seed=12345")
	fmt.Println()
	fmt.Println("📝 FLAGS:")
	flag.PrintDefaults()
}
