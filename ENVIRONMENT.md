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
| Docker Engine / Compose | 28.0.4 / 2.34.0 | |
| MongoDB (container `mongo:7`) | 7.0.48 | Configuration C0: single-node replica set, authentication on, write concern `w: majority, j: true` |
| k6 (container `grafana/k6`) | 2.4.0 | Load generator, Section 6.4.1 |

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
| REST gateways C0 / C1 / C2 | 3100 / 3101 / 3102 |
| MongoDB (C0) | 127.0.0.1:27017 |
