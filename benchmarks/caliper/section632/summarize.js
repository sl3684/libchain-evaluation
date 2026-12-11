#!/usr/bin/env node
// Section 6.3.2 summary: joins Caliper's result table with the resource samples of each round.
//   node summarize.js --run-id <run-id>
// Writes results/<run-id>/summary.md and summary.json.
const fs = require('fs');
const path = require('path');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
const dir = path.join(__dirname, 'results', args['run-id']);
const log = fs.readFileSync(path.join(dir, 'caliper.log'), 'utf8').split('\n');

// Caliper logs in local time: "2026.11.15-21:41:08.926".
const epoch = (stamp) => {
  const [, y, mo, d, h, mi, s, ms] = /^(\d+)\.(\d+)\.(\d+)-(\d+):(\d+):(\d+)\.(\d+)/.exec(stamp);
  return new Date(+y, mo - 1, +d, +h, +mi, +s, +ms).getTime() / 1000;
};
const windows = {};
for (const line of log) {
  let m = /^(\S+) .*Started round \d+ \(([^)]+)\)/.exec(line);
  if (m) windows[m[2]] = { start: epoch(m[1]) };
  m = /^(\S+) .*Finished round \d+ \(([^)]+)\)/.exec(line);
  if (m && windows[m[2]]) windows[m[2]].end = epoch(m[1]);
}

// The last "All test results" table holds every round.
const at = log.map((l, i) => (l.includes('### All test results ###') ? i : -1)).filter((i) => i >= 0).pop();
const rows = [];
for (const line of log.slice(at + 1)) {
  const cells = line.split('|').map((c) => c.trim());
  if (cells.length >= 9 && /^\d+$/.test(cells[2])) {
    const [, name, succ, fail, sendRate, maxLat, minLat, avgLat, throughput] = cells;
    rows.push({ name, succ: +succ, fail: +fail, sendRate: +sendRate, maxLat: +maxLat, minLat: +minLat, avgLat: +avgLat, throughput: +throughput });
  }
}

const read = (file) => (fs.existsSync(path.join(dir, file)) ? fs.readFileSync(path.join(dir, file), 'utf8').trim().split('\n').map((l) => l.split('\t')) : []);
const containers = read('containers.tsv').map(([t, name, cpu, mem]) => ({ t: +t, name, cpu: +cpu, mem: +mem }));
const host = read('host.tsv').map(([t, busy]) => ({ t: +t, busy: +busy }));
const isFabric = (name) => /^(peer[01]\.|orderer\.)/.test(name) || /^dev-peer.*ev-lifecycle/.test(name);
const mean = (xs) => (xs.length ? xs.reduce((a, b) => a + b, 0) / xs.length : null);
const round1 = (x) => (x == null ? null : Math.round(x * 10) / 10);

const SOURCES = { human: 'Human operator', assessment: 'Assessment service', iot: 'IoT device' };
const result = rows.map((r) => {
  const [, source, kind, rate] = /^(\w+)-(upload|query)-(\d+)$/.exec(r.name);
  const w = windows[r.name] || {};
  const inWindow = (s) => s.t >= w.start && s.t <= w.end;
  // docker stats prints each container several times per second. Average each container within a
  // second first, then sum the Fabric containers, then average and take the peak over the round.
  const perContainer = {};
  for (const s of containers.filter((c) => isFabric(c.name) && inWindow(c))) {
    const k = `${Math.round(s.t)}|${s.name}`;
    const e = (perContainer[k] = perContainer[k] || { cpu: 0, mem: 0, n: 0 });
    e.cpu += s.cpu; e.mem += s.mem; e.n += 1;
  }
  const perSecond = {};
  for (const [k, e] of Object.entries(perContainer)) {
    const sec = k.split('|')[0];
    const t = (perSecond[sec] = perSecond[sec] || { cpu: 0, mem: 0 });
    t.cpu += e.cpu / e.n; t.mem += e.mem / e.n;
  }
  const seconds = Object.values(perSecond);
  return {
    ...r, source: SOURCES[source], kind, targetTps: +rate,
    successPct: round1((100 * r.succ) / Math.max(1, r.succ + r.fail)),
    // Caliper's throughput counts failed transactions too; this is successful transactions per second of the round.
    successTps: w.start && w.end ? round1(r.succ / (w.end - w.start)) : null,
    fabricCpuPct: round1(mean(seconds.map((s) => s.cpu))),
    fabricMemPeakMb: seconds.length ? Math.round(Math.max(...seconds.map((s) => s.mem))) : null,
    hostCpuPct: round1(mean(host.filter(inWindow).map((s) => s.busy))),
  };
});

const lines = [`# Section 6.3.2 benchmark: run ${args['run-id']}`, '',
  'Full platform chaincode `ev-lifecycle`, Hyperledger Caliper 0.6.0. Latency in seconds. The Caliper throughput counts every completed transaction, failed ones included; successful TPS counts only successful transactions, over the whole round. Fabric CPU is the sum over the four peers, the orderer and the chaincode containers, where 100% is one core; Fabric memory is the peak of the same sum; host CPU is the share of all four cores in use.', '',
  '| Data source | Operation | Target TPS | Send rate | Success | Fail | Success rate | Avg latency | Max latency | Throughput (TPS) | Successful TPS | Fabric CPU | Fabric memory (MB) | Host CPU |',
  '|---|---|---|---|---|---|---|---|---|---|---|---|---|---|'];
for (const r of result) {
  lines.push(`| ${r.source} | ${r.kind} | ${r.targetTps} | ${r.sendRate} | ${r.succ} | ${r.fail} | ${r.successPct}% | ${r.avgLat} | ${r.maxLat} | ${r.throughput} | ${r.successTps ?? '-'} | ${r.fabricCpuPct ?? '-'}% | ${r.fabricMemPeakMb ?? '-'} | ${r.hostCpuPct ?? '-'}% |`);
}
lines.push('');
fs.writeFileSync(path.join(dir, 'summary.md'), lines.join('\n'));
fs.writeFileSync(path.join(dir, 'summary.json'), `${JSON.stringify(result, null, 1)}\n`);
console.log(lines.join('\n'));
