# App findings: verification (main session)

Method: every finding compared with its first cited picture; doubtful ones re-rendered with a longer wait and/or checked against
the code. A finding not listed here is **confirmed** and gets filed.

## Rejected (not filed)

| Finding | Why |
|---|---|
| A-008 | Covers draw after a longer wait (capture timing). |
| A-013 | By design: a greyed pencil says why when pressed (`PencilKey.whyNot`). A-140 covers the wording. |
| A-082 | Harness: `DictionaryService.instance` is unset in the fake harness. |
| A-083 | Caught mid-animation; renders correctly. |
| A-089 | Picture draws after a longer wait. |
| A-115 | By design: with no server preferences the look is plain; a paired phone caches them. |
| A-136 | Harness pushed `WorkScreen` as a page; the app opens it as a sheet with `useSafeArea`. |
| A-148 | The fake import service returns fixed data. |

## Changed

| Finding | Change |
|---|---|
| A-001 | Low, not high: 0.16 px overflow in `lib/theme/top_bar.dart`; stripes show only in debug builds. |
| A-057 | Keep only "this book's" said of a film; the "Use this time" case is fake data. |
| A-084 | Keep the edge and slider points. |
| A-138 | Only the pill-shaped tick at 150% text; the grey tick was mid-animation, and an armed tick on a new picture is correct. |
| A-146 | Same as A-014; filed once. |
| A-147 | Cause confirmed: several `showModalBottomSheet(isScrollControlled: true)` calls lack `useSafeArea` (e.g. `lib/screens/staging_screen.dart`). |
| A-151 | Keep only the lit "Nothing ticked" floating button (`lib/screens/metadata_tools_screen.dart`); the bare list is test data. |

## Count

154 reported, 8 rejected, 1 merged, 145 to file.
