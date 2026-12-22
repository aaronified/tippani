# App UI findings (screenshots only)

Reviewed through sheet: 201

### A-001 [high] Top bar overflows with debug hazard stripes at 150% text
- Pictures: #57, #73, #144, #159, #160, #241, #242, #258, #300, #301, #302, #311, #321, #386, #400, #447, #603, #612, #618, #628, #635, #641, #646, #657, #663, #670, #677, #684, #690, #695, #711, #717, #722, #727, #732, #764, #770, #778, #782, #790
- Screen: every page with the standard top bar (Board, Anthology, Reading, Add/Edit work and quote, Share, Import and checks, Import review); on Share it covers the subtitle, text 150%
- What is wrong: a yellow/black hazard stripe with a red overflow message runs along the bottom edge of the top bar; the bar's content is taller than the bar.
- Expected: the bar grows, or the title fits, at large text; no overflow.
- Confidence: high

### A-002 [high] Era histogram labels in Filters are unreadably small and cut
- Pictures: #37, #41
- Screen: Library > Filters > Era
- What is wrong: axis labels are each shrunk separately: "1800s" is about 8px, but "Medieval (500–1499)" and "2000–3099" are about 4px, and "Early modern (1500–" loses its end entirely. Labels three lines tall also lift those bars and their counts off the common baseline (first three bars sit higher than the rest).
- Expected: one legible label size, no truncated range, all bars on one baseline (scroll sideways or shorten labels).
- Confidence: high

### A-003 [medium] Rating stars overlap each other at 150% text
- Pictures: #46, #95, #96, #760
- Screen: Work sheet over the Library
- What is wrong: the five outline stars grow but their spacing does not, so they overlap into a tangled zigzag and touch the Status chip below.
- Expected: stars keep a gap at every text size.
- Confidence: high

### A-004 [medium] Shelf controls take three rows with three chip heights and push books off the first screen
- Pictures: #29, #33, #34, #35, #26, #27, #19
- Screen: Library
- What is wrong: Sort/Group (about 28px tall), layer button (38px circle), preset cards (50px), Filters/File type (37px) stack in three separate sideways-scrolling rows under a two-row top bar. On the small phone only one book card is visible, half covered by "Add a book".
- Expected: fewer rows, one chip height; the books are what the reader came for.
- Confidence: high

### A-005 [low] Shelf control rows start left of the cards and count
- Pictures: #29, #33, #19
- Screen: Library
- What is wrong: the chip rows start about 3px left of the search field, count and cards.
- Expected: one left edge.
- Confidence: medium

### A-006 [medium] The A–Z rail skips letters on a small phone and disagrees with the sort order
- Pictures: #26, #34 (missing letters); #29, #33, #36 (order)
- Screen: Library
- What is wrong: on 360x640 the rail prints only "A S" or "A H S Z" although more letters exist, with nothing to show letters were dropped. Everywhere, "#" sits at the bottom of the rail while the "#" and "<" titles are at the top of the list. The rail is also jammed against the screen edge with tiny letters.
- Expected: all letters (or a dot for the skipped ones), "#" where those titles are.
- Confidence: medium

### A-007 [medium] Bengali interface leaves many visible strings in English
- Pictures: #7, #18, #28, #36, #58, #540, #548, #559, #584
- Screen: Home, Library, Board (Bengali); more screens listed in later findings
- What is wrong: Home: date "TUESDAY 22 DECEMBER", "Good evening, reviewer", "Keep the line, and the book keeps you.", "11,034 quotes", "2 lines", "1,234 imported quotes wait for your approval". Library: "93 books", "58 books", kind labels "BOOK" / "OTHER". Board: "0 quotes".
- Expected: fully translated, counts included.
- Confidence: high

### A-008 [medium] Covers show as an empty hole with only the shelf strip
- Pictures: #21, #23, #30, #32
- Screen: Library
- What is wrong: some cards (পথের পাঁচালী, Dracula 1897, A Tale of Two Cities, Pneumono…) have a blank cover slot with a coloured line at the bottom, while others without art get a lettered block. Possibly a picture still loading.
- Expected: the lettered placeholder until the cover arrives.
- Confidence: low (may be capture timing)

### A-009 [low] "Quotes 1" reads backwards beside "No quotes yet" and "Quotes only"
- Pictures: #21, #23, #30, #31, #39
- Screen: Library cards
- What is wrong: the badge says "Quotes 1" where the app elsewhere says "0 quotes", "11,034 quotes".
- Expected: "1 quote".
- Confidence: high

### A-010 [medium] "Nothing matches. Try fewer words." after a one-word search
- Pictures: #20, #25, #40
- Screen: Library search, no results
- What is wrong: the advice does not fit a one-word query, and the search ran in the Library only, without saying so or offering the other boards or quotes, though Home invites "Search words and names".
- Expected: name the query and the place searched; offer a way on.
- Confidence: medium

### A-011 [medium] Work sheet chrome differs from every other sheet
- Pictures: #42, #43, #44, #45, #46, #47 vs #8, #37
- Screen: Work sheet over the Library
- What is wrong: square top corners where the Filters and Add sheets are rounded, a pale handle where theirs is dark, and a tinted header band ending in a hard horizontal seam against a flat body.
- Expected: one sheet shape and handle; no seam.
- Confidence: high

### A-012 [low] "not said" repeated down every row of an empty work
- Pictures: #42, #43, #44, #46, #47
- Screen: Work sheet, Details
- What is wrong: ten rows in a row print italic "not said"; the phrase is odd for Pages or ISBN, and the absence is repeated in every row.
- Expected: a quiet dash or "Add", or fold empty rows.
- Confidence: medium

### A-013 [medium] Some edit pencils are faded with no reason given
- Pictures: #42, #43, #44, #45, #46, #47
- Screen: Work sheet, Details
- What is wrong: the pencils for Description, Subtitle, Series, Series #, Publisher, Pages, ISBN and Genres are nearly invisible while Title, Year and Language are dark. Nothing explains why. The disabled "Shelf" button (#43) is likewise unexplained.
- Expected: hide what cannot be edited or say why.
- Confidence: high

### A-014 [medium] An empty board offers no way to add to it
- Pictures: #49, #50, #51, #52, #53, #54, #55, #56, #57, #58
- Screen: Board, empty
- What is wrong: the text tells the reader to "File a standalone quote on it from the quote form" but there is no button on the screen, the lower two-thirds is empty, and "0 quotes" repeats the headline. No search on this board either, unlike the other boards; it does show a Sort button for nothing.
- Expected: an "Add a quote" button here, filed on this board.
- Confidence: high

### A-015 [low] Overflow menu uses a different glyph on boards
- Pictures: #49-#58 (three lines) vs #59-#64 (three dots)
- Screen: Board vs Anthology top bars
- What is wrong: the last button in the same bar is a three-line glyph on one and three dots on the other.
- Expected: one glyph if both open a menu; if the lines are a density control, a clearer picture.
- Confidence: low

### A-016 [low] Anthology says its title twice and spends a quarter of the screen on it
- Pictures: #59, #63, #64
- Screen: Anthology without a cover
- What is wrong: a flat 200–270px block repeats the title printed in the bar just above it; its corners are tighter than the passage cards'.
- Expected: smaller block or none without a cover; same radius as cards.
- Confidence: medium

### A-017 [low] Home section headings come in two styles, with uneven gaps
- Pictures: #1, #2, #3, #4, #5, #6
- Screen: Home
- What is wrong: "Continue listening" is a sentence-case dark heading while "ON THIS DAY" and "FAVOURITES" are small accent capitals with a count. The heading sits about 8px under the stat cards, yet about 35px of empty space follows the row.
- Expected: one heading style and rhythm.
- Confidence: high

### A-018 [medium] Listening title broken mid-word at 150% text
- Pictures: #6, #524, #525, #538, #547, #582
- Screen: Home, Continue listening
- What is wrong: the caption reads "The Extrao / rdinarily …".
- Expected: break between words or ellipsis.
- Confidence: high

### A-019 [low] The import banner is drawn two ways
- Pictures: #1, #4 vs #11, #15
- Screen: Home and Import and checks
- What is wrong: the same "1,234 imported quotes wait for your approval" banner has an archive-box glyph and text "Review" on Home, an inbox glyph and filled "Review" button on Import. The tab badge beside it prints "1234" without the comma.
- Expected: one banner, one number format.
- Confidence: high

### A-020 [low] "No tags" on every quote card
- Pictures: #2, #3
- Screen: Home quote cards
- What is wrong: untagged cards each state "No tags".
- Expected: leave it empty, or an add-tag action.
- Confidence: medium

### A-021 [medium] Check badge on the quote-count chip breaks at 150% text
- Pictures: #95, #96, #760
- Screen: Work sheet
- What is wrong: the tick inside the small round badge grows past its circle and is drawn cut and off centre. At normal size (#75, #81, #82) the badge overhangs the chip and hides part of its corner, and nothing says what the tick means.
- Expected: badge scales with its glyph; its meaning is clear.
- Confidence: high

### A-022 [low] The quote count is printed three times on one page, in two formats
- Pictures: #75, #78, #90, #110
- Screen: Work sheet
- What is wrong: chip "29", button "Read 29 quotes", then "29 quotes · 3 chapters · 2 favourites", with "2 favourites" also a separate line. #110 shows chip "10000" beside "Read 10,000 quotes". The count chip is also visibly taller than the status chip next to it.
- Expected: say it once; one number format; equal chip heights.
- Confidence: high

### A-023 [medium] "Delete this work" sits in the middle of the page, above the quotes
- Pictures: #43, #78, #120
- Screen: Work sheet
- What is wrong: Shelf, Share and a red Delete button come between Characters and the list of quotes, so the reader must scroll past all metadata and Delete to reach the quotes. The buttons wrap with a 15px side gap but an 8px row gap.
- Expected: quotes higher; destructive action last or in a menu.
- Confidence: high

### A-024 [low] Favourite is a heart on works and a star on quotes
- Pictures: #75, #90 (heart, and a star beside "2 favourites"), #163 (star)
- Screen: Work sheet, Quote sheet
- What is wrong: two glyphs for the same idea, both on one page; the star also draws the rating row just above.
- Expected: one glyph for favourite, distinct from rating.
- Confidence: medium

### A-025 [low] Multi-line values align two different ways in Details
- Pictures: #76, #77
- Screen: Work sheet, Details
- What is wrong: long Title, Subtitle and Publisher drop below the label, left aligned; long Genres stay in a narrow right-aligned ragged column beside the label.
- Expected: one treatment for long values.
- Confidence: high

### A-026 [low] Filter and sort chips in the work's quote list have unequal heights
- Pictures: #78
- Screen: Work sheet, quote list
- What is wrong: "Position ↓" is about 37px tall, "Chapter" beside it about 28px. Neither says it is a sort or a grouping.
- Expected: equal chips, labelled as on the Library ("Sort: …", "Group: …").
- Confidence: high

### A-027 [low] Wrapped chips have row gaps twice the column gaps
- Pictures: #37, #41, #66, #70, #157, #158, #159, #160
- Screen: Filters sheet, Fill from, work form
- What is wrong: chips sit 8px apart sideways but about 17–25px apart vertically, so wrapped groups look like separate rows.
- Expected: equal gaps.
- Confidence: high

### A-028 [low] Work kind picker changes control on small phones and large text
- Pictures: #157, #158, #159, #160 vs #146, #150
- Screen: Add/Edit work
- What is wrong: the joined five-part switch turns into loose chips with "Other" alone on a second row.
- Expected: one control; let it scroll or shrink its padding.
- Confidence: medium

### A-029 [medium] Edit form shows a raw language code
- Pictures: #147, #154 vs #81
- Screen: Edit work
- What is wrong: Language reads "bn" in the form while the work page says "Bengali".
- Expected: the language name, ideally a picker.
- Confidence: high

### A-030 [medium] Reading controls sit on a flat panel with a hard edge; text is cut against it
- Pictures: #136, #137, #138, #139, #140, #143, #145
- Screen: Reading a work's quotes (light)
- What is wrong: the size slider and chips sit on a flat pink rectangle ending in a straight seam against the woven page, under a floating rounded top bar. Quotes scrolling beneath are sliced mid-letter at the seam (#137 top) with no fade. The bar and panel read as two pieces.
- Expected: one bar unit with the controls in it, or a panel on the page's own texture with a fade.
- Confidence: high

### A-031 [low] Page positions print as bare numbers
- Pictures: #138, #139, #142 vs #137
- Screen: Reading a work's quotes
- What is wrong: under each quote is just "999" or "1000", while another book shows "p. 99999".
- Expected: always say what the number is.
- Confidence: medium

### A-032 [medium] Bengali: work pages and forms partly English, and two words for "quote"
- Pictures: #97, #98, #135, #161, #162, #28, #36, #696, #761
- Screen: Work sheet, series stack, Add/Edit work
- What is wrong: "Read 29 quotes", "2 favourites", "Book", "Bengali" (language), "BOOK", the whole Book/Film/Show/Game/Other switch and the "Author" field stay in English. Quotes are উক্তি in buttons but উদ্ধৃতি on cards ("এখনও কোনও উদ্ধৃতি নেই").
- Expected: translated, one term.
- Confidence: high

### A-033 [low] A status outside the known list shows its raw key
- Pictures: #121
- Screen: Work sheet
- What is wrong: the chip reads "want-to-read-later", uncapitalised and hyphenated beside "Finished", "Paused".
- Expected: a readable label even for an unknown status.
- Confidence: medium

### A-034 [low] Status chip is a very small target
- Pictures: #42, #75, #113-#121
- Screen: Work sheet
- What is wrong: the chip that sets the reading status is about 20px tall, directly under the star row; amber "Paused" on tan (#117) is also weak contrast.
- Expected: same height as other chips; stronger text.
- Confidence: medium

### A-035 [high] The Share button's label breaks into pieces
- Pictures: #257 ("Shar / e"), #258 ("Sh / ar / e")
- Screen: Share a quote, small phone and 150% text
- What is wrong: the main button's word is broken mid-word over two and three lines, and at 150% it swells into a blob taller than Copy and Save.
- Expected: "Share" on one line always; shrink padding or stack the buttons.
- Confidence: high

### A-036 [medium] Save is lit when nothing has changed or been typed on the quote form
- Pictures: #9, #10, #13, #14, #223, #225, #227, #229, #231, #233, #235, #236, #237, #238, #240 vs #146-#150, #153-#155
- Screen: Add a quote / Edit quote vs Add/Edit work
- What is wrong: Save is in full accent on an empty new quote and an untouched edit, while the work form greys it out in the same state.
- Expected: Save arms only when there is something to save, on both.
- Confidence: high

### A-037 [medium] A long quote buries every action under it
- Pictures: #163, #164, #165, #166, #167, #168, #182, #183, #186, #189, #192
- Screen: Quote sheet
- What is wrong: a long quote is shown in full with Copy, Share, Read aloud, note and source below, screens away. Notes and tags on the same page fold with "Show more"; the quote does not.
- Expected: actions fixed or in the header, or fold the quote too.
- Confidence: high

### A-038 [medium] Author block on the quote sheet: label touches the chips, pencil stranded
- Pictures: #169, #170, #171, #173-#177, #180, #181, #185, #187, #188, #190, #191, #195, #198-#209 (book quotes), #218-#222
- Screen: Quote sheet
- What is wrong: "AUTHOR" sits directly on the chips (0–2px) while "CHARACTER" has about 12px. The author pencil is faded and, with several authors, falls alone onto a row of its own, indented from the edge, leaving a hole above the buttons.
- Expected: equal label gaps; pencil beside the label, or absent when it cannot be used.
- Confidence: high

### A-039 [low] A quote's speaker has three names
- Pictures: #170 ("Character: William Shakespeare"), #209 ("Speaker"), #233 ("Who said it")
- Screen: Quote sheet, quote form
- What is wrong: the same field is Character, Speaker or Who said it. "Character" is wrong for a real person, and an empty one says "No one".
- Expected: one name; empty state such as "Not set".
- Confidence: medium

### A-040 [low] "Your note" then "Note"
- Pictures: #171, #173, #177, #209, #217
- Screen: Quote sheet
- What is wrong: section heading "YOUR NOTE" holds one row labelled "Note".
- Expected: say it once.
- Confidence: high

### A-041 [low] A film's row wears a book glyph
- Pictures: #204
- Screen: Quote sheet, From
- What is wrong: "The General", a film (#124), is shown with the book icon. No cover is shown although the work has one.
- Expected: the film glyph used elsewhere, or its poster.
- Confidence: high

### A-042 [low] Right-to-left quotes keep the colour bar on the left
- Pictures: #173, #174, #184, #187, #190, #193 (also #61)
- Screen: Quote sheet, Anthology
- What is wrong: Arabic and Hebrew text starts at the right but the coloured bar stays at the left, away from the text's start; at 150% the edit pencil nearly touches the first word (#190).
- Expected: bar on the start side of the text.
- Confidence: medium

### A-043 [low] Colour chips in the quote form have no heading
- Pictures: #9, #223-#234
- Screen: Add/Edit quote
- What is wrong: "Default", "Funny", "Inspirational" chips follow Tags with no label, reading as tag suggestions. The quote sheet calls this "Colour". "Meta" appears only when it is the chosen one (#234).
- Expected: a "Colour" label; same list each time.
- Confidence: medium

### A-044 [low] Language and date fields show raw codes in the quote form
- Pictures: #227, #228 ("ar"), #229 ("1913-11", shown elsewhere as "November 1913")
- Screen: Edit quote
- What is wrong: machine formats where the reading page shows words; no hint of the format wanted.
- Expected: language name; a date hint or picker.
- Confidence: medium

### A-045 [low] Long quote field gives no sign that it scrolls
- Pictures: #223, #233, #236
- Screen: Edit quote
- What is wrong: the ten-line box ends mid-sentence with no fade or scrollbar.
- Expected: a fade at the edge, as elsewhere.
- Confidence: medium

### A-046 [medium] Share screen uses its own chrome
- Pictures: #246-#259
- Screen: Share a quote / many quotes
- What is wrong: format chips are square-cornered and the selected one loses its outline and shows a clipped shadow at its corners, while every other screen has pill chips. The bottom button bar is a flat strip with a hard line across the woven page. "Quote colour" is an unexplained lone button giving no on/off state. The title bar's subtitle nearly touches the bar's bottom edge.
- Expected: the app's chips, bar material and a clear toggle.
- Confidence: high

### A-047 [medium] "Quote in context" dead end is a bare sentence
- Pictures: #245, #253
- Screen: Quote in context, no file
- What is wrong: one small line in the middle of an otherwise empty page, without the round glyph, headline and hint every other empty page has, and no next step. The chip "Chapter II · 22" does not say what 22 is.
- Expected: the standard empty state, with what to do.
- Confidence: high

### A-048 [low] Tag page does not say it is a tag, how many it holds, or why a quote matches
- Pictures: #260, #262, #263
- Screen: Quotes with a tag
- What is wrong: the bar reads only "Love"; no count, no "#". The one card shows a different, cut-off tag, so the match looks wrong.
- Expected: "#Love · 1 quote"; the matched tag first.
- Confidence: medium

### A-049 [medium] "Show their quotes" above "is not in your library yet"
- Pictures: #269
- Screen: Person page, unknown person
- What is wrong: the main button offers quotes the next line implies do not exist; the line is also indented 4px from the button.
- Expected: no button, or explain what it will search.
- Confidence: high

### A-050 [medium] "Choose a portrait" and "Reframe" buttons have a hole where an icon should be
- Pictures: #268, #273
- Screen: Person page
- What is wrong: text is pushed right inside both buttons, with more padding on the left than the right, as if an icon failed to draw; the text is black/white while other outline buttons are accent. "Reframe" is offered with no portrait to reframe.
- Expected: icon or symmetric padding, accent text, Reframe only with a portrait.
- Confidence: high

### A-051 [low] Work titles in the person and character strips break mid-word
- Pictures: #264, #270, #272, #274, #275, #276, #279, #280
- Screen: Person page, Character page
- What is wrong: "The Extraordi / narily Long …"; "Played by Actor / 2". Selected "All works" tile holds an off-centre pale block.
- Expected: break at words.
- Confidence: high

### A-052 [low] The person's name appears three times on the first screen
- Pictures: #264, #268, #270, #272-#280
- Screen: Person page, Character page
- What is wrong: sheet header, large heading beside the avatar, then a Name row; the header copy is cut off just above the full one. Roles are lower case ("author · actor") while the character line is capitalised ("Character · 12 works"). "the same in every work" is cryptic.
- Expected: header fills in only after the big name scrolls away.
- Confidence: medium

### A-053 [medium] Duplicate and series suggestions list identical rows with nothing to tell them apart
- Pictures: #289, #290, #291
- Screen: Import and checks > Duplicates, Series
- What is wrong: three rows all read "Dracula · Bram Stoker" ("Dracula" in Series), with no year or cover, though the works differ (1897, 1920, 1997). The reader must pick which one survives a merge.
- Expected: year, cover, kind on each row.
- Confidence: high

### A-054 [low] "1 quotes"
- Pictures: #289
- Screen: Import and checks > Duplicates
- What is wrong: plural error; also "1 of 1 quotes differ" in #285.
- Expected: "1 quote".
- Confidence: high

### A-055 [low] Duplicates card actions are placed at random
- Pictures: #289 vs #290
- Screen: Import and checks > Duplicates
- What is wrong: "Not duplicates" floats mid-card on its own line, "Merge into the chosen one" hangs left below in red outline, while the Series card has one tidy row. Both cards are flat while the other tabs' cards are textured.
- Expected: one action row, same order and card material as Series.
- Confidence: high

### A-056 [medium] Action buttons press against the text above them
- Pictures: #285, #286, #287, #288
- Screen: Import and checks > Corrections, Times and places
- What is wrong: "Use the file's" / "Use this time" start 0–5px below the last line; in #286 and #287 they touch the text's descenders. Section headings, by contrast, have 30–40px of space.
- Expected: a normal gap.
- Confidence: high

### A-057 [low] "Use this time" offered for a page number; "this book's" said of a film
- Pictures: #288 (second card: "xii → 1,024", "Use this time"), #285 (The General)
- Screen: Import and checks > Times and places, Corrections
- What is wrong: button and warning name the wrong kind of thing.
- Expected: "Use this location"; "this film's".
- Confidence: medium

### A-058 [medium] Stray marks counts contradict each other
- Pictures: #283, #295
- Screen: Import and checks > Stray marks
- What is wrong: tab says 1000, switch says "To look at (1000)", chip says "All (9)", button says "Fix all 8". The explanation is small print above.
- Expected: "9 of 1,000 shown" and why one cannot be fixed.
- Confidence: high

### A-059 [medium] Bookmarks list is unstyled beside the other tabs
- Pictures: #281, #282, #292, #293, #294, #296, #298, #299, #301, #302, #304, #305
- Screen: Import and checks > Bookmarks
- What is wrong: bare rows with no card or divider, a red bin on every row as the loudest thing, the bookmark glyph a line above the title and out of line with the bin. "Choose the words to keep, then add them" is accent text that looks like a link but has no button shape and leaves "them" alone on a line. It says "annotations" where the app says "quotes".
- Expected: the card used on other tabs; glyphs on the title line; delete quieter.
- Confidence: high

### A-060 [low] Import review: checkboxes and text do not line up; the big button covers the text
- Pictures: #306, #307, #309, #310, #311, #312
- Screen: Import review
- What is wrong: work checkbox and quote checkbox are about 3px apart, and quote text starts about 8px left of the title. The floating "Approve all 1,234" sits over notes. Accepting everything unread is the most prominent control; there is no visible select/approve for a few until a box is ticked. Favourite here is a heart, a star on quote cards.
- Expected: one column; bar or button that does not cover rows.
- Confidence: medium

### A-061 [medium] Bengali: people, imports and review still partly English
- Pictures: #279, #280, #303, #304, #305, #312
- Screen: Person, Character, Import and checks, Import review
- What is wrong: "author · actor · speaker", "Character · 12 works", "Show 500 quotes", "25 in the library", "1,234 imported quotes wait for your approval", "1,234 quotes waiting", "Joins your Dracula (1897)", "Will be added as a new book", "Approve all 1,234".
- Expected: translated.
- Confidence: high

### A-062 [high] Quiz answers have no visible card in dark mode
- Pictures: #317, #319, #321, #318 (unchosen answers)
- Screen: Daily quiz, Practice (dark)
- What is wrong: answer cards are the same near-black as the page, with no outline, so tappable answers read as loose text. In light they are clear cards.
- Expected: a visible surface or border.
- Confidence: high

### A-063 [medium] Quiz answers are pushed below the fold and sliced at the button
- Pictures: #313, #314, #316, #317, #319, #320, #321, #322
- Screen: Daily quiz, Practice
- What is wrong: a long quote takes about half the screen in a box that scrolls inside a scrolling page; only one answer shows (half of one on the small phone and at 150%). The list is cut mid-letter in a hard line above the "Choose an answer" bar, with no fade to say more answers follow.
- Expected: shorter quote box, all answers reachable at a glance, fade at the edge.
- Confidence: high

### A-064 [high] Player title runs into the cover when there is an error or large text
- Pictures: #351 (overlaps the artwork), #348, #350, #329, #330, #341, #354 (touching)
- Screen: Player
- What is wrong: with an error line the title jumps up about 20px and touches the cover; at 150% it is drawn over it. The message is also cut: "The audio could…" (#351), "The audio could not be …" (#348), while 60px below it is empty. The author line disappears.
- Expected: fixed title position with a gap; the error on its own full-width line using the empty space.
- Confidence: high

### A-065 [low] Player's header, times and lower controls are loosely set
- Pictures: #323-#333, #339, #340, #347, #350
- Screen: Player
- What is wrong: "STREAMED" and the chapter name sit about 20px left of centre above a centred cover and play button; times sit on the track, touching the slider thumb; the lower row (bookmark, 1x, moon, list) lines up with nothing in the row above and is dim grey on black. The end shows "-0:00".
- Expected: true centring, a gap over the track, one grid, brighter icons.
- Confidence: high

### A-066 [low] Active sleep timer is off-palette monospaced green
- Pictures: #326, #327
- Screen: Player
- What is wrong: "1 h" and "Chapter" appear in green typewriter type, slightly lower than their neighbours; "1 h" stands for 59:59 left, and "Chapter" alone is unclear. 0.5x and 3x also differ in typeface from 1x.
- Expected: app type and accent, moon kept, "End of chapter".
- Confidence: high

### A-067 [low] Player settings sheet has no title and uses jargon
- Pictures: #338, #346
- Screen: Player settings sheet
- What is wrong: the other player sheets have titles; this one opens on "Total track", "Chapter track", "Scale elapsed time by speed". Player sheets centre their titles, Filters and Add a quote align left.
- Expected: a title; plain names ("Show whole-book progress"); one title alignment.
- Confidence: medium

### A-068 [high] Mini player controls collide at 150% text
- Pictures: #361
- Screen: Home with the mini player
- What is wrong: skip-back and skip-forward glyphs grow but their slots do not; skip-back runs under the play button and the "10" sits outside its circle at the top left.
- Expected: controls keep their size or the bar makes room.
- Confidence: high

### A-069 [high] With the mini player open, "Add a quote" covers the import banner's Review button
- Pictures: #356, #358, #362 (banner), #360 (stat card), #361 (heading)
- Screen: Home with the mini player
- What is wrong: the floating button lands exactly on the banner's action and hides half its text at rest. Mini player, button and tab bar together take the bottom 35–45% of the screen.
- Expected: shrink the button to its icon, or keep it off the content, while playing.
- Confidence: high (still reachable by scrolling)

### A-070 [medium] Mini player looks foreign and cuts the list behind it
- Pictures: #356-#362
- Screen: Home, Library with the mini player
- What is wrong: a lavender glassy panel with typewriter digits between warm textured bars; its close button floats half outside its corner. On the Library the list ends in a hard line above it, slicing the card (#357, #359), whereas content passes behind the tab bar. Title is cut mid-letter.
- Expected: the app's bar material and type; content fades or passes behind.
- Confidence: high

### A-071 [medium] "Waiting for Wi-Fi" is shown as an error, with a bin
- Pictures: #363, #369, #375, #379, #387
- Screen: Downloads tab, Downloads list
- What is wrong: a normal wait is in the same red as "Not enough space", with a delete bin, while "Waiting to download" is grey with a cross. Neither red row offers a retry, or a link to the setting it names.
- Expected: neutral wait state; direct action.
- Confidence: medium

### A-072 [low] Downloads, history and browser rows are bare and indented differently
- Pictures: #363-#365, #369-#371, #375, #376, #379, #380, #383, #387
- Screen: Downloads tab, Downloads list, Listening history, My Books
- What is wrong: rows have no card or divider; the thumbnail starts 4px right of the line above; a large red bin on each. Two screens show the same downloads, one headed "Downloads", one "Downloads (5)". History prints "Tue, Nov 14", month first, while the app writes "22 December".
- Expected: the app's card rows, one edge, one date style.
- Confidence: medium

### A-073 [medium] Audiobook page's top bar is empty, even after the title scrolls away
- Pictures: #366, #367, #368, #377, #378, #384, #386, #388
- Screen: Audiobook page
- What is wrong: the bar holds only a back arrow, a blank stretch and sometimes a menu; deep in the chapter list (#367) nothing says which book this is.
- Expected: title fades into the bar on scroll.
- Confidence: high

### A-074 [medium] Status and destructive action share one button
- Pictures: #366, #367, #377, #388
- Screen: Audiobook page
- What is wrong: "Downloaded (942 MB). Press to delete" is a full-width button with a tick, right under Resume and in the same accent as any other; it reads as a status and deletes.
- Expected: status as text, delete as a separate, clearly marked action.
- Confidence: medium

### A-075 [medium] "My Books" tabs hang under the bar instead of inside it
- Pictures: #365, #376 vs #11, #281
- Screen: Audiobookshelf browser
- What is wrong: Import and checks holds its tabs inside the top bar as one unit; here they lie loose on the page below it, half in the bar's shadow.
- Expected: one top-bar pattern.
- Confidence: high

### A-076 [medium] Speech check cards vanish in dark mode
- Pictures: #382 vs #374
- Screen: Speech check (dark)
- What is wrong: cards match the page colour, so three groups run together. "Tippani's own model" says it is not available three times (badge, sentence, dead button).
- Expected: visible cards; no dead button.
- Confidence: high

### A-077 [low] Listening settings: heading style and a muddled sub-line
- Pictures: #372, #373, #381
- Screen: Listening settings
- What is wrong: section headings are small sentence-case accent text while other pages use spaced capitals. Seek bar reads "This chapter · Whole book follows the book from start to end…", mixing the current value with advice on the other.
- Expected: one heading style; value first, help apart.
- Confidence: medium

### A-078 [high] Start time breaks across two lines at 150% text
- Pictures: #400
- Screen: Tune a bookmark
- What is wrong: the Starts stepper prints "1:08:0 / 2" and grows taller than Ends beside it.
- Expected: a time never wraps; both steppers equal.
- Confidence: high

### A-079 [medium] Sentence rows in the bookmark tuner merge and are cut off
- Pictures: #389-#393, #397-#400
- Screen: Tune a bookmark
- What is wrong: each row is a rounded block touching the next, leaving little notches at both sides; the list is sliced in a hard line above the button, through letters (#390, #398). On the small phone and at 150% only one sentence is visible, while the time panel above is cut too.
- Expected: one continuous panel or real gaps, a fade at the edge, more room for the sentences.
- Confidence: high

### A-080 [low] The "Filed under" card changes width and colour without reason
- Pictures: #392, #393 vs #389
- Screen: Tune a bookmark
- What is wrong: a half-width pink card in one case, a full-width mustard card in the other. The warning's button nearly touches the text above it.
- Expected: full width always; warning tint alone changes.
- Confidence: medium

### A-081 [medium] Bookmark with no words: an orphan pencil, no words, and a live Add button
- Pictures: #394, #395
- Screen: Tune a bookmark, failed or pending
- What is wrong: "Words for the whole clip (no times)" is followed by nothing; a pencil floats alone at the right; "Add to annotations" is fully lit though there is nothing to add. Listen disappears in #395 without a word. The button says "annotations", the app says "quotes".
- Expected: say the words are pending, offer "Type them yourself", disable Add.
- Confidence: medium

### A-082 [high] Dictionaries opened from Settings is a red crash screen
- Pictures: #482 (light), #491 (dark); compare #413, where the page draws
- Screen: Settings > Preferences > Dictionaries
- What is wrong: the whole screen is dark red with yellow type: "Null check operator used on a null value".
- Expected: the Dictionaries page.
- Confidence: medium (it could be the capture's setup, since the same page draws in #413; must be checked)

### A-083 [high] "Use this" label is invisible on its button
- Pictures: #403, #404, #405, #407
- Screen: Straighten and crop
- What is wrong: while disabled, the main button keeps its full accent fill and the label fades into it: grey on brown in light, near-white on peach in dark. "Use as is" is dimmed too. Nothing says why or what is being waited for.
- Expected: a standard disabled button with readable text, and a word on progress.
- Confidence: high

### A-084 [low] Crop picture runs to the screen edges; the turn control looks half full at zero
- Pictures: #403, #404, #405, #407
- Screen: Straighten and crop
- What is wrong: with a wide picture the corner handles sit about 5px from the screen edge, inside the phone's back-swipe area. The turn slider fills from the left, so 0.0° looks like 50%. "Turned 14.0°" (#405) shows an unturned picture. The two pairs of buttons differ in width and do not line up.
- Expected: inset the picture, fill from the centre, aligned buttons.
- Confidence: medium

### A-085 [low] Scan a page starts almost empty
- Pictures: #402, #406
- Screen: Scan a page
- What is wrong: two buttons under a language box, then 70% blank, with no word on what will happen; the buttons stop short of the right edge.
- Expected: a line of help and full-width or centred actions.
- Confidence: medium

### A-086 [low] Dictionary sheet: pale language button, bare "no entry"
- Pictures: #408, #409, #410, #411, #414
- Screen: Dictionary
- What is wrong: the "EN" button is grey on white and looks disabled; the word is printed in the header and again as the first heading; a missing word gives one line, "No entry for this word.", with no suggestion (other language, web, spelling). In #409 the long word touches the button.
- Expected: active-looking control, a useful empty state.
- Confidence: medium

### A-087 [low] Saved words prints a raw language code as its heading
- Pictures: #412, #415
- Screen: Saved words
- What is wrong: "EN · 5" heads a list that includes the Bengali word পথ.
- Expected: "English · 5", with other languages apart.
- Confidence: medium

### A-088 [low] "There is no update to install." dialog has no title and too much air below
- Pictures: #418, #421, #417, #420
- Screen: Update dialog, What's new dialog
- What is wrong: text sits near the top, OK floats with about 35px beneath it while the Unpair dialog's buttons sit about 22px from the edge. "What's new" OK likewise. Its title is smaller than the section text around it.
- Expected: one dialog layout.
- Confidence: medium

### A-089 [low] Full-screen picture shows only a checkerboard
- Pictures: #419 (light); #422 draws the cover
- Screen: Picture viewer
- What is wrong: no picture, spinner or message. The checkerboard suggests a transparent image editor even behind an opaque cover.
- Expected: a loading or failed state; plain dark backdrop.
- Confidence: low (may be capture timing)

### A-090 [medium] Settings hub has no top bar, unlike every other page
- Pictures: #423, #435, #444, #446, #448 vs #363 (Downloads), #425
- Screen: Settings
- What is wrong: Downloads and all settings pages carry a floating title bar; Settings has loose, smaller text jammed 6px above the first card. It scrolls under the status bar.
- Expected: the same bar as Downloads.
- Confidence: high

### A-091 [low] Rows in settings lists have uneven padding
- Pictures: #423, #425-#432, #435, #437-#442
- Screen: Settings hub and its pages
- What is wrong: one-line rows have about 25px of air above and below, two- and three-line rows about 9px, so text crowds the card's top and bottom edges ("Tags" list, "Import and checks", "Library") while neighbours float.
- Expected: constant padding per row.
- Confidence: high

### A-092 [low] Settings rows explain at length and repeat
- Pictures: #425, #426, #427, #432, #438, #440, #442
- Screen: Settings pages
- What is wrong: "Keep every cover and detail on this phone" has a seven-line explanation in a narrow column; "1,234 imported quotes wait" with a 1,234 badge on the same row; "Admins only" twice on an admin-only page; some sub-lines end with a full stop, most do not; Bookmarks and Downloads are each reachable from two places.
- Expected: one short line per row.
- Confidence: medium

### A-093 [medium] Server address form: "Port (option…" is cut, host is cut on a small phone
- Pictures: #424, #436, #445, #449
- Screen: Settings > Server
- What is wrong: the port hint never fits its box; at 360 wide the host reads "tippani.exampl" with no sign of more. "Advanced" is a bare word that does not look expandable.
- Expected: narrower port label ("Port"), wider host.
- Confidence: high

### A-094 [medium] Search field is drawn three ways
- Pictures: #450, #457 (outside the bar, squarer, bordered), #452, #453, #459, #460 (inside the bar), #356 (Home)
- Screen: Tags, People and characters, Details and duplicates, Home
- What is wrong: Tags' field sits below the bar and is rounded-rectangular; others are pills inside it. In dark mode the in-bar field has almost no visible edge.
- Expected: one search field, in the bar.
- Confidence: high

### A-095 [low] Tag rows show "outline" or "solid" as text
- Pictures: #450, #457
- Screen: Tags
- What is wrong: "1 quote · outline" states a style word most readers will not understand, while the dot is drawn solid in both.
- Expected: draw the dot in that style; drop the word.
- Confidence: medium

### A-096 [medium] Source files: every row's headline is "A work not on this phone"
- Pictures: #451, #458
- Screen: Source files
- What is wrong: the bold line is the same placeholder for both files, the file's own name is secondary. The three-dot button sits near the top while in other lists it is centred. "1 B", "Context for 0 quotes".
- Expected: file or work name as the headline.
- Confidence: medium

### A-097 [low] List subtitles leave single words on a second line
- Pictures: #452, #456, #459, #462
- Screen: People and characters, Bin
- What is wrong: "12 / works", "3 / quotes", "November / 2026" wrap though there is unused width beside the buttons. A one-person role reads as a plural: "Authors · 1 work".
- Expected: keep figure and noun together, use the width; "Author".
- Confidence: high

### A-098 [medium] Bin: "empty all" looks like "delete this one"
- Pictures: #456, #462
- Screen: Bin
- What is wrong: the same red bin glyph in the top bar and on every row, unlabelled; one deletes all. Restore and delete-for-ever sit 45px apart on every row.
- Expected: a labelled "Empty bin"; delete in a menu.
- Confidence: medium

### A-099 [medium] Statistics charts mislead and highlight cards are uneven
- Pictures: #454, #455, #461
- Screen: Statistics
- What is wrong: zero values draw a bar as tall as 1 or 2; years read "-380s" and "0s"; chart fills only the left 60% of its card and leaves a tall gap above. "Most annotated" and "Most quoted work" name the same work twice; "10000 quotes", "4321 saved" lack the comma used above; "2026-12" is raw; title breaks "The Extraordi / narily". Four highlight cards have two heights. Colours are named Yellow, Green here but Default, Funny elsewhere.
- Expected: no bar for zero, "380s BCE", formatted numbers and months, equal cards, the reader's own colour names.
- Confidence: high

### A-100 [low] Details and duplicates: thumbnails and web glyph sit high
- Pictures: #453, #460
- Screen: Details and duplicates
- What is wrong: short rows leave text and glyph at the top with about 25px empty below; the filter row says "No Author", "No Cast" with odd capitals; "Missing: Cover · small cover" contradicts itself.
- Expected: centre the row; "No author"; one fact.
- Confidence: high

### A-101 [medium] An error is a bare line at the top left
- Pictures: #463, #470, #496, #498, #686-#691, #560
- Screen: Speech models, Audiobookshelf settings
- What is wrong: "Could not read the speech models." with two text links; no reason, and no resemblance to the centred empty state (#465).
- Expected: the standard state layout, plain cause.
- Confidence: medium

### A-102 [medium] "Unpair every device" is the first thing on the page
- Pictures: #467, #474
- Screen: Paired devices
- What is wrong: the most destructive action sits on top, above the list, and does not say whether this phone is included. "This phone" is last. "Not used yet." and "Paired 1 December 2026. Not used yet." differ in form.
- Expected: this phone first, bulk action at the end.
- Confidence: medium

### A-103 [low] Daily review and other preferences: slider rows and switch rows have different indents
- Pictures: #485, #486, #477, #478, #480
- Screen: Daily review, Account, Text and quotes
- What is wrong: "Cards a day" starts 4px left of "How hard the questions are" in the next card; sliders are inset from their labels by over 20px; fields and switch labels differ by 4px in Account.
- Expected: one inner margin.
- Confidence: high

### A-104 [low] Review wording is technical
- Pictures: #485, #486, #784-#789
- Screen: Daily review
- What is wrong: "Seeing lengthens half-life by 1.0×", "New lines start at: Not seen", "Daily deck asks", and descriptions of the form "Off: … On: …" up to six lines.
- Expected: plain words.
- Confidence: medium

### A-105 [medium] Read aloud: error stuck to the card's edge, 0.5 for normal speed, dead button
- Pictures: #497, #499
- Screen: Read aloud
- What is wrong: "The phone would not list its voices." sits 8px from the card's left edge, while all else in the card starts at 15–70px. Speed reads "0.5" with the thumb near the middle, though the player calls normal speed "1x". "Try this voice" is disabled without a reason. The large gap in the card above it.
- Expected: aligned error with a retry; speed as "1x"; a reason.
- Confidence: medium

### A-106 [low] App colours: rows not in cards, no selection state on palettes
- Pictures: #500, #503
- Screen: App colours
- What is wrong: loose rows with three-colour pills, unlike the card lists of other settings pages; "App palettes" in yet another heading style; "Material You" is a maker's term.
- Expected: card list; same heading.
- Confidence: medium

### A-107 [low] Materials: preview tiles nearly invisible; four sliders per material in engineer's terms
- Pictures: #501, #502, #504
- Screen: Materials
- What is wrong: Background, Bars and Cards tiles are almost indistinguishable and borderless; slider values (20%, 74%) run to 8px from the card's edge while labels start at 15px; "Glow through", "Reflects the room", "Atrium has no material" unexplained. "Manuscript · The surfaces: background, panels, page and binding." lists names that do not match the tiles.
- Expected: larger preview, even margins, matching names.
- Confidence: medium

### A-108 [low] Server log: lower-case chips, tiny type, warning colour is hard to read
- Pictures: #507, #510
- Screen: Server log
- What is wrong: "error", "warn", "info", "request" beside "Last hour"; about 10px monospaced lines with full machine timestamps; olive warnings are weak on the light weave. Search is a square form field with the glyph at the right, unlike other searches. Share uses a different glyph (three nodes) from the share arrow everywhere else.
- Expected: app search field and share glyph; capitalised chips; local times.
- Confidence: high

### A-109 [low] Server administration uses one card per row
- Pictures: #506, #509 vs #432, #442
- Screen: Server administration
- What is wrong: six separate cards; its parent page and every other settings page use one card with rows.
- Expected: same list form.
- Confidence: high

### A-110 [medium] Tour steps point at the wrong thing
- Pictures: #515 (Anthologies, highlights Boards again with the Library open), #517 (Keeping in step), #518 (Settings), #516 (Your server)
- Screen: First-run tour
- What is wrong: three steps running highlight the same Settings tab, two running highlight Boards; the page described is not shown. The step for Downloads is missing. The light ring runs off the pill bar and 1–2px from the screen edge.
- Expected: show and highlight the thing named; merge duplicates.
- Confidence: high

### A-111 [low] Tour card's buttons sit at the left, "Next" beside "Back"
- Pictures: #511-#527
- Screen: First-run tour
- What is wrong: actions are left-packed and indented from the text, with the right half empty; Next moves between steps 1, 2 and 8. Dialogs elsewhere put the main action at the right. "1 of 8" floats alone above.
- Expected: Skip at the left, Back/Next at the right, fixed position.
- Confidence: high

### A-112 [medium] An empty library gets no welcome on Home
- Pictures: #528, #532, #536, #538, #540
- Screen: Home, empty library
- What is wrong: "0 books · 0 quotes" and "0 titles · 0 lines" fill the top, then a quiz with nothing due and Practice "Go through your library as long as you…"; nothing tells a new reader to add or import.
- Expected: a first-steps card with Add and Import.
- Confidence: high

### A-113 [medium] The floating button covers text on Home at rest
- Pictures: #1, #4, #5, #528, #532, #418, #540, #542, #544, #548, #549, #553, #559, #562, #571, #584
- Screen: Home
- What is wrong: "Add a quote" lies over the quiz summary ("9,999 recalled · 1 to resurface ·…") or the Practice description; the words behind it cannot be read without scrolling.
- Expected: a smaller round button, or one that collapses.
- Confidence: high

### A-114 [low] Empty boards sit at different heights and word their hints differently
- Pictures: #529, #530, #533, #534 vs #531, #535
- Screen: Boards, empty
- What is wrong: the picture and text on Anthologies are about 80px lower than on Library and Catalogue; "Add one with the button below." vs "Press New anthology to start one."
- Expected: one position, one sentence form.
- Confidence: high

### A-115 [medium] Page textures disappear in the offline and unpaired states
- Pictures: #549-#584
- Screen: Home, Library, Settings and its pages with the server unreachable or not paired
- What is wrong: background, cards and bars are flat colour here, with the weave and paper everywhere else; cards nearly merge with the page in dark (#572-#579) and in light (#565-#570).
- Expected: the material does not depend on the connection.
- Confidence: low (may be how these pictures were set up)

### A-116 [medium] Unpaired phone: "Servers and sync" says to pair but only offers "Forget this server"
- Pictures: #566, #575
- Screen: Settings > Servers and sync, not paired
- What is wrong: the text asks the reader to pair; the only action on the page is the red one that undoes the setup. "Pair this phone" lives on the page before.
- Expected: a Pair button here, first.
- Confidence: high

### A-117 [medium] Not-paired messages contradict the app
- Pictures: #562, #563, #565, #568, #571, #572, #574, #577, #581, #583
- Screen: Settings and Home, not paired
- What is wrong: "Pair this phone: Needed to use your library" while Home shows 93 books and the tour says a server is not needed; Audiobookshelf reads "Connected through your Tippani server"; server-only rows (Statistics, Jobs, Source files) are offered as normal; Home gives no hint at all that the phone is unpaired. "Tippani 3.6.2 answers here" is odd wording.
- Expected: one truthful statement; hide or mark what needs pairing.
- Confidence: medium

### A-118 [low] Offline banner is small and has no retry
- Pictures: #549, #550, #553, #554, #557, #558, #559
- Screen: Home, Library, server unreachable
- What is wrong: about 11px text, only a dismiss cross; "What you see is what is on this phone." is a riddle. On the Library it makes the top bar 175px tall. The offline Quote sheet (#552) says nothing.
- Expected: "Offline. Showing what is saved on this phone." with Try again.
- Confidence: medium

### A-119 [low] Pairing screen: Pair is lit with no code; the counter is noise
- Pictures: #564, #573
- Screen: Pair this phone
- What is wrong: the main button is fully armed on an empty code; "16/64" sits under the phone name; nothing says what a code looks like.
- Expected: disabled until typed; a sample format; no counter.
- Confidence: medium

### A-120 [low] About and updates: some rows have a chevron, some not, and two have no sub-line
- Pictures: #570, #579
- Screen: Settings > About and updates
- What is wrong: "Check for updates" and "Take the tour" have none though they act; the last row's icon and chevron are at the top while others are centred; "Press for all licences" buried in five lines.
- Expected: one row form.
- Confidence: medium

### A-121 [low] Import banner's glyph leaves the banner's text line at 150% text
- Pictures: #547, #582
- Screen: Home, text 150%
- What is wrong: the banner text is centred in a narrow column while it is left aligned at normal size; the banner starts under the floating button and tab bar.
- Expected: left aligned text at every size.
- Confidence: low (mostly hidden in the picture)

### A-122 [medium] Rows needing a newer server are nearly unreadable, and the number wanted keeps changing
- Pictures: #587, #589 (faint rows), #586, #588
- Screen: Servers and sync on an old server
- What is wrong: the rows that carry the important message ("Update your Tippani server to 3.12 or newer") are the faintest text on the page; four rows name 3.12, 3.16, 3.19, 3.12, while the hub says 3.19.
- Expected: readable explanation, one version to update to.
- Confidence: high

### A-123 [medium] "The server turned this down: not logged in." 
- Pictures: #590, #591, #592, #593, #594
- Screen: Settings hub, sign-in refused
- What is wrong: machine-flavoured message; "Try again" cannot fix it, while the real fix, Pair this phone, is a separate plain row described as "Needed to use your library". At 150% the address breaks inside the port number ("844 / 3"). In Bengali the message stays English (#594).
- Expected: "This phone is no longer paired." with Pair as the button.
- Confidence: medium

### A-124 [medium] Stacked fields and controls touch each other in dialogs
- Pictures: #598, #630
- Screen: Change password, Back up the server
- What is wrong: the three password fields have about 1px between them; in the backup dialog the "Your password" label touches the switch above. No show-password control. The dialog is much narrower than the confirm dialogs (265px vs 315px), as are #615, #643, #649-#654.
- Expected: normal field gaps, one dialog width.
- Confidence: high

### A-125 [low] Message bar's shadow is cut in a straight line and it hides the row beneath
- Pictures: #600, #601, #631, #637, #638, #673
- Screen: any page with a bottom message
- What is wrong: a grey band under the message ends abruptly about 10px below it, showing as a seam; the message covers the last card and its help text.
- Expected: full soft shadow; content pushed clear.
- Confidence: high

### A-126 [medium] Floating button covers the row menus beneath it
- Pictures: #605, #616, #617, #618, #619, #645, #646, #450
- Screen: Users, Library folders, Tags
- What is wrong: "Add a user" lies on the three-dot buttons of two users; "Add a folder" covers the Tidy card on small phones and large text.
- Expected: put Add in the top bar, or a small round button.
- Confidence: high (reachable by scrolling)

### A-127 [medium] Job cards: ragged spacing and two kinds of Stop
- Pictures: #606, #621, #623, #624, #626, #627, #628, #629
- Screen: Jobs
- What is wrong: text lines sit 0px apart ("7 ahead of it" glued to the title) then 10px; Stop floats with about 30px blank under it and is indented from the badge's right edge; Stop has a filled square, "Stop every job" an outline one that looks like an unticked checkbox. The third job is only called "Job". "cancelled" is lower case beside "Done", "Failed"; all three badges share one pink.
- Expected: even rhythm, aligned right edge, one glyph, status colours.
- Confidence: high

### A-128 [low] "Stop every job" is live where nothing runs; "no queue" page is plain text
- Pictures: #624, #625
- Screen: Jobs > Past, Common
- What is wrong: the red action stays on tabs it has nothing to do with; the Common tab is two lines of centred text at the top, unlike other empty states.
- Expected: show on Now only; standard empty state.
- Confidence: medium

### A-129 [medium] Server backup wording is hard to follow
- Pictures: #607, #631, #632, #633, #634, #635, #636
- Screen: Server backup
- What is wrong: "sealed, with what is not known", "The kept backup", "Put a backup back" as a heading and "Restore…" on its buttons; "too big for the phone to carry". #632 writes "2026-12-18 03:00" where the card says "18 December 2026, 03:00". Buttons stack at different widths.
- Expected: plain words ("Encrypted. The password used is unknown."), one verb, one date form.
- Confidence: high

### A-130 [low] Library folders and Metadata sources: unclear glyph buttons
- Pictures: #609, #610, #643-#648, #655-#658
- Screen: Library folders, Metadata sources
- What is wrong: a bare cross removes a folder with no wording; a solid play triangle tests a source; a Wi-Fi glyph in the top bar tests all. Headings are indented 19px on one page and 4px on the other, and are larger than headings on other settings pages. "Search > Rebuild the search index" is under Metadata sources, where nobody would look.
- Expected: labelled actions ("Test"), one heading style.
- Confidence: high

### A-131 [low] Backup and restore: result text pushes the page, file names are raw
- Pictures: #659, #660, #661-#664
- Screen: Backup and restore (this phone)
- What is wrong: the outcome appears as a paragraph in the middle, shifting the list; copies are listed as "tippani-app-backup-20261222-1906.json" with no size or readable date; no way to delete one. Nothing here says quotes are not included until the first sentence is read closely ("keeps the app's settings").
- Expected: "22 December 2026, 19:06"; say clearly what is and is not saved.
- Confidence: medium

### A-132 [low] What's new: open sections look unfinished
- Pictures: #665-#671
- Screen: What's new
- What is wrong: opening a version draws full-width dark lines and does not turn the arrow up, only reddens it; content is indented 65px in one section and 15px in another; dates are "2999-12-31" and "1970-01-01" style; "Not released yet" is listed first for a reader; bullets wrap under the bullet.
- Expected: card or quiet divider, flipped arrow, one indent, readable dates.
- Confidence: high

### A-133 [low] App log called "Log", with the red bin beside Share
- Pictures: #672-#678
- Screen: App log
- What is wrong: opened by "App log", titled "Log"; log lines start 5px left of the switch label and run to the right edge; Clear sits next to Share, both unlabelled.
- Expected: same name; one margin.
- Confidence: medium

### A-134 [medium] KOReader page is a loose column with steps that look done
- Pictures: #679, #680, #682-#685
- Screen: KOReader and Readest
- What is wrong: no cards, seven headings in three styles; "What the server has heard: Paired, Connected, Reading progress sent, Notes sent" reads as done though each has only a small clock and the next line says "No KOReader has paired yet."; two filled main buttons for two unrelated products; "Check again" is indented 12px from everything else; "type these in" with nothing shown.
- Expected: numbered steps, "Not yet" states, cards per product.
- Confidence: high

### A-135 [medium] Bengali: jobs, updates, folders, sources partly English
- Pictures: #629, #642, #647, #658, #584, #594, #619
- Screen: Jobs, Server updates, Library folders, Metadata sources, Users
- What is wrong: "Now (3)", "Running", "Waiting", "Fill in missing details", "Import a file", "Newest on the stable line", "17 saved files are unused (17 KB)", "Needs a key · films", "Built in · books", "Google Books key", "1 January 2020".
- Expected: translated.
- Confidence: high

### A-136 [high] Work sheet's header slides under the status bar
- Pictures: #742, #743, #746, #747, #749-#761
- Screen: Book page (work sheet at full height)
- What is wrong: the sheet reaches the very top of the screen and its header does not step down: the clock is printed over the cover and touches the title; the battery sits on the close cross, whose touch area shares space with the status bar. Two lines of title are left while 60px beneath them is empty.
- Expected: header starts below the status bar.
- Confidence: medium (the status bar is painted into the pictures, but the header leaves no room for one, unlike every other page)

### A-137 [medium] Editing a detail in place shows a malformed field
- Pictures: #754
- Screen: Book page > Details > Title
- What is wrong: a thin pill outline with a second straight line under it sticking out at both corners; the text touches its left curve; the value jumps from the right to the middle of the row.
- Expected: the app's field, text inset, value stays put.
- Confidence: high

### A-138 [medium] A lit tick that cannot be read, and a squashed one at 150% text
- Pictures: #793, #795, #797, #799, #801
- Screen: Frame a picture
- What is wrong: the tick is grey on a full accent disc, looking both armed and disabled; at 150% the disc becomes a wide pill touching the title, and the tick moves off the cross's line. The Year dialog puts cross then tick at the bottom right, this one tick then cross at the top.
- Expected: one confirm/discard pair: same place, order, size; clear armed and unarmed states.
- Confidence: high

### A-139 [medium] Dialogs confirm in two different ways
- Pictures: #792, #794, #796, #798, #800 (cross and tick) vs #747, #753, #772-#776, #708 (Cancel and Save)
- Screen: Year, Author, Name this colour, New board and other dialogs
- What is wrong: some edit dialogs use bare glyphs, some words. The Year dialog also leaves about 50px empty above and below its glyphs. An author edit opens a dialog, while the title edits in the row, and the Author row shows a tick and cross behind the open dialog, asking twice (#747, #749).
- Expected: one pattern for one kind of task.
- Confidence: high

### A-140 [medium] Pencils are offered for facts the phone may not change
- Pictures: #755, #756, #757, #746
- Screen: Book page, details kept by the server
- What is wrong: tapping a pale pencil only brings up "The server keeps this. Pair the phone to change it." Eight of ten rows do this. The status chips are likewise all disabled, in text too faint to read, with the reason below in small type.
- Expected: no pencil where editing is impossible; one line stating why at the top of the card.
- Confidence: high

### A-141 [medium] Name this colour: over-long name shows red with no words and Save still lit
- Pictures: #772; #773-#776
- Screen: Colours > name dialog
- What is wrong: "44/15" in red is half hidden by the text handle, the help line vanishes, and Save looks available. A name already accepted elsewhere is refused here. Hints "orange", "green" are lower case. The dialog does not show which colour is being named. "Default: The default colour" says one thing twice.
- Expected: "At most 15 letters", Save off, a swatch in the title.
- Confidence: high

### A-142 [medium] First tab label is cut on small phones and at large text
- Pictures: #694, #695
- Screen: Source files
- What is wrong: "Attached (2)" fades out through the count though there is wide empty space between tabs; the underline runs into the bar's rounded corner.
- Expected: tabs share width by need.
- Confidence: high

### A-143 [low] Source files > Found: a plain underlined dropdown and uneven cards
- Pictures: #692
- Screen: Source files, Found
- What is wrong: "Books" is an underlined line with an arrow while every other choice in the app is a filled box or a sheet; "123456 files read" has no comma; "Turn all down", "To look over", "fit none" are odd words; Attach sits 7px from the card edge while text starts at 15px, and almost touches the text above.
- Expected: the app's dropdown, even margins, plain words ("Reject all").
- Confidence: high

### A-144 [medium] Sort and group menus cover the title and their own buttons
- Pictures: #698-#707, #740
- Screen: Board page, Pending import
- What is wrong: the menu opens over the top bar, hiding the board's name and the button pressed; the chosen row is a grey rectangle starting 8px below the menu's rounded top, so it looks misplaced. Sort and group are offered on an empty board. Settings use bottom sheets for the same kind of choice.
- Expected: open below the bar; tinted selection.
- Confidence: medium

### A-145 [medium] Colour chips are lopsided and a chosen colour turns murky
- Pictures: #708, #735, #736
- Screen: New board, Edit staged quote
- What is wrong: each dot sits at the left of a wide pill with an empty right half, as if a word were missing. The selected dot is darkened under a dark tick: yellow becomes olive, pink becomes plum.
- Expected: round swatches with a ring and a clear tick, colour unchanged.
- Confidence: high

### A-146 [low] Empty board tells the reader to go elsewhere
- Pictures: #698-#707
- Screen: Board page, empty
- What is wrong: "File a standalone quote on it from the quote form." with no button; "0 quotes" is stated above it as well.
- Expected: an Add a quote button here.
- Confidence: high

### A-147 [medium] Import editor speaks in internal terms and hides Save
- Pictures: #735, #736
- Screen: Edit staged quote
- What is wrong: "Edit staged quote", "A staged quote keeps both kinds of location. Approval uses the one its destination needs."; the title and handle sit under the status bar; Save is at the end of a long form, cut by the screen edge, and there is no Cancel or close.
- Expected: "Edit imported quote", plain help, fixed Save and close.
- Confidence: high

### A-148 [low] Message and count disagree after adding from an import
- Pictures: #737, #738, #739, #741
- Screen: Pending import
- What is wrong: "1 added" appears while the header, chip and button still say 1,234 and the item stays in the list. The message bar and the button stack to cover about 110px.
- Expected: count drops, item leaves.
- Confidence: low (test data may be fixed)

### A-149 [medium] Find a cover: fields touch, Search is weak, result floats
- Pictures: #719, #720, #721, #722, #723
- Screen: Find a cover online
- What is wrong: the Title field and the row below share an edge, with the Author label printed across it; the first field sits 12px under the bar, inside its shadow; Search, the one action, is a small text link; "No cover found" hangs in the lower middle with no picture or button. At 150% the author is cut mid-letter.
- Expected: normal gaps, a real button, the standard empty state.
- Confidence: high

### A-150 [medium] "Which one is it?" is a dead end
- Pictures: #724, #725, #726, #727, #728
- Screen: Link a source
- What is wrong: with no match the page is one small line of text and nothing else. "Check its title and creator, then try again" gives no way to do either, and the title asks a question with no choices.
- Expected: editable title and creator with Search, or an Edit button.
- Confidence: high

### A-151 [medium] Review page: button reads "Nothing ticked" and lists have nothing to tick
- Pictures: #729, #730, #731, #732, #733
- Screen: What the web says
- What is wrong: a fully lit button with a tick says "Nothing ticked"; "1 work has changes" but the two titles show no changes, boxes or reason for the failure. In Bengali the summary stays English.
- Expected: disabled "Apply", changes listed per work, failure marked.
- Confidence: medium (the bare list may be the test data)

### A-152 [low] Speak a quote: help text and main action could be clearer
- Pictures: #713-#718
- Screen: Speak a quote
- What is wrong: error text runs unboxed with no glyph, unlike other errors; "The words, as heard" is an odd hint; "Correct anything it got wrong" shows before anything is heard; "Use this text" is grey on grey.
- Expected: same error form as elsewhere; help when relevant.
- Confidence: medium

### A-153 [low] "Where this is" uses the book's name as a field label
- Pictures: #762
- Screen: Passage around a quote
- What is wrong: rows read "Dracula: Bram Stoker / Chapter: Chapter II / Location: 22". The chip opening it already says the last two.
- Expected: "Book: Dracula", "Author: Bram Stoker".
- Confidence: high

### A-154 [low] Choosing line height and length is guesswork
- Pictures: #766, #767
- Screen: Text and quotes
- What is wrong: raw "130%", "66 characters", with the sheet hiding the sample quote; the sizes above use sliders.
- Expected: keep the sample in view; words such as Tight, Normal, Loose.
- Confidence: medium

