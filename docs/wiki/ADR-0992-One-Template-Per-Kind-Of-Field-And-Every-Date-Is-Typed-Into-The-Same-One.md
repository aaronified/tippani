# ADR-0992: One template per kind of field, and every date is typed into the same one

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

**Decided.** A kind of field or control is built once, and a screen that needs it to differ passes the difference in as a
prop. Dates were the first: `DateField` (`dateField.jsx`) is the one box a date or a year is typed into, in a form and in
place alike. The owner asked: *"All date fields must be the same. Use a single template for all. So that changing them is easy."*

The box takes digits and date dividers only, day first (`1890`, `03/1890`, `04/03/1890`), and reads `1890-03-04` too. A dot or
a comma becomes a slash, because a phone's number pad has no slash. A picker beside it can stop at a year, a month or a day
and goes before the common era ([ADR-0993](ADR-0993-A-Date-Is-Picked-On-Wheels-And-A-Work-Keeps-Its-Month-And-Day.md)). CE/BCE
and Circa are switches in the field and in the picker.
A date that cannot exist says why under the box and is not saved. What is stored does not change: `YYYY[-MM[-DD]]`, with a
leading `-` before the common era.

What differs is passed in: how fine a date may be (a lookup's year box takes a year; a saved-between end is a whole day), whether an
era or an estimate can be kept (a read log has neither), and the years allowed. A switch the data cannot hold is not drawn.
A stored value the box cannot hold, such as `Third Age 2968`, is printed under an empty box and sent back as it came unless
the reader writes a date or presses Clear.

**Why.** The year box, the partial date field, the born and died text rows and two native date inputs each behaved their own
way. Letters went into some, one had a calendar, the native ones drew the operating system's own, and a change to one left
the rest behind.

**Instead of.** Restyling the fields one at a time, or a second component for the year: both leave two places to change.

**What follows.** `test/rules/date-fields-are-one-template.test.js` fails when a date or year input is made anywhere else.
Typing `c.` or `BCE` no longer works, since the box takes no letters; a whole `399 BCE` or `c. 1500` pasted in sets the
switches.

The other kinds followed. In `ui.jsx`: `Field` and `FieldShell` for a text box and the label over any control, `SearchField`
for a box that narrows a list, `CheckBox` and `Radio`, `FilterChip` and `ChipRadios`, `SaveTick` and `ConfirmPair` for the
tick and cross, `ErrorText` and `EmptyState`; `ProseArea` (`proseField.jsx`) is the box for prose. Where two copies behaved
differently the better behaviour became the only one: a row's tick is coloured only once something has changed.
`test/rules/controls-are-one-template.test.js` fails on a raw input, a component's class or a hand-painted error line
anywhere else, and lists its exceptions with a reason each.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
