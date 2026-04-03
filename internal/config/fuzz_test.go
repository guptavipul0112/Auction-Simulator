package config

import (
	"os"
	"path/filepath"
	"testing"
)

// FuzzConfigLoad feeds arbitrary bytes as a config JSON to Load and verifies
// it does not panic.
func FuzzConfigLoad(f *testing.F) {
	// Seed corpus: a minimal valid config.
	f.Add([]byte(`{
		"auctions_total": 40,
		"concurrent_auctions": 40,
		"bidders_total": 100,
		"attributes_count": 20,
		"auction_timeout_ms": 100,
		"worker_pool_size": 8,
		"output_base_dir": "outputs",
		"seed": 42,
		"enable_sqlite": false,
		"gomaxprocs": 0,
		"memory_limit_mb": 0
	}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		// Write data to a temp file and try to load it.
		dir := t.TempDir()
		path := filepath.Join(dir, "config.json")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Skip("cannot write temp file")
		}
		// Must not panic regardless of input.
		cfg, err := Load(path)
		if err != nil {
			return // invalid input is fine
		}
		// Calling Validate on a loaded config must also not panic.
		_ = Validate(cfg)
	})
}
