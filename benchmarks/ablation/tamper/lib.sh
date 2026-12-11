# Shared helpers for the tampering scenarios T1-T4 (manuscript Section 6.4, Table 6).
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
ORG_DIR="$ROOT_DIR/fabric/network/libchain/organizations"
TOKENS="$ORG_DIR/ablation-tokens.json"
token() { jq -r --arg r "$1" '.[$r]' "$TOKENS"; }

# rest <base url> <role> <method> <path> [json body]
rest() {
  local base="$1" role="$2" method="$3" path="$4" body="${5:-}"
  if [ -n "$body" ]; then
    curl -sS -X "$method" "$base/api/v1/batteries$path" -H "Authorization: Bearer $(token "$role")" -H 'Content-Type: application/json' -d "$body"
  else
    curl -sS -X "$method" "$base/api/v1/batteries$path" -H "Authorization: Bearer $(token "$role")"
  fi
}

# seed <base url> <battery id>: one complete lifecycle, each record submitted by its proper role.
seed() {
  local base="$1" id="$2"
  rest "$base" battery-manufacturer POST "" "{\"batteryId\":\"$id\",\"recordId\":\"r1\",\"chemicalSystem\":\"NMC\",\"nominalCapacityAh\":60}" >/dev/null
  rest "$base" ev-manufacturer POST "/$id/vehicle-binding" '{"recordId":"v1","vin":"VIN-TAMPER"}' >/dev/null
  rest "$base" maintainer POST "/$id/maintenance" '{"recordId":"m1","eventDate":"2025-06-01","stateOfHealthPct":71.5,"odometerKm":88000,"notes":"routine inspection"}' >/dev/null
  rest "$base" recycler POST "/$id/eol-assessment" '{"recordId":"a1","eventDate":"2026-03-01","outcome":"RECYCLING","stateOfHealthPct":58}' >/dev/null
  rest "$base" recycler POST "/$id/recycling-claim" '{"recordId":"c1","eventDate":"2026-04-01","recyclingActivityType":"hydrometallurgy"}' >/dev/null
}

# view <base url> <battery id>: what another participant sees through the REST interface.
view() {
  rest "$1" battery-manufacturer GET "/$2" | jq -c '{status, soh: .maintenance[0].stateOfHealthPct, maintDate: .maintenance[0].eventDate, maintTs: .maintenance[0].txTimestamp, maintNotes: .maintenance[0].notes, maintBy: .maintenance[0].submittedBy, claims: (.recyclingClaims | length)}'
}
history_len() { rest "$1" battery-manufacturer GET "/$2/history" | jq 'length'; }

# ---- peer CLI helpers (Fabric configurations) ----
export PATH="$ROOT_DIR/fabric/network/bin:$PATH"
export FABRIC_CFG_PATH="$ROOT_DIR/fabric/network/config"
export CORE_PEER_TLS_ENABLED=true
ORDERER_CA="$ORG_DIR/ordererOrganizations/libchain.com/tlsca/tlsca.libchain.com-cert.pem"
ORDERER_ARGS=(-o localhost:7050 --ordererTLSHostnameOverride orderer.libchain.com --tls --cafile "$ORDERER_CA")
declare -A PEER_PORT=([peer0.regulator]=7051 [peer1.regulator]=8051 [peer0.libchaindev]=9051 [peer1.libchaindev]=10051)
ALL_PEERS=(peer0.regulator peer1.regulator peer0.libchaindev peer1.libchaindev)
peer_tls() { local org="${1#*.}"; echo "$ORG_DIR/peerOrganizations/$org.libchain.com/peers/$1.libchain.com/tls/ca.crt"; }

# as_admin <peer>: act as the administrator of that peer's organization, talking to that peer.
as_admin() {
  local org="${1#*.}"
  export CORE_PEER_LOCALMSPID="$([ "$org" = regulator ] && echo RegulatorMSP || echo LibchainDevMSP)"
  export CORE_PEER_MSPCONFIGPATH="$ORG_DIR/peerOrganizations/$org.libchain.com/users/Admin@$org.libchain.com/msp"
  export CORE_PEER_TLS_ROOTCERT_FILE="$(peer_tls "$1")"
  export CORE_PEER_ADDRESS="localhost:${PEER_PORT[$1]}"
}
