# LiBchain: experiment code and data

This repository contains the code, test sets and raw results behind the experimental evaluation of
LiBchain, a Hyperledger Fabric platform for electric-vehicle battery lifecycle records, in the manuscript
"Toward Battery Circularity: A Blockchain-enabled Resource-Event-Agent Semantic Traceability Model with
Incentive Mechanism Design":

- **Section 6.3** (experimental evaluation) — performance of the full platform chaincode under Hyperledger Caliper.
- **Section 6.4** (ablation study) — the configurations of the manuscript:
  - **C1** centralized registry (MongoDB), **C2** blockchain only (Fabric), **C3** blockchain + REA checks;
  - **6.4.1** ledger integrity (C1 vs C2): tampering scenarios T1-T4, and the performance cost of the
    ledger and of the REA checks (C1, C2, C3);
  - **6.4.2** semantic consistency (C2 vs C3): the E1-E3 fault-injection test set, random sequences checked
    against an independent specification, and self-consistent forgeries (E4a, E4b).

Section 6.4.3 (C4, the verification-conditioned incentive) is evaluated with the model of Sections 4 and
6.2 and has no counterpart in this repository.

Every number reported in Sections 6.3.2, 6.4.1 and 6.4.2 can be traced to a run directory listed below,
and every pipeline can be rerun with the commands in this file.

## Contents

```text
fabric/chaincode/ev-lifecycle      full platform chaincode (Section 6.3)
fabric/chaincode/libchain-reduced  reduced chaincode, deployed twice: libchain-c2 (REA checks off) and libchain-c3 (on)
fabric/network/libchain            two organizations x two peers, one Raft orderer, three CAs (network.sh)
fabric/network/config              Fabric peer configuration used by the host CLI
backend/api-gateway/src/ablation   one REST gateway for all configurations (C1: MongoDB, C2/C3: Fabric)
benchmarks/ablation                Section 6.4: test sets, runners, analysis
  c1/                              MongoDB deployment of configuration C1
  tamper/                          6.4.1 tampering scenarios T1-T4
  perf/                            6.4.1 performance (k6 load, host sampling, aggregation, plot)
  spec/                            6.4.2 independent specification (Python) used as the oracle
  results/                         6.4.2 formal runs
  legacy-naming.json               configuration labels used inside the formal run files (see below)
benchmarks/caliper/section632      Section 6.3: Caliper workloads, runner, summary, plot, formal run
scripts/setup.sh                   one-time setup (Fabric tools, pinned container images, npm ci)
scripts/quick-check.sh             short end-to-end check of every pipeline (about 45 minutes)
scripts/ablation/                  reset all configurations, start gateways, C1 control, smoke tests
ENVIRONMENT.md                     hardware, software versions and network parameters of the formal runs
EXPERIMENT_RECORD.md               what was run for each formal result, with parameters and deviations
DATA.md                            format of every result file
NOTICE                             third-party material and its licenses
```

## Requirements

- Linux x86-64 with at least 4 CPU cores and 16 GB RAM (formal runs: 4 vCPUs, 15 GiB; see `ENVIRONMENT.md`)
- Docker Engine 28.x with the Compose plugin (formal runs: 28.0.4). Docker Engine 29 cannot build the chaincode
  images: Fabric 2.5 peers request the legacy image builder through Docker API v1.25, which Engine 29 rejects.
  Raising the daemon's minimum API version with `DOCKER_MIN_API_VERSION` does not help: on Engine 29.10.2
  the daemon then fails while building the image. See `ENVIRONMENT.md`.
- Go 1.22 or later, Node.js 20, Python 3.10 or later (standard library only)
- `curl`, `jq`, `git`, and `sysstat` (`mpstat`, `pidstat`) for the performance sampling
- Free ports 3101-3103, 7050-7054, 8051-8054, 9051-9054, 10051, 27017

## Setup

```bash
scripts/setup.sh
```

This downloads the Fabric command-line tools into `fabric/network/bin/`, pulls the container images
used for the formal runs (pinned by digest) and installs the Node.js dependencies with `npm ci`.

## Formal results in this repository

| Manuscript | What | Run ID | Directory |
|---|---|---|---|
| 6.3.2 | Caliper benchmark of the full platform (Table 2 functions, Figure 8) | `R632-20261115-01` | `benchmarks/caliper/section632/results/R632-20261115-01/` |
| 6.4.1 | Tampering scenarios T1-T4 on C1 and C2 (Table 4) | `B-20261113-02` | `benchmarks/ablation/tamper/results/B-20261113-02/` |
| 6.4.1 | Performance of C1, C2 and C3; 5 repetitions in randomized order (Figure 9, Table S4) | `B-REP3-20261116` | `benchmarks/ablation/perf/results/B-REP3-20261116-r1` … `-r5`, `B-REP3-20261116-aggregate.md`, `B-REP3-20261116-validity.md`, `B-REP3-20261116-figure.svg` |
| 6.4.2 | E1-E3 fault-injection test set (Table 5) | `A-20261113-03` | `benchmarks/ablation/results/A-20261113-03/` |
| 6.4.2 | Random sequences checked against the independent specification (Table 5) | `A-RND-20261116-01` | `benchmarks/ablation/results/A-RND-20261116-01/` |
| 6.4.2 | Self-consistent forgeries E4a, E4b (Table 5) | `A-E4-20261116-01` | `benchmarks/ablation/results/A-E4-20261116-01/` |

Run IDs starting with `B-` belong to Section 6.4.1 and those starting with `A-` to Section 6.4.2.
`EXPERIMENT_RECORD.md` lists for each formal run what was run, with which parameters, and any deviation.

### Configuration labels inside the formal run files

The configurations were renumbered to match the manuscript after the formal runs. The code in this
repository uses the manuscript's labels; the files of the formal runs are kept exactly as recorded and
use the earlier labels:

| Manuscript (code) | In the formal run files | Gateway port then / now | Chaincode then / now |
|---|---|---|---|
| C1 centralized registry (MongoDB) | `C0` (e.g. `C0-write-100/`, `c0.log`) | 3100 / 3101 | — |
| C2 blockchain only | `C1` (e.g. `C1.jsonl`, `c1-layer1.log`) | 3101 / 3102 | `libchain-c1` / `libchain-c2` |
| C3 blockchain + REA | `C2` (e.g. `C2.jsonl`) | 3102 / 3103 | `libchain-c2` / `libchain-c3` |

The affected runs are listed in `benchmarks/ablation/legacy-naming.json`. The analysis scripts (`analyze.js`,
`spec/check.py`, `perf/summarize.js`, `perf/aggregate.js`, `perf/plot.py`) read these runs through that table
and report them under the manuscript's labels; rerunning them on a formal run gives the committed numbers.
Generated headings inside some formal result files also use the working names "Experiment A/B" for 6.4.2
and 6.4.1. The test sets `testset-random.json` and `testset-e4.json` carry the specification's predictions
keyed by the manuscript's labels; regenerating them from their seeds gives identical files.

Each run records its parameters (`meta.json` / `meta.txt`), raw logs and summaries. The commit IDs inside
those files refer to the authors' development history, which is not part of this repository. The chaincodes,
network and load scripts in this repository are the versions that produced the formal runs; afterwards
only the configuration labels, gateway ports and chaincode names (as in the table above), comments,
documentation and the default k6 image tag (now pinned to the same version, 2.4.0) were changed. Absolute
paths of the original machine in the logs were replaced by `<repo>`.

Earlier pilot and superseded runs are not included. The format of every result file is described in `DATA.md`.

## Tests

Unit tests of the two chaincodes (no Fabric network needed, a few seconds):

```bash
(cd fabric/chaincode/libchain-reduced && go test ./...)   # REA checks of the reduced chaincode
(cd fabric/chaincode/ev-lifecycle && go test ./...)       # write path, installations, SoH assessments
```

Acceptance checks of the reduced chaincode on a running network (after `scripts/ablation/reset.sh`).
Both submit one valid sequence and one record of each error type E1-E3 to C2 and C3 and compare the
outcome with the expected one:

```bash
scripts/ablation/smoke-test.sh        # through the peer CLI, signed with each role's identity
scripts/ablation/rest-smoke-test.sh   # through the REST gateways on ports 3102 and 3103
```

## Quick check (about 45 minutes)

```bash
scripts/quick-check.sh                   # all parts
scripts/quick-check.sh tamper e123 e4    # only some parts: tamper perf e123 e4 s632
```

Runs every pipeline once with short durations. Outcomes that do not depend on the host (tampering
results, E1-E3 per-group outcomes, E4 agreement with the specification) are compared with the formal runs;
for the performance parts it checks that every cell or round completed. It prints PASS/FAIL per check.

## Full reproduction

Performance numbers depend on the host. On another machine the absolute values will differ, but the
relations between configurations should hold. Close other CPU-intensive programs before performance runs;
the 6.4.1 repetitions are checked automatically and a repetition is invalid if processes outside the
experiment use more than 25% of one core (`benchmarks/ablation/perf/validity.js`).

`scripts/ablation/reset.sh` stops and recreates everything (Fabric network on LevelDB, both reduced
chaincodes, the C1 registry, the three gateways on ports 3101-3103) and is run before each experiment below.

### Section 6.3.2 (about 45 minutes)

```bash
benchmarks/caliper/section632/run.sh R632-<date>-01        # 60 s rounds at 1, 25, 50, 100, 200, 500 TPS
python3 benchmarks/caliper/section632/plot.py --run-id R632-<date>-01
```

`run.sh` recreates the network, deploys `ev-lifecycle`, seeds the ledger, runs 36 rounds and writes
`summary.md/json`; `plot.py` writes `figure.svg`.

### Section 6.4.1 tampering (about 10 minutes)

The attempts through the ledger and T4 run on LevelDB; editing a peer's state database needs CouchDB.

```bash
OUT=benchmarks/ablation/tamper/results/B-<date>-01; mkdir -p $OUT
scripts/ablation/reset.sh
benchmarks/ablation/tamper/run-c1.sh         2>&1 | tee $OUT/c1.log         # C1: T1-T4 as database accounts
benchmarks/ablation/tamper/run-c2-tx.sh      2>&1 | tee $OUT/c2-layer1.log  # C2, through the ledger: modified chaincode
benchmarks/ablation/tamper/run-c2-t4.sh      2>&1 | tee $OUT/c2-t4.log      # C2: T4
scripts/ablation/reset.sh couchdb
benchmarks/ablation/tamper/run-c2-statedb.sh 2>&1 | tee $OUT/c2-layer2.log  # C2, state database edited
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
`benchmarks/ablation/perf/launch-quiet.sh` is the wrapper used to start the formal run on the reference
host: it waits until the desktop applications listed in it have exited and then calls `repeat.sh`. It is
kept for provenance (`B-REP3-20261116.log` is its output); on other machines call `repeat.sh` directly.

### Section 6.4.2 semantic consistency (about 15 minutes)

Records of one battery are submitted back to back, so the gateways wait until every peer has committed
(`ABLATION_COMMIT_SCOPE=network`).

```bash
# E1-E3 fault-injection test set
ABLATION_COMMIT_SCOPE=network scripts/ablation/reset.sh
node benchmarks/ablation/run-testset.js --config C2 --url http://localhost:3102 --run-id A-<date>-01
node benchmarks/ablation/run-testset.js --config C3 --url http://localhost:3103 --run-id A-<date>-01
node benchmarks/ablation/analyze.js --run-id A-<date>-01

# Random sequences (for the self-consistent forgeries use testset-e4.json and run ID A-E4-<date>-01)
ABLATION_COMMIT_SCOPE=network scripts/ablation/reset.sh
for c in C2:3102 C3:3103; do
  node benchmarks/ablation/run-testset.js --config ${c%:*} --url http://localhost:${c#*:} \
    --run-id A-RND-<date>-01 --testset benchmarks/ablation/testset-random.json
done
python3 benchmarks/ablation/spec/check.py --testset benchmarks/ablation/testset-random.json \
  --run-dir benchmarks/ablation/results/A-RND-<date>-01
```

The test sets are generated from fixed seeds and can be regenerated to identical files:
`node benchmarks/ablation/gen-testset.js` (E1-E3), `python3 benchmarks/ablation/spec/gen-random.py`
(random sequences), `python3 benchmarks/ablation/spec/gen-e4.py` (E4).

## Expected outcomes

- **6.4.1 tampering:** in C1 every tampering attempt succeeds undetected; in C2 none reaches the shared
  ledger, and an edit of one peer's state database is exposed by the other peers.
- **6.4.1 performance:** at 100 TPS a write in C2 takes about 34 times longer than in C1 (73 ms against
  2.1 ms on the reference host); reads stay within a few milliseconds in all configurations; at 500 TPS
  C2 exceeds its write capacity (about 256 successful writes per second on the reference host). C3 does
  not differ measurably from C2.
- **6.4.2:** C3 rejects all 300 injected records of E1-E3, each with the expected error code, and no valid
  record, while C2 accepts all 2,460 records; on the 7,491 random records the chaincode agrees with the
  specification on every record in both configurations; C3 accepts all 200 forged records of E4 but
  rejects the 50 later honest records of E4b as pathway violations.
- **6.3.2:** queries succeed at every rate with average latency at most 0.01 s; uploads saturate at about
  200 TPS on the reference host.

## Clean up

```bash
fabric/network/libchain/network.sh down
scripts/ablation/c1.sh down
```

## License

Apache License 2.0, see `LICENSE`. Third-party material is listed in `NOTICE`.
