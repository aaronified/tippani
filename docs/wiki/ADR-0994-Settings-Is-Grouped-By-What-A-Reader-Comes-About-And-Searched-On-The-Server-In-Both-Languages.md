# ADR-0994: Settings is grouped by what a reader comes about, and searched on the server in both languages

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

**Decided.** The web app's Settings has seven sections, most used first: Library tools, Reading, Look & language,
Connections, Account, and for an admin Updates & logs and Server admin. Library tools is a list of ways into the work
(missing details, duplicates, Checks, people and characters, source files). The book and film lookups, which were
Metadata › Sources, are under Connections, and the account page is a section. A section or a screen that moved keeps its
address: `/settings/theme` and `/settings/lang` open Look & language, `/settings/server` opens Connections,
`/metadata/sources` opens the lookups, and `/profile`, where the server still sends a linked account, opens Account.

**The search is FTS5, on the server.** `GET /settings/search` asks an in-memory index of every setting's title in English
and Bengali, the words people use for it (`internal/httpapi/settings_synonyms.json`) and the problems offered under the
box, and answers with ids, best first. The client draws the ids it has a row for. So either language finds a setting
whatever the interface is in. Each section's name is indexed too, so typing one offers the section.

- The tokenizer is `unicode61 categories 'L* M* N* Co'`. The default treats a vowel sign as a space and cuts Bengali words
  apart: রং becomes র, which finds nearly everything.
- Words are matched whole first and then as beginnings. A trigram index cannot match a two-letter word.
- The two spellings of য় ড় ঢ় and zero-width joiners are folded on both sides.

**The top bar's field searches Settings on every section**, so the Server log draws its own keyword box at every width.
This reverses, for that card, ADR-0987's one box in the top bar.

**Why.** The owner's aim: a reader with a concern finds the right setting quickly, with what is used most on top and less
nesting. Their ruling on the search: *"fts5 and also common synonyms in both bengali and english."*

**Rejected:** matching in the browser against the strings on screen, which knows one language and no synonyms; SQLite
compiled to WebAssembly in the browser, a large dependency for a list of fifty rows; and a side rail in place of the tabs,
which is a second control for what Metadata already does with one.

See also: [ADR Index](ADR-Index.md) · [ADR-0945](ADR-0945-The-Web-App-Is-The-iPhone-Client-And-Is-Stripped-To-Eight-Jobs.md) · [ADR-0987](ADR-0987-A-Phone-Draws-The-Search-Box-A-Screens-Top-Bar-Cannot-And-The-Top-Bars-Hint-Shortens-Before-It-Is-Cut.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
