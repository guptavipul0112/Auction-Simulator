package sim

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/guptavipul0112/auction-simulator/internal/config"
	"github.com/guptavipul0112/auction-simulator/internal/domain"
)

// generateAttributes produces 20 random attribute values in [1.0, 100.0].
func generateAttributes(rng *rand.Rand) domain.Attributes {
	var attrs domain.Attributes
	for i := range attrs {
		attrs[i] = 1.0 + rng.Float64()*99.0 // [1.0, 100.0)
	}
	return attrs
}

// RunAuction executes a single auction and returns its result.
func RunAuction(
	ctx context.Context,
	cfg *config.Config,
	runID string,
	auctionID int,
	runSeed int64,
	pool *Pool,
) domain.AuctionResult {
	auctionSeed := AuctionSeed(runSeed, auctionID)
	//nolint:gosec // deterministic simulation, not cryptographic
	rng := rand.New(rand.NewSource(auctionSeed))

	attrs := generateAttributes(rng)

	// Create a timeout context for this auction.
	auctionCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.AuctionTimeoutMs)*time.Millisecond)
	defer cancel()

	startedAt := time.Now()
	collector := &Collector{}

	// Submit one task per bidder.
	for bidderID := 0; bidderID < cfg.BiddersTotal; bidderID++ {
		pool.Submit(BidderTask{
			AuctionID:  auctionID,
			BidderID:   bidderID,
			Attributes: attrs,
			Seed:       BidderSeed(auctionSeed, bidderID),
			Ctx:        auctionCtx,
			Collector:  collector,
		})
	}

	// Block until the auction timeout fires.
	<-auctionCtx.Done()
	endedAt := time.Now()

	bids := collector.Snapshot()
	winner := SelectWinner(bids)
	top := TopN(bids, 5)

	// Build a named attributes map.
	attrsMap := make(map[string]float64, cfg.AttributesCount)
	for i, v := range attrs {
		attrsMap[fmt.Sprintf("attr_%02d", i)] = v
	}

	return domain.AuctionResult{
		RunID:        runID,
		AuctionID:    auctionID,
		StartedAt:    startedAt,
		EndedAt:      endedAt,
		EndedReason:  "timeout",
		TimeoutMs:    cfg.AuctionTimeoutMs,
		Attributes:   attrsMap,
		BiddersTotal: cfg.BiddersTotal,
		BidsReceived: len(bids),
		Winner:       winner,
		TopBids:      top,
	}
}
