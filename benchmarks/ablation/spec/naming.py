"""Configuration labels (Python side of naming.js): scripts use the manuscript's labels; the formal runs
listed in legacy-naming.json were recorded under earlier labels and are translated when read."""
import json, os

_LEGACY = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'legacy-naming.json')))
_TO_PAPER = _LEGACY['recordedToManuscript']
_TO_RECORDED = {p: r for r, p in _TO_PAPER.items()}


def is_legacy(run_id):
    return any(run_id == p or run_id.startswith(p + '-') for p in _LEGACY['runs'])


def recorded_label(run_id, config):
    return _TO_RECORDED[config] if is_legacy(run_id) else config


def paper_label(run_id, label):
    return _TO_PAPER.get(label, label) if is_legacy(run_id) else label
