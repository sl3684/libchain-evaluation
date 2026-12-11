#!/usr/bin/env bash
# Repeated performance runs with randomised configuration order.
#
#   repeat.sh <run-prefix> [repetitions, default 5] [seed, default 20261115] [seconds per cell, default 60] [configs, default C0,C1,C2]
#
# After each repetition, validity.js checks the CPU used by processes outside the test. Runs
# continue until <repetitions> valid repetitions exist or MAX_REPS (default 8) have been made;
# only valid repetitions are aggregated. Invalid ones stay on disk and in the validity report.
#
# Repetition i runs every configuration once, in an order shuffled with (seed, i), and writes
# results/<run-prefix>-r<i>/. Before each configuration the whole system is reset to an empty state
# (scripts/ablation/reset.sh), so no configuration runs on a ledger or registry that an earlier
# one has filled. The order actually used is recorded in order.txt. Aggregate with
#   node aggregate.js --prefix <run-prefix>
set -euo pipefail
PERF_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$PERF_DIR/../../.." && pwd)"
PREFIX="${1:?usage: $0 <run-prefix> [repetitions] [seed] [seconds] [configs]}"
REPS="${2:-5}"
SEED="${3:-20261115}"
DURATION="${4:-60}"
CONFIGS="${5:-C0,C1,C2}"

[ -z "$(git -C "$ROOT_DIR" status --porcelain -- . ':!benchmarks/ablation/perf/results' ':!benchmarks/caliper/section632/results')" ] \
  || [[ "$PREFIX" == dry-* ]] || { echo "commit your changes before a formal run (or use a dry- prefix)" >&2; exit 1; }

MAX_REPS="${MAX_REPS:-8}"
for i in $(seq 1 "$MAX_REPS"); do
  RUN_ID="$PREFIX-r$i"
  OUT="$PERF_DIR/results/$RUN_ID"
  mkdir -p "$OUT"
  ORDER="$(python3 -c "import random,sys; c=sys.argv[1].split(','); random.Random('$SEED-$i').shuffle(c); print(' '.join(c))" "$CONFIGS")"
  { echo "repetition=$i seed=$SEED order=$ORDER"; echo "git=$(git -C "$ROOT_DIR" rev-parse --short HEAD)"; echo "started=$(date -u +%FT%TZ)"; } >"$OUT/order.txt"
  echo "== repetition $i (at most $MAX_REPS): $ORDER"
  for config in $ORDER; do
    echo "-- reset before $config"
    "$ROOT_DIR/scripts/ablation/reset.sh" >"$OUT/reset-$config.log" 2>&1
    echo "-- $config"
    "$PERF_DIR/run.sh" "$config" "$RUN_ID" "$DURATION" >"$OUT/run-$config.log" 2>&1
  done
  echo "finished=$(date -u +%FT%TZ)" >>"$OUT/order.txt"
  node "$PERF_DIR/summarize.js" --run-id "$RUN_ID" >/dev/null
  node "$PERF_DIR/validity.js" --prefix "$PREFIX" >/dev/null
  VALID="$(node -e "console.log(require('$PERF_DIR/results/$PREFIX-validity.json').runs.filter(r=>r.valid).length)")"
  echo "== valid repetitions so far: $VALID/$REPS"
  [ "$VALID" -ge "$REPS" ] && break
done
node "$PERF_DIR/aggregate.js" --prefix "$PREFIX"
