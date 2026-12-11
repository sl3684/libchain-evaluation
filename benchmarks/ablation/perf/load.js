// Shared k6 script for the C1 vs C2 performance comparison (manuscript Section 6.4).
// The same file drives both configurations; only BASE_URL (and the matching bearer token) change.
//
// Required environment variables:
//   BASE_URL, TOKEN, OP (write|read), RATE, DURATION, RUN_ID
// Optional:
//   PRE_VUS, MAX_VUS, TIMEOUT, GRACEFUL_STOP, SEED_FILE, SUMMARY_PATH, SEED_COUNT
import http from 'k6/http';
import { Counter, Trend } from 'k6/metrics';
import { SharedArray } from 'k6/data';

const OP = (__ENV.OP || 'read').toLowerCase();
const RATE = Number(__ENV.RATE || 10);
const DURATION = __ENV.DURATION || '60s';
const TIMEOUT = __ENV.TIMEOUT || '30s';
const PRE_VUS = Number(__ENV.PRE_VUS || defaultPreVus(OP, RATE));
const MAX_VUS = Number(__ENV.MAX_VUS || defaultMaxVus(OP, RATE));
const EXPECTED = OP === 'write' ? 201 : 200;

const successCount = new Counter('success_count');
const failureCount = new Counter('failure_count');
const successDuration = new Trend('success_duration', true);
// Metrics must be created in init context; one counter per expected class.
const STATUS_COUNTERS = Object.fromEntries(
  ['0', '200', '201', '400', '401', '404', '409', '500', 'other'].map((k) => [k, new Counter(`status_${k}`)]),
);
const CODE_COUNTERS = Object.fromEntries(
  ['OK', 'INTERNAL', 'DUPLICATE', 'BAD_REQUEST', 'NOT_FOUND', 'UNAUTHENTICATED', 'TIMEOUT', 'NETWORK', 'OTHER'].map((k) => [k, new Counter(`code_${k}`)]),
);

const seedIds = new SharedArray('seed-ids', () => {
  if (__ENV.SEED_FILE) return JSON.parse(open(__ENV.SEED_FILE));
  const n = Number(__ENV.SEED_COUNT || 1000);
  return Array.from({ length: n }, (_, i) => seedId(i + 1));
});

function seedId(n) {
  return `perf-seed-${String(n).padStart(4, '0')}`;
}

function defaultPreVus(op, rate) {
  return op === 'write' ? clamp(rate * 2, 40, 500) : clamp(rate, 20, 300);
}

function defaultMaxVus(op, rate) {
  return op === 'write' ? clamp(rate * 8, 80, 2500) : clamp(rate * 4, 40, 1200);
}

function clamp(n, lo, hi) {
  return Math.max(lo, Math.min(hi, n));
}

export const options = {
  // Report the median and the 99th percentile as well as k6's defaults.
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
  scenarios: {
    load: {
      executor: 'constant-arrival-rate',
      rate: RATE,
      timeUnit: '1s',
      duration: DURATION,
      preAllocatedVUs: PRE_VUS,
      maxVUs: MAX_VUS,
      gracefulStop: __ENV.GRACEFUL_STOP || '30s',
    },
  },
};

export function setup() {
  return {
    baseUrl: (__ENV.BASE_URL || '').replace(/\/$/, ''),
    token: __ENV.TOKEN,
    runId: __ENV.RUN_ID || 'run',
    op: OP,
    rate: RATE,
    expected: EXPECTED,
    preVus: PRE_VUS,
    maxVus: MAX_VUS,
    timeout: TIMEOUT,
    seedCount: seedIds.length,
  };
}

export default function (data) {
  const headers = { Authorization: `Bearer ${data.token}`, 'Content-Type': 'application/json' };
  const params = { headers, timeout: data.timeout, tags: { op: data.op } };
  let res;
  if (data.op === 'write') {
    const batteryId = `${data.runId}-${data.op}-${data.rate}-w-${__VU}-${__ITER}`;
    const body = JSON.stringify({
      batteryId,
      recordId: `r-${__VU}-${__ITER}`,
      chemicalSystem: 'NMC',
      nominalCapacityAh: 60,
    });
    res = http.post(`${data.baseUrl}/api/v1/batteries`, body, params);
  } else {
    const batteryId = seedIds[Math.floor(Math.random() * seedIds.length)];
    res = http.get(`${data.baseUrl}/api/v1/batteries/${batteryId}`, params);
  }
  classify(res, data.expected);
}

function bumpStatus(status) {
  const key = Object.prototype.hasOwnProperty.call(STATUS_COUNTERS, String(status)) ? String(status) : 'other';
  STATUS_COUNTERS[key].add(1);
}

function bumpCode(code) {
  const key = Object.prototype.hasOwnProperty.call(CODE_COUNTERS, code) ? code : 'OTHER';
  CODE_COUNTERS[key].add(1);
}

function classify(res, expected) {
  let code = '';
  if (res.status === 0 || res.error) {
    const err = String(res.error || '');
    code = /timeout/i.test(err) || res.timings.duration >= parseTimeoutMs(TIMEOUT) - 10 ? 'TIMEOUT' : 'NETWORK';
    bumpStatus(0);
    bumpCode(code);
    failureCount.add(1);
    return;
  }
  try {
    const json = res.json();
    if (json && json.code) code = String(json.code);
  } catch (e) {
    code = '';
  }
  bumpStatus(res.status);
  if (res.status === expected) {
    successCount.add(1);
    successDuration.add(res.timings.duration);
    bumpCode('OK');
  } else {
    failureCount.add(1);
    bumpCode(code || 'OTHER');
  }
}

function parseTimeoutMs(value) {
  const m = /^(\d+(?:\.\d+)?)(ms|s)?$/.exec(String(value));
  if (!m) return 30000;
  return Number(m[1]) * (m[2] === 'ms' ? 1 : 1000);
}

function metricCount(data, name) {
  const m = data.metrics[name];
  return m && m.values && typeof m.values.count === 'number' ? m.values.count : 0;
}

function metricValue(data, name, key) {
  const m = data.metrics[name];
  return m && m.values && m.values[key] !== undefined ? m.values[key] : null;
}

function prefixedCounts(data, prefix) {
  const out = {};
  Object.keys(data.metrics).forEach((name) => {
    if (!name.startsWith(prefix)) return;
    const n = metricCount(data, name);
    if (!n) return;
    out[name.slice(prefix.length)] = n;
  });
  return out;
}

export function handleSummary(data) {
  const compact = {
    op: OP,
    rate: RATE,
    duration: DURATION,
    preVus: PRE_VUS,
    maxVus: MAX_VUS,
    timeout: TIMEOUT,
    testRunDurationMs: data.state && data.state.testRunDurationMs,
    iterations: metricCount(data, 'iterations'),
    droppedIterations: metricCount(data, 'dropped_iterations'),
    httpReqs: metricCount(data, 'http_reqs'),
    httpReqRate: metricValue(data, 'http_reqs', 'rate'),
    success: metricCount(data, 'success_count'),
    failure: metricCount(data, 'failure_count'),
    httpReqDuration: data.metrics.http_req_duration ? data.metrics.http_req_duration.values : null,
    successDuration: data.metrics.success_duration ? data.metrics.success_duration.values : null,
    status: prefixedCounts(data, 'status_'),
    codes: prefixedCounts(data, 'code_'),
    vus: metricValue(data, 'vus', 'value') || metricValue(data, 'vus', 'max'),
    vusMax: metricValue(data, 'vus_max', 'value') || metricValue(data, 'vus_max', 'max'),
  };
  const lines = [
    `op=${compact.op} target=${compact.rate}/s duration=${compact.duration}`,
    `issued(iterations)=${compact.iterations} dropped=${compact.droppedIterations} http_reqs=${compact.httpReqs} success=${compact.success} failure=${compact.failure}`,
    `latency_ms avg=${fmt(compact.httpReqDuration, 'avg')} p95=${fmt(compact.httpReqDuration, 'p(95)')} max=${fmt(compact.httpReqDuration, 'max')}`,
    `codes ${JSON.stringify(compact.codes)}`,
  ];
  const files = { stdout: `${lines.join('\n')}\n` };
  if (__ENV.SUMMARY_PATH) {
    files[__ENV.SUMMARY_PATH] = `${JSON.stringify({ compact, metrics: summarizeMetrics(data) }, null, 2)}\n`;
  }
  return files;
}

function summarizeMetrics(data) {
  const keep = {};
  Object.keys(data.metrics).forEach((name) => {
    keep[name] = { type: data.metrics[name].type, values: data.metrics[name].values };
  });
  return keep;
}

function fmt(values, key) {
  if (!values || values[key] === undefined || values[key] === null) return 'n/a';
  return Number(values[key]).toFixed(1);
}
