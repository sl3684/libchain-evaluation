#!/usr/bin/env python3
"""Compares a run's per-record log with the specification's prediction for every record.

  python3 check.py --testset <labelled test set> --run-dir <results/RUN_ID> [--configs C2,C3]

The test set must carry record['expected'] (see label.py), keyed by configuration (C2, C3). Formal runs
recorded under the earlier labels (legacy-naming.json) are read from their original file names. Prints, per configuration, a confusion
matrix of predicted versus observed outcome, the agreement rate with a Wilson 95% interval, the
records that disagree, and infrastructure failures (INTERNAL, client errors) separately, since those
are neither agreement nor disagreement. Writes <run-dir>/spec-check.json and spec-check.md."""
import argparse, collections, json, math, os
from naming import recorded_label

p = argparse.ArgumentParser()
p.add_argument('--testset', required=True)
p.add_argument('--run-dir', required=True)
p.add_argument('--configs', default='C2,C3')
a = p.parse_args()

testset = json.load(open(a.testset))
expected = {}
category = {}
for s in testset['sequences']:
    for r in s['records']:
        expected[(s['id'], r['index'])] = r['expected']
        category[(s['id'], r['index'])] = r.get('category') or s.get('type')

INFRA = {'INTERNAL', 'CLIENT_ERROR', None, ''}


def wilson(k, n, z=1.959964):
    if n == 0:
        return (0.0, 0.0)
    ph = k / n
    d = 1 + z * z / n
    c = (ph + z * z / (2 * n)) / d
    h = z * math.sqrt(ph * (1 - ph) / n + z * z / (4 * n * n)) / d
    return (max(0.0, c - h), min(1.0, c + h))


report = {'testset': os.path.basename(a.testset), 'run': os.path.basename(os.path.normpath(a.run_dir)), 'configs': {}}
lines = ['# Specification check: %s on %s' % (report['run'], report['testset']), '']
for config in a.configs.split(','):
    path = os.path.join(a.run_dir, recorded_label(report['run'], config) + '.jsonl')
    if not os.path.exists(path):
        continue
    matrix = collections.Counter()
    by_category = collections.defaultdict(lambda: [0, 0])
    mismatches, infra = [], []
    for line in open(path):
        r = json.loads(line)
        key = (r['sequence'], r['index'])
        want = expected[key][config]
        got = 'ACCEPT' if r['outcome'] == 'accepted' else r['code']
        if got in INFRA:
            infra.append({'sequence': r['sequence'], 'index': r['index'], 'expected': want, 'message': (r.get('message') or '')[:200]})
            continue
        matrix[(want, got)] += 1
        cat = category[key]
        by_category[cat][1] += 1
        if want == got:
            by_category[cat][0] += 1
        else:
            mismatches.append({'sequence': r['sequence'], 'index': r['index'], 'event': r['event'], 'role': r['role'], 'expected': want, 'got': got})
    n = sum(matrix.values())
    agree = sum(v for (w, g), v in matrix.items() if w == g)
    lo, hi = wilson(agree, n)
    labels = sorted({w for w, _ in matrix} | {g for _, g in matrix})
    report['configs'][config] = {'records': n, 'agree': agree, 'ci95': [lo, hi], 'mismatches': mismatches, 'infrastructureFailures': infra,
                                 'matrix': {'%s->%s' % k: v for k, v in matrix.items()},
                                 'byCategory': {k: {'agree': v[0], 'records': v[1]} for k, v in by_category.items()}}
    lines += ['## %s' % config, '',
              'Agreement with the specification: %d/%d (%.2f%%; 95%% CI %.2f%%-%.2f%%). Infrastructure failures excluded: %d.' % (agree, n, 100 * agree / max(n, 1), 100 * lo, 100 * hi, len(infra)), '',
              '| predicted \\ observed | ' + ' | '.join(labels) + ' |', '|---|' + '---|' * len(labels)]
    for w in labels:
        lines.append('| %s | ' % w + ' | '.join(str(matrix.get((w, g), 0)) for g in labels) + ' |')
    lines += ['', '| category | agree / records |', '|---|---|']
    for cat in sorted(by_category):
        lines.append('| %s | %d / %d |' % (cat, by_category[cat][0], by_category[cat][1]))
    if mismatches:
        lines += ['', 'First disagreements:', ''] + ['- %s' % json.dumps(m) for m in mismatches[:10]]
    lines.append('')

json.dump(report, open(os.path.join(a.run_dir, 'spec-check.json'), 'w'), indent=1)
open(os.path.join(a.run_dir, 'spec-check.md'), 'w').write('\n'.join(lines))
print('\n'.join(lines))
