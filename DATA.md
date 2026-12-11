# Result files

Format of every file in the formal run directories listed in `README.md`. Times are UTC. Unless stated
otherwise, CPU is given in percent of one core (100% = one core fully busy).

**Configuration labels.** The formal runs were recorded before the configurations were renumbered to match
the manuscript. Their file names and the `config` fields inside them use the earlier labels: `C0` = C1
(centralized registry, MongoDB), `C1` = C2 (blockchain only), `C2` = C3 (blockchain + REA). This file
describes them with those recorded labels and gives the manuscript's label in brackets. New runs use the
manuscript's labels throughout (see the table in `README.md` and `benchmarks/ablation/legacy-naming.json`).

## Section 6.4.2 semantic consistency — `benchmarks/ablation/results/<run-id>/`

### Test sets — `benchmarks/ablation/testset*.json`

| File | Test | Generator (fixed seed) | Content |
|---|---|---|---|
| `testset.json` | E1-E3 fault injection | `gen-testset.js` | 100 valid lifecycle sequences and 100 sequences per error type E1-E3; each error sequence is a valid sequence with exactly one injected invalid record |
| `testset-random.json` | random sequences | `spec/gen-random.py` | 1,500 random sequences (7,491 records), each record labelled with the outcome the independent specification `spec/spec.py` predicts for C2 and C3 (`expected`) |
| `testset-e4.json` | self-consistent forgeries (E4) | `spec/gen-e4.py` | 100 sequences (590 records): 50 of type `E4a` (forged records last) and 50 of type `E4b` (an honest maintenance record follows); record categories `valid`, `fabricated`, `honest-after-fabrication`; predictions in `expected` as above |

Error types of the fault-injection test set, and the error code expected from C3 for each:

| Type | Injected record | Expected code on C3 |
|---|---|---|
| E1 | recycling claim while the battery is in service and has no assessment | `REA_STATE` |
| E2 | event that conflicts with the battery's end-of-life pathway | `REA_PATHWAY` |
| E3 | production or maintenance record submitted by a recycler identity | `REA_ROLE` |

### `C1.jsonl` [C2], `C2.jsonl` [C3] — one JSON object per submitted record

In new runs the files are named `C2.jsonl` and `C3.jsonl`.

| Field | Meaning |
|---|---|
| `time` | submission time |
| `runId`, `config` | run ID and configuration (recorded label) |
| `sequence`, `sequenceType`, `variant`, `index` | sequence ID, its type (`VALID`, `E1`-`E3` in the fault-injection test set; `RANDOM` in the random sequences; `E4a`, `E4b` in the forgeries), generator variant, position of the record in the sequence |
| `batteryId` | battery ID on the ledger (run ID + sequence, so runs never collide) |
| `recordId`, `event`, `role` | record ID, lifecycle event type, agent role of the submitting identity |
| `label`, `errorType`, `expectedCode` | ground truth from the test set: `valid` or `invalid` (in the random sequences and the forgeries, as the specification predicts for C3), error type, expected rejection code |
| `httpStatus`, `code`, `message` | gateway response: HTTP status, error code (`REA_STATE`, `REA_PATHWAY`, `REA_ROLE`, `BAD_REQUEST`, `NOT_FOUND`, `DUPLICATE`, ...), error text |
| `outcome` | `accepted` (HTTP 201), `rea_rejected` (an REA code), `basic_rejected` (`BAD_REQUEST`, `NOT_FOUND`, `DUPLICATE`), or `failed` (anything else, e.g. timeout) |
| `latencyMs` | time from submission to the gateway's response, which returns after the record is committed |

### `C1.meta.json` [C2], `C2.meta.json` [C3]

Run parameters: gateway configuration and chaincode (`gateway.store`), REA switch (`gateway.settings.reaEnabled`),
commit scope, test set seed, number of records, concurrency (sequences in flight), start time, duration,
and outcome counts.

### `summary.json`, `summary.md` (fault-injection test set, written by `analyze.js`)

Per configuration, per group (`E1`, `E2`, `E3`, `allInjected`, `E1andE2`, `valid`): number of records `n`,
counts `accepted`, `reaRejected`, `basicRejected`, `failed`, the rejection `rate` (only REA rejections
count) and its 95% Wilson interval `ci95`. Also: whether rejection codes matched the expected code
(`codeMatches`, `codeMismatches`), how many valid sequences were accepted in full, and the mean latency.
The rejection rate of `allInjected` and the false rejection rate (`valid`) are those of Table 5; the
interception rate φ̂ is the rate of `E1andE2` in C3. Rerunning `analyze.js` on the formal run writes the
same numbers keyed by the manuscript's labels.

### `spec-check.json`, `spec-check.md` (random sequences and forgeries, written by `spec/check.py`)

Per configuration: `records`, `agree` (records whose observed outcome equals the specification's
prediction), its 95% interval `ci95`, the list of `mismatches`, records lost to infrastructure failures
(excluded from the agreement), the confusion `matrix` (`predicted->observed`), and agreement by category
(`byCategory`).

## Section 6.4.1 tampering — `benchmarks/ablation/tamper/results/B-20261113-02/`

| File | Content |
|---|---|
| `c0.log` [C1] | T1-T4 on C1 by database accounts: database reply, document before and after, `change made: YES/NO`, number of history entries |
| `c1-layer1.log` [C2] | T1-T3 on C2 through the ledger: one organization's administrator installs a modified chaincode; endorsement result, document before and after, history entries, cross-peer comparison |
| `c1-t4.log` [C2] | T4 on C2 through the gateway and the chaincode with the recycler identity |
| `c1-layer2.log` [C2] | T1-T3 on C2 by editing one peer's CouchDB state database directly: what the tampered and an honest peer return, ledger history, cross-peer comparison (`RESULT: MISMATCH`), next endorsement by the tampered peer |
| `meta.txt` | code version, start time, state databases used |

## Section 6.4.1 performance — `benchmarks/ablation/perf/results/`

`B-REP3-20261116-r<i>/` is repetition *i*; cell directories and `order.txt` use the recorded labels. `order.txt` gives the seed and the configuration order of that
repetition, `reset-<config>.log` and `run-<config>.log` the console output, and `summary.json/.md` the
summary of its 18 cells.

### One cell — `<config>-<write|read>-<rate>/`

| File | Content |
|---|---|
| `meta.json` | configuration, operation, target rate (requests/s), duration, warm-up and cool-down settings, gateway URL, code version, start/end time, gateway `/healthz` reply |
| `k6-summary.json` | `compact`: k6 aggregates (requests, iterations, dropped iterations, success/failure counts, latency distribution of all and of successful requests, status codes, virtual users); `metrics`: full k6 metric dump |
| `warmup-k6.json`, `warmup-stdout.txt`, `k6-stdout.txt` | warm-up (15 s at 5 requests/s, not analysed) and k6 console output |
| `host-cpu.csv` | `timestamp, cpu_pct, ncpu`: host CPU busy, 100% = all cores |
| `gateway.csv` | `timestamp, pid, cpu_pct, rss_bytes`: gateway process |
| `containers.csv` | `timestamp, name, cpu_pct, mem_bytes, kind`: one row per container per second; `kind` is `storage` (Fabric or MongoDB containers) or `k6` |
| `procs.tsv` | `epoch, pid, comm, cpu_pct, kind`: every process using at least 0.5% of a core in that second; `kind` is `container`, `gateway`, `infra` (Docker), `tool` (samplers), `kernel` or `foreign`; only `foreign` counts against the validity check |
| `host-mpstat.log`, `gateway-pidstat.log`, `docker-stats.log`, `collect.meta`, `procs.err` | raw sampler output |

### `summary.json` rows (per repetition)

`config` (recorded label in the formal run; `summarize.js` writes manuscript labels when rerun);
`throughput` successful requests/s; `successRate` %; `latencyAvgMs`, `latencyP50Ms`, `latencyP95Ms`,
`latencyP99Ms`, `latencyMaxMs`; `actualSendRate` requests/s actually sent; `hostCpu` % of all cores;
`gatewayCpu`, `storageCpu` (sum over storage containers), `k6Cpu` % of one core; `memPeakBytes` peak of
gateway RSS plus storage container memory, in bytes; `failures` failure codes and counts.

### `B-REP3-20261116-aggregate.json/.md`

Per configuration, operation and rate (`cells`): for each metric above, `n` (valid repetitions), `mean`,
`sd` and the Student-t 95% interval `ci95`. In this file `memPeakBytes` is converted to MB. The committed file uses the recorded labels;
rerunning `aggregate.js` gives the same cells with the manuscript's labels, and `plot.py` labels Figure 9
C1-C3 from either. `runs` lists
the repetitions used and `excluded` those left out by the validity check.

### `B-REP3-20261116-validity.json/.md`

Foreign CPU per cell and repetition against the limit (`limit`, % of one core); a repetition is valid
only if all its cells are within the limit.

## Section 6.3.2 — `benchmarks/caliper/section632/results/R632-20261115-01/`

| File | Content |
|---|---|
| `summary.json`, `summary.md` | one row per round (3 data sources x upload/query x 6 rates = 36): `name`, `source`, `kind` (upload or query), `targetTps`, `succ`, `fail`, `sendRate`, `minLat`/`avgLat`/`maxLat` (s), `throughput` (Caliper), `successTps` (successful transactions divided by the round's time window), `successPct`, `fabricCpuPct` (sum over Fabric containers, % of one core), `fabricMemPeakMb`, `hostCpuPct` (% of all cores) |
| `caliper.log`, `report.html`, `benchmark.yaml` | Caliper console log (source of the result table), HTML report, generated benchmark configuration |
| `containers.tsv` | `epoch, name, cpu % of one core, memory MiB`, one line per container per second |
| `host.tsv` | `epoch, busy % of all cores`, one line per second |
| `meta.txt` | run ID, code version, start/end time, round duration, rates, Caliper workers, seed pool size, kernel |
| `network-up.log`, `network-down.log`, `deploy.log`, `seed.log` | console output of network creation, chaincode deployment and ledger seeding |
| `figure.svg` | figure generated by `plot.py` |

The successful throughput reported in Section 6.3.2 and plotted by `plot.py` is Caliper's `throughput`
multiplied by the success share `succ / (succ + fail)`, not `successTps`.
