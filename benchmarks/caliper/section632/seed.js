#!/usr/bin/env node
// Seeds the ledger for the Section 6.3.2 benchmark and writes fixtures.json.
//   node seed.js [--pool 1500]
// Creates one battery manufacturer, one EV manufacturer and one battery type, then two pools:
//   assessment pool: batteries in use in a vehicle (targets of AddSohAssessment)
//   swap pool: vehicles with one battery installed and one spare battery (targets of AddSwapEvent)
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const grpc = require('@grpc/grpc-js');
const { connect, signers } = require('@hyperledger/fabric-gateway');

const ROOT = path.resolve(__dirname, '../../..');
const ORG = path.join(ROOT, 'fabric/network/libchain/organizations/peerOrganizations/libchaindev.libchain.com');
const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
const POOL = Number(args.pool || 1500);
const CONCURRENCY = Number(args.concurrency || 60);
const RUN = Date.now().toString(36);

function gateway() {
  const msp = path.join(ORG, 'users/Admin@libchaindev.libchain.com/msp');
  const keyDir = path.join(msp, 'keystore');
  const key = fs.readFileSync(path.join(keyDir, fs.readdirSync(keyDir)[0]));
  const client = new grpc.Client('localhost:9051',
    grpc.credentials.createSsl(fs.readFileSync(path.join(ORG, 'peers/peer0.libchaindev.libchain.com/tls/ca.crt'))),
    { 'grpc.ssl_target_name_override': 'peer0.libchaindev.libchain.com' });
  return {
    client,
    gw: connect({
      client,
      identity: { mspId: 'LibchainDevMSP', credentials: fs.readFileSync(path.join(msp, 'signcerts/cert.pem')) },
      signer: signers.newPrivateKeySigner(crypto.createPrivateKey(key)),
    }),
  };
}

async function mapLimit(count, limit, fn) {
  const out = new Array(count);
  let next = 0;
  await Promise.all(Array.from({ length: Math.min(limit, count) }, async () => {
    for (let i = next++; i < count; i = next++) out[i] = await fn(i);
  }));
  return out;
}

async function main() {
  const { client, gw } = gateway();
  const contract = gw.getNetwork('mychannel').getContract('ev-lifecycle');
  // The same transaction can fail transiently (for example an endorsement mismatch right after a commit); retry a few times.
  const submit = async (name, ...a) => {
    for (let attempt = 1; ; attempt++) {
      try {
        return Buffer.from(await contract.submitTransaction(name, ...a)).toString('utf8').replace(/^"|"$/g, '');
      } catch (error) {
        if (attempt >= 4) throw new Error(`${name} failed: ${error.message}`);
        await new Promise((r) => setTimeout(r, 500 * attempt));
      }
    }
  };
  const now = () => new Date().toISOString();

  const manufacturerId = await submit('RegisterBatteryManufacturer', `s632-bm-${RUN}`, `s632-bm-${RUN}`, 'S632', 'Section 6.3.2 Battery Maker', `S632BM${RUN}`);
  const evManufacturerId = await submit('RegisterEVManufacturer', `s632-evm-${RUN}`, `s632-evm-${RUN}`, 'S632', 'Section 6.3.2 EV Maker', `S632EVM${RUN}`);
  const batteryTypeId = await submit('RegisterBatteryType', `s632-type-${RUN}`, `S632-TYPE-${RUN}`, 'Benchmark pack', 'NMC', '100', '400', manufacturerId);
  console.log('actors and battery type registered');

  const manufacture = (tag) => submit('ManufactureBattery', `s632-${tag}-${RUN}`, `s632-${tag}-${RUN}`, batteryTypeId, manufacturerId, now());
  const putInUse = async (batteryId, vin) => {
    await submit('RecordVehicleProduction', batteryId, vin, evManufacturerId, 'truck', 'S632', 'Model-B', 'Benchmark truck', '2025-01-01', 'PLANT-1', 'CN', 'Yunnan', 's632-seed', now());
    await submit('RecordVehicleSales', batteryId, vin, '2025-02-01', 'Yunnan', '', 'Benchmark dealer', 'DLR-1', 'fleet', 'Benchmark fleet', 'FLEET-1', '', '', 's632-seed', now());
  };

  let done = 0;
  const tick = () => { done++; if (done % 250 === 0) console.log(`  ${done}/${POOL * 2} pool entries`); };
  const assessmentPool = await mapLimit(POOL, CONCURRENCY, async (i) => {
    const vin = `S632A${RUN}${String(i).padStart(5, '0')}`.toUpperCase();
    const batteryId = await manufacture(`soh-${i}`);
    await putInUse(batteryId, vin);
    tick();
    return { batteryId, vin };
  });
  const swapPool = await mapLimit(POOL, CONCURRENCY, async (i) => {
    const vin = `S632S${RUN}${String(i).padStart(5, '0')}`.toUpperCase();
    const installed = await manufacture(`swap-a-${i}`);
    await putInUse(installed, vin);
    const spare = await manufacture(`swap-b-${i}`);
    tick();
    return { vin, installed, spare };
  });

  const fixtures = { seededAt: now(), run: RUN, manufacturerId, evManufacturerId, batteryTypeId, assessmentPool, swapPool };
  fs.writeFileSync(path.join(__dirname, 'fixtures.json'), `${JSON.stringify(fixtures)}\n`);
  console.log(`wrote fixtures.json: ${assessmentPool.length} assessment targets, ${swapPool.length} swap vehicles`);
  gw.close();
  client.close();
}

main().catch((error) => { console.error(error); process.exit(1); });
