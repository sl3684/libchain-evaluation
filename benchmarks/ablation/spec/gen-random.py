#!/usr/bin/env python3
"""Random lifecycle sequences for checking the chaincode against the independent specification.

  python3 gen-random.py [--seed 20261115] [--sequences 1500] [--out ../testset-random.json]

Unlike the fault-injection set, these sequences are not built around the three error types. Each
step is, with probability --guided, the event the specification would accept next (submitted by its
proper role), and otherwise an event and a role drawn uniformly at random. This yields valid paths,
every REA violation, violations in combination, and basic-validation failures (events on batteries
that were never registered, repeated registrations). Every record is labelled with the outcome the
specification predicts under C1 and C2; the run is then compared with check.py."""
import argparse, json, random, sys, os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from spec import EVENTS, ROLES, TABLE, Ledger, label, IN_SERVICE, REGISTERED, ASSESSED_RECYCLING
from bodies import Bodies, record, finish

p = argparse.ArgumentParser()
p.add_argument('--seed', type=int, default=20261115)
p.add_argument('--sequences', type=int, default=1500)
p.add_argument('--guided', type=float, default=0.6)
p.add_argument('--out', default=os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'testset-random.json'))
a = p.parse_args()
rng = random.Random(a.seed)

NEXT_VALID = {None: ['REGISTRATION'], REGISTERED: ['VEHICLE_BINDING'], IN_SERVICE: ['MAINTENANCE', 'MAINTENANCE', 'EOL_ASSESSMENT'],
              'ASSESSED_FOR_SECOND_LIFE': [], ASSESSED_RECYCLING: ['RECYCLING_CLAIM'], 'RECYCLED': []}

sequences = []
for i in range(a.sequences):
    seq_id = 'RND-%04d' % (i + 1)
    battery = seq_id
    bodies = Bodies(rng)
    guide = Ledger(True)  # tracks the state C2 would be in, to pick guided steps
    records = []
    for index in range(rng.randint(1, 9)):
        state = guide.batteries.get(battery, {}).get('state')
        valid = NEXT_VALID[state]
        if index == 0 and rng.random() < 0.95:
            event = 'REGISTRATION'
            role = TABLE[event][0] if rng.random() < 0.9 else rng.choice(ROLES)
        elif valid and rng.random() < a.guided:
            event = rng.choice(valid)
            role = TABLE[event][0]
        else:
            event = rng.choice(EVENTS)
            role = TABLE[event][0] if rng.random() < 0.5 else rng.choice([r for r in ROLES if r != TABLE[event][0]])
        body = bodies.make(event)
        rec = record(seq_id, index, battery, event, role, body)
        guide.submit(battery, event, role, rec['body']['recordId'], body.get('outcome'))
        records.append(rec)
    sequences.append({'id': seq_id, 'type': 'RANDOM', 'variant': 'random', 'records': records})

testset = finish(label({'seed': a.seed, 'generator': 'gen-random.py', 'guided': a.guided, 'sequences': sequences}))
json.dump(testset, open(a.out, 'w'), indent=1)
print('wrote %s' % os.path.normpath(a.out))
print(json.dumps(testset['summary'], indent=1))
