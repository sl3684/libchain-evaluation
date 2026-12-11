#!/usr/bin/env bash
# Quick check that every experiment pipeline runs end to end on this machine (about 45 minutes).
# Deterministic outcomes (tampering, semantic consistency) are compared with the formal runs in this
# repository; performance runs use short cells and only check that every cell completed, because
# absolute numbers depend on the host.
#
#   scripts/quick-check.sh              all parts
#   scripts/quick-check.sh tamper e123  selected parts: tamper perf e123 e4 s632
#
# Outputs go to results/dry-quick-<timestamp>* directories and driver logs to .quick-check/, all ignored by git.
# Run scripts/setup.sh once first. Stops and recreates the Fabric network, the C1 registry and the gateways.
# Configurations carry the manuscript's labels (C1 registry, C2 Fabric, C3 Fabric + REA). The formal runs
# used as references were recorded under earlier labels (benchmarks/ablation/legacy-naming.json).
set -uo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"
STAMP="$(date +%Y%m%d-%H%M%S)"
RUN="dry-quick-$STAMP"
PARTS=("$@"); [ ${#PARTS[@]} -eq 0 ] && PARTS=(tamper perf e123 e4 s632)
AB=benchmarks/ablation
LOG="$ROOT_DIR/.quick-check/$STAMP"; mkdir -p "$LOG"
FAILED=()

info() { printf '\n\033[0;34m== %s\033[0m\n' "$*"; }
ok()   { printf '\033[0;32m   PASS\033[0m %s\n' "$*"; }
bad()  { printf '\033[0;31m   FAIL\033[0m %s\n' "$*"; FAILED+=("$*"); }
check() { if [ "$2" = "$3" ]; then ok "$1 ($2)"; else bad "$1: got $2, expected $3"; fi; }
count() { grep -c -- "$1" "$2" 2>/dev/null || true; }

part_tamper() {
  local out="$AB/tamper/results/$RUN" ref="$AB/tamper/results/B-20261113-02"
  mkdir -p "$out"
  info "Section 6.4.1 tampering (formal run B-20261113-02)"
  scripts/ablation/reset.sh >"$out/reset-leveldb.log" 2>&1 || bad "reset (LevelDB), see $out/reset-leveldb.log"
  $AB/tamper/run-c1.sh       >"$out/c1.log" 2>&1
  $AB/tamper/run-c2-tx.sh    >"$out/c2-layer1.log" 2>&1
  $AB/tamper/run-c2-t4.sh    >"$out/c2-t4.log" 2>&1
  scripts/ablation/reset.sh couchdb >"$out/reset-couchdb.log" 2>&1 || bad "reset (CouchDB), see $out/reset-couchdb.log"
  $AB/tamper/run-c2-statedb.sh >"$out/c2-layer2.log" 2>&1
  local pair f old p
  # <log of this run>:<log of the formal run, named under the earlier labels>
  for pair in c1:c0 c2-layer1:c1-layer1 c2-t4:c1-t4; do
    f="${pair%%:*}"; old="${pair#*:}"
    for p in 'change made *: YES' 'change made *: NO'; do
      check "$f: '${p/ \*/}'" "$(count "$p" "$out/$f.log")" "$(count "$p" "$ref/$old.log")"
    done
  done
  check "c2-layer2: cross-peer mismatches detected" "$(count 'RESULT: MISMATCH' "$out/c2-layer2.log")" "$(count 'RESULT: MISMATCH' "$ref/c1-layer2.log")"
}

part_perf() {
  local out="$AB/perf/results/$RUN" c cells
  info "Section 6.4.1 performance, 10 s cells (formal run B-REP3-20261116 uses 60 s x 5 repetitions)"
  scripts/ablation/reset.sh >"$LOG/reset-before-perf.log" 2>&1 || bad "reset before perf, see $LOG/reset-before-perf.log"
  for c in C1 C2 C3; do
    $AB/perf/run.sh "$c" "$RUN" 10 >"$LOG/perf-$c.log" 2>&1 || bad "perf $c, see $LOG/perf-$c.log"
  done
  node $AB/perf/summarize.js --run-id "$RUN" >"$LOG/perf-summarize.log" 2>&1 || bad "perf summarize"
  cells="$(ls "$out"/*/k6-summary.json 2>/dev/null | wc -l)"
  check "perf: completed cells" "$cells" 18
  [ -f "$out/summary.md" ] && echo "   summary: $out/summary.md"
}

e123_counts() { # per configuration and group: accepted / REA-rejected / basic-rejected
  node -e '
    const s = require(process.argv[1]);
    for (const [c, v] of Object.entries(s.configs))
      for (const [g, x] of Object.entries(v.groups)) console.log(c, g, x.accepted, x.reaRejected, x.basicRejected);
  ' "$ROOT_DIR/$1"
}

part_e123() {
  local id="$RUN-e123"
  info "Section 6.4.2 E1-E3 fault-injection test set (formal run A-20261113-03)"
  ABLATION_COMMIT_SCOPE=network scripts/ablation/reset.sh >"$LOG/reset-before-e123.log" 2>&1 || bad "reset before E1-E3, see $LOG/reset-before-e123.log"
  node $AB/run-testset.js --config C2 --url http://localhost:3102 --run-id "$id" >>"$LOG/e123.log" 2>&1 || bad "E1-E3 C2 run"
  node $AB/run-testset.js --config C3 --url http://localhost:3103 --run-id "$id" >>"$LOG/e123.log" 2>&1 || bad "E1-E3 C3 run"
  node $AB/analyze.js --run-id "$id" >>"$LOG/e123.log" 2>&1 || bad "E1-E3 analyze"
  # The committed summary.json of the formal run labels C2 and C3 as C1 and C2.
  if diff <(e123_counts "$AB/results/$id/summary.json") \
          <(e123_counts "$AB/results/A-20261113-03/summary.json" | sed 's/^C2 /C3 /; s/^C1 /C2 /') >/dev/null; then
    ok "E1-E3: per-group outcomes identical to the formal run"
  else
    bad "E1-E3: outcomes differ from the formal run (compare $AB/results/$id/summary.md)"
  fi
}

part_e4() {
  local id="$RUN-e4" c
  info "Section 6.4.2 E4 self-consistent forgeries, checked against the independent specification"
  ABLATION_COMMIT_SCOPE=network scripts/ablation/reset.sh >"$LOG/reset-before-e4.log" 2>&1 || bad "reset before E4, see $LOG/reset-before-e4.log"
  for c in C2:3102 C3:3103; do
    node $AB/run-testset.js --config "${c%:*}" --url "http://localhost:${c#*:}" --run-id "$id" \
      --testset $AB/testset-e4.json >>"$LOG/e4.log" 2>&1 || bad "E4 ${c%:*} run"
  done
  python3 $AB/spec/check.py --testset $AB/testset-e4.json --run-dir "$AB/results/$id" >>"$LOG/e4.log" 2>&1 || bad "E4 spec check"
  local agree
  agree="$(node -e '
    const s = require(process.argv[1]);
    console.log(Object.entries(s.configs).map(([c, v]) => `${c}:${v.agree}/${v.records}`).join(" "));
  ' "$ROOT_DIR/$AB/results/$id/spec-check.json" 2>/dev/null)"
  check "E4: agreement with the specification" "$agree" "C2:590/590 C3:590/590"
}

part_s632() {
  local id="$RUN"
  info "Section 6.3.2 Caliper benchmark, 5 s rounds (formal run R632-20261115-01 uses 60 s)"
  benchmarks/caliper/section632/run.sh "$id" 5 >"$LOG/s632.log" 2>&1 || bad "6.3.2 run, see $LOG/s632.log"
  local rounds
  rounds="$(node -e 'const s = require(process.argv[1]); console.log(s.length)' \
    "$ROOT_DIR/benchmarks/caliper/section632/results/$id/summary.json" 2>/dev/null || echo 0)"
  check "6.3.2: rounds summarised" "$rounds" 36
}

for p in "${PARTS[@]}"; do
  case "$p" in
    tamper|perf|e123|e4|s632) "part_$p" ;;
    *) echo "unknown part: $p (tamper perf e123 e4 s632)" >&2; exit 2 ;;
  esac
done

echo
if [ ${#FAILED[@]} -eq 0 ]; then
  printf '\033[0;32mAll checks passed.\033[0m\n'
else
  printf '\033[0;31m%d check(s) failed:\033[0m\n' "${#FAILED[@]}"; printf '  - %s\n' "${FAILED[@]}"; exit 1
fi
