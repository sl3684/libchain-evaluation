"""Independent specification of the reduced prototype (oracle for Section 6.4.2).

Transcribed from the state and role table registered in the experiment record (Section 5.3),
NOT derived from the chaincode source. Given the records submitted for each battery, in order, it
predicts the outcome of every record under C1 (REA checks off) and C2 (REA checks on):
ACCEPT, one of the REA codes, or one of the basic-validation codes.

Rules, in the order the specification applies them:
  1. Basic validation (both configurations)
     - registration of a battery that already exists           -> DUPLICATE
     - any other event on a battery that does not exist         -> NOT_FOUND
     - a record ID already used on that battery                 -> DUPLICATE
  2. REA checks (C2 only), first violation wins
     - pathway: battery RECYCLED (any event); second assessment;
                recycling claim on a battery assessed for second life -> REA_PATHWAY
     - state:   event's required prior state not met             -> REA_STATE
     - role:    submitter's role is not the one the event allows  -> REA_ROLE
  3. An accepted record moves the battery to the event's resulting state. A rejected record changes
     nothing. Without REA checks every accepted event applies its transition.
"""

REGISTERED = 'REGISTERED'
IN_SERVICE = 'IN_SERVICE'
ASSESSED_RECYCLING = 'ASSESSED_FOR_RECYCLING'
ASSESSED_SECOND_LIFE = 'ASSESSED_FOR_SECOND_LIFE'
RECYCLED = 'RECYCLED'
ASSESSED = (ASSESSED_RECYCLING, ASSESSED_SECOND_LIFE)

# event: (role allowed to submit it, required prior state or None for registration)
TABLE = {
    'REGISTRATION': ('battery-manufacturer', None),
    'VEHICLE_BINDING': ('ev-manufacturer', REGISTERED),
    'MAINTENANCE': ('maintainer', IN_SERVICE),
    'EOL_ASSESSMENT': ('recycler', IN_SERVICE),
    'RECYCLING_CLAIM': ('recycler', ASSESSED_RECYCLING),
}
ROLES = sorted({role for role, _ in TABLE.values()})
EVENTS = list(TABLE)


def resulting_state(event, current, outcome):
    if event == 'REGISTRATION':
        return REGISTERED
    if event == 'VEHICLE_BINDING':
        return IN_SERVICE
    if event == 'EOL_ASSESSMENT':
        return ASSESSED_SECOND_LIFE if outcome == 'SECOND_LIFE' else ASSESSED_RECYCLING
    if event == 'RECYCLING_CLAIM':
        return RECYCLED
    return current  # maintenance


def rea_violation(event, state, role):
    """The REA code for this record, or None. state is None when the battery does not exist."""
    if state is not None:
        if state == RECYCLED:
            return 'REA_PATHWAY'
        if event == 'EOL_ASSESSMENT' and state in ASSESSED:
            return 'REA_PATHWAY'
        if event == 'RECYCLING_CLAIM' and state == ASSESSED_SECOND_LIFE:
            return 'REA_PATHWAY'
        required = TABLE[event][1]
        if required is not None and state != required:
            return 'REA_STATE'
    if role != TABLE[event][0]:
        return 'REA_ROLE'
    return None


class Ledger:
    """Per-configuration model of the ledger: battery -> (state, used record IDs)."""

    def __init__(self, rea_enabled):
        self.rea = rea_enabled
        self.batteries = {}

    def submit(self, battery, event, role, record_id, outcome=None):
        entry = self.batteries.get(battery)
        if event == 'REGISTRATION':
            if entry is not None:
                return 'DUPLICATE'
        else:
            if entry is None:
                return 'NOT_FOUND'
            if record_id in entry['records']:
                return 'DUPLICATE'
        state = entry['state'] if entry else None
        if self.rea:
            code = rea_violation(event, state, role)
            if code:
                return code
        if entry is None:
            entry = self.batteries[battery] = {'state': None, 'records': set()}
        entry['records'].add(record_id)
        entry['state'] = resulting_state(event, entry['state'], outcome)
        return 'ACCEPT'


def label(testset):
    """Adds record['expected'] = {'C1': ..., 'C2': ...} to every record of a test set (in place).
    Sequences touch disjoint batteries, so each sequence is evaluated on its own."""
    for sequence in testset['sequences']:
        ledgers = {'C1': Ledger(False), 'C2': Ledger(True)}
        for record in sequence['records']:
            outcome = record['body'].get('outcome')
            record['expected'] = {
                config: ledger.submit(record['battery'], record['event'], record['role'], record['body']['recordId'], outcome)
                for config, ledger in ledgers.items()
            }
    return testset
