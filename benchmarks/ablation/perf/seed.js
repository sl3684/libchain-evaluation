#!/usr/bin/env node
// Write a fixed set of batteries used as the read-load working set. C1 and C2 receive the same IDs.
// Already-present batteries (HTTP 409 DUPLICATE) count as seeded.
//
//   node seed.js --config C1 --url http://localhost:3101 [--count 1000] [--concurrency 16]
//   node seed.js --config C2 --url http://localhost:3102
const fs = require('fs');
const path = require('path');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
if (!args.config || !args.url) { console.error('usage: node seed.js --config C1|C2|C3 --url http://localhost:PORT [--count 1000] [--concurrency 16]'); process.exit(2); }

const ROOT = path.resolve(__dirname, '../../..');
const tokens = JSON.parse(fs.readFileSync(args.tokens || path.join(ROOT, 'fabric/network/libchain/organizations/ablation-tokens.json'), 'utf8'));
const token = tokens['battery-manufacturer'];
if (!token) { console.error('battery-manufacturer token missing'); process.exit(2); }

const count = Number(args.count || 1000);
const concurrency = Number(args.concurrency || (args.config === 'C1' ? 16 : 8));
const baseUrl = args.url.replace(/\/$/, '');
const ids = Array.from({ length: count }, (_, i) => `perf-seed-${String(i + 1).padStart(4, '0')}`);
const outFile = args.out || path.join(__dirname, 'seed-ids.json');

async function register(batteryId) {
  const body = JSON.stringify({ batteryId, recordId: 'r-seed', chemicalSystem: 'NMC', nominalCapacityAh: 60 });
  const res = await fetch(`${baseUrl}/api/v1/batteries`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
    body,
    signal: AbortSignal.timeout(120000),
  });
  if (res.status === 201) return 'created';
  let code = '';
  try { code = (await res.json()).code || ''; } catch (e) { code = ''; }
  if (res.status === 409 && code === 'DUPLICATE') return 'exists';
  const text = await res.text().catch(() => '');
  throw new Error(`${batteryId}: HTTP ${res.status} ${code} ${text.slice(0, 180)}`);
}

async function main() {
  const health = await fetch(`${baseUrl}/healthz`, { signal: AbortSignal.timeout(5000) });
  if (!health.ok) throw new Error(`gateway ${args.config} is not healthy (${health.status})`);
  const counts = { created: 0, exists: 0 };
  let next = 0;
  const worker = async () => {
    for (;;) {
      const i = next++;
      if (i >= ids.length) return;
      const result = await register(ids[i]);
      counts[result]++;
      if ((counts.created + counts.exists) % 100 === 0 || i + 1 === ids.length) {
        process.stderr.write(`\r${args.config}: ${counts.created + counts.exists}/${ids.length} (created ${counts.created}, already present ${counts.exists})`);
      }
    }
  };
  await Promise.all(Array.from({ length: concurrency }, worker));
  process.stderr.write('\n');
  fs.writeFileSync(outFile, `${JSON.stringify(ids, null, 2)}\n`);
  const sample = ids[0];
  const got = await fetch(`${baseUrl}/api/v1/batteries/${sample}`, { headers: { Authorization: `Bearer ${token}` } });
  if (got.status !== 200) throw new Error(`probe GET ${sample} returned ${got.status}`);
  console.log(JSON.stringify({ config: args.config, count: ids.length, ...counts, outFile }));
}

main().catch((error) => { console.error(error); process.exit(1); });
