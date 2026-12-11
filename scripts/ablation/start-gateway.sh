#!/usr/bin/env bash
# Start the reduced-prototype REST gateway for one configuration.
#   start-gateway.sh C0   -> http://localhost:3100  (MongoDB registry; needs scripts/ablation/c0.sh up)
#   start-gateway.sh C1   -> http://localhost:3101  (chaincode libchain-c1, REA checks off)
#   start-gateway.sh C2   -> http://localhost:3102  (chaincode libchain-c2, REA checks on)
set -euo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ORG_DIR="$ROOT_DIR/fabric/network/libchain/organizations"
CONFIG="${1:?usage: $0 C0|C1|C2}"
declare -A PORTS=([C0]=3100 [C1]=3101 [C2]=3102)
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
if [ "$CONFIG" = C0 ]; then
  C0_ENV="$ROOT_DIR/benchmarks/ablation/c0/.state/c0.env"
  [ -f "$C0_ENV" ] || { echo "C0 is not up: run scripts/ablation/c0.sh up" >&2; exit 1; }
  source "$C0_ENV"
fi
set +a
export ABLATION_CONFIG="$CONFIG" PORT="${PORT:-${PORTS[$CONFIG]}}"
cd "$ROOT_DIR/backend/api-gateway"
exec node src/ablation/server.js
