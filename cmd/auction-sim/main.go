package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/guptavipul0112/auction-simulator/internal/app"
	"github.com/guptavipul0112/auction-simulator/internal/verify"
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		// cobra already prints the error; just exit with a non-zero status.
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "auction-sim",
		Short: "Deterministic auction simulator",
		Long: `auction-sim runs a configurable set of concurrent auctions,
collects bids from a pool of simulated bidders, and writes structured
JSON results to disk.`,
	}

	root.AddCommand(runCmd())
	root.AddCommand(verifyCmd())
	return root
}

// ---------------------------------------------------------------------------
// run sub-command
// ---------------------------------------------------------------------------

func runCmd() *cobra.Command {
	var (
		configPath   string
		seedVal      int64
		seedSet      bool
		cpuProfile   bool
		traceFile    bool
		writeMetrics bool
		verbose      bool
	)

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run the auction simulation",
		RunE: func(cmd *cobra.Command, _ []string) error {
			// Detect whether --seed was explicitly provided.
			seedSet = cmd.Flags().Changed("seed")

			opts := app.RunOptions{
				ConfigPath:   configPath,
				SeedOverride: seedVal,
				HasSeedFlag:  seedSet,
				CPUProfile:   cpuProfile,
				Trace:        traceFile,
				WriteMetrics: writeMetrics,
				Verbose:      verbose,
			}
			return app.Run(cmd.Context(), opts)
		},
	}

	cmd.Flags().StringVar(&configPath, "config", "", "path to JSON config file (required)")
	_ = cmd.MarkFlagRequired("config")
	cmd.Flags().Int64Var(&seedVal, "seed", 0, "override seed from config")
	cmd.Flags().BoolVar(&cpuProfile, "cpuprofile", false, "write CPU profile to diagnostics/cpu.pprof")
	cmd.Flags().BoolVar(&traceFile, "trace", false, "write execution trace to diagnostics/trace.out")
	cmd.Flags().BoolVar(&writeMetrics, "metrics", false, "write runtime metrics snapshot")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "enable debug logging")

	return cmd
}

// ---------------------------------------------------------------------------
// verify sub-command
// ---------------------------------------------------------------------------

func verifyCmd() *cobra.Command {
	var dir string

	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Verify simulation output artifacts",
		RunE: func(_ *cobra.Command, _ []string) error {
			report, err := verify.Run(dir)
			if err != nil {
				return fmt.Errorf("verification error: %w", err)
			}
			verify.Print(os.Stdout, report)
			if !report.Passed {
				os.Exit(2)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&dir, "dir", "", "path to the run output directory (required)")
	_ = cmd.MarkFlagRequired("dir")

	return cmd
}
