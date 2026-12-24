# ADR-0985: A changed count is the number of marks, and a count has one look

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

A review of the web UI's Settings and Profile (issue #168) turned up these.

**THE NUMBER IS THE MARKS.** Settings said three settings had changed over one red dot. Picking any one colour saves all of
them, so a ground left alone read as set; and preferences whose controls the web app no longer draws (ADR-0945) were still
counted. A section's number now counts the settings it draws that differ from what a new account wears, and each of those
carries a dot, each colour door its own. Reset still clears the undrawn ones, and its confirm counts them, because it is the
only way left to clear one from a browser. Turning a dot on for them instead would mean bringing their controls back.

**A COUNT OF CHANGES HAS ONE LOOK.** The chosen tab filled it with the accent, the path outlined it in the accent, and the other
tabs drew it bare. All are now one quiet pill, and the underline says which tab is chosen. The Metadata tabs share the component
and follow. A count that is a warning keeps its red.

**SAVED WORDS ARE HEADED BY LANGUAGE, NOT TAG.** The heading is the language's name, so two dictionary tags for one language
are one group. A tag the app has no name for is printed as it came.

**A RESULT THAT IS GOOD NEWS GOES IN A POP-UP.** The search rebuild's success was a red line under the phone's bottom bar. A
failure stays on the card, in red, and is scrolled into view.

**PROFILE'S BOXES ARE LABELLED.** A placeholder leaves with the first letter, and took the length rule with it. The form for
another account is called "Sign in to another account", which is what it does.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
