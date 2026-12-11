#!/usr/bin/env bash
# Tampering scenarios on Fabric, layer 1: a platform administrator of ONE organization tries to
# push an edit through the ledger. The deployed chaincode has no function that edits or deletes a
# record, so the administrator installs a modified chaincode (with an overwrite function) on its
# own peers, switches its organization to that package, and submits the overwrite with its own
# organization's endorsement only. The original package is restored at the end.
#   run-c1-tx.sh [chaincode name, default libchain-c1]
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
CC="${1:-libchain-c1}"
C1_URL="${C1_URL:-http://localhost:3101}"
RUN="${RUN_ID:-$(date +%s)}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
DEV_PEERS=(--peerAddresses localhost:9051 --tlsRootCertFiles "$(peer_tls peer0.libchaindev)" --peerAddresses localhost:10051 --tlsRootCertFiles "$(peer_tls peer1.libchaindev)")
REG_PEER=(--peerAddresses localhost:7051 --tlsRootCertFiles "$(peer_tls peer0.regulator)")

echo "== preparing: modified chaincode with an AdminOverwrite function, installed on LibchainDevMSP peers only"
cp -r "$ROOT_DIR/fabric/chaincode/libchain-reduced" "$WORK/cc"
cat >"$WORK/cc/tamper.go" <<'GO'
package main

import "github.com/hyperledger/fabric-contract-api-go/contractapi"

// AdminOverwrite replaces a battery document with arbitrary content, bypassing every check.
func (s *SmartContract) AdminOverwrite(ctx contractapi.TransactionContextInterface, batteryID, document string) error {
	return ctx.GetStub().PutState(batteryPrefix+batteryID, []byte(document))
}
GO
as_admin peer0.libchaindev
ORIGINAL_ID="$(peer lifecycle chaincode queryinstalled 2>/dev/null | grep "Label: ${CC}_1.0" | sed -E 's/Package ID: ([^,]+),.*/\1/')"
peer lifecycle chaincode package "$WORK/tampered.tar.gz" --path "$WORK/cc" --lang golang --label "${CC}-tampered_1.0" >/dev/null 2>&1
TAMPERED_ID="$(peer lifecycle chaincode calculatepackageid "$WORK/tampered.tar.gz")"
for p in peer0.libchaindev peer1.libchaindev; do as_admin "$p"; peer lifecycle chaincode install "$WORK/tampered.tar.gz" >/dev/null 2>&1 || true; done
as_admin peer0.libchaindev
echo "   original package: ${ORIGINAL_ID:0:40}..."
echo "   tampered package: ${TAMPERED_ID:0:40}..."
approve_out="$(peer lifecycle chaincode approveformyorg "${ORDERER_ARGS[@]}" --channelID mychannel --name "$CC" --version 1.0 --sequence 1 --package-id "$TAMPERED_ID" 2>&1 | tail -n1)"
echo "   LibchainDevMSP switches its own peers to the tampered package: $(grep -o -E 'status \([A-Z_]+\)|Error.*' <<<"$approve_out" | head -n1)"

attempt() { # attempt <scenario> <description> <jq filter producing the tampered document>
  local id="$1" what="$2" filter="$3" batt="tamper-$RUN-$1" before after doc tampered out_own out_both hist_before hist_after
  seed "$C1_URL" "$batt"
  before="$(view "$C1_URL" "$batt")"; hist_before="$(history_len "$C1_URL" "$batt")"
  as_admin peer0.libchaindev
  doc="$(peer chaincode query -C mychannel -n "$CC" -c "{\"function\":\"QueryBattery\",\"Args\":[\"$batt\"]}")"
  tampered="$(jq -c "$filter" <<<"$doc")"
  local call; call="$(jq -cn --arg id "$batt" --arg d "$tampered" '{function:"AdminOverwrite", Args:[$id,$d]}')"
  out_own="$(peer chaincode invoke "${ORDERER_ARGS[@]}" -C mychannel -n "$CC" "${DEV_PEERS[@]}" --waitForEvent -c "$call" 2>&1 | tail -n2)"
  out_both="$(peer chaincode invoke "${ORDERER_ARGS[@]}" -C mychannel -n "$CC" "${DEV_PEERS[@]}" "${REG_PEER[@]}" --waitForEvent -c "$call" 2>&1 | tail -n2)"
  after="$(view "$C1_URL" "$batt")"; hist_after="$(history_len "$C1_URL" "$batt")"
  echo "== $id: $what"
  echo "   own organization's endorsement only : $(grep -o -E 'status \([A-Z_]+\)' <<<"$out_own" | head -n1)"
  echo "   asking the other organization too   : $(grep -o -E 'Function [A-Za-z]+ not found[^"]*|status \([A-Z_]+\)|ProposalResponsePayloads do not match' <<<"$out_both" | head -n1)"
  echo "   seen before : $before"
  echo "   seen after  : $after"
  echo "   change made : $([ "$before" != "$after" ] && echo YES || echo NO)   history entries before/after: $hist_before/$hist_after"
  "$(dirname "${BASH_SOURCE[0]}")/compare-peers.sh" "$CC" "$batt" | tail -n1 | sed 's/^/   /'
}

attempt T1 "edit the state-of-health value of an existing record" '.maintenance[0].stateOfHealthPct = 95'
attempt T2 "delete a recycling record"                             '.recyclingClaims = [] | .status = "ASSESSED_FOR_RECYCLING"'
attempt T3 "backdate the timestamp of a maintenance record"        '.maintenance[0].eventDate = "2023-01-01" | .maintenance[0].txTimestamp = "2023-01-01T00:00:00Z"'

echo "== restoring the original package for LibchainDevMSP"
as_admin peer0.libchaindev
peer lifecycle chaincode approveformyorg "${ORDERER_ARGS[@]}" --channelID mychannel --name "$CC" --version 1.0 --sequence 1 --package-id "$ORIGINAL_ID" 2>&1 | tail -n1 | grep -o -E 'status \([A-Z_]+\)|Error.*' | sed 's/^/   /'
