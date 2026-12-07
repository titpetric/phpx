#!/usr/bin/env python3
"""Tally a phpx statement profile by tree.

Usage: stmts.py <profile> <app-root>

Prints nine numbers: the statements hit and total in app/, in
vendor/laravel/framework/src/ and in all of vendor/, then the app/ files hit,
the app/ files the run loaded and the app/ files on disk. The profile names
each file by the absolute path the binary ran from; the app root is the cwd,
so stripping it makes the prefixes relative.

A statement block costs one line of the profile, so the statement counts are
the sum over blocks while the file counts are distinct paths: the statement
denominator is the files the run loaded, and the file denominator is the whole
`app/` tree, which makes the second number the breadth the first one hides.
"""
import os
import re
import sys

seen = {}


def tally(prefix):
    return (
        sum(s for k, (s, c) in seen.items() if k.startswith(prefix)),
        sum(s for k, (s, c) in seen.items() if k.startswith(prefix) and c > 0),
    )


def files(prefix, app_root):
    loaded = {k.rsplit(":", 1)[0] for k in seen if k.rsplit(":", 1)[0].startswith(prefix)}
    hit = {
        k.rsplit(":", 1)[0]
        for k, (_, c) in seen.items()
        if k.rsplit(":", 1)[0].startswith(prefix) and c > 0
    }
    total = 0
    for _, _, names in os.walk(os.path.join(app_root, prefix)):
        total += sum(1 for n in names if n.endswith(".php"))
    return len(hit), len(loaded), total


def main():
    app_root = sys.argv[2]
    root = app_root.lstrip("/").rstrip("/")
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
    out += list(files("app/", app_root))
    print(*out)


if __name__ == "__main__":
    main()
