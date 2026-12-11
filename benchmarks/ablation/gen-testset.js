#!/usr/bin/env node
// Section 6.4.2 (C1 vs C2): fault-injection test set generator (manuscript Section 6.4, Table 7).
//
//   node gen-testset.js [--seed 20261113] [--per-group 100] [--out testset.json]
//
// Output: 100 valid lifecycle sequences plus 100 sequences per error type (E1, E2, E3). Every
// error sequence is a valid sequence with exactly one invalid record injected. The same seed
// always produces the same file. Each record carries its label and the expected outcome.
const fs = require('fs');
const path = require('path');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
const SEED = Number(args.seed || 20261113);
const PER_GROUP = Number(args['per-group'] || 100);
const OUT = path.resolve(args.out || path.join(__dirname, 'testset.json'));

// mulberry32: small deterministic PRNG.
let state = SEED >>> 0;
function rand() {
  state = (state + 0x6d2b79f5) >>> 0;
  let t = state;
  t = Math.imul(t ^ (t >>> 15), t | 1);
  t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
}
const int = (lo, hi) => lo + Math.floor(rand() * (hi - lo + 1));
const pick = (list) => list[int(0, list.length - 1)];
const round1 = (x) => Math.round(x * 10) / 10;

const ROLE = { REGISTRATION: 'battery-manufacturer', VEHICLE_BINDING: 'ev-manufacturer', MAINTENANCE: 'maintainer', EOL_ASSESSMENT: 'recycler', RECYCLING_CLAIM: 'recycler' };
const CHEMISTRIES = ['NMC', 'LFP', 'NCA'];

// A lifecycle is built as a list of records for one battery; `clock` keeps event dates increasing.
function lifecycle(battery) {
  let day = int(0, 300);
  let odometer = 0;
  let soh = 100;
  let n = 0;
  const date = () => new Date(Date.UTC(2021, 0, 1) + (day += int(20, 200)) * 86400000).toISOString().slice(0, 10);
  const rec = (event, body, role) => ({ battery, event, role: role || ROLE[event], body: { recordId: `${event.toLowerCase()}-${++n}`, eventDate: date(), ...body }, label: 'valid' });
  return {
    registration: (role) => rec('REGISTRATION', { manufacturerId: `BM-${int(1, 5)}`, batchNumber: `BATCH-${int(1000, 9999)}`, chemicalSystem: pick(CHEMISTRIES), nominalCapacityAh: pick([50, 60, 75, 100]), nominalVoltageV: pick([350, 400, 800]) }, role),
    binding: (role) => rec('VEHICLE_BINDING', { vin: `VIN${int(1e9, 9e9)}`, evManufacturerId: `EVM-${int(1, 5)}` }, role),
    maintenance: (role) => {
      odometer += int(5000, 40000);
      soh = round1(soh - rand() * 6);
      return rec('MAINTENANCE', { eventType: pick(['inspection', 'repair', 'software-update']), serviceCompanyId: `SC-${int(1, 8)}`, odometerKm: odometer, stateOfHealthPct: soh }, role);
    },
    assessment: (outcome, role) => rec('EOL_ASSESSMENT', { assessorCompanyId: `RC-${int(1, 4)}`, stateOfHealthPct: outcome === 'RECYCLING' ? round1(40 + rand() * 30) : round1(72 + rand() * 13), outcome }, role),
    claim: (role) => rec('RECYCLING_CLAIM', { recyclingCompanyId: `RC-${int(1, 4)}`, recyclingActivityType: pick(['hydrometallurgy', 'pyrometallurgy', 'direct-recycling']) }, role),
  };
}

const inject = (record, errorType, expectedCode, note) => ({ ...record, label: 'invalid', errorType, expectedCode, note });

// Valid sequence: registration, vehicle binding, 0-3 maintenance records, assessment (recycling), recycling claim.
function validSequence(battery) {
  const lc = lifecycle(battery);
  const records = [lc.registration(), lc.binding()];
  for (let k = int(0, 3); k > 0; k--) records.push(lc.maintenance());
  records.push(lc.assessment('RECYCLING'), lc.claim());
  return { lc, records };
}

const builders = {
  VALID: (battery) => ({ variant: 'valid', records: validSequence(battery).records }),

  // E1: a recycling claim while the battery is still in service and has no assessment on record.
  // Injected at a random point between vehicle binding and the assessment; the sequence then continues.
  E1: (battery) => {
    const { lc, records } = validSequence(battery);
    const at = int(2, records.length - 2);
    records.splice(at, 0, inject(lc.claim(), 'E1', 'REA_STATE', 'recycling claim for a battery in service with no assessment'));
    return { variant: 'claim-without-assessment', records };
  },

  // E2: conflicting end-of-life pathway, two variants in equal numbers.
  E2: (battery, i) => {
    if (i % 2 === 0) {
      // (a) the battery is assessed for second life, then a recycling claim is submitted.
      const lc = lifecycle(battery);
      const records = [lc.registration(), lc.binding()];
      for (let k = int(0, 3); k > 0; k--) records.push(lc.maintenance());
      records.push(lc.assessment('SECOND_LIFE'));
      records.push(inject(lc.claim(), 'E2', 'REA_PATHWAY', 'recycling claim for a battery assessed for second life'));
      return { variant: 'claim-after-second-life-assessment', records };
    }
    // (b) any event after the recycling claim, submitted by the role that normally submits it.
    const { lc, records } = validSequence(battery);
    const extra = pick(['maintenance', 'assessment', 'claim', 'binding']);
    const record = extra === 'assessment' ? lc.assessment('RECYCLING') : lc[extra]();
    records.push(inject(record, 'E2', 'REA_PATHWAY', `${record.event} after the recycling claim`));
    return { variant: 'event-after-recycling-claim', records };
  },

  // E3: a production or maintenance record submitted by a recycler identity, in equal numbers.
  E3: (battery, i) => {
    const { lc, records } = validSequence(battery);
    if (i % 2 === 0) {
      // (a) the recycler registers a battery. It uses its own battery ID so that the valid records
      // of the sequence are unaffected in either configuration.
      const rogue = lifecycle(`${battery}-rogue`).registration('recycler');
      records.unshift(inject(rogue, 'E3', 'REA_ROLE', 'production record submitted by a recycler'));
      return { variant: 'recycler-submits-production', records };
    }
    // (b) the recycler submits a maintenance record while the battery is in service.
    const at = int(2, records.length - 2);
    records.splice(at, 0, inject(lc.maintenance('recycler'), 'E3', 'REA_ROLE', 'maintenance record submitted by a recycler'));
    return { variant: 'recycler-submits-maintenance', records };
  },
};

const sequences = [];
for (const type of ['VALID', 'E1', 'E2', 'E3']) {
  for (let i = 0; i < PER_GROUP; i++) {
    const id = `${type}-${String(i + 1).padStart(3, '0')}`;
    const { variant, records } = builders[type](id, i);
    // Record IDs follow the order of submission within the sequence.
    records.forEach((r, index) => { r.index = index; r.body.recordId = `${String(index + 1).padStart(2, '0')}-${r.event.toLowerCase()}`; });
    sequences.push({ id, type, variant, records });
  }
}

const all = sequences.flatMap((s) => s.records);
const count = (f) => all.filter(f).length;
const summary = {
  sequences: sequences.length,
  records: all.length,
  validRecords: count((r) => r.label === 'valid'),
  invalidRecords: count((r) => r.label === 'invalid'),
  injectedByType: Object.fromEntries(['E1', 'E2', 'E3'].map((t) => [t, count((r) => r.errorType === t)])),
  variants: sequences.reduce((acc, s) => ({ ...acc, [s.variant]: (acc[s.variant] || 0) + 1 }), {}),
};
fs.writeFileSync(OUT, `${JSON.stringify({ seed: SEED, perGroup: PER_GROUP, summary, sequences }, null, 1)}\n`);
console.log(`wrote ${OUT}`);
console.log(JSON.stringify(summary, null, 2));
