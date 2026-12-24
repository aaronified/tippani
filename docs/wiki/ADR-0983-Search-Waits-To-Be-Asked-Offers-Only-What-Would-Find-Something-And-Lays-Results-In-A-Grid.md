# ADR-0983: Search waits to be asked, offers only what would find something, and lays results in a grid

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

A review of the web UI's search screens (issue #164) turned up these, and each changes an earlier choice.

**THE FIELD LIST OPENS ON A TAP, A KEYSTROKE OR THE DOWN ARROW, NOT ON FOCUS.** The box takes focus on arrival, so a year or a
genre pressed on a film's page landed on Search with the list drawn over the results it had asked for. A phone that arrives with
a question already asked also leaves the box unfocused, so the keyboard stays down; a desk keeps the cursor in the box.

**THE LIST SPEAKS PLAINLY AND IS SHORT.** Each row is the field's word with the thing to type beside it (`tag:love`). It opens on
the fields people reach for and More shows the rest. The words "narrows" and "widens" are gone from it; the Filters panel still
says which of the two a second pick does.

**THE FILTERS PANEL LEAVES OUT A VALUE THAT WOULD FIND NOTHING.** It used to draw it pale, on the argument that a value which
disappears leaves a reader doubting their own library. In use, a search that matched nothing drew screens of pale pills nobody
could read. A chip that is on stays, so it can be taken off, and a panel with nothing to offer says so. A language chip is now
counted like the other either-or fields, against everything but itself, or every other language would vanish beside it.

**ONE ENTRY PER LANGUAGE.** The rows hold what was typed or imported, so `bn` and `Bengali` were two filters. The panel and the box
group them under the English name, or the reader's own name for it, and the chip sends every stored spelling. The stored rows are
not rewritten: what a row says is the reader's.

**ONE SEARCH BOX TO A SCREEN.** The shell's field is not drawn on Search, and the Metadata consoles draw their own box only on a
phone, where there is no shell field.

**RESULTS ARE A GRID, NOT A MASONRY.** Cards of one row are one height. A work with at least a row's worth of matching quotes takes
the whole row and lays them side by side, as does a card that is alone in its section and holds more than one. Masonry, kept for
the boards, ended each card where its own words ended and left one work running down a column beside two empty ones. Cards stay in
relevance order, except that a later card may fill the gap a whole-row card leaves before it.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
