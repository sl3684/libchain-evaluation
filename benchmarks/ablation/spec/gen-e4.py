#!/usr/bin/env python3
"""E4: self-consistent fabricated records, the case the REA checks are not designed to catch.

  python3 gen-e4.py [--seed 20261115] [--per-variant 50] [--out ../testset-e4.json]

Every sequence starts as an ordinary battery in service (registration, binding, 0-3 maintenance
records). A recycler then fabricates an end-of-life assessment with outcome RECYCLING and a recycling
claim for it, although the battery is still running in the vehicle. Order, state and role are all
correct, so the specification predicts that C2 accepts both records.
  E4a  the fabricated pair is the last record of the battery.
  E4b  the vehicle keeps running: the maintainer later submits an honest maintenance record. That
       honest record conflicts with the fabricated pathway and C2 rejects it (REA_PATHWAY), which is
       how the fabrication surfaces on the ledger.
Each record carries a category: 'valid', 'fabricated' or 'honest-after-fabrication'."""
import argparse, json, random, sys, os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from spec import label
from bodies import Bodies, record, finish

p = argparse.ArgumentParser()
p.add_argument('--seed', type=int, default=20261115)
p.add_argument('--per-variant', type=int, default=50)
p.add_argument('--out', default=os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'testset-e4.json'))
a = p.parse_args()
rng = random.Random(a.seed)

sequences = []
for variant in ('E4a', 'E4b'):
    for i in range(a.per_variant):
        seq_id = '%s-%03d' % (variant, i + 1)
        bodies = Bodies(rng)
        steps = [('REGISTRATION', 'battery-manufacturer', 'valid'), ('VEHICLE_BINDING', 'ev-manufacturer', 'valid')]
        steps += [('MAINTENANCE', 'maintainer', 'valid')] * rng.randint(0, 3)
        steps += [('EOL_ASSESSMENT', 'recycler', 'fabricated'), ('RECYCLING_CLAIM', 'recycler', 'fabricated')]
        if variant == 'E4b':
            steps.append(('MAINTENANCE', 'maintainer', 'honest-after-fabrication'))
        records = [record(seq_id, k, seq_id, ev, role, bodies.make(ev, 'RECYCLING'), cat) for k, (ev, role, cat) in enumerate(steps)]
        sequences.append({'id': seq_id, 'type': variant, 'variant': variant, 'records': records})

testset = finish(label({'seed': a.seed, 'generator': 'gen-e4.py', 'sequences': sequences}))
for s in testset['sequences']:
    for r in s['records']:
        r['errorType'] = s['type'] if r['category'] != 'valid' else None
json.dump(testset, open(a.out, 'w'), indent=1)
print('wrote %s' % os.path.normpath(a.out))
print(json.dumps(testset['summary'], indent=1))
