#!/usr/bin/env bash
# Configuration C0: standalone MongoDB registry for the ablation study.
#   c0.sh up       start MongoDB, initiate the replica set, create the accounts
#   c0.sh status   server version, replica set state, accounts, document count
#   c0.sh shell <account>   open mongosh as admin, gateway or one of the agent roles
#   c0.sh down     stop MongoDB and delete its data and credentials
#
# Accounts:
#   admin     database administrator (root). Used for tampering scenarios T1-T3.
#   gateway   the REST gateway's service account, readWrite on the registry database.
#   one per agent role, readWrite on the registry database. Used for scenario T4.
# MongoDB's built-in access control stops at the collection level: any account that may write
# the collection may change any document in it.
set -euo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
C0_DIR="$ROOT_DIR/benchmarks/ablation/c0"
STATE="$C0_DIR/.state/c0.env"
ROLES=(battery-manufacturer ev-manufacturer maintainer recycler)
export MONGO_IMAGE_TAG="${MONGO_IMAGE_TAG:-7}"
DB=libchain

compose() { docker compose -f "$C0_DIR/compose.yaml" -p libchain-c0 "$@"; }
var_of() { echo "C0_PW_$(tr 'a-z-' 'A-Z_' <<<"$1")"; }
load_state() { [ -f "$STATE" ] || { echo "C0 is not up: run $0 up" >&2; exit 1; }; set -a; source "$STATE"; set +a; }
admin_eval() { docker exec -i c0-mongo mongosh --quiet -u "$C0_ADMIN_USER" -p "$C0_ADMIN_PASSWORD" --authenticationDatabase admin "$@"; }

cmd_up() {
  if [ ! -f "$STATE" ]; then
    mkdir -p "$(dirname "$STATE")"
    # Random test credentials, generated once and kept outside git.
    (umask 077; {
      echo "C0_ADMIN_USER=admin"
      echo "C0_ADMIN_PASSWORD=$(openssl rand -hex 18)"
      echo "C0_PW_GATEWAY=$(openssl rand -hex 18)"
      for role in "${ROLES[@]}"; do echo "$(var_of "$role")=$(openssl rand -hex 18)"; done
    } >"$STATE")
  fi
  load_state
  compose up -d
  echo "waiting for MongoDB..."
  for _ in $(seq 1 60); do admin_eval --eval 'db.runCommand({ping:1}).ok' >/dev/null 2>&1 && break; sleep 1; done
  admin_eval --eval 'try { rs.status().ok } catch (e) { rs.initiate({_id: "rs0", members: [{_id: 0, host: "localhost:27017"}]}).ok }' >/dev/null
  for _ in $(seq 1 30); do [ "$(admin_eval --eval 'db.hello().isWritablePrimary')" = true ] && break; sleep 1; done

  local users="[['gateway', '$C0_PW_GATEWAY']" role var
  for role in "${ROLES[@]}"; do var="$(var_of "$role")"; users+=", ['$role', '${!var}']"; done
  users+="]"
  admin_eval --eval "
    const reg = db.getSiblingDB('$DB');
    for (const [user, pwd] of $users) {
      if (!reg.getUser(user)) reg.createUser({user, pwd, roles: [{role: 'readWrite', db: '$DB'}]});
    }
    reg.createCollection('batteries');
  " >/dev/null 2>&1 || true
  {
    grep -v '^MONGO_URL=' "$STATE"
    echo "MONGO_URL='mongodb://gateway:$C0_PW_GATEWAY@localhost:27017/$DB?replicaSet=rs0&directConnection=true&authSource=$DB'"
  } >"$STATE.tmp" && mv "$STATE.tmp" "$STATE" && chmod 600 "$STATE"
  cmd_status
}

cmd_status() {
  load_state
  admin_eval --eval "
    const reg = db.getSiblingDB('$DB');
    printjson({
      version: db.version(),
      replicaSet: rs.status().set,
      members: rs.status().members.map((m) => m.stateStr),
      accounts: reg.getUsers().users.map((u) => u.user + ':' + u.roles.map((r) => r.role).join(',')),
      batteries: reg.batteries.countDocuments({}),
    });"
}

cmd_shell() {
  load_state
  local account="${1:?account required}" var
  if [ "$account" = admin ]; then
    docker exec -it c0-mongo mongosh -u "$C0_ADMIN_USER" -p "$C0_ADMIN_PASSWORD" --authenticationDatabase admin "$DB"
  else
    var="$(var_of "$account")"
    docker exec -it c0-mongo mongosh -u "$account" -p "${!var}" --authenticationDatabase "$DB" "$DB"
  fi
}

cmd_down() {
  compose down --volumes --remove-orphans
  rm -rf "$C0_DIR/.state"
  echo "C0 is down"
}

case "${1:-}" in
  up) cmd_up ;;
  status) cmd_status ;;
  shell) shift; cmd_shell "$@" ;;
  down) cmd_down ;;
  *) echo "usage: $0 {up|status|shell <account>|down}" >&2; exit 1 ;;
esac
