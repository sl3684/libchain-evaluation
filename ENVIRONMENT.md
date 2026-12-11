# Experiment environment

Environment in which every result in this repository was produced (manuscript Sections 6.3.2 and 6.4).
All values were read from the running system. `scripts/setup.sh` installs the same Fabric tools and the
same container images (pinned by digest).

## Host

| Item | Value |
|---|---|
| Virtual machine | Oracle VirtualBox 7.1.6 guest, 4 vCPUs, 15 GiB RAM (VirtualBox does not report steal time to the guest) |
| Physical host | Lenovo Legion Pro 7 laptop, Intel Core i9-14900HX, 32 GB RAM, 64-bit Windows |
| Guest operating system | Ubuntu 24.04.2 LTS, kernel 7.0.0-43-generic |

## Software

| Component | Version | Notes |
|---|---|---|
| Hyperledger Fabric peer / orderer (containers) | 2.5.14 | |
| Fabric command-line tools (`peer`, `configtxgen`, `osnadmin`) | 2.5.10 | Administration from the host only |
| Fabric CA (containers) / `fabric-ca-client` | 1.5.13 | |
| Chaincode build / runtime images | `fabric-ccenv:2.5` (2.5.14) / `fabric-baseos:2.5` (2.5.10) | Go chaincode |
| State database | LevelDB; CouchDB 3.1 for the second tampering layer | |
| Go | 1.22.2 | Vendors the reduced chaincode at deployment |
| Node.js | 20.20.2 | REST gateway, test runners, Caliper |
| Gateway dependencies | Express 5, fabric-network 2.2, MongoDB driver 6 | Exact versions in `backend/api-gateway/package-lock.json` |
| Hyperledger Caliper | 0.6.0 | Section 6.3.2; exact versions in `benchmarks/caliper/package-lock.json` |
| Python | 3.12 | Plots and the independent specification; standard library only |
| Docker Engine / Compose | 28.0.4 / 2.34.0 | Use Engine 28.x; Engine 29 is incompatible (see below) |
| MongoDB (container `mongo:7`) | 7.0.48 | Configuration C1: single-node replica set, authentication on, write concern `w: majority, j: true` |
| k6 (container `grafana/k6`) | 2.4.0 | Load generator, Section 6.4.1 |

### Docker Engine 29

Docker Engine 29 cannot deploy the chaincode. A Fabric 2.5 peer builds each chaincode image through the
Docker API at version 1.25 (legacy builder). Engine 29 rejects that version (`client version 1.25 is too
old`), and `peer lifecycle chaincode install` fails with `docker build failed: ... broken pipe`. Lowering the
daemon's minimum with `DOCKER_MIN_API_VERSION=1.24` gets the request accepted. Engine 29.10.2 then fails while
building the image (a nil-pointer panic in `emitImageID`), and the peer reports `unexpected EOF`. Both were
observed on 2026-12-11 with Engine 29.10.2. Install Engine 28.x instead (`docker-ce` and `docker-ce-cli`
`5:28.0.4-1~ubuntu.24.04~noble` with `containerd.io` 1.7.27 on Ubuntu 24.04), and hold the packages to stop
automatic upgrades. With Engine 28.0.4 every part of `scripts/quick-check.sh` passes.

## Network

Defined in `fabric/network/libchain/`.

| Item | Value |
|---|---|
| Peer organizations | RegulatorMSP, LibchainDevMSP |
| Peers | 2 per organization (4 total) |
| Ordering service | 1 Raft orderer (OrdererMSP) |
| Certificate authorities | 1 Fabric CA per organization (3 total), TLS enabled |
| Channel | `mychannel` |
| Endorsement policy | `MAJORITY Endorsement`: both peer organizations must endorse |
| BatchTimeout / MaxMessageCount | 2 s / 10 |
| AbsoluteMaxBytes / PreferredMaxBytes | 99 MB / 512 KB |

| Container | Host port |
|---|---|
| `peer0.regulator.libchain.com` | 7051 |
| `peer1.regulator.libchain.com` | 8051 |
| `peer0.libchaindev.libchain.com` | 9051 |
| `peer1.libchaindev.libchain.com` | 10051 |
| `orderer.libchain.com` | 7050 (admin 7053) |
| `ca.regulator.libchain.com` | 7054 |
| `ca.libchaindev.libchain.com` | 8054 |
| `ca.orderer.libchain.com` | 9054 |
| REST gateways C1 / C2 / C3 | 3101 / 3102 / 3103 |
| MongoDB (C1) | 127.0.0.1:27017 |
