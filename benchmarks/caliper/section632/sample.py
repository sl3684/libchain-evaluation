#!/usr/bin/env python3
"""Resource sampler for the Section 6.3.2 benchmark.
Writes one line per second and container to <out>/containers.tsv (epoch, name, cpu % of one core,
memory MiB) and one line per second to <out>/host.tsv (epoch, busy % of all cores). Runs until killed."""
import re, subprocess, sys, threading, time

out = sys.argv[1]
UNITS = {'B': 1 / 1048576, 'kB': 1 / 1024, 'KiB': 1 / 1024, 'MB': 1, 'MiB': 1, 'GB': 1024, 'GiB': 1024}


def host():
    def read():
        f = [int(x) for x in open('/proc/stat').readline().split()[1:]]
        return sum(f), f[3] + f[4]
    total, idle = read()
    with open(out + '/host.tsv', 'w', buffering=1) as fh:
        while True:
            time.sleep(1)
            t, i = read()
            if t > total:
                fh.write('%.1f\t%.1f\n' % (time.time(), 100 * (1 - (i - idle) / (t - total))))
            total, idle = t, i


threading.Thread(target=host, daemon=True).start()
proc = subprocess.Popen(['docker', 'stats', '--format', '{{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}'], stdout=subprocess.PIPE, text=True)
with open(out + '/containers.tsv', 'w', buffering=1) as fh:
    for line in proc.stdout:
        line = re.sub(r'\x1b\[[0-9;]*[A-Za-z]', '', line).strip()
        parts = line.split('\t')
        if len(parts) != 3 or not parts[1].endswith('%'):
            continue
        m = re.match(r'([0-9.]+)([A-Za-z]+)', parts[2])
        mem = float(m.group(1)) * UNITS.get(m.group(2), 1) if m else 0
        fh.write('%.1f\t%s\t%s\t%.1f\n' % (time.time(), parts[0], parts[1].rstrip('%'), mem))
