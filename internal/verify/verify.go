package verify

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/guptavipul0112/auction-simulator/internal/artifacts"
	"github.com/guptavipul0112/auction-simulator/internal/domain"
)

// Report holds the result of a verification pass.
type Report struct {
	Dir              string
	RunID            string
	Passed           bool
	Errors           []string
	AuctionFileCount int
	AuctionsExpected int
}

// Run performs a full verification of a run output directory.
// dir must be the path that contains run.json, config.json, and auctions/.
func Run(dir string) (*Report, error) {
	report := &Report{Dir: dir}

	// Derive runID from the directory name.
	report.RunID = filepath.Base(dir)

	var errs []string
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Sprintf(format, args...))
	}

	// 1. Check run.json exists and is valid JSON.
	runPath := filepath.Join(dir, "run.json")
	var runResult domain.RunResult
	if err := readJSON(runPath, &runResult); err != nil {
		fail("run.json: %v", err)
	} else {
		report.AuctionsExpected = runResult.AuctionsTotal
	}

	// 2. Check config.json exists and is valid JSON.
	configPath := filepath.Join(dir, "config.json")
	if err := checkValidJSON(configPath); err != nil {
		fail("config.json: %v", err)
	}

	// 3. Check all auction files exist and are valid JSON.
	auctionsDir := filepath.Join(dir, "auctions")
	expected := report.AuctionsExpected
	if expected == 0 {
		expected = 40 // fallback if run.json was missing
	}

	for i := 0; i < expected; i++ {
		name := artifacts.AuctionFilename(i)
		path := filepath.Join(auctionsDir, name)
		var ar domain.AuctionResult
		if err := readJSON(path, &ar); err != nil {
			fail("auction file %s: %v", name, err)
			continue
		}
		// Validate key fields.
		if ar.AuctionID != i {
			fail("%s: auction_id mismatch: got %d want %d", name, ar.AuctionID, i)
		}
		if ar.BiddersTotal <= 0 {
			fail("%s: bidders_total must be > 0, got %d", name, ar.BiddersTotal)
		}
		report.AuctionFileCount++
	}

	// 4. Cross-check AuctionsCompleted vs actual file count.
	if runResult.AuctionsCompleted != 0 && runResult.AuctionsCompleted != report.AuctionFileCount {
		fail("run.json auctions_completed=%d but found %d valid auction files",
			runResult.AuctionsCompleted, report.AuctionFileCount)
	}

	report.Errors = errs
	report.Passed = len(errs) == 0
	return report, nil
}

// Print writes the report to w in a human-readable format.
func Print(w io.Writer, r *Report) {
	fmt.Fprintf(w, "Verification report for: %s\n", r.Dir)
	fmt.Fprintf(w, "Run ID: %s\n", r.RunID)
	fmt.Fprintf(w, "Auction files found: %d / %d\n", r.AuctionFileCount, r.AuctionsExpected)

	if r.Passed {
		fmt.Fprintln(w, "Result: PASS")
		return
	}

	fmt.Fprintf(w, "Result: FAIL (%d error(s))\n", len(r.Errors))
	for i, e := range r.Errors {
		fmt.Fprintf(w, "  [%d] %s\n", i+1, e)
	}
}

// readJSON opens path, decodes JSON into v, and returns any error.
func readJSON(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("decoding JSON: %w", err)
	}
	return nil
}

// checkValidJSON verifies that path exists and contains valid JSON.
func checkValidJSON(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	var raw json.RawMessage
	if err := json.NewDecoder(f).Decode(&raw); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}
