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
| 4 | Two Opus reviewers | app done: 154 findings in `ui-polish/findings/app.md`; web done: 195 findings in `findings/web.md` (434 sheets, built by `sheets.py`) |
| 5 | Verify findings, file issues | done: app (`findings/app-verdicts.md`) and web (`findings/web-verdicts.md`) |
| 6 | Close issues one by one (Sonnet) | one fixer per repo, one issue at a time; running: app #350 and server #159 |
| 7 | App screens the first capture missed, then their review | Catalogue and Quotes board captured (the first shots showed a book sheet: a row chevron was pressed for the header arrow, fixed). Left: Grimmory, Speech models and Audiobookshelf settings past their errors, Find a cover, "Which one is it?", "What the web says" with results, paired About and updates (each needs a fake that succeeds). Then an Opus review when a fixer slot is free |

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

App: 145 findings in 23 issues (2026-12-22). Fix order: high first, then by number.

| Issue | Area | Severity | State |
|---|---|---|---|
| tippani-app#318 | Large text breaks layouts | high | closed (tippani-app#341) |
| tippani-app#319 | The floating button and message bar cover content | high | merged (tippani-app#343), closed |
| tippani-app#320 | Home: headings, banner, empty states | medium | closed (tippani-app#359) |
| tippani-app#321 | Library shelf and filters | high | closed (tippani-app#345) |
| tippani-app#322 | Work sheet | medium | closed (tippani-app#362) |
| tippani-app#323 | Editing on the work sheet and in dialogs | medium | closed (tippani-app#364) |
| tippani-app#324 | Boards, anthologies and tags | medium | closed (tippani-app#367) |
| tippani-app#325 | Quote sheet and reading screens | medium | closed (tippani-app#369) |
| tippani-app#326 | Quote and work forms | medium | closed (tippani-app#371) |
| tippani-app#327 | Share and quote in context | medium | closed (tippani-app#373) |
| tippani-app#328 | Person and character pages | medium | closed (tippani-app#375) |
| tippani-app#329 | Import, checks and pending import | medium | closed (tippani-app#377) |
| tippani-app#330 | Daily quiz and review settings | high | closed (tippani-app#347) |
| tippani-app#331 | Player and mini player | high | closed (tippani-app#351) |
| tippani-app#332 | Downloads and audiobook pages | medium | closed (tippani-app#379) |
| tippani-app#333 | Bookmark tuner and speech check | medium | closed (tippani-app#381) |
| tippani-app#334 | Scan, crop, dictionary and saved words | low | closed (tippani-app#384) |
| tippani-app#335 | Settings hub and settings pages | medium | closed (tippani-app#386) |
| tippani-app#336 | Tags, people, bin, statistics, files and details lists | medium | closed (tippani-app#388) |
| tippani-app#337 | Pairing, offline and old-server states | medium | closed (tippani-app#390) |
| tippani-app#338 | Jobs, backups, folders, metadata sources and logs | medium | closed (tippani-app#392) |
| tippani-app#339 | Tour, cover search, source search and web review | medium | closed (tippani-app#395) |
| tippani-app#340 | Bengali interface has English strings | medium | closed (tippani-app#397) |
| tippani-app#342 | The share picture changes with the phone's text size | medium | closed (tippani-app#399) |
| tippani-app#344 | The message bar covers the mini player, and one with an action stays until swiped | medium | closed (tippani-app#405) |
| tippani-app#346 | Shelf cards and filters at very large text | low | closed (tippani-app#407) |
| tippani-app#348 | "Confirm each answer" does nothing | high | closed (tippani-app#353) |
| tippani-app#349 | Sharing a quote from the app does not count as seeing it | medium | closed (tippani-app#356) |
| tippani-app#350 | Statistics breaks at large text and in Bengali | high | closed (tippani-app#354) |
| tippani-app#352 | Library at 150%: add button covers the controls | medium | closed (tippani-app#409) |
| tippani-app#355 | Selected chip layout check at 200% | low | closed (tippani-app#411) |
| tippani-app#357 | Catalogue, Quotes board and Anthologies | medium | closed (tippani-app#440) |
| tippani-app#358 | Lookup and server settings screens | medium | closed (tippani-app#440) |
| tippani-app#360 | Continue listening cuts a long title | medium | closed (tippani-app#417) |
| tippani-app#361 | A refused offline change is not shown | medium | closed (tippani-app#417) |
| tippani-app#368 | Tag and board leftovers after #324 | low | closed (tippani-app#440) |
| tippani-app#370 | Speaker naming and right-to-left bars after #325 | low | closed (tippani-app#440) |
| tippani-app#372 | Language codes and form errors after #326 | low | closed (tippani-app#440) |
| tippani-app#374 | Large text on the share and context screens | low | closed (tippani-app#421) |
| tippani-app#376 | Wording and insets on person pages after #328 | low | closed (tippani-app#421) |
| tippani-app#378 | Pending import and Stray marks leftovers after #329 | medium | closed (tippani-app#421) |
| tippani-app#380 | Downloads totals, failure reason and wording after #332 | medium | closed (tippani-app#440) |
| tippani-app#382 | A bookmark clip with no words cannot be reached to type them | medium | closed (tippani-app#401) |
| tippani-app#385 | Dictionary sheet leftovers after #334 | medium | closed (tippani-app#440) |
| tippani-app#387 | Settings leftovers after #335 | low | closed (tippani-app#423) |
| tippani-app#389 | Statistics and People wording left over after #336 | low | closed (tippani-app#440) |
| tippani-app#391 | Version on failed download and test-server path bug, left after #337 | low | closed (tippani-app#426) |
| tippani-app#393 | Search calls a game studio a director | low | closed (tippani-app#426) |
| tippani-app#394 | Untranslated words and machine timestamps left after #338 | medium | closed (tippani-app#426) |
| tippani-app#396 | Cut-off names on Downloads and the cover picker left after #339 | low | closed (tippani-app#426) |
| tippani-app#398 | English left in the Bengali app and a BCE decade heading after #340 | low | open: only A-231 (owner's call on flutter_localizations) |
| tippani-app#400 | Shared picture footer cut off, unused card widget, after #342 | medium | closed (tippani-app#428) |
| tippani-app#402 | Synced bookmark cannot be added once the phone has written its words (A-234) | high | closed (tippani-app#404) |
| tippani-app#403 | Bookmark leftovers after #382 (A-235..A-237) | low | closed (tippani-app#428) |
| tippani-app#406 | Messages on the screens #344 did not wrap (A-241, A-242) | low | closed (tippani-app#428) |
| tippani-app#408 | Large text leftovers after #346 (A-243..A-247) | low | closed (tippani-app#430) |
| tippani-app#410 | Sideways phone, Quotes chip, add button over card controls, cut search hint (A-248..A-251) | medium | closed (tippani-app#430) |
| tippani#212 | Bengali anthology wording breaks the quote words of the style guide | low | closed (tippani#232) |
| tippani#215 | Supplier names and key hints left over after #191 (W-264..W-266) | low | closed (tippani#232) |
| tippani#218 | Filter headings in Bengali, Settings filter on a phone, after #195 (W-268, W-269) | low | closed (tippani#234) |
| tippani#220 | Filter sheet Done button in Bengali, board names, stale text after #197 (W-270..W-273) | medium | closed (tippani#234) |
| tippani#222 | Journey that never presses Add, identical checkbox names, stale leftovers (W-274..W-276) | low | closed (tippani#246) |
| tippani#224 | Edge version label, Theme doors wrap, Bengali saved word weight, stale comments (W-277..W-280) | low | closed (tippani#236) |
| tippani#225 | Leftovers after #189: lost lookup failure, English reasons in Bengali, stale script, unused code (W-281..W-284) | low | closed (tippani#246) |
| tippani#226 | Leftovers after #193: capture memory lost on save, Checks count noun, dead code (W-285..W-288) | medium | closed (tippani#234) |
| tippani-app#363 | Overlapping character chips and detail page leftovers | medium | closed (tippani-app#366) |
| tippani-app#365 | Leftovers from the dialogs and editing pass | medium | closed (tippani-app#366) |
| tippani-app#413 | An added bookmark can still say it is in Pending import (A-252) | low | closed (tippani-app#440) |
| tippani-app#414 | Leftovers after #357: anthology clear button, a button's name, Home add button (A-253..A-255) | low | closed (tippani-app#430) |
| tippani-app#416 | Leftovers after #358: field names, English server text, speech page padding (A-256..A-258) | low | closed (tippani-app#430, #444) |
| tippani-app#418 | Leftovers after #360 and #361: silent preference drop, a cut title, anthology refusals (A-259..A-261) | low | closed (tippani-app#432) |
| tippani-app#420 | Tag sheet does not scroll at large text; pending import slide; plain errors (A-262..A-264) | medium | closed (tippani-app#421) |
| tippani-app#422 | Small leftovers after tippani-app#421 (A-265..A-267) | low | closed (tippani-app#432) |
| tippani-app#424 | Statistics must list games and studios before the next server release (A-268) | medium | closed (tippani-app#426) |
| tippani-app#425 | Plural slips: people chips and the series merge message (A-269, A-270) | low | closed (tippani-app#432) |
| tippani-app#427 | Small leftovers after tippani-app#426 (A-271..A-274) | low | closed (owner: leave English) |

Web: 177 findings in 16 issues (2026-12-22), under the owner's umbrella issue tippani#57. Same order.

| Issue | Area | Severity | State |
|---|---|---|---|
| tippani#154 | Source files and metadata headers | high | closed (tippani#170) |
| tippani#155 | Large text breaks layouts | high | merged (tippani#171), closed |
| tippani#156 | Share window, export message and quote text | high | closed (tippani#172) |
| tippani#157 | KOReader sheet and the Server settings page | high | closed (tippani#173) |
| tippani#158 | Work page and Details sheet | high | closed (tippani#174) |
| tippani#159 | Person, character and company pages | medium | closed (tippani#179) |
| tippani#160 | Metadata lists: works, people and characters | medium | closed (tippani#181; W-020 partly) |
| tippani#161 | Re-verify and delete dialogs | medium | closed (tippani#183) |
| tippani#162 | Metadata sources page | medium | closed (tippani#190) |
| tippani#163 | Checks: stray marks and the quote editor | medium | closed (tippani#192) |
| tippani#164 | Search | medium | closed (tippani#194) |
| tippani#165 | Shelves, boards and quote lists | high | closed (tippani#175; W-067, W-172 left) |
| tippani#166 | Anthologies | medium | closed (tippani#196) |
| tippani#167 | Home, help, menus, sheets and buttons | medium | closed (tippani#198) |
| tippani#168 | Settings and Profile | medium | closed (tippani#200) |
| tippani#169 | Sign-in, first run and Bengali | medium | closed (tippani#203) |
| tippani#176 | Unselected chip borders on a paper sheet | low | closed (tippani#205) |
| tippani#177 | Metadata works rows at 175% | medium | closed (tippani#181) |
| tippani#178 | SHOW/FILM/GAME tags in Bengali | low | closed (tippani#207) |
| tippani#180 | Game studios, chooser rows and sheet headers at large type | medium | closed (tippani#209) |
| tippani#182 | Metadata list leftovers | low | closed (tippani#211; W-202 declined by owner) |
| tippani#184 | Delete, merge and re-verify leftovers | medium | closed (tippani#186) |
| tippani#185 | Shared text doubles the page prefix | medium | closed (tippani#188) |
| tippani#187 | Re-verify, help and merge leftovers | medium | closed (tippani#188) |
| tippani#189 | Stale web help and messages | medium | closed (tippani#213) |
| tippani#191 | Picture-search errors and Sources phone layout | low | closed (tippani#214) |
| tippani#193 | Breadcrumb, add-form tick and glossary after #163 | low | closed (tippani#216) |
| tippani#195 | Search and test leftovers after #164 | medium | closed (tippani#217) |
| tippani#197 | Release-blocking glossary entry and anthology leftovers after #166 | low | closed (tippani#219) |
| tippani#199 | Plain closing crosses are red, and the waiting-quotes dialog has two Add controls | low | closed (tippani#221) |
| tippani#201 | Settings leftovers after #168 | medium | closed (tippani#223) |
| tippani#202 | Flaky tests seen in CI | low | closed (tippani#246) |
| tippani#204 | Sign-in and Bengali leftovers after #169 | medium | closed (tippani#229) |
| tippani#206 | Chips and seed leftovers after #176 | medium | closed (tippani#231) |
| tippani#208 | English literals and picker wording left after #178 | medium | closed (tippani#246) |
| tippani#210 | Games in Statistics, filter headings, large-type leftovers after #180 | medium | closed (tippani#232) |
| tippani#228 | Leftovers after #202: effect-synced state, timing limits in Stop tests (W-289, W-290) | low | closed (tippani#246) |
| tippani#230 | Leftovers after #204: small Bengali labels, silent sign-on failures, squeezed search box (W-291..W-295) | medium | closed (tippani#236) |
| tippani#233 | Leftovers after tippani#232 (W-296..W-299) | low | closed (tippani#238) |
| tippani#235 | Small leftovers after tippani#234 (W-300..W-303) | low | open: only the stale CLAUDE.md and skill lines in W-302, the owner's to edit (rest in tippani#238) |
| tippani#237 | Leftovers after tippani#230 (W-304..W-307) | medium | closed (tippani#238) |
| tippani-app#429 | Small leftovers after tippani-app#428 (A-276, A-277; A-275 is a duplicate of A-252) | low | closed (tippani-app#432) |
| tippani#239 | Small leftovers after tippani#238 (W-308..W-311) | low | closed (tippani#240) |
| tippani-app#431 | A finished read's row overflows at large text (A-278) | medium | closed (tippani-app#432) |
| tippani#241 | English lookup messages, bare magnifier button, engine outlives a killed server (W-312..W-314) | low | closed (tippani#242) |
| tippani#243 | A person fetch fails during a sync, and finds little for a speaker (W-315..W-317) | high | closed (tippani#244, tippani-app#443) |
| tippani#245 | Small leftovers after #241 and #243 (W-318..W-322) | low | closed (owner: keep TMDB) |
| tippani-app#433 | Page stays cut in half after the keyboard closes (A-279) | high | closed (tippani-app#437), not tried on a phone |
| tippani-app#434 | The app looks things up itself (A-280) | enhancement | open: owner to choose the scope |
| tippani-app#435 | Playing a line clips its first or last sound (A-281) | high | closed (tippani-app#438), not tried on a phone |
| tippani-app#436 | Small leftovers (A-282..A-285) | low | open: only A-284 (left, not worth its cost) |
| tippani-app#439 | Whole-portion Listen has no room at its ends (A-286) | low | closed (tippani-app#442) |
| tippani-app#441 | Small leftovers after tippani-app#440 (A-287..A-290) | low | open: A-287 needs owner approval (stats_screen_test.dart 186, 212); A-288, A-289 left |
| tippani#247 | Small leftovers after #246 (W-323..W-327) | low | open: W-324, W-327 need owner approval |
| tippani#249 | Small leftovers after #248 (W-328, W-329) | low | closed (tippani#250) |
| tippani#251 | Cast from TheTVDB says no match when there is no key (W-330) | low | closed (tippani#253) |
| tippani#252 | Sync summary prints .; after a full-sentence clause (W-331) | low | closed (tippani#253) |

## Log

- 2026-12-22: started.
- 2026-12-22: app pictures taken (gallery plus a press-every-control pass); app reviewer started.
- 2026-12-22: web pictures complete; app findings verified.
- 2026-12-22: app issues filed; web reviewer started; first fixer started.
- 2026-12-22: web review finished (195); verified; 16 web issues filed.
- 2026-12-22: app #318 merged and closed; #342 filed; app fixer started on #319.
- 2026-12-22: server #154 merged and closed; server fixer started on #155.
- 2026-12-23: both fixers stopped on the weekly usage limit (resets 2026-12-25 00:00 UTC). Unfinished work is pushed as wip commits on claude/ui-319-floating-button (tippani-app) and claude/ui-155-large-text (tippani); resumed 04:39 UTC.
- 2026-12-23: app #319 merged and closed; #344 filed; app fixer started on #321.
- 2026-12-23: server #155 merged and closed; server fixer started on #156.
- 2026-12-23: server #156 merged (tippani#172) and closed; extra sightings noted on #161 and #164; server fixer started on #157.
- 2026-12-23: app #321 is PR tippani-app#345 (branch claude/ui-321-library-shelf): pictures and diff reviewed, sent back for two large-text defects (arranging buttons touch at 150%; count badge digit drops out of its circle). Merge after that, then close #321 and start #330.
- 2026-12-23: app #321 merged (tippani-app#345) and closed; leftovers filed as tippani-app#346 and a comment on #326; app fixer started on #330.
- 2026-12-23: server #157 merged (tippani#173) and closed, W-082 labels left for the owner; server fixer started on #158.
- 2026-12-23: app #330 merged (tippani-app#347) and closed; #348, #349, #350 filed; app fixer started on #331.
- 2026-12-23: server #158 merged (tippani#174) and closed, W-079 partly (heart not moved). Sightings noted on #167. context-rule.test.jsx failed once in CI and passed on re-run (flake, not filed). Server fixer started on #165.
- 2026-12-23: app #331 PR tippani-app#351 (head 964d57bd) sent back: cover ~60dp at 200% on 360x640; landscape right column scaled to half. Fixer resumed (agent a3b615745e1bb826c). Server #165 fixer running (a88b6d77d248a364b). Tell the owner at the end: mini player now wears the tab bar surface instead of the Audiobookshelf-style plum glass (ADR-0130).
- 2026-12-23: tippani#165 closed (tippani#175, 11b05368). W-067 partly (stuck panel stays a card, earlier ruling), W-172 not changed (ADR-0478). Filed tippani#176 (chip borders on paper sheet), #177 (Metadata rows at 175%), #178 (SHOW/FILM/GAME in Bengali).
- 2026-12-23: owner's decision for the mini player (tippani-app#351): "close can be a swipe gesture instead of a button. when stopped / paused, swipe will dismiss the player. when playing, swipe will initiate a jiggle (normal behaviour that you can copy from music player etc) and not dismiss (no toast needed)." Equal side insets too.
- 2026-12-23: tippani-app#331 closed (tippani-app#351, 5a082e38), mini player closes by swipe, no close button. Filed tippani-app#352 (Library at 150%: add button covers arranging buttons, no books visible).
- 2026-12-23: tippani-app#348 closed (tippani-app#353).
- 2026-12-23: 12:50 UTC resume check: both fixers running (app #350, server #159). Board pages re-captured from main (aee9f18) in the scratchpad worktree capture-app; regenerate with TIPPANI_REVIEW_ONLY="^boards (catalogue|quotes|anthologies)".
- 2026-12-23: tippani#159 closed (tippani#179, 199b36e). Filed tippani#180 (W-196 to W-199). Server fixer started on #160.
- 2026-12-23: tippani-app#350 closed (tippani-app#354, 794136c). Statistics leftovers noted on tippani-app#340 and #336; filed tippani-app#355.
- 2026-12-23: tippani-app#349 closed (tippani-app#356, 27cea68). App reviewer started on the boards and missed-screens sets (86 pictures).
- 2026-12-23: app coverage gap closed: 86 pictures reviewed, verified, filed as tippani-app#357 and #358 (notes on #340, #352). Every app screen has now been reviewed. Next app fixer: tippani-app#320.
- 2026-12-23: tippani#160 and #177 closed (tippani#181, e6c2f7e); leftovers filed as tippani#182. Server fixer started on tippani#161.
- 2026-12-23: tippani-app#320 closed (tippani-app#359, 7866414); filed tippani-app#360. App fixer started on tippani-app#322.
- 2026-12-23: owner: "Keep fixing everything". Filed tippani-app#361 (checked in code). tippani#58, #49, #14 stay open: they need the owner's library, have not reproduced, or cannot be fixed.
- 2026-12-23: tippani#161 closed (tippani#183, 58e11b8); leftovers filed as tippani#184. Server fixer started on tippani#184 (a delete with no question).
- 2026-12-23: tippani-app#322 closed (tippani-app#362, f71245e); filed tippani-app#363 and tippani#185. App fixer started on tippani-app#323.
- 2026-12-23: owner asked for a release before more work. Released server v3.23.2 and app app-v0.27.2 (all merged fixes up to tippani#183 and tippani-app#362).
- 2026-12-23: tippani#184 closed (tippani#186, 982db86); filed tippani#187. Server fixer started on tippani#185 and #187.
- 2026-12-23: tippani-app#323 closed (tippani-app#364, ec54d0b); filed tippani-app#365. App fixer started on tippani-app#363 and #365.
- 2026-12-23: tippani#185 and #187 closed (tippani#188, c228dd6); filed tippani#189. Server fixer started on tippani#162.
- 2026-12-23: tippani-app#363 and #365 closed (tippani-app#366). App fixer started on tippani-app#324.
- 2026-12-23: tippani#162 closed (tippani#190, 6c3fda7); filed tippani#191. Server fixer started on tippani#163.
- 2026-12-23: tippani-app#324 closed (tippani-app#367, 8c1fa65); filed tippani-app#368. App fixer started on tippani-app#325.
- 2026-12-23: tippani#163 closed (tippani#192, 8e3748c); filed tippani#193. Server fixer started on tippani#164.
- 2026-12-23: tippani-app#325 closed (tippani-app#369, 53f562d); filed tippani-app#370. App fixer started on tippani-app#326.
- 2026-12-24: tippani-app#326 closed (tippani-app#371, 3090adc); filed tippani-app#372. App fixer started on tippani-app#327.
- 2026-12-24: tippani-app#327 closed (tippani-app#373, e00ec42); filed tippani-app#374. App fixer started on tippani-app#328.
- 2026-12-24: tippani-app#328 closed (tippani-app#375, 0f6f2d0); filed tippani-app#376. App fixer started on tippani-app#329.
- 2026-12-24: tippani#164 closed (tippani#194, 10d93c4); filed tippani#195. Server fixer started on tippani#166.
- 2026-12-24: tippani-app#329 closed (tippani-app#377, ec05c74); filed tippani-app#378. App fixer started on tippani-app#332.
- 2026-12-24: tippani#166 closed (tippani#196, 6e50562); filed tippani#197. Server fixer started on tippani#167 (with tippani#197 T-003).
- 2026-12-24: tippani-app#332 closed (tippani-app#379, ff69bba); filed tippani-app#380. App fixer started on tippani-app#333.
- 2026-12-24: tippani-app#333 closed (tippani-app#381, ff40d80b); filed tippani-app#382. App fixer started on tippani-app#334. tippani#167 fixer still running.
- 2026-12-24: tippani#167 closed (tippani#198, 7267959f), tippani#197 T-003 fixed in it; filed tippani#199. Server fixer started on tippani#168.
- 2026-12-24: tippani-app#334 closed (tippani-app#384, d895e7b9); filed tippani-app#385. App fixer started on tippani-app#335.
- 2026-12-24: tippani#168 closed (tippani#200, adc1ac41); filed tippani#201. Server fixer started on tippani#169.
- 2026-12-24: tippani-app#335 fixed in tippani-app#386 (CI green, diff and pictures checked); merge waits on the owner: it replaces the left_edges_test assertion that the Settings title starts on the cards edge (title now in the shared bar, 28 vs 16). App fixer started on tippani-app#336.
- 2026-12-24: owner approved; tippani-app#386 merged (1c534428), tippani-app#335 closed, filed tippani-app#387. Filed tippani#202 (flaky dom test seen on main). Owner asked for a release.
- 2026-12-24: released server v3.23.3 and app app-v0.27.3 (owner asked). Both runs green, image published, APK attached. tippani#169 PR tippani#203 sent back for picker padding at 320.
- 2026-12-24: tippani#169 closed (tippani#203, 60ee6b79), filed tippani#204; flaky tests added to tippani#202. Server fixer started on tippani#176.
- 2026-12-24: tippani-app#336 closed (tippani-app#388, 52b55870), filed tippani-app#389. App fixer started on tippani-app#337.
- 2026-12-24: tippani#176 closed (tippani#205, eb8daada), filed tippani#206. Server fixer started on tippani#178.
- 2026-12-24: tippani#178 closed (tippani#207, e81029cb), filed tippani#208. Server fixer started on tippani#180.
- 2026-12-24: tippani-app#337 closed (tippani-app#390, 7853d992), filed tippani-app#391. App fixer started on tippani-app#338.
- 2026-12-24: tippani#180 closed (tippani#209, 68d14a0a), filed tippani#210 and tippani-app#393. Server fixer started on tippani#182.
- 2026-12-24: tippani-app#338 closed (tippani-app#392, fd3f01c9), filed tippani-app#394. App fixer started on tippani-app#339.
- 2026-12-24: owner decided W-202 (tippani#182): keep the glyph-only prune button. Not to be changed; close #182 with W-202 as declined.
- 2026-12-24: tippani-app#339 closed (tippani-app#395, fcde567b), filed tippani-app#396. App fixer started on tippani-app#340.
- 2026-12-24: tippani#182 closed (tippani#211, b8ec88a9); W-202 declined by the owner. Server fixer started on tippani#189.
- 2026-12-24: tippani-app#340 closed (tippani-app#397, 7bb62258), filed tippani-app#398 and tippani#212. App fixer started on tippani-app#342.
- 2026-12-24: tippani-app#382 has an outside draft PR (tippani-app#383, jay23606). Skip #382 until the owner says how to handle it; do not merge, comment on or push to that PR.
- 2026-12-24: tippani#14 and tippani#58 closed as not planned on the owner's word.
- 2026-12-24: TODO for the next server fixer (tippani#197): in docs/wiki/Roadmap.md drop the Known bugs lines for #14 and #46 and open question 5 (#58-#60 are all closed); make Known bugs match the open bug issues it already lists.
- 2026-12-24: tippani-app#265 and tippani-app#281 closed as not planned on the owner's word.
- 2026-12-24: owner: "Complete the rest. Then we will start a beautification pass." The pass is not started and its scope is not yet given. #49 and tippani-app#296 stay parked.
- 2026-12-24: owner: "All outside code must be checked meticulously." Approved: fix tippani-app#382 in our own PR built on the commit of tippani-app#383 (09e6259e, author PR-AI, via jay23606); do not merge or comment on #383. Next app fixer after #342.
  Review of 09e6259e (read only, not yet run): 3 files, +16/-4, no workflow, dependency, binary or mode changes, no non-ASCII; its test covers only the getter.
  Gaps to close: (1) `TranscriptionRunner.transcribeOne` writes the heard words over words typed while it ran, which the change makes reachable; (2) `setTranscript` stores an empty string when words are cleared, so `needsText` never transcribes again (A-207); (3) no test of either list opening a wordless row.
  Not a gap: `BookmarkClip._stage` already reads a row with typed words as transcribed.
- 2026-12-24: tippani#189 is in tippani#213 (c1eb7e5c). CI red only on `test/rules/help-budget.test.js:111` (more than 300 help strings; now 293 after removing help for things the web lacks). Asked the owner before changing it. Removals checked against the web code.
- 2026-12-24: tippani#197's high item (T-003) is already ticked; only low items are left, so it is back in order. Server fixer started on tippani#191, which also takes the Roadmap TODO.
- 2026-12-24: tippani-app#342 closed (tippani-app#399, 382a3999), filed tippani-app#400; A-191 in #374 ticked. App fixer started on tippani-app#382, building on the outside commit.
- 2026-12-24: tippani-app#382 closed (tippani-app#401, 2fd58abf, builds on the outside commit of tippani-app#383, which is still open: closing it needs the owner). Filed tippani-app#402 (high, also in app-v0.27.3) and tippani-app#403. App fixer started on tippani-app#402. Next free: W-264, A-238.
- 2026-12-24: tippani#191 closed (tippani#214, e737e98a), Roadmap Known bugs cleaned in it; filed tippani#215. Server fixer started on tippani#193. Next free: W-267, A-238.
- 2026-12-24: tippani-app#402 closed (tippani-app#404, 8a361cc3); added A-238..A-240 to tippani-app#403. App fixer started on tippani-app#344. Next free: W-267, A-241. tippani-app#402 is in app-v0.27.3, so the next app release should carry the fix.
- 2026-12-24: tippani#193 is in tippani#216 (6286b439), verified (diff, pictures). CI red only on journeys (2): `stray-marks-can-be-read-and-answered.journey.mjs:114` `app.chosen('Checks')` now matches the new breadcrumb. Asked the owner to allow `app.chosen('Checks 7')`. File after merge (verify first): capture's last colour/tags/work never stored (AddSurface.jsx:1272-1278), no caller passes openAdd's draft so Duplicate is unreachable (App.jsx:1795-1799), stray-marks count labelled as quotes (cleanup_handlers.go:218, App.jsx:859), stale text (App.jsx:2281, glossary catalogue.js:600, Makefile:28), maybe dead .cleanup-list/.cleanup-kind CSS. Server fixer started on tippani#195.
- 2026-12-24: tippani-app#344 closed (tippani-app#405, 34b89643), filed tippani-app#406. Tell the owner: ADR-0141 makes the page move for a message, reversing one point of ADR-0128. App fixer started on tippani-app#346. Next free: W-267, A-243.
- 2026-12-24: tippani#195 is in tippani#217 (63c73058), verified (diff, pictures); added W-267 (card test race) to tippani#202. Merge when CI is green. Server fixer started on tippani#197. Next free: W-268, A-243.
- 2026-12-24: tippani#195 closed (tippani#217), filed tippani#218. Next free: W-270, A-243.
- 2026-12-25: tippani#197 closed (tippani#219, 4f199061), filed tippani#220. tippani#213 and #216 still wait on the owner. Server fixer started on tippani#199. Next free: W-274, A-243.
- 2026-12-25: tippani-app#346 closed (tippani-app#407, 30fa2b79), filed tippani-app#408. App fixer started on tippani-app#352. Next free: W-274, A-248.
- 2026-12-25: tippani-app#352 closed (tippani-app#409, 6eb41de4), filed tippani-app#410. tippani#199 is in tippani#221, waiting on CI. Tell the owner: on short phones the shelf controls are one sliding row, and header and mini player text stop growing at 1.34x at large text (ADR-0143). Next free: W-274, A-252.
- 2026-12-25: tippani#199 closed (tippani#221, 4d1aac2d), filed tippani#222. App fixer started on tippani-app#355 (and A-249). Server fixer started on tippani#201. Next free: W-277, A-252.
- 2026-12-25: tippani#201 closed (tippani#223, e9505073), filed tippani#224. Server fixer started on tippani#202. Next free: W-281, A-252.
- 2026-12-25: tippani-app#355 closed (tippani-app#411), A-249 fixed with it. Owner approved the two test changes for tippani#213 and tippani#216; pushed, waiting on CI.
- 2026-12-25: tippani#189 closed (tippani#213), filed tippani#225. tippani#216 merged main again (3419e6b8), waiting on CI. App fixer started on tippani-app#357 (with A-250, A-251). Next free: W-285, A-252.
- 2026-12-25: tippani#193 closed (tippani#216, c5d22fb7), filed tippani#226. App release 0.27.4 started (run 59). Next free: W-289, A-252.
- 2026-12-25: app-v0.27.4 released at the user's request (run 59, APK published 04:03Z; fixes up to tippani-app#411, including #402). Filed tippani-app#413. Next free: W-289, A-253.
- 2026-12-25: tippani-app#412 merged (a9441f8b): A-157..A-161, A-250, A-251. tippani-app#357 stays open for A-156 (title cut at two lines on the Catalogue at normal text; ADR-0142 and a test hold it; asked the owner). Filed tippani-app#414. App fixer next on tippani-app#358. Next free: W-289, A-256, ADR-0145.
- 2026-12-25: tippani-app#415 merged (393b1cac): A-162..A-164, A-166..A-170. tippani-app#358 stays open for A-165 (needs a change to a test that presses 'google'; asked the owner with A-156). Filed tippani-app#416. App fixer next on tippani-app#360. Next free: W-289, A-259, ADR-0146.
- 2026-12-25: tippani#227 merged (0893cc15): W-238, W-240, W-241, W-267. tippani#202 stays open for W-239. Filed tippani#228. Server fixer started on tippani#204; app fixer on tippani-app#360 and #361. Next free: W-291, A-259, ADR-0146.
- 2026-12-25: tippani-app#417 merged (4aebd265): A-171, A-172; tippani-app#360 and #361 closed. Filed tippani-app#418. App fixer started on tippani-app#368, #370, #372. Next free: W-291, A-262, ADR-0147. Waiting on the owner: A-156, A-165, W-239 (each needs an existing test changed).
- 2026-12-25: tippani#229 merged (da832c2a): W-242..W-248; tippani#204 closed. Filed tippani#230. Server fixer started on tippani#206 and #208. Next free: W-296, A-262, ADR-0147.
- 2026-12-25: tippani-app#419 merged (cb7ee87b): A-180, A-182..A-184, A-187, A-190. Blocked by existing tests: A-181, A-185, A-186 (bulk sheet), A-188, A-189 (with A-156, A-165, W-239). Filed tippani-app#420. App fixer started on tippani-app#420, #374, #376, #378. Next free: W-296, A-265, ADR-0147.
- 2026-12-25: tippani#231 merged: W-249..W-254; tippani#206 closed. W-255, W-256 blocked by existing tests. Asked the owner to approve test changes for A-156, A-165, A-181, A-185, A-186, A-188, A-189, W-239 (no answer yet).
- 2026-12-25: tippani-app#421 merged (3219658f): tippani-app#420, #374, #376, #378 closed. Filed tippani-app#422. App fixer started on tippani-app#380, #385, #387, #389; server fixer on tippani#210, #212, #215 still running. Next free: W-296, A-268, ADR-0148.
- 2026-12-25: tippani#232 merged (1839da32): tippani#210, #212, #215 closed. Filed tippani#233 and tippani-app#424 (ship the app change before or with the next server release; the server changelog entry about it must be updated then). Server fixer started on tippani#226, #218, #220, #222. Next free: W-300, A-269, ADR-0148.
- 2026-12-25: tippani-app#423 merged (9023f5f2): A-202..A-204, A-208, A-210, A-212..A-215; tippani-app#387 closed. Blocked by existing tests: A-205, A-211, A-217, A-270. Filed tippani-app#425. App fixer started on tippani-app#424, #391, #393, #394, #396. Next free: W-300, A-271, ADR-0148.
- 2026-12-25: tippani#234 merged (849ae952): W-268..W-273, W-285..W-288; tippani#218, #220, #226 closed. Blocked by existing tests: also W-274..W-276. Filed tippani#235. Server fixer started on tippani#230, #224, #225. Next free: W-304, A-271, ADR-0148.
- 2026-12-25: tippani-app#426 merged (7fb83449): tippani-app#424, #391, #393, #394, #396 closed. An app release is needed before or with the next server release (statistics games). Filed tippani-app#427. App fixer started on tippani-app#400, #403, #398, #406, #427; A-231 needs the owner. Next free: W-304, A-275, ADR-0149.
- 2026-12-25: tippani#236 merged (fe9c4e8e): tippani#230, #224 closed; #225 partly (W-284 waits on a test change in abs-card.test.jsx). Filed tippani#237. Server fixer started on tippani#237, #235, #233, #228. Next free: W-308, A-275, ADR-0149.
- 2026-12-25: tippani-app#428 merged (b1cd2280): tippani-app#400, #403, #406 closed; #398, #413, #427 partly. Filed tippani-app#429. App fixer started on tippani-app#410, #408, #414, #416. Next free: W-308, A-278, ADR-0149.
- 2026-12-25: tippani#238 merged (90de1fe7): tippani#237, #233 closed; #235, #228 partly. Filed tippani#239; server fixer started on it. Next free: W-312, A-278, ADR-0149 (app), ADR-0990 (server).
- 2026-12-25: tippani-app#430 merged (8f3a2de8): tippani-app#408, #410, #414 closed (A-250 on shelves kept by ADR-0144); #416 partly. Filed tippani-app#431. App fixer started on tippani-app#431, #418, #422, #425, #429. Next free: W-312, A-279, ADR-0150 (app), ADR-0990 (server).
- 2026-12-25: tippani#240 merged (b3f8db61): tippani#239 closed. Filed tippani#241; server fixer started on it. Next free: W-315, A-279, ADR-0150 (app), ADR-0990 (server).

## Owner approval, 2026-12-25

Asked: "May I change the existing test lines needed for those 21 fixes? One of them, W-290, also loosens the 300 ms limit for stopping a job."
Owner: "yes, change the test lines needed for those fixes"

Covers only these, and only the lines each fix needs:

- App (13): A-156 (#357), A-165 (#358), A-181 (#368), A-185, A-186 (#370), A-188, A-189 (#372), A-205 (#380), A-211 (#385), A-217 (#389), A-229 (#398), A-252 (#413), A-270 (#425).
- Server (8): W-239 (#202), W-255, W-256 (#208), W-274, W-275, W-276 (#222), W-284 (#225), W-290 (#228).

Not covered: A-231 (new dependency), A-273 (translating log lines).

Known test sites: A-156 `test/screens/large_text_shelf_test.dart:145-158`; A-165, A-229 `test/metadata/metadata_tools_test.dart:169`; A-181 boards/tags tests using byTooltip; A-185 `boards_extras_test.dart`; A-186 `bengali_screens_test.dart`; A-188 `work_details_test.dart`; A-189 `read_aloud_test.dart`; A-205 `test/listen/player_test.dart:281`; A-211 `dictionary_test.dart` 550, 554, 609; A-217 `stats_screen_test.dart:185-207`; A-252 `test/screens/bookmark_portion_test.dart` ~473-479; A-270 `test/library/series_sort_merge_test.dart:109`; W-239 `internal/httpapi/stop_kill_switch_test.go:1014`; W-290 `internal/jobs/runner_test.go:207`, `stop_kill_switch_test.go:109`, `import_stop_test.go:132,351`; W-255/256 journeys `the-tick-lights-on-a-new-thing` 110-111, `working-with-no-internet` 66, `a-bengali-reader-reads-each-medium` 63, 76, and `capture-sitting.test.jsx` 58; W-274, W-275 journeys; W-276 `test/rules/tick-pair.test.js`; W-284 `web/frontend/test/dom/abs-card.test.jsx` ~188-195.

Order: A-270 given to the running app fixer. The other 12 app and 8 server items go to the next fixer in each lane.
- 2026-12-25: owner reported a phone bug (A-279, filed as the next tippani-app issue: pages cut off half way after the keyboard closes). It goes FIRST to the next app fixer, in its own PR, before the 12 approved test-change items. Next free app finding: A-280.

## Owner's next release, 2026-12-25

Owner: "These issues must get solved in the next release." (Not a request to release now.) Must be in it:

- tippani-app#433 (A-279): pages cut off half way after the keyboard closes.
- tippani#243 (W-315 fetch fails with SQLITE_BUSY during a sync, W-316 speaker lookup finds almost nothing). Server fixer redirected to it ahead of tippani#241.
- tippani-app#434 (A-280): the app looks things up by itself, without the server. Scope question asked, not answered.
- The NamedTile crash from tippani-app#430 (names with a number or "&" at large text): being fixed on tippani-app#432 before merge.

Server release is needed too for #243; the app release goes first or together (games and studios).
- 2026-12-25: owner reported A-281 (tippani-app#435: a bookmark line clips its first or last sound and the transcript loses the word). Also in the next release. Goes to the next app fixer with tippani-app#433, after tippani-app#432 merges. Next free: W-318, A-282.
- 2026-12-25: merged tippani-app#432 (b82decfe); closed tippani-app#418, #422, #425, #429, #431. ADR-0150 used, next free 0151. Leftovers filed as tippani-app#436 (A-282..A-285). Next free: A-286, W-318. Next app fixer: tippani-app#433 and #435, one PR each; the 12 approved test-line items after that.
- 2026-12-25: merged tippani-app#437 (c9054bbe, closes #433) and #438 (6c3c12ea, closes #435). Neither tried on a phone. Leftover A-286 filed as tippani-app#439. Unchecked report from the fixer: the shared proxy log showed lookup hosts while tests ran (may be the server agent's runs). Next app fixer: the 12 approved test-line items. Next free: A-287, W-318.
- 2026-12-25: merged tippani#242 (6a55c743, closes #241). Leftovers filed as tippani#245 (W-318..W-322). tippani#244 (W-315, W-316) verified by reading, changelog clash resolved, waiting for CI. Server ADR-0990 used, next free 0991. Next free: A-287, W-323.
- 2026-12-25: merged tippani#244 (c8bc2230; W-315, W-316). Whole fetch against live Wikipedia not run (429 here). W-317 stays open on tippani#243. Next server fixer: the 8 approved test-line items (W-239, W-255, W-256, W-274, W-275, W-276, W-284, W-290).
- 2026-12-25: merged tippani-app#440 (e9452ec6; the 12 approved app items). ADR-0151 used, next free 0152. Stopped three flutter_tester processes left by earlier fixers. Next free: A-291, W-323.
- 2026-12-25: merged tippani#246 (43bc6810; the 8 approved server items). All 21 approved items are done. Next free: A-291, W-328.
- 2026-12-25: merged tippani-app#442 (A-282, A-283, A-285, A-286, A-290). ADR-0152 used, next free 0153. Server fixer still on tippani#245 and #247.
- 2026-12-25: merged tippani-app#443 (W-317). tippani#243 closed. App lane free; no app bug left that does not need the owner. Server fixer still on #245 and #247.
- 2026-12-25: merged tippani#248 (b3fad81d; W-318..W-321, W-323, W-325, W-326). Next free: A-291, W-330.
- 2026-12-25: merged tippani#250 (629217d3; W-328, W-329). Next free: A-291, W-331. App fixer on A-257 running.
- 2026-12-25: merged tippani-app#444 (A-257; also the database spelling, and a lost answer to apply update in Bengali). ADR-0153 used, next free 0154. Next free: W-332.
- 2026-12-25: merged tippani#253 (W-330, W-331). Nothing left to fix that does not need the owner. No fixer running.

## Owner's answers, 2026-12-26 (verbatim)

> Which lookups the app does itself: "Everything possible."
> A speaker's link lookup still asks TMDB: "Then use TMDB. When syncing with server, get the creds. And allow the users to enter the creds on phone as well and then sync with the server. Same for all creds."
> Text menu and Back tooltip are English in Bengali: "Add flutter's tranlsation pack."
> App log lines are English in every language: "Fine. Let it be."
> "Do these and then release."

- Release of server and app is authorised, after the items above are merged.
- NOT approved: the three test-line changes (A-287, W-324, W-327); the owner did not mention them.
- "All creds" read as the keys in Metadata > Sources. Server keys are server-wide and admin-only, so only the admin's phone gets and writes them; other readers' keys stay on their phone.

| Stage | What | State |
|---|---|---|
| S1 | Server: admin-only route that returns the saved keys (new ADR) | merged: tippani#254 (8cfa0237, ADR-0991, API revision 34) |
| A1 | App: keys on the phone, synced with the server; flutter_localizations (A-231) | merged: tippani-app#445 (3792500, ADR-0154, 0155) |
| A2 | App looks up works itself: books, films, shows, games, covers (A-280) | merged: tippani-app#447 (b0d178c, ADR-0156) |
| A3 | App looks up people, characters, cast, pictures (A-280) | merged: tippani-app#449 (08e1a27, ADR-0157) |
| R | Release server and app (sonnet, release skills) | running |
- 2026-12-26: tippani#254 merged (admin-only route for the saved keys; diff and CI checked). Leftovers W-332, W-333 filed as tippani#255.
- 2026-12-26: tippani-app#445 merged (keys on the phone, Flutter translations; diff, CI, pictures checked), tippani-app#398 closed. Leftovers A-291..A-293 in tippani-app#446 (A-291 needs a test line approved).
- 2026-12-26: tippani#256 merged (two sentences about keys), tippani#255 closed. The app must recognise both the old and the new TheTVDB sentence (sent to the lookup agent).
- 2026-12-26: server pre-release checks done, all pass; proposed 3.24.0. tippani#257 (changelog fixes) held open: its supplier-keys sentence must be updated once the app lookups merge. Roadmap has four stale statements to fix at release.
- 2026-12-26: tippani-app#447 merged (the phone looks up works and covers; diff, CI, pictures checked; never tried on a phone or a live supplier). Leftovers A-294..A-297 in tippani-app#448. People lookup agent started (ADR-0157).
- 2026-12-26: tippani#257 updated by the release-prep agent (changelog and roadmap for 3.24.0, head 5d7218b); diff checked, CI green after one rerun of a journey timeout (filed as W-334). Held until the people lookups land, so its supplier-keys sentence can name what the app looks up.
- 2026-12-26: tippani-app#449 merged (the phone looks up people and casts; diff, CI, pictures checked; not tried on a phone or a live supplier), tippani-app#434 closed. Leftovers A-298..A-302 in tippani-app#450. Next free: A-304, W-335, app ADR 0158, server ADR 0992. Release started: tippani#257 first, then server 3.24.0, then the app.
- 2026-12-26, owner on screenshots: "Are these real app screens? They look this ugly now? Do not mix light and dark themes". The black areas came from the rig (a page shown with nothing behind it). From now: render through the whole app (test/review/review_rig.dart), light and dark on separate sheets.
- 2026-12-26, owner: "These faults remain in them / Fix them before the release". Faults: A-303 (empty band on a person's sheet), A-301 (lookup notice twice), A-295 (server sentence with no server). Both releases held; app agent running on claude/ui-release-faults. tippani#257 (head c29f2cc6) still to merge.
- 2026-12-26: tippani-app#451 merged (21edc1b): A-295, A-301, A-303 fixed. Leftovers filed as tippani-app#452 (A-304..A-307; A-304 needs approval for two test lines). tippani#257 merged (3712861). Waiting for CI on both mains, then release server 3.24.0, app 0.28.0. Next free: A-308, W-335.
- 2026-12-26: released server v3.24.0 and app app-v0.28.0 (APK published). Releases stage done. Open for the owner: test changes for A-287, W-324, W-327, A-291, A-304.
- 2026-12-26, owner (verbatim): "yes, change those test lines and fix all five" (A-287, W-324, W-327, A-291, A-304). Two agents running, branch claude/ui-approved-tests in each repo. No release asked for this.
- 2026-12-26, owner (verbatim): "release once the five fixes are merged". Plan: app 0.28.1 after both PRs merge and CI is green. Server has no reader-visible change in W-324/W-327, so no server release unless the owner wants 3.24.1 (told them).
- 2026-12-26: tippani#259 merged (62a3478): W-324, W-327; tippani#247 closed. New: tippani#260 (W-335, needs approval). App agent still running. Next free: A-308, W-336.
- 2026-12-26, owner (verbatim, with 4 phone screenshots): "Hold the release. Have more to fix.
  1. The date fields need a redesign. They must remain inline, but, A) should only allow numbers and the different date dividers. B) have a calendar picker option (which must support BCE) C) a circa flag.
  2. The app is saying "fetched what the server could", which is as vague as it gets. It should say whether it has fetched, failed, or synced or failed to sync."
  NO RELEASE until the owner lifts the hold.
- 2026-12-26: owner's new items filed: tippani-app#453 (A-308 date field), tippani-app#454 (A-309 fetch/sync messages), tippani#261 (W-336 web drops circa; agent running, branch claude/ui-circa). App agent for #453 and #454 starts after claude/ui-approved-tests is merged (one app agent at a time). Specs are in the issues. Next free: A-310, W-337.
- 2026-12-26: tippani#262 merged (W-336). Server now has a reader-visible fix in Unreleased; release still held. Asked the owner whether the web gets the date field redesign too.
- 2026-12-26, owner (verbatim): "All date fields must be the same. Use a single template for all. So that changing them is easy.
  Refactor everything on this principle and follow this strictly in the future too (should mostly be aligned already)."
  Read as: one date template per codebase used everywhere (work Year and reading dates included), web too; then other duplicated controls to one template each; the rule written down and tested. Release still held.
- 2026-12-26: tippani-app#455 merged (64baffe): A-287, A-291, A-304. New: tippani-app#456 (A-310, A-311). Running: app date template (branch claude/ui-date-template, tippani-app) and web date template (same branch name, tippani). Then: app messages #454 with A-310, A-311; then the control audit. Release held. Next free: A-312, W-340, app ADR 0158.
- 2026-12-26: web date template is tippani#264 (checked with pictures; month arrows being added). NOT merged: commit b4fbaef7 changes existing test lines in fields.test.jsx, a-circa-life-date-stays-circa.journey.mjs, focus-does-not-scroll.test.js; asked the owner.
- 2026-12-26, owner (verbatim): "yes, change those lines and merge the web date field". Merge tippani#264 once the month-arrows commit is in and CI is green (the arrows commit must change no existing test line).
- 2026-12-26: app date field is tippani-app#457 (A-308). Three faults sent back to the agent (BCE leap day, calendar buttons hidden at 200%, uneven day numbers). NOT merged: commit 59dd342 changes existing test lines in 11 files; asked the owner.
- 2026-12-26: tippani#264 merged (599afd5): web W-337, W-338 done. W-339 open on tippani#263.
- 2026-12-26, owner (verbatim): "I should be able to easily change decades or centuries in the calendar picker. Right now it just changes months. Think." Design: six buttons -100 -10 -1 +1 +10 +100 under the title on every level, both platforms; titles that go up look pressable. App: same PR tippani-app#457. Web: own branch claude/ui-calendar-jumps.
- 2026-12-26, owner (verbatim): "yes, change those test lines and merge the app date field / But first show me the mockup". Mockup of the year-jump calendar sent (scratchpad/mockup/). tippani-app#457: test lines APPROVED; merge only after the owner accepts the mockup. Hold the web jumps PR too.
- 2026-12-26, owner (verbatim): "Not intuitive. Mockups should be playable, in html". Year-jump buttons dropped. Playable mockup sent (artifact e97f9823-3e23-4ff1-a5bd-bc95fcbb656c): A rows (recommended), B wheels. Waiting for the pick; tippani-app#457 merge and the web calendar change both wait on it. Rule for later: mockups are playable HTML.
- 2026-12-26: tippani-app#457 three fixes in (2b2b0f4, CI green); waits only on the calendar pick. Started the app messages agent (#454, #456; branch claude/ui-messages). Web W-339 agent running.
- 2026-12-26, owner's comments on the mockup (verbatim): "0 in the year shouldn't be available when century and decade is already 0. And if it is 0 and then century+decade is pushed to 0, it will auto jump to 1. Understood?" / "The -- will be the way only year will be signified. A work may also have a date (e.g. a first publication date)." / "Wheels are the correct way". Mockup updated (same artifact). Plan: (1) web agent: W-339 paused; wheels + work month/day (migration) on claude/ui-date-wheels; (2) app agent after messages: wheels into tippani-app#457, then work date in the app once the server API exists. Show pictures before merging the pickers. Then resume W-339.
- 2026-12-26, owner (verbatim): "yes, fill day and month from lookups too. And the mockup is approved for build". Server lookups fill month/day (told the web agent); the app's own lookups too, with the app work-date step. tippani-app#457: test lines approved earlier, mockup now approved; merge after wheels are built and verified, showing pictures; new test-line changes need a new approval.
- 2026-12-26, owner (verbatim): "Once the update lands, do a full sweep on all existing works for dates." Plan: after the wheels + work date PR merges, a follow-up server PR adds a job started by one press (metadata console): fills month/day for existing works from their linked source only (stored ids, no title guessing), year must match, never overwrites, respects offline, reports filled / not found / year disagrees / no source. No automatic run (CLAUDE.md: nothing runs unless a person started it) unless the owner asks. Sessions cannot reach the owner's library.
- 2026-12-26: web wheels + work date is tippani#265 (head 49f9354, CI green, pictures checked). NOT merged: last commit changes existing lines in tmdb_test.go, popup-offsets.test.js, one-date-field.journey.mjs and deletes the-calendar-turns-months.journey.mjs; asked the owner. Fix going in: cleared month/day stays cleared. Then sweep job on claude/ui-date-sweep. W-339 paused at 5c12babb (claude/ui-one-template, local).
- 2026-12-26: app messages is tippani-app#458 (head 9bf606c, CI green, pictures checked). NOT merged: commit 9bf606c changes existing lines in 13 test files; asked the owner. Conflicts with #457 (l10n, ADR-Index, work_form_screen; both use ADR-0158: second to merge renumbers). App agent now building wheels into #457.
- 2026-12-26: app wheels in tippani-app#457 (head 2fc44f1, CI green, pictures checked; no new existing-test lines). Test lines and mockup approved earlier; merge after the owner sees the pictures (asked). App work date started on claude/ui-work-date (stacked on #457).
- 2026-12-26: date sweep is tippani#266 (base claude/ui-date-wheels, head d2c8c50, CI green, diff and pictures checked). NOT merged: one existing journey changed (cards-counted-where-they-stand) plus one line added to jobs_api_test.go; asked the owner. Merge order: #265, then retarget #266 to main. TheTVDB and IGDB sweep paths untested; no live supplier asked.
- 2026-12-26 21:13: app work date is tippani-app#459 (base #457); restoring the old reading/saved date limits before asking approval for its test lines. W-339 resumed, stacked on claude/ui-date-sweep.
- 2026-12-26: tippani-app#459 head ba434c6, CI green, old reading/saved date limits restored; its last commit changes 4 existing test files; asked the owner. Waiting merges: app#457 (approved lines), #265, #266, app#458, app#459. Merge order #457, #265, #266, #459; #458 anytime (second ADR-0158 renumbers). App control audit starts after the web audit.
- 2026-12-26: web audit is tippani#267 (base claude/ui-date-sweep, head 53365de, CI green, no existing test line changed); sent back for blue search ×, Settings search "theme", armed head tick, focus ring. App audit started (claude/ui-one-template in tippani-app, stacked on #459).

- tippani#267 verified at 62d36d43 (CI 13 ok/2 skipped, no existing test line changed, pictures seen): blue search cross, Settings "theme", armed head tick, clipped focus ring all fixed. Sent back once more for the board-picture tick gap (boards.jsx changed count). Greyed tick still answers a press (disabling needs owner approval for test lines).
- tippani#267 ready: head 78af1862, CI 13 ok/2 skipped, mergeable clean, board-picture tick fixed, no existing test line changed. Merge order: tippani-app#457, tippani#265, tippani#266, tippani#267, tippani-app#459, tippani-app#458. Asked the owner for all six.
- tippani-app#460 (app one-template audit) verified: head a908a69, base claude/ui-work-date, CI build success, no existing test line changed, pictures seen. Conflicts to expect with #458 in abs_gateway_screen.dart, mirror_section.dart, CHANGELOG.md. Merge order now: app#457, server#265, #266, #267, app#459, app#460, app#458. Asked the owner for all seven. No agents running.

- 2026-12-27 OWNER: "Merge all one by one after ci passes. Resolve conflicts as needed. Then release." Release hold LIFTED. Order: app#457, server#265, #266, #267, app#459, app#460, app#458, then release server and app.
- Merged: app#457 (fae6f90), server#265 (ed32d3f), #266 (8531691), app#459 (640459b). In CI: server#267 (96adc81), app#460 (5550124). app#458 merge of the audit is committed locally in scratchpad/wt-messages (197bc83, 3731 tests pass, ADR renumbered to 0159); after #460 merges, merge origin/main into it, push, wait CI, merge. Then release server 3.25.0 and app 0.29.0.
- server#267 merged (6fb68c6), main CI green; release.yml 3.25.0 dispatched (run 52062883688).
- server v3.25.0 released, docker image built; tippani#263 closed. app#460 merged (417e201). app#458 pushed with main merged (6cac347), in CI; then app 0.29.0 release, then close tippani-app#453 (454/456 close on merge).
- 2026-12-27 DONE: all seven PRs merged; server v3.25.0 and app-v0.29.0 released; tippani#263, tippani-app#453/#454/#456 closed. No agents running. Left for the owner: update the server to 3.25.0 and press Find dates on Metadata > Works (the sweep).
- 2026-12-27 OWNER: "Yes, add Find dates to the app". Sonnet app agent running (branch claude/ui-find-dates in tippani-app, PR to main, needs paired server; do not merge or release without the owner asking).

- Find dates in the app: tippani-app#461 (head 7d8e638) open, CI green, verified by main session, pictures shown. Waiting for the owner to say merge / release (would be app-v0.30.0). Needs server 3.25.0+.
- Settings redesign: playable mockup at https://claude.ai/artifact/Fpf2tmZv4h4JkjDTA8nuTw (source in scratchpad/settings-mock/). Waiting for the owner's comments; no app code until approved. Find dates (#461) merge held because the redesign moves it under Library tools > Missing details.
- Android Auto (owner ask): Downloads opens first, Library tab says Connecting then lists all books, posters in both. Agent running on branch claude/ui-auto-library; drops Continue/Recent/Authors folders unless the owner wants them kept. Do not merge without approval.
- tippani-app#462 (Android Auto, head 68e6b87) built and reviewed; carries #461's commits, so merge #461 first (head 921deb2, changelog line moved to Unreleased). Needs the owner's approval for the BrowseTreeTest changes (18 cases removed, 15 changed). Lists over 250 books continue in "Books 251 to 500" rows. Not tried in a car.
- Owner approved the BrowseTreeTest changes and the merges: #461 and #462 squash-merged into tippani-app main (b10f317). NO release yet: "Release will be after we finalise and build the settings redesign". Mockup v2 adds Library tools / Listening / Reading cards at the top (owner comment). Next: owner finalises mockup, then build it (app), then release app-v0.30.0 on their word.
- Owner: "Settings search should do fts5 and also common synonyms in both bengali and english. Otherwise, build. Make sure that the theme blends with the rest of the app." Spec saved in ui-polish/settings-redesign/ (mockup.html, synonyms.json, inventory.json). Building app and web with one sonnet agent each. No merge or release without the owner.
- Redesign PRs: web tippani#268 (head 04c1a51, CI 13 success 2 skipped; test changes listed in its body; agent resumed to fill the empty Reading card on Settings home). App: agent running, branch claude/ui-settings. Both need the owner's approval of test changes before merge; no release without the owner.
- "Release when all done": tippani#268 and tippani-app#463 merged, test-only fix tippani-app#464 (racy BrowseBudgetTest). Released server v3.26.0 and app-v0.30.0. Open: inner screen titles "Import and checks" / "Details and duplicates" differ from the rows that open them; the app's pairing screen points to a web screen that does not exist.

## 2026-12-29: owner's four app reports after app-v0.30.0

- Fields hidden behind the keyboard (Status sheet); popup without borders; Audiobookshelf Connect gives no sign; hints look like typed text.
- Root cause of the borders: dynamic_color 1.8.1 names no surface-container roles (app-wide with wallpaper colours).
- Fixed on tippani-app branch claude/ui-sheet-keyboard (ADR-0163): rated 8/10, every finding fixed, 3762 tests pass; PR tippani-app#465 (head ef26e04) in CI. Waiting for the owner to say merge and release (0.30.1).
- Added to tippani-app#465 (head 488621d): include chips back on the share Picture, board quotes offer source and date, share pictures work offline. Rated 6/10, scored findings fixed, 3767 tests pass. The owner approved reversing one test in share_layout_test.dart. Merged and released as app-v0.30.1 on the owner's say (first build failed on a Gradle plugin server download; the re-run passed). Web share dialog unchanged. Web app not changed.

## Choosing the right person (29 December)
- Report: signature lookup misses Bhagat Singh. Cause: several Open Library authors share the name; the most-works record wins (a mixed record, no Wikidata link). Wikidata Q377808 has the signature.
- Owner's ruling: when several people share a name and nothing in the library picks one, the reader chooses, in Checks; all person kinds. Each option: full name, years, image, signature, up to 5 works, plus the reader's work.
- Mockup (awaiting approval): https://claude.ai/artifact/KZCXrA7inEgcYVzNsmH7uq . Nothing built yet.
- Owner approved the mockup ("Build it"). Building on branch claude/ui-person-choice in both repos (workflow wf_bdda2a46-be2). Nothing merged or released.
- Next after it (owner, 29 December): attach a loose quote to a work later; columns that fit carry over, the rest joins the note, space separated. Own PR.
- Owner, 29 December: "Once all done, release." Both features (chooser, attach to a work), then merge and release server and app. Existing-test line changes still need approval first.
- First build committed (not pushed): server 10c5ec3c + web 02489af1, app f5cd3ee + 10882e9. Real-source check found Open Library's empty duplicates would ask about Tagore (9) and Sagan (3). Fix run wf_595d120e-ddf (brief: scratchpad choice-brief/fixes.md): bare duplicates no longer count; retry on 429; "Not this person?" crossed leaves no trace; warn that biography and years are replaced; badge counts questions. Then: rate, PRs, merge; then attach-to-work; then release.
- Fix run done; raters: server+web 8/10, app 8/10. All findings being fixed (wf_752c0bd8-202 app, wf_3b3ae256-977 server; lists in scratchpad choice-brief/app-fixes-2.md, server-fixes-2.md). The server's new tokens (studio wording) must be synced into the app. Then PRs, CI, merge server first. Attach-to-work brief: scratchpad attach-brief/brief.md.
- Server chooser MERGED: tippani#269 -> main bafd5d12 (all checks green). App parity running (wf_e2fcf58b-d72), then app PR. Attach server+web running (wf_81a1a19f-a54, worktree wt-attach-server, branch claude/ui-attach-quote stacked on the old chooser branch: move its commits onto main before its PR).
- App chooser MERGED: tippani-app#466 -> main b3d5a9f (check green). Chooser is done on both. Remaining: attach-to-work (server+web wf_81a1a19f-a54, then app, ADR-0165), raters, PRs, then release both (server likely 3.27.0, app 0.31.0).
- Attach server+web built: 14c8f4b8 on claude/ui-attach-quote (worktree wt-attach-server, stacked on 6ac8e40d; move onto main before its PR). API rev 36, quote-attach, ADR-0996. Running: app build (ADR-0165) and server rater. Found on the way, pre-existing: the bin does not keep a quote's recall log (item_recalls), so delete then undo loses it: verify and fix before release.
- Attach raters: server 7/10, app 6/10; both rerun-threshold. Fixing: server wf_26c8e964-a09 (also branch claude/fix-bin-recall), app (attach-brief/app-fixes.md). After server fixer: change bn.txt attach strings রচনা->উৎস. Then rerun raters on the fixes, PRs, CI, merge, release both.
- All attach findings fixed (server 9fd5baf8 + 50de4497 bn words; app 81285a1; bin fix 878857dd on claude/fix-bin-recall). Second raters running. Then: move attach commits onto origin/main, PRs, CI, merge; bin PR; extend bin fix to bookmarks/reading_progress/KOReader shelf/saved_words lost on book delete+undo; release both.
- Server attach PR tippani#270 open (reviewed 9/10); merge when green. Bin fix extension running (attach-brief/bin-fixes-2.md) -> own PR. App re-rater running -> app PR (stack on main). Then release both.
- Server attach MERGED: tippani#270 -> main 927a89f9. App attach fixing the second review (attach-brief/app-fixes-2.md, no further rating needed), then its PR. Bin fix extension running -> its PR. Then release both.
- Owner: "Ok stop after the release". Finish the app attach PR and the undo fix, release server and app, then start nothing new.
- App attach MERGED: tippani-app#467 -> main ad23f282. App release 0.31.0 delegated to a sonnet agent. Waiting on the undo fix (claude/fix-bin-recall), then rate, PR, merge, server release; then stop.
- Undo fix built (claude/fix-bin-recall, d80e8443, not pushed); rater running on it (worktree scratchpad/rate-bin). Next: fix findings, PR, CI, merge, server release, report, stop.
- App 0.31.0 RELEASED. Server undo fix: review 7/10, fixing (attach-brief/bin-fixes-3.md, no re-rating) -> PR, CI, merge, release server (3.27.0), stop.
- Undo fix: PR tippani#271 (head e9639d66) in CI. Green -> squash-merge, release server 3.27.0 via sonnet agent, report, STOP.
- Undo fix MERGED (main a0a1bddd). Server 3.27.0 release delegated to a sonnet agent. After it: report and STOP (owner: "Ok stop after the release").
- DONE, STOPPED. Released: server v3.27.0, app app-v0.31.0. Demo site redeployed (run 52695146956). No PR watches or agents left.
  Not done, by the stop: Roadmap.md and Releasing.md name old releases; Undo still answers 500 if the same book/title/words were re-added after the delete.

## New request (2027-01-01), verbatim

> Use fable agents to review every app screen (and fix all UI UX issues) and refactor the code. One agent max at a time.

- "App" read as the Android app (tippani-app). One agent at a time, model fable; replaces the earlier two-agent rule.
- Work on `claude/relaxed-hopper-15k6h7` in tippani-app (main merged in; harness in `ui-polish/`, which must not go into a PR to main).
- No existing test line changes without the owner's approval. No PR, merge or release unless asked.
- Stages: 1 capture + review (findings/app-2.md) -> 2 fix all -> 3 refactor (behaviour unchanged) -> 4 rate, report.

### Stage 1 done (1 January 2027)

- Review by one Fable agent: 105 of 115 screens captured, 18 findings (0 high, 8 medium, 10 low) in `findings/app-2.md`.
- Harness commit on the app branch: fc89f6a (ui-polish/ only). Main was merged in first (b0c5436).
- Contact sheets were in the session scratchpad only; pictures are rebuilt from the harness.
- Stage 2 next: capture the 10 missed screens, fix every finding (one Fable agent).

### Stage 2 done (1 January 2027)

- All findings handled by one Fable agent (stopped by the usage limit after its last commit). App branch head 59ae076, pushed.
- Main session checks at 59ae076: format, analyze, tool tests, wiki check, full `flutter test` (3941 passed, 28 skipped).
  No existing test file differs from origin/main.
- Waiting for the owner: four patches in `needs-approval/` (A-01, A-02, A-08, A-17 paired devices). Each changes existing
  tests. A-01 makes 57 existing tests fail until they find the tick and cross by name.
- Status per finding: the table at the foot of `findings/app-2.md`.
- Stage 3 next: refactor (one Fable agent), behaviour unchanged, notes in `findings/refactor.md`.

Owner's answer (1 January 2027), verbatim: "yes, change those test lines and apply all four". Covers the four patches in
`needs-approval/` (A-01, A-02, A-08, A-17 paired devices) and the existing-test changes they need. Not A-14. To apply on
the app branch after the refactor finishes (the refactor may leave `<id>.rebased.patch` beside them).

## Stage 3 done: refactor

App branch head `08218d5` (7 commits over `59ae076`), pushed. Checked by the main session: format, analyze, tools tests (44),
check_wiki, full `flutter test` 3941 passed / 28 skipped; no test file changed. The agent reported 1,499 of 1,499 gallery
pictures identical before and after (with the clock fixed). Measurement and what was left: `findings/refactor.md`.

Next: one Fable agent applies the four approved patches with their test edits; then one rater; then report with pictures.
No PR, merge or release without the owner asking.

## Stage 4 done: the four approved fixes, and rating

App branch head `b13cc91`, pushed. Two ratings (7/10 on the whole work, then 8/10 on the fixes, no high or medium findings);
every finding fixed or answered in `findings/app-2.md`. No PR, merge or release without the owner asking.

Waiting on the owner (each needs an existing test changed):
- A-13: quote card's work title and line under it written whole (`test/screens/boards_cards_test.dart:170-177` wants two lines).
- A-01 rest: cast row, IMDb link, board, password and date-wheel dialogs on the tick and cross.
- A-14: "Date" in place of "Year", and an error instead of silently dropped letters.
- A-12: no grey pencil beside Author. A-22: drop "No description yet.". A-16: "not said" and the two-line search hint.

## Owner's answer (1 January 2027), verbatim: "Ok"

To: "Do you approve changing the existing tests needed for the first three (full quote card lines, tick and cross on the
remaining dialogs, and the date field), so that I can apply them to the app branch?" Not A-12 or A-22.
Constraint from the owner's earlier date-field request ("should only allow numbers and the different date dividers"):
letters stay refused, and the field says so.

## Owner, 1 January 2027, verbatim: "Once all done, release and stop"

Order: finish the three fixes, verify, rate, then release the app (the server has no code change), then stop.
`ui-polish/` on the app branch (the review harness) must not reach main.

Three approved fixes applied on the app branch (bbfb875, c198982, a9906d7) plus 6905305 (date misread found on checking). Full suite at a9906d7: 3962 passed, 28 skipped. Next: full suite at 6905305, one rating, then release.

Rating of the three fixes: 8/10; all findings fixed (13bfef7), no second rating. Harness copied to ui-polish/app-harness and removed from the app branch (496ac96). Next: full suite at 13bfef7, PR to tippani-app main, CI, squash merge, Release workflow (0.32.0), stop.

Done: tippani-app#468 squash merged (fca3e90) and app 0.32.0 released (app-v0.32.0, APK uploaded). No server release: no server code changed. Stopped here, as the owner asked.
