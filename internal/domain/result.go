package domain

import "time"

// AuctionResult holds the outcome of a single auction.
type AuctionResult struct {
	RunID        string             `json:"run_id"`
	AuctionID    int                `json:"auction_id"`
	StartedAt    time.Time          `json:"started_at"`
	EndedAt      time.Time          `json:"ended_at"`
	EndedReason  string             `json:"ended_reason"`
	TimeoutMs    int64              `json:"timeout_ms"`
	Attributes   map[string]float64 `json:"attributes"`
	BiddersTotal int                `json:"bidders_total"`
	BidsReceived int                `json:"bids_received"`
	Winner       *Bid               `json:"winner,omitempty"`
	TopBids      []Bid              `json:"top_bids"`
}

// Summary aggregates statistics across all auctions in a run.
type Summary struct {
	TotalBids          int     `json:"total_bids"`
	AuctionsWithWinner int     `json:"auctions_with_winner"`
	AvgBidsPerAuction  float64 `json:"avg_bids_per_auction"`
	MaxBidCents        int64   `json:"max_bid_cents"`
}

// RunResult holds the top-level result for an entire simulation run.
type RunResult struct {
	RunID             string    `json:"run_id"`
	StartedAt         time.Time `json:"started_at"`
	FinishedAt        time.Time `json:"finished_at"`
	DurationMs        int64     `json:"duration_ms"`
	AuctionsTotal     int       `json:"auctions_total"`
	AuctionsCompleted int       `json:"auctions_completed"`
	AuctionTimeoutMs  int64     `json:"auction_timeout_ms"`
	Seed              int64     `json:"seed"`
	Summary           Summary   `json:"summary"`
}
