#!/usr/bin/env node
// Section 6.4.2 E1-E3 fault-injection statistics: reads the per-record logs of C2 and C3 for one run and reports, per
// error type and overall, the rejection rate of injected records, the false rejection rate of
// valid records, and the interception rate (injected E1 and E2 records rejected).
//
//   node analyze.js --run-id A-20261113-01
//
// Only a rejection by an REA check counts as a rejection. Records rejected by basic validation or
// lost to timeouts and conflicts are listed separately and never counted as rejected.
const fs = require('fs');
const path = require('path');
const { recordedLabel } = require('./naming');

const args = Object.fromEntries(process.argv.slice(2).join(' ').split('--').filter(Boolean).map((a) => a.trim().split(/\s+/)));
if (!args['run-id']) { console.error('missing --run-id'); process.exit(2); }
const dir = path.join(__dirname, 'results', args['run-id']);
// Formal runs recorded under the earlier labels are read from their original file names (naming.js).
const read = (config) => fs.readFileSync(path.join(dir, `${recordedLabel(args['run-id'], config)}.jsonl`), 'utf8').trim().split('\n').map((line) => JSON.parse(line));

// Wilson score interval for a proportion, 95%.
function wilson(k, n) {
  if (n === 0) return [0, 0];
  const z = 1.959964, p = k / n, d = 1 + (z * z) / n;
  const centre = (p + (z * z) / (2 * n)) / d, half = (z * Math.sqrt((p * (1 - p)) / n + (z * z) / (4 * n * n))) / d;
  return [Math.max(0, centre - half), Math.min(1, centre + half)];
}
const pct = (x) => `${(100 * x).toFixed(1)}%`;
function rate(rows) {
  const n = rows.length, rejected = rows.filter((r) => r.outcome === 'rea_rejected').length;
  const [lo, hi] = wilson(rejected, n);
  return {
    n, accepted: rows.filter((r) => r.outcome === 'accepted').length, reaRejected: rejected,
    basicRejected: rows.filter((r) => r.outcome === 'basic_rejected').length, failed: rows.filter((r) => r.outcome === 'failed').length,
    rate: n ? rejected / n : 0, ci95: [lo, hi],
  };
}

const result = { runId: args['run-id'], configs: {} };
for (const config of ['C2', 'C3']) {
  const rows = read(config);
  const injected = (type) => rows.filter((r) => r.label === 'invalid' && (!type || r.errorType === type));
  const groups = { E1: rate(injected('E1')), E2: rate(injected('E2')), E3: rate(injected('E3')), allInjected: rate(injected()), E1andE2: rate(rows.filter((r) => r.errorType === 'E1' || r.errorType === 'E2')), valid: rate(rows.filter((r) => r.label === 'valid')) };
  const rejectedInjected = injected().filter((r) => r.outcome === 'rea_rejected');
  const sequences = {};
  rows.forEach((r) => { (sequences[r.sequence] = sequences[r.sequence] || []).push(r); });
  const validSeqs = Object.values(sequences).filter((s) => s[0].sequenceType === 'VALID');
  result.configs[config] = {
    records: rows.length,
    groups,
    codeMatches: rejectedInjected.filter((r) => r.code === r.expectedCode).length,
    codeMismatches: rejectedInjected.filter((r) => r.code !== r.expectedCode).map((r) => ({ sequence: r.sequence, index: r.index, expected: r.expectedCode, got: r.code })),
    validSequencesFullyAccepted: validSeqs.filter((s) => s.every((r) => r.outcome === 'accepted')).length,
    validSequences: validSeqs.length,
    notClassified: rows.filter((r) => r.outcome === 'failed' || r.outcome === 'basic_rejected').map((r) => ({ sequence: r.sequence, index: r.index, label: r.label, httpStatus: r.httpStatus, code: r.code, message: r.message })),
    latencyMsMean: Math.round(rows.reduce((a, r) => a + r.latencyMs, 0) / rows.length),
  };
}

const lines = [];
const cell = (g) => `${g.reaRejected}/${g.n} (${pct(g.rate)}; 95% CI ${pct(g.ci95[0])}–${pct(g.ci95[1])})`;
lines.push(`# Section 6.4.2 E1-E3 fault-injection results: run ${args['run-id']}`, '');
lines.push('Rejection means rejection by an REA check. Intervals are Wilson 95% confidence intervals.', '');
lines.push('| Records | C2 (REA checks off) | C3 (REA checks on) |', '|---|---|---|');
const row = (label, key) => lines.push(`| ${label} | ${cell(result.configs.C2.groups[key])} | ${cell(result.configs.C3.groups[key])} |`);
row('E1 injected: rejected', 'E1');
row('E2 injected: rejected', 'E2');
row('E3 injected: rejected', 'E3');
row('All injected: rejection rate', 'allInjected');
row('E1 + E2 injected: interception rate', 'E1andE2');
row('Valid records: false rejection rate', 'valid');
lines.push('');
lines.push('| Check | C2 | C3 |', '|---|---|---|');
const both = (label, f) => lines.push(`| ${label} | ${f(result.configs.C2)} | ${f(result.configs.C3)} |`);
both('Records submitted', (c) => c.records);
both('Valid sequences accepted in full', (c) => `${c.validSequencesFullyAccepted}/${c.validSequences}`);
both('Rejections whose error code matches the expected check', (c) => `${c.codeMatches}/${c.groups.allInjected.reaRejected}`);
both('Records rejected by basic validation', (c) => c.groups.allInjected.basicRejected + c.groups.valid.basicRejected);
both('Records failed for other reasons (timeout, conflict)', (c) => c.groups.allInjected.failed + c.groups.valid.failed);
both('Mean response time per record (ms)', (c) => c.latencyMsMean);
lines.push('');
fs.writeFileSync(path.join(dir, 'summary.md'), lines.join('\n'));
fs.writeFileSync(path.join(dir, 'summary.json'), `${JSON.stringify(result, null, 2)}\n`);
console.log(lines.join('\n'));
for (const config of ['C2', 'C3']) {
  const odd = result.configs[config].notClassified;
  if (odd.length) console.log(`${config}: ${odd.length} record(s) not classified as accepted or REA-rejected, first: ${JSON.stringify(odd[0])}`);
}
