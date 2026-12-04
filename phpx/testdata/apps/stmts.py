#!/usr/bin/env python3
"""Tally a phpx statement profile by tree.

Usage: stmts.py <profile> <app-root>

Prints six numbers: the statements hit and total in app/, in
vendor/laravel/framework/src/ and in all of vendor/. The profile names each
file by the absolute path the binary ran from; the app root is the cwd, so
stripping it makes the prefixes relative.
"""
import re
import sys

seen = {}


def tally(prefix):
    return (
        sum(s for k, (s, c) in seen.items() if k.startswith(prefix)),
        sum(s for k, (s, c) in seen.items() if k.startswith(prefix) and c > 0),
    )


def main():
    root = sys.argv[2].lstrip("/").rstrip("/")
    for raw in open(sys.argv[1]):
        m = re.match(r"^(.*):\d+\.\d+,\d+\.\d+ (\d+) (\d+)$", raw.strip())
        if not m:
            continue
        k = raw.split(" ")[0].lstrip("/")
        if k.startswith(root + "/"):
            k = k[len(root) + 1:]
        seen[k] = (int(m.group(2)), max(int(m.group(3)), seen.get(k, (0, 0))[1]))
    out = []
    for prefix in ("app/", "vendor/laravel/framework/src/", "vendor/"):
        total, hit = tally(prefix)
        out += [hit, total]
    print(*out)


if __name__ == "__main__":
    main()
