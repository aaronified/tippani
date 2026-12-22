# Web findings: verification

Each of the 195 findings was checked against its picture; doubtful ones against the web source. 17 rejected, 1 merged, 177 confirmed and filed.

## Rejected

| Finding | Why |
|---|---|
| W-007 | Shelf titles scroll under a fade (`NameScroll`), which the standing rule allows |
| W-053 | Icon-only verbs are the house style |
| W-060 | Deliberate plain-language labels |
| W-092, W-093, W-124 | The screenshot driver's fallback programmatic click skipped the outside-click close; a real press closes the list |
| W-097 | Varied silhouettes are deliberate (`silhouette.jsx`) |
| W-106 | Count badges are by design |
| W-113, W-179 | Picture taken before the content arrived |
| W-130 | No theme had been chosen; not reproducible from the pictures |
| W-143 | The search keywords are typed syntax |
| W-147 | Frame numbers are random per visit by design (`Movies.jsx`) |
| W-154 | The server was offline; not confirmed |
| W-163 | Counts only by design; naming the files is a new feature |
| W-170 | Heart caught mid-animation |
| W-175 | Header search scoped to the section is by design, and the chip removes it |

## Merged

W-129 into W-058.

## Changed

| Finding | Change |
|---|---|
| W-014 | medium to high. Cause: the single-book fetch does not select the counts |
| W-108 | high to medium: the titles scroll; the fault is three columns at large text |
| W-028 | medium to low: the guillemets are the server's deliberate match markers; draw them as a highlight |
| W-006 | Cause: `ExpandableText` puts no `dir="auto"` on the quote |
| W-021 | Cause: the ellipsis does not render because the name is a button inside `.record-row-name` |
| W-051 | Cause: `QuoteEditDialog` passes `dirty={true}` |
| W-065 | The tick means "you already have this board"; it reads as selected |
| W-084 | Cause: `ShareDialog` is not portalled to the document body |
| W-085 | Cause: a second English sentence is typed into `Library.jsx` after the translated one |
| W-145 | Cause: the search box autofocuses and opens its suggestions on focus |
| W-155 | Cause: the button goes to `/checks`, not the Files tab |
| W-182 | Cause: the empty message ignores the filter |
