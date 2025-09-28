package metrics

import (
	"auction-simulator/internal/auction"
	"auction-simulator/internal/bidder"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Reporter handles output file generation and result reporting
type Reporter struct {
	outputDir string
	timestamp string
}

// NewReporter creates a new reporter with the specified output directory
func NewReporter(outputDir string) *Reporter {
	timestamp := time.Now().Format("20060102_150405")

	// Create output directories if they don't exist
	resultsDir := filepath.Join(outputDir, "results")
	metricsDir := filepath.Join(outputDir, "metrics")

	// Ensure directories exist
	if err := os.MkdirAll(resultsDir, 0755); err != nil {
		fmt.Printf("⚠️  Warning: Could not create results directory: %v\n", err)
	}
	if err := os.MkdirAll(metricsDir, 0755); err != nil {
		fmt.Printf("⚠️  Warning: Could not create metrics directory: %v\n", err)
	}

	fmt.Printf("📁 Output directories created: %s\n", outputDir)

	return &Reporter{
		outputDir: outputDir,
		timestamp: timestamp,
	}
}

// GenerateAllReports creates all required output files
func (r *Reporter) GenerateAllReports(simResult *auction.SimulationResult, timingReport *TimingReport, resourceReport *ResourceReport, bidders []*bidder.Bidder) error {
	fmt.Println("📄 Generating output reports...")

	// Generate individual auction result files
	if err := r.generateIndividualAuctionFiles(simResult.AuctionResults); err != nil {
		return fmt.Errorf("failed to generate individual auction files: %w", err)
	}

	// Generate summary report
	if err := r.generateSummaryReport(simResult, timingReport, resourceReport); err != nil {
		return fmt.Errorf("failed to generate summary report: %w", err)
	}

	// Generate bidder analysis
	if err := r.generateBidderAnalysis(bidders, simResult.AuctionResults); err != nil {
		return fmt.Errorf("failed to generate bidder analysis: %w", err)
	}

	// Generate timing report
	if err := r.generateTimingReport(timingReport); err != nil {
		return fmt.Errorf("failed to generate timing report: %w", err)
	}

	// Generate resource report
	if err := r.generateResourceReport(resourceReport); err != nil {
		return fmt.Errorf("failed to generate resource report: %w", err)
	}

	// Generate console summary
	r.printConsoleSummary(simResult, timingReport, resourceReport)

	fmt.Println("✅ All reports generated successfully!")
	return nil
}

// generateIndividualAuctionFiles creates a separate JSON file for each auction
func (r *Reporter) generateIndividualAuctionFiles(results []auction.AuctionResult) error {
	// Ensure results directory exists
	resultsDir := filepath.Join(r.outputDir, "results")
	if err := os.MkdirAll(resultsDir, 0755); err != nil {
		return fmt.Errorf("failed to create results directory: %w", err)
	}

	for _, result := range results {
		filename := fmt.Sprintf("auction_%d.json", result.AuctionID)
		fullPath := filepath.Join(resultsDir, filename)

		file, err := os.Create(fullPath)
		if err != nil {
			return fmt.Errorf("failed to create file %s: %w", fullPath, err)
		}
		defer file.Close()

		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")

		if err := encoder.Encode(result); err != nil {
			return fmt.Errorf("failed to encode auction %d: %w", result.AuctionID, err)
		}

		fmt.Printf("📝 Generated: %s\n", filename)
	}

	return nil
}

// generateSummaryReport creates a comprehensive summary of all auctions
func (r *Reporter) generateSummaryReport(simResult *auction.SimulationResult, timingReport *TimingReport, resourceReport *ResourceReport) error {
	filename := fmt.Sprintf("simulation_summary_%s.json", r.timestamp)
	filepath := filepath.Join(r.outputDir, "results", filename)

	summaryData := map[string]interface{}{
		"simulation_info": map[string]interface{}{
			"timestamp":          r.timestamp,
			"total_auctions":     simResult.TotalAuctions,
			"completed_auctions": simResult.CompletedAuctions,
			"total_bidders":      simResult.TotalBidders,
			"start_time":         simResult.StartTime,
			"end_time":           simResult.EndTime,
			"total_duration":     simResult.TotalDuration,
		},
		"summary_statistics": simResult.Summary,
		"timing_metrics":     timingReport,
		"resource_metrics":   resourceReport,
		"auction_results":    simResult.AuctionResults,
	}

	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create summary file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(summaryData); err != nil {
		return fmt.Errorf("failed to encode summary: %w", err)
	}

	fmt.Printf("📊 Generated: %s\n", filename)
	return nil
}

// generateBidderAnalysis creates a report analyzing bidder performance
func (r *Reporter) generateBidderAnalysis(bidders []*bidder.Bidder, results []auction.AuctionResult) error {
	filename := fmt.Sprintf("bidder_analysis_%s.json", r.timestamp)
	filepath := filepath.Join(r.outputDir, "results", filename)

	// Calculate bidder statistics
	bidderStats := make([]map[string]interface{}, len(bidders))

	for i, b := range bidders {
		// Count bids placed by this bidder across all auctions
		bidsPlaced := 0
		totalBidAmount := 0.0

		for _, result := range results {
			for _, bid := range result.Bids {
				if bid.BidderID == b.ID {
					bidsPlaced++
					totalBidAmount += bid.Amount
				}
			}
		}

		// Calculate averages with NaN protection
		avgBidAmount := 0.0
		if bidsPlaced > 0 {
			avgBidAmount = totalBidAmount / float64(bidsPlaced)
		}

		// Calculate success rate with NaN protection
		successRate := 0.0
		if bidsPlaced > 0 {
			successRate = (float64(len(b.WonItems)) / float64(bidsPlaced)) * 100
		}

		// Calculate budget utilization with NaN protection
		budgetUtilization := 0.0
		if b.Budget > 0 {
			budgetUtilization = (b.TotalSpent / b.Budget) * 100
		}

		// Ensure no NaN or Inf values
		if isNaNOrInf(avgBidAmount) {
			avgBidAmount = 0.0
		}
		if isNaNOrInf(successRate) {
			successRate = 0.0
		}
		if isNaNOrInf(budgetUtilization) {
			budgetUtilization = 0.0
		}

		bidderStats[i] = map[string]interface{}{
			"bidder_id":          b.ID,
			"bidder_name":        b.Name,
			"strategy":           bidder.GetStrategyName(b.Strategy),
			"budget":             b.Budget,
			"total_spent":        b.TotalSpent,
			"items_won":          len(b.WonItems),
			"won_item_ids":       b.WonItems,
			"bids_placed":        bidsPlaced,
			"total_bid_amount":   totalBidAmount,
			"avg_bid_amount":     avgBidAmount,
			"success_rate":       successRate,
			"budget_utilization": budgetUtilization,
		}
	}

	// Sort by items won (descending)
	sort.Slice(bidderStats, func(i, j int) bool {
		return bidderStats[i]["items_won"].(int) > bidderStats[j]["items_won"].(int)
	})

	analysisData := map[string]interface{}{
		"timestamp":      r.timestamp,
		"total_bidders":  len(bidders),
		"bidder_stats":   bidderStats,
		"top_performers": bidderStats[:min(10, len(bidderStats))], // Top 10 performers
	}

	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create bidder analysis file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(analysisData); err != nil {
		return fmt.Errorf("failed to encode bidder analysis: %w", err)
	}

	fmt.Printf("👥 Generated: %s\n", filename)
	return nil
}

// generateTimingReport creates a detailed timing metrics file
func (r *Reporter) generateTimingReport(timingReport *TimingReport) error {
	filename := fmt.Sprintf("timing_metrics_%s.json", r.timestamp)
	filepath := filepath.Join(r.outputDir, "metrics", filename)

	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create timing report file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(timingReport); err != nil {
		return fmt.Errorf("failed to encode timing report: %w", err)
	}

	fmt.Printf("⏱️  Generated: %s\n", filename)
	return nil
}

// generateResourceReport creates a detailed resource usage file
func (r *Reporter) generateResourceReport(resourceReport *ResourceReport) error {
	filename := fmt.Sprintf("resource_metrics_%s.json", r.timestamp)
	filepath := filepath.Join(r.outputDir, "metrics", filename)

	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create resource report file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(resourceReport); err != nil {
		return fmt.Errorf("failed to encode resource report: %w", err)
	}

	fmt.Printf("🖥️  Generated: %s\n", filename)
	return nil
}

// printConsoleSummary prints a comprehensive summary to the console
func (r *Reporter) printConsoleSummary(simResult *auction.SimulationResult, timingReport *TimingReport, resourceReport *ResourceReport) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🎯 AUCTION SIMULATION SUMMARY")
	fmt.Println(strings.Repeat("=", 80))

	// Basic statistics
	fmt.Printf("📊 SIMULATION OVERVIEW:\n")
	fmt.Printf("   ├─ Total Auctions:         %d\n", simResult.TotalAuctions)
	fmt.Printf("   ├─ Completed Auctions:     %d\n", simResult.CompletedAuctions)
	fmt.Printf("   ├─ Total Bidders:          %d\n", simResult.TotalBidders)
	fmt.Printf("   ├─ Success Rate:           %.1f%%\n", float64(simResult.CompletedAuctions)/float64(simResult.TotalAuctions)*100)
	fmt.Printf("   └─ Simulation Duration:    %v\n", simResult.TotalDuration)
	fmt.Println()

	// Auction results
	fmt.Printf("🏆 AUCTION RESULTS:\n")
	fmt.Printf("   ├─ Total Bids:             %d\n", simResult.Summary.TotalBids)
	fmt.Printf("   ├─ Auctions with Bids:     %d\n", simResult.Summary.AuctionsWithBids)
	fmt.Printf("   ├─ Auctions without Bids:  %d\n", simResult.Summary.AuctionsWithoutBids)
	fmt.Printf("   ├─ Average Winning Bid:    $%.2f\n", simResult.Summary.AverageWinningBid)
	fmt.Printf("   ├─ Highest Winning Bid:    $%.2f\n", simResult.Summary.HighestWinningBid)
	fmt.Printf("   ├─ Lowest Winning Bid:     $%.2f\n", simResult.Summary.LowestWinningBid)
	fmt.Printf("   └─ Total Revenue:          $%.2f\n", simResult.Summary.TotalRevenue)
	fmt.Println()

	// Timing performance
	fmt.Printf("⏱️  TIMING PERFORMANCE:\n")
	fmt.Printf("   ├─ First Auction Start:    %s\n", timingReport.FirstAuctionStart.Format("15:04:05.000"))
	fmt.Printf("   ├─ Last Auction End:       %s\n", timingReport.LastAuctionEnd.Format("15:04:05.000"))
	fmt.Printf("   ├─ Auction Phase Duration: %v\n", timingReport.AuctionPhaseDuration)
	fmt.Printf("   └─ Total Duration:         %v\n", timingReport.TotalDuration)
	fmt.Println()

	// Resource usage
	fmt.Printf("🖥️  RESOURCE USAGE:\n")
	fmt.Printf("   ├─ Peak CPU Usage:         %.1f%% (limit: %.1f%%)\n", resourceReport.MaxCPUUsage, resourceReport.MaxCPUPercent)
	fmt.Printf("   ├─ Peak Memory Usage:      %.1f MB (limit: %.1f MB)\n", resourceReport.PeakMemoryUsage, resourceReport.MaxMemoryMB)
	fmt.Printf("   ├─ Average CPU Usage:      %.1f%%\n", resourceReport.AvgCPUUsage)
	fmt.Printf("   ├─ Average Memory Usage:   %.1f MB\n", resourceReport.AvgMemoryUsage)
	fmt.Printf("   └─ Resource Compliance:    ")

	if resourceReport.IsCompliant() {
		fmt.Printf("✅ PASSED\n")
	} else {
		fmt.Printf("❌ FAILED (Score: %.2f)\n", resourceReport.GetComplianceScore())
	}

	fmt.Println()
	fmt.Printf("📁 OUTPUT FILES LOCATION: %s\n", r.outputDir)
	fmt.Println(strings.Repeat("=", 80))
}

// GetOutputDirectory returns the output directory path
func (r *Reporter) GetOutputDirectory() string {
	return r.outputDir
}

// GetTimestamp returns the reporter's timestamp
func (r *Reporter) GetTimestamp() string {
	return r.timestamp
}

// Helper function for min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Helper function to check for NaN or Inf values
func isNaNOrInf(f float64) bool {
	return math.IsNaN(f) || math.IsInf(f, 0)
}
