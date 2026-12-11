#!/usr/bin/env node
// Build the performance table (six cells per configuration) for one run id.
//
//   node summarize.js --run-id dry-20261113-020000
const fs = require('fs');
const path = require('path');
const { recordedLabel } = require('../naming');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
if (!args['run-id']) { console.error('usage: node summarize.js --run-id <id>'); process.exit(2); }

const dir = path.join(__dirname, 'results', args['run-id']);
if (!fs.existsSync(dir)) { console.error(`no results directory ${dir}`); process.exit(2); }

const OPS = ['write', 'read'];
const RATES = [10, 100, 500];
// Every configuration that has at least one cell in this run, in a fixed order.
// Formal runs recorded under the earlier labels keep their cell directory names; rows use the
// manuscript's labels (naming.js).
const cellLabel = (config) => recordedLabel(args['run-id'], config);
const CONFIGS = ['C1', 'C2', 'C3'].filter((c) => fs.readdirSync(dir).some((d) => d.startsWith(`${cellLabel(c)}-`)));

function readCsv(file) {
  if (!fs.existsSync(file)) return [];
  const lines = fs.readFileSync(file, 'utf8').trim().split('\n');
  if (lines.length < 2) return [];
  const headers = lines[0].split(',');
  return lines.slice(1).map((line) => {
    const cols = line.split(',');
    const row = {};
    headers.forEach((h, i) => { row[h] = cols[i]; });
    return row;
  });
}

function mean(nums) {
  const xs = nums.filter((n) => Number.isFinite(n));
  if (!xs.length) return null;
  return xs.reduce((a, b) => a + b, 0) / xs.length;
}

function max(nums) {
  const xs = nums.filter((n) => Number.isFinite(n));
  if (!xs.length) return null;
  return Math.max(...xs);
}

function num(x) {
  const n = Number(x);
  return Number.isFinite(n) ? n : null;
}

function fmt(x, digits) {
  if (x === null || x === undefined || Number.isNaN(x)) return '';
  return Number(x).toFixed(digits);
}

function pct(x) {
  if (x === null || x === undefined) return '';
  return `${(100 * x).toFixed(1)}%`;
}

function loadCell(config, op, rate) {
  const cell = path.join(dir, `${cellLabel(config)}-${op}-${rate}`);
  const metaPath = path.join(cell, 'meta.json');
  const k6Path = path.join(cell, 'k6-summary.json');
  if (!fs.existsSync(metaPath) || !fs.existsSync(k6Path)) return { missing: true, config, op, rate, cell };
  const meta = JSON.parse(fs.readFileSync(metaPath, 'utf8'));
  const k6 = JSON.parse(fs.readFileSync(k6Path, 'utf8'));
  const compact = k6 && k6.compact ? k6.compact : {};
  const host = readCsv(path.join(cell, 'host-cpu.csv'));
  const gateway = readCsv(path.join(cell, 'gateway.csv'));
  const containers = readCsv(path.join(cell, 'containers.csv'));

  const duration = meta.durationSec || Number(String(compact.duration || '60s').replace(/s$/, '')) || 60;
  const target = meta.targetRate || compact.rate;
  const iterations = compact.iterations || 0;
  const dropped = compact.droppedIterations || 0;
  const httpReqs = compact.httpReqs || 0;
  const success = compact.success || 0;
  const failure = compact.failure || 0;
  const intended = target * duration;
  const actualSendRate = duration ? (intended - dropped) / duration : null;
  const throughput = duration ? success / duration : null;
  const denom = success + failure;
  const successRate = denom ? success / denom : (httpReqs ? success / httpReqs : null);
  const lat = compact.httpReqDuration || {};

  const hostCpu = mean(host.map((r) => num(r.cpu_pct)));
  const gwCpu = mean(gateway.map((r) => num(r.cpu_pct)));
  const gwRss = gateway.map((r) => num(r.rss_bytes));

  const byTs = new Map();
  const k6Cpu = [];
  containers.forEach((r) => {
    const cpu = num(r.cpu_pct);
    const mem = num(r.mem_bytes);
    if (r.kind === 'k6') {
      if (cpu !== null) k6Cpu.push(cpu);
      return;
    }
    if (!byTs.has(r.timestamp)) byTs.set(r.timestamp, { cpu: 0, mem: 0 });
    const agg = byTs.get(r.timestamp);
    if (cpu !== null) agg.cpu += cpu;
    if (mem !== null) agg.mem += mem;
  });
  const storageCpu = mean([...byTs.values()].map((v) => v.cpu));
  const storageMemPeak = max([...byTs.values()].map((v) => v.mem));
  const combinedPeak = max(gateway.map((r) => {
    const rss = num(r.rss_bytes);
    const stor = byTs.get(r.timestamp);
    if (rss === null) return null;
    return rss + ((stor && stor.mem) || 0);
  }));

  const codes = { ...(compact.codes || {}) };
  if (dropped) codes.dropped_iterations = dropped;
  delete codes.OK;
  const failText = Object.entries(codes)
    .filter(([, n]) => n)
    .sort((a, b) => b[1] - a[1])
    .map(([k, n]) => `${k}:${n}`)
    .join(', ') || 'none';

  return {
    missing: false, config, op, rate, cell, meta, compact,
    targetRate: target,
    actualSendRate,
    throughput,
    successRate,
    latencyAvgMs: lat.avg ?? null,
    latencyP50Ms: lat.med ?? null,
    latencyP95Ms: lat['p(95)'] ?? null,
    latencyP99Ms: lat['p(99)'] ?? null,
    latencyMaxMs: lat.max ?? null,
    hostCpu,
    gatewayCpu: gwCpu,
    storageCpu,
    k6Cpu: mean(k6Cpu),
    memPeakBytes: combinedPeak !== null ? combinedPeak : storageMemPeak,
    gatewayRssPeak: max(gwRss),
    failures: failText,
    dropped,
    iterations,
    httpReqs,
    success,
    failure,
    intended,
    vusMax: compact.vusMax,
    testRunDurationMs: compact.testRunDurationMs,
  };
}

function bytesMb(n) {
  if (n === null || n === undefined) return '';
  return `${(n / (1024 * 1024)).toFixed(0)}`;
}

const rows = [];
for (const config of CONFIGS) {
  for (const op of OPS) {
    for (const rate of RATES) rows.push(loadCell(config, op, rate));
  }
}

const header = [
  'config', 'op', 'target_tps', 'actual_send_tps', 'throughput_ok_tps', 'success_rate',
  'avg_ms', 'p50_ms', 'p95_ms', 'p99_ms', 'max_ms', 'host_cpu_pct', 'gateway_cpu_pct', 'storage_cpu_pct',
  'mem_peak_mb', 'failures',
];
const lines = [];
lines.push(`# Section 6.4.1 performance: ${args['run-id']}`, '');
lines.push('Latency is k6 `http_req_duration` in milliseconds (all completed requests). CPU is the mean over 1-second samples: host CPU is 0–100% of all cores; gateway and storage CPU use Docker’s scale (100% = one core). Storage CPU is MongoDB for C1, or the four peers, the orderer and the chaincode containers of that configuration (`libchain-c2` or `libchain-c3`) for C2 and C3. p99 is blank for runs made before 2026-11-15, when k6 did not yet record it. Memory peak is gateway RSS plus those storage containers. `dropped_iterations` are requests k6 could not start for lack of VUs.', '');
lines.push(`| ${header.join(' | ')} |`);
lines.push(`| ${header.map(() => '---').join(' | ')} |`);
for (const r of rows) {
  if (r.missing) {
    lines.push(`| ${r.config} | ${r.op} | ${r.rate} |  |  |  |  |  |  |  |  |  |  |  |  | MISSING ${path.basename(r.cell)} |`);
    continue;
  }
  lines.push(`| ${r.config} | ${r.op} | ${r.targetRate} | ${fmt(r.actualSendRate, 1)} | ${fmt(r.throughput, 1)} | ${pct(r.successRate)} | ${fmt(r.latencyAvgMs, 1)} | ${fmt(r.latencyP50Ms, 1)} | ${fmt(r.latencyP95Ms, 1)} | ${fmt(r.latencyP99Ms, 1)} | ${fmt(r.latencyMaxMs, 1)} | ${fmt(r.hostCpu, 1)} | ${fmt(r.gatewayCpu, 1)} | ${fmt(r.storageCpu, 1)} | ${bytesMb(r.memPeakBytes)} | ${r.failures} |`);
}
lines.push('');

const outMd = path.join(dir, 'summary.md');
const outJson = path.join(dir, 'summary.json');
fs.writeFileSync(outMd, `${lines.join('\n')}\n`);
fs.writeFileSync(outJson, `${JSON.stringify({ runId: args['run-id'], labels: 'manuscript', rows }, null, 2)}\n`);
console.log(lines.join('\n'));
console.log(`\nwrote ${outMd}`);
