#!/usr/bin/env bash
# Bring every configuration of the ablation study to a clean, empty state:
#   - Fabric network recreated (ledger wiped), libchain-c2 and libchain-c3 deployed and initialised
#   - MongoDB (C1) recreated (data wiped)
#   - gateways C1, C2, C3 restarted on ports 3101, 3102, 3103
# Formal runs start from here.
#   reset.sh [leveldb|couchdb]      state database of the Fabric peers, default leveldb
# ABLATION_COMMIT_SCOPE=network makes the Fabric gateways return only after a write is committed on
# every peer (used for Section 6.4.2, where records of one battery are submitted back to back).
set -euo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
NET="$ROOT_DIR/fabric/network/libchain/network.sh"
CC="$ROOT_DIR/fabric/chaincode/libchain-reduced"
LOG_DIR="$ROOT_DIR/benchmarks/ablation/.logs"
STATE_DB="${1:-leveldb}"
mkdir -p "$LOG_DIR"

echo "== stopping gateways"
for port in 3101 3102 3103; do
  pid="$(ss -ltnp 2>/dev/null | grep ":$port " | sed -E 's/.*pid=([0-9]+).*/\1/' | head -n1 || true)"
  [ -n "$pid" ] && kill "$pid" || true
done

echo "== recreating the Fabric network ($STATE_DB)"
"$NET" down >"$LOG_DIR/network-down.log" 2>&1
STATE_DB="$STATE_DB" "$NET" up >"$LOG_DIR/network-up.log" 2>&1
"$NET" deploy libchain-c2 "$CC" >"$LOG_DIR/deploy-c2.log" 2>&1
"$NET" deploy libchain-c3 "$CC" >"$LOG_DIR/deploy-c3.log" 2>&1
"$NET" init-rea libchain-c2 false 2>&1 | tail -n1
"$NET" init-rea libchain-c3 true 2>&1 | tail -n1

echo "== recreating MongoDB (C1)"
"$ROOT_DIR/scripts/ablation/c1.sh" down >"$LOG_DIR/c1-down.log" 2>&1 || true
"$ROOT_DIR/scripts/ablation/c1.sh" up >"$LOG_DIR/c1-up.log" 2>&1

echo "== starting gateways"
for config in C1 C2 C3; do
  nohup "$ROOT_DIR/scripts/ablation/start-gateway.sh" "$config" >"$LOG_DIR/gateway-$config.log" 2>&1 &
done
for port in 3101 3102 3103; do
  for _ in $(seq 1 60); do curl -sf "http://localhost:$port/healthz" >/dev/null && break; sleep 1; done
  curl -sf "http://localhost:$port/healthz" || { echo "gateway on $port did not start; see $LOG_DIR" >&2; exit 1; }
  echo
done
