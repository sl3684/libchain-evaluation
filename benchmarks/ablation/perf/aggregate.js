#!/usr/bin/env node
// Aggregate repeated performance runs: mean, standard deviation and 95% confidence interval per cell.
//
//   node aggregate.js --prefix <run-prefix>
//
// Reads results/<run-prefix>-r<i>/summary.json for every repetition i and writes
// results/<run-prefix>-aggregate.md and .json. The interval uses Student's t with n-1 degrees of
// freedom, so it is honest for small n; with n = 1 no interval is given.
const fs = require('fs');
const path = require('path');
const { paperLabel } = require('../naming');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
if (!args.prefix) { console.error('usage: node aggregate.js --prefix <run-prefix>'); process.exit(2); }
const RESULTS = path.join(__dirname, 'results');
const runs = fs.readdirSync(RESULTS).filter((d) => new RegExp(`^${args.prefix}-r\\d+$`).test(d)
  && fs.existsSync(path.join(RESULTS, d, 'summary.json'))).sort((a, b) => Number(a.split('-r').pop()) - Number(b.split('-r').pop()));
if (!runs.length) { console.error(`no runs found for prefix ${args.prefix}`); process.exit(2); }
// With a validity file (validity.js), only valid repetitions are aggregated unless --all is given.
const validityFile = path.join(RESULTS, `${args.prefix}-validity.json`);
const excluded = [];
if (fs.existsSync(validityFile) && !('all' in args)) {
  const valid = new Set(JSON.parse(fs.readFileSync(validityFile, 'utf8')).runs.filter((r) => r.valid).map((r) => r.run));
  for (let i = runs.length - 1; i >= 0; i--) if (!valid.has(runs[i])) excluded.unshift(...runs.splice(i, 1));
  if (excluded.length) console.error(`excluded as invalid (see ${args.prefix}-validity.md): ${excluded.join(', ')}`);
  if (!runs.length) { console.error('no valid repetitions'); process.exit(2); }
}

// Two-sided 95% critical values of Student's t for 1..30 degrees of freedom.
const T95 = [12.706, 4.303, 3.182, 2.776, 2.571, 2.447, 2.365, 2.306, 2.262, 2.228, 2.201, 2.179, 2.160, 2.145, 2.131,
  2.120, 2.110, 2.101, 2.093, 2.086, 2.080, 2.074, 2.069, 2.064, 2.060, 2.056, 2.052, 2.048, 2.045, 2.042];
function stats(xs) {
  const v = xs.filter((x) => Number.isFinite(x));
  const n = v.length;
  if (!n) return { n: 0 };
  const mean = v.reduce((a, b) => a + b, 0) / n;
  if (n === 1) return { n, mean };
  const sd = Math.sqrt(v.reduce((a, b) => a + (b - mean) ** 2, 0) / (n - 1));
  const half = (T95[Math.min(n - 1, 30) - 1] * sd) / Math.sqrt(n);
  return { n, mean, sd, ci95: [mean - half, mean + half] };
}

const METRICS = [
  ['actualSendRate', 'send rate (/s)', 1], ['throughput', 'throughput (/s)', 1], ['successRate', 'success rate (%)', 100],
  ['latencyAvgMs', 'avg latency (ms)', 1], ['latencyP50Ms', 'p50 (ms)', 1], ['latencyP95Ms', 'p95 (ms)', 1],
  ['latencyP99Ms', 'p99 (ms)', 1], ['latencyMaxMs', 'max (ms)', 1], ['hostCpu', 'host CPU (%)', 1],
  ['gatewayCpu', 'gateway CPU (%)', 1], ['storageCpu', 'storage CPU (%)', 1],
  ['memPeakBytes', 'memory peak (MB)', 1 / 1048576],
];

const cells = new Map();
const orders = [];
for (const run of runs) {
  const summary = JSON.parse(fs.readFileSync(path.join(RESULTS, run, 'summary.json'), 'utf8'));
  // Summaries of formal runs written before the renumbering carry the earlier labels (naming.js).
  const label = (c) => (summary.labels === 'manuscript' ? c : paperLabel(run, c));
  const rows = summary.rows.map((r) => ({ ...r, config: label(r.config) }));
  const orderFile = path.join(RESULTS, run, 'order.txt');
  if (fs.existsSync(orderFile)) orders.push(`${run}: ${((fs.readFileSync(orderFile, 'utf8').match(/order=(.*)/) || [])[1] || '?').split(' ').map(label).join(' ')}`);
  for (const r of rows.filter((x) => !x.missing)) {
    const key = `${r.config}|${r.op}|${r.targetRate}`;
    if (!cells.has(key)) cells.set(key, { config: r.config, op: r.op, rate: r.targetRate, values: {} });
    const cell = cells.get(key);
    for (const [m] of METRICS) (cell.values[m] = cell.values[m] || []).push(r[m]);
  }
}

const out = [...cells.values()].sort((a, b) => a.config.localeCompare(b.config) || a.op.localeCompare(b.op) || a.rate - b.rate)
  .map((c) => ({ config: c.config, op: c.op, rate: c.rate, ...Object.fromEntries(METRICS.map(([m, , scale]) => [m, stats(c.values[m].map((x) => (x == null ? NaN : x * scale)))])) }));

const fmt = (s) => (!s || !s.n ? '' : s.n === 1 ? s.mean.toFixed(1) : `${s.mean.toFixed(1)} ± ${(s.ci95[1] - s.mean).toFixed(1)}`);
const shown = ['throughput', 'successRate', 'latencyAvgMs', 'latencyP50Ms', 'latencyP95Ms', 'latencyP99Ms', 'latencyMaxMs', 'storageCpu', 'memPeakBytes'];
const lines = [`# Section 6.4.1 performance: ${runs.length} repetitions (${args.prefix})`, '',
  ...(excluded.length ? [`Excluded as invalid: ${excluded.join(', ')} (see ${args.prefix}-validity.md).`, ''] : []),
  'Each value is the mean over repetitions ± the half-width of its 95% confidence interval (Student t, n-1 degrees of freedom).',
  'Configuration order per repetition, randomised:', '', ...orders.map((o) => `- ${o}`), '',
  `| config | op | target | n | ${shown.map((m) => METRICS.find((x) => x[0] === m)[1]).join(' | ')} |`,
  `|---|---|---|---|${shown.map(() => '---').join('|')}|`,
  ...out.map((r) => `| ${r.config} | ${r.op} | ${r.rate} | ${r.throughput.n} | ${shown.map((m) => fmt(r[m])).join(' | ')} |`), ''];
fs.writeFileSync(path.join(RESULTS, `${args.prefix}-aggregate.md`), lines.join('\n'));
fs.writeFileSync(path.join(RESULTS, `${args.prefix}-aggregate.json`), `${JSON.stringify({ prefix: args.prefix, labels: 'manuscript', runs, excluded, cells: out }, null, 1)}\n`);
console.log(lines.join('\n'));
