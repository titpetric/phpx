#!/usr/bin/env python3
"""Tally a phpx statement profile by tree.

Usage: stmts.py <profile> <app-root> [--missed]

Prints nine numbers: the statements hit and total in app/, in
vendor/laravel/framework/src/ and in all of vendor/, then the app/ files hit,
the app/ files the run loaded and the app/ files on disk. The profile names
each file by the absolute path the binary ran from; the app root is the cwd,
so stripping it makes the prefixes relative.

`--missed` prints the app/ files the run did not reach below the nine numbers,
one `miss <path>` line each, so a coverage row also says which files a suite
leaves out rather than only how many.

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
    disk = set()
    for path, _, names in os.walk(os.path.join(app_root, prefix)):
        for name in names:
            if name.endswith(".php"):
                disk.add(os.path.relpath(os.path.join(path, name), app_root))
    return hit, loaded, disk


def main():
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    app_root = args[1]
    root = app_root.lstrip("/").rstrip("/")
    for raw in open(args[0]):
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
    hit, loaded, disk = files("app/", app_root)
    out += [len(hit), len(loaded), len(disk)]
    print(*out)
    if "--missed" in sys.argv:
        for path in sorted(disk - hit):
            print("miss", path)


if __name__ == "__main__":
    main()
