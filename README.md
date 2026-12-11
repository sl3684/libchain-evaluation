# LiBchain: experiment code and data

This repository contains the code, test sets and raw results behind the evaluation of LiBchain,
a Hyperledger Fabric platform for electric-vehicle battery lifecycle records:

- **Section 6.3.2** — performance of the full platform chaincode under Hyperledger Caliper.
- **Section 6.4** — ablation study of the blockchain layer:
  - **6.4.1** ledger integrity and overhead: MongoDB registry (C0) vs Fabric (C1);
  - **6.4.2** semantic consistency: Fabric without (C1) vs with (C2) the chaincode's REA pathway checks.

Every number in these sections can be traced to a run directory listed below, and every pipeline can be
rerun with the commands in this file.

## Contents

```text
fabric/chaincode/ev-lifecycle      full platform chaincode (Section 6.3.2)
fabric/chaincode/libchain-reduced  reduced chaincode, deployed twice as libchain-c1 (REA checks off) and libchain-c2 (on)
fabric/network/libchain            two organizations x two peers, one Raft orderer, three CAs (network.sh)
fabric/network/config              Fabric peer configuration used by the host CLI
backend/api-gateway/src/ablation   one REST gateway for all configurations (C0: MongoDB, C1/C2: Fabric)
benchmarks/ablation                Section 6.4: test sets, runners, analysis
  tamper/                          6.4.1 tampering scenarios T1-T4
  perf/                            6.4.1 performance (k6 load, host sampling, aggregation, plot)
  c0/                              MongoDB deployment of configuration C0
  spec/                            6.4.2 independent specification (Python) used as the oracle
  results/                         6.4.2 formal runs
benchmarks/caliper/section632      Section 6.3.2: Caliper workloads, runner, summary, plot, formal run
scripts/setup.sh                   one-time setup (Fabric tools, pinned container images, npm ci)
scripts/quick-check.sh             short end-to-end check of every pipeline (about 45 minutes)
scripts/ablation/                  reset all configurations, start gateways, C0 control, smoke tests
ENVIRONMENT.md                     hardware, software versions and network parameters of the formal runs
```

## Requirements

- Linux x86-64 with at least 4 CPU cores and 16 GB RAM (formal runs: 4 vCPUs, 15 GiB; see `ENVIRONMENT.md`)
- Docker Engine with the Compose plugin
- Go 1.22 or later, Node.js 20, Python 3.10 or later (standard library only)
- `curl`, `jq`, `git`, and `sysstat` (`mpstat`, `pidstat`) for the performance sampling
- Free ports 3100-3102, 7050-7054, 8051-8054, 9051-9054, 10051, 27017

## Setup

```bash
scripts/setup.sh
```

This downloads the Fabric command-line tools into `fabric/network/bin/`, pulls the container images
used for the formal runs (pinned by digest) and installs the Node.js dependencies with `npm ci`.

## Formal results in this repository

| Manuscript | What | Run ID | Directory |
|---|---|---|---|
| 6.3.2 | Caliper benchmark of the full platform (figure of latency, throughput, CPU, memory) | `R632-20261115-01` | `benchmarks/caliper/section632/results/R632-20261115-01/` |
| 6.4.1 | Tampering scenarios T1-T4 on C0 and C1 | `B-20261113-02` | `benchmarks/ablation/tamper/results/B-20261113-02/` |
| 6.4.1 | Performance of C0, C1, C2; 5 repetitions in randomised order (table and figure); also the cost of the REA checks (A2, C2 vs C1) used in 6.4.2 | `B-REP3-20261116` | `benchmarks/ablation/perf/results/B-REP3-20261116-r1` … `-r5`, `B-REP3-20261116-aggregate.md`, `B-REP3-20261116-validity.md`, `B-REP3-20261116-figure.svg` |
| 6.4.2 | A0 targeted fault injection | `A-20261113-03` | `benchmarks/ablation/results/A-20261113-03/` |
| 6.4.2 | A1 random sequences checked against the independent specification | `A-RND-20261116-01` | `benchmarks/ablation/results/A-RND-20261116-01/` |
| 6.4.2 | A3 self-consistent fabricated records | `A-E4-20261116-01` | `benchmarks/ablation/results/A-E4-20261116-01/` |

Run IDs starting with `B-` belong to Section 6.4.1 and those starting with `A-` to Section 6.4.2; some
generated headings inside the result files still use the working names "Experiment A/B" for the same two parts.

Each run records its parameters (`meta.json` / `meta.txt`), raw logs and summaries. The commit IDs inside
those files refer to the authors' development history, which is not part of this repository. The chaincodes,
network, gateway and load scripts in this repository are the versions that produced the formal runs;
only comments, documentation and the default k6 image tag (now pinned to the same version, 2.4.0) were edited
afterwards. Absolute paths of the original machine in the logs were replaced by `<repo>`.

Earlier pilot and superseded runs are not included.

## Quick check (about 45 minutes)

```bash
scripts/quick-check.sh                 # all parts
scripts/quick-check.sh tamper a0 a3    # only some parts: tamper perf a0 a3 s632
```

Runs every pipeline once with short durations. Outcomes that do not depend on the host (tampering
results, A0 per-group outcomes, A3 agreement with the specification) are compared with the formal runs;
for the performance parts it checks that every cell or round completed. It prints PASS/FAIL per check.

## Full reproduction

Performance numbers depend on the host. On another machine the absolute values will differ, but the
relations between configurations should hold. Close other CPU-intensive programs before performance runs;
the 6.4.1 repetitions are checked automatically and a repetition is invalid if processes outside the
experiment use more than 25% of one core (`benchmarks/ablation/perf/validity.js`).

`scripts/ablation/reset.sh` stops and recreates everything (Fabric network on LevelDB, both reduced
chaincodes, C0, the three gateways on ports 3100-3102) and is run before each experiment below.

### Section 6.3.2 (about 45 minutes)

```bash
benchmarks/caliper/section632/run.sh R632-<date>-01        # 60 s rounds at 1, 25, 50, 100, 200, 500 TPS
python3 benchmarks/caliper/section632/plot.py --run-id R632-<date>-01
```

`run.sh` recreates the network, deploys `ev-lifecycle`, seeds the ledger, runs 36 rounds and writes
`summary.md/json`; `plot.py` writes `figure.svg`.

### Section 6.4.1 tampering (about 10 minutes)

Layer 1 and T4 run on LevelDB; layer 2 edits a peer's state database and needs CouchDB.

```bash
OUT=benchmarks/ablation/tamper/results/B-<date>-01; mkdir -p $OUT
scripts/ablation/reset.sh
benchmarks/ablation/tamper/run-c0.sh         2>&1 | tee $OUT/c0.log         # C0: T1-T4 as database accounts
benchmarks/ablation/tamper/run-c1-tx.sh      2>&1 | tee $OUT/c1-layer1.log  # C1 layer 1: modified chaincode
benchmarks/ablation/tamper/run-c1-t4.sh      2>&1 | tee $OUT/c1-t4.log      # C1: T4
scripts/ablation/reset.sh couchdb
benchmarks/ablation/tamper/run-c1-statedb.sh 2>&1 | tee $OUT/c1-layer2.log  # C1 layer 2: edit a peer's state database
```

### Section 6.4.1 performance (about 4 hours)

```bash
benchmarks/ablation/perf/repeat.sh B-REP-<date>                  # 5 repetitions x 3 configurations x 6 cells
node benchmarks/ablation/perf/aggregate.js --prefix B-REP-<date>
python3 benchmarks/ablation/perf/plot.py --prefix B-REP-<date>
```

Each repetition runs the three configurations in random order, resetting before each one, and is
followed by the validity check; invalid repetitions are repeated (at most 8 attempts in total).
Single runs and output files are described in `benchmarks/ablation/perf/README.md`.

### Section 6.4.2 semantic consistency (about 15 minutes)

Records of one battery are submitted back to back, so the gateways wait until every peer has committed
(`ABLATION_COMMIT_SCOPE=network`).

```bash
# A0 targeted fault injection
ABLATION_COMMIT_SCOPE=network scripts/ablation/reset.sh
node benchmarks/ablation/run-testset.js --config C1 --url http://localhost:3101 --run-id A-<date>-01
node benchmarks/ablation/run-testset.js --config C2 --url http://localhost:3102 --run-id A-<date>-01
node benchmarks/ablation/analyze.js --run-id A-<date>-01

# A1 random sequences (for A3 use testset-e4.json and run ID A-E4-<date>-01)
ABLATION_COMMIT_SCOPE=network scripts/ablation/reset.sh
for c in C1:3101 C2:3102; do
  node benchmarks/ablation/run-testset.js --config ${c%:*} --url http://localhost:${c#*:} \
    --run-id A-RND-<date>-01 --testset benchmarks/ablation/testset-random.json
done
python3 benchmarks/ablation/spec/check.py --testset benchmarks/ablation/testset-random.json \
  --run-dir benchmarks/ablation/results/A-RND-<date>-01
```

The test sets are generated from fixed seeds and can be regenerated to identical files:
`node benchmarks/ablation/gen-testset.js` (A0), `python3 benchmarks/ablation/spec/gen-random.py` (A1),
`python3 benchmarks/ablation/spec/gen-e4.py` (A3).

## Expected outcomes

- **6.4.1 tampering:** on C0 all four tampering scenarios succeed and leave no trace; on C1 none of them
  reaches the shared ledger, and the state-database edit of layer 2 is exposed by comparing peers.
- **6.4.1 performance:** at 100 requests/s the C1 write latency is about 35 times that of C0 (73 ms vs 2.1 ms
  on the reference host); reads stay within a few milliseconds on all configurations; at 500 requests/s
  C1 and C2 exceed their write capacity (about 256 successful writes/s on the reference host).
  C1 and C2 differ by less than their confidence intervals.
- **6.4.2:** in A0, C2 rejects all 300 injected records with no false rejections, while C1 accepts them;
  in A1 and A3 the chaincode decisions agree with the independent specification for every record; the
  self-consistent fabricated records of A3 are accepted by C2.
- **6.3.2:** queries succeed at every rate with latency below 0.01 s; uploads saturate at about 200 TPS
  on the reference host.

## Clean up

```bash
fabric/network/libchain/network.sh down
scripts/ablation/c0.sh down
```

## License

To be added before publication.
