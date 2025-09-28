package config

import "time"

const (
	// Auction configuration
	NumAuctions   = 40
	NumBidders    = 100
	NumAttributes = 20

	// Timing configuration
	DefaultAuctionTimeout = 2 * time.Minute
	BidProcessingTime     = 100 * time.Millisecond

	// Resource limits
	MaxCPUUsage    = 80.0 // percentage
	MaxMemoryUsage = 1024 // MB
)

// AuctionStatus represents the current state of an auction
type AuctionStatus string

const (
	StatusPending   AuctionStatus = "PENDING"
	StatusActive    AuctionStatus = "ACTIVE"
	StatusCompleted AuctionStatus = "COMPLETED"
	StatusCanceled  AuctionStatus = "CANCELED"
)
