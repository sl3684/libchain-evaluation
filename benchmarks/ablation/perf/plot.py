#!/usr/bin/env python3
"""Performance figure of manuscript Section 6.4.1: C1, C2 and C3 against send rate.

    python3 plot.py --prefix B-REP3-20261116

Reads results/<prefix>-aggregate.json (written by aggregate.js) and writes
results/<prefix>-figure.svg. Three panels: (a) average write latency and (b) average read
latency, both on a log scale, and (c) successful write throughput. Each point is the mean of
the valid repetitions and the whiskers are the 95% confidence interval. In panels (a) and (b)
the points are offset slightly sideways so that C2 and C3 do not hide each other.

The region beyond the measured write capacity of C2/C3 (their successful write throughput at
the highest send rate) is shaded in panels (a) and (c): there the ledger is overloaded and
latency is dominated by queueing. Standard library only.

Style: matches the Section 6.3.2 figure (bold sans-serif titles and axis labels, dashed
grid, framed legend inside each panel, the same palette), with distinct markers per config.
"""
import argparse
import json
import math
import os
import sys
from xml.sax.saxutils import escape

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'spec'))
from naming import paper_label  # noqa: E402

CONFIGS = [
    # (config, legend label, colour, marker, dashed, x offset in px)
    ('C1', 'C1 Centralized registry', '#FF9F40', 'square', False, -7),
    ('C2', 'C2 Blockchain only', '#4A9DED', 'circle', False, 0),
    ('C3', 'C3 Blockchain + REA', '#9966FF', 'diamond', True, 7),
]
RATES = [10, 100, 500]
W, H = 1500, 520
FONT = "'DejaVu Sans', 'Liberation Sans', Arial, sans-serif"
GRID = '#c8c8c8'
SHADE = '#ececec'


def marker(kind, x, y, colour, r=5.5):
    s = f'fill="{colour}" stroke="white" stroke-width="0.8"'
    if kind == 'circle':
        return f'<circle cx="{x:.1f}" cy="{y:.1f}" r="{r}" {s}/>'
    if kind == 'square':
        return f'<rect x="{x - r:.1f}" y="{y - r:.1f}" width="{2 * r}" height="{2 * r}" {s}/>'
    pts = [(x, y - r * 1.35), (x + r * 1.1, y), (x, y + r * 1.35), (x - r * 1.1, y)]
    return '<polygon points="' + ' '.join(f'{a:.1f},{b:.1f}' for a, b in pts) + f'" {s}/>'


def panel(px, py, pw, ph, label, ylabel, series, ymin, ymax, yticks, log, ytick_fmt=str,
          reference=False, dodge=True, overload=None, legend='ul'):
    """series: list of (config tuple, [(rate, mean, lo, hi), ...]).
    overload: send rate from which to shade the overload region, with its label."""
    out = []
    left, right, top, bottom = 80, 14, 40, 56
    x0, x1 = px + left, px + pw - right
    y0, y1 = py + ph - bottom, py + top

    def sx(v):  # log-scaled send rate, padded on both ends
        a, b = math.log10(6), math.log10(800)
        return x0 + (x1 - x0) * (math.log10(v) - a) / (b - a)

    def sy(v):
        if log:
            v = max(v, ymin)
            return y0 - (y0 - y1) * (math.log10(v) - math.log10(ymin)) / (math.log10(ymax) - math.log10(ymin))
        return y0 - (y0 - y1) * (v - ymin) / (ymax - ymin)

    out.append(f'<text x="{(x0 + x1) / 2:.0f}" y="{py + 26}" text-anchor="middle" font-size="20" font-weight="bold">{escape(label)}</text>')
    if overload:
        xs, text, at = overload  # at: data value at which the label sits, clear of the series
        out.append(f'<rect x="{sx(xs):.1f}" y="{y1}" width="{x1 - sx(xs):.1f}" height="{y0 - y1}" fill="{SHADE}"/>')
        for i, line in enumerate(text):
            out.append(f'<text x="{(sx(xs) + x1) / 2:.1f}" y="{sy(at) + 16 * i:.1f}" text-anchor="middle" font-size="12.5" font-style="italic" fill="#444">{escape(line)}</text>')
    for yt in yticks:
        Y = sy(yt)
        out.append(f'<line x1="{x0}" y1="{Y:.1f}" x2="{x1}" y2="{Y:.1f}" stroke="{GRID}" stroke-width="0.8" stroke-dasharray="4 3"/>')
        out.append(f'<line x1="{x0 - 5}" y1="{Y:.1f}" x2="{x0}" y2="{Y:.1f}" stroke="#000" stroke-width="1"/>')
        out.append(f'<text x="{x0 - 8}" y="{Y + 4.5:.1f}" text-anchor="end" font-size="14">{escape(ytick_fmt(yt))}</text>')
    for xt in RATES:
        X = sx(xt)
        out.append(f'<line x1="{X:.1f}" y1="{y0}" x2="{X:.1f}" y2="{y1}" stroke="{GRID}" stroke-width="0.8" stroke-dasharray="4 3"/>')
        out.append(f'<line x1="{X:.1f}" y1="{y0}" x2="{X:.1f}" y2="{y0 + 5}" stroke="#000" stroke-width="1"/>')
        out.append(f'<text x="{X:.1f}" y="{y0 + 21}" text-anchor="middle" font-size="14">{xt}</text>')
    out.append(f'<rect x="{x0}" y="{y1}" width="{x1 - x0}" height="{y0 - y1}" fill="none" stroke="#000" stroke-width="1.3"/>')
    out.append(f'<text x="{(x0 + x1) / 2:.0f}" y="{y0 + 45}" text-anchor="middle" font-size="16" font-weight="bold">Send Rate (TPS, log scale)</text>')
    cy = (y0 + y1) / 2
    out.append(f'<text x="{px + 22}" y="{cy:.0f}" text-anchor="middle" font-size="16" font-weight="bold" transform="rotate(-90 {px + 22} {cy:.0f})">{escape(ylabel)}</text>')
    if reference:
        pts = ' '.join(f'{sx(r):.1f},{sy(r):.1f}' for r in RATES)
        out.append(f'<polyline points="{pts}" fill="none" stroke="#777" stroke-width="1" stroke-dasharray="2 3"/>')
    for cfg, pts in series:
        _, _, colour, mk, dashed, dx = cfg
        dx = dx if dodge else 0
        path = ' '.join(f'{"M" if i == 0 else "L"}{sx(r) + dx:.1f},{sy(m):.1f}' for i, (r, m, _, _) in enumerate(pts))
        dash = ' stroke-dasharray="7 4"' if dashed else ''
        out.append(f'<path d="{path}" fill="none" stroke="{colour}" stroke-width="1.8"{dash}/>')
        for r, m, lo, hi in pts:
            X = sx(r) + dx
            if sy(lo) - sy(hi) > 1:
                out.append(f'<line x1="{X:.1f}" y1="{sy(lo):.1f}" x2="{X:.1f}" y2="{sy(hi):.1f}" stroke="{colour}" stroke-width="1.2"/>')
                for yy in (sy(lo), sy(hi)):
                    out.append(f'<line x1="{X - 4:.1f}" y1="{yy:.1f}" x2="{X + 4:.1f}" y2="{yy:.1f}" stroke="{colour}" stroke-width="1.2"/>')
        out.extend(marker(mk, sx(r) + dx, sy(m), colour) for r, m, _, _ in pts)
    out.append(legend_box(x0 + 10 if legend == 'ul' else x1 - 10 - LEG_W, y1 + 10))
    return '\n'.join(out), sx, sy


LEG_W, LEG_ROW = 222, 21


def legend_box(x, y):
    """Framed legend with a soft shadow, as in the Section 6.3.2 figure."""
    h = LEG_ROW * len(CONFIGS) + 10
    out = [f'<rect x="{x + 2}" y="{y + 2}" width="{LEG_W}" height="{h}" rx="3" fill="#d9d9d9"/>',
           f'<rect x="{x}" y="{y}" width="{LEG_W}" height="{h}" rx="3" fill="white" stroke="#bdbdbd" stroke-width="0.8"/>']
    for i, cfg in enumerate(CONFIGS):
        yy = y + 15 + i * LEG_ROW
        dash = ' stroke-dasharray="6 3"' if cfg[4] else ''
        out.append(f'<line x1="{x + 9}" y1="{yy}" x2="{x + 37}" y2="{yy}" stroke="{cfg[2]}" stroke-width="1.8"{dash}/>')
        out.append(marker(cfg[3], x + 23, yy, cfg[2], r=4.5))
        out.append(f'<text x="{x + 45}" y="{yy + 4.5}" font-size="12.5" font-weight="bold">{escape(cfg[1])}</text>')
    return '\n'.join(out)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--prefix', required=True)
    args = ap.parse_args()
    results = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'results')
    data = json.load(open(os.path.join(results, f'{args.prefix}-aggregate.json')))
    # Aggregates of formal runs written before the renumbering carry the earlier labels.
    relabel = (lambda c: c) if data.get('labels') == 'manuscript' else (lambda c: paper_label(args.prefix, c))
    cells = {(relabel(c['config']), c['op'], c['rate']): c for c in data['cells']}

    def series(op, metric):
        out = []
        for cfg in CONFIGS:
            pts = []
            for r in RATES:
                v = cells[(cfg[0], op, r)][metric]
                pts.append((r, v['mean'], v['ci95'][0], v['ci95'][1]))
            out.append((cfg, pts))
        return out

    # Write capacity of the ledger: successful write throughput of C2/C3 at the highest rate.
    top = RATES[-1]
    caps = [cells[(c, 'write', top)]['throughput']['mean'] for c in ('C2', 'C3')]
    succ = [cells[(c, 'write', top)]['successRate']['mean'] for c in ('C2', 'C3')]
    capacity = min(caps)
    label = ['C2, C3', 'overloaded', f'({min(succ):.0f}% success)']

    parts = []

    def fmt(v):
        return f'{v:g}'

    pw, ph, oy = 500, 510, 5
    a, sxa, sya = panel(0, oy, pw, ph, '(a) Write Latency', 'Average Latency (ms, log scale)',
                        series('write', 'latencyAvgMs'), 1, 10000, [1, 10, 100, 1000, 10000], True, fmt,
                        overload=(capacity, label, 40))
    c1 = cells[('C1', 'write', 100)]['latencyAvgMs']['mean']
    c2 = cells[('C2', 'write', 100)]['latencyAvgMs']['mean']
    a += (f'\n<text x="{sxa(100) + 10:.1f}" y="{sya(c2) + 22:.1f}" font-size="13" fill="#4A9DED">{c2:.0f} ms</text>'
          f'\n<text x="{sxa(100) + 10:.1f}" y="{sya(c1) + 21:.1f}" font-size="13">{c1:.1f} ms</text>')
    b, _, _ = panel(500, oy, pw, ph, '(b) Read Latency', 'Average Latency (ms, log scale)',
                    series('read', 'latencyAvgMs'), 0.5, 20, [0.5, 1, 2, 5, 10, 20], True, fmt, legend='ur')
    c, sxc, syc = panel(1000, oy, pw, ph, '(c) Write Throughput', 'Successful Writes per Second',
                        series('write', 'throughput'), 0, 550, range(0, 501, 100), False,
                        reference=True, dodge=False, overload=(capacity, label, 150))
    c += (f'\n<text x="{sxc(top):.1f}" y="{syc(min(caps)) + 30:.1f}" text-anchor="middle" font-size="13">'
          f'{min(caps):.0f}–{max(caps):.0f}/s</text>'
          f'\n<text x="{sxc(top) - 12:.1f}" y="{syc(top) + 4:.1f}" text-anchor="end" font-size="13">C1 = target rate</text>')

    svg = (f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" font-family="{FONT}">\n'
           f'<rect width="{W}" height="{H}" fill="white"/>\n' + '\n'.join(parts) + '\n' + '\n'.join([a, b, c]) + '\n</svg>\n')
    out = os.path.join(results, f'{args.prefix}-figure.svg')
    with open(out, 'w') as f:
        f.write(svg)
    print(f'wrote {out}')


if __name__ == '__main__':
    main()
