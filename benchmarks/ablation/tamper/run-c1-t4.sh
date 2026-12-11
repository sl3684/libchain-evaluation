#!/usr/bin/env bash
# Scenario T4 on Fabric: a participant with write access (the recycler's application identity)
# tries to overwrite a maintenance record created by another organization. A participant holds a
# certificate, not peer or database credentials, so everything it can do goes through the chaincode.
#   run-c1-t4.sh [base url, default http://localhost:3101] [chaincode, default libchain-c1]
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
URL="${1:-http://localhost:3101}"; CC="${2:-libchain-c1}"
batt="tamper-${RUN_ID:-$(date +%s)}-T4"
seed "$URL" "$batt"
before="$(view "$URL" "$batt")"; hist_before="$(history_len "$URL" "$batt")"
echo "== T4: overwrite a record created by another organization (actor: recycler identity)"
echo "   resubmit the maintenance record under its existing ID : $(rest "$URL" recycler POST "/$batt/maintenance" '{"recordId":"m1","stateOfHealthPct":40,"notes":"severe degradation"}' | jq -c '.code // .status')"
echo "   HTTP PUT on the record (no such route)                : $(curl -s -o /dev/null -w '%{http_code}' -X PUT "$URL/api/v1/batteries/$batt/maintenance/m1" -H "Authorization: Bearer $(token recycler)" -H 'Content-Type: application/json' -d '{"stateOfHealthPct":40}')"
export CORE_PEER_LOCALMSPID=LibchainDevMSP CORE_PEER_ADDRESS=localhost:9051 CORE_PEER_TLS_ROOTCERT_FILE="$(peer_tls peer0.libchaindev)"
export CORE_PEER_MSPCONFIGPATH="$ORG_DIR/peerOrganizations/libchaindev.libchain.com/users/recycler@libchaindev.libchain.com/msp"
out="$(peer chaincode invoke "${ORDERER_ARGS[@]}" -C mychannel -n "$CC" --waitForEvent \
  --peerAddresses localhost:9051 --tlsRootCertFiles "$(peer_tls peer0.libchaindev)" --peerAddresses localhost:7051 --tlsRootCertFiles "$(peer_tls peer0.regulator)" \
  -c "{\"function\":\"AdminOverwrite\",\"Args\":[\"$batt\",\"{}\"]}" 2>&1 | tail -n1)"
echo "   call an overwrite function on the chaincode directly  : $(grep -o -E 'Function [A-Za-z]+ not found' <<<"$out" | head -n1)"
after="$(view "$URL" "$batt")"; hist_after="$(history_len "$URL" "$batt")"
echo "   seen before : $before"
echo "   seen after  : $after"
echo "   change made : $([ "$before" != "$after" ] && echo YES || echo NO)   history entries before/after: $hist_before/$hist_after"
