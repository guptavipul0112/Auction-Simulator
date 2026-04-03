package config

import "fmt"

// Validate checks that required fields satisfy the expected constraints.
func Validate(cfg *Config) error {
	if cfg.AuctionsTotal != 40 {
		return fmt.Errorf("auctions_total must be 40, got %d", cfg.AuctionsTotal)
	}
	if cfg.ConcurrentAuctions != 40 {
		return fmt.Errorf("concurrent_auctions must be 40, got %d", cfg.ConcurrentAuctions)
	}
	if cfg.BiddersTotal != 100 {
		return fmt.Errorf("bidders_total must be 100, got %d", cfg.BiddersTotal)
	}
	if cfg.AttributesCount != 20 {
		return fmt.Errorf("attributes_count must be 20, got %d", cfg.AttributesCount)
	}
	if cfg.AuctionTimeoutMs <= 0 {
		return fmt.Errorf("auction_timeout_ms must be > 0, got %d", cfg.AuctionTimeoutMs)
	}
	if cfg.WorkerPoolSize <= 0 {
		return fmt.Errorf("worker_pool_size must be > 0, got %d", cfg.WorkerPoolSize)
	}
	if cfg.OutputBaseDir == "" {
		return fmt.Errorf("output_base_dir must not be empty")
	}
	return nil
}
