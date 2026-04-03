package sim

import (
	"sync"

	"github.com/guptavipul0112/auction-simulator/internal/domain"
)

// Collector is a thread-safe accumulator of bids for a single auction.
type Collector struct {
	mu   sync.Mutex
	bids []domain.Bid
}

// Add appends a bid to the collector in a thread-safe manner.
func (c *Collector) Add(b domain.Bid) {
	c.mu.Lock()
	c.bids = append(c.bids, b)
	c.mu.Unlock()
}

// Snapshot returns a copy of all bids collected so far.
func (c *Collector) Snapshot() []domain.Bid {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.bids) == 0 {
		return nil
	}
	out := make([]domain.Bid, len(c.bids))
	copy(out, c.bids)
	return out
}
