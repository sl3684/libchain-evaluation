# Experiment record

Record of the formal runs behind Sections 6.3.2 and 6.4 of the manuscript: what was run, when, with which
parameters, and where the actual procedure departed from the plan. Configurations are given with the
manuscript's labels (C1 centralized registry, C2 blockchain only, C3 blockchain + REA); the run files use
the earlier labels C0, C1, C2 for the same configurations (see `README.md`). Times are UTC; the dates in
run IDs and the dates of design decisions are local dates of the host (US Eastern time), so a run ID can
carry the previous day's date (for example `R632-20261115-01`, started 2026-11-16 03:59 UTC). Hardware and
software versions are in `ENVIRONMENT.md`; file formats in `DATA.md`.

## Rules followed for every formal run

- A run is formal only if its test design was fixed beforehand, the ledger and the registry were reset
  (`scripts/ablation/reset.sh`), and the code under test was committed. Dry runs (run IDs `dry-*`) only
  check the tooling and are not reported.
- Every run records the code version, the chaincode name, version and sequence, the random seed and its
  raw logs. Raw logs are never deleted or overwritten; a rerun gets a new run ID.
- Commit IDs in the run files refer to the authors' development history, which is not part of this
  repository. The code in this repository is the code under test of these runs, with the changes listed in
  `README.md` (labels, ports, chaincode names, comments, documentation).

## Formal runs used in the manuscript

| Run ID | Date | Section | Configurations | Code version | Seed | Parameters | Outcome |
|---|---|---|---|---|---|---|---|
| `R632-20261115-01` | 2026-11-16 03:59–04:43 | 6.3.2 | full platform, chaincode `ev-lifecycle` 1.0 / 1 | `c19be2a` | — | Caliper 0.6.0, 2 workers, six functions × six rates (1, 25, 50, 100, 200, 500 TPS), 60 s per round, seed pool 1,500 | 36 rounds completed |
| `B-20261113-02` | 2026-11-13 from 18:19 | 6.4.1 tampering | C1, C2 (chaincode 1.0 / 1); MongoDB 7.0.48 | `2bb2a1f` | — | T1-T4 on C1; T1-T3 through the ledger and T4 on C2 with LevelDB; after a reset, T1-T3 by editing a peer's state database with CouchDB 3.1 | Table 4 |
| `B-REP3-20261116-r1` … `-r5` | 2026-11-16 16:51–20:50 | 6.4.1 performance | C1, C2, C3 | `c660953` | 20261115 (configuration order) | k6 2.4.0, write and read at 10, 100, 500 TPS, 60 s per cell, 15 s warm-up at 5 requests/s, 30 s cool-down, 30 s HTTP timeout, 1,000 preloaded batteries; gateway returns after commit on its own organization's peers | 5 of 5 repetitions valid; Figure 9, Table S4 |
| `A-20261113-03` | 2026-11-13 17:46–17:47 | 6.4.2 E1-E3 | C2, C3 (chaincode 1.0 / 1) | `19f0434` | 20261113 | 2,460 records, 20 sequences in flight, gateway returns after commit on every peer | Table 5 |
| `A-RND-20261116-01` | 2026-11-16 05:20–05:22 | 6.4.2 random sequences | C2, C3 | `a2c1153` | 20261115 | 1,500 sequences, 7,491 records, 20 in flight, commit on every peer | 7,491/7,491 agree with the specification in both configurations |
| `A-E4-20261116-01` | 2026-11-16 05:25 | 6.4.2 E4a, E4b | C2, C3 | `a2c1153` | 20261115 | 100 sequences, 590 records, 20 in flight, commit on every peer | 590/590 agree with the specification in both configurations |

Configuration order of the performance repetitions (drawn from seed 20261115 and the repetition number):
r1 C3, C1, C2; r2 C1, C2, C3; r3 C2, C1, C3; r4 C2, C1, C3; r5 C1, C3, C2. The system was reset before each
configuration. Foreign CPU (processes outside the experiment, mean per cell) stayed at or below 22.8% of one
core in every cell against the limit of 25% (`B-REP3-20261116-validity.md`).

## Runs not used in the manuscript

These runs are not included in this repository. They are listed so that every formal run is accounted for.

| Run ID | Section | Reason |
|---|---|---|
| `A-20261113-01` | 6.4.2 E1-E3 | Three records in C2 failed for a reason outside the REA checks, and the gateway did not yet log the full error. Logging was improved and the run repeated. |
| `A-20261113-02` | 6.4.2 E1-E3 | One record in C2 failed with "peer endorsements do not match" (deviation 3). Accept and reject counts were identical to `A-20261113-03`. |
| `B-20261113-01` | 6.4.1 performance | Single run of C1 and C2 before the design was changed to five randomized repetitions with C3 (deviation 1). Kept by the authors as a preliminary measurement. |
| `B-REP-20261116-r1` … `-r5` | 6.4.1 performance | In repetitions 2 and 4, load outside the experiment (about 0.5–1 extra core) was observed, which widened the confidence intervals. Set aside on that observation, before the validity rule existed (deviation 2); kept by the authors for comparison. Rerun as `B-REP3-20261116`. |
| `B-REP2-20261116` | 6.4.1 performance | Stopped by the operator after two cells of the first repetition; a desktop application had been reopened on the host during the run. Restarted unchanged as `B-REP3-20261116`. |

## Deviations

1. **Design extended after the first formal runs (2026-11-16).** The first round of formal runs consisted of
   the E1-E3 test set (6.4.2) and a single performance run of C1 and C2 (6.4.1). After these results were
   seen, the design was extended. In 6.4.2, because the injected errors and the REA checks follow the same
   rules, a full rejection rate shows only that the predefined errors are caught; the random sequences
   checked against an independent specification and the self-consistent forgeries (E4) were added to
   address this limit. In 6.4.1, C3 and five repetitions in randomized order were added. The extensions
   were fixed in writing on 2026-11-15, before their own formal runs. The E1-E3 run and its results were
   kept unchanged as part of 6.4.2.
2. **Host interference and the validity check (2026-11-16).** In `B-REP-20261116`, repetitions 2 and 4 were
   disturbed by load outside the experiment. Its source could not be identified because per-process CPU was
   not yet recorded; the host runs as a VirtualBox guest, which does not report steal time. In response,
   and after the `B-REP-20261116` results had been recorded, per-process sampling (`perf/procs.py`), a
   validity rule and a stopping rule were added (`perf/validity.js`) and fixed before the rerun: a cell is
   valid if foreign CPU averages at most 25% of one core, a repetition is valid if all 18 cells are valid,
   and runs continue until five valid repetitions (at most eight). The rule was therefore not used to
   discard `B-REP-20261116`, which has no per-process samples and cannot be checked against it; that run
   was set aside because of the interference observed while it ran, and its data are kept by the authors
   for comparison. All performance results in the manuscript come from `B-REP3-20261116`, whose five
   repetitions all met the rule, so no extra repetition was needed. Load on the physical host outside the
   virtual machine remains invisible to this check.
3. **Commit scope of the gateway in 6.4.2 (2026-11-13).** In the first two E1-E3 runs, three and one C2
   records failed outside the REA checks. The cause of the three failures in the first run was not logged;
   the failure in the second run, after logging was improved, was a mismatch of endorsements: the gateway
   returned once its own organization's peers had committed, and the next record of the same battery was
   sometimes endorsed by a peer of the other organization that had not yet committed the previous one. From `A-20261113-03` on, the 6.4.2 runs wait for commit on every peer
   (`ABLATION_COMMIT_SCOPE=network`). The performance runs keep the default (own organization's peers).
4. **State database.** Editing a peer's state database (6.4.1, T1-T3 around the ledger) requires CouchDB 3.1;
   all other tests, including all performance runs, use LevelDB.
5. **Reduced prototype.** Section 6.4 uses a reduced chaincode and a separate REST gateway that cover the
   end-of-life subset of the lifecycle; its numbers are not mixed with those of the full platform in 6.3.2.
6. **Fabric version.** The Fabric peer and orderer images are 2.5.14, the host command-line tools 2.5.10;
   both are pinned in `scripts/setup.sh` and listed in `ENVIRONMENT.md`.
7. **`R632-20261115-01` marked "uncommitted changes".** At the time of the run the working tree held
   uncommitted files outside the code under test (the run's own result directory and unrelated ablation
   scripts); the chaincode, network and benchmark scripts were those of `c19be2a`. The runner was then
   changed to check only the code under test.
8. **Configuration labels.** The runs were recorded under the labels C0, C1, C2 and renumbered to C1, C2, C3
   afterwards to match the manuscript (`benchmarks/ablation/legacy-naming.json`).
