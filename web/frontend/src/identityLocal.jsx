// THE PACK'S LOCAL SHEETS — one character, seen from inside one work.
//
// `Character_Popup.dc.html` draws four of these beside `char-global`: char-book,
// char-film, char-game, and a person's own global sheet. They are not four
// designs. Every difference between them is an answer identityScope.js already
// gives — whether there is a performer to pair with the part, whether a dub can
// be credited — so this file is one
// component that reads those answers, and a new medium stays a row in that table
// rather than a screen in this directory.
//
// WHY A LOCAL SHEET IS THIN, and this is the part the older presentation had
// backwards. It held three stacked scopes: this work, the library, the record —
// so a reader standing on one book was offered the alias list, the merge control
// and the whole appearance strip, none of which is a fact about the book they are
// in. The pack puts all of that on the GLOBAL sheet and leaves one door here:
// "Open the global record". Nothing is lost by the move, because the door goes
// to the screen that owns them.
//
// WHAT BELONGS HERE IS WHAT IS TRUE OF THIS WORK ONLY: what the work calls them,
// the part they play in it, where they first appear, how old they are in it, the
// reader's private note on this casting, the counts, and the two ways out —
// through the global record, or out of this work altogether.
import { coverImgURL } from './api.js'
import {
  CreditRow,
  FactsRow,
  PairRow,
  PortraitBlock,
  ScreenBody,
  ScreenHead,
  ScreenRow,
  SectionHead,
  SegHead,
} from './characterRows.jsx'
import { quotePairCells } from './quotePair.jsx'
import { t } from './i18n.js'
import { NavIcon, IconDetails, IconEdit, IconHeart, IconPlus, IconQuote, Tally, IconNavLibrary } from './ui.jsx'
import { leadingRole } from './identityScope.js'

// THE APP'S OWN ART, NOT AN EMOJI. The first version of this line invented four
// — 📖 ▶ 📺 🎮 — which is the mistake `characterRows.jsx` already argues against
// for the strip: a hand-picked lookalike beside the app's real glyph is two
// pictures of one thing, and the glossary documents only one of them. NavIcon is
// the app's, so the sheet's head and the tab strip cannot disagree.
//
// ONE NAME PER MEDIUM, and a show and a game have their own. Collapsing both
// onto the Catalogue's glyph was the first attempt and it was wrong for the
// reason that shelf exists: the Catalogue holds films, shows and games together,
// so its picture is the SHELF's, and a sheet opened on a show has to say which of
// the three it is standing in.
//
// THEY ARE THE APP'S EXISTING GLYPHS, and this comment used to claim two new ones
// were drawn for them. IconNavShow and IconNavGame do not exist: the first attempt
// added them from the icon source, the suite failed them as exact duplicates of
// IconWatching and IconPlaying, and reusing those two is also the better reading —
// a show is what you watch and a game is what you play. NavIcon maps 'show' and
// 'game' onto them.
// THE MEDIUM'S OWN GLYPH, shared with the global sheet's work chooser so a film
// wears one drawing wherever it is named.
export const GLYPH_NAME = { book: 'library', film: 'movies', show: 'show', game: 'game' }

// The three facts under the name, and the reason FactsRow takes a list rather
// than three props: a game has TWO of them. Nobody has an age in a game whose
// character is the reader — "age here" is a fact about a performance, and a
// playable character has no single one — so the pack draws that row with two
// cells and no gap where a third would be. An empty cell would read as a field
// waiting to be filled.
function factCells(scope, here, onPart, onFirst, onAge) {
  const cells = [
    { label: t('identity.facts.part'), value: here.part || t('identity.facts.none'), onClick: onPart },
    { label: t('identity.facts.first'), value: here.first_appears || t('identity.facts.none'), onClick: onFirst },
  ]
  if (scope.medium !== 'game') {
    cells.push({ label: t('identity.facts.age'), value: here.age_here || t('identity.facts.none'), onClick: onAge })
  }
  return cells
}

// THE PERFORMERS AND THE DUBS ARE THE SAME LIST, split by one field.
//
// A character billed twice in one work is TWO CAST ROWS — 0063 re-cut
// idx_work_cast_pair to allow it, and the pack draws exactly that: Daniel
// Radcliffe at 17, and a second row for the Godric's Hollow flashback with
// nobody named yet. So the rows for a work are the credits for it, and no new
// shape is needed to list them.
//
// credit_lang IS THE SPLIT. A credit carrying a language is a dub and belongs
// under the pack's "Dubbed by"; one with none is the original cast. That is why
// there is no `is_dub` column and no second table: the language was always the
// fact, and a dub with no language recorded is not a dub anybody can name.
function creditsFor(works, here) {
  const rows = (works || []).filter((a) => a.kind === here.kind && a.work_id === here.work_id)
  return {
    cast: rows.filter((a) => !String(a.credit_lang || '').trim()),
    dubs: rows.filter((a) => String(a.credit_lang || '').trim()),
  }
}

// A CREDIT WITH NOBODY IN IT IS A REAL STATE, drawn faint rather than hidden —
// the pack's "Not named yet". A film credits a de-aged shot, a stunt double or a
// second voice that the reader has not put a name to, and hiding the row would
// lose the note beside it, which is the only record that the casting exists.
function creditRows(rows, { onPick, onOpen, onNote, onRemove, noteTip, removeTip, pickTip, openTip, unnamedTip }) {
  return rows.map((a) => (
    <CreditRow
      key={a.cast_id}
      name={a.actor || t('identity.credit.unnamed')}
      empty={!a.actor}
      // BOTH, JOINED — the pack's own line is `[o.lang, o.note].filter(Boolean)
      // .join(' · ')`, and it shows the language FIRST because "Hindi" is the
      // thing that tells two dubs apart and the note is the gloss on it. Written
      // as `note || lang` this printed whichever it found first, so a dub with a
      // note on it silently stopped saying which language it was in — on the one
      // row where the language is the whole point.
      note={[a.credit_lang, a.credit_note].filter(Boolean).join(' · ')}
      face={a.actor_image || ''}
      // THE FACE REASSIGNS AND THE NAME OPENS, which is the pack's split
      // (`mode:'person'` at line 522 against `onOpen` at 529) and was collapsed
      // here into one handler. `en.txt` promises "Change who this is" on the
      // face; it went to the performer's record instead, so the app shipped a
      // tooltip that lied about what its control does. `CreditRow`'s own header
      // documents the split its only caller was flattening.
      onPick={() => onPick(a)}
      // A CREDIT WITH NOBODY IN IT HAS NOWHERE TO OPEN, and says so rather than
      // going quiet: without a record there is no page, and a press that does
      // nothing without explaining is the defect class `make controls` exists to
      // find. The pack's own words for the state are "Nobody named on this
      // credit yet". Reassigning is still live — that is how it stops being
      // nobody.
      onOpen={a.actor_id ? () => onOpen(a) : null}
      openTitle={a.actor_id ? openTip : unnamedTip}
      pickTitle={pickTip}
      noteTitle={noteTip}
      removeTitle={removeTip}
      onNote={() => onNote(a)}
      onRemove={() => onRemove(a)}
    />
  ))
}

// CharacterLocal — the sheet itself.
//
// EVERY HANDLER IS THE CALLER'S, as on the global sheets: this screen fetches
// nothing and saves nothing, which is what lets it be rendered from a fixture in
// a test. `here` is the work_cast row (store.CastOf), and it is the row rather
// than the record on purpose — the part, the locator, the age and the note are
// all facts about THIS casting, and 0063 gave each of them a column there.
export function CharacterLocal({
  record, work, here, scope, portraitActions, portraitEditor = null,
  // WHOSE PICTURE IS ON SCREEN, and it is the caller's answer rather than
  // `here.image` because `here.image` is only the first of three rungs. This sheet
  // used to read that column directly, so a character whose IDENTITY carries a
  // portrait — the commonest case after a merge, since only one appearance keeps
  // the still — drew a silhouette here and the picture one door away on the global
  // card. store.CastOf refuses to substitute the fallback server-side precisely so
  // that a screen can tell the two apart and SAY which it drew; this sheet took
  // the un-substituted value and then said nothing.
  portrait = '', portraitFrom = '',
  onCalled, onPart, onFirst, onAge, onDescription,
  onQuotes, onFavourites, onOpenGlobal, onRemove,
  // GIVING THIS CHARACTER A SECOND WORK, which is what turns the sheet you are
  // on into one of several. Absent rather than dead where there is nothing to
  // give a work TO — see the row itself.
  onAddWork = null,
  // The performer block's verbs. Absent on a book, where the whole block is —
  // nobody plays a novel's character, so an empty "Played by" would claim the
  // reader had not filled something in where the truth is that there is nothing
  // to fill.
  onRole, onCreditPick, onOpenCredit, onCreditNote, onCreditRemove, onAddCredit, onAddDub,
  // THE COUNTS COME FROM /whos-in-it, which has served them per cast row since it
  // was written and which nothing had ever called: this character's lines in this
  // work, and how many of them the reader has starred.
  //
  // THE SECOND ONE USED TO BE `locators` AND COULD ONLY EVER READ ONE. It was a
  // COUNT(DISTINCT) over the medium's locator column, coalesced so a line with no
  // locator still counted as somewhere — and on a library where nobody fills
  // timestamps every quote folds to the same blank value. The owner: "the 3
  // quotes, 1 scene is not working. rather do 3 quotes, 1 favourited." The noun
  // is no longer per-medium either, which took a three-way map out of this file
  // and its twin out of the server.
  counts = null,
  works = [],
}) {
  // The sub-line under the name: what else this work calls them. Stored as the
  // reader typed it, so it is split on the same separator the pack prints.
  // THE ROLE COMES FROM THE SERVED ROW, not from the caller's object.
  //
  // `work` here is built by hand at each call site — Home's favourite tile, the
  // film frame, the work page — and not one of them puts a `cast_role` in it. So
  // `leadingRole(scope, work)` could only ever fall through to the medium, and
  // the Played by / Voiced by control was unmovable: pressing "Voiced by" wrote
  // the column, the sheet reloaded, and the segment sprang back to "Played by".
  // A write that works and a screen that denies it.
  //
  // `works` is the server's own list of this character's appearances (CastOf),
  // which now carries cast_role. Falling back to `work` keeps every caller that
  // renders this sheet from a fixture — the tests do — working unchanged.
  const servedWork = works.find((w) => w.work_id === work?.id && w.kind === work?.kind)
  const role = leadingRole(scope, servedWork || work)
  const { cast, dubs } = creditsFor(works, here)
  // NO GLYPHS IN THIS OBJECT ANY MORE. It carried `'✎'`, `'✕'` and `'▾'` — three
  // literal characters where the standing rule is "A screen's glyphs are the
  // app's own, never an emoji… it changes with the reader's font, sits off the
  // baseline every other glyph shares, and is the one picture
  // docs/ui-glossary.html cannot document". `CreditRow` draws IconEdit,
  // IconClose and IconChevron itself now, so there is no prop to pass the wrong
  // thing through.
  const creditVerbs = {
    onPick: (a) => onCreditPick?.(a),
    onOpen: (a) => onOpenCredit?.(a),
    onNote: (a) => onCreditNote?.(a),
    onRemove: (a) => onCreditRemove?.(a),
    pickTip: t('identity.credit.pick.tip'),
    openTip: t('identity.credit.open.tip'),
    unnamedTip: t('identity.credit.unnamed.tip'),
    noteTip: t('identity.credit.note.tip'),
    removeTip: t('identity.credit.remove.tip'),
  }
  // DISTINCT WORKS, NOT ROWS, and the render is what caught it. `works` is the
  // appearance list — one entry per CAST ROW — so a character with two
  // performers and two dubs on one film counted as "4 works" on a door whose
  // whole job is to say how far the identity reaches. The pack says "3 works"
  // for one book, one film and one game, which is the fact a reader wants.
  const workCount = new Set((works || []).map((a) => `${a.kind}:${a.work_id}`)).size
  const quotes = counts ? counts.quotes : 0
  const favourites = counts ? counts.favourites : 0
  const alsoHere = String(here.aliases || '')
    .split(/[·,;]/)
    .map((a) => a.trim())
    .filter(Boolean)
  return (
    <ScreenBody>
      <ScreenHead
        title={record.name}
        crumb={t('identity.crumb.in', { title: work.title || here.work_title || '' })}
        glyph={<NavIcon name={GLYPH_NAME[scope.medium] || 'movies'} />}
        art={here.cover || work.cover_path || work.poster_path || ''}
        artKind={scope.medium === 'book' ? 'book' : ''}
        scopeTitle={t('identity.scope.work.title')}
      />
      <PortraitBlock
        src={portrait || (here.image ? coverImgURL(here.image) : '')}
        name={record.name}
        // NOTHING TO SAY ABOUT A PICTURE THAT IS NOT THERE. `px` is the line the
        // block prints until it has measured the file, and it read "this work's
        // own picture" whether or not there was one — so an empty slot said "this
        // work's own picture" over a silhouette, with the line below it saying
        // there was no picture for the role. One claim contradicting the next.
        px={portraitFrom === 'work' ? t('identity.portrait.local') : ''}
        // A FALLBACK THAT DOES NOT SAY SO IS THE SCREEN CLAIMING THIS WORK HOLDS
        // A PICTURE IT DOES NOT — and the reader who then presses "Set for the
        // identity" is promoting a picture that is already the identity's.
        /* WHOSE PICTURE IS ON SCREEN, in as few words as it takes. It said
           "the character's own picture — this work has none", which is the row
           above it repeated: the block is already headed "this work's own
           picture" when it IS one. And `none` is a state this sheet now has to
           be able to state, because the performer's headshot no longer stands in
           here — see useCharacterPicture's `actorFace`. */
        from={portraitFrom === 'identity'
          ? t('identity.portrait.from.identity')
          : portraitFrom === 'actor'
            ? t('identity.portrait.from.actor', { name: here.actor || '' })
            : portraitFrom === 'none'
              ? t('identity.portrait.from.none')
              : ''}
        actions={portraitActions}
        editor={portraitEditor}
      />

      {/* WHAT THE WORK CALLS THEM. "Called here" on a book and a game, "Credited
          as" on a film or a show, and the difference is not decoration: a novel
          NAMES a character in its text, a film CREDITS a performance, and the
          reader editing this is editing two different kinds of fact. */}
      {/* AND THE SUB-LINE IS THE ALIASES OR NOTHING. It used to fall back to
          "The only name this work uses", which the owner struck: "we don't need
          to write overly long proses… it is obvious from there not being any
          alias." A row whose second line restates the absence of its own second
          line is a row that has learned to talk. */}
      <ScreenRow
        label={t(scope.medium === 'book' || scope.medium === 'game'
          ? 'identity.row.called.label'
          : 'identity.row.credited.label')}
        sub={alsoHere.length ? alsoHere.join(' · ') : ''}
        meta={here.character || record.name}
        onClick={onCalled}
        edit
      />

      {/* THE PERFORMER BLOCK, and the heading is a CONTROL because there are
          exactly two answers. A film's cast is played and a game's is voiced —
          usually — but an animated feature is a film whose cast is voiced and a
          medium cannot know that, which is why movies.cast_role exists and why
          this segmented pair sets it. leadingRole reads the override first and
          falls back to the medium, exactly as the server's actorRoleOr does. */}
      {scope.performer !== 'none' && (
        <>
          <SegHead
            label={t(`identity.section.${role}by`)}
            options={[
              ['actor', t('identity.seg.played')],
              ['voice', t('identity.seg.voiced')],
            ]}
            value={role}
            onPick={onRole}
          />
          {creditRows(cast, creditVerbs)}
          <ScreenRow
            label={t(role === 'voice' ? 'identity.credit.add.voice' : 'identity.credit.add.performer')}
            icon={<IconPlus size={16} />}
            onClick={onAddCredit}
          />
        </>
      )}

      {/* AND THE DUBS, ON A FILM OR A SHOW ONLY. A game's localisation IS its
          voice cast rather than a layer over it, so its languages stay on the
          voice credits themselves — identityScope says so with `dubs`, and this
          reads that answer rather than asking the medium again. */}
      {scope.dubs && (
        <>
          <SectionHead label={t('identity.section.dubbedby')} />
          {creditRows(dubs, creditVerbs)}
          <ScreenRow label={t('identity.credit.add.dub')} icon={<IconPlus size={16} />} onClick={onAddDub} />
        </>
      )}

      <FactsRow cells={factCells(scope, here, onPart, onFirst, onAge)} />

      {/* WHAT THIS WORK SAYS ABOUT THEM, which is `work_cast.description` — the
          per-work half of the pair whose other half is the record's own. 0056
          added the column for exactly this ("a character reads differently in the
          novel and in the film") and the only place it could ever be typed was
          the global sheet's inline card, which is retired: the acts on that card
          moved here and this one had nowhere to land. A column with no writer is
          a column that quietly empties.

          THE SUB-LINE IS THE SCOPE, for the same reason the note's is: these
          fields look exactly like the record's one door away and reach one row
          instead of every work. */}
      {/* ONE SCOPE, SAID ONCE. This drew "In this work" as its label, "This work
          only" under it and "nothing written for this work" as its value — the
          same fact three times in one row, and long enough that the label itself
          wrapped and clipped to "In this wor". The label already says the scope;
          the value says whether anything is there.

          AND THE LABEL NOW SAYS WHAT THE ROW IS, not only where it applies. "In
          this work" answered the scope and left the subject to be guessed, which
          is what made it indistinguishable from the note that used to sit under
          it — the owner's question. "Who they are here" says the subject (the
          character) and keeps the scope in one word. */}
      <ScreenRow
        label={t('identity.row.local-desc.label')}
        meta={here.description || t('identity.row.local-desc.none')}
        icon={<IconDetails size={16} />}
        onClick={onDescription}
        edit
      />

      {/* THE NOTE IS NOT HERE ANY MORE, and it did not move — it was already
          somewhere better.

          THE OWNER: "what is supposed to be the difference between 'in this work'
          and 'notes' fields? why do I need both?" The answer turned out to be that
          they did not: this row and the ✎ on the performer's own credit row BOTH
          edited `work_cast.credit_note`, on the same cast row, from two places on
          one screen. Two doors to one field, and the difference between them was a
          sub-line.

          AND THE OTHER DOOR IS THE BETTER ONE. `openCreditNote` titles the editor
          "Note on {name}'s credit", so it says WHOSE note it is — which this row
          structurally could not, because it sat four rows below the credits among
          the character's own fields. On a two-hander that is the whole question.
          Every credit for this work is in the list above, `here`'s included, so
          nothing became unreachable. See docs/wiki/Design-decisions.md. */}

      {/* THE COUNTS ARE DOORS INTO SEARCH, on the owner's instruction: pressing one
          lands on the search screen with this character and this work already up as
          chips, which is the question the number is a summary of. The second door
          adds the favourite chip, so the two go to DIFFERENT places — they went to
          the same one while the second count was the locator, which is two doors
          onto one screen and a figure whose door said nothing about it. */}
      {/* THE PAIR SITS ABOVE THE LINKS SECTION ON EVERY OTHER SHEET — the owner's
          placement, "just above links section, for all popups" — and this is the
          one sheet with no links to be above. A work-scoped sheet has no addresses
          of its own: a character's links belong to the RECORD and are edited a
          door away, on the global screen, because a link is not a fact about one
          work. So the pair keeps its place under the portrait here, which is the
          same relative position it holds on the others: after the picture, before
          the rows. */}
      <PairRow
        cells={quotePairCells({
          quotes,
          favourites,
          onQuotes,
          onFavourites,
          // THIS WORK is the scope here, and it is the only one of the four that
          // narrows to a single work — see quotePair.jsx on why the scope is a
          // parameter and the caption is not.
          quotesTip: 'identity.count.quotes.tip',
          favouritesTip: 'identity.count.favourites.tip',
        })}
      />

      {/* THE WAY UP, AND ONLY WHERE IT LEADS SOMEWHERE ELSE. One row, carrying the
          record's own face so the reader can see it is the same character before
          pressing, and the count of works the identity spans beside it — which is
          the fact that makes the door worth opening.

          NOT DRAWN ON A CHARACTER WITH ONE WORK. The owner's ruling: "all
          work-character will also work as global character if their global
          character only contains them (single work). in that case, no need to
          show the global-character link anywhere." The two records really are the
          same thing there — the global holds this appearance and nothing else —
          so the row offered a door back to the screen you are standing on, with a
          badge saying it was somewhere different. A count of one is the whole
          test, and it is a fact this sheet already has. */}
      {/* THE IDENTITY SECTION IS DRAWN FOR A CHARACTER WITH A RECORD, not only
          for one already in several works — because the second row below is how a
          character GETS to several, and gating the section on the count it exists
          to change is what left the owner with no route at all.

          THE OWNER'S ITEM 3: "this character only exist in one work (for now),
          and thus the work-level screen is shown. but there is no easy way to add
          him to another work from here. i will then need to add a separate
          character and then merge." That route works and is three screens and an
          undo away from what they meant. */}
      {workCount > 1 || onAddWork ? (
        <>
          <SectionHead label={t('identity.section.identity.label')} note={t('identity.section.identity.note')} />
          {workCount > 1 ? (
            <ScreenRow
              label={t('identity.row.global.label')}
              sub={t('identity.row.global.sub')}
              // The stored path: ScreenRow's Face builds the address itself.
              face={record.image_path || ''}
              faceName={record.name}
              badge={t('identity.badge.global')}
              meta={<Tally n={workCount} word={t('unit.work', { count: workCount })} icon={<IconNavLibrary />} />}
              onClick={onOpenGlobal}
            />
          ) : null}
          {/* AND NOTHING IS "PROMOTED" — the owner's framing suggests two steps
              ("that will get added to the global-character, which should in turn
              enable global character") and the data model has one. The global
              screen is not a flag; it is a consequence of the credit count, which
              `openCharacterDoor` tests at the press. So the second credit IS the
              promotion, and this row writes exactly one row of `work_cast`.

              AUTOMATIC, ON THE OWNER'S RULING when asked whether it should
              confirm first: "Automatic. no point gating this. because the user can
              easily remove works as well." The undo is the ✕ row at the foot of
              this very sheet — "Remove from this film · Other works keep the
              character" — so the door swings both ways from one screen.

              DRAWN ONLY WHERE IT ACTS, which is the rule the works strip's own add
              tile and the global sheet's "Remove from all works" both follow: a
              credit with no character record behind it has nothing to give a
              second work to, and a row that presses dead is worse than one that
              is not there. */}
          {onAddWork ? (
            <ScreenRow
              label={t('identity.row.add-work.label')}
              sub={t('identity.row.add-work.sub')}
              icon={<IconPlus size={16} />}
              onClick={onAddWork}
            />
          ) : null}
        </>
      ) : null}

      {/* AND THE WAY OUT, which is not a delete. Unlinking one work leaves the
          identity and every other work alone, and the sub-line says which,
          because "Remove" beside a character's face reads as losing the
          character. A film's wording carries one clause more than a book's: a
          book has nobody playing anybody, so there are no people whose records
          could be affected and no reassurance to give about them. */}
      <SectionHead label={t('identity.section.remove.label')} />
      <ScreenRow
        label={t(`identity.row.unlink.label.${scope.medium}`)}
        sub={t(scope.medium === 'book'
          ? 'identity.row.unlink.sub.book'
          : 'identity.row.unlink.sub.cast')}
        danger
        onClick={onRemove}
      />
    </ScreenBody>
  )
}
