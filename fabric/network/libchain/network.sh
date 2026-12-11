#!/usr/bin/env bash
# LiBchain ablation network: RegulatorMSP + LibchainDevMSP, two peers each, one Raft orderer.
#
#   network.sh up                                   start CAs, enroll identities, create and join the channel
#                                                   (STATE_DB=couchdb network.sh up uses CouchDB state databases)
#   network.sh deploy <name> <path> [version] [seq] package, install on all four peers, approve and commit
#   network.sh init-rea <name> <true|false>      set the REA switch of a reduced chaincode (once per deployment)
#   network.sh identities                           register and enroll one application identity per agent role
#   network.sh status                               containers, channel height per peer, committed chaincodes
#   network.sh down                                 stop everything and delete generated material
set -euo pipefail

NET_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$NET_DIR/../../.." && pwd)"
ORG_DIR="$NET_DIR/organizations"
ARTIFACT_DIR="$NET_DIR/channel-artifacts"

export FABRIC_IMAGE_TAG="${FABRIC_IMAGE_TAG:-2.5.14}"
export FABRIC_CA_IMAGE_TAG="${FABRIC_CA_IMAGE_TAG:-1.5.13}"
export HOST_UID="${HOST_UID:-$(id -u)}"
export HOST_GID="${HOST_GID:-$(id -g)}"
export DOCKER_SOCK="${DOCKER_SOCK:-/var/run/docker.sock}"
export COUCHDB_IMAGE_TAG="${COUCHDB_IMAGE_TAG:-3.1}"
export PATH="${FABRIC_BIN_DIR:-$ROOT_DIR/fabric/network/bin}:$PATH"

CHANNEL_NAME="${CHANNEL_NAME:-mychannel}"
PEER_CFG_DIR="${FABRIC_CONFIG_DIR:-$ROOT_DIR/fabric/network/config}"
ORDERER_DOMAIN="libchain.com"
ORDERER_HOME="$ORG_DIR/ordererOrganizations/$ORDERER_DOMAIN"
ORDERER_TLS_DIR="$ORDERER_HOME/orderers/orderer.$ORDERER_DOMAIN/tls"
ORDERER_CA="$ORDERER_HOME/tlsca/tlsca.$ORDERER_DOMAIN-cert.pem"

# org key -> "domain mspid ca_port ca_name peer0_port peer1_port"
declare -A ORGS=(
  [regulator]="regulator.libchain.com RegulatorMSP 7054 ca-regulator 7051 8051"
  [libchaindev]="libchaindev.libchain.com LibchainDevMSP 8054 ca-libchaindev 9051 10051"
)
ORG_KEYS=(regulator libchaindev)

# Agent roles of the reduced prototype. Each gets one application identity, issued by the
# LibchainDevMSP CA, whose certificate carries the role as an attribute (read by the chaincode).
ROLES=(battery-manufacturer ev-manufacturer maintainer recycler)

info() { printf '\n\033[0;34m== %s\033[0m\n' "$*"; }
die() { printf '\033[0;31mERROR: %s\033[0m\n' "$*" >&2; exit 1; }
# The state database is chosen at `up` (STATE_DB=leveldb|couchdb) and remembered for later commands.
state_db() { cat "$ORG_DIR/.statedb" 2>/dev/null || echo "${STATE_DB:-leveldb}"; }
compose() {
  local files=(-f "$NET_DIR/compose.yaml")
  [ "$(state_db)" = couchdb ] && files+=(-f "$NET_DIR/compose.couchdb.yaml")
  docker compose "${files[@]}" -p libchain "$@"
}

org_field() { # org_field <org> <index>
  local fields
  read -r -a fields <<<"${ORGS[$1]}"
  echo "${fields[$2]}"
}

write_node_ous() { # write_node_ous <msp dir>
  local msp="$1" ca_file
  ca_file="$(basename "$(ls "$msp"/cacerts/*.pem | head -n1)")"
  cat >"$msp/config.yaml" <<EOF
NodeOUs:
  Enable: true
  ClientOUIdentifier:
    Certificate: cacerts/$ca_file
    OrganizationalUnitIdentifier: client
  PeerOUIdentifier:
    Certificate: cacerts/$ca_file
    OrganizationalUnitIdentifier: peer
  AdminOUIdentifier:
    Certificate: cacerts/$ca_file
    OrganizationalUnitIdentifier: admin
  OrdererOUIdentifier:
    Certificate: cacerts/$ca_file
    OrganizationalUnitIdentifier: orderer
EOF
}

# enroll_node <ca url with credentials> <ca name> <ca cert> <node dir> <hostname>
# Produces <node dir>/msp and <node dir>/tls/{ca.crt,server.crt,server.key}.
enroll_node() {
  local url="$1" caname="$2" ca_cert="$3" node_dir="$4" host="$5"
  fabric-ca-client enroll -u "$url" --caname "$caname" -M "$node_dir/msp" --tls.certfiles "$ca_cert"
  write_node_ous "$node_dir/msp"
  fabric-ca-client enroll -u "$url" --caname "$caname" -M "$node_dir/tls" --enrollment.profile tls \
    --csr.hosts "$host" --csr.hosts localhost --tls.certfiles "$ca_cert"
  cp "$node_dir"/tls/tlscacerts/* "$node_dir/tls/ca.crt"
  cp "$node_dir"/tls/signcerts/* "$node_dir/tls/server.crt"
  cp "$node_dir"/tls/keystore/* "$node_dir/tls/server.key"
}

# enroll_user <ca url with credentials> <ca name> <ca cert> <user msp dir>
enroll_user() {
  fabric-ca-client enroll -u "$1" --caname "$2" -M "$4" --tls.certfiles "$3"
  write_node_ous "$4"
}

# prepare_org_msp <org home> <ca cert> <domain>: channel-level MSP plus the CA certs clients need.
prepare_org_msp() {
  local home="$1" ca_cert="$2" domain="$3"
  write_node_ous "$home/msp"
  mkdir -p "$home/msp/tlscacerts" "$home/tlsca" "$home/ca"
  cp "$ca_cert" "$home/msp/tlscacerts/ca.crt"
  cp "$ca_cert" "$home/tlsca/tlsca.$domain-cert.pem"
  cp "$ca_cert" "$home/ca/ca.$domain-cert.pem"
}

enroll_peer_org() { # enroll_peer_org <org key>
  local org="$1" domain caport caname home ca_cert
  domain="$(org_field "$org" 0)"; caport="$(org_field "$org" 2)"; caname="$(org_field "$org" 3)"
  home="$ORG_DIR/peerOrganizations/$domain"
  ca_cert="$ORG_DIR/fabric-ca/$org/ca-cert.pem"
  local base="localhost:$caport"

  info "Enrolling $domain"
  mkdir -p "$home"
  export FABRIC_CA_CLIENT_HOME="$home"
  fabric-ca-client enroll -u "https://admin:adminpw@$base" --caname "$caname" --tls.certfiles "$ca_cert"
  prepare_org_msp "$home" "$ca_cert" "$domain"

  local peer
  for peer in peer0 peer1; do
    fabric-ca-client register --caname "$caname" --id.name "$peer" --id.secret "${peer}pw" --id.type peer --tls.certfiles "$ca_cert"
  done
  fabric-ca-client register --caname "$caname" --id.name orgadmin --id.secret orgadminpw --id.type admin --tls.certfiles "$ca_cert"

  for peer in peer0 peer1; do
    enroll_node "https://$peer:${peer}pw@$base" "$caname" "$ca_cert" "$home/peers/$peer.$domain" "$peer.$domain"
  done
  enroll_user "https://orgadmin:orgadminpw@$base" "$caname" "$ca_cert" "$home/users/Admin@$domain/msp"
}

enroll_orderer_org() {
  local home="$ORDERER_HOME" ca_cert="$ORG_DIR/fabric-ca/orderer/ca-cert.pem" base="localhost:9054" caname="ca-orderer"

  info "Enrolling orderer organization"
  mkdir -p "$home"
  export FABRIC_CA_CLIENT_HOME="$home"
  fabric-ca-client enroll -u "https://admin:adminpw@$base" --caname "$caname" --tls.certfiles "$ca_cert"
  prepare_org_msp "$home" "$ca_cert" "$ORDERER_DOMAIN"

  fabric-ca-client register --caname "$caname" --id.name orderer --id.secret ordererpw --id.type orderer --tls.certfiles "$ca_cert"
  fabric-ca-client register --caname "$caname" --id.name ordererAdmin --id.secret ordererAdminpw --id.type admin --tls.certfiles "$ca_cert"

  enroll_node "https://orderer:ordererpw@$base" "$caname" "$ca_cert" "$home/orderers/orderer.$ORDERER_DOMAIN" "orderer.$ORDERER_DOMAIN"
  enroll_user "https://ordererAdmin:ordererAdminpw@$base" "$caname" "$ca_cert" "$home/users/Admin@$ORDERER_DOMAIN/msp"
}

# One application identity per agent role: users/<role>@libchaindev.libchain.com.
# ":ecert" makes the CA write the role attribute into the enrollment certificate.
cmd_identities() {
  local domain caport caname home ca_cert role
  domain="$(org_field libchaindev 0)"; caport="$(org_field libchaindev 2)"; caname="$(org_field libchaindev 3)"
  home="$ORG_DIR/peerOrganizations/$domain"
  ca_cert="$ORG_DIR/fabric-ca/libchaindev/ca-cert.pem"
  export FABRIC_CA_CLIENT_HOME="$home"
  for role in "${ROLES[@]}"; do
    if [ -d "$home/users/$role@$domain/msp" ]; then
      echo "$role: already enrolled"
      continue
    fi
    info "Registering application identity for role $role"
    fabric-ca-client register --caname "$caname" --id.name "$role" --id.secret "${role}pw" --id.type client \
      --id.attrs "role=$role:ecert" --tls.certfiles "$ca_cert"
    enroll_user "https://$role:${role}pw@localhost:$caport" "$caname" "$ca_cert" "$home/users/$role@$domain/msp"
  done
}

# use_peer <org key> <0|1>: point the peer CLI at one peer, acting as that organization's admin.
use_peer() {
  local org="$1" idx="$2" domain
  domain="$(org_field "$org" 0)"
  export FABRIC_CFG_PATH="$PEER_CFG_DIR"
  export CORE_PEER_TLS_ENABLED=true
  export CORE_PEER_LOCALMSPID="$(org_field "$org" 1)"
  export CORE_PEER_TLS_ROOTCERT_FILE="$ORG_DIR/peerOrganizations/$domain/peers/peer$idx.$domain/tls/ca.crt"
  export CORE_PEER_MSPCONFIGPATH="$ORG_DIR/peerOrganizations/$domain/users/Admin@$domain/msp"
  export CORE_PEER_ADDRESS="localhost:$(org_field "$org" $((4 + idx)))"
}

retry() { # retry <attempts> <delay seconds> <command...>
  local attempts="$1" delay="$2" n=1
  shift 2
  until "$@"; do
    [ "$n" -ge "$attempts" ] && return 1
    n=$((n + 1))
    sleep "$delay"
  done
}

write_gateway_config() {
  local domain="libchaindev.libchain.com"
  local home="$ORG_DIR/peerOrganizations/$domain"
  cat >"$ORG_DIR/connection-libchaindev.json" <<EOF
{
  "name": "libchain-ablation",
  "version": "1.0.0",
  "client": {
    "organization": "LibchainDev",
    "connection": { "timeout": { "peer": { "endorser": "300" } } }
  },
  "organizations": {
    "LibchainDev": {
      "mspid": "LibchainDevMSP",
      "peers": ["peer0.$domain", "peer1.$domain"],
      "certificateAuthorities": ["ca.$domain"]
    }
  },
  "peers": {
    "peer0.$domain": {
      "url": "grpcs://localhost:9051",
      "tlsCACerts": { "path": "$home/peers/peer0.$domain/tls/ca.crt" },
      "grpcOptions": { "ssl-target-name-override": "peer0.$domain", "hostnameOverride": "peer0.$domain" }
    },
    "peer1.$domain": {
      "url": "grpcs://localhost:10051",
      "tlsCACerts": { "path": "$home/peers/peer1.$domain/tls/ca.crt" },
      "grpcOptions": { "ssl-target-name-override": "peer1.$domain", "hostnameOverride": "peer1.$domain" }
    }
  },
  "certificateAuthorities": {
    "ca.$domain": {
      "url": "https://localhost:8054",
      "caName": "ca-libchaindev",
      "tlsCACerts": { "path": "$home/ca/ca.$domain-cert.pem" },
      "httpOptions": { "verify": false }
    }
  }
}
EOF
  # Environment for backend/api-gateway (see scripts/start-libchain-backend.sh).
  cat >"$ORG_DIR/gateway.env" <<EOF
FABRIC_CONNECTION_PROFILE=$ORG_DIR/connection-libchaindev.json
FABRIC_MSP_PATH=$home/users/Admin@$domain/msp
FABRIC_MSP_ID=LibchainDevMSP
FABRIC_CHANNEL=$CHANNEL_NAME
EOF
}

cmd_up() {
  command -v fabric-ca-client >/dev/null || die "fabric-ca-client not found; run scripts/bootstrap-fabric.sh first"
  [ -d "$ORG_DIR" ] && die "organizations/ already exists; run '$0 down' first"

  info "Starting certificate authorities (fabric-ca $FABRIC_CA_IMAGE_TAG)"
  mkdir -p "$ORG_DIR"/fabric-ca/{regulator,libchaindev,orderer} "$ARTIFACT_DIR"
  case "${STATE_DB:-leveldb}" in leveldb | couchdb) echo "${STATE_DB:-leveldb}" >"$ORG_DIR/.statedb" ;; *) die "STATE_DB must be leveldb or couchdb" ;; esac
  compose up -d ca.regulator.libchain.com ca.libchaindev.libchain.com ca.orderer.libchain.com
  local ca
  for ca in regulator libchaindev orderer; do
    retry 30 1 test -f "$ORG_DIR/fabric-ca/$ca/tls-cert.pem" || die "CA $ca did not start; check 'docker logs ca.$ca.libchain.com'"
  done
  sleep 2

  local org
  for org in "${ORG_KEYS[@]}"; do enroll_peer_org "$org"; done
  enroll_orderer_org

  info "Generating the genesis block for $CHANNEL_NAME"
  FABRIC_CFG_PATH="$NET_DIR" configtxgen -profile LibchainRaft -channelID "$CHANNEL_NAME" \
    -outputBlock "$ARTIFACT_DIR/$CHANNEL_NAME.block"

  info "Starting orderer and peers (fabric $FABRIC_IMAGE_TAG, state database $(state_db))"
  compose up -d

  info "Joining the orderer to $CHANNEL_NAME"
  retry 10 2 osnadmin channel join --channelID "$CHANNEL_NAME" --config-block "$ARTIFACT_DIR/$CHANNEL_NAME.block" \
    -o localhost:7053 --ca-file "$ORDERER_CA" \
    --client-cert "$ORDERER_TLS_DIR/server.crt" --client-key "$ORDERER_TLS_DIR/server.key" \
    || die "orderer could not join the channel"

  local idx
  for org in "${ORG_KEYS[@]}"; do
    for idx in 0 1; do
      info "Joining peer$idx.$(org_field "$org" 0)"
      use_peer "$org" "$idx"
      retry 10 3 peer channel join -b "$ARTIFACT_DIR/$CHANNEL_NAME.block" || die "peer$idx of $org could not join the channel"
    done
  done

  cmd_identities
  write_gateway_config
  info "Network is up. Channel: $CHANNEL_NAME"
}

cmd_deploy() {
  local name="${1:?chaincode name required}" path="${2:?chaincode path required}" version="${3:-1.0}" sequence="${4:-1}"
  local pkg="$ARTIFACT_DIR/$name-$version.tar.gz" org idx package_id
  [ -d "$ORG_DIR" ] || die "network is not up"
  path="$(cd "$path" && pwd)"

  info "Packaging $name $version from $path"
  if [ ! -d "$path/vendor" ]; then (cd "$path" && GO111MODULE=on go mod vendor); fi
  use_peer regulator 0
  peer lifecycle chaincode package "$pkg" --path "$path" --lang golang --label "${name}_${version}"
  package_id="$(peer lifecycle chaincode calculatepackageid "$pkg")"

  for org in "${ORG_KEYS[@]}"; do
    for idx in 0 1; do
      info "Installing on peer$idx.$(org_field "$org" 0)"
      use_peer "$org" "$idx"
      if peer lifecycle chaincode queryinstalled 2>/dev/null | grep -q "$package_id"; then
        echo "already installed"
      else
        peer lifecycle chaincode install "$pkg"
      fi
    done
  done

  local orderer_args=(-o localhost:7050 --ordererTLSHostnameOverride "orderer.$ORDERER_DOMAIN" --tls --cafile "$ORDERER_CA")
  local cc_args=(--channelID "$CHANNEL_NAME" --name "$name" --version "$version" --sequence "$sequence")
  for org in "${ORG_KEYS[@]}"; do
    info "Approving for $(org_field "$org" 1)"
    use_peer "$org" 0
    peer lifecycle chaincode approveformyorg "${orderer_args[@]}" "${cc_args[@]}" --package-id "$package_id"
  done

  info "Committing $name"
  local peer_args=() domain
  for org in "${ORG_KEYS[@]}"; do
    domain="$(org_field "$org" 0)"
    peer_args+=(--peerAddresses "localhost:$(org_field "$org" 4)"
      --tlsRootCertFiles "$ORG_DIR/peerOrganizations/$domain/peers/peer0.$domain/tls/ca.crt")
  done
  use_peer regulator 0
  peer lifecycle chaincode commit "${orderer_args[@]}" "${cc_args[@]}" "${peer_args[@]}"
  peer lifecycle chaincode querycommitted --channelID "$CHANNEL_NAME" --name "$name"
}

# The REA switch is stored on the ledger, so setting it is a transaction endorsed by both organizations.
cmd_init_rea() {
  local name="${1:?chaincode name required}" enabled="${2:?true or false required}" org domain peer_args=()
  [ -d "$ORG_DIR" ] || die "network is not up"
  for org in "${ORG_KEYS[@]}"; do
    domain="$(org_field "$org" 0)"
    peer_args+=(--peerAddresses "localhost:$(org_field "$org" 4)"
      --tlsRootCertFiles "$ORG_DIR/peerOrganizations/$domain/peers/peer0.$domain/tls/ca.crt")
  done
  use_peer libchaindev 0
  peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride "orderer.$ORDERER_DOMAIN" --tls --cafile "$ORDERER_CA" \
    -C "$CHANNEL_NAME" -n "$name" "${peer_args[@]}" --waitForEvent \
    -c "{\"function\":\"InitConfig\",\"Args\":[\"$enabled\"]}"
  peer chaincode query -C "$CHANNEL_NAME" -n "$name" -c '{"function":"GetConfig","Args":[]}'
}

cmd_status() {
  [ -d "$ORG_DIR" ] || die "network is not up"
  compose ps --format 'table {{.Name}}\t{{.Image}}\t{{.Status}}'
  local org idx
  for org in "${ORG_KEYS[@]}"; do
    for idx in 0 1; do
      use_peer "$org" "$idx"
      printf '%s: ' "peer$idx.$(org_field "$org" 0)"
      peer channel getinfo -c "$CHANNEL_NAME" 2>&1 | tail -n1
    done
  done
  use_peer regulator 0
  peer lifecycle chaincode querycommitted --channelID "$CHANNEL_NAME"
}

cmd_down() {
  docker compose -f "$NET_DIR/compose.yaml" -f "$NET_DIR/compose.couchdb.yaml" -p libchain down --volumes --remove-orphans
  local stale
  stale="$(docker ps -aq --filter 'name=dev-peer[01]\.(regulator|libchaindev)\.libchain\.com' || true)"
  [ -n "$stale" ] && docker rm -f $stale >/dev/null
  stale="$(docker images -q 'dev-peer[01].*.libchain.com-*' || true)"
  [ -n "$stale" ] && docker rmi -f $stale >/dev/null
  rm -rf "$ORG_DIR" "$ARTIFACT_DIR"
  info "Network is down"
}

case "${1:-}" in
  up) cmd_up ;;
  deploy) shift; cmd_deploy "$@" ;;
  init-rea) shift; cmd_init_rea "$@" ;;
  identities) cmd_identities ;;
  status) cmd_status ;;
  down) cmd_down ;;
  *) echo "usage: $0 {up|deploy <name> <path> [version] [sequence]|init-rea <name> <true|false>|identities|status|down}" >&2; exit 1 ;;
esac
