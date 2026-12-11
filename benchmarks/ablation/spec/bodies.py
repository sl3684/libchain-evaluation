"""Record bodies shared by the generators. Every body passes basic field validation, so a rejection
can only come from existence, duplicates or the REA checks."""


class Bodies:
    def __init__(self, rng):
        self.rng = rng
        self.day = 0
        self.km = 0

    def date(self):
        self.day += self.rng.randint(5, 120)
        return '2022-01-01+%dd' % self.day

    def make(self, event, outcome=None):
        r = self.rng
        if event == 'REGISTRATION':
            return {'manufacturerId': 'BM-%d' % r.randint(1, 5), 'chemicalSystem': r.choice(['NMC', 'LFP', 'NCA']),
                    'nominalCapacityAh': r.choice([50, 60, 75, 100]), 'nominalVoltageV': r.choice([350, 400, 800])}
        if event == 'VEHICLE_BINDING':
            return {'vin': 'VIN%09d' % r.randint(0, 999999999), 'evManufacturerId': 'EVM-%d' % r.randint(1, 5)}
        if event == 'MAINTENANCE':
            self.km += r.randint(2000, 30000)
            return {'eventType': r.choice(['inspection', 'repair']), 'odometerKm': self.km, 'stateOfHealthPct': round(r.uniform(70, 99), 1)}
        if event == 'EOL_ASSESSMENT':
            outcome = outcome or r.choice(['RECYCLING', 'RECYCLING', 'SECOND_LIFE'])
            soh = r.uniform(40, 70) if outcome == 'RECYCLING' else r.uniform(72, 85)
            return {'assessorCompanyId': 'RC-%d' % r.randint(1, 4), 'stateOfHealthPct': round(soh, 1), 'outcome': outcome}
        return {'recyclingCompanyId': 'RC-%d' % r.randint(1, 4), 'recyclingActivityType': r.choice(['hydrometallurgy', 'pyrometallurgy'])}


def record(sequence, index, battery, event, role, body, category=None):
    body = dict(body, recordId='%02d-%s' % (index + 1, event.lower()))
    return {'battery': battery, 'event': event, 'role': role, 'body': body, 'index': index, 'category': category,
            'label': None, 'errorType': None, 'expectedCode': None}


def finish(testset):
    """Fills the fields run-testset.js logs from the specification's C2 prediction, and the summary."""
    import collections
    records = [r for s in testset['sequences'] for r in s['records']]
    for r in records:
        r['label'] = 'valid' if r['expected']['C2'] == 'ACCEPT' else 'invalid'
        r['expectedCode'] = None if r['expected']['C2'] == 'ACCEPT' else r['expected']['C2']
        r['category'] = r['category'] or r['expected']['C2']
    testset['summary'] = {
        'sequences': len(testset['sequences']),
        'records': len(records),
        'expectedC1': dict(collections.Counter(r['expected']['C1'] for r in records)),
        'expectedC2': dict(collections.Counter(r['expected']['C2'] for r in records)),
        'categories': dict(collections.Counter(r['category'] for r in records)),
    }
    return testset
