# App refactor: measurement, plan and state

Worktree `/home/user/ui-polish-app`, branch `claude/relaxed-hopper-15k6h7`, starting head `59ae076`.
Not committed. Kept current after every step.

## Measurement at 59ae076

- `lib/` without `*.g.dart`: 420 files, 133,441 lines.
- Literal clones (a window of 10 normalised non-comment lines found twice, `dupes.py` in the session scratchpad):
  167 pairs, about 2,000 cloned lines, 1.5% of the code. The app has been through a one-template audit already
  (ADR-0158, `test/widgets/one_template_test.dart`), so most controls have one home. What is left is below.

### Duplication, ranked by (places that change for one change of behaviour) and lines

| # | What is written more than once | Places | Lines a merge removes | Risk |
|---|---|---|---|---|
| D1 | Raising a message: `messenger..clearSnackBars()..showSnackBar(SnackBar(content: Text(x)))`, and seven private `_say` copies of it | 57 sites in 31 files | ~150 | low (mechanical, same calls in the same order) |
| D2 | `Work.with*` and `Quote.with*`: the whole constructor call repeated for each changed field | 5 + 3 copies of 15 to 22 lines; a new field means 8 edits | ~110 | low (pure values, covered by store and sync tests) |
| D3 | The lookups' JSON readers `_str/_num/_map/_maps` and "status is not 200" | 6 files in `lib/lookup/` | ~40 | low |
| D4 | A service's sentence for an `ApiException` (`quiz.dart`, `board_service.dart`, `anthologies.dart`), beside `failureWords` in `api/server_call.dart` | 3 copies of 20 lines | ~45 | low; two fallback sentences differ and must stay |
| D5 | `AbsGatewayScreen` and `GrimmoryGatewayScreen`: the sign-in form, the connected card, the library ticks, the follow-a-sync logic | 2 files, ~200 cloned lines | ~180 | medium: a state machine with `setState` ordering the tests pump frame by frame |
| D6 | The Audiobookshelf screens' "get a client, load, keep the error" (`abs_book`, `abs_browse` x3, `history`, `player_sheets`) | 6 | ~60 | medium (each disposes and retries slightly differently) |
| D7 | A dialog's `actions: [Cancel, Filled]` pair written by hand | ~25 | ~75 | low, but collides with held-back patch A-01 |
| D8 | `PersonScreen` and `CharacterScreen` page bodies (`person_screen.dart`, 2,016 lines) | 2 | ~60 shared, plus a split | medium |

### Oversized files with more than one job

| File | Lines | Jobs |
|---|---|---|
| `lib/library/library_store.dart` | 2,320 | interface + SQLite store (one job, long interface) |
| `lib/screens/person_screen.dart` | 2,016 | a person's page and a character's page |
| `lib/sync/pull_sync.dart` | 1,854 | one job |
| `lib/screens/work_screen.dart` | 1,760 | one screen's state |
| `lib/screens/staging_screen.dart` | 1,655 | the queue and five sheets |
| `lib/screens/stats_screen.dart` | 1,602 | the page and six cards |

### Dead code (declared, named nowhere else in `lib/`, `test/`, `tool/`, `ui-polish/`)

`koreaderPairPath` (`api/koreader_gateway.dart`), `SavedWords.isSaved`, `AbsTokens.fromStored`, `languageLabel`
(`screens/prefs_widgets.dart`), `queryWords` (`search/search_models.dart`), `detailsFreshFor`
(`tools/work_details_source.dart`).

## Plan, in order of value

1. D1: one `sayMessage` for a message raised over the last one.
2. D2: `Work` and `Quote` copies through one private copy each.
3. D3: the lookups' JSON readers in one file.
4. D4: one sentence for a failed call, fallback as a parameter.
5. Dead code.
6. D5, then D6, D8, if time allows; D7 left (A-01).

## State

Head after the steps: `08218d5` (7 commits on `59ae076`). `lib/` without `*.g.dart`: 423 files, 133,087 lines
(was 420 files, 133,441). `git diff --shortstat 59ae076 -- lib`: 53 files, +986 -1,340. No file under `test/` changed.

| # | Commit | Step | Before | After |
|---|---|---|---|---|
| 1 | `a44d05b` | D1: `sayMessage` (`lib/widgets/message_bar.dart`) raises every message that takes the place of the last; 56 of 57 sites call it (ADR-0168) | 57 hand-written sites | 1 implementation |
| 2 | `6de6264` | D2: `Work._copy` and `Quote._copy` | `models.dart` 1,091 lines | 1,015 |
| 3 | `92f0931` | D3: `jsonInt`, `jsonMap`, `jsonMaps` in `lib/lookup/json_read.dart` | 7 copies | 1 |
| 4 | `d036c8a` | D4: `failureSentence` in `lib/api/server_call.dart` | 3 switches of 20 lines | 1 |
| 5 | `d7f085a` | Dead code: five declarations removed | | |
| 6 | `d1b325b` | `agoWords` in `lib/widgets/outcome.dart` (found while reading D5: three copies) | 3 copies | 1 |
| 7 | `08218d5` | D5: `GatewayPage` mixin and `GatewayConnection` (ADR-0169) | the two pages 1,613 lines | 1,193, plus 324 in the two new files |

Full `flutter test` after steps 1 to 6 together: 3941 passed, 28 skipped. After step 7: 3941 passed, 28 skipped.
Each commit analyzes clean and is format-clean by itself (checked by checking each out).

## Considered and left

- **D6, the Audiobookshelf screens' load boilerplate.** Six places, but each takes, keeps and closes its client differently
  (`history` keeps one across pages, `player_sheets` does nothing without an item, `abs_book` reads three things). A shared
  loader would be parameters for every difference, for about 60 lines.
- **D7, a dialog's Cancel and confirm buttons.** About 25 places. Some pop with the page's context and some with the
  dialog's, with `pop()`, `pop(false)` or `Navigator.of(context).pop()`; one widget would make them all pop the dialog's own
  route, which is not provably the same on a nested navigator. It also lands on `text_prompt.dart`, which A-01 changes.
- **D8 and the large files.** `person_screen.dart` (2,016 lines) holds two screens that share private helpers (`_missing`,
  `_WhoIsIt`, `_Parts`). Splitting needs either `part` files, which this code base does not use anywhere, or making the
  helpers public. `staging_screen.dart` and `stats_screen.dart` are one screen and its own private sheets or cards, the
  same. `library_store.dart` and `pull_sync.dart` are one job each. No file was split.
- **The messages that queue.** About 34 `showSnackBar` calls do not clear the bar first, so they wait behind the message
  standing there. Whether each should replace it is a visible change; left, and listed for the owner.
- **`serverCall` for the quiz, boards and anthologies.** They show the server's words as sent; `serverCall` translates
  and trims them. Not the same behaviour, so only the sentence switch was shared.
- **`_str` in the lookups.** Four files trim and three do not.
- **`AbsTokens.fromStored`.** Unused, but the reading half of `toJson`.
- **The four `app.grimmory_gateway.*_ago` / `just_now` tokens** are now unused in `lib/` (same words as the
  `app.abs_gateway.*` four in both languages). Left in the word files: removing them changes the generated table.

## Pictures

The gallery (`review_gallery_test.dart`, 485 tests) and `review_missing_test.dart` (5 tests, numbered from 8000) were run
at `59ae076` before the first edit and at `08218d5` after the last, into `build/review/base` and `build/review/after`.
The harness files were not edited: the time was fixed from outside, by preloading a small library
(`fixclock.so`, built from `fixclock.c` in the session scratchpad) that makes `flutter_tester` read the wall clock as
2027-01-01 10:00:00 UTC, so the status bar's clock, the greeting and every "ago" are the same in both runs.

Result: **1,499 pictures in each run, the same file names, 1,499 identical pixel for pixel, 0 different.** `findings.txt`
and the manifest (without its first column) are the same too. In both runs the same two gallery tests end in an error
after their pictures are taken ("press What's new [light]", "press App log [light]": the harness's own
`FlutterError.onError` handling); it is there at `59ae076`.

## Held-back patches

A-01, A-02, A-08 and A-17-devices each still apply to `08218d5` as they are and analyze clean once applied; no rebased
copy was needed. Reverted after the check; the worktree is clean.

## Checks at 08218d5

`dart format --output=none --set-exit-if-changed lib test`: 0 changed. `flutter analyze`: no issues.
`python3 -m unittest discover -s tools -p 'test_*.py'`: 44 tests OK. `python3 tools/check_wiki.py`: sound, 178 pages,
169 decisions. `flutter test`: 3941 passed, 28 skipped.

## Found, not fixed

No bug was found. Two things for the owner: the 34 messages that queue instead of replacing, and the four unused
Grimmory "ago" tokens.
