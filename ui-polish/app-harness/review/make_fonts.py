"""Builds the review gallery's fonts: each of the app's own fonts with the scripts it lacks merged in (Bengali,
Devanagari, Arabic, Hebrew, CJK, simple emoji), because a widget test has no system font fallback and would draw
every such letter as a box. On a phone these come from the system's fallback fonts; here they come from the free
fonts installed on this machine. Run once; writes build/review/fonts/. Temporary tooling for the review gallery."""
import os, sys, tempfile
from fontTools.ttLib import TTFont, TTCollection
from fontTools.ttLib.scaleUpem import scale_upem
from fontTools.varLib import instancer
from fontTools import subset
from fontTools.merge import Merger, Options as MergeOptions

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OUT = os.path.join(ROOT, 'build/review/fonts')
os.makedirs(OUT, exist_ok=True)
TMP = tempfile.mkdtemp()

def text_of(paths):
    s = set()
    for p in paths:
        with open(os.path.join(ROOT, p), encoding='utf-8') as f:
            s |= set(f.read())
    return s

used = text_of(['test/review/review_data.dart', 'assets/l10n/bn.txt', 'assets/l10n/app.bn.txt'])
cjk = {ord(c) for c in used if 0x2E80 <= ord(c) <= 0x9FFF or 0xF900 <= ord(c) <= 0xFAFF or 0x3000 <= ord(c) <= 0x30FF}
blocks = lambda *r: {c for a, b in r for c in range(a, b)}
indic = blocks((0x900, 0xA00), (0x980, 0xA00), (0x200C, 0x200E), (0x25CC, 0x25CD))
rtl = blocks((0x590, 0x600), (0x600, 0x700), (0xFB1D, 0xFB50), (0xFB50, 0xFE00), (0xFE70, 0xFF00), (0x200E, 0x2010))
symbols = blocks((0x1F300, 0x1FAFF), (0x2600, 0x27C0), (0x2190, 0x2200), (0x2200, 0x2300), (0x25A0, 0x2600), (0x300, 0x370), (0x1AB0, 0x1B00), (0x20D0, 0x2100), (0x370, 0x530), (0x1E00, 0x1F00))

def sub(path, codepoints, upem, name, index=None, grow=1.0):
    font = TTCollection(path).fonts[index] if index is not None else TTFont(path)
    opts = subset.Options()
    opts.layout_features = ['*']
    opts.name_IDs = ['*']
    opts.notdef_outline = True
    opts.glyph_names = True
    opts.hinting = False
    s = subset.Subsetter(opts)
    s.populate(unicodes=codepoints)
    s.subset(font)
    for t in ['kern', 'hdmx', 'VDMX', 'LTSH', 'gasp', 'DSIG', 'vhea', 'vmtx', 'BASE', 'JSTF', 'MATH', 'prep', 'fpgm', 'cvt ']:
        if t in font:
            del font[t]
    if font['head'].unitsPerEm != upem or grow != 1.0:
        # [grow] draws the script larger than its own font would, as a phone's own fallback font does
        scale_upem(font, int(upem * grow))
        font['head'].unitsPerEm = upem
    p = os.path.join(TMP, f'{name}-{upem}.ttf')
    font.save(p)
    return p

def fallbacks(upem):
    return [
        sub('/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf', rtl | symbols, upem, 'dejavu'),
        sub('/usr/share/fonts/truetype/freefont/FreeSans.ttf', indic, upem, 'freesans', grow=1.2),
        sub('/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc', cjk, upem, 'wqy', index=0),
    ]

def build(src, out, weights, italic=False):
    base = TTFont(os.path.join(ROOT, src))
    upem = base['head'].unitsPerEm
    fb = fallbacks(upem)
    for w in weights:
        f = TTFont(os.path.join(ROOT, src))
        if 'fvar' in f:
            pins = {a.axisTag: a.defaultValue for a in f['fvar'].axes}
            if 'wght' in pins:
                pins['wght'] = w
            f = instancer.instantiateVariableFont(f, pins)
        for t in ['kern', 'hdmx', 'VDMX', 'LTSH', 'DSIG', 'STAT', 'prep', 'fpgm', 'cvt ', 'gasp', 'MVAR', 'HVAR']:
            if t in f:
                del f[t]
        p = os.path.join(TMP, f'base-{out}-{w}.ttf')
        f.save(p)
        m = Merger(options=MergeOptions(drop_tables=['vmtx', 'vhea', 'MATH', 'BASE', 'JSTF']))
        merged = m.merge([p] + fb)
        merged['OS/2'].usWeightClass = w
        dest = os.path.join(OUT, f'{out}-{w}.ttf')
        merged.save(dest)
        print('wrote', dest, os.path.getsize(dest))

build('assets/fonts/Inter.ttf', 'Inter', [400, 500, 600, 700])
build('assets/fonts/SourceSerif4.ttf', 'SourceSerif4', [400, 600, 700])
build('assets/fonts/share/Newsreader.ttf', 'Newsreader', [400, 600])
build('assets/fonts/share/IBMPlexMono-Medium.ttf', 'IBMPlexMono', [500])
