package config

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
)

// Load reads a JSON config file from path and applies defaults.
func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening config file %q: %w", path, err)
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()

	cfg := &Config{}
	if err := dec.Decode(cfg); err != nil {
		return nil, fmt.Errorf("decoding config: %w", err)
	}

	applyDefaults(cfg)
	return cfg, nil
}

// applyDefaults fills in zero-value fields with sensible defaults.
func applyDefaults(cfg *Config) {
	if cfg.AuctionsTotal == 0 {
		cfg.AuctionsTotal = 40
	}
	if cfg.ConcurrentAuctions == 0 {
		cfg.ConcurrentAuctions = 40
	}
	if cfg.BiddersTotal == 0 {
		cfg.BiddersTotal = 100
	}
	if cfg.AttributesCount == 0 {
		cfg.AttributesCount = 20
	}
	if cfg.AuctionTimeoutMs == 0 {
		cfg.AuctionTimeoutMs = 100
	}
	if cfg.WorkerPoolSize == 0 {
		// Default: enough workers to handle all bidders across all concurrent
		// auctions (auctions_total * bidders_total / avg_think_slots).
		// 400 workers comfortably processes 4000 tasks within typical timeouts.
		n := 4 * runtime.NumCPU()
		if n < 400 {
			n = 400
		}
		cfg.WorkerPoolSize = n
	}
	if cfg.OutputBaseDir == "" {
		cfg.OutputBaseDir = "outputs"
	}
	if cfg.Seed == 0 {
		cfg.Seed = 42
	}
}
