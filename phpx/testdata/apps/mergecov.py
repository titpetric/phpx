#!/usr/bin/env python3
"""Merge phpx statement profiles into one union profile.

Usage: mergecov.py <out.cov> <profile> [profile...]

Each profile line is the go-test block shape phpx writes under --cover:
`path:start.col,end.col stmts count`. A statement block keeps the largest
count any profile gave it, so a suite measured in several processes (one per
chunk or test file) tallies like the one-process union row: a block two runs
both executed is counted once. The merged file is read by stmts.py.
"""
import re
import sys

LINE = re.compile(r"^(.*:\d+\.\d+,\d+\.\d+) (\d+) (\d+)$")


def merge(paths):
    blocks = {}
    order = []
    for path in paths:
        with open(path) as fh:
            for raw in fh:
                m = LINE.match(raw.strip())
                if not m:
                    continue
                key, stmts, count = m.group(1), int(m.group(2)), int(m.group(3))
                if key not in blocks:
                    blocks[key] = [stmts, count]
                    order.append(key)
                elif count > blocks[key][1]:
                    blocks[key][1] = count
    return order, blocks


def main():
    if len(sys.argv) < 3:
        print(__doc__.strip(), file=sys.stderr)
        return 2
    out, paths = sys.argv[1], sys.argv[2:]
    order, blocks = merge(paths)
    with open(out, "w") as fh:
        for key in order:
            stmts, count = blocks[key]
            fh.write(f"{key} {stmts} {count}\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
