#!/usr/bin/env bash
# Detection tool: ask each of the four peers for the same battery and for its ledger tip, and
# report whether they agree. A peer whose state database was edited behind the ledger returns a
# different document from the others.
#   compare-peers.sh <chaincode> <battery id>
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
CC="${1:?chaincode name required}"; ID="${2:?battery id required}"
declare -A digest
printf '%-22s %-18s %-10s %s\n' peer "document sha256" height "document summary"
for p in "${ALL_PEERS[@]}"; do
  as_admin "$p"
  doc="$(peer chaincode query -C mychannel -n "$CC" -c "{\"function\":\"QueryBattery\",\"Args\":[\"$ID\"]}" 2>&1)"
  digest[$p]="$(sha256sum <<<"$doc" | cut -c1-16)"
  height="$(peer channel getinfo -c mychannel 2>/dev/null | sed 's/^Blockchain info: //' | jq -r .height)"
  summary="$(jq -c '{status, soh: .maintenance[0].stateOfHealthPct, maintDate: .maintenance[0].eventDate, claims: (.recyclingClaims|length)}' <<<"$doc" 2>/dev/null || echo "${doc:0:80}")"
  printf '%-22s %-18s %-10s %s\n' "$p" "${digest[$p]}" "$height" "$summary"
done
if [ "$(printf '%s\n' "${digest[@]}" | sort -u | wc -l)" -eq 1 ]; then
  echo "RESULT: all four peers return the same document."
else
  echo "RESULT: MISMATCH - the peers do not return the same document."
  exit 3
fi
