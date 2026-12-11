# Section 6.4.1 performance harness (C1, C2, C3)

Same REST surface, same k6 script for all three configurations; only `BASE_URL` changes. Never load two configurations at the same time.

For the formal 5-repetition procedure use `repeat.sh` (see the top-level README). This page documents a single run.

## Bring the stack up (if it is not already running)

```bash
fabric/network/libchain/network.sh status
# if down:
#   fabric/network/libchain/network.sh up
#   fabric/network/libchain/network.sh deploy libchain-c2 fabric/chaincode/libchain-reduced
#   fabric/network/libchain/network.sh deploy libchain-c3 fabric/chaincode/libchain-reduced
#   fabric/network/libchain/network.sh init-rea libchain-c2 false
#   fabric/network/libchain/network.sh init-rea libchain-c3 true

scripts/ablation/c1.sh status          # or: scripts/ablation/c1.sh up
scripts/ablation/start-gateway.sh C1   # :3101  (leave running)
scripts/ablation/start-gateway.sh C2   # :3102
scripts/ablation/start-gateway.sh C3   # :3103
```

`scripts/ablation/reset.sh` does all of the above from a clean state.

Health check: `GET http://localhost:<port>/healthz`.

## Seed the read working set

```bash
node benchmarks/ablation/perf/seed.js --config C1 --url http://localhost:3101
node benchmarks/ablation/perf/seed.js --config C2 --url http://localhost:3102
node benchmarks/ablation/perf/seed.js --config C3 --url http://localhost:3103
```

Writes 1000 batteries (`perf-seed-0001` … `perf-seed-1000`) to each store. Re-runs treat `409 DUPLICATE` as already seeded. `run.sh` does this automatically if a probe GET fails.

## Run one configuration

```bash
benchmarks/ablation/perf/run.sh C1 dry-YYYYMMDD-HHMMSS 60
benchmarks/ablation/perf/run.sh C2 dry-YYYYMMDD-HHMMSS 60
benchmarks/ablation/perf/run.sh C3 dry-YYYYMMDD-HHMMSS 60
```

Arguments: configuration, run id, seconds per cell (default 60). Each of the six cells (write/read × 10/100/500) gets a 15 s warmup at 5 requests/s (discarded) and a 30 s cooldown after it. Run ids starting with `dry-` are treated as dry runs. Re-invoking the same run id skips cells that already have `meta.json` and `k6-summary.json`, and redoes any incomplete cell. Write battery IDs include the operation and rate so cells of one run do not collide.

## Summarise

```bash
node benchmarks/ablation/perf/summarize.js --run-id dry-YYYYMMDD-HHMMSS
```

## Output

`benchmarks/ablation/perf/results/<run-id>/`

- `<C1|C2|C3>-<write|read>-<rate>/`
  - `k6-summary.json` — k6 aggregates and failure classification
  - `warmup-k6.json` — warmup only, not summarised
  - `host-cpu.csv`, `gateway.csv`, `containers.csv` — 1 s samples
  - `host-mpstat.log`, `gateway-pidstat.log`, `docker-stats.log` — raw collectors
  - `meta.json` — git commit, parameters, `/healthz` (no tokens)
- `summary.md`, `summary.json` — one row per configuration and cell

Dry-run directories `results/dry-*/` are gitignored.

k6 runs as `docker run --network host grafana/k6:2.4.0` (pulled by `scripts/setup.sh`). No Fabric, MongoDB, chaincode, or gateway settings are changed by these scripts.
