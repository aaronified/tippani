# App screenshot gallery (progress branch, never merged)

The master progress file is `ui-polish/PROGRESS.md` on the same branch name in `aaronified/tippani`.

```bash
mkdir -p test/review && cp ui-polish/review/* test/review/
python3 test/review/make_fonts.py
TIPPANI_REVIEW=1 flutter test test/review/review_gallery_test.dart   # build/review/gallery, manifest.tsv, findings.txt, seen.txt
env -u http_proxy -u HTTP_PROXY TIPPANI_REVIEW=1 flutter test test/review/review_missing_test.dart   # screens that need fakes that answer
```

`review_new.dart` holds the scenarios added for the Settings redesign, the person chooser, attaching a loose quote, the
date wheel and the work details form; the gallery test runs them after the older two lists.

A part of the gallery can be run by itself, and numbered so its pictures do not collide with an earlier run's:

```bash
rm -f build/review/manifest.tsv     # a filtered run appends to it
TIPPANI_REVIEW=1 TIPPANI_REVIEW_ONLY='^which person' TIPPANI_REVIEW_FROM=6000 TIPPANI_REVIEW_OUT=build/review/gallery5 \
  flutter test test/review/review_gallery_test.dart
```

`review_more.dart` holds the screens the second review had not reached (run with `TIPPANI_REVIEW_ONLY='^more:'`): App
colours, the import queue's Edit fields, Locations and Move sheets, a character's sheet over a passage, the cast row
and IMDb dialogs, the server's folder browser and the picture viewer with a local picture. Grimmory's Turn off sheet is
in `review_missing_test.dart`, alone, with `TIPPANI_REVIEW_TURNOFF=1`.

Not reached yet: the staged quote's `_TrimSheet` (the fixture quote on screen has one sentence), and any screen with the
keyboard up (the test binding draws none).
