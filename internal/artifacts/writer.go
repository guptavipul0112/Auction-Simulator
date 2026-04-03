package artifacts

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/guptavipul0112/auction-simulator/internal/config"
	"github.com/guptavipul0112/auction-simulator/internal/domain"
)

// Setup creates the required output directory tree for a run.
func Setup(baseDir, runID string) error {
	for _, dir := range []string{
		AuctionsDir(baseDir, runID),
		DiagnosticsDir(baseDir, runID),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("creating directory %q: %w", dir, err)
		}
	}
	return nil
}

// WriteAuction atomically writes a single auction result as pretty-printed JSON.
func WriteAuction(baseDir, runID string, result domain.AuctionResult) error {
	path := AuctionPath(baseDir, runID, result.AuctionID)
	return writeJSON(path, result)
}

// WriteRun atomically writes the run summary as pretty-printed JSON.
func WriteRun(baseDir, runID string, result domain.RunResult) error {
	return writeJSON(RunResultPath(baseDir, runID), result)
}

// WriteConfig atomically writes the effective configuration as pretty-printed JSON.
func WriteConfig(baseDir, runID string, cfg *config.Config) error {
	return writeJSON(ConfigPath(baseDir, runID), cfg)
}

// writeJSON marshals v to indented JSON and atomically renames a temp file into
// dest so readers never observe a partial file.
func writeJSON(dest string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling JSON for %q: %w", dest, err)
	}
	// Append a newline for POSIX-compliant text files.
	data = append(data, '\n')

	dir := filepath.Dir(dest)
	tmp, err := os.CreateTemp(dir, ".tmp-*.json")
	if err != nil {
		return fmt.Errorf("creating temp file in %q: %w", dir, err)
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("writing temp file %q: %w", tmpName, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("syncing temp file %q: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("closing temp file %q: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, dest); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("renaming %q -> %q: %w", tmpName, dest, err)
	}
	return nil
}
