# ADR-0984: Every sheet is answered in its head, the dark accent takes one ink, and the key to the top waits for an upward scroll

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

A review of the web UI's Home, help, menus, sheets and buttons (issue #167) turned up these, and several change an earlier choice.

**A SHEET HAS ONE LAYOUT.** A phone had three: the panel's ✓ ✕ on the right, the form sheet's ✕ on the left with its ✓ on the
right, and a form with a ✕ above and Cancel and Create below. The panel's is the one kept: Back on the left where there is
somewhere to go back to, the title in the middle, and the ✓ with its ✕ together on the right. New board, New anthology, the add
surface's board door and an entry's note register their form with the head (ADR-0497), so they draw no buttons of their own.

**A TITLE WRAPS BEFORE IT IS CUT, EXCEPT A NAME BEING ADDED TO.** ADR-0798 keeps the add surface's header on one line when it
names a work or a board, and that stands; the issue's first example is that header.

**THE DARK ACCENT TAKES ONE INK.** Red buttons in the dark mixed cream and near-black writing, and neither colour of fill read well
under both. Every writing colour on a dark accent is now the near-black `--on-accent`, the dark fills are lightened to carry it,
and the scrim that darkened them for pale writing is off in the dark.

**THE BACK-TO-TOP KEY COMES ONLY ON THE WAY UP.** ADR-0728 drew it from a quarter of the way down. It lies over the cards, so it
covered the line being read; a reader going down does not want the top. It keeps ADR-0728's distances, and now also waits for a
scroll of eight pixels upward, the threshold the dock already uses.

**HOME DRAWS ONE ADD AT A DESK.** The top bar has it there, so the page's own is for the phone, and the bar's help and menu keys
are quiet beside it. The word "Home" above them is read by a screen reader and not drawn.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
