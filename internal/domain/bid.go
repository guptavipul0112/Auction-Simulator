package domain

import "time"

// Attributes holds the 20 auction attributes.
type Attributes [20]float64

// Bid represents a single bid submitted by a bidder.
type Bid struct {
	BidderID   int       `json:"bidder_id"`
	BidCents   int64     `json:"bid_cents"`
	ReceivedAt time.Time `json:"received_at"`
}
