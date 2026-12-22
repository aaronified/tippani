#!/usr/bin/env python3
"""Packs screenshots into numbered contact sheets for a screenshots-only review, dropping exact repeats.

Usage: python3 -I sheets.py OUT_DIR MANIFEST:PICTURE_DIR [MANIFEST:PICTURE_DIR ...]

A manifest is tab separated. Web: number, file, screen, state, variant. App: number, file, screen, state, variant, size, data.
Phone pictures go four to a sheet at one image pixel per CSS pixel; wide pictures go two to a sheet, one above the
other. Deep scrolls of the same page are left out, the dark and Bengali variants keep one scroll, and a panel
repeated for many people or works is kept twice. INDEX.tsv lists
every picture kept: id, sheet, screen, state, variant, original file.
"""
import hashlib
import os
import re
import sys

from PIL import Image, ImageDraw, ImageFont

out, sources = sys.argv[1], sys.argv[2:]
os.makedirs(out, exist_ok=True)
font = ImageFont.load_default(size=18)

rows = []
for src in sources:
    manifest, folder = src.split(":", 1)
    for line in open(manifest, encoding="utf-8"):
        f = line.rstrip("\n").split("\t")
        if len(f) >= 5:
            rows.append((folder, f))

# A panel opened for one person or work after another is one screen: keep two examples of it.
NAMES = r"(Alba|Anselm|Bertil|Ferran|Lioba|Perrin|Vesna|Ysolde|Quilla|Rhoda|Subhas|Albert|Rabindranath|Somebody)\b[^,]*?"


def family(state):
    s = re.sub(r" scrolled \d+$", "", state)
    tail = state[len(s):]
    s = re.sub(r"\b(Edit note for|Delete word|Open|Select|Hide the quotes of|Look up|View cover of) [^,]+", r"\1 X", s)
    s = re.sub(NAMES + r"(?=( into another|, then|$))", "X", s)
    s = re.sub(r"(pressed|after pressing) [^,]+ \u00b7 [^,]*", r"\1 CARD", s)
    return s + tail


seen, kept, families = {}, [], {}
for folder, f in rows:
    path = os.path.join(folder, f[1])
    if not os.path.exists(path):
        continue
    deep = re.search(r"scrolled (\d+)", f[3])
    if deep and int(deep.group(1)) > (1 if f[4] in ("phone-dark", "desk-dark", "phone-bn") else 3):
        continue
    im = Image.open(path).convert("RGB")
    # the status bar's clock differs between identical screens
    top = 48 if im.height > im.width else 0
    key = hashlib.md5(im.crop((0, top, im.width, im.height)).tobytes()).hexdigest() + str(im.size)
    if key in seen:
        continue
    seen[key] = True
    group = (f[2], family(f[3]), f[4])
    if family(f[3]) != f[3]:
        families[group] = families.get(group, 0) + 1
        if families[group] > 2:
            continue
    kept.append((path, f, im.size))

LABEL = 28
index, sheet_no = [], 0


def save(group, wide=False):
    global sheet_no
    if not group:
        return
    sheet_no += 1
    name = f"sheet-{sheet_no:04d}.png"
    tiles = []
    for ident, path, f, size in group:
        im = Image.open(path).convert("RGB")
        width = min(1280 if wide else 390, im.width)
        if width != im.width:
            im = im.resize((width, round(im.height * width / im.width)), Image.LANCZOS)
        tiles.append((ident, f, im))
        index.append((ident, name, f[2], f[3], f[4], path))
    gap = 12
    if wide:
        w = max(t.width for _, _, t in tiles)
        h = sum(t.height + LABEL for _, _, t in tiles) + gap * (len(tiles) - 1)
    else:
        w = sum(t.width for _, _, t in tiles) + gap * (len(tiles) - 1)
        h = max(t.height for _, _, t in tiles) + LABEL
    sheet = Image.new("RGB", (w, h), (255, 0, 255))
    draw = ImageDraw.Draw(sheet)
    x = y = 0
    for ident, f, im in tiles:
        draw.rectangle([x, y, x + im.width - 1, y + LABEL - 1], fill=(20, 20, 20))
        draw.text((x + 8, y + 4), f"#{ident}  {f[4]}", fill=(255, 255, 255), font=font)
        sheet.paste(im, (x, y + LABEL))
        if wide:
            y += im.height + LABEL + gap
        else:
            x += im.width + gap
    sheet.save(os.path.join(out, name))


groups = {False: [], True: []}
for ident, (path, f, size) in enumerate(kept, 1):
    wide = size[0] > size[1]
    groups[wide].append((ident, path, f, size))
    if len(groups[wide]) == (2 if wide else 4):
        save(groups[wide], wide)
        groups[wide] = []
save(groups[False])
save(groups[True], True)

with open(os.path.join(out, "INDEX.tsv"), "w", encoding="utf-8") as fh:
    fh.write("id\tsheet\tscreen\tstate\tvariant\toriginal\n")
    for r in index:
        fh.write("\t".join(str(x) for x in r) + "\n")
print(f"{len(rows)} pictures, {len(kept)} distinct, {sheet_no} sheets -> {out}")
