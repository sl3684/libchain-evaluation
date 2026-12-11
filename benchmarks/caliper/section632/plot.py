#!/usr/bin/env python3
"""Section 6.3.2 figure: latency, throughput, CPU and memory against send rate.

    python3 plot.py --run-id R632-20261115-01

Reads results/<run-id>/summary.json (written by summarize.js) and writes
results/<run-id>/figure.svg. Standard library only (this host has no matplotlib).
The layout and look follow the Section 6.3.2 figure of the original manuscript: four panels, six operations
with the same colours and markers, uploads as solid lines and queries as dashed lines, bold
sans-serif titles and axis labels, dashed grid, and a framed legend inside each panel. Unlike
the original, latency is on a log scale because the values span four decades.
"""
import argparse
import json
import math
import os
from xml.sax.saxutils import escape

OPS = [
    # (source, kind, legend label, colour, marker, dashed)
    # Colours and markers as in the original Section 6.3.2 figure; uploads solid, queries dashed.
    ('Human operator', 'upload', 'HumanAgentUploading', '#4A9DED', 'circle', False),
    ('Assessment service', 'upload', 'AIAgentUploading', '#9966FF', 'square', False),
    ('IoT device', 'upload', 'IoTDeviceUploading', '#FF9F40', 'triangle', False),
    ('Human operator', 'query', 'HumanAgentQuerying', '#4BC0C0', 'diamond', True),
    ('Assessment service', 'query', 'AIAgentQuerying', '#FF6384', 'triangle-down', True),
    ('IoT device', 'query', 'IoTDeviceQuerying', '#FFD700', 'hexagon', True),
]

# Caliper reports latency in seconds with two decimals; 0.00 means below 0.01 s.
LAT_RESOLUTION = 0.01
LAT_FLOOR = 0.005  # where values reported as 0.00 are drawn

W, H = 1500, 830
FONT = "'DejaVu Sans', 'Liberation Sans', Arial, sans-serif"
GRID = '#c8c8c8'


def marker(kind, x, y, colour, r=5.5):
    s = f'fill="{colour}" stroke="white" stroke-width="0.8"'
    if kind == 'circle':
        return f'<circle cx="{x:.1f}" cy="{y:.1f}" r="{r}" {s}/>'
    if kind == 'square':
        return f'<rect x="{x - r:.1f}" y="{y - r:.1f}" width="{2 * r}" height="{2 * r}" {s}/>'
    if kind == 'triangle':
        pts = [(x, y - r * 1.2), (x - r * 1.1, y + r * 0.8), (x + r * 1.1, y + r * 0.8)]
    elif kind == 'triangle-down':
        pts = [(x, y + r * 1.2), (x - r * 1.1, y - r * 0.8), (x + r * 1.1, y - r * 0.8)]
    elif kind == 'diamond':
        pts = [(x, y - r * 1.3), (x + r, y), (x, y + r * 1.3), (x - r, y)]
    else:  # hexagon
        pts = [(x + r * 1.15 * math.cos(math.pi / 3 * i), y + r * 1.15 * math.sin(math.pi / 3 * i)) for i in range(6)]
    return '<polygon points="' + ' '.join(f'{a:.1f},{b:.1f}' for a, b in pts) + f'" {s}/>'


def panel(px, py, pw, ph, title, ylabel, series, ymin, ymax, yticks, log=False, ytick_fmt=str, extra='',
          legend='ul'):
    """series: list of (op tuple, [(x, y), ...]); legend: 'ul' or 'ur' corner inside the plot."""
    out = []
    left, right, top, bottom = 80, 18, 40, 52
    x0, x1 = px + left, px + pw - right
    y0, y1 = py + ph - bottom, py + top

    def sx(v):
        return x0 + (x1 - x0) * v / 520.0

    def sy(v):
        if log:
            return y0 - (y0 - y1) * (math.log10(v) - math.log10(ymin)) / (math.log10(ymax) - math.log10(ymin))
        return y0 - (y0 - y1) * (v - ymin) / (ymax - ymin)

    out.append(f'<text x="{(x0 + x1) / 2:.0f}" y="{py + 26}" text-anchor="middle" font-size="20" font-weight="bold">{escape(title)}</text>')
    out.append(f'<rect x="{x0}" y="{y1}" width="{x1 - x0}" height="{y0 - y1}" fill="white" stroke="none"/>')
    out.append(extra.format(x0=x0, x1=x1, yres=sy(LAT_RESOLUTION) if log else 0, y0=y0))
    for xt in range(0, 501, 100):
        X = sx(xt)
        out.append(f'<line x1="{X:.1f}" y1="{y0}" x2="{X:.1f}" y2="{y1}" stroke="{GRID}" stroke-width="0.8" stroke-dasharray="4 3"/>')
        out.append(f'<line x1="{X:.1f}" y1="{y0}" x2="{X:.1f}" y2="{y0 + 5}" stroke="#000" stroke-width="1"/>')
        out.append(f'<text x="{X:.1f}" y="{y0 + 21}" text-anchor="middle" font-size="14">{xt}</text>')
    for yt in yticks:
        Y = sy(yt)
        out.append(f'<line x1="{x0}" y1="{Y:.1f}" x2="{x1}" y2="{Y:.1f}" stroke="{GRID}" stroke-width="0.8" stroke-dasharray="4 3"/>')
        out.append(f'<line x1="{x0 - 5}" y1="{Y:.1f}" x2="{x0}" y2="{Y:.1f}" stroke="#000" stroke-width="1"/>')
        out.append(f'<text x="{x0 - 8}" y="{Y + 5:.1f}" text-anchor="end" font-size="14">{escape(ytick_fmt(yt))}</text>')
    out.append(f'<rect x="{x0}" y="{y1}" width="{x1 - x0}" height="{y0 - y1}" fill="none" stroke="#000" stroke-width="1.3"/>')
    out.append(f'<text x="{(x0 + x1) / 2:.0f}" y="{y0 + 44}" text-anchor="middle" font-size="16" font-weight="bold">Send Rate (TPS)</text>')
    cy = (y0 + y1) / 2
    out.append(f'<text x="{px + 20}" y="{cy:.0f}" text-anchor="middle" font-size="16" font-weight="bold" transform="rotate(-90 {px + 20} {cy:.0f})">{escape(ylabel)}</text>')
    for op, pts in series:
        _, _, _, colour, mk, dashed = op
        path = ' '.join(f'{"M" if i == 0 else "L"}{sx(x):.1f},{sy(y):.1f}' for i, (x, y) in enumerate(pts))
        dash = ' stroke-dasharray="7 4"' if dashed else ''
        out.append(f'<path d="{path}" fill="none" stroke="{colour}" stroke-width="1.8"{dash}/>')
        out.extend(marker(mk, sx(x), sy(y), colour) for x, y in pts)
    out.append(legend_box(x0 + 10 if legend == 'ul' else x1 - 10 - LEG_W, y1 + 10))
    return '\n'.join(out)


LEG_COL, LEG_ROW = 205, 21
LEG_W = 2 * LEG_COL


def legend_box(x, y):
    """Framed two-column legend (uploads left, queries right) with a soft shadow, as
    matplotlib draws it in the original figure."""
    h = LEG_ROW * 3 + 10
    out = [f'<rect x="{x + 2}" y="{y + 2}" width="{LEG_W}" height="{h}" rx="3" fill="#d9d9d9"/>',
           f'<rect x="{x}" y="{y}" width="{LEG_W}" height="{h}" rx="3" fill="white" stroke="#bdbdbd" stroke-width="0.8"/>']
    for i, op in enumerate(OPS):
        cx = x + (i // 3) * LEG_COL
        yy = y + 15 + (i % 3) * LEG_ROW
        dash = ' stroke-dasharray="6 3"' if op[5] else ''
        out.append(f'<line x1="{cx + 9}" y1="{yy}" x2="{cx + 37}" y2="{yy}" stroke="{op[3]}" stroke-width="1.8"{dash}/>')
        out.append(marker(op[4], cx + 23, yy, op[3], r=4.5))
        out.append(f'<text x="{cx + 45}" y="{yy + 4.5}" font-size="12.5" font-weight="bold">{op[2]}</text>')
    return '\n'.join(out)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--run-id', required=True)
    args = ap.parse_args()
    run_dir = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'results', args.run_id)
    rows = json.load(open(os.path.join(run_dir, 'summary.json')))

    def series(fn):
        out = []
        for op in OPS:
            pts = sorted((r['targetTps'], fn(r)) for r in rows if r['source'] == op[0] and r['kind'] == op[1])
            out.append((op, pts))
        return out

    lat = series(lambda r: max(r['avgLat'], LAT_FLOOR))
    # Successful throughput: Caliper's throughput counts failed transactions too.
    thr = series(lambda r: r['throughput'] * r['succ'] / (r['succ'] + r['fail']))
    cpu = series(lambda r: r['fabricCpuPct'])
    mem = series(lambda r: r['fabricMemPeakMb'])

    pw, ph = 735, 375

    def fmt_lat(v):
        return '<0.01' if v == LAT_FLOOR else f'{v:g}'

    parts = []
    oy = 5
    # (a) latency, log scale
    a = panel(0, oy, pw, ph, '(a) Latency', 'Latency (s, log scale)', lat, 0.003, 1000,
              [LAT_FLOOR, 0.01, 0.1, 1, 10, 100, 1000], log=True, ytick_fmt=fmt_lat, extra='')
    # Shade the band below the 0.01 s resolution; values reported as 0.00 s sit on its floor.
    left, right, bottom = 80, 18, 52
    x0, x1, y0 = left, pw - right, oy + ph - bottom
    y1 = oy + 40
    yres = y0 - (y0 - y1) * (math.log10(LAT_RESOLUTION) - math.log10(0.003)) / (math.log10(1000) - math.log10(0.003))
    shade = (f'<rect x="{x0 + 1}" y="{yres:.1f}" width="{x1 - x0 - 2}" height="{y0 - yres - 1:.1f}" fill="#ececec"/>')
    a = a.replace('fill="white" stroke="none"/>', 'fill="white" stroke="none"/>' + shade, 1)
    b = panel(765, oy, pw, ph, '(b) Throughput', 'Successful Throughput (TPS)', thr, 0, 520, range(0, 501, 100))
    c = panel(0, oy + ph + 30, pw, ph, '(c) CPU Usage', 'Fabric CPU (% of one core)', cpu, 0, 600, range(0, 601, 100))
    d = panel(765, oy + ph + 30, pw, ph, '(d) Memory Usage', 'Fabric Memory Peak (MB)', mem, 0, 2250, range(0, 2251, 250))

    svg = (f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" font-family="{FONT}">\n'
           f'<rect width="{W}" height="{H}" fill="white"/>\n' + '\n'.join(parts) + '\n' + '\n'.join([a, b, c, d]) + '\n</svg>\n')
    out = os.path.join(run_dir, 'figure.svg')
    with open(out, 'w') as f:
        f.write(svg)
    print(f'wrote {out}')


if __name__ == '__main__':
    main()
