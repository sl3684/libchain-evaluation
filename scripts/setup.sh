#!/usr/bin/env bash
# One-time setup: Fabric command-line tools, container images and Node.js dependencies,
# pinned to the versions used for the results in this repository (see ENVIRONMENT.md).
#
#   scripts/setup.sh            everything below
#   SKIP_NPM=1 scripts/setup.sh skip `npm ci`
#
# Linux x86-64 only (the Fabric release archives are platform specific).
set -euo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_DIR="$ROOT_DIR/fabric/network/bin"

FABRIC_CLI_VERSION=2.5.10   # peer, configtxgen, osnadmin on the host (administration only)
FABRIC_CA_VERSION=1.5.13    # fabric-ca-client on the host

# Container images: <image used by the scripts>=<pinned source>
IMAGES=(
  "hyperledger/fabric-peer:2.5.14=ghcr.io/hyperledger/fabric-peer@sha256:f3deef3d9e7969663ed4aab51ef311ea49d53953f57b2fefda7b2a4a927ed3ec"
  "hyperledger/fabric-orderer:2.5.14=ghcr.io/hyperledger/fabric-orderer@sha256:9eb88fc642335a1dd4c5bfc6429380703d112eeb4dee2e2e548bc6644ae8ef31"
  "hyperledger/fabric-ccenv:2.5=ghcr.io/hyperledger/fabric-ccenv@sha256:6505edc2d67c398bafadac0059c96a8300d891be377e097111aca1870cc1eec0"
  "hyperledger/fabric-baseos:2.5=hyperledger/fabric-baseos@sha256:f5695b21393f72de75813a1a788dd976c635454b76869910e33230372281a782"
  "hyperledger/fabric-ca:1.5.13=hyperledger/fabric-ca@sha256:7e9ae6f0e9be95e300206228c67501a57521aa115369823de4aae592c5e468ec"
  "couchdb:3.1=couchdb@sha256:27e15e61dbdf09524f3246e187affedb1074b47be78d4d589c2c74570f846466"
  "mongo:7=mongo@sha256:9896df581dfd0718b7abe112f4c37598d0986c54060e4ec1384997e6503c8c71"
  "grafana/k6:2.4.0=grafana/k6@sha256:3d8e5c7f1d53ec59408c2ffbd9943602a0985ffcbd4a2430ec00f3ffca89796e"
)

info() { printf '\n\033[0;34m== %s\033[0m\n' "$*"; }

[ "$(uname -s)-$(uname -m)" = Linux-x86_64 ] || { echo "setup.sh supports Linux x86-64 only" >&2; exit 1; }
for cmd in curl tar docker node npm jq python3 go; do
  command -v "$cmd" >/dev/null || { echo "missing prerequisite: $cmd" >&2; exit 1; }
done

fetch() { # fetch <url> <member...>: extract the named members of a release archive into BIN_DIR
  local url="$1"; shift
  local tmp; tmp="$(mktemp -d)"
  curl -fsSL "$url" | tar -xz -C "$tmp" "$@"
  install -m 0755 "$tmp"/bin/* "$BIN_DIR"/
  rm -rf "$tmp"
}

info "Fabric command-line tools -> fabric/network/bin"
mkdir -p "$BIN_DIR"
fetch "https://github.com/hyperledger/fabric/releases/download/v$FABRIC_CLI_VERSION/hyperledger-fabric-linux-amd64-$FABRIC_CLI_VERSION.tar.gz" \
  bin/peer bin/configtxgen bin/osnadmin
fetch "https://github.com/hyperledger/fabric-ca/releases/download/v$FABRIC_CA_VERSION/hyperledger-fabric-ca-linux-amd64-$FABRIC_CA_VERSION.tar.gz" \
  bin/fabric-ca-client
"$BIN_DIR/peer" version | sed -n 2p
"$BIN_DIR/fabric-ca-client" version | sed -n 2p

info "Container images (pinned by digest)"
for entry in "${IMAGES[@]}"; do
  name="${entry%%=*}"; src="${entry#*=}"
  docker pull -q "$src" >/dev/null
  docker tag "$src" "$name"
  echo "  $name"
done

if [ -z "${SKIP_NPM:-}" ]; then
  info "Node.js dependencies (npm ci)"
  npm ci --prefix "$ROOT_DIR/backend/api-gateway" --no-audit --no-fund
  npm ci --prefix "$ROOT_DIR/benchmarks/caliper" --no-audit --no-fund
fi

info "Setup complete. Next: scripts/quick-check.sh"
