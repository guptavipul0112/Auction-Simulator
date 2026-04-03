package sim

import (
	"sort"

	"github.com/guptavipul0112/auction-simulator/internal/domain"
)

// SelectWinner picks the winning bid using these tie-breaking rules:
//  1. Highest BidCents wins.
//  2. On tie: earliest ReceivedAt wins.
//  3. On tie: lowest BidderID wins.
//
// Returns nil when bids is empty.
func SelectWinner(bids []domain.Bid) *domain.Bid {
	if len(bids) == 0 {
		return nil
	}
	best := &bids[0]
	for i := 1; i < len(bids); i++ {
		b := &bids[i]
		if b.BidCents > best.BidCents {
			best = b
			continue
		}
		if b.BidCents < best.BidCents {
			continue
		}
		// Equal cents – earlier timestamp wins.
		if b.ReceivedAt.Before(best.ReceivedAt) {
			best = b
			continue
		}
		if b.ReceivedAt.After(best.ReceivedAt) {
			continue
		}
		// Equal timestamp – lower bidder ID wins.
		if b.BidderID < best.BidderID {
			best = b
		}
	}
	// Return a copy so callers cannot mutate the slice entry.
	winner := *best
	return &winner
}

// TopN returns up to n bids sorted by the same ranking criteria as SelectWinner
// (highest bid first, then earliest time, then lowest bidder ID).
func TopN(bids []domain.Bid, n int) []domain.Bid {
	if len(bids) == 0 {
		return nil
	}
	sorted := make([]domain.Bid, len(bids))
	copy(sorted, bids)

	sort.Slice(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.BidCents != b.BidCents {
			return a.BidCents > b.BidCents
		}
		if !a.ReceivedAt.Equal(b.ReceivedAt) {
			return a.ReceivedAt.Before(b.ReceivedAt)
		}
		return a.BidderID < b.BidderID
	})

	if n > len(sorted) {
		n = len(sorted)
	}
	return sorted[:n]
}
