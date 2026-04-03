package sim

// AuctionSeed derives a deterministic per-auction seed from the run seed and auction ID.
func AuctionSeed(runSeed int64, auctionID int) int64 {
	return runSeed*1000003 + int64(auctionID)
}

// BidderSeed derives a deterministic per-bidder seed from the auction seed and bidder ID.
func BidderSeed(auctionSeed int64, bidderID int) int64 {
	return auctionSeed*1000003 + int64(bidderID)
}
