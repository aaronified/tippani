# App screens, second review

Reviewed on 1 January 2027 against `/home/user/ui-polish-app`, branch `claude/relaxed-hopper-15k6h7`, harness commit
`fc89f6a`. Review only: nothing under `lib/` was changed.

## Where the pictures are

- Pictures: `/home/user/ui-polish-app/build/review/gallery1` to `gallery5`. A picture's file name starts with its
  number: 1 to 1003 are in `gallery1` (the whole gallery), 2001 to 2330 in `gallery2` (Settings pages, conflicts, person
  chooser, attach, date wheel), 4000 on in `gallery3` (screens that need a fake server that answers), 5000 on in
  `gallery4` (Reading and review, Dictionaries), 6000 on in `gallery5` (person chooser again, work details form).
  `gallery2` also holds old files numbered under 2000: ignore them.
- Contact sheets, 8 pictures each: `/tmp/claude-0/s/516029722916/scratchpad/app-ui/sheets/light` (95 sheets) and
  `.../sheets/dark` (39 sheets). `.../sheets/INDEX.tsv` gives, for every picture number, its sheet, screen, state,
  variant and full file path.
- 1,450 pictures were taken; 1,064 are distinct and are on the sheets (753 light, 311 dark).
- Variants: every scenario in light and in dark; the main screens also on a small phone (360 wide), in dark at 150%
  text, and in Bengali.

In the findings, `#2034` means the picture whose file name starts with `2034`.

## Findings

Severity: high = a person cannot finish a task or is misled; medium = a visible fault on a screen people use often, or a
house rule broken; low = polish. No high findings were found. 8 medium, 14 low (A-18 added by the main session; A-19 to A-22 added by the fixing
stage from the screens captured last).

### A-01 (medium) Three ways to confirm and discard

- Screens: inline edits, Frame dialog, Which person, Attach to a work; quote form, work form, work details form; text
  prompts, date wheel, password and Pushover dialogs.
- What a person sees: a tick beside a red cross on some screens (#930, #1000, #2245, #2286); the word "Save" in the top
  bar on forms, with no cross (#2284, #2288, #6040); and Cancel / OK / Save / "Use 1897" text buttons in dialogs (#2297,
  #2307, #2136). On Account and alerts the Pushover "Save" looks ready to press with nothing typed (#2098). "Remove" is
  brown in Library folders (#773) while "Unpair" and "Forget" are red (#2092).
- Cause: `lib/screens/quote_form_screen.dart:752-758` (bar "Save"), `lib/widgets/text_prompt.dart:137-146` and
  `lib/widgets/dialogs.dart:102-108` (dialog buttons), `lib/screens/account_screen.dart:292-293` (Save enabled whenever
  not busy), `lib/screens/admin_folders_screen.dart:203-218` (Remove).
- Fix: the house rule is one tick and cross pair, the tick lit only when something changed. Give the forms and the
  dialogs the pair the chooser screens already use, arm Pushover's save only on a change, and colour every discarding
  or deleting action with the danger colour.

### A-02 (medium) A Settings row and the page it opens have different names

- Screens: Settings pages.
- What a person sees: they press one name and land on another. "Bottom tabs / Which sections show" opens "Sections"
  (#2063); "Missing details" opens "Details and duplicates" (#2025); "Duplicates" and "Checks" open "Import and checks"
  (#2026, #2027); "What it asks and when" opens "Daily review" (#2052, #5002); "Conflicts" opens "Sync conflicts"
  (#2234); "Send what is only on this phone" opens "Send library to server" (#2083); "Server address" opens "Your
  Tippani server" (#2084); "E-readers" opens "KOReader and Readest" (#2073); "Restore" opens "Backup and restore"
  (#2106); "Server" opens "Server updates" (#2107); "About and licences" opens "Licenses" (#2109).
- Cause: the hub rows have their own strings, `lib/l10n/english.g.dart:1403` and `1476-1477` (`app.hub.*`), while the
  screens keep their older titles, for example `english.g.dart:875`, `967`, `989`, `1565`, `2562`, `2574`, `7002`.
- Fix: one name per destination. Take the row's name for the page title (or the reverse) from the same string key, and
  add a check that a hub row's label equals its screen's title.

### A-03 (medium) "About and licences" is the stock licence page

- Screen: Settings, Backup, updates and help.
- What a person sees: a white page in the framework's own look, with none of the app's bar, paper or type, in the light
  and the dark theme alike, and the American spelling "Licenses" under a row spelled "licences" (#572, #593, #2109).
- Cause: `lib/screens/settings/help_page.dart:129` calls `showLicensePage`.
- Fix: an app page with `ShellAppBar` that lists `LicenseRegistry.licenses` in the app's own rows, with the row's own
  title.

### A-04 (medium) The same keys are drawn two ways, with a gap in each card

- Screens: Book and film lookups; Metadata sources; Library folders.
- What a person sees: on Book and film lookups each key is a card with "Saved" or "Not set", an empty band, then "Add"
  or "Replace" and "Clear" as text (#2075, #2076, #2190, #2295). On Metadata sources the same keys are rows with a
  pencil (#791, #2169). Library folders has the same empty band above a lone "Remove" (#578, #2119). The "Add" button
  is indented further than "Replace" in the card above it (#2190).
- Cause: `lib/screens/supplier_keys_screen.dart:150-170` builds its own card; `lib/screens/admin_sources_screen.dart:291`
  uses a row with `Ti.pencil`; `lib/screens/admin_folders_screen.dart:203-218`.
- Fix: one key row widget (name, state, pencil; clearing inside the edit) used by both screens, which also removes the
  band. This is the repo rule "one template per kind of field or control".

### A-05 (medium) Which person: the name is said twice and the choices start below the fold

- Screen: Which person is it.
- What a person sees: with a long name the bar shows it cut with "…" and the page repeats it in full as a heading
  (#2251, #2268, #2275). Three "In your library" cards come first, so on a normal phone the first person to choose
  starts two thirds down (#2241, #2266) and on a small phone or at 150% none is fully on screen (#2271, #2274, #2275).
- Cause: `lib/screens/choose_person_screen.dart:320-325` (bar title plus `onTitleCut`), `373-377` (the repeated
  heading), `167` and `378` (`_worksShown = 3` evidence cards before the list).
- Fix: put the short question "Which person?" in the bar and the name once, in full, on the page. Fold the library
  evidence into one compact line or a single card that opens, so the first candidate is on the first screen.

### A-06 (medium) Statistics: a long name beside a face wraps a word per line

- Screen: Statistics, "Most favourited person" tile.
- What a person sees: the face takes the left of the tile and a long name runs down the right one word to a line, about
  nine lines tall, stretching the row (#2034).
- Cause: `lib/screens/stats_screen.dart:1029-1032`: the picture goes above the name only when the longest word does not
  fit beside it.
- Fix: also stack when the name would take more than three lines beside the picture.

### A-07 (medium) Bengali screens carry English words

- Screens: Missing details, Daily quiz, KOReader setup, Settings headings.
- What a person sees: "নেই author (1)" and "অনুপস্থিত: Cover, Synopsis, Year" (#2330); the quiz asks about a "BOOK"
  (#363); "KOREADER সেটআপ" in capitals beside Bengali (#834); section headings that rely on capitals in English are
  12sp small print in Bengali, which has no capitals (#2196, #2199).
- Cause: `lib/screens/metadata_tools_screen.dart:425-429` and `492-493` print the server's gap names as they arrive;
  `lib/screens/quiz_screen.dart:322-323` and `380` upper-case the server's noun; `lib/widgets/section_heading.dart:5-12`
  (used at `lib/screens/prefs_widgets.dart:93`).
- Fix: map gap names and the quiz's kind through the string table; give the section heading a larger size or a weight
  change when the script has no capitals. The thin Bengali weight in the pictures may be the harness font, so check the
  weight on a phone.

### A-08 (medium) Library on a small phone shows about one card

- Screens: Library, Home search, catalogue lists.
- What a person sees: bar, search box, two chip rows and the count row fill the screen and leave one card, less at 150%
  (#030, #040, #031, #041). The "+" button sits over the cards' chevrons and right-hand controls (#002, #027, #401,
  #402, #657).
- Cause: `lib/screens/library_screen.dart:945-960` (`_pinned`, used at 753 and 922) keeps every filter row pinned;
  `lib/screens/library_screen.dart:906` and `lib/app.dart:554` place the button with `FloatingButton.location`.
- Fix: let the chip rows scroll away with the list and keep only the search box pinned; give list rows end padding
  equal to the button's width, or move the row's control to the start side where the button floats.

### A-09 (low) "Needs a newer server" is a dead end

- Screens: KOReader setup, Audiobookshelf, Grimmory, Speech models, Offer translation row.
- What a person sees: one sentence on an empty page and no way on (#830); in Server admin the "Offer translation" row
  is grey with "Update your Tippani server to 3.14 or newer" (#2217).
- Cause: `lib/screens/koreader_setup_screen.dart:121-134`, `lib/screens/abs_gateway_screen.dart:429`,
  `lib/screens/grimmory_gateway_screen.dart:563`, `lib/screens/speech_models_admin_screen.dart:268`.
- Fix: one shared "needs a newer server" state with a button to Server updates for an admin, and the plain sentence
  for everyone else.

### A-10 (low) Work page: icon-only format tiles, one of them dead

- Screen: Work page, beside Status.
- What a person sees: small tiles with a glyph and a tick badge and no words; pressing the quotes tile does nothing,
  and its name shows only on a long press (#100, #922, #950).
- Cause: `lib/screens/listen/work_formats.dart:203-211`.
- Fix: make the quotes tile jump to the quotes list, or draw it as a fact (a `Tally`) and not as a button.

### A-11 (low) Continue listening: a long title runs eight lines under the cover

- Screen: Home.
- What a person sees: a long title set in a narrow column under a 96px cover, about eight lines, with empty space to
  its right (#001, #399, #640).
- Cause: `lib/screens/listen/continue_row.dart:127-153` (`_tileWidth`).
- Fix: when only one or two books are in the row, lay the tile out cover left and title right at full width.

### A-12 (low) Quote sheet: the author's pencil is always grey

- Screen: Quote sheet.
- What a person sees: a greyed pencil beside Author that never edits and only explains why when pressed (#194, #659).
- Cause: `lib/screens/quote_screen.dart:584-588`.
- Fix: drop the pencil and put the reason in the row's sub-line, or make the press open the work's author field.

### A-13 (low) Text cut with "…" where the reader reads

- Screens: Home and board quote cards, player, Which person.
- What a person sees: the work and meta line under a quote ends in "…" (#002, #057); the player's author line ends in
  "…" (#380); the chooser's bar title (see A-05).
- Cause: `lib/screens/quote_card.dart:130-131`; the player's author text in `lib/screens/player_screen.dart` (line not
  traced).
- Fix: wrap to a second line or use the edge-fade scroller the chips use.

### A-14 (low) Date field: a label of "Year" and silent loss of what was typed

- Screens: quote form, work form.
- What a person sees: a field called "Year" whose hint asks for "DD/MM/YYYY, MM/YYYY or YYYY" (#2303). Typing
  "31 2 1897" leaves "3121897" with no error; "May 1897" and "sometime" lose their letters without a word (#2305,
  #2306).
- Cause: `lib/widgets/date_field.dart:320-332` (`_dateInput` keeps digits and `/ - .` only).
- Fix: call the field "Date", treat a space as a divider, and show the field's error line when what is left is not a
  date.

### A-15 (low) Labels sit in two places inside one form

- Screens: Audiobookshelf and Grimmory sign-in, Account and alerts.
- What a person sees: "Username" rests inside its box while "Password" below it sits on the border (#4017, #4020); the
  Pushover user key uses a placeholder while the token beside it uses a label on the border (#2098).
- Cause: `lib/widgets/dialogs.dart:66-68` (`PasswordField` sets `FloatingLabelBehavior.always`, for the eye button);
  other fields take the default in `lib/widgets/app_field.dart:125`.
- Fix: one behaviour for all fields in a form: label on the border always, as the password field needs it.

### A-16 (low) Small wording and empty-value faults

- Sync conflicts prints "Phone:" with nothing after it when the phone's value is empty (#2230, #2234);
  `lib/screens/conflicts_screen.dart:162`. Print "(empty)", as What the web says does.
- Settings search: "my car forgets where I was" finds nothing, while "Car buttons" is one of the suggested problems
  (#2009). Add the synonyms to that entry's search terms.
- Search placeholders wrap to two lines at 150% text (#638, #639). Shorten the placeholder or let it clip with a fade.
- Work sheet: a three-line note "Anything without a pencil…" and a "Description / not said" row (#950). The house rule
  says the absence of a thing is not worth a sentence.

### A-17 (low) Offline pages differ in how they say it

- Screens: Paired devices, Server log.
- What a person sees: Paired devices prints a red sentence at the top left of an empty page (#2218); Server log prints
  a red sentence centred under its filters (#2219); neither offers "Try again", while Connections and Server and sync
  have a "Check again" row (#2215).
- Cause: `lib/screens/devices_screen.dart:145`, `lib/harness/server_log_screen.dart:253` (both a bare `ErrorLine`).
- Fix: one error state widget with the sentence and a retry button, used by both.

### A-18 (low) Text characters used as glyphs (added by the main session)

- Screens: Home.
- What a person sees: "All caught up ✓" and "★ 2" beside Favourites: a character from the font stands where the app's
  own icon belongs (#002, #003).
- Cause: `lib/l10n/english.g.dart:1056` (`app.dashboard.all_caught_up`), `lib/screens/dashboard_screen.dart:487`.
- Fix: draw the app's icon (a count uses the shared tally), and drop the character from the app's own strings. Strings
  shared with the web stay as they are.

### A-19 (low) Grimmory "Turn off" sheet is built unlike the other sheets

- Screen: Grimmory, Turn off (faster reading).
- What a person sees: no drag handle, a small title, and the filled "Turn off" on the left with "Cancel" to its right;
  every other sheet has the handle, a large title, and Cancel then the action at the end (#7201, against #7010).
  "Turn off and remove the login" deletes a database login and its button is the ordinary accent colour.
- Cause: `lib/screens/grimmory_gateway_screen.dart:400-407` (no `showDragHandle`), `971-973` (`titleMedium`),
  `1021-1043` (the buttons in a `Wrap`, action first).
- Fix: the handle, the large title, and the foot the other sheets use; the danger colour while the login is removed.

### A-20 (low) Import review: the selection bar hides its worded actions off the edge

- Screen: Pending import, with rows ticked.
- What a person sees: six colour dots and two hearts fill the row; "Edit fields", "Locations" and "Move to..." are
  off the right edge (#7009, #7101, #7124). On a small phone a sliver of them shows (#7022).
- Cause: `lib/screens/staging_screen.dart:988-1027`: one sideways scroller, colours first.
- Fix: put the three worded actions first, so the run of dots is what meets the fade.

### A-21 (low) Import review, Move to: the library list stops mid-line

- Screen: Pending import, Move to.
- What a person sees: the list of works ends in the middle of a row, with a rule and "Or merge into another group"
  straight under it and no fade; at 150% text one and a half works show (#7014, #7106, #7122).
- Cause: `lib/screens/staging_screen.dart:1639-1664`: a fixed-height `ListView` inside the sheet's own scroller, with
  no `VerticalEdgeFade`.
- Fix: wrap the list in the vertical edge fade the sheet itself uses.

### A-22 (low) Small wording faults on the newly captured screens

- The character sheet over a passage prints "No description yet." (#7035, #7041); the absence of a thing is not worth
  a sentence. `lib/screens/quote_context_screen.dart` (`app.context.no_description`).
- Shift locations: the six operations are lower case ("add", "subtract", "set to") while every other chip in the app
  starts with a capital (#7012). `lib/screens/staging_screen.dart:1497-1535`.
- The cast row and IMDb dialogs end in worded Cancel / Save / Fetch (#7127, #7129): part of A-01.

## Checked and dropped (harness, fixture or by design)

- Blank cover slots, and "Could not read…" on Audiobookshelf, Grimmory and Speech models in `gallery1`: the first fake
  server has no such routes. `gallery3` has those screens with answers.
- Red error pictures for Dictionaries and "What it asks and when" in `gallery2` (#2054 and neighbours): the rig had no
  dictionary service. Fixed in the rig; use #5002, #5004, #5011.
- Work details form showing "not synced" in `gallery2` (#2317 to #2321): the fixture work had no server id. Fixed; use
  #6040 to #6044.
- Picture viewer, share and link presses: no image or platform plugin in a widget test.
- Grimmory's second "1,204 books linked, 37 missing" line and the English note on What the web says in Bengali: text
  the fixture supplies.
- Frame dialog tick lit on opening: a new picture is a change (`lib/people/frame_dialog.dart:113`).
- Right-to-left quotes with the bar and pencil on the other side: intended (`lib/screens/quote_screen.dart:441-443`).
- Dark theme: no contrast fault found that the light theme does not share.
- App colours, the folder browser, the staged quote's Trim sheet, and the picture viewer with a picture (#7001 to
  #7008, #7054 to #7056, #7152): nothing found. A 200-character title is cut with "…" in the viewer's bar (#7148),
  where the picture, not the name, is what the reader came for.

## Coverage

115 screens, sheets and dialogs were listed from `lib/`: 97 public screen, page and tab classes and 18 private sheets,
dialogs and inner screens. 114 were captured (105 in the review, 9 more in the fixing stage).

| Screen | Captured | Note |
|---|---|---|
| HomeScreen, DashboardScreen, LibraryScreen, FilteredQuotesScreen, WorkFilterSheet | yes | light, dark, small, 150%, Bengali; empty library too |
| WorkScreen, WorkStackScreen, WorkReadScreen, WorkSourceScreen, WorkFormScreen, WorkDetailsFormScreen | yes | details form in `gallery5` |
| QuoteScreen, QuoteFormScreen, QuoteContextScreen, CaptureScreen, VoiceScreen, ShareScreen, AttachQuoteScreen | yes | |
| CharacterScreen, PersonScreen, PeopleConsoleScreen, PeopleTab, ChoosePersonScreen, FrameDialog, AdjustScreen, _FaceDialog | yes | chooser: loading, one, three, eight namesakes, long names, none, failure |
| BoardsScreen, BoardsTab, BoardScreen, AnthologiesScreen, AnthologyScreen, RemovedScreen | yes | |
| QuizScreen, ReviewPrefsScreen, HistoryScreen, StatsScreen, SavedWordsScreen, DictionariesScreen, DictionarySheet | yes | |
| PlayerScreen and _BookmarksSheet, _ChaptersSheet, _SleepSheet, _SpeedSheet, _SettingsSheet, _QuoteSheet | yes | |
| AbsBrowseScreen, AbsBookScreen, BookmarkPortionScreen, ClipsPage, DownloadsTab, ListenSettingsScreen, ReadAloudSettingsScreen | yes | |
| SettingsScreen (hub, search), PrefPage and the 22 settings pages (LibraryToolsPage, ReadingReviewPage, LookPage, ConnectionsPage, ServerSyncPage, DisconnectPage, BackupHelpPage, SectionsScreen, CreditNamesScreen, TypefacesScreen, ColoursScreen, MaterialsScreen) | yes | paired, not paired, not an admin, offline |
| ConnectScreen, PairScreen, SyncScreen, ConflictsScreen, DevicesScreen, AccountScreen, _PasswordDialog | yes | conflicts empty and with three |
| StagingScreen, ImportsTab, ChecksScreen, CorrectionsTab, DuplicatesTab, LocatorsTab, SeriesTab, MetadataToolsScreen, FillScreen, TagsScreen, BinScreen, SourceFilesScreen | yes | |
| CoverSearchScreen, ReverifyReviewScreen, "Which one is it" | yes | `gallery3` |
| AbsGatewayScreen, GrimmoryGatewayScreen, SpeechModelsAdminScreen, KoreaderSetupScreen, SupplierKeysScreen | yes | connected and not, `gallery3` |
| AdminScreen, AdminUsersScreen, AdminFoldersScreen, AdminJobsScreen, AdminSourcesScreen, AdminBackupScreen, AdminUpdateScreen, _UpdateDialog, BackupScreen, ServerLogScreen, LogScreen, SpeechCheckScreen, ChangelogScreen, LicensePage | yes | |
| Date wheel and date field | yes | |
| ThemeColoursScreen | yes | `gallery6`, #7001 to #7008 |
| _FieldsSheet, _ShiftSheet, _MoveSheet (staging) | yes | `gallery6`, #7101 to #7124, from the selection bar |
| _TrimSheet (staging) | no | the staged quote's sheet opened (#7033, #7118) but the fixture quote on screen has one sentence, so "Trim to sentences" is not offered; covered by `test/library/checks_screens_test.dart` |
| _CharacterSheet (quote context) | yes | #7035, #7036, #7041, #7045, over a passage the scenario supplies |
| _CastRowDialog, _ImdbDialog (work details) | yes | #7127 to #7140 |
| _BrowseScreen (source files) | yes | #7054 to #7056 |
| _TurnOffSheet (Grimmory) | yes | #7201, #7205 |
| Picture viewer with a picture | yes | #7152, #7154: a local file; the other sizes were photographed before the decode finished |

The pictures numbered 7000 on are in `build/review/gallery6`; their sheets are in
`/tmp/claude-0/s/516029722916/scratchpad/app-ui/sheets6` and `sheets6b`.

## Not checked

- Anything with the keyboard up: the test binding draws no soft keyboard, so "hidden behind the keyboard" is unchecked.
- Motion, haptics, snackbar timing, pull to refresh, and real loading spinners beyond the chooser's.
- Real covers and portraits: the gallery uses a handful of local images, so cover crops and face circles on real art
  are unchecked.
- Adjust photo's "Use this" looked unreadable in #445 and #449; the picture is probably taken mid-press, and it needs a
  look on a phone.
- Whether the row a Settings search lands on is lit: the picture is taken after any flash.
- Bengali font weight: the harness merges Bengali glyphs into Inter, so weight and line height may differ on a phone.
- Tablet and landscape sizes.

## Status after the fix pass

| Finding | Outcome |
|---|---|
| A-01 | Pushover Save fixed (9229720). The owner approved the test lines changing; the quote, work and work details forms and every `askText` dialog end in the tick and the cross (27489e9, ADR-0170, which refines ADR-0132); the details form's tick lights only on a change. After the owner approved their test lines changing, a cast row, the IMDb link, a board, changing a password, a backup's password and the date wheel end in the pair too (c198982, `DialogKeys`): the tick keeps the button's words as its name and lights once there is something to keep. Still in words, outside the five kinds: the other dialogs and sheets that ask for a value, which ADR-0170 lists under "Not done". |
| A-02 | Fixed (ca4581c); the last three pairs after the owner approved their test lines changing (1ccb5a7): the pages are "E-readers" and "This phone’s log", and the row "Waiting for approval" is "Pending import". |
| A-03 | Fixed (ca4581c). |
| A-04 | Fixed (4b5142e). |
| A-05 | Fixed (1deba5a). |
| A-06 | Fixed (4a10f82). |
| A-07 | Fixed (f71841b). The gap-name claim was wrong: `lib/metadata/metadata_service.dart:232-244` reads the string table. |
| A-08 | Quotes board fixed (630d4a6, ADR-0171, which refines ADR-0121). The Library and catalogue shelves needed nothing: their chip rows and count are rows of the list and already scroll away (picture 0034); the finding was wrong to call them pinned. At the top of a list they still stand above the first card. The + button over rows is by design (`PageFoot.of(withButton:)`). |
| A-09 | Fixed (522df86). |
| A-10 | Fixed (3be73a4): the quotes tile is flat. It was not dead: a tap shows its tooltip. |
| A-11 | Fixed (83b4b8e) for a row of one book. With two or more, a long title's tile already widens to twice the cover (`continue_row.dart`, `_tileWidth`). |
| A-12 | Left as it is, for the owner: the grey pencil with its reason is pinned by `test/library/quote_screen_test.dart:374-386`. |
| A-13 | Fixed (3808263): the card title takes a second line and the player's author line scrolls. After the owner approved the boards test changing, the card's work title and the line under it are written whole at normal text (bbfb875); `test/screens/boards_cards_test.dart` now asks for every letter of the occasion. |
| A-14 | Space as a divider fixed (59ae076). After the owner approved the test lines changing (a9906d7): a work's date box and its row on the work page are called "Date" (a box that takes only a year is still "Year"), and when letters are typed or pasted the box says under itself that only figures and the dividers can be typed, until something it takes is typed. Letters are still refused, as the owner asked. Found on checking: a pasted "10 November 1938" became 10/1938 and saved as October, from the space divider; where something is left out, spaces are no longer dividers (6905305). The rating then showed the same for a date typed key by key, and "5 May 18" pasted kept as year 518: a worded text with two groups of figures is now not taken (13bfef7). |
| A-15 | Fixed (87f712b). |
| A-16 | Nothing changed. Real conflicts print "(none)" for an empty side (`lib/sync/pull_sync.dart:1754-1755`); the empty "Phone:" was the gallery's fake. Settings search matches every word typed, so a sentence finds nothing by design. "not said" and the two-line hint at large text are pinned or deliberate. |
| A-17 | Server log fixed (49642d6). Paired devices fixed (e9b3ed3) after the owner approved the `retries: false` flag going: a first read that fails shows the problem state with Try again. |
| A-18 | Fixed (f09d3d5). |
| A-19 | Fixed (2599f84). |
| A-20, A-21 | Fixed (aed003f). |
| A-22 | Shift chips fixed (aed003f). "No description yet." stays: the sheet would be blank without it and `test/library/quote_context_test.dart:622` expects it. |
