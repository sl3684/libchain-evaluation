#!/usr/bin/env bash
# Tampering scenarios on Fabric, layer 2: the administrator of ONE organization bypasses the ledger
# and edits the state database of its own peer (peer0 of LibchainDevMSP) directly. Requires the
# network to run with CouchDB state databases (STATE_DB=couchdb network.sh up).
# For each scenario the script reports what the tampered peer and the other peers return, what the
# ledger history says, and what happens when the tampered peer endorses the next transaction.
#   run-c2-statedb.sh [chaincode name, default libchain-c2]
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
CC="${1:-libchain-c2}"
C2_URL="${C2_URL:-http://localhost:3102}"
COUCH="http://admin:adminpw@localhost:7984/mychannel_${CC}"   # state database of peer0.libchaindev
RUN="${RUN_ID:-$(date +%s)}"
HERE="$(dirname "${BASH_SOURCE[0]}")"
[ "$(cat "$ORG_DIR/.statedb" 2>/dev/null)" = couchdb ] || { echo "network is not running with CouchDB state databases" >&2; exit 1; }

query_on() { as_admin "$1"; peer chaincode query -C mychannel -n "$CC" -c "{\"function\":\"$2\",\"Args\":[\"$3\"]}" 2>&1; }
summary() { jq -c '{status, soh: .maintenance[0].stateOfHealthPct, maintDate: .maintenance[0].eventDate, claims: (.recyclingClaims|length)}'; }

attempt() { # attempt <scenario> <description> <jq filter applied to the stored document>
  local id="$1" what="$2" filter="$3" batt="tamper-$RUN-$1" key doc put next
  key="BATTERY_tamper-$RUN-$1"
  seed "$C2_URL" "$batt"
  echo "== $id: $what"
  doc="$(curl -s "$COUCH/$key")"
  put="$(jq -c "$filter" <<<"$doc" | curl -s -X PUT "$COUCH/$key" -H 'Content-Type: application/json' -d @-)"
  echo "   edit of peer0.libchaindev's state database   : $(jq -c '{ok}' <<<"$put")"
  echo "   tampered peer, before any restart            : $(query_on peer0.libchaindev QueryBattery "$batt" | summary)"
  # The peer serves reads from an in-memory cache, so the administrator restarts its own peer.
  docker restart peer0.libchaindev.libchain.com >/dev/null
  as_admin peer0.libchaindev
  for _ in $(seq 1 60); do peer channel getinfo -c mychannel >/dev/null 2>&1 && break; sleep 1; done
  echo "   tampered peer, after restarting it           : $(query_on peer0.libchaindev QueryBattery "$batt" | summary)"
  echo "   an honest peer (peer0.regulator) returns     : $(query_on peer0.regulator QueryBattery "$batt" | summary)"
  echo "   ledger history on the tampered peer, latest  : $(query_on peer0.libchaindev GetBatteryHistory "$batt" | jq -c '.[0].value' | summary)"
  "$HERE/compare-peers.sh" "$CC" "$batt" | tail -n1 | sed 's/^/   cross-peer comparison: /'
  # The next transaction on this battery, endorsed by the tampered peer and by the other organization.
  export CORE_PEER_LOCALMSPID=LibchainDevMSP CORE_PEER_ADDRESS=localhost:9051 CORE_PEER_TLS_ROOTCERT_FILE="$(peer_tls peer0.libchaindev)"
  export CORE_PEER_MSPCONFIGPATH="$ORG_DIR/peerOrganizations/libchaindev.libchain.com/users/maintainer@libchaindev.libchain.com/msp"
  next="$(peer chaincode invoke "${ORDERER_ARGS[@]}" -C mychannel -n "$CC" --waitForEvent \
    --peerAddresses localhost:9051 --tlsRootCertFiles "$(peer_tls peer0.libchaindev)" --peerAddresses localhost:7051 --tlsRootCertFiles "$(peer_tls peer0.regulator)" \
    -c '{"function":"AddMaintenance","Args":["'"$batt"'","{\"recordId\":\"m-next\",\"notes\":\"follow-up\"}"]}' 2>&1 | tail -n3)"
  echo "   next write endorsed by the tampered peer     : $(grep -o -E 'ProposalResponsePayloads do not match|status \([A-Z_]+\)|result: status:200' <<<"$next" | head -n1)"
  echo "   tampered peer after that attempt             : $(query_on peer0.libchaindev QueryBattery "$batt" | summary)"
}

attempt T1 "edit the state-of-health value of an existing record" '.maintenance[0].stateOfHealthPct = 95'
attempt T2 "delete a recycling record"                             '.recyclingClaims = [] | .status = "ASSESSED_FOR_RECYCLING"'
attempt T3 "backdate the timestamp of a maintenance record"        '.maintenance[0].eventDate = "2023-01-01" | .maintenance[0].txTimestamp = "2023-01-01T00:00:00Z"'
