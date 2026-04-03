package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/guptavipul0112/auction-simulator/internal/app"
	"github.com/guptavipul0112/auction-simulator/internal/artifacts"
	"github.com/guptavipul0112/auction-simulator/internal/config"
	"github.com/guptavipul0112/auction-simulator/internal/domain"
	"github.com/guptavipul0112/auction-simulator/internal/obs"
	"github.com/guptavipul0112/auction-simulator/internal/sim"
)

// writeTestConfig writes a minimal config JSON to a temp file and returns the path.
func writeTestConfig(t *testing.T, overrides func(*config.Config)) string {
	t.Helper()
	outDir := t.TempDir()
	cfg := &config.Config{
		AuctionsTotal:      40,
		ConcurrentAuctions: 40,
		BiddersTotal:       100,
		AttributesCount:    20,
		AuctionTimeoutMs:   50,
		WorkerPoolSize:     8,
		OutputBaseDir:      outDir,
		Seed:               1234,
	}
	if overrides != nil {
		overrides(cfg)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	cfgDir := t.TempDir()
	path := filepath.Join(cfgDir, "config.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

// TestRunProducesAllArtifacts verifies that a full simulation run writes the
// expected number of auction files plus the run.json and config.json.
func TestRunProducesAllArtifacts(t *testing.T) {
	outDir := t.TempDir()
	cfgPath := writeTestConfig(t, func(c *config.Config) {
		c.OutputBaseDir = outDir
		c.AuctionTimeoutMs = 50
	})

	opts := app.RunOptions{
		ConfigPath: cfgPath,
		Verbose:    false,
	}

	if err := app.Run(context.Background(), opts); err != nil {
		t.Fatalf("app.Run: %v", err)
	}

	// Locate the run directory (should be the only entry in outDir).
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("read output dir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least 1 run directory, got 0")
	}
	runID := entries[0].Name()
	runDir := filepath.Join(outDir, runID)

	// Check run.json exists.
	runPath := filepath.Join(runDir, "run.json")
	if _, err := os.Stat(runPath); err != nil {
		t.Errorf("run.json missing: %v", err)
	}

	// Check config.json exists.
	configPath := filepath.Join(runDir, "config.json")
	if _, err := os.Stat(configPath); err != nil {
		t.Errorf("config.json missing: %v", err)
	}

	// Check all 40 auction files exist.
	for i := 0; i < 40; i++ {
		name := artifacts.AuctionFilename(i)
		path := filepath.Join(runDir, "auctions", name)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("auction file %s missing: %v", name, err)
		}
	}
}

// TestAuctionFilesAreValidJSON verifies that every auction file contains
// valid, schema-conformant JSON.
func TestAuctionFilesAreValidJSON(t *testing.T) {
	outDir := t.TempDir()
	cfgPath := writeTestConfig(t, func(c *config.Config) {
		c.OutputBaseDir = outDir
		c.AuctionTimeoutMs = 50
	})

	if err := app.Run(context.Background(), app.RunOptions{ConfigPath: cfgPath}); err != nil {
		t.Fatalf("app.Run: %v", err)
	}

	entries, _ := os.ReadDir(outDir)
	runDir := filepath.Join(outDir, entries[0].Name())

	for i := 0; i < 40; i++ {
		path := filepath.Join(runDir, "auctions", artifacts.AuctionFilename(i))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("reading %s: %v", path, err)
			continue
		}
		var ar domain.AuctionResult
		if err := json.Unmarshal(data, &ar); err != nil {
			t.Errorf("parsing %s: %v", path, err)
			continue
		}
		if ar.AuctionID != i {
			t.Errorf("%s: auction_id=%d want %d", path, ar.AuctionID, i)
		}
		if ar.BiddersTotal != 100 {
			t.Errorf("%s: bidders_total=%d want 100", path, ar.BiddersTotal)
		}
	}
}

// ---------------------------------------------------------------------------
// Unit tests
// ---------------------------------------------------------------------------

// TestConfigValidation checks that the validator catches common mistakes.
func TestConfigValidation(t *testing.T) {
	valid := &config.Config{
		AuctionsTotal:      40,
		ConcurrentAuctions: 40,
		BiddersTotal:       100,
		AttributesCount:    20,
		AuctionTimeoutMs:   100,
		WorkerPoolSize:     8,
		OutputBaseDir:      "outputs",
	}
	if err := config.Validate(valid); err != nil {
		t.Errorf("expected valid config to pass, got: %v", err)
	}

	bad := *valid
	bad.AuctionsTotal = 10
	if err := config.Validate(&bad); err == nil {
		t.Error("expected error for auctions_total=10")
	}

	bad2 := *valid
	bad2.WorkerPoolSize = 0
	if err := config.Validate(&bad2); err == nil {
		t.Error("expected error for worker_pool_size=0")
	}
}

// TestWinnerSelectionTieBreaking exercises the tie-breaking logic.
func TestWinnerSelectionTieBreaking(t *testing.T) {
	// Highest bid wins.
	bids := []domain.Bid{
		{BidderID: 0, BidCents: 100},
		{BidderID: 1, BidCents: 200},
	}
	w := sim.SelectWinner(bids)
	if w == nil || w.BidCents != 200 {
		t.Errorf("expected winner bid 200, got %v", w)
	}

	// Empty bids returns nil.
	if w := sim.SelectWinner(nil); w != nil {
		t.Errorf("expected nil winner for empty bids, got %v", w)
	}

	// Tie on cents: lower bidder ID wins.
	tieBids := []domain.Bid{
		{BidderID: 5, BidCents: 500},
		{BidderID: 2, BidCents: 500},
	}
	tw := sim.SelectWinner(tieBids)
	if tw == nil || tw.BidderID != 2 {
		t.Errorf("tie expected bidder 2, got %v", tw)
	}
}

// TestCollectorThreadSafety runs concurrent Adds and confirms bids are captured.
func TestCollectorThreadSafety(t *testing.T) {
	const n = 500
	c := &sim.Collector{}
	ch := make(chan struct{}, n)

	for i := 0; i < n; i++ {
		go func(id int) {
			c.Add(domain.Bid{BidderID: id, BidCents: int64(id + 1)})
			ch <- struct{}{}
		}(i)
	}
	for i := 0; i < n; i++ {
		<-ch
	}

	snap := c.Snapshot()
	if len(snap) != n {
		t.Errorf("expected %d bids, got %d", n, len(snap))
	}
}

// TestRNGDeterminism verifies that identical seeds produce identical values.
func TestRNGDeterminism(t *testing.T) {
	for i := 0; i < 10; i++ {
		s1 := sim.AuctionSeed(42, i)
		s2 := sim.AuctionSeed(42, i)
		if s1 != s2 {
			t.Errorf("auction seed not deterministic for id=%d", i)
		}
		b1 := sim.BidderSeed(s1, i)
		b2 := sim.BidderSeed(s2, i)
		if b1 != b2 {
			t.Errorf("bidder seed not deterministic for id=%d", i)
		}
	}
}

// TestLoggerCreation ensures NewLogger returns a non-nil logger.
func TestLoggerCreation(t *testing.T) {
	logger := obs.NewLogger("test-run", false)
	if logger == nil {
		t.Error("expected non-nil logger")
	}
	verbose := obs.NewLogger("test-run", true)
	if verbose == nil {
		t.Error("expected non-nil verbose logger")
	}
}

// Ensure fmt is used to avoid "imported and not used" compile error.
var _ = fmt.Sprintf
