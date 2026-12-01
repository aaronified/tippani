---
name: doc-drift
description: The documents and generated artefacts that go stale with a Tippani change, and the CI gates that fail when they do. Use before any commit, and whenever CI fails on wiki, glossary, doc-map or changelog drift.
---

# Doc drift

All documentation is the wiki, `docs/wiki/`, flat Title-Case Markdown pages mirrored to the GitHub wiki. **Each fact lives in
exactly one page** and the others link to it, because a summary is a copy that drifts more quietly than it fails.

| Page | The one question it answers |
| :-- | :-- |
| `README.md` | Should I run this, and how? Carries the `## Configuration` env-var table. |
| `Developing.md` | Where does a change go (the file map), and how do I know it worked (the CI table)? |
| `ADR-NNNN-*.md`, `ADR-Index.md` | Why is it built this way, what was rejected, what did I get wrong? |
| `Plan-*.md`, `Plans-Index.md` | How will one specific **unbuilt** feature work? |
| `Roadmap.md` | What is coming next, and what is built? |
| `UI-Glossary.md` | What is this bit of the interface called? **Generated: `make glossary`, never hand-edited.** |
| `Testing.md` | What is a kept test, and how are the suites laid out? |
| `How-this-was-written.md` | How was this written, and what is actually checked? |
| `Troubleshooting.md` | The app logged a `TIP-*` code: what now? |

A sentence explaining a **design choice** is an ADR. `Developing.md` says where and how.

## Expected in the same commit

- **`CHANGELOG.md`**: anything user-visible, symptom first, then the reasoning, then what was rejected. The embedded copy
  `internal/changelog/CHANGELOG.md` is made by `make changelog`; a release that skips it ships the previous version's notes.
- **An ADR** for any decision, new page numbered after the last, added to `ADR-Index.md`. A built plan is folded into an ADR and
  its `Plan-*.md` page deleted; `Plans-Index.md` and `Roadmap.md` are updated with it.
- **`UI-Glossary.md`**: anything the interface is named by (`make glossary`).
- **`Troubleshooting.md`**: one row per new `TIP-*` code. `TestCodesDocumented` enforces it.
- **`Developing.md`'s file map and CI table**: if you added a package, script, workflow or job.
- **The issue tracker**: a roadmap item that ships or is dropped has its issue closed in the same pass, with a comment saying which.

## The gates

`.github/workflows/ci.yml`, jobs `go` / `race` / `frontend` / `docs`:

```powershell
node scriptswiki-check.mjs             # every wiki link resolves; every page is reachable from Home or the sidebar
node scriptsdoc-map-check.mjs          # every path Developing.md names exists; every package/script/workflow is named
cd webrontend; npm run glossary:check # UI-Glossary.md matches the catalogue
git diff --exit-code -- webdist        # the committed SPA matches the source
```

- **`wiki-check`**: links are `Page-Name.md` relative links; a bare name or an `.html` link fails.
- **`doc-map-check`**: add the path to the right table in `Developing.md`, or remove the row for a path that is gone. Describe a
  directory; name a file only when that file is the single place some rule is enforced.
- **`glossary:check`**: run `npm run glossary` and commit the page.
- **`git diff -- web/dist`**: you changed the frontend and did not rebuild (`make frontend`).

## The two shims that drift silently

Neither fails a build when it is wrong — they render something plausible instead, which is
worse. Both are named as hazards in `AI.md`, and both have shipped visible bugs by lagging
the handlers.

- **`web/frontend/src/demo/install.js`** replaces `window.fetch` with a router over
  in-memory fixtures so the Pages demo runs with no backend. It must mirror **real handler
  response shapes**. Its backup response once returned `created_at` where the server returns
  `created`, so the demo's Settings screen rendered "Invalid Date" for as long as that card
  existed. Coverage is partial — it asserts the answers the newest screen reads, not every
  route — so drift risk is reduced, not closed. **Add a fixture whenever you add a shape.**
- **`web/frontend/src/help.jsx`** is the per-screen copy registry behind every `?`.
  `help.test.jsx` asserts every reachable screen has an entry and that a labelled control is
  a named control, reading the *source* for those labels rather than the help file.

## Conventions that apply to the prose itself

- **Every document in this repo speaks in the first person** — "I", not "we", not "the
  maintainer".
- **Every UI label is five words or fewer.** Longer copy goes behind an info dot.
- **Comments explain why, not what.** A patch that only restates its own code reads as a
  different author.
- Commit messages are Conventional Commits; the subject says what changed and the **body
  says why, and why the obvious alternative was not chosen.**
- Use the `markdown-mermaid` skill for any Markdown edit.
