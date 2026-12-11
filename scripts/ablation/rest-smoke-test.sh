#!/usr/bin/env bash
# Same acceptance check as smoke-test.sh, but through the REST gateways (C1 on 3101, C2 on 3102):
# each request carries the bearer token of the submitting role. Start both gateways first
# with scripts/ablation/start-gateway.sh.
set -uo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TOKENS="$ROOT_DIR/fabric/network/libchain/organizations/ablation-tokens.json"
C1_URL="${C1_URL:-http://localhost:3101}"
C2_URL="${C2_URL:-http://localhost:3102}"
RUN="${RUN_ID:-$(date +%s)}"
FAILED=0

# call <base url> <role|none> <path> <json body>  ->  "201" or "<status> <code>"
call() {
  local base="$1" role="$2" path="$3" body="$4" auth=() out status
  [ "$role" != none ] && auth=(-H "Authorization: Bearer $(jq -r --arg r "$role" '.[$r]' "$TOKENS")")
  out="$(curl -sS -w '\n%{http_code}' -X POST "$base/api/v1/batteries$path" -H 'Content-Type: application/json' "${auth[@]}" -d "$body")"
  status="$(tail -n1 <<<"$out")"
  if [ "$status" = 201 ]; then echo 201; else echo "$status $(head -n1 <<<"$out" | jq -r '.code // "?"')"; fi
}

# step <label> <expected C1> <expected C2> <role> <battery suffix> <path after the battery id, or NEW> <record json>
step() {
  local label="$1" want1="$2" want2="$3" role="$4" id="rest-$RUN-$5" path="$6" rec="$7" got1 got2 mark=ok
  if [ "$path" = NEW ]; then
    path=""; rec="$(jq -c --arg id "$id" '. + {batteryId: $id}' <<<"$rec")"
  else
    path="/$id/$path"
  fi
  got1="$(call "$C1_URL" "$role" "$path" "$rec")"
  got2="$(call "$C2_URL" "$role" "$path" "$rec")"
  if [ "$got1" != "$want1" ] || [ "$got2" != "$want2" ]; then mark=MISMATCH; FAILED=$((FAILED + 1)); fi
  printf '%-40s %-21s %-16s %-16s %s\n' "$label" "$role" "$got1" "$got2" "$mark"
}

printf '%-40s %-21s %-16s %-16s %s\n' "step" "token of" "C1 (off)" "C2 (on)" "check"
echo "--- valid sequence"
step "register"                           201 201               battery-manufacturer valid NEW             '{"recordId":"r1","chemicalSystem":"NMC"}'
step "bind vehicle"                       201 201               ev-manufacturer      valid vehicle-binding '{"recordId":"v1","vin":"VIN-VALID"}'
step "maintenance"                        201 201               maintainer           valid maintenance     '{"recordId":"m1","stateOfHealthPct":92}'
step "assessment (recycling)"             201 201               recycler             valid eol-assessment  '{"recordId":"a1","outcome":"RECYCLING","stateOfHealthPct":61}'
step "recycling claim"                    201 201               recycler             valid recycling-claim '{"recordId":"c1"}'
echo "--- E1: recycling claim without assessment"
step "register"                           201 201               battery-manufacturer e1 NEW                '{"recordId":"r1"}'
step "bind vehicle"                       201 201               ev-manufacturer      e1 vehicle-binding    '{"recordId":"v1","vin":"VIN-E1"}'
step "E1 claim while in service"          201 "409 REA_STATE"   recycler             e1 recycling-claim    '{"recordId":"c1"}'
echo "--- E2: conflicting end-of-life pathway"
step "register"                           201 201               battery-manufacturer e2 NEW                '{"recordId":"r1"}'
step "bind vehicle"                       201 201               ev-manufacturer      e2 vehicle-binding    '{"recordId":"v1","vin":"VIN-E2"}'
step "assessment (second life)"           201 201               recycler             e2 eol-assessment     '{"recordId":"a1","outcome":"SECOND_LIFE"}'
step "E2 claim after second-life"         201 "409 REA_PATHWAY" recycler             e2 recycling-claim    '{"recordId":"c1"}'
step "E2 maintenance after recycling"     201 "409 REA_PATHWAY" maintainer           valid maintenance     '{"recordId":"m2"}'
echo "--- E3: agent role mismatch"
step "E3 recycler registers a battery"    201 "409 REA_ROLE"    recycler             e3a NEW               '{"recordId":"r1"}'
step "register"                           201 201               battery-manufacturer e3b NEW               '{"recordId":"r1"}'
step "bind vehicle"                       201 201               ev-manufacturer      e3b vehicle-binding   '{"recordId":"v1","vin":"VIN-E3"}'
step "E3 recycler submits maintenance"    201 "409 REA_ROLE"    recycler             e3b maintenance       '{"recordId":"m1"}'
echo "--- basic validation and authentication (same in both configurations)"
step "maintenance on unknown battery"     "404 NOT_FOUND" "404 NOT_FOUND"     maintainer           missing maintenance '{"recordId":"m1"}'
step "register an existing battery again" "409 DUPLICATE" "409 DUPLICATE"     battery-manufacturer e1 NEW              '{"recordId":"r9"}'
step "reuse a record id"                  "409 DUPLICATE" "409 DUPLICATE"     maintainer           e3b maintenance     '{"recordId":"v1"}'
step "assessment with invalid outcome"    "400 BAD_REQUEST" "400 BAD_REQUEST" recycler             e3b eol-assessment  '{"recordId":"a9","outcome":"LANDFILL"}'
step "record without recordId"            "400 BAD_REQUEST" "400 BAD_REQUEST" maintainer           e3b maintenance     '{"notes":"x"}'
step "request without a token"            "401 UNAUTHENTICATED" "401 UNAUTHENTICATED" none         e3b maintenance     '{"recordId":"m7"}'

echo
if [ "$FAILED" -eq 0 ]; then echo "All steps match the expected outcome."; else echo "$FAILED step(s) did not match."; fi
exit "$FAILED"
