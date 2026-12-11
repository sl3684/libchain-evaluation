#!/usr/bin/env node
// Writes generated/network.yaml and generated/benchmark.yaml for the Section 6.3.2 benchmark.
//   node make-config.js [--duration 60] [--rates 1,25,50,100,200,500] [--workers 2]
// Six operations (three data sources, one upload and one query each) at every send rate.
const fs = require('fs');
const path = require('path');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
const DURATION = Number(args.duration || 60);
const RATES = String(args.rates || '1,25,50,100,200,500').split(',').map(Number);
const WORKERS = Number(args.workers || 2);
const ROOT = path.resolve(__dirname, '../../..');
const ORG_DIR = path.join(ROOT, 'fabric/network/libchain/organizations');
const ORG = path.join(ORG_DIR, 'peerOrganizations/libchaindev.libchain.com');
const OUT = path.join(__dirname, 'generated');
fs.mkdirSync(OUT, { recursive: true });

const OPERATIONS = [
  ['human-upload', 'humanUpload.js', 'Human operator upload: ManufactureBattery'],
  ['assessment-upload', 'assessmentUpload.js', 'Assessment service upload: AddSohAssessment'],
  ['iot-upload', 'iotUpload.js', 'IoT device upload: AddSwapEvent'],
  ['human-query', 'humanQuery.js', 'Human operator query: QueryBattery'],
  ['assessment-query', 'assessmentQuery.js', 'Assessment service query: QueryMaintenanceEventsByBattery'],
  ['iot-query', 'iotQuery.js', 'IoT device query: QuerySwapEventsByBattery'],
];

const msp = path.join(ORG, 'users/Admin@libchaindev.libchain.com/msp');
const key = path.join(msp, 'keystore', fs.readdirSync(path.join(msp, 'keystore'))[0]);
fs.writeFileSync(path.join(OUT, 'network.yaml'), `name: LiBchain ablation network
version: "2.0.0"
caliper:
  blockchain: fabric
channels:
  - channelName: mychannel
    contracts:
      - id: ev-lifecycle
organizations:
  - mspid: LibchainDevMSP
    identities:
      certificates:
        - name: 'User1'
          clientPrivateKey:
            path: '${key}'
          clientSignedCert:
            path: '${path.join(msp, 'signcerts/cert.pem')}'
    connectionProfile:
      path: '${path.join(ORG_DIR, 'connection-libchaindev.json')}'
      discover: true
`);

const rounds = [];
for (const [label, module, description] of OPERATIONS) {
  for (const tps of RATES) {
    rounds.push(`    - label: ${label}-${tps}
      description: '${description} at ${tps} TPS'
      txDuration: ${DURATION}
      rateControl:
        type: fixed-rate
        opts:
          tps: ${tps}
      workload:
        module: section632/workloads/${module}`);
  }
}
fs.writeFileSync(path.join(OUT, 'benchmark.yaml'), `test:
  name: section-6.3.2
  description: Six operations (human operator, assessment service, IoT device; upload and query) at ${RATES.join(', ')} TPS, ${DURATION} s each.
  workers:
    number: ${WORKERS}
  rounds:
${rounds.join('\n')}
`);
console.log(`wrote ${OUT}/network.yaml and benchmark.yaml: ${rounds.length} rounds`);
