// THE TWO GLOBAL SCREENS — `char-global` and `people-global`, in the pack's own
// order.
//
// WHY THIS IS A FILE AND NOT A BLOCK INSIDE identity.jsx. The pack draws five
// screens from one set of helpers; the panel bodies that preceded it hold the
// data and every mutation, and those are worth keeping exactly as they are. So
// the split is along the seam the pack already cuts: `CharacterBody` and
// `PersonBody` stay the record's brain — load, save, merge, promote, add and
// remove a work — and hand the finished handlers to a screen that only draws.
// A screen with no fetch in it can be rendered from a fixture, which is the whole
// reason its tests are cheap.
//
// WHAT MOVED, AND IT IS THE ORDER. The panel used to lead with a grid of
// appearances and end with the record's own fields; the pack leads with the
// identity — the name, how it files, when it was born — then its links, then the
// works, then the two acts that end it. That is the reading order of the thing
// itself: who this is, where else they are written up, where they turn up, and
// what you may do to the record. The grid became a strip for the same reason the
// pack made it one: eight films of one wizard are a shelf, and a shelf is read
// sideways.
//
// THE DEPARTURES, all of them, named here rather than found later:
//
//   THE LINES LIST HAS NO SECTION IN THE PACK and is kept. "Which quotes are
//   this character's" is the question `speaker_cast_id` exists to answer, and the
//   pack was drawn before that column was read by anything. It sits after the
//   works, because it is a fact about the identity across all of them.
//
//   THE DESCRIPTION FIELD is likewise absent from the pack and kept: it is the
//   fallback every work_cast row with no description of its own uses, so dropping
//   the only place it can be typed would strand the column.
//
//   ALIASES ARE THE NAME ROW'S SECOND LINE, which is the pack's shape and NOT
//   what the panel did — it had a section of its own with an add box and a split
//   control per spelling. The split verb has nowhere to live in a row of names,
//   so it stays in that section, now under the name row rather than beside merge.
import { useMemo } from 'react'

import { coverImgURL } from './api.js'
import {
  AppearanceStrip,
  NamesRow,
  PairRow,
  PillRow,
  PortraitBlock,
  ScreenBody,
  ScreenHead,
  ScreenRow,
  SectionHead,
} from './characterRows.jsx'
import { t } from './i18n.js'
import { formatPartialDate, IconGlobe, IconDelete, IconMerge, IconPlus, NavIcon } from './ui.jsx'
import { GLYPH_NAME } from './identityLocal.jsx'
import { mediumOf } from './identityScope.js'
import { quotePairCells } from './quotePair.jsx'
import { creditKind, namedLinks } from './people.jsx'

// THE GLOBE IS THE ART A GLOBAL SCOPE HAS, and its absence is the information:
// every local scope wears the work's own cover in that slot, so a screen with no
// cover is a screen that belongs to no one work.
//
// THE APP'S OWN GLOBE, not the emoji this was. An emoji is the platform's
// drawing, not the app's — it changes with the reader's font, sits on a different
// baseline from every other glyph on the screen, and is the one picture the UI
// glossary cannot document. IconGlobe is in ui.jsx and is what the rest of the
// app already uses for "everywhere".
const GLOBE = <IconGlobe />

// mediumCrumb — "1 book · 1 film · 1 game", which is the pack's own crumb and a
// better answer than "3 works": a character in three books and a character in a
// book, a film and a game are different facts about the same number.
function mediumCrumb(works) {
  const n = { book: 0, film: 0, show: 0, game: 0 }
  // A WORK ONCE, however many of its cast rows name this character.
  for (const [w] of byWork(works)) {
    if (w.kind === 'book') n.book++
    else {
      const mt = String(w.media_type || '').toLowerCase()
      n[mt === 'game' ? 'game' : mt === 'show' ? 'show' : 'film']++
    }
  }
  return ['book', 'film', 'show', 'game']
    .filter((k) => n[k] > 0)
    .map((k) => t(`identity.crumb.${k}`, { n: n[k], count: n[k] }))
    .join(' · ')
}

// linkPills — the record's stored links as the pack's pills, each wearing its
// site's own mark. A link to a site the app knows keeps that mark; anything else
// keeps its hostname, which is the only honest name for it.
// Each link also says who added it, the pack's §1.3: "auto" (the app found it)
// or "you" (the reader pasted it), from the person's `link_sources`. A link with
// no record says nothing.
function linkPills(text, sources = {}) {
  // THE NAME IS `namedLinks`' TO DECIDE — one function for every screen that
  // draws a link, per the directive in its own note. It answers the reader's name
  // where they gave one, the provider's where the app knows the site, and the
  // host otherwise, which is what pills want and is its default. All this screen
  // adds is the mark a foreign site is drawn with.
  return namedLinks(text).map((r) => {
    const src = sources?.[r.url]
    const out = r.slug ? r : { ...r, fallbackIcon: GLOBE }
    return src ? { ...out, provenance: src === 'manual' ? 'you' : 'auto', supplier: src } : out
  })
}

const mediaBadge = (a) => {
  const mt = String(a.media_type || '').toLowerCase()
  return mt === 'game' ? 'game' : mt === 'show' ? 'show' : 'film'
}

// byWork — ONE ENTRY PER WORK, holding every row that names it, in the order
// given. A strip is a list of works, and the rows behind it are not: two roles in
// one film are two cast rows, an author who also translated a book holds two
// credits, and each was drawn as its own cover and counted as its own work.
export function byWork(rows) {
  const at = new Map()
  for (const r of rows || []) {
    const key = `${r.kind}-${r.work_id}`
    const list = at.get(key)
    if (list) list.push(r)
    else at.set(key, [r])
  }
  return [...at.values()]
}

const distinct = (list) => [...new Set(list.filter(Boolean))]

// workTiles — one tile per work, in the order the API sent them, which is the
// release order. The badge is the medium; the face is this work's picture of
// the character, falling back to the record's.
// A NULL OPENER HAS TO REACH THE TILE, and for a while it did not. Both builders
// wrapped the handler unconditionally — `onOpen: () => onOpen(a)` — so a strip
// given no door still handed every tile a function, and `AppearanceStrip`'s rule
// two files over ("A TILE WITH NOWHERE TO GO SAYS SO", by `aria-disabled` on a
// falsy `onOpen`) could never fire. The tile drew as live and the press threw
// `onOpen is not a function`, which is the one outcome worse than a dead control:
// it looks like the app broke rather than like the screen has nothing to offer.
function workTiles(works, recordImage, onOpen) {
  return byWork(works).map((rows) => {
    const a = rows[0]
    const billed = distinct(rows.map((r) => r.character))
    const actors = distinct(rows.map((r) => r.actor))
    return {
      key: `${a.kind}-${a.work_id}`,
      kind: a.kind,
      cover: a.cover || '',
      // THE APP'S OWN DRAWING, NOT THE WORD. `identity.crumb.badge.*` is a word —
      // "film", "book" — and `.cs-tile-badge` is a 26px circle, so the word
      // overflowed it and sat as loose text across the poster with no chip behind
      // it. The medium is a glyph everywhere else in this app; the word stays as
      // the button's title, where it is read rather than looked at.
      badge: <NavIcon name={GLYPH_NAME[mediumOf(a)] || 'movies'} />,
      badgeWord: t(`identity.crumb.badge.${a.kind === 'book' ? 'book' : mediaBadge(a)}`),
      title: a.work_title,
      // THIS WORK'S BILLING, which is the fact the tile adds to the title: a novel's
      // "the professor" and a film's "Woland" are one record and two tiles.
      meta: billed.join(' · '),
      face: rows.find((r) => r.image)?.image || recordImage || '',
      faceName: a.character || '',
      // WHO PLAYED THEM, ON THE FACE'S OWN TITLE. The pack's strip tile does not
      // name the performer — that is the local screen's CreditRow, with its own
      // door — but the panel this replaces DID reach the performer from every
      // appearance, and a fact that used to be on screen should not vanish while
      // the screen that will carry it is unbuilt. The door moved (tile → that
      // work's screen → the credit); the fact stayed.
      faceTitle: actors.length
        ? t('identity.tile.face.played', { name: a.character || '', actor: actors.join(', ') })
        : a.character || '',
      artTitle: a.work_title,
      // WHEN THE WORK CAME OUT, which is what `AppearanceStrip` places the tile by.
      // 0 where the library has no year, and the strip reads that as "not known".
      year: Number(a.year) || 0,
      onOpen: onOpen ? () => onOpen(a, rows) : null,
    }
  })
}

// castOf — the people who have played this character, one row each, from the
// appearances the screen already has.
//
// ONE ROW PER PERFORMER AND NOT PER APPEARANCE, which is the whole point of
// putting the list on the GLOBAL screen: a performer who played the part in three
// films is one fact about the character, and three rows saying their name would
// be the duplication this screen keeps being reported for. Their works become the
// row's subtitle instead.
//
// FOLDED ON THE RECORD FIRST, THE NAME SECOND. `actor_id` is the identity where
// there is one; a credit that names somebody the library has no record for still
// has to collapse with its own repeats, and the name is all there is to fold on.
// Case and surrounding space only — a deeper folding is `store.CastKey`'s job and
// it is not the client's to guess at.
function castOf(works) {
  const by = new Map()
  for (const a of works || []) {
    const name = String(a.actor || '').trim()
    if (!name) continue
    const key = a.actor_id ? `id:${a.actor_id}` : `n:${name.toLowerCase()}`
    const row = by.get(key) || { key, id: a.actor_id || 0, name, image: '', imageYear: 0, works: [] }
    // THE EARLIEST PICTURE OF THEM IN THE PART, and this used to say so while
    // taking the first row it was handed instead. The note claimed "the rows
    // arrive in release order"; they do not and never did — `castWhere` orders by
    // TITLE, which is the same query P3 found sorting a works strip
    // alphabetically under a line promising otherwise. So the face was whichever
    // work came first in the alphabet, and correcting a year moved it no more
    // than it moved the strip.
    //
    // ASKED OF THE YEAR RATHER THAN OF THE ORDER, because an order this function
    // does not control is not something it can rely on: the caller could sort,
    // the query could change, and either way this would go on being quietly wrong.
    // An undated appearance loses to a dated one and wins against nothing.
    const year = Number(a.year) > 0 ? Number(a.year) : Infinity
    if (a.actor_image && (!row.image || year < row.imageYear)) {
      row.image = a.actor_image
      row.imageYear = year
    }
    if (a.work_title && !row.works.includes(a.work_title)) row.works.push(a.work_title)
    by.set(key, row)
  }
  return [...by.values()]
}

// creditTiles — a PERSON'S works, which arrive in a different shape from a
// character's and have to. A character is in a work through `work_cast`, so its
// row already names the character and carries this work's picture of them; a
// person is on one through `work_person`, which names a ROLE (author, director,
// performer) and has no picture of its own — the portrait on the tile is the
// person's, because there is only ever one of them.
function creditTiles(credits, onOpen) {
  return byWork(credits).map((rows) => {
    const c = rows[0]
    return {
      key: `${c.kind}-${c.work_id}`,
      kind: c.kind,
      cover: c.cover || '',
      badge: <NavIcon name={GLYPH_NAME[mediumOf(c)] || 'movies'} />,
      badgeWord: t(`identity.crumb.badge.${c.kind === 'book' ? 'book' : mediaBadge(c)}`),
      title: c.title,
      // WHAT THEY DID ON IT, AND THE SPELLING IT PRINTS — both, because the tile's
      // title is the work and neither of these is in it. The pack's own tiles read
      // "as Harry (performer)" and "author of Jungle", so the billing keeps its
      // "as" rather than sitting bare under a title, where a name alone reads as
      // an author credit.
      // THE KIND AND NOT THE ROLE, because a game's studio is filed under
      // `director` — see creditKind.
      meta: [
        ...distinct(rows.map((r) => t(`unit.role.${creditKind(r)}`, { count: 1 }))),
        ...distinct(rows.map((r) => r.credit_as && t('identity.credit.as.on', { as: r.credit_as }))),
      ].join(' · '),
      // NO CHIP ON A WORK THEY MADE, which is `AppearanceStrip`'s own rule and was
      // being broken by the one caller that most obviously should not: "On a work
      // somebody WROTE they are the maker, not somebody inside it, and a silhouette
      // there would claim a character nobody has named."
      //
      // This passed `portrait` — the person's own face — so every book an author
      // wrote wore a disc in its corner holding a picture of the author. Worse than
      // wrong: `portrait` is a PERSON's path and the chip renders it through
      // `coverImgURL`, which builds a work's address, so the disc held a broken
      // image on nine covers at once. An author has no per-work face to draw and
      // the pack gives their tiles none.
      face: false,
      artTitle: c.title,
      // The other half of the strip's release order — see workTiles.
      year: Number(c.year) || 0,
      onOpen: onOpen ? () => onOpen(c) : null,
    }
  })
}

// personTiles — what a person played and what they made, one tile a work. A work
// they did both on keeps the cover once and says both under it.
function personTiles(roles, credits, portrait, onOpenRole, onOpenWork) {
  return byWork([...(roles || []), ...(credits || [])]).map((rows) => {
    const cast = rows.filter((r) => r.cast_id)
    const made = rows.filter((r) => !r.cast_id)
    if (!cast.length) return creditTiles(made, onOpenWork)[0]
    const tile = workTiles(cast, portrait, onOpenRole)[0]
    // TWO CHARACTERS, NO FACE: one disc would pick between them.
    if (distinct(cast.map((r) => r.character)).length > 1) tile.face = false
    if (made.length) tile.meta = [tile.meta, creditTiles(made)[0].meta].filter(Boolean).join(' · ')
    return tile
  })
}

// ---- the character, out of any one work -------------------------------------

export function CharacterGlobal({
  record, works, portraitActions, portraitEditor = null, onNames, onSort, onBorn, onLinkAdd,
  // THE FACTS THE FORM UNDER THIS SCREEN USED TO CARRY — see PersonGlobal, which
  // had exactly this and was fixed one commit ahead of it. Every fact on screen
  // twice, and the row "edited" by scrolling you down to its twin.
  onDescription = null, onNote = null,
  onOpenWork, onAddWork, onMerge, onRemoveAll, onOpenPerformer = null, children,
  // THE TWO DOORS UNDER THE PAIR. Absent on a sheet mounted without a search —
  // `PairRow` then draws the figures with `aria-disabled`, which is its own
  // honest degradation and not a dead control.
  onQuoteSearch = undefined, onFavouriteSearch = undefined,
}) {
  const tiles = useMemo(
    () => workTiles(works, record.image_path, onOpenWork),
    [works, record.image_path, onOpenWork],
  )
  const performers = useMemo(() => castOf(works), [works])
  const pills = useMemo(() => linkPills(record.links, record.link_sources), [record.links, record.link_sources])
  return (
    <ScreenBody>
      <ScreenHead
        title={record.name}
        crumb={mediumCrumb(works)}
        glyph={GLOBE}
        scopeTitle={t('identity.scope.library.character')}
      />
      <PortraitBlock
        src={record.image_path ? coverImgURL(record.image_path) : ''}
        name={record.name}
        // `soft` is NOT passed: PortraitBlock measures the file and decides.
        // Hardcoding it here made every portrait in the app claim to be too
        // small for a share card, whatever its size.
        actions={portraitActions}
        editor={portraitEditor}
      />


      <SectionHead label={t('identity.section.identity.label')} note={t('identity.section.identity.note')} />
      <NamesRow
        label={t('identity.row.name.label')}
        lines={[record.name, ...(record.aliases || [])]}
        empty={t('identity.row.canonical.alone')}
        onOpen={onNames}
      />
      <ScreenRow
        label={t('identity.row.sort.label')}
        meta={record.sort_name || t('identity.row.sort.none')}
        sub={t('identity.row.sort.sub.character')}
        onClick={onSort}
        edit
      />
      {/* THE RAW VALUE IS THE FALLBACK, and it is not belt-and-braces. This
          screen's single-field picker had no date validation before today, so the
          column may legally hold free text somebody typed into it — and a
          formatter that returns '' for what it cannot read would print "not
          recorded" over a birth date that is sitting right there. */}
      <ScreenRow
        label={t('identity.field.born')}
        meta={formatPartialDate(record.born) || record.born || t('identity.row.born.none')}
        // IN-WORLD, and the distinction matters on this table alone: a person's
        // birth is a fact about the world and a character's is a fact a work
        // states. Sherlock Holmes has a birth year because a story says so.
        sub={t('identity.row.born.sub.character')}
        onClick={onBorn}
        edit
      />

      {/* WHAT THE WORKS SAY ABOUT THEM, and the reader's own note. Two different
          people's writing, so two rows rather than one box called "about". */}
      {onDescription ? (
        <ScreenRow
          label={t('identity.field.description')}
          meta={record.description ? '' : t('identity.row.born.none')}
          sub={record.description || ''}
          onClick={onDescription}
          edit
        />
      ) : null}
      {onNote ? (
        <ScreenRow
          label={t('identity.field.note')}
          meta={record.note ? '' : t('identity.row.born.none')}
          sub={record.note || ''}
          onClick={onNote}
          edit
        />
      ) : null}

      {/* NO NOTE. "Where this character is written up outside the app" over a row
          of IMDb, TMDB and Wikipedia pills says what the pills say. */}
      {/* THE PAIR, AND THE SCOPE IS THE WHOLE LIBRARY HERE. Same two numbers as
          every other sheet, counted over everything this record has said rather
          than over one work — see quotePair.jsx, which is the one place they are
          built. The owner's scope for the swap named this screen and it had no
          pair at all: "for all. people, character, details, all pages those two
          boxes are." */}
      <PairRow
        cells={quotePairCells({
          quotes: record.quotes || 0,
          favourites: record.favourites || 0,
          onQuotes: onQuoteSearch,
          onFavourites: onFavouriteSearch,
          quotesTip: 'identity.count.quotes.tip.character',
          favouritesTip: 'identity.count.favourites.tip.character',
        })}
      />

      <SectionHead label={t('identity.section.links.label')} />
      <PillRow
        pills={pills}
        onAdd={onLinkAdd}
        addLabel={t('identity.row.link.add.label')}
        addIcon={<IconPlus size={13} />}
        addTitle={t('identity.row.link.add.tip')}
      />

      <SectionHead label={t('identity.character.appearances.title', { n: tiles.length, count: tiles.length })} />
      <AppearanceStrip
        tiles={tiles}
        hint={tiles.length > 1 ? t('identity.strip.order.hint') : ''}
        onAdd={onAddWork}
        addTitle={t('identity.works.add.character.tip')}
      />

      {/* WHO HAS PLAYED THEM, AND IN WHAT — the owner's own addition to the pack:
          "a list of actors assigned to the character in various different works".
          It is the question a character record can answer and no single work can,
          which is what earns it a place on the global screen where a list of
          quotes did not: one row per performer, however many works they did it
          in, so a character played by three people over four films reads as three
          people rather than as four rows.

          DRAWN ONLY WHERE THERE IS A CAST. A novel's characters are not
          performed, and a heading over nothing is a section that looks broken. */}
      {performers.length ? (
        <>
          <SectionHead label={t('identity.section.performers.title', { n: performers.length, count: performers.length })} />
          {performers.map((p) => (
            <ScreenRow
              key={p.key}
              label={p.name}
              face={p.image}
              faceName={p.name}
              sub={p.works.join(' · ')}
              // A performer the library has no record for still belongs on this
              // list — they played the part — but the row says it cannot open one.
              title={p.id || !onOpenPerformer ? undefined : t('identity.performers.unlinked.tip')}
              onClick={p.id && onOpenPerformer ? () => onOpenPerformer(p) : undefined}
            />
          ))}
        </>
      ) : null}

      {/* The two sections the pack does not draw — see this file's header for why
          each is kept. They sit between the works and the acts that end the
          screen, because both are facts about the identity across every work. */}
      {children}

      <SectionHead label={t('identity.section.itself.label.character')} />
      <ScreenRow
        label={t('identity.row.merge.label.character')}
        sub={t('identity.row.merge.sub.character')}
        icon={<IconMerge size={16} />}
        onClick={onMerge}
      />
      {/* DRAWN ONLY WHERE IT ACTS. The pack's "Remove from all works" opens a
          multi-step picker that unlinks one work at a time, and that picker is not
          built — so the row is absent rather than present and inert, which is the
          same rule the works strip's add tile follows. */}
      {onRemoveAll ? (
        <ScreenRow
          label={t('identity.row.remove-all.label')}
          sub={t('identity.row.remove-all.sub')}
          icon={<IconDelete size={16} />}
          danger
          onClick={onRemoveAll}
        />
      ) : null}
    </ScreenBody>
  )
}

// ---- one person, shared by every work ---------------------------------------

export function PersonGlobal({
  record, credits, roles, kinds, noun = 'person', portrait, portraitActions, portraitEditor = null, onNames, onSort, onBorn,
  // A person's signature slot, drawn under the portrait: a node, because the screen
  // that owns the record owns its reload and its error line. Null for a company.
  signature = null,
  // WHICH PERSON THIS IS, where that can be asked again: "Not this person?", or
  // the question still waiting. A node, for the signature's reason.
  which = null,
  // THE FACTS THE FORM UNDER THIS SCREEN USED TO CARRY. They were on screen
  // twice — once as a row, once as a field in a form below it — and the row
  // "edited" by scrolling you down to its twin. Each is a row with its own sheet
  // now, which is the shape the local sheet has used since 3.1.
  onDied = null, onBio = null, onNote = null,
  onLinkAdd, onOpenWork, onOpenRole, onAddWork, onMerge, onDelete, children,
  // THE TWO DOORS UNDER THE PAIR — see CharacterGlobal, which takes the same two
  // for the same reason.
  onQuoteSearch = undefined, onFavouriteSearch = undefined,
}) {
  // A studio and a publisher are founded and closed, not born and dead.
  const org = noun !== 'person'

  // TWO SOURCES, ONE STRIP, and the pack's own tiles say so: "as Harry
  // (performer) · as Miles (performer) · author of Jungle" is a union of what
  // this person PLAYED and what they MADE. They come off two tables — work_cast
  // through actor_id, work_person through role — and a strip drawn from either
  // alone is a person's filmography with their books missing, or the reverse.
  //
  // WHAT THEY PLAYED LEADS, because a performed role is the more specific fact:
  // it names a character, and pressing it opens that character — which is the
  // owner's ruling ("an actor's page lists every character they have played")
  // read in the direction a reader travels.
  const tiles = useMemo(
    // THE STORED PATH, NOT `portrait`: that is already an address, and the tile's Face
    // builds one from what it is given.
    () => personTiles(roles, credits, record.image_path || '', onOpenRole, onOpenWork),
    [roles, credits, record.image_path, onOpenRole, onOpenWork],
  )
  const pills = useMemo(() => linkPills(record.links, record.link_sources), [record.links, record.link_sources])
  // "performer · author · 3 works", which is the pack's crumb: what this person
  // DOES comes before how much of it there is.
  const n = tiles.length
  const crumb = [...(kinds || []), t('identity.crumb.works', { n, count: n })]
    .filter(Boolean).join(' · ')
  return (
    <ScreenBody>
      <ScreenHead title={record.name} crumb={crumb} glyph={GLOBE} scopeTitle={t('identity.scope.library.body')} />
      <PortraitBlock
        src={portrait}
        source={record.image_source || ''}
        name={record.name}
        // `soft` is NOT passed: PortraitBlock measures the file and decides.
        // Hardcoding it here made every portrait in the app claim to be too
        // small for a share card, whatever its size.
        actions={portraitActions}
        editor={portraitEditor}
      />
      {signature}
      {which}

      {/* THE NOTE IS A DEPARTURE, and the pack is the thing being departed from:
          `char-global` carries "Edits here reach every work." over exactly these
          rows and `people-global` carries nothing over the same three. The two
          screens write to the same kind of record with the same blast radius, so
          the omission is an inconsistency in the pack rather than a decision —
          and this sentence is the only thing standing between a reader and
          renaming an author across thirty-one books. Same string, because it is
          the same fact. */}
      {/* THE HEADING NAMES WHAT THE RECORD IS. A studio and a publisher are
          `people` rows and share every one of these controls, but they are not
          people, and "The person" over Electronic Arts is the same small lie
          the legacy form was fixed for: it is not born and it does not die, it
          is founded and it closes. One predicate decides it — see
          isOrganisation in people.jsx — so the popup's id spaces and this
          screen's nouns cannot come to different conclusions. */}
      <SectionHead
        label={t(`identity.section.${noun}.label`)}
        note={t('identity.section.identity.note')}
      />
      <NamesRow
        label={t('identity.row.name.label')}
        lines={[record.name, ...(record.aliases || [])]}
        empty={t('identity.row.canonical.alone')}
        onOpen={onNames}
      />
      <ScreenRow
        label={t('identity.row.sort.label')}
        meta={record.sort_name || t('identity.row.sort.none')}
        sub={t(`identity.row.sort.sub.${noun}`)}
        onClick={onSort}
        edit
      />
      {/* NO IN-WORLD CAVEAT HERE, which is the one row differing from the
          character's by more than a word: a person's birth is a fact about the
          world, so it needs no sentence saying whose claim it is.
          A COMPANY IS FOUNDED, and the word comes from people.form.founded.label
          rather than a second spelling of its own: the legacy form already draws
          this field for a studio and a thing has one name wherever it is drawn. */}
      <ScreenRow
        label={org ? t('people.form.founded.label') : t('identity.field.born')}
        meta={formatPartialDate(record.born) || record.born || t('identity.row.born.none')}
        onClick={onBorn}
        edit
      />
      {onDied ? (
        <ScreenRow
          label={org ? t('people.form.closed.label') : t('identity.field.died')}
          meta={formatPartialDate(record.died) || record.died || t('identity.row.born.none')}
          onClick={onDied}
          edit
        />
      ) : null}
      {/* THE BIO IS THE PERSON'S, THE NOTE IS THE READER'S — two different
          people's writing, so two rows rather than one box called "about". */}
      {onBio ? (
        <ScreenRow
          label={t('common.field.bio.label')}
          meta={record.bio ? '' : t('identity.row.born.none')}
          sub={record.bio || ''}
          onClick={onBio}
          edit
        />
      ) : null}
      {onNote ? (
        <ScreenRow
          label={t('identity.field.note')}
          meta={record.note ? '' : t('identity.row.born.none')}
          sub={record.note || ''}
          onClick={onNote}
          edit
        />
      ) : null}

      {/* See CharacterGlobal: the pills are the sentence. */}
      {/* THE PAIR, OVER EVERYTHING THIS PERSON HAS SAID. Same two numbers and the
          same words as the other three sheets — quotePair.jsx is the one place
          they are built, which is what the owner's "for all" asks for. This
          screen is the one they photographed with nothing here.

          A PERSON'S LINES ARE LINKED THROUGH THEM, not through a character: the
          server counts `dialogues.actor_id` and `utterances.speaker_id`, which is
          the same linkage the list of lines further down this screen is built
          from, so the number and the list cannot disagree. */}
      <PairRow
        cells={quotePairCells({
          quotes: record.quotes || 0,
          favourites: record.favourites || 0,
          onQuotes: onQuoteSearch,
          onFavourites: onFavouriteSearch,
          quotesTip: 'identity.count.quotes.tip.person',
          favouritesTip: 'identity.count.favourites.tip.person',
        })}
      />

      <SectionHead label={t('identity.section.links.label')} />
      <PillRow
        pills={pills}
        onAdd={onLinkAdd}
        addLabel={t('identity.row.link.add.label')}
        addIcon={<IconPlus size={13} />}
        addTitle={t('identity.row.link.add.tip')}
      />

      {/* NOTHING TO SHOW AND NOTHING TO ADD IS NO BLOCK: a strip with neither is
          an empty well under a heading that says zero. */}
      {tiles.length || onAddWork ? (
        <>
          <SectionHead label={t('identity.section.works.label', { n, count: n })} />
          <AppearanceStrip
            tiles={tiles}
            hint={tiles.length > 1 ? t('identity.strip.order.hint') : ''}
            onAdd={onAddWork}
            addTitle={t(`identity.works.add.${noun}.tip`)}
          />
        </>
      ) : null}

      {children}

      {/* EVERY NOUN ON THIS SCREEN FOLLOWS THE ONE PREDICATE. Half a translation
          is worse than none: a page headed "The company" whose closing rows offer
          to merge "another person" and delete "this person" reads as two screens
          spliced together, and the reader cannot tell which of the two words is
          the one the app means. */}
      <SectionHead label={t(`identity.section.itself.label.${noun}`)} />
      <ScreenRow
        label={t(`identity.row.merge.label.${noun}`)}
        sub={t(`identity.row.merge.sub.${noun}`)}
        icon={<IconMerge size={16} />}
        onClick={onMerge}
      />
      {/* Same rule as the character screen's removal row. */}
      {onDelete ? (
        <ScreenRow
          label={t(`identity.row.delete.label.${noun}`)}
          sub={t(`identity.row.delete.sub.${noun}`)}
          icon={<IconDelete size={16} />}
          danger
          onClick={onDelete}
        />
      ) : null}
    </ScreenBody>
  )
}
