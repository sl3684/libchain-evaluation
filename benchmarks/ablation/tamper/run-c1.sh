#!/usr/bin/env bash
# Tampering scenarios T1-T4 on configuration C1 (MongoDB registry).
# For each scenario: seed a battery through the REST gateway, change it directly in the database
# with the actor's own credentials, then report whether the change took effect and whether another
# participant can detect it with what the system offers (the REST query and history endpoints).
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
C1_URL="${C1_URL:-http://localhost:3101}"
set -a; source "$ROOT_DIR/benchmarks/ablation/c1/.state/c1.env"; set +a
RUN="${RUN_ID:-$(date +%s)}"

# mongo <account> <javascript>: run a statement in the registry database as that account.
mongo() {
  local account="$1" js="$2" pw authdb=libchain
  if [ "$account" = admin ]; then pw="$C1_ADMIN_PASSWORD"; authdb=admin
  else local var="C1_PW_$(tr 'a-z-' 'A-Z_' <<<"$account")"; pw="${!var}"; fi
  docker exec -i c1-mongo mongosh --quiet -u "$account" -p "$pw" --authenticationDatabase "$authdb" libchain --eval "$js"
}

scenario() { # scenario <id> <actor account> <description> <mongo update document>
  local id="$1" actor="$2" what="$3" update="$4" batt="tamper-$RUN-$1" before after result hist
  seed "$C1_URL" "$batt"
  before="$(view "$C1_URL" "$batt")"
  result="$(mongo "$actor" "JSON.stringify(db.batteries.updateOne({_id: '$batt'}, $update))" 2>&1 | tail -n1)"
  after="$(view "$C1_URL" "$batt")"
  hist="$(history_len "$C1_URL" "$batt")"
  echo "== $id: $what (actor: database account '$actor')"
  echo "   database reply : $result"
  echo "   seen before    : $before"
  echo "   seen after     : $after"
  echo "   change made    : $([ "$before" != "$after" ] && echo YES || echo NO)"
  echo "   history entries: $hist (the registry keeps only the current document)"
}

scenario T1 admin    "edit the state-of-health value of an existing record" "{\$set: {'maintenance.0.stateOfHealthPct': 95}}"
scenario T2 admin    "delete a recycling record"                             "{\$set: {recyclingClaims: [], status: 'ASSESSED_FOR_RECYCLING'}}"
scenario T3 admin    "backdate the timestamp of a maintenance record"        "{\$set: {'maintenance.0.eventDate': '2023-01-01', 'maintenance.0.txTimestamp': '2023-01-01T00:00:00.000Z'}}"
scenario T4 recycler "overwrite a record created by another organization"    "{\$set: {'maintenance.0.stateOfHealthPct': 40, 'maintenance.0.notes': 'severe degradation'}}"
