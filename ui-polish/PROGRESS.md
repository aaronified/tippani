# UI polish: screenshot review of the app and the web

Resume point for this piece of work. Read this file first after a container or token reset, then continue at the first
stage that is not done. This branch (`claude/relaxed-hopper-15k6h7`) is for progress only and is never merged.

## The owner's request (2026-12-22, verbatim)

> You set an opus agent to check server and app both. It will only check on screenshots, no codes. You will provide the
> screenshots. The goal: impeccably polished UI. There will be max 2 agents. One for app and one on server. They will
> have every single screen to verify and check.
>
> Once their results are in, you will verify everything and create issues for them and then start closing them one by
> one via sonnet agents.
>
> You will also keep saving the progress so that it survives a container/token reset.

## Rules for this work

- At most two review agents, both Opus: one for the app (`tippani-app`), one for the web (`tippani`). Screenshots only.
- The main session takes the screenshots, verifies every finding and files the issues.
- Fixes: Sonnet agents, one issue at a time: branch, PR, CI green, squash merge, close the issue, update this file.
- No release unless the owner asks in that turn. Never force-push. Feature work and roadmap items are out of scope.

## Stages

| # | Stage | State |
|---|---|---|
| 1 | Progress file on this branch | done |
| 2 | Screenshots of every app screen | done: 994 pictures, 801 distinct, 201 sheets |
| 3 | Screenshots of every web screen | done: 1645 pictures (`web/shoot.cjs`, variants also `phone-states`, `desk-states`) |
| 4 | Two Opus reviewers | app done: 154 findings in `ui-polish/findings/app.md`; web reviewer starting |
| 5 | Verify findings, file issues | app verified (`findings/app-verdicts.md`: 145 to file); web not started |
| 6 | Close issues one by one (Sonnet) | not started |

## Screenshots

Not committed (large, and regenerable).

- **Web:** `go build -o /tmp/tippani-bin ./cmd/tippani`, `npm ci` in `web/frontend` and `scripts/screenshots`, then
  `node ui-polish/web/shoot.cjs /tmp/tippani-bin <out> [phone|desk|phone-dark|desk-dark|phone-big|phone-bn]`. One process
  per crawled variant (phone, desk, phone-big) runs in parallel; each boots its own offline server.
- Sheets: `python3 -I ui-polish/sheets.py <out> <manifest>:<dir> ...` (web manifests are written by `shoot.cjs`; app
  ones need the file name added as the second column).
- **App:** see `ui-polish/README.md` on `claude/relaxed-hopper-15k6h7` in `aaronified/tippani-app`.
- Fixtures: the journeys' curated library plus hostile rows (web); `test/review/review_data.dart` (app). No real backup.

## Issues

None filed yet.

## Log

- 2026-12-22: started.
- 2026-12-22: app pictures taken (gallery plus a press-every-control pass); app reviewer started.
- 2026-12-22: web pictures complete; app findings verified.
