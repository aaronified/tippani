# ADR-0989: A board's name is printed on its page at every width

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

**Decided.** A board's own page shows its heading at a desk as it does on a phone, in the header row beside the way back,
the count and the sort (issue #235).

**Why.** A heading is normally left off the screen because the top bar names the page. The desktop crumb stops at 34
characters, so a longer board name was printed whole nowhere on the page the reader had opened to read it. A shortened
name and a short one look alike, and this is a screen where the name is what is being read.

**Rejected:** a wider crumb, which only moves the length at which it happens and takes the room from the search field; and
showing the heading only when the crumb is cut, which needs a measurement to decide something a short name costs nothing to
show.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
