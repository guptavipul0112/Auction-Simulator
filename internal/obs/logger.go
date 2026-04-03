package obs

import (
	"log/slog"
	"os"
)

// NewLogger creates a JSON-structured slog.Logger writing to stderr.
// All log entries are annotated with run_id.
func NewLogger(runID string, verbose bool) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	if verbose {
		opts.Level = slog.LevelDebug
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, opts)).With("run_id", runID)
}
