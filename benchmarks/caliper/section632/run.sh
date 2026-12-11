#!/usr/bin/env bash
# Section 6.3.2 benchmark of the full platform chaincode (ev-lifecycle) with Hyperledger Caliper.
#   run.sh <run-id> [seconds per round, default 60] [rates, default 1,25,50,100,200,500]
# Recreates the Fabric network, deploys ev-lifecycle, seeds the ledger, runs every round and
# writes results/<run-id>/. Run IDs starting with "dry-" are dry runs (ignored by git).
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CALIPER_DIR="$(cd "$HERE/.." && pwd)"
ROOT_DIR="$(cd "$HERE/../../.." && pwd)"
NET="$ROOT_DIR/fabric/network/libchain/network.sh"
RUN_ID="${1:?usage: $0 <run-id> [seconds] [rates]}"
DURATION="${2:-60}"
RATES="${3:-1,25,50,100,200,500}"
POOL="${POOL:-1500}"
WORKERS="${WORKERS:-2}"
OUT="$HERE/results/$RUN_ID"
[ -e "$OUT" ] && { echo "$OUT already exists; use a new run id" >&2; exit 1; }
mkdir -p "$OUT"

echo "== recreating the Fabric network and deploying ev-lifecycle"
for port in 3000 3101 3102 3103; do  # any gateway still bound to the network being recreated
  pid="$(ss -ltnp 2>/dev/null | grep ":$port " | sed -E 's/.*pid=([0-9]+).*/\1/' | head -n1 || true)"
  [ -n "$pid" ] && kill "$pid" || true
done
"$NET" down >"$OUT/network-down.log" 2>&1
"$NET" up >"$OUT/network-up.log" 2>&1
"$NET" deploy ev-lifecycle "$ROOT_DIR/fabric/chaincode/ev-lifecycle" >"$OUT/deploy.log" 2>&1

echo "== seeding ($POOL assessment targets, $POOL swap vehicles)"
(cd "$CALIPER_DIR" && node section632/seed.js --pool "$POOL") | tee "$OUT/seed.log"
node "$HERE/make-config.js" --duration "$DURATION" --rates "$RATES" --workers "$WORKERS"
cp "$HERE/generated/benchmark.yaml" "$OUT/benchmark.yaml"
{
  echo "runId=$RUN_ID"
  echo "git=$(git -C "$ROOT_DIR" rev-parse --short HEAD)$([ -n "$(git -C "$ROOT_DIR" status --porcelain -- fabric/chaincode/ev-lifecycle fabric/network benchmarks/caliper/section632 ':!benchmarks/caliper/section632/results')" ] && echo ' (uncommitted changes in the benchmarked code)')"
  echo "startedAt=$(date -u +%FT%TZ)"
  echo "duration=$DURATION rates=$RATES workers=$WORKERS pool=$POOL"
  echo "kernel=$(uname -r)"
} >"$OUT/meta.txt"

echo "== running Caliper"
python3 "$HERE/sample.py" "$OUT" &
SAMPLER=$!
trap 'kill $SAMPLER 2>/dev/null || true; pkill -P $SAMPLER 2>/dev/null || true' EXIT
(cd "$CALIPER_DIR" && npx caliper launch manager --caliper-workspace . \
  --caliper-networkconfig section632/generated/network.yaml \
  --caliper-benchconfig section632/generated/benchmark.yaml \
  --caliper-report-path "$OUT/report.html" --caliper-flow-only-test) >"$OUT/caliper.log" 2>&1 || echo "caliper exited with an error; see $OUT/caliper.log"
echo "endedAt=$(date -u +%FT%TZ)" >>"$OUT/meta.txt"
node "$HERE/summarize.js" --run-id "$RUN_ID" || true
