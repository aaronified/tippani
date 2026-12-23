# ADR-0982: A stray mark is highlighted from parts the server sends, and a folded work still counts

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built. From issue #163, a screenshot review of Checks › Stray marks and the quote editor. The issue
  names what is wrong and what each screen should show; the choices past that wording are Claude's, open to the owner's reversal.

**What was decided.**

1. **The server sends each snippet in three parts**, before, match and after (`snippet_parts`, `after_parts`), and the page
   highlights the middle one. A match with no width, such as a soft hyphen, is drawn as a bar. The marked strings `snippet` and
   `after_snippet` stay, because the phone app reads them.
2. **A snippet's context is 60 characters each side**, counted in characters where it was 32 bytes, so a Bengali line is no
   longer cut to a third of an English one or through a letter.
3. **Folding a work does not change what "select all" means.** It ticks every find the rule filter and the search leave,
   folded or not, and the bar says how many are ticked. This reverses the first cut of
   [ADR-0928](ADR-0928-Checks-Is-Three-Tabs-And-Stray-Marks-Group-By-Work.md)'s grouping, where a folded work was left out.
4. **A button that would do nothing is not drawn.** With only unfixable finds ticked there is no "Accept 0", and the bar says
   how many cannot be corrected automatically.
5. **An edit form says for itself what has changed**, so its tick is plain until a press would save something, whether the form
   was opened from Checks or from the work's page. It was lit on open in the first and never lit in the second.

**Rejected.** Reading the marked string back into parts in the browser: French quotes its speech in the same two characters the
marker uses. Leaving folded works out of "select all" and saying so on the line: the chips above it count everything, and two
totals on one screen need explaining.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
