package sim

import (
	"context"
	"math/rand"
	"time"

	"github.com/guptavipul0112/auction-simulator/internal/domain"
)

// BidderTask encapsulates everything a bidder worker needs to simulate a bid.
type BidderTask struct {
	AuctionID  int
	BidderID   int
	Attributes domain.Attributes
	Seed       int64
	Ctx        context.Context
	Collector  *Collector
}

// ExecuteBidder simulates a single bidder's decision process and optionally
// submits a bid.
func ExecuteBidder(task BidderTask) {
	// Early exit if the auction context is already done.
	select {
	case <-task.Ctx.Done():
		return
	default:
	}

	// Each bidder gets its own deterministic RNG.
	//nolint:gosec // deterministic simulation, not cryptographic
	rng := rand.New(rand.NewSource(task.Seed))

	// 70 % chance of responding.
	if rng.Float64() > 0.70 {
		return
	}

	// Think time: uniform 1–50 ms.
	thinkMs := 1 + rng.Intn(50)
	thinkDur := time.Duration(thinkMs) * time.Millisecond

	// Sleep with context awareness.
	select {
	case <-task.Ctx.Done():
		return
	case <-time.After(thinkDur):
	}

	// Re-check ctx after sleep.
	select {
	case <-task.Ctx.Done():
		return
	default:
	}

	// Calculate bid: weighted sum of attributes * random multiplier.
	var bidValue float64
	for _, attr := range task.Attributes {
		weight := rng.Float64() // [0, 1)
		bidValue += attr * weight
	}
	// Scale to cents; ensure minimum 1 cent.
	bidCents := int64(bidValue * 100)
	if bidCents < 1 {
		bidCents = 1
	}

	task.Collector.Add(domain.Bid{
		BidderID:   task.BidderID,
		BidCents:   bidCents,
		ReceivedAt: time.Now(),
	})
}
