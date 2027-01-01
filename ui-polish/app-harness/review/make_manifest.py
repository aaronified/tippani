#!/usr/bin/env python3
"""Turns the gallery's manifest table into MANIFEST.md: one line per picture, in words a reader would use.

Usage: python3 test/review/make_manifest.py build/review/manifest.tsv OUT.md
"""
import sys


src, out = sys.argv[1], sys.argv[2]
rows = [l.rstrip("\n").split("\t") for l in open(src, encoding="utf-8") if l.strip()]
lines = [
    "# Gallery manifest",
    "",
    f"{len(rows)} pictures. Each line: picture number — screen — state — how the phone was set — what the data on screen is.",
    "Android's status and navigation bars are drawn on every picture; the time and signal are stand-ins.",
    "",
]
for r in rows:
    num, screen, state, variant, size = r[:5]
    data = r[5] if len(r) > 5 else ""
    v = variant
    line = f"- **{num}** — {screen} — {state} — {v}, {size}"
    if data:
        line += f" — {data}"
    lines.append(line)
open(out, "w", encoding="utf-8").write("\n".join(lines) + "\n")
print(f"{len(rows)} lines -> {out}")
