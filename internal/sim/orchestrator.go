package sim

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/guptavipul0112/auction-simulator/internal/config"
	"github.com/guptavipul0112/auction-simulator/internal/domain"
)

// RunSimulation runs all auctions according to cfg and returns per-auction
// results and an aggregated RunResult.
func RunSimulation(
	ctx context.Context,
	cfg *config.Config,
	runID string,
	seed int64,
	logger *slog.Logger,
) ([]domain.AuctionResult, domain.RunResult, error) {
	startedAt := time.Now()

	pool := NewPool(cfg.WorkerPoolSize)
	pool.Start(ctx)

	results := make([]domain.AuctionResult, cfg.AuctionsTotal)
	var mu sync.Mutex

	g, gctx := errgroup.WithContext(ctx)
	sem := make(chan struct{}, cfg.ConcurrentAuctions)

	for i := 0; i < cfg.AuctionsTotal; i++ {
		auctionID := i
		g.Go(func() error {
			sem <- struct{}{}
			defer func() { <-sem }()

			result := RunAuction(gctx, cfg, runID, auctionID, seed, pool)

			mu.Lock()
			results[auctionID] = result
			mu.Unlock()

			logger.Info("auction completed",
				"auction_id", auctionID,
				"bids_received", result.BidsReceived,
				"has_winner", result.Winner != nil,
			)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		pool.Close()
		pool.Wait()
		return nil, domain.RunResult{}, err
	}

	pool.Close()
	pool.Wait()

	finishedAt := time.Now()

	summary := buildSummary(results)

	runResult := domain.RunResult{
		RunID:             runID,
		StartedAt:         startedAt,
		FinishedAt:        finishedAt,
		DurationMs:        finishedAt.Sub(startedAt).Milliseconds(),
		AuctionsTotal:     cfg.AuctionsTotal,
		AuctionsCompleted: len(results),
		AuctionTimeoutMs:  cfg.AuctionTimeoutMs,
		Seed:              seed,
		Summary:           summary,
	}

	return results, runResult, nil
}

func buildSummary(results []domain.AuctionResult) domain.Summary {
	var s domain.Summary
	for _, r := range results {
		s.TotalBids += r.BidsReceived
		if r.Winner != nil {
			s.AuctionsWithWinner++
			if r.Winner.BidCents > s.MaxBidCents {
				s.MaxBidCents = r.Winner.BidCents
			}
		}
	}
	if len(results) > 0 {
		s.AvgBidsPerAuction = float64(s.TotalBids) / float64(len(results))
	}
	return s
}
