#!/usr/bin/env node
// Validity check for repeated performance runs (rule fixed before the formal runs of 2026-11-16).
//
//   node validity.js --prefix <run-prefix> [--limit 25]
//
// For every cell of every repetition, reads procs.tsv (written by procs.py) and computes the mean
// CPU used by "foreign" processes: processes that are neither the system under test (containers),
// the gateway, Docker infrastructure, the measurement tools nor kernel threads. The mean is taken
// over all seconds of the cell (host-cpu.csv has one row per second), in % of one core.
//
// Rule: a cell is valid if its foreign CPU is at most --limit (default 25% of one core); a
// repetition is valid only if all its cells are valid. Writes results/<prefix>-validity.md/.json.
const fs = require('fs');
const path = require('path');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
if (!args.prefix) { console.error('usage: node validity.js --prefix <run-prefix> [--limit 25]'); process.exit(2); }
const LIMIT = Number(args.limit || 25);
const RESULTS = path.join(__dirname, 'results');
const runs = fs.readdirSync(RESULTS).filter((d) => new RegExp(`^${args.prefix}-r\\d+$`).test(d))
  .sort((a, b) => Number(a.split('-r').pop()) - Number(b.split('-r').pop()));
if (!runs.length) { console.error(`no runs found for prefix ${args.prefix}`); process.exit(2); }

function lines(file) {
  return fs.existsSync(file) ? fs.readFileSync(file, 'utf8').trim().split('\n').slice(1).filter(Boolean) : null;
}

const report = [];
for (const run of runs) {
  const dir = path.join(RESULTS, run);
  const cells = fs.readdirSync(dir).filter((d) => /^C\d-(write|read)-\d+$/.test(d)).sort();
  const rows = cells.map((cell) => {
    const procs = lines(path.join(dir, cell, 'procs.tsv'));
    const seconds = (lines(path.join(dir, cell, 'host-cpu.csv')) || []).length;
    if (!procs || !seconds) return { cell, missing: true, valid: false };
    let total = 0;
    const byName = {};
    for (const line of procs) {
      const [, , comm, pct, kind] = line.split('\t');
      if (kind !== 'foreign') continue;
      total += Number(pct);
      byName[comm] = (byName[comm] || 0) + Number(pct);
    }
    const foreign = total / seconds;
    const top = Object.entries(byName).sort((a, b) => b[1] - a[1]).slice(0, 3)
      .map(([name, sum]) => `${name} ${(sum / seconds).toFixed(1)}`);
    return { cell, seconds, foreignCpuPct: Number(foreign.toFixed(1)), top, valid: foreign <= LIMIT };
  });
  report.push({ run, valid: rows.length > 0 && rows.every((r) => r.valid), cells: rows });
}

const md = [`# Validity of ${args.prefix}`, '',
  `Foreign CPU: mean CPU of processes outside the system under test, the gateway, Docker, the measurement tools and the kernel, in % of one core. A cell is valid at ${LIMIT}% or less; a repetition is valid only if every cell is valid.`, ''];
for (const r of report) {
  md.push(`## ${r.run}: ${r.valid ? 'valid' : 'INVALID'}`, '', '| cell | seconds | foreign CPU | top foreign processes | valid |', '|---|---|---|---|---|');
  for (const c of r.cells) {
    md.push(c.missing ? `| ${c.cell} |  |  | procs.tsv missing | no |`
      : `| ${c.cell} | ${c.seconds} | ${c.foreignCpuPct} | ${c.top.join(', ') || 'none'} | ${c.valid ? 'yes' : 'NO'} |`);
  }
  md.push('');
}
md.push(`Valid repetitions: ${report.filter((r) => r.valid).map((r) => r.run).join(', ') || 'none'}`, '');
fs.writeFileSync(path.join(RESULTS, `${args.prefix}-validity.md`), md.join('\n'));
fs.writeFileSync(path.join(RESULTS, `${args.prefix}-validity.json`), `${JSON.stringify({ prefix: args.prefix, limit: LIMIT, runs: report }, null, 1)}\n`);
console.log(md.join('\n'));
