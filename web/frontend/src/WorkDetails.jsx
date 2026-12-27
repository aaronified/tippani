// WorkDetails — the panel that replaced the "Edit" button on every work page
// (books, films and shows alike).
//
// Why it exists: the detail hero used to print ISBN / ASIN / TMDB / TVDB ids in
// its credit line — five words of catalogue plumbing above the thing you came to
// read — and the only way to change any field was a modal that made you re-save
// the whole record. Both problems have the same fix: one place that shows every
// stored field, where each field edits and saves on its own.
//
// Three surfaces, in one sheet, mobile-first (a full-screen MobileSheet on a
// phone, a centred dialog on desktop):
//
//   'fields'  the resting view — cover controls, then every field as an
//             InlineField (read at rest, pencil to edit, ✓ to save that field).
//   'lookup'  the metadata picker, exactly as it always looked.
//   'merge'   NEW: after a match is chosen, old and new side by side, one
//             toggle per field, so adopting a match is a choice per field
//             instead of an all-or-nothing overwrite.
//
// The merge screen defaults to checking only the fields you have nothing in.
// That is the non-destructive direction: filling a blank is never a loss, and
// overwriting an author you typed by hand is, so the second one asks first.
import { useEffect, useMemo, useState } from 'react'
import { coverImgURL, errText, json } from './api.js'
import { CastFills, CastSection } from './cast.jsx'
import { Face, FaceStrip, PairRow, PillRow, SectionHead } from './characterRows.jsx'
import { quotePairCells, quotePairDoors } from './quotePair.jsx'
import { useSearchDoor } from './personOpen.jsx'
import { characterPanel } from './identity.jsx'
import { OFFERED_FIELDS, fieldOffersPanel } from './fieldOffers.jsx'
import { TEXT_ORDER_WORD } from './textOrder.js'
import { TextOrderField } from './textOrderField.jsx'
import { LanguageCombo } from './suggest.jsx'
import { DEFAULT_CREDIT_SEPS, splitCredits, personImgURL, usePeople } from './credits.jsx'
import { PasteLink, WorkLinks, linkRows, providerURL } from './workLinks.jsx'
import { t } from './i18n.js'
import { actionsFor } from './actions.jsx'
import { SourceSection, useSourceDoor } from './sources.jsx'
import { KINDS } from './workKinds.js'
import { BookLookupPicker, CoverControls, CoverPreview, MovieLookupPicker, hiResPoster, idNum } from './CoverPicker.jsx'
import {
  BigField,
  ErrorText,
  Field,
  FieldIconButton,
  GhostButton,
  IconBack,
  IconCheck,
  IconCheckAll,
  IconClose,
  IconCloseAll,
  IconDelete,
  IconGlobe,
  IconButton,
  IconMetadata,
  IconPlus,
  IconUsers,
  InfoDot,
  formatYear,
  InlineField,
  MonoLabel,
  Placeholder,
  StickerButton,
  TokenInput,
  Tooltip,
  UnsavedFieldsContext,
  titleCaseGenre,
  toast,
  useFormHost,
  useUnsavedFields,
  FormModal,
  IconOpen,
} from './ui.jsx'
import { DateField, WORK_YEAR, formatWorkDate, keepsOwnDay, readWorkDate, workDateInput } from './dateField.jsx'

// ---- field specs -----------------------------------------------------------
// One row per stored field. `kind` picks the editor and the coercion on save:
//   text (default) · long (textarea) · year · number · count · tokens · id
// `hint` is the InfoDot beside the label — where the ISBN/ASIN/TMDB explanation
// went when it came off the hero.

// WHY GRIMMORY HOLDS A NEAREST FORM OF A FIELD, in words, or undefined when it holds it as it is (ADR-0978). `grimmory_limited` is
// the server's list of {field, why}; the field names are the store's own, which are the specs' keys, so no table stands between
// them. The wording is per reason and not per field, so a field Grimmory is limited in next year needs a row on the server and
// nothing here.
function grimmoryLimitNote(item, key) {
  const hit = (item?.grimmory_limited || []).find((x) => x.field === key)
  if (!hit) return undefined
  // Literal keys, one per reason, so the locale scanners can see each is asked for; an unknown reason says the server's
  // generic one rather than nothing.
  switch (hit.why) {
    case 'range': return t('work.grimmory.limited.range')
    case 'length': return t('work.grimmory.limited.length')
    case 'circa': return t('work.grimmory.limited.circa')
    case 'precision': return t('work.grimmory.limited.precision')
    default: return t('work.grimmory.limited.server')
  }
}

// `nameCase` where the field holds a name or a title and the
// PERSON, because the two capitalise differently: a title keeps its small words
// small ("The Wheel of Time") and a name must not, since half of those words are
// whole names in other languages ("Nguyen Van An"). See ui.jsx's SMALL_WORDS.
// ONE LIST, ORDERED BY WHAT A READER LOOKS FOR — the handoff's D_ORDER, and not
// by which editor a field happens to open. Sorting by editor put the record in
// implementation order: it told the reader which rows open a sheet, which is the
// app's problem and not theirs, and it buried People and Description — the two
// things most often wanted — under ISBN and ASIN. Identity first, then who made
// it, then what it is about, then the edition's facts, then the catalogue
// numbers. No section headings: "Fields" over a list of fields inside a panel
// called Details is the panel's title said twice.
const BOOK_FIELDS = [
  { key: 'title', get label() { return t('common.field.title.label') }, nameCase: true },
  // NOT nameCase. A subtitle is a sentence more often than it is a name — "A
  // Novel", "The Life of Samuel Johnson" — and title-casing it would capitalise
  // the small words a title keeps small.
  {
    key: 'subtitle',
    get label() { return t('common.field.subtitle.label') },
    get hint() { return t('book.field.subtitle.info') },
  },
  // WHO MADE IT, AS ROWS OF THEIR OWN — the pack's `bookRows`. See the CREDITS
  // ARE FIELDS note above the tables.
  {
    key: 'author',
    credit: true,
    personKind: 'author',
    get label() { return t('common.field.author.label') },
    nameCase: true,
    get hint() { return t('book.field.author.info') },
  },
  // PAIRED, BECAUSE THE PACK PAIRS THEM (`work-details-popup.dc.html:991-992`).
  // Most books have neither; the two that do have one short name each, and a full
  // row apiece for two usually-empty fields is the height the pack spends on the
  // description.
  {
    key: 'translator',
    credit: true,
    half: true,
    personKind: 'translator',
    get label() { return t('common.field.translator.label') },
    nameCase: true,
    get hint() { return t('book.field.translator.info') },
  },
  {
    key: 'editor',
    credit: true,
    half: true,
    personKind: 'editor',
    get label() { return t('common.field.editor.label') },
    nameCase: true,
    get hint() { return t('book.field.editor.info') },
  },
  { key: 'description', get label() { return t('common.field.description.label') }, kind: 'long', sheet: true },
  { key: 'genres', get label() { return t('common.field.genres.label') }, kind: 'tokens', sheet: true },
  { key: 'published_year', get label() { return t('common.field.year.label') }, kind: 'year', circaKey: 'published_circa', mdKey: 'published_md' },
  // 0073 — WHICH TEXT LEADS ON THIS WORK'S CARDS, and it outranks the reader's
  // per-language table and their master slider. The owner's spec: "the work
  // controls will supercede the metadata controls."
  //
  // A ROW HERE RATHER THAN A BOX ON THE EDIT MODAL, because this is the per-field
  // surface: it is where a work's fields are read one at a time, and a setting
  // that changes how every card on the screen below it reads belongs where the
  // reader is looking at that work. `bookState` carries the column through the
  // modal and the ♥ untouched, so nothing else can clear what is set here.
  { key: 'text_order', get label() { return t('common.field.text-order.label') }, kind: 'order' },
  // THE TWO LANGUAGES, storable since 0047 and never once editable from a screen.
  // The hero has printed them for releases and the only way to put one there was
  // an import file — a field the app can show, can search by and cannot be told.
  // Two language codes, paired for the reason the series pair is: neither has
  // ever needed a line of its own, and side by side they read as the one fact
  // they are — what it is in, and what it was written in.
  { key: 'language', half: true, kind: 'language', get label() { return t('common.field.language.label') } },
  { key: 'orig_language', half: true, kind: 'language', get label() { return t('common.field.orig-language.label') } },
  {
    key: 'publisher',
    get label() { return t('common.field.publisher.label') },
    nameCase: true,
    get hint() { return t('book.field.publisher.info') },
  },
  // ── PAIRED, and the pack pairs exactly these ──
  // A series number is one character and a series name is a few words; each of
  // them was taking a whole row of a panel whose other rows are a title and a
  // description. `half` asks to share a line with the row after it (see
  // .inline-field-rows), so the form is as tall as it has something to say.
  {
    key: 'series',
    half: true,
    get label() { return t('common.field.series.label') },
    nameCase: true,
    get hint() { return t('book.field.series.info') },
  },
  { key: 'series_index', half: true, get label() { return t('common.field.series-no.label') }, kind: 'number' },
  {
    key: 'pages',
    get label() { return t('common.field.pages.label') },
    kind: 'count',
    get hint() { return t('book.field.pages.info') },
  },
  // ── THE IDS, WHICH ARE A SECTION AND NOT ROWS ──
  //
  // `ids: true` takes a spec out of the form's row list and into the Ids strip at
  // the foot of the panel: a pill per id the record HOLDS, and one editor for the
  // lot. The pack's reason is what the rows looked like — five or six of them in a
  // row, each a label and a number, filling the bottom third of a form whose other
  // rows are the title and the author. An id is not a fact about the work; it is
  // how one catalogue happens to file it, and six of them read as the record's
  // subject rather than as its footnotes.
  //
  // `mark` is the provider whose glyph the pill wears, and `href` the page it
  // opens. Both are optional: an id with no address keeps its pill and gives up
  // the following, which is what an IGDB numeric id has always had to do.
  // AND THE TWO THE STRIP WAS MISSING, on the owner's instruction ("ol id: add
  // them back"). The audit this comment used to defer is done and it came out
  // smaller than it read: only ONE writer of `UPDATE books SET …` names the
  // ordinary fields, and the two supplier ids do not join it. They write on their
  // own from a nil-able pointer, which is the contract `movieReq.TMDBID` has
  // always had — nil means the body said nothing and the column stands, a present
  // empty string clears it. So bulk edit, import approval and the metadata
  // backfill need no change at all: each of them writes named columns and simply
  // never mentions these two.
  {
    key: 'isbn',
    ids: true,
    // GOOGLE BOOKS ADDRESSES A BOOK BY ITS ISBN, which is why the number wears
    // that mark rather than a barcode of its own: `?vid=ISBN<n>` resolves to the
    // edition, so the one number every back cover carries is also a page. It is
    // the pack's own pill for this row.
    mark: 'google',
    get label() { return t('common.field.isbn.label') },
    get hint() { return t('book.field.isbn.info') },
    href: (it) => (String(it.isbn || '').replace(/[^0-9Xx]/g, '')
      ? `https://books.google.com/books?vid=ISBN${String(it.isbn).replace(/[^0-9Xx]/g, '')}`
      : ''),
  },
  {
    key: 'asin',
    ids: true,
    mark: 'amazon',
    get label() { return t('common.field.asin.label') },
    get hint() { return t('book.field.asin.info') },
    // A BOOK'S ASIN IS ITS PRODUCT PAGE, and /dp/ is the right address for it —
    // which is the opposite of the ruling on a PERSON's ASIN, where /dp/ would
    // file a book under the author. The difference is what the id names.
    href: (it) => (String(it.asin || '').trim()
      ? `https://www.amazon.com/dp/${encodeURIComponent(String(it.asin).trim())}`
      : ''),
  },
  {
    key: 'openlibrary_id',
    ids: true,
    mark: 'openlibrary',
    get label() { return t('book.field.openlibrary-id.label') },
    get hint() { return t('book.field.openlibrary-id.info') },
    // AN OL KEY IS ALREADY A PATH, which is why this one is not a template with a
    // number dropped in it. The column stores what the API returns — `/works/OL1W`
    // for a work, `/books/OL1M` for an edition — and both resolve under the site
    // root as they stand. A reader who pastes the bare key gets the slash added
    // rather than a 404, because "OL82563W" is what the page's own title bar shows.
    href: (it) => {
      const v = String(it.openlibrary_id || '').trim()
      if (!v) return ''
      const path = v.startsWith('/') ? v : `/works/${v}`
      return `https://openlibrary.org${path}`
    },
  },
  {
    key: 'google_id',
    ids: true,
    mark: 'google',
    get label() { return t('book.field.google-id.label') },
    get hint() { return t('book.field.google-id.info') },
    href: (it) => (String(it.google_id || '').trim()
      ? `https://books.google.com/books?id=${encodeURIComponent(String(it.google_id).trim())}`
      : ''),
  },
  // LAST, which is the handoff's own position for it: a link is where you go
  // NEXT, so it sits under the record rather than in it.
]

// CREDITS ARE FIELDS, and this is a return rather than a new idea.
//
// They were rows of the form; they were moved behind the People door on the
// argument that "who made this" and "who is in it" are one question and a reader
// asks it in one place. That argument was about the CAST, and it took the credits
// with it — and what a reader then saw on the Details screen of a film was a row
// headed People reading "Hrishikesh Mukherjee — 4 characters": the director's
// name on the screen with nothing saying he directed it. The owner's report was
// "the movie doesn't show director", and read against the screen it was exactly
// right. A name is not a credit until something says which credit it is.
//
// So the pack's arrangement stands as drawn: `work-details-popup.dc.html`'s
// `filmRows` gives Director a labelled row under Year, and `bookRows` gives
// Author, Translator and Editor theirs. The cast keeps its own door, reached from
// the `Cast · N` head over the strip — which is where the pack puts it too.
//
// THEY ARE STILL FLAGGED, because two readers want them as a set rather than as
// part of the form: the merge screen, which proposes a matched record's author
// beside its title, and the work page's credit chips.
export function creditSpecsFor(kind) {
  return (kind === 'book' ? BOOK_FIELDS : MOVIE_FIELDS).filter((sp) => sp.credit)
}

// personKindFor — WHOSE PICTURE A CREDIT ROW DRAWS, which is not always what the
// column is called. `movies.director` holds a film's director, a show's creator
// and a GAME'S STUDIO (0040), and a studio is not a person: asked for under
// `director` the face map comes back from a film database and answers with
// whatever human shares the name.
//
// `workKinds.js` already states the mapping per medium — it is what the work
// page's own credit chips read — so this reads it rather than restating it. A
// second table of the same fact is a second table to forget to update.
export function personKindFor(spec, mediaType) {
  if (!spec?.personKind) return ''
  const row = (KINDS[mediaType] || {}).credits?.find((c) => c.field === spec.key)
  return row?.personKind || spec.personKind
}

// MEDIA_LABELS — the words that change with the MEDIUM rather than with the kind.
//
// One table, and it exists because the ad-hoc version had already gone wrong.
// The only per-medium label used to be `labelShow`, resolved at two call sites
// by `spec.key === 'director' && isShow`. That covers films and shows and says
// nothing about games — so a game's studio was labelled Director, two releases
// after 0040 started storing games as `movies` rows.
//
// A game credits a STUDIO (0040 puts the developer in `director`, the same
// column a show's creator uses) and its franchise is a SERIES, not a Collection,
// which is a word films use.
// The values are KEYS, resolved by labelFor at render time.
const MEDIA_LABELS = {
  show: { director: 'common.field.creator.label' },
  game: {
    director: 'common.field.studio.label',
    series: 'common.field.series.label',
    series_index: 'common.field.series-no.label',
  },
}

// The three things a Catalogue row can be, and what each is called. One list, so
// the display and the picker cannot offer different sets — which is how a game
// came to read as a Film with no way to correct it.
// A [key, label] pair whose LABEL resolves when it is read. The pair shape every
// caller destructures is unchanged, and nothing resolves at module scope — which
// is what a plain table of words would have done, before a locale was applied.
function labelPair(key, labelKey) {
  const row = [key, '']
  Object.defineProperty(row, 1, { get: () => t(labelKey), enumerable: true, configurable: true })
  return row
}

export const MEDIA_TYPES = [
  labelPair('movie', 'vocab.kind.movie.label'),
  labelPair('show', 'vocab.kind.show.label'),
  labelPair('game', 'vocab.kind.game.label'),
]

// labelFor is the one place a spec's label is resolved. Both call sites go
// through it, so a medium cannot be handled on one screen and missed on the
// other — which is exactly how Director survived on a game.
export function labelFor(spec, mediaType) {
  const key = MEDIA_LABELS[mediaType]?.[spec.key]
  return key ? t(key) : spec.label
}

// specsFor drops the fields a medium has no use for.
//
// A GAME HAS NO TMDB, THETVDB OR IMDB ID, and showing all three was not merely
// clutter: those are the ids the fetch uses, so a game's Details page offered
// three film identifiers that nothing would ever look it up by, and omitted the
// one that does. `media` names the media types a field belongs to; absent means
// all of them.
export function specsFor(specs, mediaType) {
  return specs.filter((sp) => !sp.media || sp.media.includes(mediaType))
}

export const MOVIE_FIELDS = [
  { key: 'title', get label() { return t('common.field.title.label') }, nameCase: true },
  // ── THE MEDIUM AND THE YEAR SHARE A LINE, which is the pack's own pairing and
  // the reason the year moved up here from below the genres. Two facts of four
  // characters each, and neither has ever filled a row: side by side they are the
  // line that says what this is and when, which is what a reader checks first
  // after the title. Adjacency is what pairs them — see .inline-field-rows.
  {
    key: 'media_type',
    half: true,
    get label() { return t('common.field.media-type.label') },
    kind: 'mediaType',
    get hint() { return t('film.field.media-type.info') },
  },
  { key: 'release_year', half: true, get label() { return t('common.field.year.label') }, kind: 'year', circaKey: 'release_circa', mdKey: 'release_md' },
  // 0073 — WHICH TEXT LEADS ON THIS WORK'S CARDS, and it outranks the reader's
  // per-language table and their master slider. The owner's spec: "the work
  // controls will supercede the metadata controls."
  //
  // See the book's row for why it is here rather than on the edit modal, and for
  // what keeps the ♥ from clearing it.
  { key: 'text_order', get label() { return t('common.field.text-order.label') }, kind: 'order' },
  // WHO MADE IT, AS A ROW OF ITS OWN — `work-details-popup.dc.html`'s `filmRows`,
  // where Director sits directly under Year. See the CREDITS ARE FIELDS note above
  // the tables for why it is here rather than behind a door.
  {
    key: 'director',
    credit: true,
    // A GAME'S STUDIO IS IN THIS COLUMN (0040), and it is not a person. This
    // field's default kind is the film's; the medium's own answer comes from
    // `workKinds.js`, which already maps `director` to `studio` on a game and to
    // `director` on a show — see `personKindFor` below. The comment here used to
    // claim the constant adapted, which it does not: it is a default and the
    // resolution happens where the media type is known.
    personKind: 'director',
    get label() { return t('common.field.director.label') },
    nameCase: true,
  },
  { key: 'description', get label() { return t('common.field.description.label') }, kind: 'long', sheet: true },
  { key: 'genres', get label() { return t('common.field.genres.label') }, kind: 'tokens', sheet: true },
  {
    key: 'publisher',
    // A CREDIT, WHICH THE PACK DRAWS AS ONE (`credit: 'org'`, `:1067`). It was a
    // plain text field here, so a game's publisher printed as a string beside
    // three credits that print as records — the one row on the screen where the
    // reader could not tell whether the app knew who this was.
    //
    // THE LINE NUMBER WAS WRONG THE FIRST TIME — `:1174` is `scopeTitle: 'The
    // picker — a match is proposed, never applied'`, a different artboard. A
    // citation to the wrong line reads as evidence and is checkable only by
    // opening a six-thousand-line file, so `pack-citations.test.js` now checks
    // that a cited line contains the words quoted beside it.
    credit: true,
    personKind: 'publisher',
    get label() { return t('common.field.publisher.label') },
    nameCase: true,
    media: ['game'],
    get hint() { return t('film.field.publisher.info') },
  },
  {
    key: 'series',
    half: true,
    get label() { return t('common.field.collection.label') },
    nameCase: true,
    get hint() { return t('film.field.series.info') },
  },
  { key: 'series_index', half: true, get label() { return t('common.field.collection-no.label') }, kind: 'number' },
  {
    key: 'tmdb_id',
    get label() { return t('film.field.tmdb-id.label') },
    sourceKey: 'vocab.source.tmdb.label',
    kind: 'id',
    ids: true,
    mark: 'tmdb',
    media: ['movie', 'show'],
    get hint() { return t('film.field.tmdb-id.info') },
    href: (it) => providerURL('tmdb', it),
  },
  {
    key: 'tvdb_id',
    get label() { return t('film.field.tvdb-id.label') },
    sourceKey: 'vocab.source.tvdb.label',
    kind: 'id',
    ids: true,
    mark: 'tvdb',
    media: ['movie', 'show'],
    get hint() { return t('film.field.tvdb-id.info') },
    // The dereferrer resolves a bare numeric id to the right series/movie page.
    href: (it) => providerURL('tvdb', it),
  },
  {
    key: 'imdb_id',
    get label() { return t('film.field.imdb-id.label') },
    sourceKey: 'vocab.source.imdb.label',
    ids: true,
    mark: 'imdb',
    media: ['movie', 'show'],
    get hint() { return t('film.field.imdb-id.info') },
    href: (it) => providerURL('imdb', it),
  },
  {
    key: 'igdb_id',
    get label() { return t('film.field.igdb-id.label') },
    sourceKey: 'vocab.source.igdb.label',
    kind: 'id',
    ids: true,
    mark: 'igdb',
    media: ['game'],
    // NO href. IGDB addresses its pages by SLUG and this is the numeric id, so a
    // link built from it would 404 — and a link that goes nowhere is worse than
    // no link, because it invites the one click that proves it broken.
    get hint() { return t('film.field.igdb-id.info') },
  },
]

// fullState mirrors bookState / movieState on the pages: PUT is full-state, so a
// one-field save has to carry every other field through untouched. Shelf status,
// progress and the read log are deliberately absent from both — they belong to
// PUT /:kind/:id/status, so editing a field here can never rewrite a history.
export function fullState(kind, it) {
  if (kind === 'book') {
    return {
      title: it.title,
      author: it.author || '',
      translator: it.translator || '',
      editor: it.editor || '',
      isbn: it.isbn || '',
      asin: it.asin || '',
      description: it.description || '',
      published_year: it.published_year || 0,
      published_circa: !!it.published_circa,
      // Storable since 0047 and never once sent by a client, so every save from
      // this panel cleared them. The rows that edit them arrive in the same pass
      // as this line, and a row whose save destroys the field it edits would be
      // worse than no row at all.
      language: it.language || '',
      orig_language: it.orig_language || '',
      // 0061, and on this list for exactly the reason the two above it are: the
      // server's UPDATE writes every column it names unconditionally, so a body
      // that omits one clears it. A field added to the form and not added here is
      // a field the next ♥ press deletes.
      subtitle: it.subtitle || '',
      publisher: it.publisher || '',
      pages: it.pages || 0,
      links: it.links || '',
      // THE TWO SUPPLIER IDS, which the server treats as optional rather than
      // full-state — the same pair `movieReq`'s tmdb/tvdb/igdb make. Carrying them
      // anyway keeps this function honest to its name, and `|| ''` is safe HERE and
      // nowhere else: a present empty string clears the column, so this line is
      // only correct because GET /books/:id now returns both. It did not until
      // this pass, and sending them before it did would have wiped an id on every
      // save of any other field.
      google_id: it.google_id || '',
      openlibrary_id: it.openlibrary_id || '',
      genres: it.genres || [],
      series: it.series || '',
      series_index: it.series_index || 0,
      favorite: !!it.favorite,
      // 0073 — which text leads on this work's cards. Same rule as every line
      // above: unconditional in the server's UPDATE, so omitting it is deleting
      // it. This panel is the SECOND builder a book has (bookState is the other),
      // and full-state-put.test.js checks both precisely because they drifted.
      text_order: it.text_order || '',
    }
  }
  return {
    title: it.title,
    director: it.director || '',
    // 0042 — a game's publisher, full-state like everything else here.
    publisher: it.publisher || '',
    // 0062 — and unconditional in the server's UPDATE like the publisher, so an
    // omission here is a deletion.
    links: it.links || '',
    release_year: it.release_year || 0,
    release_circa: !!it.release_circa,
    description: it.description || '',
    genres: it.genres || [],
    media_type: it.media_type || 'movie',
    series: it.series || '',
    series_index: it.series_index || 0,
    favorite: !!it.favorite,
    // The supplier ids are the one pair the server treats as optional rather
    // than full-state, but carrying them anyway keeps this function honest to
    // its name — every save re-states the record exactly as it stands.
    tmdb_id: it.tmdb_id || 0,
    tvdb_id: it.tvdb_id || 0,
    igdb_id: it.igdb_id || 0,
    // And the IMDb id genuinely IS full-state, so leaving it out of this would
    // clear it on the next save of any other field — the trap 0034, 0035, 0036
    // and 0037 each caught in turn.
    imdb_id: it.imdb_id || '',
    // 0073 — see the book branch above.
    text_order: it.text_order || '',
  }
}

// yearRefusal — why a year cannot be saved, or ''. An impossible year is said,
// never written as no year at all.
const yearRefusal = (spec, draft) => (spec.kind === 'year' ? readWorkDate(draft).error || '' : '')

// coerce turns an editor's draft into what the API stores for that field kind.
function coerce(spec, draft) {
  if (spec.kind === 'tokens') return Array.isArray(draft) ? draft : []
  // 0073. One of the four states, or '' for inherit — nothing to coerce, and the
  // empty string is a VALUE here rather than a missing one: it is how the work
  // says "follow my settings".
  if (spec.kind === 'order') return String(draft || '')
  if (spec.kind === 'year') {
    // The phrase the date field holds ("c. 380 BCE"): a BCE year is negative and
    // the estimate is its own column, and so are the month and day. A phrase that
    // is no date never gets here — yearRefusal stops the save.
    const { year, md, circa } = readWorkDate(draft)
    return { [spec.key]: year, [spec.circaKey]: circa, [spec.mdKey]: md }
  }
  if (spec.kind === 'number') return Number(String(draft).trim()) || 0
  // A COUNT IS NOT A NUMBER, and the difference is a 400 the reader cannot read.
  // `series_index` is deliberately fractional — Discworld 22.5 is a real book —
  // while a page count is a whole non-negative one, and the server's field is an
  // int: sending 480.5 fails the JSON decode before any validation gets to say
  // something useful about it. Rounded here, where the typo is.
  if (spec.kind === 'count') return Math.max(0, Math.round(Number(String(draft).trim()) || 0))
  // A supplier id is a positive whole number or nothing at all; 0 is how the
  // API spells "clear it", so an emptied field and a typo both land there
  // rather than sending a fraction the server would only reject.
  if (spec.kind === 'id') return idNum(draft)
  return String(draft ?? '').trim()
}

// resting turns a stored value into what InlineField edits and shows.
function resting(spec, it) {
  const v = it?.[spec.key]
  if (spec.kind === 'tokens') return v || []
  // 0073 — THE STORED STATE, not its word. This function's own first line says it
  // turns a value into what InlineField "edits and shows", and for this kind those
  // are two different strings: the slider is driven by `quote-first` and the
  // resting row reads "quotation first". Returning the word here would hand the
  // slider a value matching none of its four stops, so every work would open as
  // unset — see the row's own `display` prop, which is where the word belongs.
  if (spec.kind === 'order') return v == null ? '' : String(v)
  // The editable phrase, not the printed one: the row prints it with formatYear.
  if (spec.kind === 'year') return workDateInput(v, it?.[spec.mdKey], it?.[spec.circaKey])
  if (spec.kind === 'number' || spec.kind === 'count' || spec.kind === 'id') return v ? String(v) : ''
  return v == null ? '' : String(v)
}

// blank — "this field holds nothing". Kind-aware, because the numeric fields
// spell nothing as 0, not as "": a book with no year stores published_year 0,
// and a plain string test would call that filled. Getting this wrong both ways
// at once is what made it worth its own function — an unset year would refuse to
// pre-tick, and a match that also has no year would propose "0" as a change.
// One name, however it is cased or spaced.
const sameName = (a, b) => !!a && !!b && a.trim().toLowerCase() === b.trim().toLowerCase()

function blank(v, kind) {
  if (Array.isArray(v)) return v.length === 0
  if (kind === 'year' || kind === 'number' || kind === 'count' || kind === 'id') return !Number(v)
  return String(v ?? '').trim() === ''
}

// useWorkRecord — the record a panel body is looking at, and the writes to it.
//
// A PANEL BODY MUST OWN ITS RECORD, and this is what it cost to learn. A panel's
// descriptor is captured when it is PUSHED: `render: () => <WorkDetails item={…}/>`
// closes over the record as it stood at that moment, and the stack entry is
// immutable, so a page that re-renders with a newer record does not reach it. The
// panel stack also renders only its TOP entry, so opening a sheet unmounts the
// body underneath and walking back mounts a fresh one from that same captured
// prop. Both together meant: save the title, watch the row snap back to the old
// one, and every later save restate the record as it stood when Details opened.
//
// So the prop is a SEED and not the truth. The body reads the work back on mount
// — one GET, the same thing identity.jsx's panels do — writes from what it read,
// and reports upward so the page behind it stays in step. Walking back into a
// body refetches, which is why a sheet's save is visible the moment you return.
function useWorkRecord({ kind, initial, onChanged, specs, creditSpecs }) {
  const path = kind === 'book' ? 'books' : 'movies'
  const [rec, setRec] = useState(initial)
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')
  const id = initial?.id
  useEffect(() => {
    if (!id) return undefined
    let live = true
    json('GET', `/${path}/${id}`).then((r) => {
      // Silent on failure, deliberately: the seed is a real record and the panel
      // is usable from it. A red line over a form that is working, because a
      // freshness check did not answer, would be the worse of the two states.
      //
      // AND ONLY IF IT IS THE SAME RECORD. Adopting whatever came back would let
      // a reply the panel did not expect — an error body, a redirect, a stub —
      // blank a form the reader is looking at, which is a worse failure than the
      // staleness this read exists to end.
      if (live && r.ok && r.data && r.data.id === id) setRec(r.data)
    })
    return () => { live = false }
  }, [path, id])

  // BOTH DIRECTIONS ON EVERY WRITE. Setting only the local copy leaves the page
  // behind the panel stale; calling only upward leaves the row you just saved
  // showing what it used to say.
  const emit = (next) => {
    if (!next) return
    setRec(next)
    onChanged?.(next)
  }

  async function save(patch, label) {
    setBusy(label || 'save')
    setError('')
    const r = await json('PUT', `/${path}/${rec.id}`, { ...fullState(kind, rec), ...patch })
    setBusy('')
    if (!r.ok) {
      setError(errText(r, t('error.save.generic')))
      return false
    }
    emit(r.data)
    return true
  }

  function specFor(key) {
    return (specs || []).find((sp) => sp.key === key) || (creditSpecs || []).find((sp) => sp.key === key)
  }

  // saveAll — every open, edited row committed in ONE request.
  //
  // Merged into a single patch rather than looped over saveField, and that is
  // the whole correctness argument. Each row PUTs the FULL record with its own
  // field changed, so six rows saving themselves is six full-state writes over
  // the top of each other: in parallel the last reply wins, and in sequence each
  // one still reads the record as it was before the previous reply landed.
  // Either way five edits are silently lost behind five toasts saying they were
  // saved.
  async function saveAll(entries, closeAll) {
    const patch = {}
    for (const e of entries) {
      const spec = specFor(e.key)
      if (!spec) continue
      const refused = yearRefusal(spec, e.get())
      if (refused) {
        setError(refused)
        return false
      }
      const next = coerce(spec, e.get())
      // A year writes two columns, so coerce hands back a patch rather than a
      // value — the same branch saveField takes, for the same reason.
      Object.assign(patch, next && typeof next === 'object' && !Array.isArray(next)
        ? next
        : { [spec.key]: next })
    }
    if ('title' in patch && !String(patch.title).trim()) {
      setError(t('error.validate.title-required'))
      return false
    }
    if (!Object.keys(patch).length) return true
    if (await save(patch)) {
      // Closed only after the server agreed, like every row does on its own: a
      // failed save must leave what you typed on the screen.
      closeAll()
      const n = entries.length
      toast(t('common.work.fields-saved.toast', { count: n, n }))
      return true
    }
    // Reported, because the ✓ closes the panel afterwards and must not close it
    // over a failed write — the error line and what you typed both have to stay.
    return false
  }

  async function saveField(spec, draft) {
    const refused = yearRefusal(spec, draft)
    if (refused) {
      setError(refused)
      return false
    }
    const next = coerce(spec, draft)
    if (spec.key === 'title' && !String(next).trim()) {
      setError(t('error.validate.title-required'))
      return false
    }
    // A year writes two columns (the year and whether it is an estimate), so
    // coerce may return a patch instead of a value. Arrays are token fields and
    // are values, not patches.
    const patch =
      next && typeof next === 'object' && !Array.isArray(next) ? next : { [spec.key]: next }
    const ok = await save(patch)
    if (ok) toast(t('common.work.field-saved.toast', { field: spec.label.toLowerCase() }))
    return ok
  }

  return { rec, path, busy, setBusy, error, setError, emit, save, saveField, saveAll }
}

export function WorkDetails({ onClose, kind, item: seed, onChanged, onDelete, stack }) {
  // The credits are rows of the field list too, so this is the same objects filtered
  // out again rather than a second list beside it. Still resolved on its own, because
  // the work page's credit chips and the merge screen both want the credits AS A SET.
  const creditSpecs = creditSpecsFor(kind)
  const allSpecs = kind === 'book' ? BOOK_FIELDS : MOVIE_FIELDS
  const { rec: item, path, busy, setBusy, error, setError, emit, save, saveField, saveAll } =
    useWorkRecord({ kind, initial: seed, onChanged, specs: allSpecs, creditSpecs })
  // The medium, which decides three things on this screen: what the credit is
  // called, which supplier ids are worth showing, and what "Type" reads as.
  // `book` has no media type of its own, so it is its own answer.
  //
  // FROM THE RECORD, NOT THE SEED. The Metadata console opens this with an id and a
  // title, so a game read as a film here and offered Director and Collection where
  // its own page offers Studio, Publisher and Series (#158).
  const mediaType = kind === 'book' ? 'book' : item?.media_type || 'movie'
  const specs = specsFor(allSpecs, mediaType)
  const [view, setView] = useState('fields') // fields | lookup | merge
  const [merge, setMerge] = useState(null) // { rows, candidate }
  const [genreSuggestions, setGenreSuggestions] = useState([])

  // NO `open` PROP ANY MORE: the panel stack mounts this only while it is open, so
  // mounting IS opening. What used to be "reset whenever open goes true" is now an
  // unconditional reset on mount, which is the same guarantee with nothing to keep
  // in step — re-opening always lands on the field list rather than on a half-done
  // merge from last time.
  useEffect(() => {
    json('GET', '/genres').then((r) => { if (r.ok) setGenreSuggestions(r.data.genres || []) })
    setView('fields')
    setMerge(null)
    setError('')
  }, [])

  if (!item) return null

  // ---- adopting a match ----------------------------------------------------
  // Building the merge rows is the whole difference from the old behaviour: the
  // candidate is not applied, it is *proposed*, field by field.
  function proposeBook(c) {
    const cand = {
      title: c.title || '',
      author: c.author || '',
      isbn: c.isbn13 || '',
      published_year: c.published_year || 0,
      published_md: c.published_md || '',
      series: c.series || '',
      series_index: c.series_index || 0,
      genres: c.genres || [],
      description: c.description || '',
      // 0061. The suppliers have always sent these and the app always dropped
      // them; a match that carries a publisher and does not offer it is a match
      // silently declining to fill the blank it can fill.
      subtitle: c.subtitle || '',
      publisher: c.publisher || '',
      pages: c.pages || 0,
    }
    return buildRows(cand, c.cover_url || '')
  }

  function proposeMovie(c) {
    const cand = {
      title: c.title || '',
      release_year: c.release_year || 0,
      release_md: c.release_md || '',
      description: c.overview || '',
      media_type: c.media_type || item.media_type || 'movie',
    }
    // THE MATCH'S OWN ID IS PROPOSED, AND IT IS THE POINT OF MIXING SOURCES.
    //
    // The rule below still stands for the ids this candidate does NOT carry: an
    // id adopted without the record behind it points at something it does not
    // describe. But THIS id IS the record — the reader is looking at the match it
    // names — and taking it alone is the one way to say "keep TMDB's title and
    // year, and remember which TheTVDB record this is". That is what makes the
    // character art reachable: `Cast from TheTVDB` needs a tvdb_id on the row and
    // refuses to search for one, so without this the only route was reading the
    // number off their website and typing it in.
    const idKey = { tvdb: 'tvdb_id', tmdb: 'tmdb_id', igdb: 'igdb_id' }[c.source || 'tmdb']
    const idValue = Number(c.source === 'tmdb' ? c.tmdb_id || c.source_id : c.source_id)
    if (idKey && Number.isInteger(idValue) && idValue > 0) cand[idKey] = idValue
    return buildRows(cand, c.poster_url || '')
  }

  // buildRows keeps only the fields the match actually has something to say
  // about AND that differ from what is stored. A row that would change nothing
  // is noise on a phone screen.
  function buildRows(cand, artUrl) {
    const rows = []
    for (const spec of specs) {
      // A match proposes the fields it actually carries — including, since the
      // mixing change, the id of the record it IS (see proposeMovie). The OTHER
      // suppliers' ids are still deliberately absent: adopting one without the
      // record behind it would leave the row pointing at something it does not
      // describe, and "Re-sync everything" is the control that changes both
      // together.
      if (!(spec.key in cand)) continue
      const next = cand[spec.key]
      if (blank(next, spec.kind)) continue
      const current = item[spec.key]
      let same = Array.isArray(next)
        ? JSON.stringify([...next].sort()) === JSON.stringify([...(current || [])].sort())
        : String(next ?? '') === String(current ?? '')
      // THE DATE IS ONE ROW, year and day together. A day is offered with a new
      // year, or into the same year where the work has none: never over a day
      // the reader already has.
      const day = spec.mdKey
        ? { md: cand[spec.mdKey] || '', currentText: formatWorkDate(current, item[spec.mdKey]), nextText: formatWorkDate(next, cand[spec.mdKey]) }
        : null
      const fillsDay = same && !!day?.md && !item[spec.mdKey]
      if (fillsDay) same = false
      if (same) continue
      rows.push({
        ...day,
        key: spec.key,
        label: labelFor(spec, mediaType),
        spec,
        current,
        next,
        // Fill a blank without asking twice; never pre-tick an overwrite, nor a
        // month and day the reader set or cleared.
        take: !(day?.md && keepsOwnDay(item, spec.mdKey)) && (fillsDay || blank(current, spec.kind)),
      })
    }
    const currentArt = item.cover_path || item.poster_path
    if (artUrl) {
      rows.push({
        key: '__cover',
        label: t(kind === 'book' ? 'common.field.cover.label' : 'common.field.poster.label'),
        art: true,
        current: currentArt ? coverImgURL(currentArt) : '',
        next: artUrl,
        take: !currentArt,
      })
    }
    return rows
  }

  async function applyMerge(rows) {
    const chosen = rows.filter((r) => r.take)
    if (!chosen.length) {
      setView('fields')
      return
    }
    const patch = {}
    for (const r of chosen) {
      // A movie candidate's poster_url is the w342 picker thumbnail. Store the
      // original instead, the same upgrade the cover search does — otherwise
      // taking a poster here quietly saves a worse image than the search would.
      if (r.key === '__cover') patch[kind === 'book' ? 'cover_url' : 'poster_url'] = kind === 'book' ? r.next : hiResPoster(r.next)
      else patch[r.key] = r.next
      if (r.spec?.mdKey && r.md) patch[r.spec.mdKey] = r.md
    }
    // EACH TAKEN FIELD IS CREDITED TO ITS SUPPLIER. Without this the save was an
    // edit like any other and the server recorded every field as the reader's:
    // the owner's report, a looked-up match showing no supplier mark and moving
    // no count. The server credits only what this save changes.
    patch.sources = {}
    for (const r of chosen) {
      const field = r.key === '__cover' ? (kind === 'book' ? 'cover' : 'poster') : r.key
      const src = merge.candidate?.sources?.[field] || merge.candidate?.source
      if (src) patch.sources[field] = src
    }
    if (await save(patch, 'merge')) {
      toast(t('common.work.merge.toast', { count: chosen.length, n: chosen.length }))
      setMerge(null)
      setView('fields')
    }
  }

  // resync is the film side's all-in option: the server re-pulls poster, cast,
  // genres and details from the chosen supplier. Cast in particular exists
  // nowhere in a search result, so field-picking alone cannot produce it.
  async function resync(c) {
    setBusy('resync')
    setError('')
    const r = await json('PUT', `/movies/${item.id}`, {
      source: c.source || 'tmdb',
      source_id: c.source === 'tvdb' ? c.source_id : String(c.tmdb_id || c.source_id),
      media_type: c.media_type || item.media_type || 'movie',
    })
    setBusy('')
    if (!r.ok) return setError(errText(r, t('error.sync.source')))
    emit(r.data)
    toast(t('common.work.resync.toast'))
    setMerge(null)
    setView('fields')
  }

  // THE PANEL'S TITLE IS FIXED AT "DETAILS" and the two sub-views name themselves
  // in the body. `panel.title` is read from the immutable stack entry, so a title
  // that changed with `view` could not survive the move — and the repair that
  // looks obvious, pushing lookup and merge as their own panels, would move
  // `save`, `busy` and `error` out of one component into three closures, which is
  // a second change wearing this one's clothes. Nothing becomes unnamed: the
  // lookup draws its own heading row and the merge draws its source label, each
  // already with its own back key.
  return (
    <>
      <ErrorText>{error}</ErrorText>

      {view === 'fields' && (
        <FieldList
          kind={kind}
          item={item}
          stack={stack}
          specs={specs}
          creditSpecs={creditSpecs}
          mediaType={mediaType}
          busy={busy}
          genreSuggestions={genreSuggestions}
          onSaveField={saveField}
          onSaveAll={saveAll}
          onClose={onClose}
          onCover={(patch) => save(patch, 'cover')}
          onChanged={emit}
          onFetch={() => setView('lookup')}
          onDelete={onDelete}
        />
      )}

      {view === 'lookup' && (
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <FieldIconButton
              icon={<IconBack />}
              ariaLabel={t('common.work.lookup.back.aria')}
              onClick={() => setView('fields')}
            />
            {/* "PICK THE MATCH", which is the pack's own title for this surface
                (character-popup's sibling, work-details-popup.dc.html: `title:
                'Pick the match'`). It read "pick the closest match" until the
                string was renamed to match — an earlier version of this comment
                described the rename before it had been done, which is the kind of
                claim that makes a comment worse than none. "Closest" was also the
                word that made a reader think one of them had to be taken;
                nothing on this surface writes. The crumb saying what the search
                used is the picker's own, because only it knows what it sent. */}
            <MonoLabel>{t('common.work.lookup.pick.label')}</MonoLabel>
            <InfoDot title={t('common.work.lookup.info.title')} text={t('common.work.lookup.info.body')} />
          </div>
          {kind === 'book' ? (
            <BookLookupPicker
              auto
              isbn={item.isbn}
              title={item.title}
              author={item.author}
              asin={item.asin}
              onPick={(c) => { setMerge({ rows: proposeBook(c), candidate: c }); setView('merge') }}
            />
          ) : (
            <MovieLookupPicker
              auto
              title={item.title}
              year={item.release_year}
              mediaType={item.media_type || 'movie'}
              tmdbId={item.tmdb_id}
              tvdbId={item.tvdb_id}
              onPick={(c) => { setMerge({ rows: proposeMovie(c), candidate: c }); setView('merge') }}
            />
          )}
          {/* THE CAST-ONLY FETCHES, on the screen the reader came to fetch from.
              They used to live inside the People panel, two screens away from the
              lookup they are a narrower version of — so a reader who wanted this
              title's cast pressed "Fetch metadata", got a title picker, and never
              found the button that asks for the cast alone. Below the picker
              rather than above it: the picker is what most people came for, and
              these two are the answer to "the record is fine, its cast is thin".

              A book has neither: TheTVDB has no books and IMDb has no books. */}
          {kind !== 'book' && (
            <div className="space-y-2 border-t pt-3" style={{ borderColor: 'var(--line)' }}>
              <MonoLabel>{t('cast.fill.heading.label')}</MonoLabel>
              <CastFills
                item={item}
                // A NEW RECORD CARRYING THE NEW CAST, which is the same contract
                // the People panel keeps — handing back `item` would be a state set
                // to the same reference, which React bails out of.
                onFilled={(cast) => emit({ ...item, cast: cast || [] })}
              />
            </div>
          )}
        </div>
      )}

      {view === 'merge' && merge && (
        <MergeScreen
          kind={kind}
          rows={merge.rows}
          candidate={merge.candidate}
          busy={busy}
          onBack={() => setView('lookup')}
          onApply={applyMerge}
          onResync={kind === 'movie' ? () => resync(merge.candidate) : null}
        />
      )}
    </>
  )
}

// ---- the two sheets, and the door with the people behind it ----------------

// fieldSheetPanel — one field, its own surface, the panel's own ✓.
//
// A SHEET IS NOT A SECOND KIND OF ROW. The pencil is the same pencil; what
// differs is only that a description needs several lines and room to reread, and
// a token list needs its own filtered picker. Both were being edited in the
// gap under a 44px label, which is the shape the handoff calls a letterbox.
//
// It registers a form with the panel chrome exactly as the field list does, so
// the ✓ in the header commits it, Escape and the scrim ask before discarding,
// and a failed write keeps the sheet open with what was typed still in it.
function FieldSheet({ kind, item, spec, label, genreSuggestions, onChanged, onDone }) {
  // ITS OWN RECORD, for useWorkRecord's stated reason: this panel unmounted the
  // form underneath it, so a save written from the form's captured copy would
  // restate the work as it stood when Details opened.
  const { rec, busy, error, saveField } = useWorkRecord({
    kind, initial: item, onChanged, specs: [spec],
  })
  const value = resting(spec, rec)
  const [draft, setDraft] = useState(value)
  const [seeded, setSeeded] = useState(false)
  // The read-back lands a frame later, and a draft nobody has touched follows it.
  useEffect(() => {
    if (seeded) return
    setDraft(value)
  }, [value, seeded])
  const host = useFormHost('')
  // The chrome's guard reads a COUNT of unsaved things, and a sheet holds one.
  //
  // WORKED OUT HERE AND HANDED UP ONLY WHEN IT FLIPS, NOT ON EVERY LETTER. With
  // the draft itself in the deps, each letter ran the cleanup and the effect —
  // setDirty(0), then setDirty(1) — which is an update to the panel around the
  // sheet that React leaves for a turn of its own. Typed faster than the browser
  // gives it that turn, every letter's render ended with one still waiting, React
  // counted them as a chain, and past fifty it threw "Maximum update depth
  // exceeded" out of the next letter's own setState and lost that letter: the
  // capture form's defect (QuoteForm's publish to its title bar, AddSurface.jsx),
  // one screen over. The count is 0 or 1, and it changes on the first letter and
  // when the text is typed back to what is stored.
  const dirty = spec.kind === 'tokens'
    ? JSON.stringify([...(draft || [])]) !== JSON.stringify([...(value || [])])
    : String(draft ?? '') !== String(value ?? '')
  useEffect(() => {
    host?.setDirty?.(dirty ? 1 : 0)
    return () => host?.setDirty?.(0)
  }, [host, dirty])

  async function submit(e) {
    // Somebody else's submit is not this one's — see the field list's own note.
    if (e.target !== e.currentTarget) return
    e.preventDefault()
    if (await saveField(spec, draft) === false) return
    host?.setDirty?.(0)
    onDone()
  }

  const edit = (next) => {
    setSeeded(true)
    setDraft(next)
  }

  return (
    <form id={host?.formId} onSubmit={submit} style={{ display: 'grid', gap: 'var(--row)' }}>
      <ErrorText>{error}</ErrorText>
      <MonoLabel>{label}</MonoLabel>
      {spec.kind === 'tokens' ? (
        <TokenInput
          value={draft || []}
          onChange={edit}
          suggestions={genreSuggestions}
          placeholder={t('common.field.genres.placeholder')}
          ariaLabel={label}
          transform={titleCaseGenre}
        />
      ) : (
        // TWELVE ROWS, not four. This is the whole reason the field has a surface
        // of its own: a blurb is read while it is being corrected, and four rows
        // of a nine-hundred-pixel panel is a slot to type into rather than a page
        // to read.
        <textarea
          className="tp-input"
          rows={12}
          value={draft ?? ''}
          aria-label={label}
          disabled={!!busy}
          onChange={(e) => edit(e.target.value)}
        />
      )}
    </form>
  )
}

export function fieldSheetPanel(stack, { kind, item, spec, label, genreSuggestions, onChanged }) {
  return {
    title: label,
    saveTip: t('common.action.save.label'),
    render: () => (
      <FieldSheet
        kind={kind}
        item={item}
        spec={spec}
        label={label}
        genreSuggestions={genreSuggestions}
        onChanged={onChanged}
        onDone={() => stack.back()}
      />
    ),
  }
}

// WorkPeople — the credits and the cast, which are one question asked in one
// place.
//
// A WORK'S PEOPLE ARE NOT A VALUE. Three text boxes and a twenty-row cast list
// sitting among Year, ISBN and Series told the reader that "author" is the same
// size of edit as "series number", and put the list nobody can miss above the
// form rather than in it. Behind one door they are what they are: a list of
// people with roles, faces and actions of their own.
function WorkPeople({ kind, item, creditSpecs, mediaType, stack, onChanged, onDone, onOpenCharacter }) {
  // ITS OWN RECORD, like the sheets: pushing this panel unmounts the form under
  // it, so both the values these rows show and the full state they write have to
  // come from a read this panel made rather than from the form's captured copy.
  const { rec, busy, error, saveField, saveAll } = useWorkRecord({
    kind, initial: item, onChanged, creditSpecs,
  })
  const fieldSources = useMemo(() => {
    const out = {}
    for (const fs of rec?.field_sources || []) if (fs?.field) out[fs.field] = fs
    return out
  }, [rec])
  const unsaved = useUnsavedFields()
  const host = useFormHost('')
  useEffect(() => {
    host?.setDirty?.(unsaved.count)
    return () => host?.setDirty?.(0)
  }, [host, unsaved.count])

  async function submit(e) {
    if (e.target !== e.currentTarget) return
    e.preventDefault()
    const entries = unsaved.collect()
    for (const e2 of entries) {
      if (e2.save && (await e2.save()) === false) return
    }
    if (unsaved.count && !(await saveAll(entries, unsaved.closeAll))) return
    onDone()
  }
  const swallowEnter = (e) => {
    if (e.key !== 'Enter' || !(e.target instanceof HTMLInputElement)) return
    if (e.target.form === e.currentTarget) e.preventDefault()
  }

  return (
    <form id={host?.formId} onSubmit={submit} onKeyDown={swallowEnter} style={{ display: 'grid', gap: 'var(--row)' }}>
      <UnsavedFieldsContext.Provider value={unsaved.host}>
        <ErrorText>{error}</ErrorText>
        {/* ONE EDITOR PER FACT, which is why the credits are no longer drawn here.
            They are rows of the Details form again (see creditSpecsFor), and a
            field with two editors is a field whose two editors will disagree the
            first time one of them learns something the other does not. What is
            left is what this panel is FOR: the cast, which is a list of people
            with roles, faces and actions of their own rather than a value. */}
        {/* THE WORK'S CHARACTERS, who plays them, and both of their pictures.
            Books included: a book's cast is the characters the reader names, and
            0048 has stored them for as long as a film's. What is film-only is the
            FETCH, and that gate is inside the panel where it belongs. */}
        <CastSection
          kind={kind}
          item={rec}
          onCastChanged={(cast) => onChanged?.({ ...rec, cast: cast || [] })}
          onOpenCharacter={onOpenCharacter}
        />
      </UnsavedFieldsContext.Provider>
    </form>
  )
}

export function workPeoplePanel(stack, props) {
  return {
    title: t('common.field.people.label'),
    saveTip: t('common.work.people.done.tip'),
    render: () => (
      <WorkPeople
        {...props}
        stack={stack}
        onDone={() => stack.back()}
        // A CHARACTER'S PAGE, PUSHED ON TOP OF THIS LIST rather than replacing it:
        // the reader presses V, reads who V is, and Back puts them back among the
        // cast. `work` is what makes the page open ON THIS WORK — see
        // characterPanel, which lifts that one appearance above the rest.
        //
        // Built here because this is where the stack is, and because cast.jsx
        // cannot import identity.jsx: identity.jsx already imports the picture
        // hook out of cast.jsx, and the two would form a cycle.
        onOpenCharacter={(row) => stack.push(characterPanel(stack, {
          id: row.character_id,
          name: row.character,
          // THE ROW, not just the work. One work can bill a character twice — two
          // performers for one part — and both rows point at one record, so a
          // panel told only the work lifts whichever comes first and leaves the
          // reader looking at the sibling of the row they pressed.
          work: { kind: props.kind, id: props.item.id, title: props.item.title, castId: row.id },
        }))}
      />
    ),
  }
}

// LinksHost — a work's ways out on ONE screen: every id it can be filed under,
// the links it holds, and the box that adds one. The pencil on the section's head
// and the ＋ at the end of its row both open it. The owner, of the screens it
// replaces — an ids dialog behind the pencil, and behind the ＋ a list that was
// empty for most works with the paste box one press further in: "the edit and add
// opens separate screens. They can be merged into one. And also add has a
// middleman screen with nothing, that can be skipped."
//
// ONE REQUEST STILL, which is what the ids' dialog existed for (the pack: "Ids
// saved — every one in a single request"): the ids edited here and a pasted link
// go out together on the one ✓, and its badge counts both. A link's ✕ saves at
// once, as it always did.
//
// EVERY ID, FILLED OR NOT, unlike the strip outside — this is the place the
// missing ones are missing FROM, so an empty box here is the offer the strip
// deliberately does not make.
//
// A SAVE THAT FAILS SAYS SO, on the screen it failed on: the ids dialog this
// replaces showed its error, and a ✓ that does nothing and says nothing is worse.
function LinksHost({ kind, item, onChanged, specs, mediaType, focus, onDone }) {
  const linkSpec = { key: 'links', label: t('common.field.links.label') }
  const { rec, busy, error, save } = useWorkRecord({ kind, initial: item, onChanged, specs: [...specs, linkSpec] })
  const [draft, setDraft] = useState({})
  const stored = (sp) => {
    const raw = rec[sp.key]
    return raw === 0 || raw === '0' ? '' : String(raw ?? '')
  }
  const shown = (sp) => draft[sp.key] ?? stored(sp)
  // WHAT THE TICK COUNTS: ids whose SUBSTANCE differs from what is stored.
  // Trimmed, because a trailing space is not a change to an id, and retyping the
  // same number is not one either.
  const changed = specs.filter((sp) => shown(sp).trim() !== stored(sp).trim())
  // A SAVE THAT LANDS SAYS SO, as every field's does (saveField's toast): the
  // screens this replaces saved through saveField, and an add or a removal that
  // went quiet when they merged reads as one that did not happen. It names what
  // the press saved — the pack's id save says "Ids saved" — so an id edited alone
  // is not reported as a link.
  const linksWord = () => t('common.field.links.label').toLowerCase()
  const saved = (ok, field) => {
    if (ok) toast(t('common.work.field-saved.toast', { field }))
    return ok
  }
  const write = async (links) => saved(await save({
    ...Object.fromEntries(changed.map((sp) => [sp.key, coerce(sp, shown(sp))])),
    ...(links === undefined ? {} : { links }),
  }, 'ids'), !changed.length ? linksWord() : links === undefined ? t('work.ids.saved.field') : t('work.ids.both.saved.field'))
  return (
    <PasteLink
      // THE WHOLE RECORD AND NOT JUST THE LINKS, because the pages this screen
      // can offer are derived from the row's own pinned ids — a tmdb_id, an OL
      // key, a fandom wiki. `rec` rather than `item`: this panel re-reads, so a
      // lookup that pinned an id a moment ago is already in it.
      item={rec}
      value={rec.links || ''}
      busy={busy}
      changed={changed.length}
      onSave={write}
      onDone={onDone}
      focus={focus}
    >
      <ErrorText>{error}</ErrorText>
      {specs.map((sp, i) => (
        <Field
          key={sp.key}
          id={`work-id-${sp.key}`}
          // The pencil's door lands on the first id, as the ＋'s lands in the box.
          autoFocus={focus === 'ids' && i === 0}
          label={labelFor(sp, mediaType)}
          value={shown(sp)}
          // THE EVENT, NOT THE VALUE. `Field` passes its input's onChange
          // straight through, so a handler written for a value receives the
          // event and stores "[object Object]" — which is exactly what the id
          // the old dialog wrote turned out to be until a test read the body.
          onChange={(e) => setDraft((d) => ({ ...d, [sp.key]: e.target.value }))}
        />
      ))}
      {specs.length > 0 && <p className="microcopy" style={{ color: 'var(--faint)' }}>{t('work.ids.form.hint')}</p>}
      <WorkLinks value={rec.links || ''} onSave={async (links) => saved(await save({ links }, 'links'), linksWord())} />
    </PasteLink>
  )
}

export function workLinksPanel(stack, props) {
  return {
    title: t('common.field.links.label'),
    saveTip: t('work.ids.save.tip'),
    render: () => <LinksHost {...props} onDone={() => stack.back()} />,
  }
}

// workDetailsPanel — the descriptor a screen opens, in identity.jsx's idiom.
//
// `wide` because this is a form of a dozen rows rather than a list of links, and
// `saveTip` is what the panel's ✓ says when the form has no objection of its own.
// `onClose` closes the WHOLE stack rather than walking back one: the field list's
// own ✓ means "I am finished here", and a Details panel is never opened from
// inside another one.
export function workDetailsPanel(stack, { kind, item, onChanged, onDelete, onGoToWork = null }) {
  return {
    title: t('common.work.details.title'),
    // A WAY OUT TO THE WORK ITSELF, where the caller gave one. The owner asked for
    // it on the pills that open this panel from a person's row: "These pills will
    // open the work details popup (which when opened from here, will have a go to
    // work button in the top bar)."
    //
    // AND ONLY WHERE THE CALLER GAVE ONE. Opened from the work's own page this
    // panel is already AT the work, so the button would point at the screen behind
    // it — which is why it is a prop rather than something this file derives. The
    // repo's rule for a door that goes nowhere is not to draw it.
    ...(onGoToWork ? {
      headVerb: (
        <IconButton
          icon={<IconOpen />}
          ariaLabel={t('metadata.work.goto.aria', { title: item?.title || '' })}
          tooltip={t('metadata.work.goto.label')}
          onClick={() => { stack.close(); onGoToWork() }}
        />
      ),
    } : null),
    wide: true,
    saveTip: t('common.work.details.done.tip'),
    render: () => (
      <WorkDetails
        kind={kind}
        item={item}
        stack={stack}
        onChanged={onChanged}
        onDelete={onDelete}
        onClose={() => stack.close()}
      />
    ),
  }
}

// ---- the resting view ------------------------------------------------------

function FieldList({ kind, item, stack, specs, creditSpecs, mediaType, busy, genreSuggestions, onSaveField, onSaveAll, onCover, onChanged, onFetch, onDelete, onClose }) {
  // THE FILE THESE QUOTES CAME FROM. The verb is the registry's, the same entry the
  // work card's menu renders, so the two doors cannot drift. SourceSection draws it
  // beside the file that is held and what the last library scan found.
  const [sourceVersion, setSourceVersion] = useState(0)
  const source = useSourceDoor(() => setSourceVersion((v) => v + 1))
  const sourceAct = actionsFor(kind, item, { addSource: () => source.add(kind, item) }).find((a) => a.id === 'sourceAdd')
  // THE SEARCH DOOR IS READ FROM THE SHELL, not threaded through the seven
  // callers that open this sheet — the same lesson `onOpenWork` and `onSearch`
  // both taught on the identity panels: "a capability that has to be re-threaded
  // at each call site is a capability that is absent at most of them".
  const onSearch = useSearchDoor()
  // The total this work's own card already draws, per shelf.
  const workQuotes = (kind === 'book' ? item.annotation_count : item.dialogue_count) || 0
  const artPath = kind === 'book' ? item.cover_path : item.poster_path
  // field_sources[] -> { field: { source, at } }, so a row is one lookup rather than a
  // scan. Empty when the record has none, which is every record until something
  // fetches or somebody edits it — and an empty tag is the right answer there.
  const fieldSources = useMemo(() => {
    const out = {}
    for (const fs of item?.field_sources || []) if (fs?.field) out[fs.field] = fs
    return out
  }, [item])

  // ── THE FORM'S ROWS, AND THE IDS THAT ARE NOT ROWS ──
  //
  // `ids: true` takes a spec out of this list and into the strip at the foot of
  // the panel. Split here rather than at the table, so both halves are derived
  // from one ordered list and a spec cannot end up in neither.
  const rows = useMemo(() => specs.filter((sp) => !sp.ids), [specs])
  const idSpecs = useMemo(() => specs.filter((sp) => sp.ids), [specs])

  // THE DOOR BEHIND EVERY TAG — handoff §1.2's last clause. One opener rather
  // than a prop per row: the panel needs the field name, its label and the
  // supplier currently credited, and every branch below already has all three in
  // hand. Absent when there is no stack (the glossary renders this list without
  // one), which leaves each tag the plain label it has always been.
  const openOffers = (spec, label, prov) =>
    stack && prov?.source && OFFERED_FIELDS.has(spec.key)
      ? () => stack.push(fieldOffersPanel(stack, {
          kind, item, field: spec.key, label, storedSource: prov.source, onChanged,
        }))
      : undefined

  // ── THE FACE ON A CREDIT ──
  //
  // The pack draws a 30px round portrait beside every credit field's value
  // (`work-details-popup.dc.html:661-669`) — the same picture the credit chips on
  // the work page wear, at the same size, from the same `usePeople` map. A name
  // with a face beside it is a RECORD; a name on its own is a string, and the
  // whole of 0056 was the difference.
  //
  // THREE HOOKS AND NOT A LOOP, which `WorkDetail.jsx` states the reason for at
  // its own three: a hook count that varies with a spec list is a hook count that
  // changes between renders the first time a medium has fewer credits. Three is
  // the most any kind has (a book's author, translator, editor); a film has one.
  // THE DEFAULT SEPARATORS, and this is a real limitation stated rather than
  // hidden: whether `&` means two people is the READER's setting, and it is
  // threaded to the screens as a prop that does not reach a panel. A wrong split
  // here costs one face — the row still prints exactly what is stored, because
  // the split is used for the PICTURES and never for the value.
  const seps = DEFAULT_CREDIT_SEPS
  const credit0 = usePeople(personKindFor(creditSpecs[0], mediaType))
  const credit1 = usePeople(personKindFor(creditSpecs[1], mediaType))
  const credit2 = usePeople(personKindFor(creditSpecs[2], mediaType))
  const creditMaps = [credit0.map, credit1.map, credit2.map]

  // ── THE CAST THE STRIP DRAWS ──
  //
  // FETCHED HERE RATHER THAN TAKEN OFF `item`. The record already carries `cast`,
  // and using it would have been one fewer request and the wrong list: the work
  // read does not adopt, so a work whose People panel has never been opened
  // serves a cast that is missing every character its own quotes name. The cast
  // endpoint is the one place adoption happens, and this is a surface that draws
  // the cast — so it asks the question at the address that answers it.
  const [castRows, setCastRows] = useState(null)
  useEffect(() => {
    let live = true
    setCastRows(null)
    json('GET', `/${kind === 'book' ? 'books' : 'movies'}/${item.id}/cast`).then((r) => {
      // AN ANSWER EITHER WAY, because `null` here means "still asking" and the
      // head is drawn only once the asking is over. A failed read left it null
      // for ever, so the section — whose own comment says "the head IS the door"
      // — never drew at all, and the only way into the cast editor went with it.
      // An empty list is the honest thing to show when the list could not be
      // fetched: the strip draws nothing and the door is still there.
      if (live) setCastRows(r.ok ? (r.data?.cast || []) : [])
    })
    return () => { live = false }
  }, [kind, item.id])

  // THE SAME NAME IS SAID ONCE. A performer billed as themselves, and an import that
  // had one name for both, printed it on both lines under every face (#158).
  const castTiles = useMemo(() => (castRows || []).map((row) => {
    const same = sameName(row.actor, row.character)
    return {
      key: String(row.id),
      name: row.character,
      // THE PACK PRINTS THE LINE ON BOTH MEDIA, in two different words, and this
      // note has now been wrong about it twice. Its film strip bills an unvoiced
      // dub as `not named` (`work-details-popup.dc.html:1123`); its BOOK strip
      // prints `no performer` under all five tiles (`:1092-1097`). The second is
      // what the earlier version of this comment called "a sentence repeated under
      // every tile" and dropped — which is exactly what the pack does, on purpose:
      // a book's cast is characters and the line says so, once per tile, rather
      // than leaving the reader to infer it from a gap.
      by: same ? '' : row.actor || t(kind === 'book' ? 'identity.credit.no-performer' : 'identity.credit.unnamed'),
      // THREE PICTURES, IN THE ORDER OF HOW MUCH THEY KNOW ABOUT THIS TILE: the
      // still this work holds of this character, then the character record's own
      // default, then the performer's headshot. The last is a real fallback and not
      // a confusion — a face under a character's name that belongs to the person
      // playing them is what a cast list has always looked like — but it is the
      // last, because a role in costume is what the tile is about.
      face: row.character_image_path || row.character_record_image || row.actor_image || '',
      faceName: row.character || row.actor,
      title: row.actor && !same ? `${row.character} · ${row.actor}` : row.character,
      onOpen: row.character_id && stack
        ? () => stack.push(characterPanel(stack, {
            id: row.character_id,
            name: row.character,
            work: { kind, id: item.id, title: item.title, castId: row.id },
          }))
        : undefined,
    }
  }), [castRows, kind, item.id, item.title, stack])

  // THE MASTER SAVE. Every row still saves itself — that is what the panel is
  // for, and changing one field should not cost more than one press. What it
  // did cost was six presses for six fields, so the header offers one.
  //
  // It goes through the dialog's own header slot rather than being a button
  // this component draws, so it lands in the same place on a phone's sheet and
  // on a desktop dialog, and greys with its reason on it like every other ✓.
  // "Nothing to save" is inside the five-word rule.
  // IT IS NEVER GREYED, AND IT CLOSES THE PANEL. It used to be blocked with
  // "Nothing to save" whenever no row was open with an unsaved edit in it, which
  // is the state the panel is in for most of the time it is on screen — so the ✓
  // in the header of a dialog you had just finished editing did nothing, and the
  // way out was the ✕ beside it. A ✓ that is inert more often than not is not a
  // save button, it is a decoration.
  //
  // So it means "done": commit whatever is open and leave. Nothing open is not an
  // error, it is the ordinary case — every row saves itself, so by the time you
  // reach for the header the work is usually already done and the only thing left
  // is the leaving.
  const unsaved = useUnsavedFields()
  const host = useFormHost('')
  // TELL THE CHROME WHAT IS AT STAKE. This registry has always known how many
  // rows are open with an unsaved change in them — the header's ✓ is drawn from
  // it — and nothing ever read it on the way OUT. So every dismissal was
  // unconditional: three rows opened and typed into went to one click on the
  // scrim, with no question asked. See PanelHost's guard.
  useEffect(() => {
    host?.setDirty?.(unsaved.count)
    // Leaving is not discarding: a panel that unmounts because it SAVED must not
    // leave a count behind for the next thing opened in the same host.
    return () => host?.setDirty?.(0)
  }, [host, unsaved.count])
  async function submit(e) {
    // A SUBMIT FROM SOMEBODY ELSE'S FORM IS NOT THIS ONE'S. React's synthetic
    // events bubble through the React tree — a portal does not stop them — so a
    // dialog rendered inside this panel that submits its own form used to run this
    // handler too, closing the panel out from under it and, if a field row was
    // open and dirty, writing the record nobody asked to write. The person editor
    // opened from the People panel did exactly that.
    if (e.target !== e.currentTarget) return
    e.preventDefault()
    // WHAT IS OPEN IN THE PANEL'S OWN SUB-EDITORS, first. A cast row registers a
    // `save` rather than a field: it writes through its own endpoint and cannot
    // join the merged patch below, but "saves everything open and closes" has to
    // be true of it or the reader loses what they typed to a button that says it
    // saved. A refusal stops the close, exactly as a refused field write does.
    const entries = unsaved.collect()
    for (const e2 of entries) {
      if (e2.save && (await e2.save()) === false) return
    }
    // A failed write keeps the panel open with its error and its drafts intact.
    if (unsaved.count && !(await onSaveAll(entries, unsaved.closeAll))) return
    onClose?.()
  }
  // ENTER IN A TEXT INPUT MUST NOT SUBMIT THIS FORM, and that has to be said
  // here rather than left to each control.
  //
  // The tick is `type="submit" form={formId}` and, since it stopped being greyed,
  // it is this form's DEFAULT BUTTON — so implicit submission fires on Enter from
  // any of the inputs inside it. That is: type a character's name in the People
  // panel, press Enter, and the whole Details panel closes without adding the
  // character. Two changes that were each harmless became one bug together, and
  // jsdom does not implement implicit submission, so nothing failed.
  //
  // Textareas are left alone: they take a newline and never implicitly submit.
  // Controls that WANT Enter — an InlineField committing a row, the combobox
  // picking a suggestion, the cast panel's own boxes — handle it on their own
  // element, and their handlers run before this one on the way up.
  //
  // `e.target.form === e.currentTarget` IS THE WHOLE OF THE SECOND VERSION. The
  // first swallowed Enter from every input in the subtree, which took it away from
  // the controls inside a NESTED form — the person editor, which submits on Enter
  // like any form — and left them dead. An input's `.form` is the form that owns
  // it, so this cancels implicit submission of THIS form and leaves every inner
  // one to its own business.
  const swallowEnter = (e) => {
    if (e.key !== 'Enter' || !(e.target instanceof HTMLInputElement)) return
    if (e.target.form === e.currentTarget) e.preventDefault()
  }
  return (
    // A real <form> bound to the header's ✓ by the HTML `form=` attribute, the
    // way every other dialog in this app does it.
    <form id={host?.formId} onSubmit={submit} onKeyDown={swallowEnter} className="space-y-3">
      <UnsavedFieldsContext.Provider value={unsaved.host}>
      {/* Artwork keeps its own icon row (upload · paste URL · search) — the same
          control CoverControls has always been, but wired to save immediately
          rather than stage a change for a Save button that no longer exists. */}
      <CoverControls
        kind={kind === 'book' ? 'books' : 'movies'}
        id={item.id}
        currentPath={artPath || ''}
        asin={item.asin}
        coverUrl=""
        clearCover={false}
        onSetUrl={(u, src) => onCover({
          [kind === 'book' ? 'cover_url' : 'poster_url']: u,
          // A picture taken from the strip is credited to whoever offered it;
          // a pasted address names nobody, and the server makes it the reader's.
          ...(src ? { sources: { [kind === 'book' ? 'cover' : 'poster']: src } } : {}),
        })}
        onClear={(reset) => { if (reset !== true) onCover({ clear_cover: true }) }}
        onUploaded={(next) => onChanged?.(next)}
        search={kind === 'book'
          ? { isbn: item.isbn, title: item.title, author: item.author, asin: item.asin }
          : { title: item.title, year: item.release_year, mediaType: item.media_type || 'movie', tmdbId: item.tmdb_id, tvdbId: item.tvdb_id, igdbId: item.igdb_id }}
      />

      {/* THE CAST MOVED BEHIND THE PEOPLE DOOR, with the credits it belongs
          beside. It used to sit HERE, above the form — twenty rows of a film's
          cast between the cover and the first field, which is the list nobody can
          miss printed over the record nobody could reach. See workPeoplePanel. */}

      <div className="flex flex-wrap items-center gap-2">
        <GhostButton type="button" onClick={onFetch} disabled={!!busy}>
          <IconMetadata />
          <span>{t('common.work.fetch.label')}</span>
        </GhostButton>
        <InfoDot
          title={t('common.work.lookup.info.title')}
          text={t(kind === 'book' ? 'book.fetch.info.body' : 'film.fetch.info.body')}
        />
        {source.node}
        <span className="flex-1" />
        {onDelete && (
          <FieldIconButton
            icon={<IconDelete />}
            ariaLabel={t('common.work.delete.aria', { noun: t(kind === 'book' ? 'unit.book.one' : 'unit.title.one') })}
            onClick={onDelete}
            danger
          />
        )}
      </div>

      <SourceSection kind={kind} item={item} quotes={workQuotes} version={sourceVersion} addAct={sourceAct} />

      {/* A FLEX WRAP, so a spec marked `half` can share its line with the row after
          it. Every row is full width in here unless it asks otherwise, which is
          why this cost nothing to the twelve that did not ask. */}
      <div className="inline-field-rows">
        {rows.map((spec) => {
          const label = labelFor(spec, mediaType)
          const value = resting(spec, item)
          const prov0 = fieldSources[spec.key]
          // THE FOUR THAT KEEP A SHEET, each for its own stated reason (BigField).
          // The row is InlineField's resting row to the pixel; only what the
          // pencil opens is different.
          if (spec.sheet) {
            return (
              <BigField
                key={spec.key}
                half={!!spec.half}
                label={label}
                source={prov0?.source}
                sourceAt={prov0?.at}
                sourceOpen={openOffers(spec, label, prov0)}
                hint={spec.hint}
                limited={grimmoryLimitNote(item, spec.key)}
                display={spec.kind === 'tokens' ? (value || []).join(' · ') : value}
                disabled={!!busy}
                onOpen={() => stack?.push(fieldSheetPanel(stack, {
                  kind, item, spec, label, genreSuggestions, onChanged,
                }))}
              />
            )
          }
          // WHO WROTE THIS FIELD. `field_sources` has been on the wire since 0054 and
          // the client threw it away; this is where it lands. A spec's `key` already
          // IS the store's field name — title, author, published_year, isbn — so no
          // translation table stands between them, and one that drifted would be
          // worse than the absence it replaced.
          const prov = fieldSources[spec.key]
          if (spec.kind === 'id') {
            // A supplier id edits like any other field, but reads as a link to
            // the record it names — the number itself is only worth looking at
            // when you are checking it, and then you want to open it.
            return (
              <InlineField
                key={spec.key}
                half={!!spec.half}
                fieldKey={spec.key}
                source={prov?.source}
                sourceAt={prov?.at}
                sourceOpen={openOffers(spec, label, prov)}
                label={label}
                value={value}
                hint={spec.hint}
                limited={grimmoryLimitNote(item, spec.key)}
                busy={!!busy}
                inputMode="numeric"
                maxLength={12}
                placeholder={t('common.work.id.placeholder')}
                onSave={(d) => onSaveField(spec, d)}
                display={spec.href && value ? (
                  /* THE SOURCE NAME COMES FROM THE SPEC, not from the label. It
                     used to be `label.replace(/ id$/, '')`, which is an English
                     rule about an English label and strips nothing at all once the
                     label is in another language. */
                  <Tooltip label={t('common.work.id.open.tip', { source: t(spec.sourceKey) })}>
                    <a href={spec.href(item)} target="_blank" rel="noopener noreferrer" className="tp-link">
                      {t('common.work.id.display.label', { n: value })}
                    </a>
                  </Tooltip>
                ) : undefined}
              />
            )
          }
          if (spec.kind === 'tokens') {
            return (
              <InlineField
                key={spec.key}
                half={!!spec.half}
                fieldKey={spec.key}
                source={prov?.source}
                sourceAt={prov?.at}
                sourceOpen={openOffers(spec, label, prov)}
                label={label}
                value={value}
                display={value.join(' · ')}
                hint={spec.hint}
                limited={grimmoryLimitNote(item, spec.key)}
                busy={!!busy}
                onSave={(d) => onSaveField(spec, d)}
                input={({ value: v, onChange }) => (
                  <TokenInput value={v} onChange={onChange} suggestions={genreSuggestions} placeholder={t('common.field.genres.placeholder')} ariaLabel={label} transform={titleCaseGenre} />
                )}
              />
            )
          }
          // 0073 — the four-state slider, through the same `input` render prop the
          // token row uses. `TextOrderField` is the one component all three
          // surfaces draw (a book here, a film here, a board on its own form), so
          // the control cannot come to mean different things on two screens.
          if (spec.kind === 'order') {
            return (
              <InlineField
                key={spec.key}
                half={!!spec.half}
                fieldKey={spec.key}
                label={label}
                value={value}
                // THE WORD, here and not in `resting` — see the note there. An
                // unset work shows nothing, so the row wears the panel's own empty
                // styling, which is honest: it has no opinion of its own.
                display={value ? t(TEXT_ORDER_WORD[value]) : ''}
                hint={spec.hint}
                limited={grimmoryLimitNote(item, spec.key)}
                busy={!!busy}
                onSave={(d) => onSaveField(spec, d)}
                input={({ value: v, onChange }) => <TextOrderField value={v} onChange={onChange} />}
              />
            )
          }
          // THE SAME BOX THE QUOTE FIELDS GOT, on the two fields a WORK carries.
          // A language is free text everywhere in this app, and five quote-side
          // fields learned to suggest the reader's own languages while these two
          // went on being a bare line — so the one place a whole book's language is
          // set was the one place the app would not help spell it. "Two things that
          // look the same behave the same": it is the same component, given the
          // row's label as its aria-label because the row already draws the label
          // beside the pencil.
          //
          // AND IT CAPITALISES PER WORD NOW, which the plain row did not: these two
          // specs carry no `nameCase`, so the box asked a phone keyboard for
          // nothing, while the five quote-side language boxes have asked for a
          // capital per word since they were built. "Bengali" and "Old English" are
          // capitalised names; one surface withholding the keyboard's offer is the
          // same control behaving two ways.
          //
          // NO onCommit. InlineField's `enterCommits` is `!multiline && !input`, so
          // supplying an editor turns Enter-commits off at the row — exactly the
          // bargain TokenInput already relies on, and the reason Combo's Enter can
          // pick a suggestion here without the row saving a draft React has not
          // re-rendered yet. The ✓ is what saves.
          if (spec.kind === 'language') {
            return (
              <InlineField
                key={spec.key}
                half={!!spec.half}
                fieldKey={spec.key}
                source={prov?.source}
                sourceAt={prov?.at}
                sourceOpen={openOffers(spec, label, prov)}
                label={label}
                value={value}
                hint={spec.hint}
                limited={grimmoryLimitNote(item, spec.key)}
                busy={!!busy}
                onSave={(d) => onSaveField(spec, d)}
                input={({ value: v, onChange, ref }) => (
                  <LanguageCombo value={v} onChange={onChange} inputRef={ref} ariaLabel={label} />
                )}
              />
            )
          }
          if (spec.kind === 'mediaType') {
            return (
              <InlineField
                key={spec.key}
                half={!!spec.half}
                fieldKey={spec.key}
                source={prov?.source}
                sourceAt={prov?.at}
                sourceOpen={openOffers(spec, label, prov)}
                label={label}
                value={value}
                // THREE MEDIA, NOT TWO. This read `value === 'show' ? 'Show' :
                // 'Film'`, so a game — stored as a movies row since 0040 —
                // reported itself as a Film on its own Details page, and the
                // picker below offered no way to say otherwise. Naming the
                // options once, in a table, is what stops a fourth medium
                // landing in the same hole.
                display={MEDIA_TYPES.find(([k]) => k === value)?.[1] || t('vocab.kind.movie.label')}
                hint={spec.hint}
                limited={grimmoryLimitNote(item, spec.key)}
                busy={!!busy}
                onSave={(d) => onSaveField(spec, d)}
                input={({ value: v, onChange }) => (
                  <div className="flex gap-2">
                    {MEDIA_TYPES.map(([k, l]) => (
                      <button
                        key={k}
                        type="button"
                        className={'tp-filter-chip' + (v === k ? ' active' : '')}
                        aria-pressed={v === k}
                        onClick={() => onChange(k)}
                      >
                        {l}
                      </button>
                    ))}
                  </div>
                )}
              />
            )
          }
          // THE PACK'S PORTRAIT BESIDE A CREDIT. A name with a face is a record;
          // a name alone is a string, which is the difference 0056 exists for.
          // One chip per name the field holds, split on the reader's own
          // separators, because "Pevear, Volokhonsky" is two people and one of
          // them may have a picture.
          const creditIndex = creditSpecs.indexOf(spec)
          const creditNames = creditIndex >= 0 ? splitCredits(String(value || ''), seps) : []
          return (
            <InlineField
              key={spec.key}
                half={!!spec.half}
              fieldKey={spec.key}
              source={prov?.source}
              sourceAt={prov?.at}
              sourceOpen={openOffers(spec, label, prov)}
              label={label}
              value={value}
              hint={spec.hint}
                limited={grimmoryLimitNote(item, spec.key)}
              busy={!!busy}
              nameCase={!!spec.nameCase}
              multiline={spec.kind === 'long'}
              inputMode={spec.kind === 'number' ? 'decimal' : spec.kind === 'count' ? 'numeric' : undefined}
              onSave={(d) => onSaveField(spec, d)}
              // A text field can carry a link too — the IMDb id is a string
              // rather than a number, so it takes this branch rather than the
              // numeric-id one above, and it is still worth being able to open.
              //
              // THE LOCALE'S SENTENCE AND THE SPEC'S OWN NAME. This tooltip was
              // `` `Open on ${label.replace(/ id$/, '')}` `` — an English sentence
              // built by cutting an English word off the end of a TRANSLATED
              // label, so in any other language it printed an English verb over a
              // label it had failed to trim. The numeric branch a hundred lines
              // above already had both the key and the source's own name; this one
              // was written beside it and took neither.
              // ONE `display`, AND IT WAS TWO. The credit portrait was added as a
              // second `display` on this same element, so JSX kept the later one
              // and the faces never drew at all — while the commit that added
              // them said they had, the audit recorded the row as a match, and
              // three `usePeople` fetches ran for nothing. Vitest printed
              // `Duplicate "display" attribute` on every run of the suite and I
              // did not read it. A prop that can be passed twice is a prop that
              // will be, so the branches are one expression now.
              input={spec.kind === 'year' ? ({ value: v, onChange, ref, commit }) => (
                <DateField
                  {...WORK_YEAR}
                  value={v}
                  onChange={onChange}
                  inputRef={ref}
                  ariaLabel={label}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault()
                      commit()
                    }
                  }}
                />
              ) : undefined}
              display={
                spec.kind === 'year' ? formatWorkDate(item[spec.key], item[spec.mdKey], item[spec.circaKey])
                : creditNames.length ? (
                  <span className="cred-line">
                    {creditNames.map((n) => {
                      const src = creditMaps[creditIndex]?.[n]?.image_path
                      return (
                        <span className="cred-one" key={n}>
                          {/* ALWAYS A FACE, silhouette when there is no
                              photograph — the pack's rule, and what keeps a
                              column of credits a run of equal shapes rather than
                              a ragged mix of two designs. */}
                          {/* THE FALLBACK IS `Face`'s AND NOT THIS LINE'S. A path
                              stored and a picture arriving are two questions, and
                              only the second one the reader can see — a portrait
                              whose file has gone drew the browser's torn page
                              here too. `personImgURL` because a performer's
                              portrait is not a work's art. */}
                          <Face src={src} name={n} url={personImgURL} className="cred-face" />
                          <span>{n}</span>
                        </span>
                      )
                    })}
                  </span>
                ) : spec.href && value ? (
                  <Tooltip label={t('common.work.id.open.tip', { source: spec.sourceKey ? t(spec.sourceKey) : label })}>
                    <a href={spec.href(item)} target="_blank" rel="noopener noreferrer" className="tp-link">
                      {String(value)} <IconOpen size={12} />
                    </a>
                  </Tooltip>
                ) : undefined
              }
            />
          )
        })}
      </div>

      {/* ── THE CAST, AS FACES ──
          The pack's `cast(id, members)` strip, between the work's fields and its
          ids exactly as `work-details-popup.dc.html` bills it: `Cast · N`, then a
          face per member. It is the answer to "who is in this" at a glance, which
          the People row above states as a number and the People panel states as a
          list of rows — neither of which is a picture, and a cast is recognised
          before it is read.

          THE READ IS ALSO WHAT MAKES A QUOTED CHARACTER OPENABLE. `item.cast`
          comes from `GET /{kind}/{id}`, which does not adopt; this asks the cast
          endpoint, which does — so opening Details on a work whose cast editor
          has never been visited is now enough to give its quoted characters the
          rows their chips hang off. See `cast_from_quotes.go`. */}
      {/* NOT WHILE THE ANSWER IS STILL COMING. `castRows` is null until the read
          lands, and a head that counts what it has not been told yet says
          "Cast · 0" for a moment on every work that has one — a number that is
          wrong, drawn confidently, and then corrected, which is worse than a
          section that arrives a beat later.

          AND THE HEAD IS DRAWN WITH NOTHING UNDER IT once the answer is in. A
          work with no cast still has to have somewhere to add one — the head IS
          the door — so the section says "Cast · 0" then and the prose under it
          says what to do, rather than the section disappearing and taking the
          only way in with it. */}
      {castRows ? (
        <SectionHead
          // `Cast · none`, not `Cast · 0` — the pack's own head on the work with
          // an empty cast (`work-details-popup.dc.html:1141`). A zero is a
          // measurement and "none" is an answer, and this is the one head whose
          // whole job is to say there is nothing there yet.
          label={castTiles.length
            ? t('cast.strip.heading.label', { n: castTiles.length })
            : t('cast.strip.heading.none.label')}
          action={stack ? () => stack.push(workPeoplePanel(stack, { kind, item, creditSpecs, mediaType, onChanged })) : undefined}
          actionLabel={t('cast.strip.edit.label')}
          actionTitle={t('cast.strip.edit.tip')}
          note={castTiles.length === 0 ? t('cast.empty.prose') : undefined}
        />
      ) : null}
      {castTiles.length > 0 ? <FaceStrip tiles={castTiles} /> : null}

      {/* THE PAIR, OVER THIS WORK. The owner's scope named this screen —
          "for all. people, character, details, all pages those two boxes are" —
          and it had no pair: the counts a work carries were on its CARD in the
          library and nowhere on its own sheet. Same two numbers and same words as
          the three identity sheets, built by the one function in quotePair.jsx.

          THE FIGURES ARE THE ONES THE CARD ALREADY DRAWS, off the list read —
          `annotation_count` on a book, `dialogue_count` on a film — with a
          favourite count added beside each in the same query. A second endpoint
          would have been a second definition of "this work's quotes".

          AND THE DOOR IS THIS WORK'S OWN FACET, by id: `book:` and `movie:` carry
          the id on the wire and the title on the chip, which is what makes two
          editions and the film of the book distinguishable. */}
      <PairRow
        cells={quotePairCells({
          quotes: workQuotes,
          favourites: item.favourite_count || 0,
          ...quotePairDoors({
            onSearch,
            stack,
            scope: kind === 'book' ? 'annotations' : 'dialogues',
            chips: [{ field: kind === 'book' ? 'book' : 'movie', value: String(item.id), label: item.title }],
          }),
          quotesTip: 'identity.count.quotes.tip.work',
          favouritesTip: 'identity.count.favourites.tip.work',
        })}
      />

      {/* ── THE WAYS OUT OF THIS RECORD, IN ONE SECTION ──
          A pill per id the record holds and a pill per link the reader added, and
          one screen behind both the head's pencil and the ＋. The rows this
          replaces were five or six ids in a form whose other rows are the title
          and the description — reading as what the record is
          ABOUT rather than as its footnotes — and, above them, a `Links` row
          whose value was a count. Two headings for one question. */}
      {(idSpecs.length > 0 || String(item.links || '').trim()) && (
        <WorkIds
          item={item}
          specs={idSpecs}
          mediaType={mediaType}
          onOpenLinks={stack ? (focus) => stack.push(workLinksPanel(stack, { kind, item, onChanged, specs: idSpecs, mediaType, focus })) : undefined}
        />
      )}
      </UnsavedFieldsContext.Provider>
    </form>
  )
}

// ---- the ids ---------------------------------------------------------------
//
// WorkIds — the strip at the foot of the panel, and the one screen behind it.
//
// AN ID IS NOT A FACT ABOUT THE WORK. It is how one catalogue files it, which is
// why the pack takes all of them out of the form: a book's ISBN and ASIN, a
// film's TMDB, TheTVDB and IMDb ids, a game's IGDB id. As rows they were a third
// of the panel's height saying nothing a reader came to read; as a strip they are
// the record's footnotes, which is what they are.
//
// ONLY THE ONES WITH A VALUE GET A PILL. The alternative is the roster of
// absences workLinks.jsx argues against at length — six slots with four of them
// reading "not linked" tells the reader which catalogues their book OUGHT to be
// in, and is wrong about it. What is missing is on the Links screen, where every id
// this medium has is offered whether it is filled or not.
//
// A PILL WITHOUT AN ADDRESS KEEPS ITS PILL. An IGDB numeric id names no page the
// app can build — IGDB addresses by slug — so that one draws flat rather than as
// a link, which PillRow does by itself when handed no url.
//
// AND THE IDS SIT WITH THE LINKS, which is the owner's ruling: "IDs can merge
// with links with option for a custom link… for the user, this will be
// equivalent to the people screen links." A person's page has ONE section — a
// strip of pills, each a way out of the record, and a ＋ that adds another — and
// a work had two, headed `LINKS` and `IDS`, sitting one above the other and
// saying the same kind of thing. A provider id IS a link to that provider; the
// only difference is that the app writes the address rather than the reader.
//
// AN ID STAYS AN ID, which is the other half of the ruling. Its pill wears the
// provider's mark and its number in the mono voice, it opens that provider's
// page, and the pencil on the section head still edits it AS AN ID — the columns
// are what re-verify and the metadata fetch read, so nothing about the storage
// joins the merge. Only the reading does.
function WorkIds({ item, specs, mediaType, onOpenLinks }) {
  const pills = specs
    .map((sp) => {
      const raw = item[sp.key]
      const value = raw === 0 || raw === '0' ? '' : String(raw ?? '').trim()
      if (!value) return null
      const url = sp.href ? sp.href(item) : ''
      const name = sp.sourceKey ? t(sp.sourceKey) : labelFor(sp, mediaType)
      return {
        key: sp.key,
        slug: sp.mark || '',
        name: value,
        mono: true,
        url,
        title: url ? t('common.work.id.open.tip', { source: name }) : t('work.ids.no-page.tip', { source: name }),
      }
    })
    .filter(Boolean)
  // THE LINKS THE READER ADDED, after the ids the app knows — the app's own
  // provider order first, then whatever was pasted, which is exactly the order
  // `linkRows` already puts them in on the panel behind the ＋.
  // ONE PILL PER DESTINATION, which is the row's whole claim. An id's pill opens
  // the address the app BUILDS from it — `imdb_id`'s href is `providerURL('imdb',
  // item)` — and a reader who pastes that same address into the links panel gets
  // a stored link with the identical URL. Concatenated, the row then draws the
  // page twice and says a thing twice, which is the standing rule this section
  // was merged to serve.
  //
  // THE ID WINS, because it is the one carrying the record's own number: its pill
  // reads `28677` under the provider's mark where the link's would read the host.
  const taken = new Set(pills.map((x) => x.url).filter(Boolean))
  const linked = linkRows(item.links)
    .filter((r) => !taken.has(r.url))
    .map((r) => ({
      key: 'link:' + r.url,
      slug: r.slug,
      name: r.name,
      url: r.url,
      fallbackIcon: <IconGlobe size={13} />,
      title: r.url,
    }))
  return (
    <>
      {/* THE PENCIL IS ON THE HEAD, not a second control in the row. `Cast · N`
          on this same screen sets the precedent: the row is the content and the
          head carries the verb that changes it. The pencil and the ＋ at the end
          of the row open the same screen: every id this medium has, filled or
          not, the links, and the paste box. */}
      <SectionHead
        label={t('common.field.links.label')}
        action={specs.length && onOpenLinks ? () => onOpenLinks('ids') : undefined}
        actionLabel={t('work.ids.edit.label')}
        actionTitle={t('work.ids.edit.tip')}
      />
      <PillRow
        pills={[...pills, ...linked]}
        onAdd={onOpenLinks ? () => onOpenLinks('link') : undefined}
        addLabel={t('links.paste.label')}
        addIcon={<IconPlus />}
        addTitle={t('links.paste.label')}
      />
    </>
  )
}

// ---- the merge screen ------------------------------------------------------

// MergeScreen is the answer to "it fetched metadata and clobbered my author":
// every field the match would change, yours on the left and theirs on the right,
// with a toggle you own. Stacked rather than columned, because the phone is the
// first target and two 150px columns of prose are unreadable there.
// EXPORTED FOR ITS GUARD, and the guard is why. The rule this screen carries —
// that a control acting on a whole list wears the PLURAL mark and never the ✓ a
// form's Save wears — was held by reading this file as text, and a source scan
// passes on a screen that has stopped drawing the control at all: the control was
// taken off the screen entirely and the guard stayed green. A component nobody
// can render is a component nobody can test.
export function MergeScreen({ kind, rows, candidate, busy, onBack, onApply, onResync }) {
  const [state, setState] = useState(rows)
  useEffect(() => setState(rows), [rows])
  const chosen = useMemo(() => state.filter((r) => r.take).length, [state])
  const setAll = (take) => setState((s) => s.map((r) => ({ ...r, take })))
  const toggle = (key) => setState((s) => s.map((r) => (r.key === key ? { ...r, take: !r.take } : r)))

  const sourceLabel = kind === 'book'
    ? (candidate?.source || '').toUpperCase()
    : `${(candidate?.source || 'tmdb').toUpperCase()} #${candidate?.source === 'tvdb' ? candidate?.source_id : candidate?.tmdb_id || candidate?.source_id}`
  // THE CRUMB SAYS HOW MUCH IS AT STAKE, which the pack writes as "TMDB #12445 ·
  // 5 fields differ". The source alone said where the answer came from and
  // nothing about the size of the decision — and this screen only ever lists the
  // fields that DIFFER, so the count is the length of the list a reader is about
  // to read. One differing field and eleven look identical until you scroll.
  const crumb = [sourceLabel, t('common.work.merge.differ', { n: rows.length, count: rows.length })]
    .filter(Boolean).join(' · ')

  return (
    <div className="space-y-3">
      <div className="flex items-center gap-2">
        <FieldIconButton
          icon={<IconBack />}
          ariaLabel={t('common.work.merge.back.aria')}
          onClick={onBack}
        />
        <MonoLabel>{crumb}</MonoLabel>
        <InfoDot title={t('common.work.merge.info.title')} text={t('common.work.merge.info.body')} />
        <span className="flex-1" />
        {/* THE PLURAL PAIR — see IconCheckAll. Neither of these commits anything:
            they tick and untick the whole list, and the single ✓ and ✕ they used
            to wear are the app's confirm and its way out, drawn everywhere else
            on controls that DO commit. */}
        <FieldIconButton
          icon={<IconCheckAll />}
          ariaLabel={t('common.work.merge.all.aria')}
          onClick={() => setAll(true)}
          tooltip={t('common.work.merge.all.tip')}
        />
        <FieldIconButton
          icon={<IconCloseAll />}
          ariaLabel={t('common.work.merge.none.aria')}
          onClick={() => setAll(false)}
          tooltip={t('common.work.merge.none.tip')}
        />
      </div>

      {state.length === 0 && (
        <p className="microcopy">{t('common.work.merge.empty')}</p>
      )}

      <div className="merge-list">
        {state.map((r) => (
          <Tooltip key={r.key} label={t('common.work.merge.row.tip')}>
            <button
              type="button"
              className={'merge-row' + (r.take ? ' is-taken' : '')}
              aria-pressed={r.take}
              onClick={() => toggle(r.key)}
            >
              <span className="merge-check" aria-hidden="true">{r.take ? <IconCheck /> : null}</span>
              <span className="min-w-0 flex-1">
                <span className="merge-label">{r.label}</span>
                {r.art ? (
                  <span className="merge-art">
                    <span className="merge-art-side">
                      <MonoLabel>{t('common.work.merge.yours.label')}</MonoLabel>
                      {/* A PICTURE OFFERED IS A PICTURE MEASURED — the pack's
                          rule, and this pair is the one place in the app that
                          offered two and measured neither. 342 x 513 against
                          2000 x 3000 is the whole reason to keep yours, and the
                          badge inks itself red under the floor. */}
                      {r.current ? <CoverPreview url={r.current} label="" showRes className="w-16" /> : <Placeholder kind={t('common.badge.none')} className="w-16" />}
                    </span>
                    <span className="merge-art-side">
                      <MonoLabel style={{ color: 'var(--accent-ui)' }}>{t('common.work.merge.theirs.label')}</MonoLabel>
                      <CoverPreview url={r.next} label="" showRes className="w-16" />
                    </span>
                  </span>
                ) : (
                  <>
                    {/* blank(), not a truthiness test: an unset year is 0, and
                        "0" is not what "you have nothing here" looks like. */}
                    <span className="merge-old">
                      {blank(r.current, r.spec?.kind) ? t('common.work.merge.blank.label') : r.currentText || fmtVal(r.current)}
                    </span>
                    <span className="merge-new">{r.nextText || fmtVal(r.next)}</span>
                  </>
                )}
              </span>
            </button>
          </Tooltip>
        ))}
      </div>

      <div className="flex flex-wrap items-center gap-2 pt-1">
        {/* "NOTHING TICKED" RATHER THAN "TAKE 0", which is the pack's own label
            and the difference between a button that is off and a button that is
            broken. Disabled either way — there is nothing to write — but a
            greyed "Take 0 fields" reads as a count that failed to load, where the
            words say what the reader has to do about it. */}
        <StickerButton type="button" disabled={!!busy || chosen === 0} onClick={() => onApply(state)}>
          {busy === 'merge'
            ? t('common.action.apply.busy')
            : chosen === 0
              ? t('common.work.merge.take.none')
              : t('common.work.merge.take', { count: chosen, n: chosen })}
        </StickerButton>
        {onResync && (
          <>
            <GhostButton type="button" disabled={!!busy} onClick={onResync}>
              {t(busy === 'resync' ? 'common.work.resync.busy' : 'common.work.resync.label')}
            </GhostButton>
            <InfoDot title={t('common.work.resync.info.title')} text={t('common.work.resync.info.body')} />
          </>
        )}
      </div>
    </div>
  )
}

// fmtVal renders a stored value for the comparison rows: an array joins, a
// number prints, a blank stays blank. Long descriptions are clamped by CSS
// rather than truncated here, so the full text is still selectable.
function fmtVal(v) {
  if (Array.isArray(v)) return v.join(' · ')
  if (v == null) return ''
  return String(v)
}
