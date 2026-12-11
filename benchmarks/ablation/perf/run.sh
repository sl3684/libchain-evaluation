#!/usr/bin/env bash
# Run the six performance cells of one configuration (write/read × 10/100/500).
#
#   run.sh <C1|C2|C3> <run-id> [duration-seconds]
#
# Duration defaults to 60. A 15 s low-rate warmup precedes every cell and is not summarised.
# Cells are separated by a 30 s cooldown. Configurations must be invoked separately.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
PERF_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG="${1:?usage: $0 C1|C2|C3 <run-id> [duration-seconds]}"
RUN_ID="${2:?usage: $0 C1|C2|C3 <run-id> [duration-seconds]}"
DURATION="${3:-60}"
WARMUP_SEC="${WARMUP_SEC:-15}"
WARMUP_RATE="${WARMUP_RATE:-5}"
COOLDOWN_SEC="${COOLDOWN_SEC:-30}"
TIMEOUT="${TIMEOUT:-30s}"
GRACEFUL_STOP="${GRACEFUL_STOP:-30s}"
K6_IMAGE="${K6_IMAGE:-grafana/k6:2.4.0}"
K6_NAME="k6-ablation"

declare -A PORTS=([C1]=3101 [C2]=3102 [C3]=3103)
PORT="${PORTS[$CONFIG]:-}"
[ -n "$PORT" ] || { echo "configuration must be C1, C2 or C3" >&2; exit 2; }
BASE_URL="http://localhost:$PORT"
TOKENS="$ROOT_DIR/fabric/network/libchain/organizations/ablation-tokens.json"
RESULTS="$PERF_DIR/results/$RUN_ID"
SEED_FILE="$PERF_DIR/seed-ids.json"

[ -f "$TOKENS" ] || { echo "token file missing: start a gateway once with scripts/ablation/start-gateway.sh" >&2; exit 1; }
TOKEN="$(jq -r '."battery-manufacturer"' "$TOKENS")"
[ "$TOKEN" != null ] && [ -n "$TOKEN" ] || { echo "battery-manufacturer token missing" >&2; exit 1; }

health() { curl -sS -m 5 "$BASE_URL/healthz"; }

wait_healthy() {
  local i
  for i in $(seq 1 30); do health >/dev/null 2>&1 && return 0; sleep 1; done
  echo "gateway $CONFIG on $BASE_URL is not healthy" >&2
  return 1
}

ensure_gateway() {
  if health >/dev/null 2>&1; then return 0; fi
  echo "starting gateway $CONFIG"
  nohup "$ROOT_DIR/scripts/ablation/start-gateway.sh" "$CONFIG" >"$PERF_DIR/results/$RUN_ID/$CONFIG-gateway.log" 2>&1 &
  wait_healthy
}

clamp() { # clamp <var> <lo> <hi>
  local _n="${!1}"
  if [ "$_n" -lt "$2" ]; then _n="$2"; fi
  if [ "$_n" -gt "$3" ]; then _n="$3"; fi
  printf -v "$1" '%s' "$_n"
}

vus_for() {
  local op="$1" rate="$2"
  if [ "$op" = write ]; then
    PRE_VUS=$((rate * 2)); clamp PRE_VUS 40 500
    MAX_VUS=$((rate * 8)); clamp MAX_VUS 80 2500
  else
    PRE_VUS=$((rate)); clamp PRE_VUS 20 300
    MAX_VUS=$((rate * 4)); clamp MAX_VUS 40 1200
  fi
}

run_k6() {
  local cell="$1" op="$2" rate="$3" duration="$4" run_id="$5" summary="$6" log="$7"
  vus_for "$op" "$rate"
  docker rm -f "$K6_NAME" >/dev/null 2>&1 || true
  docker run --rm --network host \
    --name "$K6_NAME" \
    --user "$(id -u):$(id -g)" \
    -v "$PERF_DIR/load.js:/work/load.js:ro" \
    -v "$SEED_FILE:/work/seed-ids.json:ro" \
    -v "$cell:/out" \
    -e BASE_URL="$BASE_URL" \
    -e TOKEN="$TOKEN" \
    -e OP="$op" \
    -e RATE="$rate" \
    -e DURATION="${duration}s" \
    -e RUN_ID="$run_id" \
    -e PRE_VUS="$PRE_VUS" \
    -e MAX_VUS="$MAX_VUS" \
    -e TIMEOUT="$TIMEOUT" \
    -e GRACEFUL_STOP="$GRACEFUL_STOP" \
    -e SEED_FILE=/work/seed-ids.json \
    -e SUMMARY_PATH="$summary" \
    "$K6_IMAGE" run /work/load.js >"$log" 2>&1
}

mkdir -p "$RESULTS"
ensure_gateway
HEALTH="$(health)"
GIT="$(git -C "$ROOT_DIR" rev-parse --short HEAD)"

if [ ! -f "$SEED_FILE" ]; then
  echo "seeding read working set on $CONFIG"
  node "$PERF_DIR/seed.js" --config "$CONFIG" --url "$BASE_URL"
else
  first="$(jq -r '.[0]' "$SEED_FILE")"
  code="$(curl -sS -o /dev/null -w '%{http_code}' -m 10 -H "Authorization: Bearer $TOKEN" "$BASE_URL/api/v1/batteries/$first")"
  if [ "$code" != 200 ]; then
    echo "seed batteries missing on $CONFIG (GET $first -> $code); seeding"
    node "$PERF_DIR/seed.js" --config "$CONFIG" --url "$BASE_URL"
  fi
fi

echo "run $RUN_ID config=$CONFIG duration=${DURATION}s git=$GIT"
echo "healthz: $HEALTH"

ops=(write read)
rates=(10 100 500)
cell_index=0
total_cells=6
for op in "${ops[@]}"; do
  for rate in "${rates[@]}"; do
    cell_index=$((cell_index + 1))
    cell="$RESULTS/${CONFIG}-${op}-${rate}"
    if [ -f "$cell/meta.json" ] && [ -f "$cell/k6-summary.json" ]; then
      echo "== $CONFIG $op ${rate}/s  ($cell_index/$total_cells) skip (already complete)"
      continue
    fi
    if [ -e "$cell" ]; then
      echo "removing incomplete $cell"
      rm -rf "$cell"
    fi
    mkdir -p "$cell"
    echo "== $CONFIG $op ${rate}/s  ($cell_index/$total_cells)"

    echo "warmup ${WARMUP_SEC}s at ${WARMUP_RATE}/s"
    run_k6 "$cell" "$op" "$WARMUP_RATE" "$WARMUP_SEC" "${RUN_ID}-wu-${op}-${rate}" /out/warmup-k6.json "$cell/warmup-stdout.txt"

    started_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    "$PERF_DIR/collect.sh" --out-dir "$cell" --port "$PORT" --config "$CONFIG" --k6-name "$K6_NAME" &
    COLLECT_PID=$!
    sleep 2
    echo "measured ${DURATION}s at ${rate}/s"
    set +e
    run_k6 "$cell" "$op" "$rate" "$DURATION" "$RUN_ID" /out/k6-summary.json "$cell/k6-stdout.txt"
    k6_status=$?
    set -e
    tail -n 6 "$cell/k6-stdout.txt" || true
    kill "$COLLECT_PID" 2>/dev/null || true
    wait "$COLLECT_PID" 2>/dev/null || true
    ended_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    vus_for "$op" "$rate"

    jq -n \
      --arg runId "$RUN_ID" \
      --arg config "$CONFIG" \
      --arg op "$op" \
      --argjson rate "$rate" \
      --argjson duration "$DURATION" \
      --argjson warmupSec "$WARMUP_SEC" \
      --argjson warmupRate "$WARMUP_RATE" \
      --argjson cooldownSec "$COOLDOWN_SEC" \
      --arg url "$BASE_URL" \
      --arg git "$GIT" \
      --arg startedAt "$started_at" \
      --arg endedAt "$ended_at" \
      --argjson healthz "$HEALTH" \
      --arg timeout "$TIMEOUT" \
      --arg gracefulStop "$GRACEFUL_STOP" \
      --argjson preVus "$PRE_VUS" \
      --argjson maxVus "$MAX_VUS" \
      --argjson k6Exit "$k6_status" \
      --arg kind "$([[ $RUN_ID == dry-* ]] && echo dry-run || echo run)" \
      '{
        runId:$runId, config:$config, operation:$op, targetRate:$rate, durationSec:$duration,
        warmupSec:$warmupSec, warmupRate:$warmupRate, cooldownSec:$cooldownSec,
        url:$url, git:$git, startedAt:$startedAt, endedAt:$endedAt, healthz:$healthz,
        k6:{timeout:$timeout, gracefulStop:$gracefulStop, preAllocatedVUs:$preVus, maxVUs:$maxVus, exitCode:$k6Exit},
        kind:$kind
      }' >"$cell/meta.json"

    if [ "$cell_index" -lt "$total_cells" ]; then
      echo "cooldown ${COOLDOWN_SEC}s"
      sleep "$COOLDOWN_SEC"
    fi
  done
done

echo "done $RUN_ID $CONFIG"
echo "results in $RESULTS"
