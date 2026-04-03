package artifacts

import (
	"fmt"
	"path/filepath"
)

// RunDir returns the root output directory for a specific run.
func RunDir(baseDir, runID string) string {
	return filepath.Join(baseDir, runID)
}

// AuctionsDir returns the directory that holds per-auction JSON files.
func AuctionsDir(baseDir, runID string) string {
	return filepath.Join(RunDir(baseDir, runID), "auctions")
}

// DiagnosticsDir returns the directory for diagnostic output files.
func DiagnosticsDir(baseDir, runID string) string {
	return filepath.Join(RunDir(baseDir, runID), "diagnostics")
}

// AuctionFilename returns the filename for a single auction result JSON file.
func AuctionFilename(auctionID int) string {
	return fmt.Sprintf("auction_%03d.json", auctionID)
}

// AuctionPath returns the full path for a single auction result JSON file.
func AuctionPath(baseDir, runID string, auctionID int) string {
	return filepath.Join(AuctionsDir(baseDir, runID), AuctionFilename(auctionID))
}

// RunResultPath returns the path for the run summary file.
func RunResultPath(baseDir, runID string) string {
	return filepath.Join(RunDir(baseDir, runID), "run.json")
}

// ConfigPath returns the path where the effective config is persisted.
func ConfigPath(baseDir, runID string) string {
	return filepath.Join(RunDir(baseDir, runID), "config.json")
}

// MetricsPath returns the path for the runtime metrics snapshot.
func MetricsPath(baseDir, runID string) string {
	return filepath.Join(DiagnosticsDir(baseDir, runID), "runtime_metrics.json")
}

// CPUProfilePath returns the path for the CPU profile file.
func CPUProfilePath(baseDir, runID string) string {
	return filepath.Join(DiagnosticsDir(baseDir, runID), "cpu.pprof")
}

// TracePath returns the path for the execution trace file.
func TracePath(baseDir, runID string) string {
	return filepath.Join(DiagnosticsDir(baseDir, runID), "trace.out")
}
