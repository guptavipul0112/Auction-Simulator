package store

import (
	"context"
	"database/sql"
	"fmt"

	// Register the modernc sqlite driver.
	_ "modernc.org/sqlite"

	"github.com/guptavipul0112/auction-simulator/internal/domain"
)

// ResultStore is the interface for persisting auction results.
type ResultStore interface {
	SaveAuction(ctx context.Context, r domain.AuctionResult) error
	SaveRun(ctx context.Context, r domain.RunResult) error
	Close() error
}

// ----------------------------------------------------------------------------
// FileStore – no-op implementation (artifacts writer handles files).
// ----------------------------------------------------------------------------

// FileStore satisfies ResultStore but performs no operations; actual file
// writing is handled by the artifacts package.
type FileStore struct{}

func (FileStore) SaveAuction(_ context.Context, _ domain.AuctionResult) error { return nil }
func (FileStore) SaveRun(_ context.Context, _ domain.RunResult) error         { return nil }
func (FileStore) Close() error                                                { return nil }

// ----------------------------------------------------------------------------
// SQLiteStore – persists results to an SQLite database.
// ----------------------------------------------------------------------------

// SQLiteStore persists results to a SQLite database using modernc.org/sqlite
// (pure Go, no CGo required).
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore opens (or creates) the SQLite database at path and runs the
// schema migrations.
func NewSQLiteStore(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("opening sqlite db at %q: %w", path, err)
	}

	// Enable WAL for better concurrent write throughput.
	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		db.Close()
		return nil, fmt.Errorf("enabling WAL: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("running migrations: %w", err)
	}
	return &SQLiteStore{db: db}, nil
}

func migrate(db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS runs (
    run_id             TEXT PRIMARY KEY,
    started_at         TEXT NOT NULL,
    finished_at        TEXT NOT NULL,
    duration_ms        INTEGER NOT NULL,
    auctions_total     INTEGER NOT NULL,
    auctions_completed INTEGER NOT NULL,
    seed               INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS auction_results (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id           TEXT NOT NULL,
    auction_id       INTEGER NOT NULL,
    started_at       TEXT NOT NULL,
    ended_at         TEXT NOT NULL,
    bids_received    INTEGER NOT NULL,
    winner_bidder_id INTEGER,
    winner_bid_cents INTEGER,
    UNIQUE(run_id, auction_id)
);
`
	_, err := db.Exec(schema)
	return err
}

// SaveAuction persists a single auction result.
func (s *SQLiteStore) SaveAuction(ctx context.Context, r domain.AuctionResult) error {
	var winnerBidderID *int
	var winnerBidCents *int64
	if r.Winner != nil {
		winnerBidderID = &r.Winner.BidderID
		winnerBidCents = &r.Winner.BidCents
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT OR REPLACE INTO auction_results
			(run_id, auction_id, started_at, ended_at, bids_received, winner_bidder_id, winner_bid_cents)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		r.RunID,
		r.AuctionID,
		r.StartedAt.UTC().Format("2006-01-02T15:04:05.999999999Z"),
		r.EndedAt.UTC().Format("2006-01-02T15:04:05.999999999Z"),
		r.BidsReceived,
		winnerBidderID,
		winnerBidCents,
	)
	if err != nil {
		return fmt.Errorf("inserting auction result (auction %d): %w", r.AuctionID, err)
	}
	return nil
}

// SaveRun persists the run-level summary.
func (s *SQLiteStore) SaveRun(ctx context.Context, r domain.RunResult) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT OR REPLACE INTO runs
			(run_id, started_at, finished_at, duration_ms, auctions_total, auctions_completed, seed)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		r.RunID,
		r.StartedAt.UTC().Format("2006-01-02T15:04:05.999999999Z"),
		r.FinishedAt.UTC().Format("2006-01-02T15:04:05.999999999Z"),
		r.DurationMs,
		r.AuctionsTotal,
		r.AuctionsCompleted,
		r.Seed,
	)
	if err != nil {
		return fmt.Errorf("inserting run result: %w", err)
	}
	return nil
}

// Close closes the underlying database connection.
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
