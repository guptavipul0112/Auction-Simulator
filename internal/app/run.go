package app

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/guptavipul0112/auction-simulator/internal/artifacts"
	"github.com/guptavipul0112/auction-simulator/internal/config"
	"github.com/guptavipul0112/auction-simulator/internal/domain"
	"github.com/guptavipul0112/auction-simulator/internal/obs"
	"github.com/guptavipul0112/auction-simulator/internal/resources"
	"github.com/guptavipul0112/auction-simulator/internal/sim"
	"github.com/guptavipul0112/auction-simulator/internal/store"
)

// RunOptions controls optional diagnostic features for a simulation run.
type RunOptions struct {
	ConfigPath   string
	SeedOverride int64
	HasSeedFlag  bool
	CPUProfile   bool // write cpu.pprof to diagnostics dir
	Trace        bool // write trace.out to diagnostics dir
	WriteMetrics bool
	Verbose      bool
}

// Run is the top-level entry point that wires together all subsystems and
// executes a full simulation run.
func Run(ctx context.Context, opts RunOptions) error {
	// 1. Load and validate config.
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	if err := config.Validate(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// 2. Apply seed override if the flag was explicitly provided.
	if opts.HasSeedFlag {
		cfg.Seed = opts.SeedOverride
	}

	// 3. Apply resource limits (GOMAXPROCS / memory).
	resources.Apply(cfg.GoMaxProcs, cfg.MemoryLimitMB)

	// 4. Generate a sortable, seed-tagged run ID.
	runID := generateRunID(cfg.Seed)

	// 5. Create output directory tree.
	if err := artifacts.Setup(cfg.OutputBaseDir, runID); err != nil {
		return fmt.Errorf("setting up output dirs: %w", err)
	}

	// 6. Initialise structured logger.
	logger := obs.NewLogger(runID, opts.Verbose)
	logger.Info("simulation starting",
		"run_id", runID,
		"seed", cfg.Seed,
		"auctions_total", cfg.AuctionsTotal,
		"worker_pool_size", cfg.WorkerPoolSize,
		"auction_timeout_ms", cfg.AuctionTimeoutMs,
	)

	// 7. Start optional CPU profiler — path is inside the diagnostics dir.
	cpuProfilePath := ""
	if opts.CPUProfile {
		cpuProfilePath = artifacts.CPUProfilePath(cfg.OutputBaseDir, runID)
	}
	cpuProfiler, err := obs.StartCPUProfile(cpuProfilePath)
	if err != nil {
		return fmt.Errorf("starting cpu profile: %w", err)
	}
	defer cpuProfiler.Stop()

	// 8. Start optional execution trace — path is inside the diagnostics dir.
	tracePath := ""
	if opts.Trace {
		tracePath = artifacts.TracePath(cfg.OutputBaseDir, runID)
	}
	tracer, err := obs.StartTrace(tracePath)
	if err != nil {
		return fmt.Errorf("starting trace: %w", err)
	}
	defer tracer.Stop()

	// 9. Initialise result store.
	rs, err := newStore(ctx, cfg, runID, logger)
	if err != nil {
		return err
	}
	defer rs.Close()

	// 10. Run all auctions.
	auctionResults, runResult, err := sim.RunSimulation(ctx, cfg, runID, cfg.Seed, logger)
	if err != nil {
		return fmt.Errorf("running simulation: %w", err)
	}

	// 11. Write per-auction JSON files.
	for _, ar := range auctionResults {
		if err := artifacts.WriteAuction(cfg.OutputBaseDir, runID, ar); err != nil {
			return fmt.Errorf("writing auction %d: %w", ar.AuctionID, err)
		}
	}

	// 12. Write run summary and effective config.
	if err := artifacts.WriteRun(cfg.OutputBaseDir, runID, runResult); err != nil {
		return fmt.Errorf("writing run result: %w", err)
	}
	if err := artifacts.WriteConfig(cfg.OutputBaseDir, runID, cfg); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	// 13. Persist to store (SQLite or no-op FileStore).
	for _, ar := range auctionResults {
		if err := rs.SaveAuction(ctx, ar); err != nil {
			logger.Warn("failed to save auction to store", "auction_id", ar.AuctionID, "error", err)
		}
	}
	if err := rs.SaveRun(ctx, runResult); err != nil {
		logger.Warn("failed to save run to store", "error", err)
	}

	// 14. Optionally capture a runtime metrics snapshot.
	if opts.WriteMetrics {
		metricsPath := artifacts.MetricsPath(cfg.OutputBaseDir, runID)
		if err := obs.WriteRuntimeMetrics(metricsPath); err != nil {
			logger.Warn("failed to write runtime metrics", "error", err)
		} else {
			logger.Info("runtime metrics written", "path", metricsPath)
		}
	}

	// 15. Stop profiling/trace (deferred above; calling Stop again is a no-op).
	tracer.Stop()
	cpuProfiler.Stop()

	// 16. Log final summary.
	logFinalSummary(logger, runResult, cfg.OutputBaseDir, runID)

	return nil
}

// newStore creates and returns the appropriate ResultStore based on config.
func newStore(ctx context.Context, cfg *config.Config, runID string, logger *slog.Logger) (store.ResultStore, error) {
	if cfg.EnableSQLite {
		dbPath := filepath.Join(cfg.OutputBaseDir, runID, "results.db")
		sqliteStore, err := store.NewSQLiteStore(dbPath)
		if err != nil {
			return nil, fmt.Errorf("opening sqlite store: %w", err)
		}
		logger.Info("sqlite persistence enabled", "path", dbPath)
		return sqliteStore, nil
	}
	return store.FileStore{}, nil
}

func logFinalSummary(logger *slog.Logger, r domain.RunResult, baseDir, runID string) {
	logger.Info("simulation finished",
		"duration_ms", r.DurationMs,
		"auctions_completed", r.AuctionsCompleted,
		"total_bids", r.Summary.TotalBids,
		"auctions_with_winner", r.Summary.AuctionsWithWinner,
		"avg_bids_per_auction", fmt.Sprintf("%.2f", r.Summary.AvgBidsPerAuction),
		"max_bid_cents", r.Summary.MaxBidCents,
		"output_dir", filepath.Join(baseDir, runID),
	)
}

// generateRunID builds a sortable, seed-tagged run identifier.
func generateRunID(seed int64) string {
	ts := time.Now().UTC().Format("20060102_150405")
	seedHex := fmt.Sprintf("%06x", uint32(seed)&0xFFFFFF)
	return fmt.Sprintf("run_%s_%s", ts, seedHex)
}
