// facets.js — the `field:value` grammar, and it lives here alone.
//
// ONE PARSER, NOT TWO. The box understands `tag:stoicism`; the server never
// sees a colon. Choosing a value lifts the token out of the box and into a chip,
// and the chip goes on the wire as `&tag=stoicism`.
//
// A grammar the client parses for chips and the server re-parses for SQL is a
// grammar that drifts, and the drift does not announce itself: it shows up as a
// query that RENDERS one way and MATCHES another, which is the hardest kind of
// wrong to notice because both halves look right on their own. Keeping the
// syntax entirely on this side means the API stays typed and a malformed facet
// is impossible to send rather than merely rejected.
//
// Everything here is strings in, values out — no React, no fetch — so it loads
// in the `pure` test project and the grammar can be tested without a browser.

import { t } from './i18n.js'
import { editBudget, editDistance, foldText } from './text.js'
import { categoryName } from './theme.js'

// The fields you can name, and where the dropdown gets their values.
//
// `combine` is documentation rather than behaviour, and it is written down
// because it is the rule readers will ask about: two tags INTERSECT (narrowing
// by a second tag is a real question), two colours UNION (a quote has one
// colour, so ANDing them asks for something nothing is). The server owns the
// rule; this is the copy the help screen quotes.
//
// `label` and `eg` are what the box's field menu draws: the plain word, and the
// thing to type. `eg` is grammar, not copy, so it is the same in every locale.
// `common` is the short list the menu opens on; More shows the rest.
export const FACET_FIELDS = [
  { name: 'tag', label: 'search.field.tag.label', eg: 'love', common: true, vocab: 'tags', combine: 'and' },
  { name: 'colour', label: 'search.field.colour.label', eg: 'yellow', common: true, vocab: 'colours', combine: 'or' },
  { name: 'author', label: 'search.field.author.label', eg: 'Tolstoy', common: true, vocab: 'authors', combine: 'or' },
  { name: 'speaker', label: 'search.field.speaker.label', eg: 'Tagore', vocab: 'speakers', combine: 'or' },
  // THE FIELD THE LANGUAGE WORK WAS ABOUT, and the last one it was missing. Every
  // quote kind carries a language and /search/vocabulary has shipped the distinct
  // list since Settings needed a table of them — nothing consumed it for search,
  // so a reader with a Bengali shelf and a Sanskrit one could narrow by fourteen
  // other things and not by that. It unions for the reason colour does: a line is
  // in ONE language, so naming two can only mean either.
  { name: 'language', label: 'search.field.language.label', eg: 'Bengali', vocab: 'languages', combine: 'or' },
  { name: 'actor', label: 'search.field.actor.label', eg: 'Brando', vocab: 'actors', combine: 'or' },
  // The one credit field that is not a person. It combines like the rest — a
  // line has one speaker, so two characters means EITHER — and differs only in
  // what the interface hangs on it: a name, and never a face.
  { name: 'character', label: 'search.field.character.label', eg: 'Hamlet', common: true, vocab: 'characters', combine: 'or' },
  { name: 'director', label: 'search.field.director.label', eg: 'Kurosawa', vocab: 'directors', combine: 'or' },
  // A game's studio, which is in the director's column and is not a director.
  { name: 'studio', label: 'search.field.studio.label', eg: 'Nintendo', vocab: 'studios', combine: 'or' },
  { name: 'genre', label: 'search.field.genre.label', eg: 'Fiction', common: true, vocab: 'genres', combine: 'and' },
  { name: 'series', label: 'search.field.series.label', eg: 'Earthsea', vocab: 'series', combine: 'or' },
  { name: 'shelf', label: 'search.field.shelf.label', eg: 'reading', vocab: 'shelves', combine: 'or' },
  { name: 'year', label: 'search.field.year.label', eg: '1984', common: true, vocab: 'year', combine: 'or' },
  // `exclusive` marks a field whose two values contradict rather than union:
  // a row is favourited or it is not. Without it a reader can stack
  // `favourite:yes` and `favourite:no`, the server takes the last one, and one
  // of the chips on screen asserts a narrowing that never happened — the
  // render-versus-match divergence this whole module exists to prevent.
  { name: 'favourite', label: 'search.field.favourite.label', eg: 'yes', vocab: 'yesno', combine: 'or', exclusive: true },
  { name: 'note', label: 'search.field.note.label', eg: 'yes', vocab: 'yesno', combine: 'or', exclusive: true },
  { name: 'wishlist', label: 'search.field.wishlist.label', eg: 'yes', vocab: 'yesno', combine: 'or', exclusive: true },
  // One work, by id — the chip reads the title, the wire carries the id.
  //
  // THESE WERE `typed: false` UNTIL 1.16.0, on the reasoning that "there is no
  // vocabulary of titles to offer, so typing `movie:blade runner` could only
  // ever open a dropdown with nothing in it". That was wrong: a personal library
  // is exactly a list of its own titles, it is no bigger than the author list
  // this endpoint was already sending, and `book:` is the most obvious thing in
  // the box to reach for. The reasoning described a missing query, not a missing
  // vocabulary — so the query got written.
  //
  // The id is what makes them worth having as their own fields rather than as a
  // title search: two editions, a translation and the film of the book can all
  // carry the same name, and only an id says which one you meant.
  { name: 'book', label: 'search.field.book.label', eg: 'Emma', vocab: 'books', combine: 'or' },
  { name: 'movie', label: 'search.field.movie.label', eg: 'Casablanca', vocab: 'movies', combine: 'or' },
  // The added-on range (roadmap §3). SEEDED, NOT TYPED — `typed: false` for the
  // reason the work fields USED to carry it and no longer do, which is that
  // there genuinely is no vocabulary here: a dropdown of every date in your
  // library is a calendar, and a calendar is a different control. The chips are
  // real chips and go on the wire; they arrive from the Stats calendar and from
  // a hand-edited URL.
  { name: 'added_from', vocab: null, combine: 'or', typed: false, exclusive: true },
  { name: 'added_to', vocab: null, combine: 'or', typed: false, exclusive: true },
]

// The vocabularies that arrive as {key, name} pairs rather than bare strings,
// because their chip shows one thing and their wire carries another: a renamed
// colour slot, and a work's title over its id.
const PAIR_VOCABS = new Set(['colours', 'books', 'movies'])

export const FACET_NAMES = FACET_FIELDS.map((f) => f.name)

// The subset the box will open a dropdown for. A field is typed unless it says
// otherwise.
const TYPED_NAMES = FACET_FIELDS.filter((f) => f.typed !== false).map((f) => f.name)

export function facetField(name) {
  const n = String(name || '').toLowerCase()
  return FACET_FIELDS.find((f) => f.name === n) || null
}

// A known field name followed by a colon, at a word boundary. Case-insensitive,
// because `Tag:` is the same request as `tag:` and correcting the reader's shift
// key is not the job.
//
// The optional backslash is the ESCAPE, and it is why this captures two groups.
// Thirteen ordinary English words became operators the moment this shipped:
// `note:` and `series:` and `year:` are things a reader writes in a note, and
// `author: unknown` is a phrase somebody could well be searching their own
// library for. A grammar with no way out of itself makes those unsearchable, and
// worse, makes them unsearchable SILENTLY — the box would open a dropdown and
// the words would never reach the query.
//
// So `note\:` is the words. One backslash, immediately before the colon, which is
// where every other search box in the world puts it.
const FIELD_RE = new RegExp(`(?:^|\\s)(${TYPED_NAMES.join('|')})(\\\\?):`, 'gi')

// The same shape, for taking the backslash back out before the text is searched.
// Anchored on a known field name for a reason: a stray backslash anywhere else in
// the query is a character the reader typed and means to look for.
const ESCAPED_RE = new RegExp(`(^|\\s)(${TYPED_NAMES.join('|')})\\\\:`, 'gi')

// unescapeFacetColons turns `note\:` back into `note:` on the way to the server,
// so an escaped facet searches for exactly the words on screen. Without this the
// backslash would be part of the query and would match nothing at all — an
// escape hatch that silently swapped one broken search for another.
export function unescapeFacetColons(text) {
  return String(text || '').replace(ESCAPED_RE, '$1$2:')
}

// readFacetDraft finds the facet being typed: the LAST `field:` in the box, and
// everything after it.
//
// EVERYTHING AFTER IT, and that is the deliberate part. Splitting on whitespace
// would be the obvious way to find "the current token", and it would make
// `author:Le Guin` unreachable — the moment you typed the space, `Guin` would
// become a new word and the draft would be `author:Le`. Since choosing a value
// immediately lifts the whole thing out of the box, a draft running to the end
// costs nothing: there is never text after it that you wanted to keep.
//
// Returns null when nothing is being typed as a facet, in which case the box is
// ordinary free text and goes to the server as `q`.
export function readFacetDraft(text) {
  const s = String(text || '')
  let last = null
  // lastIndex is reset here rather than trusted: the regex is module-level and
  // /g, so a call that returned early would otherwise leave the next one
  // starting halfway through a different string.
  FIELD_RE.lastIndex = 0
  let m
  while ((m = FIELD_RE.exec(s)) !== null) {
    // An escaped colon is not an operator. Skipped rather than returned as
    // "no draft", so `tag\:x colour:` still opens on the colour — one escaped
    // field does not turn the rest of the box back into plain text.
    if (m[2] === '\\') continue
    last = m
  }
  if (!last) return null
  // The match may have eaten a leading space; the field starts after it.
  const start = last.index + last[0].length - last[1].length - 1
  return {
    field: last[1].toLowerCase(),
    value: s.slice(last.index + last[0].length),
    start,
  }
}

// liftFacet removes the draft from the box, leaving whatever free text preceded
// it. This is the "lifts the token out of the box into a chip" half — the chip
// itself is the caller's business.
export function liftFacet(text, draft) {
  if (!draft) return text
  return String(text || '').slice(0, draft.start).replace(/\s+$/, '')
}

// readSearchBox is everything the screen needs to know about what is in the box:
// the draft, what can be offered for it, whether that draft is LIVE, and the
// free text to actually search.
//
// IT IS ONE FUNCTION BECAUSE IT USED TO BE TWO, and the two disagreed. The box
// opened its menu on "is there a draft with options"; the page stripped the
// draft out of the query on "is there a draft". For every field that could not
// offer anything — the seeded work fields, a value narrowing to nothing, any
// field at all while the vocabulary was still loading — the page threw the words
// away while the box showed no menu, so the screen said "type to search" over a
// box the reader had visibly typed into, with nothing to pick and no way out but
// backspace.
//
// Two answers to one question is how that happens, so now there is one answer.
// FACET_MENU_PAGE / FACET_MENU_MAX — the dropdown shows a PAGE at a time.
//
// Five is what fits above a phone keyboard without the menu becoming the screen,
// and it is the number the capture sheet's book picker already settled on. "More"
// reveals another five rather than the whole list, because `book:` over a real
// library is hundreds of titles and a menu you can fall down is not a menu.
//
// MAX is where ranking stops, not where the menu stops: everything below it can
// still be reached by typing another character, which is faster than paging and
// is what the narrowing is for.
export const FACET_MENU_PAGE = 5
export const FACET_MENU_MAX = 50

// ---- the field menu: what you can type, before you know you can type it -----
//
// THE BOX HAS ALWAYS PARSED `tag:` AND NEVER SAID SO. The placeholder names three
// of the sixteen fields and the filters panel lists them all, but the panel is a
// different surface and the placeholder disappears the moment you type — so the
// grammar was something a reader either already knew or never found. Pressing the
// box now offers the whole list, which is the cheapest possible place to teach it:
// at the moment of asking, in the control being asked.
//
// fieldPartial reads the WORD BEING TYPED when it is not yet a field. Empty when
// the box is empty (so a bare click offers everything), empty when the word
// already carries a colon (that is readFacetDraft's business, and the value menu
// takes over), and otherwise the fragment to narrow the list by.
export function fieldPartial(text) {
  const s = String(text || '')
  if (/\s$/.test(s)) return ''
  const word = s.split(/\s+/).pop() || ''
  // A colon anywhere in the word means it is a field being VALUED, not named.
  // Escaped colons included: `tag\:` is somebody typing a literal colon, and
  // offering them a field list over it would be answering a question they are
  // not asking.
  //
  // BELT AND BRACES, SAID OUT LOUD. The menu is already closed by then — SearchBox
  // asks for options only when there is no draft — so removing this line changes
  // nothing a reader sees, and a mutation run proved exactly that. It stays
  // because replaceFieldPartial below calls this and has to be right without a
  // caller's guard standing in front of it.
  return word.includes(':') ? null : word
}

// The fields a reader may type, narrowed by what they have typed so far.
//
// `typed: false` fields are absent rather than listed-and-inert — added_from and
// added_to are real chips that arrive from the Stats calendar and a hand-edited
// URL, and there is genuinely no vocabulary to offer for them, so a row here
// would open a menu with nothing in it.
export function fieldMenuOptions(partial, all = false) {
  if (partial == null) return []
  const p = partial.toLowerCase()
  return FACET_FIELDS
    .filter((f) => f.typed !== false)
    .filter((f) => (p ? f.name.startsWith(p) : all || f.common))
}

// replaceFieldPartial swaps the half-typed word for `name:`, leaving whatever
// came before it alone — the same surgery liftFacet does at the other end of the
// interaction, and for the same reason: the box is one string and only the word
// under the cursor is being answered.
export function replaceFieldPartial(text, name) {
  const s = String(text || '')
  const partial = fieldPartial(s)
  const head = partial ? s.slice(0, s.length - partial.length) : s
  return `${head}${name}:`
}

export function readSearchBox(q, vocabulary) {
  const draft = readFacetDraft(q)
  const options = draft
    ? narrowFacetOptions(facetOptions(draft.field, vocabulary, draft.value), draft.value, FACET_MENU_MAX)
    : []
  // A draft with nothing to offer is not a half-written instruction, it is just
  // words — so it stays in the query rather than being stripped out of it.
  const live = draft && options.length > 0 ? draft : null
  return { draft, options, live, freeText: unescapeFacetColons(live ? liftFacet(q, live) : q) }
}

// The two vocabularies that do not come from the server, because they are not
// facts about a library.
//
// A FUNCTION RATHER THAN A TABLE, because the labels are copy: they are read at
// render time so the language can change under the dropdown, while `value` — the
// half that goes on the wire — stays yes/no in every language.
const yesNo = () => [
  { value: 'yes', label: t('vocab.yesno.yes.label') },
  { value: 'no', label: t('vocab.yesno.no.label') },
]

// facetOptions is every value a field could take, before narrowing.
//
// Colours arrive as {key, name} and stay that way: the chip has to read
// `colour:doubt` while the query sends `blue`, because 1.7.1 made the six slots
// user-named and showing the storage word would be showing the reader a word
// they deliberately renamed.
//
// `year` has no vocabulary and cannot have one — the server does not enumerate
// them and a library spans centuries. So it offers back whatever number you
// typed, which turns the dropdown into a confirmation rather than a list.
export function facetOptions(field, vocabulary = {}, typed = '') {
  const spec = facetField(field)
  if (!spec || !spec.vocab) return []
  if (spec.vocab === 'yesno') return yesNo()
  if (spec.vocab === 'year') {
    const n = String(typed || '').trim()
    return /^-?\d{1,4}$/.test(n) ? [{ value: n, label: n }] : []
  }
  const raw = vocabulary[spec.vocab] || []
  if (spec.vocab === 'colours') {
    // `aka` keeps `colour:yellow` finding the slot whatever it is called, and
    // `keep` is what a chip stores, so a saved chip follows a later change of
    // language (W-300).
    return raw.map((c) => {
      const value = String(c.key)
      return { value, label: colourName(value, c.name), keep: c.name || value, aka: [value] }
    })
  }
  if (PAIR_VOCABS.has(spec.vocab)) {
    return raw.map((c) => ({ value: String(c.key), label: c.name || c.key }))
  }
  // An entry may already be an option: the languages arrive grouped, one per
  // language with every spelling of it in `values` (see languageOptions).
  return raw.map((v) => (typeof v === 'string' ? { value: v, label: v } : v))
}

// colourName is what to call a colour slot. The server sends the reader's own
// name for it, or the slot's token ("yellow") when they gave none, and the token
// is not a word to show anybody: it is English, and the app calls that slot
// something else everywhere else.
export function colourName(key, name) {
  return name && name !== key ? name : categoryName(key)
}

// bestDistance is the edit distance from `q` to the closest of: the whole
// option, or any single word of it. Per-word matters for names — "guin" is two
// edits from "ursula k. le guin" as a whole string and zero from its last word.
function bestDistance(folded, q) {
  let best = editDistance(q, folded)
  for (const w of folded.split(/\s+/)) {
    const d = editDistance(q, w)
    if (d < best) best = d
  }
  return best
}

// narrowFacetOptions filters and RANKS the options against what has been typed.
//
// AN EXACT PREFIX NEVER LOSES TO A FUZZY MATCH ON A DIFFERENT WORD. That is the
// whole reason this ranks rather than filters. Typing "de" over a library
// holding both "death" and "dawn" must offer death first; a flat
// "within one edit" test would rate "dawn" (one edit from "de"… no — two, but
// "de" vs "do" would) as equal to a word that literally starts with what you
// typed. Ranking makes the guarantee unconditional instead of accidental.
//
// Rank 0 is a prefix, of the whole option or of any word in it. Rank 1 is a
// substring anywhere. Rank 2 is within the typo budget. Sort is stable, so
// options at the same rank keep the vocabulary's own order — which is
// alphabetical, because the server sorted it.
export function narrowFacetOptions(options, typed, limit = 8) {
  const q = foldText(typed)
  if (!q) return options.slice(0, limit)
  const budget = editBudget(q.length)
  const ranked = []
  for (const o of options) {
    // The other spellings count as names too: `language:bn` still finds Bengali.
    const names = [o.label, ...(o.values || []), ...(o.aka || [])].map(foldText)
    let rank = -1
    let dist = 0
    if (names.some((f) => f.startsWith(q) || f.split(/\s+/).some((w) => w.startsWith(q)))) rank = 0
    else if (names.some((f) => f.includes(q))) rank = 1
    else if (budget > 0) {
      const d = bestDistance(names[0], q)
      if (d <= budget) {
        rank = 2
        dist = d
      }
    }
    if (rank >= 0) ranked.push({ o, rank, dist })
  }
  ranked.sort((a, b) => a.rank - b.rank || a.dist - b.dist)
  return ranked.slice(0, limit).map((r) => r.o)
}

// ---- the active chips ------------------------------------------------------
//
// A chip is {field, value, label}. `value` goes on the wire, `label` is what the
// reader sees — the two differ only for colours, and that difference is the
// entire reason the vocabulary endpoint returns pairs.

export function makeChip(field, option) {
  const chip = { field, value: option.value, label: option.keep ?? option.label ?? option.value }
  return option.values ? { ...chip, values: option.values } : chip
}

export function chipText(chip) {
  return `${chip.field}:${chip.field === 'colour' ? colourName(chip.value, chip.label) : chip.label}`
}

// sameChip compares by field and WIRE VALUE, never by label. Two colour chips
// for the same slot are the same chip even if the reader renamed the slot
// between them.
export function sameChip(a, b) {
  return a.field === b.field && a.value === b.value
}

// addChip appends, except for an `exclusive` field, where it REPLACES.
//
// `favourite:yes` and `favourite:no` are not two filters, they are one filter
// answered twice. Left to accumulate they both render as active chips while the
// server takes only the last — so half the row asserts a narrowing that never
// happened, which is exactly the render-versus-match divergence the one-parser
// rule at the top of this file exists to prevent. The board's sheet was already
// immune, because it goes through withFacet; this is the search box catching up.
export function addChip(chips, chip) {
  if (chips.some((c) => sameChip(c, chip))) return chips
  const spec = facetField(chip.field)
  if (spec && spec.exclusive) return withFacet(chips, chip.field, chip.value)
  return [...chips, chip]
}

export function removeChipAt(chips, i) {
  return chips.filter((_, j) => j !== i)
}

// facetParams turns the chips into the query parameters /search takes. Repeated
// names are how a multi-valued facet is expressed, which is why this returns
// pairs rather than an object.
export function facetParams(chips = []) {
  // A chip standing for several stored spellings sends each of them.
  return chips.flatMap((c) => (c.values || [c.value]).map((v) => [c.field, v]))
}

// ---- seeding from where you were -------------------------------------------
//
// A search started from a shelf should search the shelf. The Library already
// computes the scope for this (searchScope in routes.js); what it could not
// carry was the FILTERS — the board knew it was showing you reading, Fantasy,
// Earthsea, and the search it opened knew none of it.
//
// The channel is a module-level variable rather than React state, and that is
// on purpose. The shell reads it at the moment Search is pressed and at no
// other time, so putting it in state would re-render the whole shell on every
// keystroke in a filter field to deliver a value nobody is looking at yet.
//
// The board publishes on change and CLEARS ON UNMOUNT. A stale seed is worse
// than none: pressing Search from Stats and arriving with the Library's shelf
// chip still up would narrow a search to a board you had already left.
let searchSeed = []

export function publishSearchSeed(chips) {
  searchSeed = Array.isArray(chips) ? chips : []
}

export function takeSearchSeed() {
  return searchSeed
}

// BOARD_ONLY_FACETS are the three board filters that have no facet on the
// server, and their absence looks like an oversight, so:
//
// A board's "noted" means this BOOK has a highlight carrying a note — a
// property of the work, derived from its children. The `note:` facet means this
// QUOTE has a note, a property of the child. Seeding one from the other would
// send `note=yes` with books in scope, and a book has no note column, so the
// facet would empty the books section: press Search on a filtered board and get
// nothing back. "tagged" is the same shape. `media` has no facet at all.
//
// They live in the board's chip list anyway, because the alternative is three
// filters kept somewhere else and an onReset that has to remember both places.
// They are dropped on the way to the search box instead — one list, one reset,
// one honest boundary.
export const BOARD_ONLY_FACETS = ['tagged', 'noted', 'media']

// seedableChips is the board's filter state minus the three the server cannot
// answer. This is the whole of the board-to-search mapping now: the board holds
// chips natively, so there is nothing left to translate.
export function seedableChips(chips = []) {
  return chips.filter((c) => !BOARD_ONLY_FACETS.includes(c.field))
}

// ---- reading and writing one field of a chip list ---------------------------
//
// The board's nine filter useStates are one chip list, and these are what let
// the sheet keep its checkboxes over it. Each control still gets a value and a
// setter of exactly the shape it always took; what changed is that there is now
// one thing underneath all of them, so `onReset` is emptying a list rather than
// remembering to call nine setters — and so the search this board opens is
// carrying the same object the board was filtered by, not a copy of it.

// facetValue is the first value for a field, or '' — for the single-valued
// controls (a genre select, a series select).
export function facetValue(chips, field) {
  const hit = (chips || []).find((c) => c.field === field)
  return hit ? hit.value : ''
}

// facetValues is every value for a field — for the multi-valued ones (shelf).
export function facetValues(chips, field) {
  return (chips || []).filter((c) => c.field === field).map((c) => c.value)
}

// withFacet sets a field to one value, IN PLACE when it is already there. Order
// is preserved rather than rebuilt, so changing a genre does not make the chip
// jump to the end of the row under the reader's cursor. An empty value removes
// the field, which is what every "All" option and every un-pressed chip sends.
export function withFacet(chips, field, value) {
  const rest = (chips || []).filter((c) => c.field !== field)
  if (!value) return rest
  const at = (chips || []).findIndex((c) => c.field === field)
  const chip = { field, value, label: value }
  if (at < 0) return [...rest, chip]
  const out = [...(chips || [])].filter((c) => c.field !== field)
  out.splice(at, 0, chip)
  return out
}

// withFacetValues sets every value for a multi-valued field at once, keeping
// the field's position in the row.
export function withFacetValues(chips, field, values) {
  const list = (values || []).filter(Boolean)
  const at = (chips || []).findIndex((c) => c.field === field)
  const out = (chips || []).filter((c) => c.field !== field)
  const made = list.map((v) => ({ field, value: v, label: v }))
  if (at < 0) return [...out, ...made]
  out.splice(at, 0, ...made)
  return out
}

// workSeedChip is what a search started from a work's own page narrows to. The
// chip SHOWS the title and SENDS the id, because a title is not unique and an id
// is — the same split colours use, for the same reason.
export function workSeedChip(type, id, title) {
  if (!id) return null
  const field = type === 'movie' ? 'movie' : 'book'
  return { field, value: String(id), label: title || `#${id}` }
}

// searchQueryString assembles the whole request: free text, scope, then a
// parameter per chip. One place, so the debounce effect and any future caller
// cannot build subtly different URLs for the same screen state.
export function searchQueryString({ q = '', scope = 'all', chips = [] } = {}) {
  const p = new URLSearchParams()
  const text = String(q || '').trim()
  if (text) p.set('q', text)
  p.set('scope', scope)
  for (const [k, v] of facetParams(chips)) p.append(k, v)
  return p.toString()
}
