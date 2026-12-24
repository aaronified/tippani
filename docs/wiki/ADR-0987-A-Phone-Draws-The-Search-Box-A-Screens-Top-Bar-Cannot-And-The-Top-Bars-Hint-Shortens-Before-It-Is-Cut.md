# ADR-0987: A phone draws the search box a screen's top bar cannot, and the top bar's hint shortens before it is cut

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

**THE SYSTEM LOGS AND STRAY MARKS FOLLOW ADR-0983's ONE BOX.** Both are narrowed by the top bar's search field. The system
logs card drew a second field on a desk and none on a phone, where there is no top-bar field; Stray marks had none on a
phone either. Each now draws its own box only on a phone, as the Metadata consoles do (issue #195).

**THE HINT IS SHORTENED WHEN IT WOULD BE CUT.** The field shares the bar with the breadcrumb and the Add button, so at
large type "Search this book…" beside its chip does not fit. The bar measures it, and where it does not fit the hint reads
"Search…": the chip beside it still names where. Where the field's contents would still run over, the chip takes the
screen's short name. The field's accessible name keeps the whole sentence.

**Rejected:** a breakpoint on the window or the type size, since what fits also turns on the face, the language and the
screen's name; and a wider field, which takes the room from the breadcrumb.

See also: [ADR Index](ADR-Index.md) · [ADR-0983](ADR-0983-Search-Waits-To-Be-Asked-Offers-Only-What-Would-Find-Something-And-Lays-Results-In-A-Grid.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
