#!/usr/bin/env python3
"""Per-process CPU sampler for the performance cells (outside-load check).

    procs.py <out-dir> <gateway-pid>

Once per second, reads /proc/<pid>/stat for every process and writes one line per process that
used at least 0.5% of one core in that second to <out-dir>/procs.tsv:

    epoch  pid  comm  cpu_pct_of_one_core  kind

kind classifies the process so that validity.js can measure load that does not belong to the test:
    container  inside a Docker container (system under test, k6)
    gateway    the REST gateway process (and its threads)
    infra      Docker daemon, containerd, shims, docker-proxy, runc
    tool       the measurement tools themselves (mpstat, pidstat, docker stats, this sampler, collect.sh)
    kernel     kernel threads
    foreign    everything else, for example desktop applications or file indexers
Runs until killed.
"""
import os
import sys
import time

out_dir, gw_pid = sys.argv[1], int(sys.argv[2])
CLK = os.sysconf('SC_CLK_TCK')
SELF = os.getpid()
INFRA = ('dockerd', 'containerd', 'containerd-shim', 'containerd-shim-runc-v2', 'docker-proxy', 'runc')
TOOLS = ('mpstat', 'pidstat', 'docker', 'collect.sh', 'sleep', 'awk', 'date', 'ss', 'cat', 'sed', 'head', 'grep')


def snapshot():
    snap = {}
    for name in os.listdir('/proc'):
        if not name.isdigit():
            continue
        try:
            with open(f'/proc/{name}/stat') as f:
                raw = f.read()
        except OSError:
            continue
        comm = raw[raw.index('(') + 1:raw.rindex(')')]
        rest = raw[raw.rindex(')') + 2:].split()
        # rest[0] = state, rest[1] = ppid, rest[11] = utime, rest[12] = stime
        snap[int(name)] = (comm, int(rest[1]), int(rest[11]) + int(rest[12]))
    return snap


def kind(pid, comm, ppid):
    if pid == SELF:
        return 'tool'
    if pid == gw_pid:
        return 'gateway'
    if pid == 2 or ppid == 2:
        return 'kernel'
    try:
        with open(f'/proc/{pid}/cgroup') as f:
            if 'docker-' in f.read():
                return 'container'
    except OSError:
        pass
    if comm.startswith(INFRA):
        return 'infra'
    if comm in TOOLS or comm.startswith('collect'):
        return 'tool'
    return 'foreign'


prev, prev_t = snapshot(), time.monotonic()
with open(os.path.join(out_dir, 'procs.tsv'), 'w', buffering=1) as fh:
    fh.write('epoch\tpid\tcomm\tcpu_pct\tkind\n')
    while True:
        time.sleep(1)
        cur, t = snapshot(), time.monotonic()
        dt = t - prev_t
        now = time.time()
        for pid, (comm, ppid, ticks) in cur.items():
            if pid not in prev:
                continue
            pct = 100.0 * (ticks - prev[pid][2]) / CLK / dt
            if pct >= 0.5:
                fh.write(f'{now:.1f}\t{pid}\t{comm}\t{pct:.1f}\t{kind(pid, comm, ppid)}\n')
        prev, prev_t = cur, t
