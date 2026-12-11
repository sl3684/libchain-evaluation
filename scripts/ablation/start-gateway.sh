#!/usr/bin/env bash
# Start the reduced-prototype REST gateway for one configuration.
#   start-gateway.sh C1   -> http://localhost:3101  (MongoDB registry; needs scripts/ablation/c1.sh up)
#   start-gateway.sh C2   -> http://localhost:3102  (chaincode libchain-c2, REA checks off)
#   start-gateway.sh C3   -> http://localhost:3103  (chaincode libchain-c3, REA checks on)
set -euo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ORG_DIR="$ROOT_DIR/fabric/network/libchain/organizations"
CONFIG="${1:?usage: $0 C1|C2|C3}"
declare -A PORTS=([C1]=3101 [C2]=3102 [C3]=3103)
[ -n "${PORTS[$CONFIG]:-}" ] || { echo "unknown configuration $CONFIG" >&2; exit 1; }
[ -f "$ORG_DIR/gateway.env" ] || { echo "network is not up: run fabric/network/libchain/network.sh up" >&2; exit 1; }

# One random bearer token per agent role, shared by all gateways and by the test scripts.
export ABLATION_TOKEN_FILE="$ORG_DIR/ablation-tokens.json"
if [ ! -f "$ABLATION_TOKEN_FILE" ]; then
  (umask 077; node -e '
    const crypto = require("crypto");
    const roles = ["battery-manufacturer", "ev-manufacturer", "maintainer", "recycler"];
    console.log(JSON.stringify(Object.fromEntries(roles.map((r) => [r, crypto.randomBytes(24).toString("hex")])), null, 2));
  ' >"$ABLATION_TOKEN_FILE")
fi

set -a
source "$ORG_DIR/gateway.env"
if [ "$CONFIG" = C1 ]; then
  C1_ENV="$ROOT_DIR/benchmarks/ablation/c1/.state/c1.env"
  [ -f "$C1_ENV" ] || { echo "C1 is not up: run scripts/ablation/c1.sh up" >&2; exit 1; }
  source "$C1_ENV"
fi
set +a
export ABLATION_CONFIG="$CONFIG" PORT="${PORT:-${PORTS[$CONFIG]}}"
cd "$ROOT_DIR/backend/api-gateway"
exec node src/ablation/server.js
