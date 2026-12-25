# ADR-0988: A cross is red when it discards, and a way out is plain

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

**Decided.** A ✕ is red when pressing it discards something: the refusal of a row, the removal of a chip or a link, the cancel
beside a ✓. A ✕ that only closes is plain. The colour stays on the drawing, so a discarding cross needs nothing from its
caller, and a way out says `plain`. A dialog, a phone sheet and a panel are asked one question, whether they are drawing a ✓,
and none of them takes a say from the caller: the `closeDanger` a form dialog used to be handed is gone (issue #199).

**Why.** Every cross in the app had been made red. On a sheet with nothing to discard (help, the list of what needs work, the
file picker) the danger colour warned about closing a list. A ✓ is what makes a ✕ the discarding half of a pair.

**What follows.** A dialog whose verbs are all buttons in its body, with no ✓ in its head, closes with a plain ✕. An anthology's
waiting passages are added by the ✓ in the head alone ([ADR-0984](ADR-0984-Every-Sheet-Is-Answered-In-Its-Head-The-Dark-Accent-Takes-One-Ink-And-The-Key-To-The-Top-Waits-For-An-Upward-Scroll.md)):
it is lit from the start and counts the ticked passages, and with none ticked it stays lit with no number, since a press
still records them as removed.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
