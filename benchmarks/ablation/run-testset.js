#!/usr/bin/env node
// Section 6.4.2 runner: submits the test set to one configuration through its REST gateway and
// logs every record as accepted, rejected by an REA check, rejected by basic validation, or failed.
//
//   node run-testset.js --config C1 --url http://localhost:3101 --run-id A-20261113-01 [--testset testset.json] [--concurrency 20]
//
// Records of one sequence are submitted strictly in order, each after the previous one is committed.
// Different sequences use different batteries, so several sequences may run at the same time.
// The run ID prefixes every battery ID, which lets the same test set be submitted again to a ledger
// that already holds an earlier run.
const fs = require('fs');
const path = require('path');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
for (const key of ['config', 'url', 'run-id']) if (!args[key]) { console.error(`missing --${key}`); process.exit(2); }
const ROOT = path.resolve(__dirname, '../..');
const testset = JSON.parse(fs.readFileSync(path.resolve(args.testset || path.join(__dirname, 'testset.json')), 'utf8'));
const tokens = JSON.parse(fs.readFileSync(args.tokens || path.join(ROOT, 'fabric/network/libchain/organizations/ablation-tokens.json'), 'utf8'));
const outDir = path.join(__dirname, 'results', args['run-id']);
fs.mkdirSync(outDir, { recursive: true });
const logPath = path.join(outDir, `${args.config}.jsonl`);
if (fs.existsSync(logPath)) { console.error(`${logPath} already exists; use a new --run-id`); process.exit(2); }
const log = fs.createWriteStream(logPath);

const PATHS = { VEHICLE_BINDING: 'vehicle-binding', MAINTENANCE: 'maintenance', EOL_ASSESSMENT: 'eol-assessment', RECYCLING_CLAIM: 'recycling-claim' };
const REA_CODES = new Set(['REA_STATE', 'REA_PATHWAY', 'REA_ROLE']);
const BASIC_CODES = new Set(['BAD_REQUEST', 'NOT_FOUND', 'DUPLICATE']);
const counts = { accepted: 0, rea_rejected: 0, basic_rejected: 0, failed: 0 };

async function submit(sequence, record) {
  const batteryId = `${args['run-id']}-${record.battery}`;
  const registration = record.event === 'REGISTRATION';
  const url = `${args.url}/api/v1/batteries${registration ? '' : `/${batteryId}/${PATHS[record.event]}`}`;
  const body = registration ? { batteryId, ...record.body } : record.body;
  const started = process.hrtime.bigint();
  let httpStatus = 0, code = '', message = '';
  try {
    const res = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${tokens[record.role]}` }, body: JSON.stringify(body), signal: AbortSignal.timeout(120000) });
    httpStatus = res.status;
    const json = await res.json().catch(() => ({}));
    code = json.code || '';
    message = json.message || '';
  } catch (error) {
    code = 'CLIENT_ERROR';
    message = String(error.message || error);
  }
  const outcome = httpStatus === 201 ? 'accepted' : REA_CODES.has(code) ? 'rea_rejected' : BASIC_CODES.has(code) ? 'basic_rejected' : 'failed';
  counts[outcome]++;
  log.write(`${JSON.stringify({
    time: new Date().toISOString(), runId: args['run-id'], config: args.config, sequence: sequence.id, sequenceType: sequence.type, variant: sequence.variant,
    index: record.index, batteryId, recordId: record.body.recordId, event: record.event, role: record.role,
    label: record.label, errorType: record.errorType || null, expectedCode: record.expectedCode || null,
    httpStatus, code: code || null, message: message || null, outcome, latencyMs: Math.round(Number(process.hrtime.bigint() - started) / 1e4) / 100,
  })}\n`);
}

async function main() {
  const queue = [...testset.sequences];
  const total = testset.summary.records;
  const started = Date.now();
  const worker = async () => {
    for (let sequence = queue.shift(); sequence; sequence = queue.shift()) {
      for (const record of sequence.records) await submit(sequence, record);
    }
  };
  const progress = setInterval(() => {
    const done = Object.values(counts).reduce((a, b) => a + b, 0);
    process.stderr.write(`\r${args.config}: ${done}/${total} records`);
  }, 1000);
  await Promise.all(Array.from({ length: Number(args.concurrency || 20) }, worker));
  clearInterval(progress);
  await new Promise((resolve) => log.end(resolve));
  const gateway = await fetch(`${args.url}/healthz`).then((r) => r.json()).catch(() => null);
  const meta = { runId: args['run-id'], config: args.config, url: args.url, gateway, seed: testset.seed, records: total, concurrency: Number(args.concurrency || 20), startedAt: new Date(started).toISOString(), durationSec: Math.round((Date.now() - started) / 100) / 10, counts };
  fs.writeFileSync(path.join(outDir, `${args.config}.meta.json`), `${JSON.stringify(meta, null, 2)}\n`);
  process.stderr.write('\n');
  console.log(JSON.stringify(meta));
}

main().catch((error) => { console.error(error); process.exit(1); });
