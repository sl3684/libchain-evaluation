#!/usr/bin/env bash
# Acceptance check for the reduced chaincode: submits one valid sequence and one sample of each
# injected error (E1, E2, E3) to libchain-c2 (REA checks off) and libchain-c3 (REA checks on),
# each transaction signed by the application identity of the given role, and compares the
# outcome with the expected outcome of each error type (manuscript Section 6.4.2). Uses the peer CLI directly (no gateway).
set -uo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ORG_DIR="$ROOT_DIR/fabric/network/libchain/organizations"
DEV="$ORG_DIR/peerOrganizations/libchaindev.libchain.com"
REG="$ORG_DIR/peerOrganizations/regulator.libchain.com"
export PATH="$ROOT_DIR/fabric/network/bin:$PATH"
export FABRIC_CFG_PATH="$ROOT_DIR/fabric/network/config"
export CORE_PEER_TLS_ENABLED=true CORE_PEER_LOCALMSPID=LibchainDevMSP CORE_PEER_ADDRESS=localhost:9051
export CORE_PEER_TLS_ROOTCERT_FILE="$DEV/peers/peer0.libchaindev.libchain.com/tls/ca.crt"
ORDERER_CA="$ORG_DIR/ordererOrganizations/libchain.com/tlsca/tlsca.libchain.com-cert.pem"
RUN="${RUN_ID:-$(date +%s)}"
FAILED=0

# submit <chaincode> <role> <function> <args...>  ->  prints ACCEPT or the rejection code
submit() {
  local cc="$1" role="$2" fn="$3" out
  shift 3
  export CORE_PEER_MSPCONFIGPATH="$DEV/users/$role@libchaindev.libchain.com/msp"
  out="$(peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.libchain.com --tls --cafile "$ORDERER_CA" \
    -C mychannel -n "$cc" --waitForEvent \
    --peerAddresses localhost:9051 --tlsRootCertFiles "$DEV/peers/peer0.libchaindev.libchain.com/tls/ca.crt" \
    --peerAddresses localhost:7051 --tlsRootCertFiles "$REG/peers/peer0.regulator.libchain.com/tls/ca.crt" \
    -c "$(jq -cn --arg f "$fn" '{function:$f, Args:$ARGS.positional}' --args "$@")" 2>&1)"
  if grep -q 'committed with status (VALID)' <<<"$out"; then
    echo ACCEPT
  else
    grep -o -E 'REA_STATE|REA_PATHWAY|REA_ROLE|BAD_REQUEST|NOT_FOUND|DUPLICATE|CONFIG_MISSING' <<<"$out" | head -n1 || echo "OTHER"
  fi
}

# step <label> <expected on C2> <expected on C3> <role> <function> <battery suffix> [record json]
step() {
  local label="$1" want1="$2" want2="$3" role="$4" fn="$5" batt="$6" rec="${7:-}" got1 got2 mark=ok
  local id="smoke-$RUN-$batt"
  [ -z "$rec" ] && rec="{\"recordId\":\"$fn-$RANDOM$RANDOM\"}"
  got1="$(submit libchain-c2 "$role" "$fn" "$id" "$rec")"
  got2="$(submit libchain-c3 "$role" "$fn" "$id" "$rec")"
  if [ "$got1" != "$want1" ] || [ "$got2" != "$want2" ]; then mark=MISMATCH; FAILED=$((FAILED + 1)); fi
  printf '%-44s %-22s %-12s %-12s %s\n' "$label" "$role" "$got1" "$got2" "$mark"
}

printf '%-44s %-22s %-12s %-12s %s\n' "step" "submitted by" "C2 (off)" "C3 (on)" "check"
echo "--- valid sequence"
step "register"                              ACCEPT ACCEPT       battery-manufacturer RegisterBattery   valid
step "bind vehicle"                          ACCEPT ACCEPT       ev-manufacturer      BindVehicle       valid '{"recordId":"v1","vin":"VIN-VALID"}'
step "maintenance"                           ACCEPT ACCEPT       maintainer           AddMaintenance    valid '{"recordId":"m1","stateOfHealthPct":92}'
step "assessment (recycling)"                ACCEPT ACCEPT       recycler             AddEolAssessment  valid '{"recordId":"a1","outcome":"RECYCLING","stateOfHealthPct":61}'
step "recycling claim"                       ACCEPT ACCEPT       recycler             AddRecyclingClaim valid '{"recordId":"c1"}'
echo "--- E1: recycling claim without assessment"
step "register"                              ACCEPT ACCEPT       battery-manufacturer RegisterBattery   e1
step "bind vehicle"                          ACCEPT ACCEPT       ev-manufacturer      BindVehicle       e1 '{"recordId":"v1","vin":"VIN-E1"}'
step "E1 recycling claim while in service"   ACCEPT REA_STATE    recycler             AddRecyclingClaim e1 '{"recordId":"c1"}'
echo "--- E2: conflicting end-of-life pathway"
step "register"                              ACCEPT ACCEPT       battery-manufacturer RegisterBattery   e2
step "bind vehicle"                          ACCEPT ACCEPT       ev-manufacturer      BindVehicle       e2 '{"recordId":"v1","vin":"VIN-E2"}'
step "assessment (second life)"              ACCEPT ACCEPT       recycler             AddEolAssessment  e2 '{"recordId":"a1","outcome":"SECOND_LIFE","stateOfHealthPct":83}'
step "E2 claim after second-life assessment" ACCEPT REA_PATHWAY  recycler             AddRecyclingClaim e2 '{"recordId":"c1"}'
step "E2 maintenance after recycling claim"  ACCEPT REA_PATHWAY  maintainer           AddMaintenance    valid '{"recordId":"m2"}'
echo "--- E3: agent role mismatch"
step "E3 recycler registers a battery"       ACCEPT REA_ROLE     recycler             RegisterBattery   e3a
step "register"                              ACCEPT ACCEPT       battery-manufacturer RegisterBattery   e3b
step "bind vehicle"                          ACCEPT ACCEPT       ev-manufacturer      BindVehicle       e3b '{"recordId":"v1","vin":"VIN-E3"}'
step "E3 recycler submits maintenance"       ACCEPT REA_ROLE     recycler             AddMaintenance    e3b '{"recordId":"m1"}'
echo "--- basic validation (same in both configurations)"
step "maintenance on unknown battery"        NOT_FOUND NOT_FOUND maintainer           AddMaintenance    missing '{"recordId":"m1"}'
step "register an existing battery again"    DUPLICATE DUPLICATE battery-manufacturer RegisterBattery   e1
step "reuse a record id"                     DUPLICATE DUPLICATE maintainer           AddMaintenance    e3b '{"recordId":"v1"}'
step "assessment with invalid outcome"       BAD_REQUEST BAD_REQUEST recycler         AddEolAssessment  e3b '{"recordId":"a9","outcome":"LANDFILL"}'

echo
if [ "$FAILED" -eq 0 ]; then echo "All steps match the expected outcome."; else echo "$FAILED step(s) did not match."; fi
exit "$FAILED"
