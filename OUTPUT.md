# Auction Simulator — Output Overview

This document describes the **input (config)** and **output** of the auction simulator for quick review.

---

## Quick Start

```sh
make build
./build/auction-sim run --config configs/default.json
```

Total wall time is ~500 ms since all 40 auctions run concurrently.

---

## Input: Config File

The simulation is driven entirely by a single JSON config file (`configs/default.json`):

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

| Field                 | Value | Meaning                                                      |
|-----------------------|-------|--------------------------------------------------------------|
| `auctions_total`      | 40    | Number of auctions to run                                    |
| `concurrent_auctions` | 40    | All 40 auctions run simultaneously                           |
| `bidders_total`       | 100   | Bidders competing per auction                                |
| `attributes_count`    | 20    | Random float attributes describing each auction item         |
| `auction_timeout_ms`  | 500   | Each auction closes after 500 ms                             |
| `worker_pool_size`    | 400   | Bounded goroutine pool (prevents goroutine explosion)        |
| `output_base_dir`     | `outputs` | Root folder for all output files                         |
| `seed`                | 42    | RNG seed — same seed always produces identical results       |
| `enable_sqlite`       | false | Optionally also persist results to SQLite                    |
| `gomaxprocs`          | 0     | 0 = use Go runtime default                                   |
| `memory_limit_mb`     | 0     | 0 = no soft memory limit                                     |

---

## Output: What Gets Written

Each run writes a timestamped directory under `outputs/`:

```
outputs/run_20260403_174038_00002a/
├── run.json              ← aggregate summary for the whole run
├── config.json           ← copy of the config used
├── diagnostics/          ← cpu.pprof / trace.out (if profiling flags used)
└── auctions/
    ├── auction_000.json
    ├── auction_001.json
    └── ... (40 files total)
```

The run directory name encodes the timestamp and seed: `run_<YYYYMMDD_HHMMSS>_<seed_hex>`.

---

### `run.json` — Aggregate Run Summary

Produced from the actual run in `outputs/run_20260403_174038_00002a/`:

```json
{
  "run_id": "run_20260403_174038_00002a",
  "started_at": "2026-04-03T23:10:38.434331+05:30",
  "finished_at": "2026-04-03T23:10:38.948348+05:30",
  "duration_ms": 514,
  "auctions_total": 40,
  "auctions_completed": 40,
  "auction_timeout_ms": 500,
  "seed": 42,
  "summary": {
    "total_bids": 2803,
    "auctions_with_winner": 40,
    "avg_bids_per_auction": 70.075,
    "max_bid_cents": 85949
  }
}
```

| Field                  | Meaning                                              |
|------------------------|------------------------------------------------------|
| `run_id`               | Unique identifier for this run (timestamp + seed)    |
| `duration_ms`          | Total wall time (514 ms ≈ one auction timeout)       |
| `auctions_completed`   | All 40 auctions finished successfully                |
| `total_bids`           | 2803 bids collected across all 40 auctions           |
| `auctions_with_winner` | All 40 auctions produced a winner                    |
| `avg_bids_per_auction` | ~70 out of 100 bidders responded (70% response rate) |
| `max_bid_cents`        | Highest single bid: $859.49                          |

---

### `auctions/auction_000.json` — Per-Auction Result

```json
{
  "run_id": "run_20260403_174038_00002a",
  "auction_id": 0,
  "started_at": "2026-04-03T23:10:38.436138+05:30",
  "ended_at": "2026-04-03T23:10:38.936195+05:30",
  "ended_reason": "timeout",
  "timeout_ms": 500,
  "attributes": {
    "attr_00": 81.12119110391214,
    "attr_01": 4.56360581976817,
    "attr_02": 34.86279645042263,
    "attr_03": 60.91885293880997,
    "attr_04": 20.508093301410895,
    "attr_05": 85.41696632490982,
    "attr_06": 74.16072479204219,
    "attr_07": 67.93616349525782,
    "attr_08": 58.89567764079632,
    "attr_09": 24.651664054428878,
    "attr_10": 29.12179843259258,
    "attr_11": 3.9420774896132182,
    "attr_12": 98.59959556512183,
    "attr_13": 51.282873217006426,
    "attr_14": 12.600974099013326,
    "attr_15": 97.51815984246801,
    "attr_16": 35.799053603763305,
    "attr_17": 28.842263786273364,
    "attr_18": 29.885624899677744,
    "attr_19": 79.9422857801331
  },
  "bidders_total": 100,
  "bids_received": 73,
  "winner": {
    "bidder_id": 34,
    "bid_cents": 65694,
    "received_at": "2026-04-03T23:10:38.470915+05:30"
  },
  "top_bids": [
    { "bidder_id": 34, "bid_cents": 65694, "received_at": "2026-04-03T23:10:38.470915+05:30" },
    { "bidder_id": 90, "bid_cents": 63426, "received_at": "2026-04-03T23:10:38.503+05:30" },
    { "bidder_id":  0, "bid_cents": 61286, "received_at": "2026-04-03T23:10:38.451814+05:30" },
    { "bidder_id": 93, "bid_cents": 59590, "received_at": "2026-04-03T23:10:38.464332+05:30" },
    { "bidder_id": 63, "bid_cents": 59302, "received_at": "2026-04-03T23:10:38.483797+05:30" }
  ]
}
```

| Field           | Meaning                                                               |
|-----------------|-----------------------------------------------------------------------|
| `auction_id`    | Auction index (0–39)                                                  |
| `ended_reason`  | Always `"timeout"` — auction closes when the timer fires              |
| `attributes`    | 20 random floats (range 1.0–100.0) describing the item for sale       |
| `bids_received` | 73 bidders responded out of 100 (70% response rate with randomness)   |
| `winner`        | Highest bid wins; ties broken by earliest arrival, then lowest ID     |
| `top_bids`      | Top 5 bids for this auction with bidder ID, amount, and arrival time  |
| `bid_cents`     | Bids are in cents — winner bid $656.94 in auction 0                   |

---

## How a Bid Amount Is Calculated

Each bidder computes:

```
bid_cents = sum(attributes[i] × random_weight[i], for i in 0..19) × 100
```

- Weights are drawn from `[0, 1)` using the seeded RNG
- Minimum bid is 1 cent
- This means higher-value attribute items attract larger bids

---

## Determinism

Running with `--seed 42` always produces the exact same 40 auction files and the same summary. The seed is embedded in the run directory name (`00002a` = hex for 42).

```sh
# Override seed at runtime
./build/auction-sim run --config configs/default.json --seed 99
```

---

## Verify Output

```sh
./build/auction-sim verify --dir outputs/run_20260403_174038_00002a
```

Checks that `run.json`, `config.json`, and all 40 `auction_*.json` files exist and contain valid JSON. Exits with code `2` on failure.
