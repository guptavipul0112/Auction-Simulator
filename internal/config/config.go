package config

// Config holds all simulation parameters.
type Config struct {
	AuctionsTotal      int    `json:"auctions_total"`
	ConcurrentAuctions int    `json:"concurrent_auctions"`
	BiddersTotal       int    `json:"bidders_total"`
	AttributesCount    int    `json:"attributes_count"`
	AuctionTimeoutMs   int64  `json:"auction_timeout_ms"`
	WorkerPoolSize     int    `json:"worker_pool_size"`
	OutputBaseDir      string `json:"output_base_dir"`
	Seed               int64  `json:"seed"`
	EnableSQLite       bool   `json:"enable_sqlite"`
	GoMaxProcs         int    `json:"gomaxprocs"`
	MemoryLimitMB      int64  `json:"memory_limit_mb"`
}
