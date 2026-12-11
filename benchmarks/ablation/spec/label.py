#!/usr/bin/env python3
"""Adds the specification's predicted outcome to every record of an existing test set.
  python3 label.py <input test set> <output test set>"""
import json, sys
from spec import label

testset = json.load(open(sys.argv[1]))
label(testset)
json.dump(testset, open(sys.argv[2], 'w'), indent=1)
print('labelled %d sequences -> %s' % (len(testset['sequences']), sys.argv[2]))
