---
name: verify-tippani
description: Full verification pass for Tippani — vet, Go tests, frontend tests, frontend build, and a full-feature end-to-end API test (~150 checks) with a mandatory scratch-data flush. Run before declaring any change done.
---

# Verify Tippani

```powershell
$env:PATH = "C:\Program Files\Go\bin;C:\Program Files\nodejs;" + $env:PATH
cd "d:\Code Projects\tippani"
```

The bar for a change: `go vet` clean, `go test ./...` green, `npm test` green if the
frontend moved, and **a test that would have failed before the change**. That last one is
the one that matters.

## 1. Static + Go unit

```powershell
go vet ./...
go test ./...
```

Both must be completely clean. Tests use stdlib `testing` only — no testify — and run
against **real HTTP handlers and a real SQLite database**, with no mocks. Handler tests
start from **`newTestServer(t)` in `internal/httpapi/crud_test.go`**; extend that harness
rather than duplicating it.

Anything concurrent is worth `-count=5`; a race that shows up one run in four is still a
race. `-race` needs `CGO_ENABLED=1` and a C compiler, which this build deliberately does
without — so on this machine it is a thing you read in the CI log rather than run.

**A `-run` filter that matches nothing exits 0 and prints `ok`.** If a test passes
suspiciously fast, check the filter matched something.

## 2. Frontend tests

```powershell
cd web\frontend; npm test          # Vitest, 97 test files across two projects
```

See the `frontend-tests` skill for the two-project layout and the jsdom traps.

## 3. Frontend build

```powershell
cd web\frontend; npm run build     # regenerates web/dist, which go build embeds
```

`web/dist/` is a **committed build artefact**. A frontend change is two things in one
commit — the source and the rebuilt dist — and CI runs `git diff --exit-code -- web/dist`.
If the diff turns out to be pure whitespace, it is line endings: `.gitattributes`
normalises everything to LF and a local `core.eol` / `core.autocrlf` override defeats it.

## 4. Full-feature end-to-end (every documented feature)

```powershell
pwsh -File .claude\skills\verify-tippani\full-e2e.ps1
```

- **Turnkey, no args.** Exit 0 = every check passed; exit 1 = at least one failed, and the
  failures are re-listed at the end. ~150 checks, one labelled PASS/FAIL line each.
- **Self-contained and self-flushing.** Serves on `127.0.0.1:8097` with data dir
  `.claude\tmp\e2e-full` — workbench only, never `./data`. The binary, DB, uploads and logs
  are removed on exit, with a retry because Windows briefly holds the exe handle.
  `-KeepData` keeps them for debugging; `-NoServer -BaseUrl <url>` tests an already-running
  instance whose user table is empty.
- **Network-tolerant.** Metadata lookups that reach Google Books / Open Library / TMDB /
  TheTVDB / Wikidata accept **any documented outcome** — a 200 with candidates *or* the
  documented 5xx (TMDB answers 503 with no key). So it stays green offline and with no API
  keys: it proves the endpoints are wired and well-behaved, not that a third party is up.
- **CSRF**: the script sends a same-origin `Origin` header on every non-GET and asserts
  that a cross-origin `Origin` is rejected with 403.
- If you changed a handler's request/response shape or added a route, **add or adjust the
  matching check** so coverage keeps pace. Import fixtures are in
  `internal/importer/testdata/`.

### Coverage matrix (feature → script section)

| Feature | § |
| :-- | :-- |
| First-run onboarding, session auth, preference enums, CSRF, unauth 401 | 1 |
| Managed tag vocabulary — seed tags, colour + style, CRUD, dedupe 409 | 2 |
| Books & annotations — colours, tags, chapter/location, ♥ favourite, series; dup-ISBN and dup-quote 409; list filters | 3 |
| Stickers — upload, attach with x/y seal position, serve, rename, delete (SET NULL) | 4 |
| Movies & dialogues — timestamp/character/actor, `media_type` movie **and** show, remap-speakers | 5 |
| Bulk import — Markdown (frontmatter and Readest), Bookcision, Hardcover, Goodreads, Kindle notebook, IMDb, `My Clippings.txt`; stage then approve; idempotent re-import | 6 |
| Import staging — held until approved, queue reads + `counts=1` + paging, bulk edit, location formulae, cross-kind retarget, discard, selector 400/404 | 6b |
| Instant search — FTS5 across titles/authors/quotes/dialogue by text, character and actor; prefix/typeahead; scopes; injection-safe | 7 |
| Daily Quiz and Practice — spaced repetition, two directions, stability growth, same-day idempotency, daily-skip guard, practice reset, scores/streak | 8 |
| Metadata & covers — book/movie/people lookups, console, admin keys, chunked cover refetch, People console CRUD | 9 |
| Bulk tag/edit over a selection, merge, duplicate detection | 10 |
| Export — single Markdown, library zip, multi-item set, export→import→approve round-trip | 11 |
| Stats + taxonomy (genres; tag delete detaches its label) | 12 |
| Account avatar upload/serve/delete | 13 |
| Multi-user — isolated libraries, in-app user mgmt, admin guard, self/last-admin delete guards | 14 |
| In-app password change | 15 |
| Real URLs (deep-link SPA fallback), PWA manifest, health | 16 |
| In-app updates — version check, apply confirm + socket guards | 17 |
| Backup & restore, one-shot share image | 17b |
| Maintenance — search reindex + factory reset (admin) | 18 |

**UI-only features are not API-observable** and are covered by the visual harness in step 5,
not this script: masonry/list/table views, group-by headers, cover Lightbox, share sheet,
drawer nav, sticky page bars, full-screen filter/capture sheets, Home stat tiles, FlowQuote
sticker reflow, the pending-import queue's own screen
(`.claude\tmp\visual\verify-staging.js` + `verify-staging-interact.js`), and the mobile passes.

## 5. Visual samples (regenerate before every push)

The owner reviews UI screenshots before a push, so `.claude\ui-samples\` must reflect the
current build. The Puppeteer + Edge harness in `.claude\tmp\visual\` (persistent, not
scratch) seeds a demo library and shoots every tab in paper-light and film-dark.

```powershell
go build -o ".claude\tmp\tippani-e2e.exe" ./cmd/tippani
$env:TIPPANI_DATA = ".claude\tmp\e2e-visual"; $env:TIPPANI_BIND = "127.0.0.1:8097"
$p = Start-Process ".claude\tmp\tippani-e2e.exe" serve -PassThru -NoNewWindow
# wait for /healthz, then:
& "C:\Program Files\nodejs\node.exe" ".claude\tmp\visual\shoot.js"
Stop-Process -Id $p.Id -Force
```

- Output goes to `.claude\ui-samples\*.png` — **replace in place, never delete the folder.**
- The harness shoots **both** a desktop pass (1200×900) and a mobile pass (390×844) —
  every tab plus book/movie detail and the Library filter sheet, saved as `*-mobile-*.png`.
  If you edit `shoot.js`, keep both passes. Mobile shots are a standing owner requirement.
- Eyeball the shots for anything that changed, including the mobile ones (bottom nav, sticky
  page bars, sheet footers, card overflow). The design contract is
  `.claude\handoff\Tippani UI Instructions.md`.
- `shoot.js` must set the `tour:done` preference, or the onboarding tour covers every shot.

## 6. Doc drift

Run the `doc-drift` skill. CI has four gates that fail on stale documentation, and they are
cheaper to satisfy now than after a push.

## 7. Flush (mandatory)

Step 4 flushes its own scratch. This covers the smoke and visual dirs. Stop the server, then
remove **only** the scratch DBs and build artefacts — keep `.claude\ui-samples\` and
`.claude\tmp\visual\`:

```powershell
Remove-Item -Recurse -Force ".claude\tmp\e2e", ".claude\tmp\e2e-visual", ".claude\tmp\e2e-full", `
  ".claude\tmp\e2e-full-scratch", ".claude\tmp\tippani-e2e.exe", ".claude\tmp\tippani-e2e-full.exe", `
  ".claude\tmp\e2e-full.out.log", ".claude\tmp\e2e-full.err.log" -ErrorAction SilentlyContinue
```

Leave zero scratch state behind.
