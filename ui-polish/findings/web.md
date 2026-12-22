# Web interface: UI polish findings

Reviewed through sheet: 434

### W-001 [high] Source files list prints titles one letter per line and pushes buttons off the page
- Pictures: #52, #53, #54, #55, #295, #296, #297, #298, #433, #434, #514, #515, #516, #517, #780, #781, #826, #827, #876, #877, #1005, #1007, #1135, #1136, #1137, #1140, #1141, #1151, #1172, #1182, #1191, #1204, #1205
- Screen: Metadata > Source files, phone
- What is wrong: the title column collapses to about 12px, so "The Extraordinarily Long and Unreasonably…" runs down two screens one letter at a time; "Attach from folder" sits on top of the letters and "Add s…" is cut by the right screen edge
- Expected: cover, full-width title, then the two buttons on their own row inside the card
- Confidence: high

### W-002 [high] Help pop-ups on Source files open half off the screen
- Pictures: #230, #231, #681, #682, #719, #720
- Screen: Metadata > Source files > (i), phone
- What is wrong: the box starts 60px from the left and runs past the right edge; text and "Got it" are cut ("The folders the administrator mounted for this serve"). It goes with the sideways overflow of the list below
- Expected: the box is centred with equal margins, as on every other page
- Confidence: high

### W-003 [high] KOReader sheet opens as a strip with its content hidden
- Pictures: #90, #91, #92, #93, #555, #556, #557, #558
- Screen: Book page > KOReader, phone
- What is wrong: the sheet is about 85px tall: only the title and cross show, and half a line of explanation is cut at the bottom edge of the screen. The message (no ebook in a library folder) can only be read by scrolling a one-line gap
- Expected: the sheet grows to fit its text
- Confidence: high

### W-004 [high] SHOW label on covers is white on white
- Pictures: #14, #263, #264, #468, #851, #853, #854, #1081
- Screen: Catalogue grid, show covers, phone light
- What is wrong: the top-left pill on show covers looks empty: the word SHOW is cream text on a cream pill
- Expected: a readable label, dark text on the pill
- Confidence: high

### W-005 [medium] Home prints a stray bare "Home" above the Add button
- Pictures: #5, #76, #78, #79, #256, #321, #457, #541, #543, #544, #748, #799, #846
- Screen: Home, phone
- What is wrong: under the top bar titled "Home" there is a second small unstyled "Home" with no margin above the Add button
- Expected: remove it, or style it as a real heading with spacing
- Confidence: high

### W-006 [medium] Arabic quote is laid out left to right
- Pictures: #11, #12, #261, #328, #334, #337, #464, #752, #802, #909, #1070, #1072, #1073, #1144, #1170, #1264
- Screen: Book page, quote card
- What is wrong: the Arabic lines start at the left margin and the full stop is at the right end of the last line
- Expected: right-aligned, with the full stop at the left end
- Confidence: high

### W-007 [medium] Shelf titles, authors and series are cut on nearly every card
- Pictures: #6, #7, #8, #9, #14, #15, #16, #257, #258, #260, #263, #264, #322, #458, #459, #460, #461, #468, #469, #470, #545, #548, #749, #750, #754, #755, #800, #801, #804, #805, #847, #848, #851, #852, #860, #1065, #1081
- Screen: Library and Catalogue grids, phone
- What is wrong: three columns leave about 106px, so most titles fade out ("Kestrel Heath", "Quarry Willo", "Grimm's Fairy"), and the author and series lines too
- Expected: titles wrap to two lines on the shelf
- Confidence: high

### W-008 [medium] Speaker chips cut names although the card has room
- Pictures: #17, #18, #19, #23, #25, #27, #106, #265, #268, #269, #272, #348, #355, #472, #473, #474, #481, #484, #485, #579, #580, #581, #582, #756, #757, #761, #763, #806, #809, #810, #811, #853, #859, #857, #911, #913, #918, #933, #934, #939, #940, #1067, #1082, #1084, #1086, #1087, #1089, #1093, #1107, #1108, #1112, #1114
- Screen: Film/show page and All quotes cards, phone
- What is wrong: "Somebody In The S…", "Subhas Chandra Bo…", "Rabindranath Tago…" are ellipsised at about 180px while half the card width is empty
- Expected: the chip grows to the name
- Confidence: high

### W-009 [medium] Capture button drops to its own row under Sort
- Pictures: #10, #13, #17, #20, #463, #466, #467, #471, #475, #563, #571, #583, #584, #751, #753, #756, #758, #849, #850, #853, #854, #900, #901, #902, #903, #904, #905, #906, #907, #910, #911, #912, #913, #914, #915, #916, #918, #919, #920, #921, #924, #927, #981, #985, #1010, #1011, #1048
- Screen: Book and film pages, phone
- What is wrong: the bar holds "favourites", SORT, the dropdown and the direction icon; "+ Capture a quote" does not fit and wraps alone to the right, leaving a hole at the left. The bottom bar already has the same red +
- Expected: one tidy row, or a full-width button
- Confidence: high

### W-010 [medium] Sort dropdown reads "Select…" on film, show and game pages
- Pictures: #17, #20, #107, #115, #117, #265, #266, #348, #355, #357, #471, #475, #570, #571, #583, #584, #756, #758, #806, #807, #853, #854, #911, #912, #913, #914, #915, #916, #918, #919, #920, #921, #924, #927, #1082, #1083, #1084, #1085, #1086, #1087, #1089, #1090, #1091, #1092, #1093, #1097, #1099, #1100, #1101, #1103, #1105
- Screen: Film/show/game page
- What is wrong: the book page shows the active order ("Recent"); here the control shows a placeholder as if no order applied
- Expected: show the current order
- Confidence: high

### W-011 [medium] Empty book page points to a + "in the bar above"
- Pictures: #13, #262, #466, #467, #753, #803, #850, #910, #981, #1166
- Screen: Book page with no quotes, phone
- What is wrong: the text says "the + in the bar above captures your first"; on a phone the + is in the bar at the bottom. It also says "annotations" where the button says "quote"
- Expected: "No quotes yet. Press Capture a quote", or name the bar at the bottom
- Confidence: high

### W-012 [medium] Empty anthology tells the reader to use a selection bar the web does not have
- Pictures: #32, #33, #147, #148, #276, #277, #369, #373, #376, #491, #492, #493, #494, #627, #628, #632, #767, #768, #815, #816, #863, #864, #948, #949, #950, #951, #952, #953, #1124, #1125, #1126, #1128, #1129, #1130
- Screen: Anthology page, empty
- What is wrong: "Select quotes in the Library, Catalogue or Quotes and choose Add to anthology from the selection bar", but there is no selection on the web
- Expected: describe the way that exists here (a card's menu)
- Confidence: high

### W-013 [medium] New anthology says passages are added from any quote's menu, but quote menus have no such entry
- Pictures: #141, #142, #98, #115, #370, #619, #620, #622
- Screen: New anthology sheet; quote card menus
- What is wrong: the sheet says "you can add passages by hand from any quote's menu"; the menus on quote cards show only Share, Edit, Favourite, Delete
- Expected: add the entry, or correct the sentence
- Confidence: high

### W-014 [medium] Details says 0 quotes for works that have quotes
- Pictures: #89, #110, #124, #183, #190, #332, #342, #343, #350, #351, #394, #399, #404, #407, #409, #410, #422
- Screen: Work > Details sheet
- What is wrong: a show with "6 lines" shows "0 QUOTES / 0 FAVOURITED"; its character sheet correctly shows 6. The same for a book with 6 quotes, a game with 3 lines and a film with 30
- Expected: the real count
- Confidence: high

### W-015 [medium] Cast repeats the same name twice under each face
- Pictures: #124, #183, #184, #189, #193, #210, #353, #354, #398, #399, #403, #404, #406, #407, #409, #421, #422, #592, #666, #672, #676, #680, #696
- Screen: Work > Details > Cast
- What is wrong: character and actor lines print the same name ("Nuala Orrindale / Nuala Orrindale"), up to eight lines of tiny text for long names
- Expected: show the second line only when it differs
- Confidence: high

### W-016 [medium] The confirm tick is squeezed into an oval
- Pictures: #86, #88, #99, #101, #108, #122, #149, #150, #174, #239, #241, #247, #319, #320, #327, #330, #331, #332, #340, #341, #342, #343, #344, #346, #349, #350, #352, #362, #363, #369, #370, #371, #374, #375, #378, #381, #392, #394, #397, #402, #405, #420, #423, #435, #436, #438, #442, #444, #448, #450, #451, #452, #453, #249, #455, #551, #552, #553, #554, #564, #565, #566, #567, #572, #573, #574, #575, #589, #590, #591, #592, #629, #630, #631, #655, #656, #657, #658, #663, #664, #665, #666, #669, #670, #671, #672, #673, #674, #675, #676, #677, #678, #679, #680, #693, #694, #695, #696, #729, #731, #736, #737, #738, #739, #740, #741, #895, #1061, #1062, #1064, #896, #898
- Screen: Details, New section, Front matter, Note, Edit quote sheets
- What is wrong: the tick button is about 34x44px, an oval, right beside round 44px buttons
- Expected: a true circle the same size as its neighbours
- Confidence: high

### W-017 [medium] Sheets use three different ways to confirm and close
- Pictures: #86, #95, #128, #141, #149, #167, #363, #370, #371, #374, #375, #387, #390, #392, #598, #600, #621, #625, #630, #895, #897, #1055, #1061, #1063
- Screen: All bottom sheets
- What is wrong: Details: tick then cross, both at the right. Capture: cross at left, tick at right. New board/anthology: cross at left plus Cancel and Create at the bottom. Titles are centred in some, left in others
- Expected: one layout for all sheets
- Confidence: high

### W-018 [medium] Pencil drops to a second line in half-width field cards
- Pictures: #88, #99, #101, #109, #175, #176, #182, #553, #554, #566, #567, #573, #574, #590, #657, #658, #664, #665, #670, #671, #674, #675, #678, #679, #694, #695, #895, #1061
- Screen: Details sheet, phone
- What is wrong: "Translator", "Original language" and "Collection" are too wide, so the pencil wraps below at the left and the card grows taller than its neighbour
- Expected: pencil stays at the top right
- Confidence: high

### W-019 [medium] Works row in metadata puts icon, author and count on ragged lines
- Pictures: #37, #38, #39, #40, #380, #383, #384, #498, #499, #500, #501, #772, #773, #955, #956, #957, #958, #959, #960, #961, #968, #969, #970, #972, #973, #974, #975, #977, #978, #979, #980, #982, #983, #984
- Screen: Metadata > Works, phone
- What is wrong: the book icon sits alone on a line, then the author, then "· 27" wraps with a leading dot; up to seven red pills stack below, so one work takes about 190px
- Expected: icon, author and count on one line; issue pills collapsed or in one scrolling row
- Confidence: high

### W-020 [medium] Unlabelled count row on people and characters
- Pictures: #41, #42, #45, #284, #285, #286, #287, #288, #385, #386, #411, #412, #502, #503, #504, #505, #506, #507, #508, #509, #644, #646, #774, #775, #776, #777, #820, #821, #822, #823
- Screen: Metadata > People / Characters
- What is wrong: each row shows "[books] 1 · [quote] 0 [reel] —": four icons and a bare dash with no words, so the icons and the dash cannot be understood
- Expected: label the last two, and leave out the dash when there is nothing
- Confidence: medium

### W-021 [low] Long names are cut mid-letter with no ellipsis
- Pictures: #41, #43, #44, #45, #46, #47, #48, #502, #503, #504, #505, #506, #507, #508, #509, #700, #702, #776, #777, #870, #872, #873, #962, #987, #988, #996
- Screen: Metadata > People / Characters, phone
- What is wrong: "Ferran Vallence-Kettleby-A", "Bertil Fairweather-Marrowt" stop hard; works in chips use "…"
- Expected: the same ellipsis everywhere
- Confidence: high

### W-022 [medium] Characters repeat their own name in the chip below
- Pictures: #45, #46, #47, #48, #288, #289, #290, #291, #411, #412, #506, #507, #508, #509, #776, #777, #822, #823, #872, #873, #996, #1185, #1187, #1190, #1202
- Screen: Metadata > Characters, phone
- What is wrong: "Alba Quainton-Pellworth" is followed by a chip starting "Alba Quainton-Pellworth", which pushes the only useful part, the work, out of view
- Expected: the chip shows the work first, and the performer only if different
- Confidence: high

### W-023 [medium] Server address forms have blank, unlabelled fields
- Pictures: #61, #62, #303, #304, #446, #526, #527, #787, #788, #832, #833, #883, #884, #1006, #1023, #1024, #1138, #1211, #1212, #1213, #1214, #1215, #1216, #1220, #1227, #1230, #1231, #1232, #1233
- Screen: Settings > Server > Audiobookshelf / Grimmory
- What is wrong: three boxes with no labels: a sample address, an entirely blank box, and "Only needed to connect or sign in again". Nothing says username or password
- Expected: a label above each box
- Confidence: high

### W-024 [low] Version line breaks its link icon to a new row
- Pictures: #61, #303, #446, #525, #787, #832, #883, #1006, #1022, #1023, #1138, #1211, #1212, #1220, #1227, #1230, #1231, #1232
- Screen: Settings > Server > Updates, phone
- What is wrong: "dev" is underlined and its open icon sits on the line below
- Expected: icon beside the text
- Confidence: high

### W-025 [medium] Speech models are a wall of licence text
- Pictures: #64, #244, #305, #306, #447, #1029, #1030, #1217, #1218, #1236, #1237, #1238, #1239, #1240, #1241, #1242
- Screen: Settings > Server > Speech models
- What is wrong: each model repeats four lines of model and licence names, ends "Not on the server" in the same grey, and the next title follows with no gap
- Expected: name, size, state; licences behind an info button
- Confidence: high

### W-026 [low] Sources repeats "0 fields" and "no answer recorded since the server started" on every row
- Pictures: #49, #50, #51, #292, #293, #294, #431, #510, #511, #512, #513, #778, #779, #824, #825, #874, #875, #965, #1134, #1150, #1181, #1192, #1193, #1194, #1195, #1196, #1203
- Screen: Metadata > Sources
- What is wrong: 13 rows each carry the same two empty statements, doubling the page length
- Expected: say it once, or only where there is an answer
- Confidence: high

### W-027 [low] Sources legend is uneven
- Pictures: #50, #51, #293, #294, #432, #779, #825, #875, #1197, #1198, #1199, #1200
- Screen: Metadata > Sources
- What is wrong: "THE MARK SAYS  Saved, built in, optional, needed" mixes capital and small initials and sizes, wraps, and ends in a lone NO KEY tag that no row above wears
- Expected: one row, one style, only marks that are used
- Confidence: high

### W-028 [medium] Stray marks shows changes with inside-out » « marks in the words
- Pictures: #66, #67, #68, #307, #308, #309, #310, #449, #531, #532, #533, #791, #834, #835, #836, #837, #886, #887, #1039, #1042, #1043, #1044, #1045, #1049, #1050, #1051, #1052, #1053, #1054, #1139, #1248, #1249, #1250, #1251, #1252, #1253, #1255, #1256, #1257, #1258, #1259, #1260, #1261, #1262, #1265, #1266
- Screen: Checks > Stray marks
- What is wrong: "neig»h- b«our", "https:/»/example.org/«a/very", "thee↵» «to": the marks read as damage in the quote, and before and after look almost the same
- Expected: highlight the changed characters with colour
- Confidence: high

### W-029 [low] Stray marks filter chips take one row each
- Pictures: #66, #530, #790, #886, #1039, #1042, #1043, #1044, #1045, #1046, #1047, #1049
- Screen: Stray marks, phone
- What is wrong: "Space before punctuation x1", "Pronunciation glosses x1" and "Hyphen from a line break x1" stack one per line, so the first item starts at half the screen
- Expected: one sideways-scrolling row
- Confidence: high

### W-030 [low] Stray marks arrow stands alone on its own line
- Pictures: #66, #67, #68, #307, #308, #309, #310, #449, #531, #532, #533, #790, #791, #834, #835, #836, #837, #886, #887, #1039, #1042, #1043, #1045, #1047, #1050, #1052, #1053, #1054, #1139, #1248, #1249, #1251, #1252, #1253, #1255, #1256, #1257, #1258, #1259, #1260, #1262, #1265, #1266
- Screen: Stray marks
- What is wrong: the red arrow is followed by an indented corrected line below it
- Expected: arrow and corrected text on the same line
- Confidence: high

### W-031 [low] "4 quotes · 766 quotes read" is unclear
- Pictures: #66, #67, #68, #307, #309, #449, #530, #531, #532, #533, #790, #791, #834, #835, #836, #837, #886, #887, #1039, #1041, #1042, #1043, #1044, #1045, #1046, #1047, #1049, #1050, #1051, #1052, #1053, #1054, #1139, #1247, #1248, #1249, #1250, #1251, #1252, #1253, #1255, #1256, #1257, #1258, #1259, #1260, #1261, #1262, #1263, #1265, #1266, #1267
- Screen: Stray marks header
- What is wrong: two counts of the same noun with no verb for the first
- Expected: "4 to check of 766 quotes"
- Confidence: medium

### W-032 [medium] Search highlights split words apart
- Pictures: #72, #73, #74, #313, #314, #315, #840, #841, #842, #795, #891
- Screen: Search results
- What is wrong: the highlight has padding, so "whether" reads "whe the r", "heather" reads "hea the r", "them" reads "the m"
- Expected: highlight without adding space
- Confidence: high

### W-033 [low] Tiny expander arrows sit in different places in search results
- Pictures: #72, #73, #74, #313, #314, #315, #319, #320, #327, #344, #346, #362, #369, #378, #381, #438, #448, #452, #453, #538, #539, #840, #841, #842, #795, #891, #1208
- Screen: Search results
- What is wrong: a 10px chevron sits at the left under a quote but centred under a note, sometimes both in one card
- Expected: one place, one size
- Confidence: high

### W-034 [medium] No-results screen offers only a bare red cross
- Pictures: #75, #540, #796, #892
- Screen: Search, no results
- What is wrong: under "no results for…" there is a square button with a red cross and no words
- Expected: "Clear search"
- Confidence: high

### W-035 [low] Search suggestions use developer wording
- Pictures: #34, #278, #378, #379, #495, #769, #817, #865, #899, #917, #923, #925, #926, #954, #1088, #1098, #1131
- Screen: Search, suggestions
- What is wrong: a list of codes "tag:", "colour:", "wishlist:" with NARROWS or WIDENS beside each; it covers the page and half of the bottom bar, and the placeholder is cut ("tag: author: colour:…")
- Expected: plain words with an example, in a shorter list
- Confidence: medium

### W-036 [medium] Raw language codes in the search filters
- Pictures: #155, #636
- Screen: Search > Filters > Language
- What is wrong: choices read "ar, Bengali, bn, English, Hindi": codes, and Bengali twice
- Expected: Arabic, Bengali, English, Hindi
- Confidence: high

### W-037 [low] Filter lists of unavailable choices are almost invisible
- Pictures: #154, #155, #156, #157, #379, #634, #635, #636, #637
- Screen: Search > Filters
- What is wrong: every chip with a 0 count is very pale on white; when nothing matches the sheet is several screens of unusable ghost chips
- Expected: hide empty choices or show a short message
- Confidence: medium

### W-038 [medium] Re-verify says everything is up to date above a list of failures
- Pictures: #167, #168, #169, #170, #387, #388, #389, #647, #648, #649, #650
- Screen: Metadata > People > Re-verify metadata
- What is wrong: "66 skipped (no pinned ID), 3 failed", then "everything checked is already up to date", then 66 near-identical lines "nothing saved for this name yet — fetch it from the People console first"
- Expected: one honest sentence with the count and a Fetch button
- Confidence: high

### W-039 [medium] Delete dialogs describe a bin the web does not have, twice, in odd words
- Pictures: #185, #186, #213, #223, #400, #401, #424, #430, #667, #668, #698, #711
- Screen: Metadata > delete a person or character
- What is wrong: "It goes to the bin and can be restored" and again "It waits in the bin until you empty it, and the toast offers an immediate undo"; a person is called "It", and "toast" is internal wording. It also says "Nothing credits them" for people listed with a work and a quote
- Expected: one sentence: who is removed and how to undo
- Confidence: high

### W-040 [low] "Can be undone" label is pale orange on grey
- Pictures: #185, #213, #223, #400, #401, #424, #430, #667, #668, #698, #711
- Screen: Delete dialogs, light
- What is wrong: small orange capitals on the textured grey card are hard to read
- Expected: darker colour
- Confidence: medium

### W-041 [medium] Same film counted and drawn twice for one actor
- Pictures: #179, #180, #205, #206, #207, #221, #225, #226, #396, #419, #662, #692, #706, #710, #715, #964, #993, #994, #995, #996, #1133, #1149, #1183, #1184, #1185, #1186, #1187, #1190, #1202
- Screen: Person sheet > Works
- What is wrong: "2 works" shows the same cover twice because the person has two characters in it
- Expected: one cover listing both characters, and "1 work"
- Confidence: high

### W-042 [medium] A game studio is called "director" and "the company"
- Pictures: #119, #120, #121, #195, #196, #358, #359, #360, #475, #585, #586, #587, #588, #678
- Screen: Studio sheet; game Details
- What is wrong: the work page says STUDIO; the sheet says "director · 1 work" over a human silhouette under THE COMPANY; Details opened from Metadata says DIRECTOR for the same game
- Expected: "studio" in every place
- Confidence: high

### W-043 [low] Signature block is out of line with the rest of the person sheet
- Pictures: #135, #137, #139, #171, #178, #205, #220, #224, #365, #367, #390, #607, #611, #615, #651, #659, #689, #707, #712, #1063
- Screen: Person sheet, phone
- What is wrong: the heading, text and buttons start about 10px left of the photo and all other headings
- Expected: the same left edge
- Confidence: high

### W-044 [low] Internal wording on person and character sheets
- Pictures: #113, #119, #135, #202, #204, #214, #353, #358, #365, #367, #390, #395, #416, #417, #418, #425, #426, #428, #579, #581, #585, #586, #596, #607, #611, #615, #651, #659, #685, #688, #689, #699, #700, #702, #703, #704, #706, #707, #712
- Screen: Person / character sheets
- What is wrong: "the record's own picture", "Reaches every work.", "THE IDENTITY ITSELF", "Canonical name", "How the identity files in a list", "Two identities become one; their work records come across untouched"
- Expected: plain reader words
- Confidence: medium

### W-045 [low] "Remove from all works — One work at a time" contradicts itself
- Pictures: #204, #216, #219, #417, #426, #429
- Screen: Character sheet
- What is wrong: the title and sub-line say opposite things
- Expected: say what the button does
- Confidence: high

### W-046 [low] Empty values use four different phrases
- Pictures: #86, #114, #119, #135, #353, #358, #365, #366, #368, #395, #416, #418, #425, #553, #575, #579, #581, #587, #608, #609, #612, #616, #652, #653, #660, #661, #686, #687, #690, #691, #700, #701, #704, #705, #709, #714, #1063
- Screen: Details, person and character sheets
- What is wrong: "not set", "not said", "none", "Not named yet"
- Expected: one phrase
- Confidence: high

### W-047 [low] Empty Works block is drawn as a hollow groove
- Pictures: #136, #138, #140, #366, #368, #610, #614, #618
- Screen: Person sheet with no works
- What is wrong: "WORKS · 0" is followed by an empty sunken bar about 15px high
- Expected: leave the block out
- Confidence: high

### W-048 [medium] Anthology page has duplicate and unexplained controls
- Pictures: #32, #33, #147, #148, #152, #276, #277, #373, #376, #491, #492, #493, #494, #627, #628, #632, #767, #768, #815, #816, #863, #864, #948, #949, #950, #951, #952, #953, #1124, #1125, #1126, #1128, #1129, #1130
- Screen: Anthology page, phone
- What is wrong: a boxed back arrow under the top bar as well as one in the bottom bar; two identical pencils (edit, front matter); a bare +; two three-dot menus with nearly the same entries, only one with Save PDF
- Expected: one menu, one back button, labelled buttons
- Confidence: high

### W-049 [low] Different actions share one icon
- Pictures: #147, #148, #32, #627, #628, #832, #833, #863, #864
- Screen: Anthology menus
- What is wrong: EPUB uses the Read icon; Print and Save PDF both use a printer
- Expected: a distinct icon for each
- Confidence: high

### W-050 [low] Reading an empty anthology opens a blank page
- Pictures: #146, #153, #372, #377, #626, #633
- Screen: Anthology > Read
- What is wrong: title and a plain red block, nothing else
- Expected: a line saying there is nothing in it yet
- Confidence: high

### W-051 [medium] Edit quote opens with the tick already lit
- Pictures: #247, #248, #330, #331, #340, #349, #352, #375, #392, #397, #402, #442, #444, #451, #249, #736, #739
- Screen: Stray marks > Edit quote, phone dark
- What is wrong: the tick is filled in the accent colour before anything has been changed
- Expected: plain until a field changes
- Confidence: medium

### W-052 [low] Delete buttons are worded differently
- Pictures: #185, #240, #242, #443, #445, #730, #732
- Screen: Confirm dialogs
- What is wrong: removing a person says "Delete"; removing a word says "Confirm", with a two-sentence title "Delete petrichor? Phones lose it the next time they sync."
- Expected: "Delete" in both, short title
- Confidence: high

### W-053 [low] Row-action icons on sheets have no words
- Pictures: #86, #113, #119, #135, #174, #380, #385, #491, #498, #502, #503, #504, #505, #655, #663, #669, #673, #677, #693, #767, #768, #772, #773, #774, #775, #776, #777, #977, #978, #982, #979, #980, #983, #984
- Screen: Details poster block; person picture block
- What is wrong: four or five round or square icon buttons (search, upload, link, edit, open, globe) wrap into an uneven grid beside empty space, with no labels
- Expected: a menu with words, or labels
- Confidence: medium

### W-054 [low] Picture size prints as a red technical code
- Pictures: #86, #99, #108, #122, #330, #340, #349, #352, #551, #564, #572, #589, #669, #677, #895, #979, #1061, #1164, #1168
- Screen: Details > Cover
- What is wrong: "0×0 px" for no cover, "300×450 px" in small red text
- Expected: nothing for no cover; "Low resolution" when it matters
- Confidence: high

### W-055 [low] Sheet titles are cut although there is room
- Pictures: #95, #103, #111, #158, #212, #232, #233, #326, #328, #462, #463, #464, #465, #560, #561, #568, #569, #576, #577, #578, #593, #594, #595, #600, #604, #605, #606, #607, #608, #611, #634, #636, #638, #639, #640, #647, #648, #649, #650, #659, #660, #661, #662, #697, #699, #721, #722, #729, #731, #802, #816
- Screen: Capture, needs-work, merge and file sheets, phone
- What is wrong: "The Extraordinarily …", "Everything that needs wo…", "Merge with another char…", "Choose a file for Almana…"
- Expected: wrap to two lines
- Confidence: high

### W-056 [low] Three-dot button covers the picture frame on board cards
- Pictures: #22, #267, #478, #479, #760, #808, #856, #1113, #1118
- Screen: Quotes boards, phone
- What is wrong: a white 44px circle overlaps the corner of the inner picture box; anthology cards put theirs at the bottom right
- Expected: one place, clear of the picture
- Confidence: high

### W-057 [low] Back-to-top button covers content
- Pictures: #7, #9, #11, #14, #15, #26, #29, #88, #109, #182, #196, #459, #460, #461, #469, #470, #472, #473, #476, #483, #487, #488, #489, #493, #509, #511, #512, #513, #518, #519, #522, #523, #526, #528, #553, #554, #566, #567, #574, #575, #580, #581, #582, #588, #608, #610, #612, #614, #616, #618, #657, #658, #664, #665, #670, #671, #674, #675, #678, #679, #688, #690, #692, #694, #695, #700, #702, #704, #706, #713, #723, #725, #726, #750, #755, #765, #779, #783, #786, #791, #848, #852, #855, #861, #875, #928, #929, #930, #936, #939, #945, #1001, #1002, #1003, #1004, #1025, #1026, #1027, #1028, #1029, #1031, #1033, #1036, #1037
- Screen: Long pages and sheets, phone
- What is wrong: the white circle lies over card edges, a card's three-dot button, pencils, and the text "…have every feat"
- Expected: leave a clear gutter or fade it while reading
- Confidence: high

### W-058 [low] Loose lines in the sign-in and first-run text
- Pictures: #1, #2, #3, #4, #252, #253, #255, #427, #455, #456, #457, #746, #747, #744, #797, #798, #844, #845, #893, #894, #1059, #1060
- Screen: First run and Sign in
- What is wrong: "onboarding closes once a user exists", "invalid credentials", "locked out? an admin can reset your password" in lower case and system words
- Expected: "Wrong username or password" and full sentences
- Confidence: medium

### W-059 [low] Film-strip caption wraps on sign-in
- Pictures: #3, #4, #348, #355, #357, #455, #471, #476, #570, #571, #582, #746, #747, #844, #845, #893, #894
- Screen: Sign in, phone
- What is wrong: "TIPPANI · SAFETY FILM" breaks into two lines beside "29A →", in dim brown
- Expected: one line
- Confidence: high

### W-060 [low] Settings labels are riddles
- Pictures: #56, #57, #58, #236, #299, #300, #437, #439, #828, #829, #1012, #1013, #1014, #1015, #1016, #1017, #1018, #1019, #1020, #1221, #1222, #1223, #1224, #1225, #1226, #1228
- Screen: Settings, Theme
- What is wrong: "Which one you see" (light or dark) and "What it is made of" (style)
- Expected: "Appearance" and "Style"
- Confidence: medium

### W-061 [low] Language shown as "EN" in Saved words
- Pictures: #59, #60, #301, #302, #440, #441, #523, #785, #786, #830, #831, #881, #882, #1210, #1219, #1229
- Screen: Settings > Language and font
- What is wrong: the group heading is the code EN
- Expected: English
- Confidence: high

### W-062 [low] Title list in the character remap menu is cut at the right
- Pictures: #200, #683, #684
- Screen: Metadata > Characters > choose a title, phone
- What is wrong: "Marram Cinder Almanac Sparrow (2021) · 18 dialog" runs into the edge with no ellipsis
- Expected: wrap or ellipsis
- Confidence: high

### W-063 [low] One thing has four names
- Pictures: #14, #17, #108, #200, #263, #265, #266, #313, #316, #345, #379, #905, #910, #919, #927, #1071, #1080, #1090, #1099, #1122
- Screen: Catalogue, film page, Details, Characters
- What is wrong: the same items are "film lines", "lines", "quotes" and "dialogues"
- Expected: one word
- Confidence: high

### W-064 [low] Genre "Role-playing (rpg)"
- Pictures: #20, #123, #196, #266, #357, #409, #410, #583, #591, #679, #758, #807, #854, #924, #926, #927, #1097, #1099, #1100
- Screen: Game page and Details
- What is wrong: lower-case abbreviation in brackets shown to readers
- Expected: "Role-playing"
- Confidence: medium

### W-065 [low] New board type chips look ticked
- Pictures: #128, #129, #363, #597, #599
- Screen: New board sheet, phone
- What is wrong: "Speeches ✓" and "Others ✓" look selected although nothing is, and the "Which text leads" row opens with its first chip cut
- Expected: no tick unless chosen; row starts at its beginning
- Confidence: medium

### W-066 [medium] Top-right button is cut by the header bar
- Pictures: #279, #280, #281, #282, #283, #284, #285, #286, #287, #288, #289, #290, #291, #292, #295, #299, #300, #301, #380, #382, #383, #384, #385, #386, #411, #412, #413, #414, #431, #433, #434, #437, #439, #440, #441, #818, #819, #820, #821, #822, #823, #824, #826, #828, #829, #830, #1132, #1133, #1134, #1135, #1137, #1140, #1141, #1142, #1143, #1148, #1149, #1150, #1151, #1153, #1154, #1155, #1157, #1158, #1159, #1162, #1163, #1164, #1165, #1167, #1168, #1169, #1171, #1174, #1175, #1176, #1177, #1178, #1180, #1181, #1182, #1185, #1187, #1189, #1190, #1191, #1193, #1195, #1201, #1202, #1203, #1205, #1207, #1210
- Screen: Metadata and Settings, desktop
- What is wrong: the Fetch / Reset section button touches the header with no gap, and once the page scrolls its rounded top is sliced off flat by the header
- Expected: the tab row has its own padding above the button
- Confidence: high

### W-067 [low] Stuck filter bar is two boxes with a double line between them
- Pictures: #280, #281, #282, #285, #286, #287, #289, #290, #291, #38, #39, #42, #43, #46, #47, #499, #500, #501, #503, #504, #505, #507, #508, #509, #773, #775, #777, #819, #821, #823
- Screen: Metadata lists after scrolling
- What is wrong: on scroll the plain rows turn into two white outlined boxes with a double dark border and mismatched corners, wider than the content, and the chips gain outlines
- Expected: one quiet strip the same width as the list
- Confidence: medium

### W-068 [medium] Search results leave two empty columns
- Pictures: #314, #315, #316, #842
- Screen: Search results, desktop
- What is wrong: each work is one narrow card holding all its quotes; one work with many hits runs three screens down the left column while the other two thirds of the page is empty
- Expected: spread the quotes across the width
- Confidence: high

### W-069 [low] Two search boxes one above the other
- Pictures: #278, #279, #283, #284, #288, #313, #317, #380, #383, #384, #385, #386, #411, #412, #413, #414, #817, #818, #819, #820, #821, #822, #823, #840, #841, #842, #843, #1088, #1098, #1131, #1179, #1270
- Screen: Search and Metadata, desktop
- What is wrong: the header search and a second page search show together, both editable, with different contents; in Metadata the header box is also scoped to the same list
- Expected: one search box
- Confidence: high

### W-070 [low] Header search hint is cut at the end
- Pictures: #257, #258, #261, #262, #263, #265, #266, #267, #268, #279, #284, #288, #299, #301, #322, #324, #328, #348, #355, #357, #380, #385, #411, #412, #437, #439, #440, #441, #800, #801, #802, #803, #804, #805, #806, #807, #808, #809, #810, #811, #812, #813, #818, #819, #820, #821, #822, #823, #828, #829, #830, #831, #832, #1065, #1066, #1067, #1068, #1069, #1081, #1082, #1083, #1084, #1085, #1086, #1087, #1097, #1107, #1108, #1110, #1112, #1132, #1133, #1145, #1148, #1149, #1152, #1153, #1155, #1157, #1162, #1171, #1173, #1175, #1180, #1183, #1185, #1187, #1189, #1201, #1208, #1209, #1219, #1221, #1228, #1254, #1264
- Screen: All scoped pages, desktop
- What is wrong: "Search Library — author, tag, a line you half rer", "Search people in this library — type t"
- Expected: shorter hint
- Confidence: high

### W-071 [low] Header search says "this film" for a show and a game
- Pictures: #265, #266, #348, #355, #357, #806, #807, #1082, #1089, #1090, #1091, #1092, #1093, #1097, #1099, #1101, #1103, #1105
- Screen: Show and game pages, desktop
- What is wrong: chip "in this film" and "Search this film" on pages marked SHOW and GAME
- Expected: "this show", "this game"
- Confidence: high

### W-072 [low] Sidebar counts are tiny pairs with no meaning
- Pictures: #256, #257, #266, #321, #454, #799, #800, #804, #808, #814, #818, #822, #1065, #1066, #1067, #1081
- Screen: Sidebar, desktop
- What is wrong: about 9px figures such as "29 / 635" and "2 / 0", with no icon or word; Settings shows "vdev"
- Expected: readable size, with the icon of what is counted; no build name
- Confidence: high

### W-073 [low] Stray setup notes beside Export
- Pictures: #257, #263, #324, #800, #804, #1065, #1081
- Screen: Library and Catalogue, desktop
- What is wrong: "LOOKUP: ISBN OR TITLE" and "NO TMDB KEY — MANUAL ENTRY" sit in small capitals beside Export with no control attached
- Expected: show the hint in the Add form
- Confidence: high

### W-074 [low] Anthology page stops short of the page width
- Pictures: #276, #277, #373, #376, #815, #816, #1124, #1125, #1126, #1128, #1129, #1130
- Screen: Anthology page, desktop
- What is wrong: content ends at 1152px while the header and other pages reach 1260px; the red cover is 600px wide with an empty area at its right
- Expected: same right edge as other pages
- Confidence: high

### W-075 [low] Same-level buttons have different shapes
- Pictures: #257, #263, #267, #268, #275, #276, #280, #299, #330, #349, #352, #392, #397, #767, #768, #800, #809, #811, #812, #815, #816, #832, #963, #986, #989, #1065, #1081, #1107, #1108, #1113, #1114
- Screen: Desktop pages
- What is wrong: Export, Fetch and Upload are pills; New board, New anthology, Reset section, Fetch metadata, Edit and Read are rounded rectangles, sometimes in the same panel
- Expected: one shape
- Confidence: high

### W-076 [low] Row actions do not line up when there is no bin button
- Pictures: #41, #42, #43, #44, #284, #285, #286, #287, #385, #386, #820, #821, #824, #825, #962, #963, #986, #987, #988, #990, #992, #1132, #1148, #1173, #1175, #1176, #1180, #1189, #1201
- Screen: Metadata > People
- What is wrong: the arrow button moves into the bin's place on rows without a bin, so the arrows zigzag down the list
- Expected: each action keeps its own column
- Confidence: high

### W-077 [medium] Buttons reading "69" and a bare double arrow do not say what they do
- Pictures: #41, #42, #284, #285, #286, #287, #385, #386, #502, #503, #504, #505, #774, #775, #820, #821, #948, #962, #963, #986, #987, #988, #989, #990, #992, #1132, #1148, #1173, #1174, #1175, #1176, #1177, #1178, #1180, #1189, #1201
- Screen: Metadata > People toolbar
- What is wrong: beside the labelled Fetch button there is a second one reading only "69", and an unlabelled double down arrow
- Expected: words: "Fetch missing 69", "Re-verify"
- Confidence: high

### W-078 [low] Games wear a film-reel icon
- Pictures: #285, #287, #291, #958, #1159, #1178
- Screen: Metadata lists
- What is wrong: the kind "game" shows a filled film reel, though covers use a gamepad for games
- Expected: the gamepad
- Confidence: high

### W-079 [low] Long book title pushes the buttons off the first screen
- Pictures: #261, #328, #334, #337, #549, #550, #559, #563, #802, #849, #1070, #1071, #1072, #1073, #1074, #1144, #1264
- Screen: Book page, desktop
- What is wrong: the title runs 13 lines in a 220px column at the largest size, so Details and KOReader fall below the edge; the heart floats at mid-height of the title; "6 quotes" and "1 noted" nearly touch
- Expected: smaller type for long titles; heart beside the buttons; an even gap between the count lines
- Confidence: medium

### W-080 [low] Password and server fields stretch the whole page
- Pictures: #303, #304, #311, #312, #427, #446, #454, #838, #839, #832, #833, #1061, #1138, #1211, #1212, #1213, #1214, #1215, #1216, #1217, #1220, #1227, #1230, #1231, #1232, #1233, #1234, #1235, #1268, #1269
- Screen: Profile, Settings > Server, desktop
- What is wrong: three password boxes and an Update button about 960px wide
- Expected: a comfortable form width
- Confidence: medium

### W-081 [low] Server tab uses a phone icon
- Pictures: #57, #299, #300, #303, #439, #441, #446, #519, #520, #783, #828, #830, #832, #878, #879, #1012, #1013, #1138, #1210, #1211, #1212, #1219, #1220, #1221, #1227, #1228, #1230, #1231, #1232
- Screen: Settings
- What is wrong: the Server section is marked with a mobile phone
- Expected: a server icon
- Confidence: medium

### W-082 [low] Log download buttons are unclear
- Pictures: #306, #447, #1038, #1241, #1244, #1245
- Screen: Settings > Server > System logs
- What is wrong: "What is shown" and "All" with a download arrow, and Load older touching the log box above
- Expected: "Download shown", "Download all", with a gap
- Confidence: medium

### W-083 [low] Sidebar shows nothing selected on Stray marks
- Pictures: #309, #310, #817, #836, #837, #838, #839, #1088, #1098, #1131, #1261, #1262, #1263, #1265, #1266, #1267
- Screen: Stray marks opened directly, desktop
- What is wrong: Checks is highlighted when opened through Checks but not here, although the page is the same
- Expected: Checks highlighted in both
- Confidence: medium

### W-084 [high] Share window is trapped behind the left column on desktop
- Pictures: #336
- Screen: Book page 1 > Share on a quote
- What is wrong: the window opens centred on the page but only its right half shows: the title column covers its left half and the header cuts its top, so the title, first format tabs, first fields and the start of the preview cannot be seen or reached; only the quotes column is dimmed
- Expected: the window sits above everything, whole page dimmed
- Confidence: high

### W-085 [high] Export message has a broken sentence
- Pictures: #323
- Screen: Library > Export
- What is wrong: "Tippani can import it back.be exported as a single Markdown file (re-importable into Tippani)." — two versions of the text run together and contradict each other (one file per book / a single file)
- Expected: one clean sentence
- Confidence: high

### W-086 [medium] Help describes things that are not on the screen
- Pictures: #319, #320, #344, #369, #362, #381
- Screen: Help panel, Home and Library
- What is wrong: Home help lists "Fix or tag this", "Language mark", "Recall mark", "Favourites" while Home shows only Add and Search; Library help explains "Fold wishlist", "Group by" and phone filters that this screen does not show
- Expected: help lists what the reader can see here
- Confidence: high

### W-087 [low] Colour swatches in help are all ringed and overlap
- Pictures: #327
- Screen: Help panel, Book > Colour category
- What is wrong: all six dots wear the "chosen" ring, the rings overlap each other and the first is cut at the left
- Expected: plain dots with a gap
- Confidence: high

### W-088 [low] Quote menu differs from the right-click menu
- Pictures: #337, #338, #339
- Screen: Book page quote card, desktop
- What is wrong: three-dot menu has Edit, Favourite, Delete; right-click has Share, Edit, Favourite, Delete
- Expected: same menu both ways
- Confidence: high

### W-089 [low] Square red focus frame does not follow the card
- Pictures: #325, #339
- Screen: Library cover and quote card after right-click
- What is wrong: a hard-cornered red rectangle around a rounded card, and on a cover it also frames empty space below the count
- Expected: frame follows the rounded shape
- Confidence: medium

### W-090 [low] Panel content runs almost to the edge
- Pictures: #330, #332, #333, #340, #342, #349, #353, #361, #390, #392, #530, #790, #792, #1061, #1062, #1064
- Screen: Details and KOReader panels, desktop
- What is wrong: body text and cards sit 6px from the panel edge; the confirm and close buttons touch the header's top and bottom
- Expected: same inner margin as the other panels
- Confidence: high

### W-091 [low] Details cover block is untidy
- Pictures: #330, #340, #349, #352, #392, #397, #402, #405, #408, #420, #1061, #1164, #1168
- Screen: Details, desktop
- What is wrong: placeholder word COVER sits top left instead of centred, Paste URL drops to a second line with most of the row free, and the gap between Fetch and Upload is three times the usual
- Expected: three buttons in one row, word centred
- Confidence: high

### W-092 [medium] Suggestion list stays open over the filter window
- Pictures: #379
- Screen: Search > Filters, desktop
- What is wrong: the list of field names opened by the search box floats on top of "Narrow the search", wider than it, hiding nearly all its fields
- Expected: the list closes when the window opens
- Confidence: high

### W-093 [medium] Actions menu stays open beside an open panel
- Pictures: #352, #360, #599, #622
- Screen: Film and game page, desktop
- What is wrong: the page's three-dot menu (Mark as watching, Details, Export .md, Delete) sits undimmed next to the Details or person panel, touching its edge, with Delete still offered
- Expected: menu closes when a panel is open; page controls are out of reach
- Confidence: medium — may come from how the pictures were driven

### W-094 [medium] A failed source prints the raw request
- Pictures: #382, #431, #432, #965, #997, #998, #999, #1000, #1001, #1002, #1003, #1004, #1022, #1134, #1150, #1181, #1192, #1193, #1194, #1195, #1196, #1197, #1198, #1199, #1200, #1203, #1231
- Screen: Metadata > Sources
- What is wrong: three lines of red text such as 'did not answer — open library: Get "https://openlibrary.org/search.json?fields=key%2Ctitle%2C…": outbound network calls are switched off (TIPPANI_OFFLINE)'
- Expected: "Could not reach Open Library: the server is set to stay offline", full text behind a details link
- Confidence: high

### W-095 [low] "Test all" and tests wear a download arrow
- Pictures: #382, #431, #510, #778, #824, #874, #965, #997, #998, #999, #1000, #1134, #1150, #1181, #1192, #1193, #1194, #1195, #1196, #1203
- Screen: Metadata > Sources
- What is wrong: testing uses the same down arrow as fetching; heading reads "1 · ALL SOURCES" with a stray number
- Expected: its own icon; no number
- Confidence: medium

### W-096 [low] Tick boxes are the browser's own
- Pictures: #380, #383, #384, #279, #280, #449, #498, #499, #500, #501, #530, #531, #532, #533, #772, #773, #790, #791, #818, #819, #834, #835, #836, #837, #977, #978, #982, #1039, #1046, #1049, #1051, #1139, #1152, #1153, #1155, #1162, #1163, #1167, #1188, #1248, #1249, #1250, #1251, #1252, #1253, #1255, #1256, #1257, #1258, #1259, #1260, #1261, #1262, #1265, #1266
- Screen: Metadata > Works
- What is wrong: small plain white browser tick boxes beside themed controls
- Expected: tick boxes in the app's style, larger
- Confidence: high

### W-097 [low] Placeholder faces are random hairstyles
- Pictures: #358, #365, #385, #386, #390, #395, #398, #403, #411, #418, #428, #472, #476, #480, #502, #503, #504, #505, #575, #579, #585, #592, #596, #607, #611, #615, #651, #659, #685, #689, #699, #703, #706, #707, #712, #774, #775, #776, #777, #820, #821, #822, #823, #962, #986, #989, #990, #1132, #1148, #1173, #1177, #1178, #1185, #1187, #1189, #1190, #1201
- Screen: People lists and person panel
- What is wrong: a man known by name gets a long bob, another a bun; the same person looks invented rather than missing
- Expected: one neutral silhouette
- Confidence: medium

### W-098 [low] Re-verify result buries its buttons
- Pictures: #387, #388, #389
- Screen: Metadata > People > Re-verify
- What is wrong: about 70 near-identical lines "nothing saved for this name yet — fetch it from the People console first"; Cancel and Apply are three screens down and the close button scrolls away
- Expected: one summary line with the names folded; buttons fixed
- Confidence: high

### W-099 [low] Menu lines wrap although there is room
- Pictures: #325, #328, #352, #373, #545, #548, #549, #563, #570, #571, #582, #583, #584, #627, #628, #644, #725
- Screen: Three-dot and right-click menus, desktop
- What is wrong: "Add source / file", "Mark as / reading", "What goes in / it" break in two in a narrow box
- Expected: menu as wide as its longest line
- Confidence: high

### W-100 [low] "Mark as playing" shows a television
- Pictures: #360, #584
- Screen: Game page menu
- What is wrong: a TV with a play sign for a game
- Expected: the gamepad
- Confidence: medium

### W-101 [low] Red cross on black is hard to see
- Pictures: #347, #356, #1162, #1163, #1167
- Screen: Full-screen cover view
- What is wrong: dark red cross with a faint ring on near-black
- Expected: light cross
- Confidence: high

### W-102 [medium] Sources page ends in a wall of repeated errors
- Pictures: #432, #45, #1001, #1002, #1003, #1004, #1181, #1193, #1197, #1198, #1199, #1200
- Screen: Metadata > Sources, bottom
- What is wrong: twelve red labels in capitals ("GOOGLE BOOKS BOOKS FAILING", "OPEN LIBRARY PEOPLE FAILING"), then every failed web address in full, then a "last error" line repeating two of them; the same failures are already printed on each source above
- Expected: one line: "10 sources did not answer because the server is offline"; details per source only
- Confidence: high

### W-103 [medium] Delete message says nothing credits the person when two works do
- Pictures: #400, #667, #668
- Screen: Metadata > People > Delete Alba Quainton-Pellworth
- What is wrong: the row and the person panel show 2 works and 1 quote, but the question says "Nothing credits them, so no work changes"
- Expected: say what will happen to the 2 works
- Confidence: medium — the row may count roles differently

### W-104 [low] Same picture buttons look different in two panels
- Pictures: #392, #395, #397, #402, #416, #418, #1061, #1063
- Screen: Details and person panel
- What is wrong: Details: pill buttons, Fetch with a magnifier, Paste URL with a chain; person panel: rounded rectangles, Fetch with a down arrow, Paste URL with an "open outside" arrow
- Expected: same shape and icons in both
- Confidence: high

### W-105 [low] Duplicate cards use the browser's blue radio buttons
- Pictures: #411, #412, #413, #414, #200, #201, #964, #993, #994, #995, #996, #1133, #1149, #1183, #1184, #1185, #1186, #1187, #1190, #1202
- Screen: Metadata > Characters > Possible duplicates
- What is wrong: bright blue round buttons in a red and cream app; the small count and book icon after each name sit above the name's line; heading "Possible duplicate" is repeated in every card under "Possible duplicates (2)"
- Expected: app-coloured radio buttons, count on the line, heading once
- Confidence: high

### W-106 [low] The same total is printed four or five times
- Pictures: #380, #383, #385, #386, #411, #437, #439
- Screen: Metadata and Settings tabs, desktop
- What is wrong: "43" appears in the sidebar, the page path, the tab, "all 43", "flagged 43" and "43 works shown"; in Settings an unexplained "1" or "3" sits in both the path and the tab
- Expected: once in the tab, once in the filter; the settings number needs a word
- Confidence: high

### W-107 [low] "Reset section" and "Fetch" belong to other content
- Pictures: #431, #433, #434, #431, #818, #822, #824, #826, #1132, #1133, #1134, #1135, #1141, #1143, #1151, #1172, #1173, #1174, #1181, #1182, #1191, #1193, #1203, #1205, #1206, #1207, #1210, #1219, #1221, #1223, #1228, #1229
- Screen: Metadata > Sources and Source files
- What is wrong: the Fetch button stays top right on tabs where it does nothing for the list shown
- Expected: only where it applies
- Confidence: medium

### W-108 [high] Large text cuts shelf titles to one short word
- Pictures: #458, #459, #460, #461, #468, #469, #470, #545, #548
- Screen: Library and Catalogue at 175% text
- What is wrong: the shelf keeps three columns, so titles read "A book", "The Ext", "Almana", "Marram", "Vellum"; several different works look the same; author and series lines do not grow at all and stay tiny under the huge titles
- Expected: two columns or two-line titles at large text; every line grows
- Confidence: high

### W-109 [high] Large text breaks words in the middle on board names
- Pictures: #478, #479
- Screen: Quotes boards at 175% text
- What is wrong: "Bengal / i Prover / bs", "Hindi Prover / bs", "Englis / h Prover / bs", "Speech / es"
- Expected: one column, or smaller type, so words stay whole
- Confidence: high

### W-110 [medium] Large text pushes the book title to the screen edge and loses the heart
- Pictures: #462, #549, #550, #559
- Screen: Book page at 175% text
- What is wrong: "Extraordinarily" runs to the very edge of the screen past the margin and the favourite button, present on other books, is not visible
- Expected: title wraps inside the margin; heart stays
- Confidence: high

### W-111 [low] Icons do not grow with the text
- Pictures: #457, #458, #463, #466, #471, #475, #480, #498, #502, #526, #530, #545, #546, #551, #560, #570, #644, #646
- Screen: Whole app at 175% text
- What is wrong: menu, three-dot, heart, sort and review icons stay at about 14px beside doubled words
- Expected: icons scale with the text
- Confidence: high

### W-112 [low] Second line of a note starts left of the first
- Pictures: #480, #484, #485, #840, #842
- Screen: Quote card with a two-line note
- What is wrong: the first line begins after the red bar, the next line begins under the bar, which is only one line tall
- Expected: bar as tall as the note, all lines indented
- Confidence: high

### W-113 [medium] Edit quote opens as an empty window
- Pictures: #450
- Screen: Checks > Edit
- What is wrong: only the title and a cross; no fields and no sign of loading
- Expected: show the fields at once, or a loading line
- Confidence: low — probably the moment before the fields arrive

### W-114 [low] Edit quote box is too short for the quote
- Pictures: #451, #736, #739
- Screen: Checks > Edit quote, desktop
- What is wrong: the fourth line of the quote is sliced through the middle while the window has free space
- Expected: box grows to fit the quote
- Confidence: high

### W-115 [high] Large text pushes controls past the right edge
- Pictures: #517, #518, #521, #546, #547, #634, #647, #648, #649, #650, #683, #684, #723, #724, #725, #727
- Screen: Theme and Source files at 175% text
- What is wrong: on Theme the Light/Dark switch runs off the screen ("Dark" cut, whole bar shifted down); on the Settings card the "Dark" choice is hidden altogether with no fade; on Source files "Attach from folder" lies over the title and is cut by the screen edge
- Expected: the switch wraps or shrinks; nothing leaves the screen
- Confidence: high

### W-116 [medium] Large text breaks names in the middle in lists and menus
- Pictures: #510, #511, #512, #513, #523, #537, #543, #544, #548, #563, #571, #582, #725
- Screen: Sources, Saved words, Search, section menu at 175% text
- What is wrong: "Wikime/dia", "Letterb/oxd", "Fando/m", "Wikida/ta", "Catalog/ue", "Antholo/gies", "Extraordinaril/y"; the menu stays narrow although the screen is mostly empty
- Expected: menus and name columns widen; words break only between words
- Confidence: high

### W-117 [medium] Anthology cover cuts its own title
- Pictures: #493, #494
- Screen: Anthology page at 175% text
- What is wrong: the first and last lines of the title are sliced by the cover's top and bottom
- Expected: cover grows with the title, or the title gets smaller
- Confidence: high

### W-118 [low] Some row labels ignore the text size
- Pictures: #534, #535
- Screen: Profile at 175% text
- What is wrong: "Switch account", "Log out" and "Rebuild search index" stay tiny beside doubled buttons
- Expected: labels grow like everything else
- Confidence: high

### W-119 [low] "COVER" placeholder breaks into COVE / R
- Pictures: #537, #895, #979, #1061, #1164, #1168
- Screen: Search results at 175% text
- What is wrong: the word on the empty cover is split
- Expected: no word, or an icon
- Confidence: high

### W-120 [low] "i" help mark falls onto its own line
- Pictures: #506, #683, #684
- Screen: Characters console at 175% text
- What is wrong: the mark sits alone under "Speaker & character remap" and touches the next line
- Expected: stays with the last word
- Confidence: high

### W-121 [high] Large text spills count labels out of their boxes
- Pictures: #575, #581, #587, #592, #609, #610, #613, #614, #617, #618, #653, #661, #666, #676, #680, #687, #691, #696, #701, #705, #709, #714
- Screen: Details, character and company panels at 175% text
- What is wrong: "QUOTES" crosses the edge of its box and "FAVOURITES" runs off the screen as "FAVOURI"
- Expected: boxes stack, or the label goes under the number
- Confidence: high

### W-122 [high] Large text makes the character panel unreadable
- Pictures: #579, #580, #581, #586, #588, #608, #610, #612, #614, #616, #618, #652, #660, #685, #686, #688, #690, #699, #700, #702, #703, #704, #706, #708, #713
- Screen: Character panel at 175% text
- What is wrong: "FIRST APPEARS" and "AGE HERE" print over each other; values read "not se", "Not named y", "Credited" and "Who they are he" are cut
- Expected: one field per row at large text
- Confidence: high

### W-123 [low] Values touch their labels on the context sliders
- Pictures: #565
- Screen: Details > Context size at 175% text
- What is wrong: "SHOWN AFTER A QUOTEInherited" with no gap
- Expected: a gap, or the value on the next line
- Confidence: high

### W-124 [medium] Two drop-down lists open at the same time
- Pictures: #684
- Screen: Characters console at 175% text
- What is wrong: the "choose a title" list stays open while the "every work" list opens over it; both show a highlighted row
- Expected: opening one list closes the other
- Confidence: high

### W-125 [low] The same game shows different fields in two places
- Pictures: #591, #678
- Screen: Details of one game
- What is wrong: opened from the game page it says Studio, Publisher and Series; opened from People it says Director and Collection
- Expected: one set of fields per kind of work
- Confidence: high

### W-126 [medium] In dark mode red buttons mix white and black writing
- Pictures: #454, #723, #726, #730, #732, #734, #746, #748, #797, #798, #799, #767, #787, #800, #804, #818, #826, #828, #844, #845, #1222
- Screen: Whole app, dark
- What is wrong: "Add" and "Sign in" are black on salmon in some pictures, while "Add", "Confirm", "Info" and "Fetch to server" are white on salmon, sometimes on the same screen as a black plus; white on the pale salmon is hard to read
- Expected: one writing colour with enough contrast
- Confidence: high

### W-127 [low] Help pop-up not centred
- Pictures: #716, #717, #718, #727
- Screen: Sources and Theme at 175% text
- What is wrong: the pop-up has 28px on its left and touches the screen edge on its right
- Expected: equal margins, as on Server and Profile
- Confidence: high

### W-128 [low] "none" is wider than its box
- Pictures: #738, #741
- Screen: Edit quote > Sticker
- What is wrong: the word crosses both sides of its frame
- Expected: box fits the word
- Confidence: high

### W-129 [low] Sign-in lines are lower-case and technical
- Pictures: #744, #746, #747, #745, #797, #798, #844, #845, #893, #894, #1059, #1060
- Screen: Sign in and first run
- What is wrong: "invalid credentials", "locked out? an admin can reset your password", "onboarding closes once a user exists"
- Expected: "Wrong username or password." and full sentences like the rest of the app
- Confidence: high

### W-130 [low] First run stays light on a dark device
- Pictures: #744, #745
- Screen: First run in the dark set
- What is wrong: the page is cream while the sign-in page in the same set is dark
- Expected: follow the device
- Confidence: low — the test may not have had a theme set yet

### W-131 [low] "Yours" is glued to the font above it
- Pictures: #785, #786, #59, #301, #302, #440, #441, #830, #831, #1210, #1219, #1229
- Screen: Settings > Language and font
- What is wrong: the heading "Yours" sits 6px under the last built-in font, while "Built in" has 20px above it
- Expected: same gap above both headings
- Confidence: high

### W-132 [low] First box jammed under the header
- Pictures: #792, #268, #272, #276, #311, #373, #427, #767, #768, #809, #811, #812, #815, #816, #838, #1107, #1108, #1109, #1110, #1111, #1112, #1114, #1122, #1124, #1128, #1132, #1153, #1268, #1269, #1270
- Screen: Profile, Quotes, anthology page
- What is wrong: the first box or the back button starts 1–4px below the header bar; other screens leave about 28px
- Expected: one top gap everywhere
- Confidence: high

### W-133 [low] "i" mark sits lower than its heading
- Pictures: #792, #793, #69, #311, #312, #427, #838, #839
- Screen: Profile > Change password
- What is wrong: the mark hangs 4px below the line of the words; on "Switch account" it is level
- Expected: level with the heading
- Confidence: high

### W-134 [low] Counts in headings have no icon
- Pictures: #749, #754, #758, #760, #761, #766, #6, #22, #257, #800, #804, #808, #809, #811, #812, #814, #815, #847, #851, #890, #891
- Screen: Library, Catalogue, Quotes, anthology and film headings
- What is wrong: "29 books · 635 quotes", "14 titles · 98 film lines", "5 boards", "6 lines" are plain words, while the cards under them and the consoles use the quote icon beside the number
- Expected: the icon of the thing beside each count
- Confidence: high

### W-135 [low] Two Add buttons on Home, and grey-weight buttons in red
- Pictures: #799, #256, #321
- Screen: Home, desktop
- What is wrong: "Add" is in the header and again 80px below; help and the three dots are as solid red as Add
- Expected: one Add; help and menu quiet
- Confidence: high

### W-136 [low] Buttons that are off look barely there in the dark theme
- Pictures: #751, #753, #756, #758, #767, #790, #800, #804, #811, #818, #822, #828, #834, #836, #840, #843
- Screen: Book and film pages, filters, dark
- What is wrong: the "favourites" filter outline and the off choices in Stray marks almost vanish into the background
- Expected: visible outline and text
- Confidence: medium

### W-137 [low] A book without quotes hangs lower than its neighbours
- Pictures: #800, #749, #6, #257, #322, #458, #847
- Screen: Library
- What is wrong: the first cover has an extra dark strip under it, so its title sits 5px below the titles beside it
- Expected: titles on one line; the strip, if it means something, inside the cover
- Confidence: high

### W-138 [medium] Sign-in page stays English for a Bengali reader
- Pictures: #844, #845
- Screen: Sign in, Bengali
- What is wrong: every label, the error and the hint are English, and there is no language choice on this page although first run has one
- Expected: page in the reader's language, or a language list on it
- Confidence: medium — the page may not know the language before sign-in

### W-139 [low] Bengali labels are pulled apart into separate letters
- Pictures: #847, #849, #850, #856, #858, #865, #868, #872, #881, #886
- Screen: Bengali: cover placeholder, small labels, empty message
- What is wrong: the wide letter spacing meant for English capitals is applied to Bengali, so the word for "cover" reads as three loose pieces
- Expected: no extra letter spacing on Bengali
- Confidence: high

### W-140 [low] Search result cards of one book line up unevenly
- Pictures: #842, #840
- Screen: Search results, desktop
- What is wrong: "Books" cards in one row have different heights, and an expander arrow sits left under quotes but centred under notes
- Expected: equal heights; arrow in one place
- Confidence: high

### W-141 [low] Count badge on the picture-framing tick is cut off
- Pictures: #896, #898, #1062, #1064
- Screen: Choose a cover or portrait, phone
- What is wrong: the red tick sits in the very corner of the sheet, so its small "1" badge is sliced by the sheet edge and the tick is squeezed into an oval
- Expected: tick and badge fully visible with the usual margin
- Confidence: high

### W-142 [low] Bengali labels mix with English ones in capitals
- Pictures: #857, #858, #860, #861
- Screen: Quote cards, Bengali
- What is wrong: "BENGALI" and "HINDI" stay English beside the Bengali word for proverb, and months such as "11 মার্চ 1952" mix Bengali words with Western digits
- Expected: language names in Bengali and one style of digits
- Confidence: high

### W-143 [low] Search keywords for Bengali readers are English only
- Pictures: #865
- Screen: Search suggestions, Bengali
- What is wrong: tag:, colour:, author: and the rest are English words with no Bengali explanation; only the tiny right-hand word is translated
- Expected: Bengali name or explanation beside each
- Confidence: medium — the typed words may have to be English

### W-144 [low] Bengali tag line is two words apart from its icon row
- Pictures: #868, #869, #955, #956, #957, #958, #959, #960
- Screen: Works list, Bengali phone
- What is wrong: the medium icon and the quote count each take a line of their own above the red labels, so every row is very tall
- Expected: icon, author and count on one line
- Confidence: high

### W-145 [medium] Pressing a year or genre lands on a search hidden by its own suggestion list
- Pictures: #917, #923, #925, #926, #954, #1088, #1098
- Screen: Film, show or game page > year or genre, phone
- What is wrong: the results are there underneath, but a list of keywords opens by itself over the whole screen and even over the bottom bar; the reader sees no sign of the year or genre they pressed
- Expected: results shown at once with the chosen filter visible; suggestions only when the box is tapped
- Confidence: high

### W-146 [medium] Chosen filter is scrolled out of sight
- Pictures: #956, #957, #958, #959, #960
- Screen: Metadata > a problem count > Works list, phone
- What is wrong: after pressing "no author", "no cast", "no series" and so on, the pill row starts at "all" and no pill looks chosen, so the short list has no explanation
- Expected: row scrolled to the chosen pill
- Confidence: high

### W-147 [low] Frame numbers on the film strip change every visit
- Pictures: #911, #918, #920, #921, #924, #928, #929, #1082, #1089, #1091, #1092, #1093, #1094, #1095, #1096, #1097, #1100, #1101, #1102, #1103, #1104, #1105, #1106
- Screen: Film, show and game pages
- What is wrong: the same first line is 37A, 11A, 16A, 36A on different visits; the number looks like a reference but is random
- Expected: a fixed number per line, or none
- Confidence: high

### W-148 [low] Colour names in the category menu are paler than the real colours
- Pictures: #908, #921, #928, #930, #935, #937, #1048, #1066, #1068, #1073, #1084, #1085, #1116, #1121, #1100
- Screen: Colour menu on quote cards
- What is wrong: only the chosen circle has its true colour, the other five are washed out, so none match the dots on the cards
- Expected: same colour in menu and on card; ring marks the chosen one
- Confidence: high

### W-149 [low] Film pages count their lines, book pages do not
- Pictures: #905, #919
- Screen: Book page and film page, phone
- What is wrong: "6 lines" stands above the filter row on films and games, but books show no number of quotes there
- Expected: same line on both
- Confidence: high

### W-150 [medium] Merge button runs past its card and off the screen
- Pictures: #964, #993, #994, #995, #996
- Screen: Metadata > Characters > possible duplicates, phone
- What is wrong: with a longer name the "Merge into ..." button is wider than its card and is cut by the right edge of the phone; the page can probably be dragged sideways
- Expected: button stays inside the card, text wraps or is shortened to "Merge"
- Confidence: high

### W-151 [low] After one merge the next duplicate card loses its choice
- Pictures: #996, #1187
- Screen: Metadata > Characters > possible duplicates
- What is wrong: neither name is ticked any more, yet the button still says which name it will keep
- Expected: first name stays chosen, or the button waits for a choice
- Confidence: high

### W-152 [low] Round download button is cut by the right edge
- Pictures: #962, #963, #986, #987, #988, #990, #992
- Screen: Metadata > People, phone
- What is wrong: the filter row is a few pixels too wide, so the last button is half faded out
- Expected: row fits, or the button moves
- Confidence: high

### W-153 [medium] People fetch says 49 fetched but nothing changed
- Pictures: #963, #986
- Screen: Metadata > People > Fetch missing
- What is wrong: red line reads "people: 49 fetched · 20 failed (lookup failed — try again in a moment)" while the counts still say 69 without links and 69 without photo; the line is jammed under the header with a large gap below
- Expected: say what was really found, in normal words, placed with the list
- Confidence: medium — the server is offline, which may cause the odd count

### W-154 [low] Look up on a work gives a lone button and no result
- Pictures: #980, #984, #1165, #1169
- Screen: Metadata > Works > look up, phone
- What is wrong: after pressing the magnifier only "Browse other matches..." appears; nothing says that no match was found
- Expected: a line with the result, then the button
- Confidence: medium — could be offline

### W-155 [low] "Found files" opens the Checks menu, not the found files
- Pictures: #967
- Screen: Metadata > Found files
- What is wrong: the reader lands on a two-line menu and must press "Files" again
- Expected: open the Files check directly
- Confidence: medium — the picture may be early

### W-156 [low] Changed count does not match the marks
- Pictures: #1012, #1014, #1015, #1016, #1017, #1018, #1019, #1020, #1221, #1222, #1223, #1224, #1225, #1226, #1228
- Screen: Settings and Theme, phone
- What is wrong: the count says 3 (or 2) but only one red dot, or none, shows which settings differ
- Expected: a dot on every changed setting
- Confidence: high

### W-157 [low] Dark colour circle vanishes in dark mode
- Pictures: #1013, #1222
- Screen: Settings > Colours, dark
- What is wrong: the near-black circle sits on a near-black pill and only a hair-thin ring shows
- Expected: a visible outline
- Confidence: high

### W-158 [low] Colour names start with small and capital letters
- Pictures: #1014, #1015, #1016, #1018, #1019, #1020, #1225, #1231
- Screen: Settings > Colours
- What is wrong: "Cream", "White", "Night", "Ink" but "terracotta", "ochre", "olive", "slate"; "release line" and "stable" on the Server page are small too
- Expected: same style
- Confidence: high

### W-159 [low] Scan button moves to its own row while scanning
- Pictures: #1005
- Screen: Metadata > Source files > Scan, phone
- What is wrong: a red Stop button takes its place and the grey "Scanning..." button drops below, pushing the whole page down
- Expected: Stop replaces Scan in the same spot
- Confidence: high

### W-160 [medium] Version on the chosen Settings line cannot be read
- Pictures: #1021
- Screen: Menu, Settings chosen, phone
- What is wrong: the small "vdev" at the right of the red Settings line is dark brown on red and practically invisible
- Expected: white, like the word beside it
- Confidence: high

### W-161 [low] "Copied" is told in two ways
- Pictures: #1025, #1028, #1037, #1214, #1217, #1233, #1236, #1244
- Screen: Settings > Server
- What is wrong: one copy button drops a small "copied" line into the page and pushes everything down, another shows a black pop-up
- Expected: one way, no jump
- Confidence: high

### W-162 [low] Bulk accept shows odd numbers
- Pictures: #1046, #1051, #1252, #1257
- Screen: Checks > Stray marks > select
- What is wrong: "5 selected" beside "Accept 4", and "1 selected" beside a grey "Accept 0", with no reason given; the other button says "Ignore these"
- Expected: say "1 cannot be corrected automatically" and hide a button that would do nothing
- Confidence: high

### W-163 [medium] Files check says 2 files but shows none
- Pictures: #1040, #1246
- Screen: Checks > Files, phone
- What is wrong: "2 files in your folders matched no work." is followed only by a link to scan again; the two file names are nowhere, so the reader cannot act
- Expected: list the files with a way to link each
- Confidence: high

### W-164 [low] Page name printed twice in a row
- Pictures: #1039, #1040, #1139, #1247, #1248, #1249, #1250, #1251, #1252
- Screen: Checks > Stray marks and Files, phone
- What is wrong: header says "Stray marks" and the page begins with "Stray marks" again, but after a refresh the second one is gone; the Files page starts with a lone folding heading
- Expected: one title, same layout each time
- Confidence: high

### W-165 [low] Rebuild result hides behind the bottom bar
- Pictures: #1056
- Screen: Profile > Rebuild search index, phone
- What is wrong: the red result line starts at the bottom edge, covered by the bar, so only "Se" can be read
- Expected: scroll it into view or use a pop-up
- Confidence: high

### W-166 [low] Switch account form is worded oddly
- Pictures: #1055, #1268
- Screen: Profile > Switch, phone
- What is wrong: "Leaving journey-reader. This browser signs out of it.", "Their password", and a hint under a grey button
- Expected: "Sign in to another account", "Password"
- Confidence: high

### W-167 [low] Picture framing step reads like an instruction sheet
- Pictures: #896, #898, #1062, #1064
- Screen: Choose cover or portrait
- What is wrong: title "Frame — COVER" and the capital line "Shown as a 2:3 picture — the frame is all that is kept"; nothing says the picture can be moved
- Expected: "Adjust cover" and "Drag to move, slide to zoom"
- Confidence: medium

### W-168 [low] Totals ignore the favourites filter
- Pictures: #1065, #1081, #1114, #1115, #1117, #1122
- Screen: Library and Catalogue shelf, favourites on
- What is wrong: only 7 books are shown but the line still says "29 books · 635 quotes"; 12 films are shown under "14 titles"
- Expected: "7 of 29 books"
- Confidence: high

### W-169 [low] Small counts are glued under the big number
- Pictures: #1066, #1068, #1070, #1074, #1083, #1084, #1085, #1091, #1093, #1100, #1101, #1103, #1106
- Screen: Book, film and show page, desktop
- What is wrong: the "7 favourites" or "1 noted · 1 tagged" line touches the "36 quotes" line above, while every other line has air
- Expected: normal line gap
- Confidence: high

### W-170 [low] Hearts on covers differ in size
- Pictures: #1065, #1081
- Screen: Shelf with favourites on
- What is wrong: some hearts are clearly smaller than their neighbours
- Expected: one size
- Confidence: low — may be caught mid-animation

### W-171 [low] Colour menu floats with nothing to hang on
- Pictures: #1116, #1121
- Screen: All quotes and boards, colour menu, desktop
- What is wrong: the colour button it came from disappears as soon as the menu opens, so the list hovers over the middle of the card and even above it
- Expected: button stays visible while its menu is open
- Confidence: high

### W-172 [low] Colour is chosen in two ways on the same card
- Pictures: #1100, #1120
- Screen: Quote cards, desktop
- What is wrong: book, film and game cards show six colour dots in a row, cards on the Quotes boards show one dot with a drop-down
- Expected: one way
- Confidence: high

### W-173 [low] Three rows of near-empty space above the quotes
- Pictures: #1107, #1108, #1112, #1114
- Screen: All quotes and boards, desktop
- What is wrong: "All boards", then a small count with Export, then favourites with sort, each on its own mostly blank row, pushing the quotes down by a fifth of the screen
- Expected: one row
- Confidence: high

### W-174 [low] Fetch result is red, technical and pushes the page down
- Pictures: #1136, #1152, #1173, #1183, #1192, #1204
- Screen: Metadata > Fetch, desktop
- What is wrong: "0 covers fetched/upgraded · 0 details filled · 29 left as-is (no higher-res source)" appears in tiny red letters above the tabs, moving everything 40 pixels down
- Expected: a neutral pop-up such as "Nothing new was found for 29 works"
- Confidence: high

### W-175 [low] Settings opens with a log search in the header
- Pictures: #1138, #1211, #1212, #1213, #1220, #1227, #1230, #1231, #1232, #1238
- Screen: Settings > Server, desktop
- What is wrong: the header search is limited to "system logs" on a page mostly about updates and connections, so searching for a book finds nothing
- Expected: header search stays on everything; the logs card has its own search
- Confidence: medium

### W-176 [low] Empty box for one action takes a full-width card
- Pictures: #1152, #1133, #1149, #1153, #1154, #1155, #1156, #1157, #1158, #1159, #1160, #1161, #1162, #1163, #1165, #1167, #1171, #1183, #1184, #1185, #1186, #1187, #1188, #1190, #1202
- Screen: Metadata > Works and Characters, desktop
- What is wrong: "Duplicate works" with a lone magnifier, and "Speaker & character remap" with one drop-down, each fill a full-width grey card above the list
- Expected: a single button or a slim row
- Confidence: high

### W-177 [low] Updates card is half width beside nothing
- Pictures: #1138, #1211, #1212, #1220, #1227, #1230, #1231, #1232
- Screen: Settings > Server, desktop
- What is wrong: the first card stops at the middle of the page while all cards below are full width
- Expected: same width as the others
- Confidence: high

### W-178 [low] Delete drops to a second row under a long selection bar
- Pictures: #1162
- Screen: Metadata > Works, all selected, desktop
- What is wrong: five wide buttons do not fit, so Delete sits alone below and the close cross moves down beside it
- Expected: shorter labels, or the rest in a menu
- Confidence: high

### W-179 [low] Search says "type to search" over a filled search box
- Pictures: #1179, #1270
- Screen: Metadata > People > work count > Search
- What is wrong: the box already holds "Alba Callender" but the page still says "type to search your books, annotations, movies, and dialogues"
- Expected: "Searching..." or the results
- Confidence: low — probably caught just before the results arrive

### W-180 [low] "No duplicates" says it twice, with a typed tick
- Pictures: #1153
- Screen: Metadata > Works > duplicate scan
- What is wrong: "no duplicate works found ✓" stands at the left while "0 groups" stands at the right, and the tick is a text character rather than the app's own icon
- Expected: one line with the app's tick
- Confidence: high

### W-181 [low] Failed lookup message sits far from its row
- Pictures: #1180
- Screen: Metadata > People > fetch for one person
- What is wrong: "lookup failed — try again in a moment" appears at the top of the list, pushing all rows down; for a person lower in the list it would be off screen
- Expected: message on the row or a pop-up
- Confidence: medium

### W-182 [medium] "No characters yet" shown while 65 exist
- Pictures: #1184
- Screen: Metadata > Characters > in no work
- What is wrong: the filter finds none, but the page says "No characters yet. They arrive with a film's cast, or add one on a work." directly under two duplicate characters
- Expected: "Every character is in a work."
- Confidence: high

### W-183 [low] Setting up a source takes two pencils
- Pictures: #1194, #1195, #1196
- Screen: Metadata > Sources > pencil
- What is wrong: pressing the pencil opens a line that only repeats the logo with "Google Books key" and another pencil; Amazon says "not set" for the domain but nothing for the cookie
- Expected: open the field directly and say "not set" for each
- Confidence: high

### W-184 [low] Multi-author credits is four unexplained signs
- Pictures: #1197, #1198, #1199, #1200
- Screen: Metadata > Sources, last card
- What is wrong: the card holds buttons with a comma, a semicolon, "&" and "and" and no sentence; switched off, the comma and semicolon are almost invisible
- Expected: a line such as "Split names at" and visible off buttons
- Confidence: high

### W-185 [low] Connect error is glued to its button
- Pictures: #1212, #1213, #1232
- Screen: Settings > Server > Connect
- What is wrong: "Enter the Audiobookshelf username and password." touches the button from below, and the empty fields are not marked
- Expected: a normal gap and the fields outlined
- Confidence: high

### W-186 [low] Changed count is coloured in three ways
- Pictures: #1210, #1211, #1219, #1221, #1222, #1223, #1228, #1229
- Screen: Settings tabs, desktop
- What is wrong: the same "1" is a filled red circle on the chosen tab, an outlined red circle in the path and plain grey on the other tab
- Expected: one look
- Confidence: medium

### W-187 [medium] KOReader setup sends notes to a queue the web does not have
- Pictures: #1214, #1215, #1216, #1217, #1233, #1234, #1235, #1236
- Screen: Settings > Server > KOReader
- What is wrong: "The note waits in your import queue for approval" but nothing on the web is called an import queue, so the reader cannot find it
- Expected: say where to approve it, for example "in the Tippani app"
- Confidence: medium — the queue may exist elsewhere

### W-188 [low] KOReader card is out of order and uneven
- Pictures: #1213, #1214, #1215, #1216, #1217, #1233, #1234, #1235, #1236
- Screen: Settings > Server > KOReader
- What is wrong: "Steps" is a small label squeezed beside "Check again", the four steps are not numbered and start 8 pixels further right than all other text, and the plugin copy instruction stands above them as a loose line
- Expected: one numbered list with the button after it
- Confidence: high

### W-189 [low] Pairing code has no Copy button
- Pictures: #1215, #1234
- Screen: Settings > Server > KOReader
- What is wrong: both addresses have Copy, the code between them does not, and it sits in a full-width box that looks like a field to fill in
- Expected: large plain code with Copy
- Confidence: high

### W-190 [low] Fetch error appears at the bottom, far from the button
- Pictures: #1237
- Screen: Settings > Server > Speech models
- What is wrong: pressing "Fetch to server" on the second model puts the red line under the fourth, 380 pixels lower
- Expected: error under the model pressed, or buttons off while offline
- Confidence: high

### W-191 [low] "Load older" touches the log box
- Pictures: #1238, #1239, #1240, #1242, #1243, #1244, #1245
- Screen: Settings > Server > System logs
- What is wrong: no space between the box and the button, while other buttons there have a gap
- Expected: normal gap
- Confidence: high

### W-192 [low] Closing a book on Stray marks changes what "select all" means
- Pictures: #1253, #1263
- Screen: Checks > Stray marks, desktop
- What is wrong: closing one book turns "select all 5" into "select all 4", and closing the only book removes the line, although the filter chips still count everything
- Expected: the same total whether books are open or closed
- Confidence: high

### W-193 [low] Good news is written in warning red
- Pictures: #1056, #1269
- Screen: Profile > Rebuild search index
- What is wrong: "Search index rebuilt — search should work again." is in the red used for errors, and it stays as a line while other results are pop-ups
- Expected: neutral colour in the usual pop-up
- Confidence: high

### W-194 [low] Password rule is only the hint "new password (8–20)"
- Pictures: #1055, #1268, #1269
- Screen: Profile > Change password
- What is wrong: the fields have no labels, the rule does not say characters, and it vanishes once typing starts
- Expected: labels above the fields and "8 to 20 characters" below
- Confidence: high

### W-195 [low] Stray marks leaves half the page empty and still cuts the title
- Pictures: #1248, #1249, #1250, #1256, #1258, #1260, #1262, #1265, #1266
- Screen: Checks > Stray marks, desktop
- What is wrong: one book uses the left half only; its title and the before and after lines end in "..." beside 500 empty pixels
- Expected: use the full width when there is one column
- Confidence: high
