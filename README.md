# auction-simulator

A deterministic, concurrent auction simulator written in Go. Runs a configurable set of auctions with a pool of simulated bidders and writes structured JSON results to disk.

## Features

- Deterministic output via seeded RNG — same seed always produces the same results
- Concurrent auctions with a shared worker pool
- Structured JSON output per auction and a run summary
- Built-in verification of output artifacts
- Optional CPU profiling, execution tracing, and runtime metrics
- Optional SQLite persistence
- Fuzz testing for config loading

## How It Works

1. **40 auctions start simultaneously.** Each auction generates 20 random
  attributes describing the item for sale.
2. **100 bidders receive the attributes.** Each bidder independently decides
  whether to respond (~70% response rate) and how long to think (1–50 ms).
3. **Bidder tasks run through a shared bounded worker pool** (400 workers by
  default) so goroutine count stays controlled regardless of auction count.
4. **Each auction closes on a timeout** (500 ms by default). Only bids received
  before the timeout count. The auction goroutine blocks on
   `context.WithTimeout` — no polling.
5. **Winner is selected** from collected bids: highest bid wins; ties broken by
  earliest arrival, then lowest bidder ID.
6. **Results are written atomically** (temp file → rename) — one JSON file per
  auction plus a run summary.

Total wall time is roughly one auction timeout since all 40 run concurrently.

## Requirements

- Go 1.25+

## Build

```sh
make build
# binary written to build/auction-sim
```

## Usage

### Run a simulation

```sh
make run
# binary build and run for auction-sim
```

**OR**

```sh
./build/auction-sim run --config configs/default.json
```

**Flags:**


| Flag            | Description                                      |
| --------------- | ------------------------------------------------ |
| `--config`      | Path to JSON config file **(required)**          |
| `--seed`        | Override the seed from config                    |
| `--cpuprofile`  | Write CPU profile to `diagnostics/cpu.pprof`     |
| `--trace`       | Write execution trace to `diagnostics/trace.out` |
| `--metrics`     | Write runtime metrics snapshot                   |
| `-v, --verbose` | Enable debug logging                             |


### Example flag commands

```sh
# Override seed for deterministic replay
./build/auction-sim run --config configs/default.json --seed 12345

# With optional diagnostics
./build/auction-sim run --config configs/default.json --metrics
./build/auction-sim run --config configs/default.json --cpuprofile cpu.prof
./build/auction-sim run --config configs/default.json --trace exec.trace
./build/auction-sim run --config configs/default.json --verbose
```

### Verify output artifacts

```sh
./build/auction-sim verify --dir outputs/<run-dir>
```

Checks that `run.json`, `config.json`, and all per-auction JSON files are present and valid. Exits with code `2` if verification fails.

## Configuration

Configuration is a JSON file. Example (`configs/default.json`):

```json
{
  "auctions_total": 40,
  "concurrent_auctions": 40,
  "bidders_total": 100,
  "attributes_count": 20,
  "auction_timeout_ms": 500,
  "worker_pool_size": 400,
  "output_base_dir": "outputs",
  "seed": 42,
  "enable_sqlite": false,
  "gomaxprocs": 0,
  "memory_limit_mb": 0
}
```


| Field                 | Description                                            |
| --------------------- | ------------------------------------------------------ |
| `auctions_total`      | Number of auctions to run (must be 40)                 |
| `concurrent_auctions` | Auctions in flight simultaneously (must be 40)         |
| `bidders_total`       | Bidders per auction (must be 100)                      |
| `attributes_count`    | Attributes per auction object (must be 20)             |
| `auction_timeout_ms`  | How long each auction stays open (milliseconds)        |
| `worker_pool_size`    | Bidder worker goroutines (0 = auto: 4×NumCPU, min 400) |
| `output_base_dir`     | Root directory for all output files                    |
| `seed`                | RNG seed — same seed produces identical results        |
| `enable_sqlite`       | Write results to SQLite in addition to JSON files      |
| `gomaxprocs`          | Override GOMAXPROCS (0 = use Go runtime default)       |
| `memory_limit_mb`     | Soft memory limit in MiB (0 = no limit)                |


The config parser rejects unknown fields and validates all values before the
simulation starts.

## Output Structure

Each run produces a timestamped directory under `output_base_dir`:

```
outputs/run_<timestamp>_<seed>/
├── run.json          # Aggregate run result and summary statistics
├── config.json       # Copy of the config used for this run
└── auctions/
    ├── auction_000.json
    ├── auction_001.json
    └── ...
```

### Example: `auction_000.json`

```json
{
  "run_id": "run_20260403_091223_00002a",
  "auction_id": 0,
  "started_at": "2026-04-03T14:42:23.667871+05:30",
  "ended_at": "2026-04-03T14:42:24.169703+05:30",
  "ended_reason": "timeout",
  "timeout_ms": 500,
  "attributes": {
    "attr_00": 81.12,
    "attr_01": 4.56,
    "...": "..."
  },
  "bidders_total": 100,
  "bids_received": 73,
  "winner": {
    "bidder_id": 34,
    "bid_cents": 65694,
    "received_at": "2026-04-03T14:42:23.787778+05:30"
  },
  "top_bids": [
    { "bidder_id": 34, "bid_cents": 65694, "received_at": "2026-04-03T14:42:23.787778+05:30" },
    { "bidder_id": 90, "bid_cents": 63426, "received_at": "2026-04-03T14:42:23.816802+05:30" },
    { "bidder_id":  0, "bid_cents": 61286, "received_at": "2026-04-03T14:42:23.768566+05:30" },
    { "bidder_id": 93, "bid_cents": 59590, "received_at": "2026-04-03T14:42:23.777966+05:30" },
    { "bidder_id": 63, "bid_cents": 59302, "received_at": "2026-04-03T14:42:23.799872+05:30" }
  ]
}
```

## Project Structure

```
.
├── cmd/
│   └── auction-sim/
│       └── main.go           # CLI entry point (run & verify sub-commands)
├── configs/
│   └── default.json          # Default simulation config
├── internal/
│   ├── app/
│   │   └── run.go            # Top-level run orchestration (profiling, tracing, I/O)
│   ├── artifacts/
│   │   ├── paths.go          # Output path helpers
│   │   └── writer.go         # Atomic JSON file writer
│   ├── config/
│   │   ├── config.go         # Config struct definition
│   │   ├── load.go           # JSON config loader
│   │   ├── validate.go       # Config validation
│   │   └── fuzz_test.go      # Fuzz tests for config loading
│   ├── domain/
│   │   ├── bid.go            # Bid type
│   │   └── result.go         # AuctionResult, RunResult, Summary types
│   ├── obs/
│   │   ├── logger.go         # slog-based logger setup
│   │   ├── metrics.go        # Runtime metrics snapshot
│   │   ├── pprof.go          # CPU profiling
│   │   └── trace.go          # Execution tracing
│   ├── resources/
│   │   └── limits.go         # GOMAXPROCS and memory limit configuration
│   ├── sim/
│   │   ├── orchestrator.go   # Runs all auctions concurrently, builds run summary
│   │   ├── auction_runner.go # Single auction lifecycle
│   │   ├── bidder_pool.go    # Bounded worker pool
│   │   ├── bidder_logic.go   # Per-bidder bid generation
│   │   ├── collector.go      # Collects bids within timeout window
│   │   ├── winner.go         # Winner selection logic
│   │   └── rng.go            # Seeded RNG helpers
│   ├── store/
│   │   └── store.go          # Optional SQLite persistence
│   └── verify/
│       └── verify.go         # Post-run check: all 40 auction files present
├── test/
│   └── integration/
│       └── sim_test.go       # End-to-end integration tests
├── go.mod
├── go.sum
├── Makefile
├── OUTPUT.md
└── README.md
```

## Make Targets


| Target        | Description                               |
| ------------- | ----------------------------------------- |
| `make build`  | Build the binary                          |
| `make run`    | Build and run with `configs/default.json` |
| `make verify` | Verify the most recent output directory   |
| `make test`   | Run all tests                             |
| `make race`   | Run tests with race detector              |
| `make lint`   | Run `go vet`                              |
| `make fuzz`   | Fuzz-test config loading for 30 seconds   |
| `make clean`  | Remove build artifacts and outputs        |


