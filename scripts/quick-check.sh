#!/usr/bin/env bash
# Quick check that every experiment pipeline runs end to end on this machine (about 45 minutes).
# Deterministic outcomes (tampering, semantic consistency) are compared with the formal runs in this
# repository; performance runs use short cells and only check that every cell completed, because
# absolute numbers depend on the host.
#
#   scripts/quick-check.sh              all parts
#   scripts/quick-check.sh tamper a0    selected parts: tamper perf a0 a3 s632
#
# Outputs go to results/dry-quick-<timestamp>* directories and driver logs to .quick-check/, all ignored by git.
# Run scripts/setup.sh once first. Stops and recreates the Fabric network, C0 and the gateways.
set -uo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"
STAMP="$(date +%Y%m%d-%H%M%S)"
RUN="dry-quick-$STAMP"
PARTS=("$@"); [ ${#PARTS[@]} -eq 0 ] && PARTS=(tamper perf a0 a3 s632)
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
  $AB/tamper/run-c0.sh       >"$out/c0.log" 2>&1
  $AB/tamper/run-c1-tx.sh    >"$out/c1-layer1.log" 2>&1
  $AB/tamper/run-c1-t4.sh    >"$out/c1-t4.log" 2>&1
  scripts/ablation/reset.sh couchdb >"$out/reset-couchdb.log" 2>&1 || bad "reset (CouchDB), see $out/reset-couchdb.log"
  $AB/tamper/run-c1-statedb.sh >"$out/c1-layer2.log" 2>&1
  local f p
  for f in c0 c1-layer1 c1-t4; do
    for p in 'change made *: YES' 'change made *: NO'; do
      check "$f: '${p/ \*/}'" "$(count "$p" "$out/$f.log")" "$(count "$p" "$ref/$f.log")"
    done
  done
  check "c1-layer2: cross-peer mismatches detected" "$(count 'RESULT: MISMATCH' "$out/c1-layer2.log")" "$(count 'RESULT: MISMATCH' "$ref/c1-layer2.log")"
}

part_perf() {
  local out="$AB/perf/results/$RUN" c cells
  info "Section 6.4.1 performance, 10 s cells (formal run B-REP3-20261116 uses 60 s x 5 repetitions)"
  scripts/ablation/reset.sh >"$LOG/reset-before-perf.log" 2>&1 || bad "reset before perf, see $LOG/reset-before-perf.log"
  for c in C0 C1 C2; do
    $AB/perf/run.sh "$c" "$RUN" 10 >"$LOG/perf-$c.log" 2>&1 || bad "perf $c, see $LOG/perf-$c.log"
  done
  node $AB/perf/summarize.js --run-id "$RUN" >"$LOG/perf-summarize.log" 2>&1 || bad "perf summarize"
  cells="$(ls "$out"/*/k6-summary.json 2>/dev/null | wc -l)"
  check "perf: completed cells" "$cells" 18
  [ -f "$out/summary.md" ] && echo "   summary: $out/summary.md"
}

a0_counts() { # per configuration and group: accepted / REA-rejected / basic-rejected
  node -e '
    const s = require(process.argv[1]);
    for (const [c, v] of Object.entries(s.configs))
      for (const [g, x] of Object.entries(v.groups)) console.log(c, g, x.accepted, x.reaRejected, x.basicRejected);
  ' "$ROOT_DIR/$1"
}

part_a0() {
  local id="$RUN-a0"
  info "Section 6.4.2 A0 targeted injection (formal run A-20261113-03)"
  ABLATION_COMMIT_SCOPE=network scripts/ablation/reset.sh >"$LOG/reset-before-A0.log" 2>&1 || bad "reset before A0, see $LOG/reset-before-A0.log"
  node $AB/run-testset.js --config C1 --url http://localhost:3101 --run-id "$id" >>"$LOG/a0.log" 2>&1 || bad "A0 C1 run"
  node $AB/run-testset.js --config C2 --url http://localhost:3102 --run-id "$id" >>"$LOG/a0.log" 2>&1 || bad "A0 C2 run"
  node $AB/analyze.js --run-id "$id" >>"$LOG/a0.log" 2>&1 || bad "A0 analyze"
  if diff <(a0_counts "$AB/results/$id/summary.json") <(a0_counts "$AB/results/A-20261113-03/summary.json") >/dev/null; then
    ok "A0: per-group outcomes identical to the formal run"
  else
    bad "A0: outcomes differ from the formal run (compare $AB/results/$id/summary.md)"
  fi
}

part_a3() {
  local id="$RUN-a3" c
  info "Section 6.4.2 A3 self-consistent fabricated records, checked against the independent specification"
  ABLATION_COMMIT_SCOPE=network scripts/ablation/reset.sh >"$LOG/reset-before-A3.log" 2>&1 || bad "reset before A3, see $LOG/reset-before-A3.log"
  for c in C1:3101 C2:3102; do
    node $AB/run-testset.js --config "${c%:*}" --url "http://localhost:${c#*:}" --run-id "$id" \
      --testset $AB/testset-e4.json >>"$LOG/a3.log" 2>&1 || bad "A3 ${c%:*} run"
  done
  python3 $AB/spec/check.py --testset $AB/testset-e4.json --run-dir "$AB/results/$id" >>"$LOG/a3.log" 2>&1 || bad "A3 spec check"
  local agree
  agree="$(node -e '
    const s = require(process.argv[1]);
    console.log(Object.entries(s.configs).map(([c, v]) => `${c}:${v.agree}/${v.records}`).join(" "));
  ' "$ROOT_DIR/$AB/results/$id/spec-check.json" 2>/dev/null)"
  check "A3: agreement with the specification" "$agree" "C1:590/590 C2:590/590"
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
    tamper|perf|a0|a3|s632) "part_$p" ;;
    *) echo "unknown part: $p (tamper perf a0 a3 s632)" >&2; exit 2 ;;
  esac
done

echo
if [ ${#FAILED[@]} -eq 0 ]; then
  printf '\033[0;32mAll checks passed.\033[0m\n'
else
  printf '\033[0;31m%d check(s) failed:\033[0m\n' "${#FAILED[@]}"; printf '  - %s\n' "${FAILED[@]}"; exit 1
fi
