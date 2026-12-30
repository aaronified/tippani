// The person panel and the character page: a record, and the three scopes a
// change to it can have.
//
// THE SPLIT IS THE SCHEMA, which is the design pack's own sentence and the reason
// this file is shaped the way it is:
//
//   * ON THIS WORK — the credit link, and nothing else. Changing how one book
//     prints a name touches `work_person.credit_as` for that row.
//   * ACROSS THE LIBRARY — what the record is in, and every other spelling that
//     finds it. Read, plus the deliberate act of filing an alias.
//   * THIS PERSON — the record itself. A change here reaches every work.
//
// A READER WHO CANNOT TELL THOSE APART WILL RENAME AN AUTHOR ON THIRTY-ONE BOOKS
// BY ACCIDENT, so each section says its scope in its own words above its fields,
// and the two writes go to two different endpoints. That is not defensive coding;
// it is the difference between "this cover says M. Bulgakov" and "this person is
// called M. Bulgakov", and the app has no way to ask which one you meant.
//
// THESE ARE THE PANEL STACK'S FIRST USERS. usePanelStack landed with the shell and
// nothing had consumed it — the work detail is where it was going. So the idiom
// gets set here: a panel is a plain descriptor, `{ title, render }`, and a factory
// takes the stack so a panel can push its sibling. The person panel pushes a
// character; the character panel pushes the performer. Neither knows how deep it
// is, and Back is the browser's.
import { useCallback, useEffect, useRef, useState } from 'react'
import { coverImgURL, errText, json, uploadWithProgress } from './api.js'
import { t } from './i18n.js'
import { useCharacterPicture, usePicturePicker } from './cast.jsx'
// movieState shapes the full-state PUT body — see setRole. Movies.jsx does not
// import this file, so the pair is not a cycle.
import { movieState } from './Movies.jsx'
import { CharacterGlobal, PersonGlobal } from './identityGlobal.jsx'
import { identityScope, mediumOf } from './identityScope.js'
import { quotePairDoors } from './quotePair.jsx'
import { CharacterLocal, GLYPH_NAME } from './identityLocal.jsx'
import { ChooseList, ChoosePicker, FieldPicker } from './identityPicker.jsx'
import { LIFE_DATE, readDate } from './dateField.jsx'
import { peopleChanged } from './credits.jsx'
import { offerUndo } from './undo.jsx'
import { buildProviderLink, creditKind, detectProviderLink, linkLine, organisationNoun, personImgURL, providerLinksFor, providerRule, ProviderChips, SpeakerChips } from './people.jsx'
// A STATIC EDGE THAT CLOSES NO CYCLE: personOpen.jsx imports THIS file
// dynamically and nothing else at all, which is the reason its header gives for
// the dynamic import. It stays a leaf; this is allowed to lean on it.
import { useSearchDoor, useWorkDoor } from './personOpen.jsx'
import { SignatureSlot } from './signature.jsx'
import { usePersonChooser } from './personChoice.jsx'
import {
  ConfirmDialog,
  FormModal,
  useFormHost,
  EmptyState,
  ErrorText,
  ExpandableText,
  FieldIconButton,
  GhostButton,
  IconDelete,
  IconGlobe,
  IconClose,
  IconPlus,
  NavIcon,
  InfoDot,
  MonoLabel,
  partialDateInputValue,
  Scroller,
  toast,
  Tooltip,
  Tally,
  IconNavLibrary,
  Field,
  FieldShell,
  SearchField,
  ChipRadios,
  useReportDirty,
} from './ui.jsx'

// A section's stack, from the app's own spacing constant rather than a typed step
// — see the standing rule, and spacing-debt.test.js, which counts the typed ones.
const STACK = { display: 'grid', gap: 'var(--row)' }
// THE PACK'S FIVE, FROM THE LOCALE, and the first draft of this had them as a
// literal here with a paragraph arguing that language names should not be
// translated — a Bengali dub reads "বাংলা" whoever is looking. The reasoning is
// fine and the placement was not: `no-hardcoded-bengali.test.js` failed it, and
// that rule is not about translation but about where copy lives. So the list is
// one key, carrying the same five names in both locales — the argument survives
// as identical values rather than as a literal in a component.
const FIELDS = { display: 'grid', gap: 'calc(var(--row) * 0.9)' }

// ---- the panels, as descriptors --------------------------------------------

// personPanel — open a person by id. `work` puts the first scope on screen; open
// it from a list and there is no work to be on, so that section is simply absent
// rather than present and inert.
export function personPanel(stack, { id, name, work = null, onOpenWork = null }) {
  return {
    title: name || t('identity.person.title'),
    wide: true,
    render: () => <PersonBody stack={stack} id={id} work={work} onOpenWork={onOpenWork} />,
  }
}

// characterPanel — the same, for the other table, and `work` does the same job it
// does above: opened from a work's cast list there IS a work to be on, and that
// appearance leads rather than sitting somewhere in a grid of eight.
//
// `work.castId` NAMES THE ROW, and a caller that has it must pass it. A work can
// bill one character TWICE — `idx_work_cast_pair` is unique on
// (kind, work_id, character_key, actor_key), so the young Vito and the old Vito
// are two rows on one film, both pointing at one `characters` record — and a
// lookup by work alone cannot tell them apart. It returns the first, so pressing
// the second row lifted the first and then counted its sibling among "the others".
// `onSearch` IS THE COUNTS' DOOR, and it is threaded rather than reached for.
// The pack's local sheet makes both counts pressable — "37 quotes" lands on the
// search screen with this character and this work already up as chips, which is
// the question the number summarises. Only the shell can navigate, so the screen
// that opens this panel hands the verb down. A caller without one gets the counts
// as figures, which is the honest degradation: a number nobody can open is still
// the number.
export function characterPanel(stack, { id, name, work = null, onSearch = null, onOpenWork = null }) {
  return {
    title: name || t('identity.character.title'),
    wide: true,
    render: () => <CharacterBody stack={stack} id={id} work={work} onSearch={onSearch} onOpenWork={onOpenWork} />,
  }
}

// openRecordNames — the record's names, edited as ONE field on either table.
//
// THE ENDPOINT HAS EXISTED SINCE 0056 AND HAD NO CALLER. `PUT
// /{characters|people}/{id}/names` replaces the whole set and makes the first
// non-empty line the name that PRINTS — `store.setNames`, whose own note says
// "the field's whole point is that the printing name may have moved". Nothing in
// the app ever called it, so the pencil on the Canonical name row toggled a chip
// row of aliases at the FOOT of the sheet and the name itself could not be
// changed at all. The owner: "i am unable to change the canonical name or add
// aliases (global character screen)."
//
// ONE FUNCTION FOR BOTH TABLES, because it is one behaviour on two screens that
// draw the same row — the repo's directive, and the reason the person sheet's
// gap is closed by the same change. That sheet had a SECOND kind of dead wire:
// `onRename` was passed to `PersonGlobal`, which has never declared the prop, so
// it renamed nothing and drew nothing either.
//
// THE SAME SHAPE THE LOCAL SHEET USES (`openNames`), deliberately: a reader who
// has edited a cast row's names meets the identical field here. What differs is
// the reach, and the hint says so — a rename here moves the name on every work.
function recordNamesPicker({ table, id, name, aliases, setPicker, setErr, load }) {
  return {
    id: `${table}-names-${id}`,
    title: t('identity.row.name.label'),
    hint: t('identity.row.canonical.hint'),
    saveTip: t('identity.picker.save.tip'),
    fields: [{
      key: 'names',
      label: t('identity.row.name.label'),
      value: [name || '', ...(aliases || [])].join('\n'),
      rows: 4,
      placeholder: t('identity.local.names.placeholder'),
      required: true,
    }],
    save: async (d) => {
      // `text` RATHER THAN `lines`, which is the half of the endpoint's contract
      // that fits a textarea: decodeNameLines splits on newlines itself and
      // setNames drops the blanks, so a reader who pressed Enter twice does not
      // get a refusal.
      const r = await json('PUT', `/${table}/${id}/names`, { text: String(d.names || '') })
      if (!r.ok) return setErr(errText(r))
      setErr('')
      setPicker(null)
      toast(t('identity.row.canonical.saved'))
      load()
    },
  }
}

// choosePanel — the question, as a panel on the same stack as its answers.
//
// SEE `ChooseList` for why this is a panel rather than a modal. In short: the
// question and every answer to it now wear the same chrome.
//
// AND ANSWERING IT DISMISSES NOTHING, which is the whole difference between the
// two surfaces and the thing the first cut got wrong. A modal is a layer OVER
// the screen, so its rows close it on the way out; this panel IS the top of the
// stack, and every row here answers with `stack.open(...)`, which REPLACES the
// top. There is nothing left to dismiss — and dismissing anyway walked one entry
// past the answer: `back()` popped the chooser's own history entry, the popstate
// guard truncated the stack to nothing, and pressing a row closed the lot.
// Measured after the press: `history.state` null, zero panels on screen. On Home
// that was a REGRESSION — before this change the pill opened a panel and kept it.
//
// So the contract is stated rather than assumed: a row on THIS surface navigates,
// and a row that merely acts belongs in `ChoosePicker`, where the removal lists
// already are.
//
// A ROW MAY ARRIVE AFTER THE PANEL DOES. `spec.more` is a promise of extra rows
// and `spec.order` the key order they merge into; a spec carrying neither draws
// exactly as this always did. It exists because one of the character door's rows
// is gated on a request, and waiting for it meant a press that drew nothing at
// all until the server answered — see openCharacterDoor.
export function choosePanel(_stack, spec) {
  return {
    title: spec.title,
    render: () => <ChooseRows spec={spec} />,
  }
}

// ChooseRows — ChooseList, plus the rows that were not ready in time.
//
// THE STATE IS HERE AND NOT IN ChooseList, which two other surfaces draw and
// neither of which grows. A component gets the capability where the capability
// is needed, rather than every caller paying for one caller's problem.
function ChooseRows({ spec }) {
  const [late, setLate] = useState([])
  useEffect(() => {
    if (!spec.more) return undefined
    let live = true
    // A REJECTION IS NOT AN ERROR HERE, it is "no extra rows" — which is the same
    // drawing. What a failure MEANS is the caller's to decide; this only draws.
    Promise.resolve(spec.more).then(
      (rows) => { if (live && rows?.length) setLate(rows) },
      () => {},
    )
    return () => { live = false }
  }, [spec.more])
  if (!late.length) return <ChooseList spec={spec} onDone={() => {}} />
  // MERGED BY KEY ORDER, NOT APPENDED, because the order is the owner's ruling
  // and a row that arrives second still belongs in the middle. Sort is stable in
  // every engine this ships to, so rows sharing a rank keep the caller's order.
  const rank = (o) => {
    const i = (spec.order || []).indexOf(o.key)
    return i < 0 ? (spec.order || []).length : i
  }
  const options = [...(spec.options || []), ...late].sort((a, b) => rank(a) - rank(b))
  return <ChooseList spec={{ ...spec, options }} onDone={() => {}} />
}

// openCharacterDoor — what pressing a character chip does, ANYWHERE.
//
// THE OWNER'S RULING ON WHAT IT ASKS: "clicking it should ask whether i want to
// open the work-character, global-character (only if the global character has
// more than 1 work), or the people."
//
// AND THE RULING THAT PUT IT HERE, which is the more general one: "the home
// favourite chips directly opens the character. the work page chips gives the
// option. both should behave similarly. in fact this should be a repo directive.
// similar things should act similarly." Home was opening the character panel
// outright — one line, written before the chooser existed and never swept — so
// the same pill did two different things depending on which board it was drawn
// on, and neither screen was wrong on its own terms. One function now, and the
// callers hand it only what they alone know: which work they are on, and how to
// reach search.
//
// THE GLOBAL IS GATED ON THE COUNT, and that is the clause that matters: "all
// work-character will also work as global character if their global character
// only contains them (single work). in that case, no need to show the
// global-character link anywhere." With one work the two records are the same
// thing, so offering both is offering the screen you are standing on twice.
//
// THE COUNT IS ASKED FOR AT THE PRESS, not carried on the card. One request,
// made when a reader has deliberately pressed something, true at that moment —
// where a count stamped onto every chip in a list would be a column on the quote
// query and stale the instant a work is linked. A request that fails leaves the
// global out rather than guessing.
//
// AND IT NO LONGER GATES THE FIRST PAINT, which is what the owner felt as a
// chore. The count only decides whether a THIRD row appears, so wherever the
// press already has two answers the panel opens at once and the row drops in
// when the count lands. Only the one-live-door case still waits, because there
// the count decides between opening that door and asking at all — two different
// presses, neither drawable before the answer. That one is bounded.
//
// AND ONE LIVE ANSWER OPENS STRAIGHT AWAY. The pack's rule — "when there is only
// one thing behind the tile, it just opens it" — because a sheet offering a
// single answer is one the reader must dismiss to reach what they already asked
// for, and it teaches them to dismiss the ones that matter.
//
// EVERY `face` HERE IS A STORED PATH. `Face` resolves it; resolving it twice
// gives `/api/covers//api/covers/…` and the browser's broken-image glyph, which
// is what "the picker doesn't show any images" was.
// THE ROW ORDER IS THE OWNER'S, quoted above: "the work-character,
// global-character ... or the people". Named here because two paths build the
// list now — one splices the identity in, the other merges it in late — and an
// order written twice is an order that stops agreeing with itself.
const CHOOSE_ORDER = ['local', 'global', 'actor']

export async function openCharacterDoor(stack, sp, { work = null, onSearch = null } = {}) {
  const local = () => characterPanel(stack, {
    id: sp.character_id,
    name: sp.name,
    work: work ? { ...work, castId: sp.cast_id } : null,
    onSearch,
  })
  const options = [{
    key: 'local',
    label: sp.name,
    sub: t('identity.choose.local.sub'),
    // THE CHARACTER'S OWN PICTURE OR NONE, and the performer's is NOT a fallback
    // here. On a chip it is — "a character with no picture of their own wears the
    // face of whoever played them rather than no face at all" — and the owner
    // granted that for chips and only for chips: "a character does inherit the
    // image of the actor, but that is valid only for the chips on display.
    // nowhere else." This list is the one place the two are side by side, so the
    // borrowed face made "this character" and "the performer's own record" two
    // rows showing one man, which is the question drawing its own answer.
    face: sp.image || '',
    onPick: () => stack.open(local()),
  }]
  // THE PERFORMER'S ROW NEEDS NOTHING ASKED, so it is built before the count
  // rather than after it. That is the whole trick: with this row present the
  // press already has two answers, so the panel can open while the count is
  // still in flight.
  if (sp.actor) {
    options.push({
      key: 'actor',
      label: sp.actor,
      sub: t('identity.choose.actor.sub'),
      face: sp.actor_image || '',
      onPick: sp.actor_id
        ? () => stack.open(personPanel(stack, { id: sp.actor_id, name: sp.actor }))
        : null,
      title: sp.actor_id ? undefined : t('identity.credit.unnamed.tip'),
    })
  }
  const globalRow = (works) => ({
    key: 'global',
    label: sp.record_name || sp.name,
    sub: t('identity.choose.global.sub'),
    // THE GLYPH ON A ROW THAT ALREADY CARRIES A FACE, A NAME, A SUB-LINE AND A
    // BADGE — the tight case, and the same drawing the works consoles use.
    meta: <Tally n={works} word={t('unit.work', { count: works })} icon={<IconNavLibrary />} />,
    face: sp.image || '',
    onPick: () => stack.open(characterPanel(stack, {
      id: sp.character_id, name: sp.record_name || sp.name, onSearch,
    })),
  })

  // HOW MANY WORKS THE IDENTITY SPANS — and this is BOUNDED now.
  //
  // `fetch` has no timeout of its own, and a socket that is ACCEPTED and then
  // never answered leaves the promise pending rather than rejecting; api.js's
  // note on `timeoutMs` has the case that proved it. This await used to be the
  // first thing the door did, so on such a socket a press drew NOTHING AT ALL —
  // not a slow panel, no panel, and nothing on screen saying the press landed.
  // A timeout and a failure are one answer here, nought, which leaves the
  // identity out: the degradation this door had already chosen for a failure.
  // They are literally the same branch — `send` catches the abort and returns
  // `{ok:false, status:0}`, so json RESOLVES on a timeout rather than rejecting,
  // and `r.ok` is what sees it. The `.catch` below is for a throw from parse,
  // which would otherwise take the press down with it.
  const spanned = sp.character_id
    ? json('GET', `/characters/${sp.character_id}`, undefined, { timeoutMs: 8000 })
      .then((r) => (r.ok ? new Set((r.data?.appearances || []).map((a) => `${a.kind}:${a.work_id}`)).size : 0))
      .catch(() => 0)
    : Promise.resolve(0)

  // TWO LIVE DOORS ALREADY, so the press yields a chooser whatever the count
  // says — which means nothing the first paint needs is behind the request.
  if (options.filter((o) => o.onPick).length >= 2) {
    stack.open(choosePanel(stack, {
      title: sp.name,
      hint: t('identity.choose.work.hint'),
      options,
      order: CHOOSE_ORDER,
      more: spanned.then((n) => (n > 1 ? [globalRow(n)] : [])),
    }))
    return
  }

  // ONE LIVE DOOR, so the count decides between OPENING it and ASKING at all.
  // Those are two different presses and neither can be drawn before the answer,
  // so this is the one path that still waits — bounded, and it is also the path
  // with the least to lose, because a character with no linked performer is the
  // case where there was nothing else to show meanwhile.
  const n = await spanned
  // Spliced rather than appended: the identity sits between the character's own
  // row and the performer's, which is the order the owner asked for.
  const all = n > 1 ? [options[0], globalRow(n), ...options.slice(1)] : options
  const live = all.filter((o) => o.onPick)
  if (live.length < 2) {
    live[0]?.onPick?.()
    return
  }
  stack.open(choosePanel(stack, {
    title: sp.name, hint: t('identity.choose.work.hint'), options: all, order: CHOOSE_ORDER,
  }))
}

// ---- shared pieces ---------------------------------------------------------

// `inputId` EXISTS FOR THE ROWS ABOVE IT. The pack's screens print a saved value
// as a row and let you press it; the editor is one field further down. Rather
// than a second copy of the value inside the row, the row is a shortcut — press
// it and the caret lands in the field that owns it — so there is one place the
// value is typed and one place it is read.
// focusField — the shortcut a pack row performs. Scrolled into view first,
// because a caret that lands off-screen reads as a press that did nothing.
//
// THE LOCAL SHEET NO LONGER USES THIS, and the reason is worth keeping because it
// is why the mechanism is the wrong one wherever it can be avoided. Its six
// per-work fields sat in a `<details className="cs-local-fields">` with no `open`
// attribute and no stylesheet rule to force one, so `getElementById` found the
// element and neither `scrollIntoView` nor `focus()` could act: a closed
// disclosure does not render its children, and an unrendered element is not a
// focusable area. Six rows on a panel whose whole shape is "the row states the
// value, press it to change it" therefore did nothing. Teaching this function to
// open the fold made them work; giving those rows the pack's picker instead
// (`identityPicker.jsx`) means there is no fold, no caret and no id to get wrong.
//
// The two GLOBAL scopes still call it, and until their blocks get the same
// treatment the fold-opening walk stays: every closed ancestor rather than just
// the nearest, because a half-opened chain is the same dead press with a harder
// cause.
function focusField(id) {
  const el = typeof document === 'undefined' ? null : document.getElementById(id)
  if (!el) return
  for (let n = el.parentElement; n; n = n.parentElement) {
    if (n.tagName === 'DETAILS' && !n.open) n.open = true
  }
  el.scrollIntoView({ block: 'center', behavior: 'smooth' })
  el.focus()
}

// GlobalFields — the identity's own fields, wearing the panel's own tick and cross.
//
// WHAT IT REPLACES. The two global sheets each carried this block with a
// `GhostButton` reading "Save" under it, and that button is neither half of the
// standing pair: it cannot go red, it carries no count, and the panel's ✓ — which
// `PanelHost` draws from whatever its body registers — stayed absent, because
// nothing registered. So a panel that is entirely a form had a commit verb in its
// body and an empty slot in its head, and its ✕ threw away typing without asking.
//
// WHY IT IS A COMPONENT AND NOT A BLOCK, which is the whole reason this is fifteen
// lines rather than three. `useFormHost` must be called by a CHILD of the surface
// it joins — CLAUDE.md lists that under Gotchas — and it has no way to say "there
// is no form here": `setBlocked(reason || "")` registers a ✓ whatever it is
// passed. A hook called at the top of a body that renders three scopes would
// therefore draw a ✓ on all three, and on the two holding no form that ✓ would
// submit nothing. A dead control in the panel's head is the exact defect this file
// has spent the session clearing. Mounting the form as its own component is what
// makes "there is a form here" and "there is a ✓ here" one fact instead of two.
function GlobalFields({ fields, form, onForm, stored, busy, blocked, onSave }) {
  // WHAT THIS PRESS WILL CHANGE, field by field against what is stored — not
  // "the form has been touched". Retyping a value is not a change and neither is
  // focus, which is the half of the rule that keeps a lit tick worth reading.
  const changed = fields.filter(
    (f) => String(form?.[f.key] ?? '').trim() !== String(stored?.[f.key] ?? '').trim(),
  ).length
  const host = useFormHost(busy ? t('common.action.save.busy') : (blocked || ''))
  useReportDirty(host, changed)
  return (
    <form
      id={host?.formId}
      className="grid"
      style={FIELDS}
      onSubmit={(e) => {
        e.preventDefault()
        if (!busy && !blocked) onSave()
      }}
    >
      {fields.map((f) => (
        <Field
          key={f.key}
          id={f.id}
          label={f.label}
          value={form?.[f.key] ?? ''}
          rows={f.rows}
          autoComplete="off"
          spellCheck={false}
          onChange={(e) => onForm({ ...form, [f.key]: e.target.value })}
        />
      ))}
    </form>
  )
}

// AliasRow — the spellings that FIND this record, with the acts that add one,
// remove one, and split one back out.
//
// EACH CHIP IS A REASON A CREDIT STRING LANDED HERE rather than making a second
// record, which is what the copy above it says. A collision comes back as a 409
// with a sentence, and the sentence is shown rather than a generic failure —
// "somebody is already called that" is the whole of what the reader needs.
//
// REMOVE AND SPLIT ARE DIFFERENT ACTS AND BOTH ARE OFFERED. Removing unfiles the
// spelling and the app stops knowing who it is; splitting gives it a record of its
// own. A reader who merged two people by mistake wants the second, and the label
// says what it does and does not do — the works stay where they are, because
// nothing in the schema remembers which of them came from where.
function AliasRow({ aliases, onAdd, onRemove, onSplit }) {
  const [draft, setDraft] = useState('')
  return (
    <div style={FIELDS}>
      <div className="flex flex-wrap items-center gap-2">
        {aliases.length === 0 && (
          <span className="microcopy" style={{ color: 'var(--faint)' }}>{t('identity.alias.none')}</span>
        )}
        {aliases.map((a) => (
          <span key={a} className="tp-filter-chip" style={{ cursor: 'default' }}>
            {a}
            {/* SPLIT SITS BEFORE THE ×, because it is the gentler of the two and the
                one a reader undoing a bad merge is looking for. A word rather than a
                glyph: there is no picture of "give this spelling its own record". */}
            {onSplit && (
              <button
                type="button"
                className="tp-link"
                style={{ marginLeft: '.5em', fontSize: '.85em' }}
                onClick={() => onSplit(a)}
              >
                {t('identity.alias.split.label')}
              </button>
            )}
            {/* THE APP'S ✕ AT THE CHIP'S OWN SCALE. The first cut used IconDelete,
                which is a 22px trash can — the same visual weight as the word beside
                it, on a control whose whole job is to be smaller than what it
                removes. The second cut answered that with a typed ×, which fixed the
                size and broke the rule: a character renders in the reader's own face,
                off the baseline every other glyph shares. `IconClose` takes a size,
                so the drawing can be small without stopping being the app's. */}
            {/* AND THE ✕ FOLLOWS ITS HANDLER, exactly as `onSplit` above already
                did. The record's names are edited as one field now
                (`recordNamesPicker`), so removing a spelling belongs there —
                these chips are where SPLIT lives, because "give this spelling its
                own record" is a verb per spelling and a textarea has nowhere to
                put it. Two editors for one fact is what the local sheet's own
                "ONE EDITOR, NOT TWO" note was written about. */}
            {onRemove && (
            <button
              type="button"
              aria-label={t('identity.alias.remove.aria', { alias: a })}
              style={{
                background: 'none', border: 'none', cursor: 'pointer', color: 'var(--soft)',
                marginLeft: '.45em', fontSize: '1.1em', lineHeight: 1, padding: 0,
              }}
              onClick={() => onRemove(a)}
            >
              <IconClose size="1em" />
            </button>
            )}
          </span>
        ))}
      </div>
      {/* THE CAVEAT IS ON THE PAGE, NOT IN A HOVER. "The works stay here" is the
          load-bearing half of what split does, and a title= says it only to a
          reader with a mouse — which on a phone is nobody. */}
      {onSplit && aliases.length > 0 && (
        <p className="microcopy" style={{ color: 'var(--soft)' }}>{t('identity.alias.split.tip')}</p>
      )}
      {onAdd && (
      <div className="flex items-center gap-2">
        <Field
          placeholder={t('identity.alias.add.placeholder')}
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              if (draft.trim()) onAdd(draft.trim()).then(() => setDraft(''))
            }
          }}
        />
        <GhostButton icon={<IconPlus />} disabled={!draft.trim()} onClick={() => onAdd(draft.trim()).then(() => setDraft(''))}>
          {t('identity.alias.add.label')}
        </GhostButton>
      </div>
      )}
    </div>
  )
}

// MergeControl — fold another record into this one.
//
// IT ASKS FIRST, AND THE CONFIRM SAYS WHAT WILL HAPPEN rather than "are you sure".
// The design pack is explicit that merge is the one destructive operation in this
// model and that the confirm has to carry the consequence; what a reader needs to
// know is that the other record goes, that its works come here, and that every
// cover goes on printing exactly what it prints today. The last of those is the
// one nobody would think to ask about and the one they would notice first.
//
// AND IT SAYS THE BIN HOLDS IT. The pack stops at "asks first"; this app's promise
// is stronger, and a reader who knows the way back is a reader who will actually
// tidy their library.
// MergeSheet — MergeControl over the screen, behind the row that offers it.
//
// A SHEET WITH NO TICK, and that is not an oversight. Merge is a SEARCH: you type
// a name, the hits are rows, and pressing one opens the confirmation that states
// what will happen. There is no draft to count and no field to commit, so a ✓ in
// this head would be a second way to fire an act that must be confirmed — which
// is the one place a second way is worse than none. `ChoosePicker` is exempt from
// the tick ratchet for exactly this reason and this is the same shape.
//
// Its own component so the exemption can be keyed on a NAME rather than on
// `PersonBody`, which holds several other dialogs that are on the standing pair.
export function MergeSheet({ into, noun = 'person', table = 'people', onClose, onMerged, onError }) {
  const title = table !== 'people'
    ? 'identity.row.merge.label.character'
    : `identity.row.merge.label.${noun}`
  return (
    <FormModal open onClose={onClose} title={t(title)} maxWidth={520}>
      {/* THE ID IS THE PERSON SHEET'S AND IT STAYS, because `identity-panel`'s
          merge cases scope their reads to it — one id for one control, whichever
          table it is merging. */}
      <div id="person-merge">
        <MergeControl into={into} table={table} onMerged={onMerged} onError={onError} noun={noun} inSheet />
      </div>
    </FormModal>
  )
}

function MergeControl({ into, onMerged, onError, table = 'people', noun = 'person', inSheet = false }) {
  const [q, setQ] = useState('')
  const [hits, setHits] = useState([])
  const [pick, setPick] = useState(null)
  const [busy, setBusy] = useState(false)
  // BOTH TABLES, ONE CONTROL. 0056 gave characters their own search and their own
  // merge with the same shape as people's, and the case a character merge exists
  // for is the loudest one in the app: the backfill makes a record PER WORK, so
  // eight films of one wizard are eight Harry Potters. A second copy of this
  // control for them would be a second place the confirm's promise is worded.
  //
  // A COMPANY IS NOT A HUMAN BEING, and this sentence said so in as many words —
  // "two records for one human being become one" over Atari. The record it is
  // written about decides which noun it takes, from the same predicate the rest
  // of the screen reads.
  const body = table !== 'people'
    ? 'identity.merge.body.character'
    : noun === 'person'
      ? 'identity.merge.body'
      : `identity.merge.body.${noun}`

  useEffect(() => {
    if (!q.trim()) return setHits([])
    let stale = false
    json('GET', `/${table}/search?q=${encodeURIComponent(q.trim())}`).then((r) => {
      if (stale || !r.ok) return
      // Never this record: merging something into itself is refused by the server
      // and offering it here would be a row whose only outcome is an error.
      setHits((r.data[table] || []).filter((p) => p.id !== into.id))
    })
    return () => {
      stale = true
    }
  }, [q, into.id, table])

  const merge = async () => {
    setBusy(true)
    const r = await json('POST', `/${table}/merge`, { keep_id: into.id, drop_id: pick.id })
    setBusy(false)
    if (!r.ok) return onError(errText(r))
    // The message carries the way back, because the web page has no bin to send
    // a reader to (ADR-0945). The Undo re-reads what the merge re-read.
    offerUndo([r.data?.trash_id].filter(Boolean), {
      label: t('identity.merge.done', { name: pick.name, into: into.name }),
      reload: onMerged,
    })
    setPick(null)
    setQ('')
    onMerged()
  }

  return (
    <div style={FIELDS}>
      {/* NO HEADING AND NO PARAGRAPH. Inside `MergeSheet` the sheet's own title
          already says "Merge with another person" and the row that opened it said
          it a third time with its sub — so the tail of this screen carried the
          same act in three sentences, one of them a mono heading repeating the
          title above it. The one fact worth a line is which record SURVIVES, and
          it goes on the field the reader is about to type into. Rendered inline
          (a character's global sheet still does) the heading stays. */}
      {inSheet ? null : <MonoLabel>{t('identity.merge.title')}</MonoLabel>}
      {inSheet ? null : (
        <p className="microcopy" style={{ color: 'var(--soft)' }}>{t(body, { name: into.name })}</p>
      )}
      <SearchField
        placeholder={inSheet ? t('identity.merge.search.into', { name: into.name }) : t('identity.merge.search.placeholder')}
        value={q}
        onChange={(e) => setQ(e.target.value)}
      />
      {hits.length > 0 && (
        <ul style={FIELDS}>
          {hits.map((p) => (
            <li key={p.id} className="flex items-baseline gap-2">
              <button type="button" className="tp-link" onClick={() => setPick(p)}>{p.name}</button>
              {/* HOW MUCH HANGS OFF THIS RECORD, beside its name. Two people
                  called the same thing is the case this control exists to
                  resolve, and the name alone cannot tell them apart. */}
              <span className="microcopy" style={{ color: 'var(--soft)' }}>
                <Tally n={p.works || 0} word={t('unit.work', { count: p.works || 0 })} icon={<IconNavLibrary />} />
              </span>
            </li>
          ))}
        </ul>
      )}
      <ConfirmDialog
        open={!!pick}
        title={t('identity.merge.confirm.title', { name: pick?.name || '', into: into.name })}
        body={
          <div style={FIELDS}>
            <p className="microcopy">{t('identity.merge.confirm.body', { name: pick?.name || '', into: into.name })}</p>
            <p className="microcopy">{t('identity.merge.confirm.covers')}</p>
          </div>
        }
        reversible
        confirmLabel={t('identity.merge.confirm.action')}
        confirmDisabled={busy}
        onConfirm={merge}
        onCancel={() => setPick(null)}
      />
    </div>
  )
}

// useRecord — load one record and keep it, with the reload every write needs.
// addLinkTo — appending a link to a record's free-text `links` field, written
// once for the two screens that do it.
//
// THE DIRECTIVE: "similar things should act similarly … A control drawn by one
// component on two screens has ONE behaviour, and it lives in one function that
// both screens call — not in a line each, which is how one of them goes on being
// right while the other quietly stops." The person's ＋ and the character's ＋
// were a line each, byte-identical but for the endpoint, and the round that gave
// a link a name had to edit both — which is the moment one of them stops.
//
// APPENDED TO THE FREE-TEXT FIELD, not written to a column of its own: `links`
// has been one whitespace-separated list since the table had the column, and
// `linkLine` is its ONE writer, so this screen and the work's ＋ cannot disagree
// about what a named link looks like in the field they both read.
//
// THE ENDPOINT IS WHAT DIFFERS, so the endpoint is what is passed in.
function useLinkAdder({ form, setBusy, setErr, setDialog, load }) {
  return (path) => async (url, label = '') => {
    const next = [String(form.links || '').trim(), linkLine(url, label)].filter(Boolean).join('\n')
    setBusy(true)
    const r = await json('PUT', path, { ...form, links: next })
    setBusy(false)
    if (!r.ok) return setErr(errText(r))
    setErr('')
    setDialog(false)
    load()
  }
}

// ProviderLinkDialog — an id, a provider, and the address the app writes itself.
//
// WHAT THIS REPLACES. "Add a link" focused the free-text links field, so a reader
// holding a person's IMDb id had to know the page is /name/<id>/ — not /person/
// or /people/ — before they could type anything. The app has known those three
// patterns since it started fetching portraits (internal/metadata/people.go);
// the reader was looking up something the app could have written.
//
// THE PROVIDER IS A CHOICE AND THE ID IS TYPED, in that order, because the id's
// shape depends on the provider: `nm0000123` is an IMDb id and `1234` a TMDB
// one, and one box would have to guess between them. The hint under the field is
// the chosen provider's own example.
//
// THE LIST IS THE RECORD'S, not a constant: a studio has no IMDb /name/ page and
// a person has no IGDB company page, so providerLinksFor filters by the credits
// the record actually holds.
//
// THE ADDRESS IS SHOWN BEFORE IT IS SAVED. A reader who picked the wrong provider
// sees /person/nm0000123 and fixes it here rather than finding a dead pill later.
// A CHARACTER PASSES NO CREDITS, and gets the person list, which is right: a
// character is written up on IMDb, TMDB and a fandom wiki, and never has a
// company id space.
function ProviderLinkDialog({ open, onClose, onAdd, busy, credits = [] }) {
  const choices = providerLinksFor(credits)
  // THE CUSTOM ROW IS THE DEFAULT, on the owner's instruction: "custom shall be
  // the default when opening this screen". It is the only choice that cannot be
  // wrong — a curated address pasted into it is recognised and re-filed under its
  // own provider — where opening on IMDb asks the reader to answer "which site"
  // before they have looked at what they are holding.
  const [slug, setSlug] = useState('custom')
  const [id, setId] = useState('')
  // A LINK MAY BE GIVEN A NAME HERE TOO. The ＋ on a work's Links takes one and
  // this ＋ did not, which is the directive's own failure case: two controls that
  // look the same and add the same thing to the same field, one of them able to
  // name it. Optional, exactly as it is there — left empty, a recognised link
  // keeps its provider's name and anything else keeps its host.
  const [name, setName] = useState('')
  useEffect(() => {
    if (!open) return
    setSlug('custom')
    setId('')
    setName('')
  }, [open])
  const url = buildProviderLink(slug, id)
  // "IF I PASTE A CURATED LINK IN THE CUSTOM INPUT, THE APP SHOULD RECOGNISE IT
  // AND FILE ACCORDINGLY." The host names the site, so the pill moves to it and
  // the box keeps only the id — which is also what makes the address preview
  // underneath the canonical one rather than whatever tracking tail was on the
  // pasted URL.
  //
  // ONLY FROM THE CUSTOM ROW. A reader who has chosen IMDb and pastes a TMDB
  // address has contradicted themselves, and the honest answer there is the
  // blocked reason under the ✓ rather than silently moving the pill they set.
  const type = (v) => {
    const hit = slug === 'custom' ? detectProviderLink(v) : null
    if (hit) { setSlug(hit.slug); setId(hit.id); return }
    setId(v)
  }
  return (
    <FormModal
      open={open}
      onClose={onClose}
      title={t('identity.link.id.title')}
      maxWidth={460}
      // THE STANDING PAIR: the tick lights, and counts, only once there is an
      // address to write; the cross is red because it discards.
      dirty={url ? 1 : 0}
      saveTip={t('identity.link.id.save.tip')}
    >
      {/* THE FORM IS A CHILD, and it has to be. useFormHost reads the context
          FormModal puts around its CHILDREN, so calling it in the component that
          renders the modal reads whatever surface is further out — which left
          `blocked` null inside this dialog, and a null blocked means FormModal
          draws no ✓ at all. The popup rendered with a red ✕ and nothing to
          confirm with, which is half the standing pair and the wrong half. */}
      <ProviderLinkForm
        choices={choices}
        slug={slug}
        onSlug={setSlug}
        id={id}
        onId={type}
        name={name}
        onName={setName}
        url={url}
        busy={busy}
        onAdd={onAdd}
      />
    </FormModal>
  )
}

// The body of the dialog above, split out for the one reason its comment gives.
function ProviderLinkForm({ choices, slug, onSlug, id, onId, name, onName, url, busy, onAdd }) {
  const row = choices.find(([, sl]) => sl === slug)
  const rule = providerRule(slug)
  const custom = slug === 'custom'
  const typed = String(id || '').trim()
  // THREE STATES, NOT TWO, and the third is the enforcement the owner asked for:
  // nothing typed, something typed that this id space will not take, and an
  // address. The middle one used to build `/person/nm0000007` and store it — a
  // pill the reader could only discover was dead by pressing it.
  const blocked = busy
    ? t('common.action.save.busy')
    : !typed
      ? t(custom ? 'identity.link.id.save.blocked.url' : 'identity.link.id.save.blocked')
      : url ? '' : t('identity.link.id.save.wrong', { site: row ? t(row[2]) : '' })
  const wrong = !!typed && !url
  // Joins the dialog's header ✓ and tells it why it cannot save yet — the same
  // contract every other form in the app uses.
  const host = useFormHost(blocked)
  return (
    <form
      id={host?.formId}
      style={STACK}
      onSubmit={(e) => { e.preventDefault(); if (url) onAdd(url, name) }}
    >
      {/* ROUND MEANS A VALUE — the pack's rule, which is why the providers are
          pills and the field under them is not. */}
      <ChipRadios
        className="cs-pills"
        ariaLabel={t('identity.link.id.provider.label')}
        value={slug}
        onChange={onSlug}
        options={choices.map(([, sl, labelKey]) => [sl, t(labelKey)])}
      />
      <Field
        label={t(custom ? 'identity.link.id.field.label.url' : 'identity.link.id.field.label')}
        id="link-id"
        value={id}
        autoComplete="off"
        spellCheck={false}
        onChange={(e) => onId(e.target.value)}
        // The keyboard the id space actually needs: digits for TMDB, a URL row
        // for the custom address, letters for the rest.
        inputMode={rule.inputMode || 'text'}
      />
      {/* THE NAME UNDER THE ADDRESS AND NOT BESIDE IT, which is where the work's
          ＋ puts it and for the reason given there: it is a second thought about
          the first box, and a row of two boxes reads as two things to fill in. */}
      <Field
        value={name || ''}
        aria-label={t('links.name.label')}
        placeholder={t('links.name.placeholder')}
        autoComplete="off"
        disabled={!!busy}
        onChange={(e) => onName(e.target.value)}
      />
      {/* THE RULE, AND THEN HOW TO GET THERE FROM A PAGE YOU ARE LOOKING AT —
          both, on the owner's instruction. The rule alone leaves a reader holding
          a full address with nothing telling them which part of it to keep, and
          the example alone is a fact about one person rather than about the id
          space. The rule turns red when what is typed is not one of these,
          because the ✓'s reason is under a press and this is under the eye. */}
      {row ? (
        <p className="microcopy" style={{ color: wrong ? 'var(--error)' : 'var(--faint)' }}>{t(row[3])}</p>
      ) : null}
      {rule.example ? (
        <p className="microcopy work-link-url" style={{ color: 'var(--faint)' }}>
          <MonoLabel>{t('identity.link.id.example.label')}</MonoLabel>
          {' '}
          {t(rule.example)}
        </p>
      ) : null}
      {/* The address, as it will be stored. Never truncated — it is a name of a
          sort — so it wraps, which is what .work-link-url already does. */}
      {url ? <p className="microcopy work-link-url" style={{ color: 'var(--soft)' }}>{url}</p> : null}
    </form>
  )
}

function useRecord(path) {
  const [data, setData] = useState(null)
  const [err, setErr] = useState('')
  // A load after the first is a load after a change (every edit, portrait, signature and merge on
  // these panels ends in one), so a person's record raises the signal the lists under it listen for.
  const loaded = useRef(false)
  const load = useCallback(async () => {
    const r = await json('GET', path)
    if (r.ok) {
      setData(r.data)
      if (loaded.current && path.startsWith('/people/')) peopleChanged()
      loaded.current = true
    } else setErr(errText(r))
  }, [path])
  useEffect(() => {
    load()
  }, [load])
  return { data, err, setErr, load }
}

// ---- the person ------------------------------------------------------------

// Portrait — the record's own face, and the one control that changes it.
//
// A PERSON ID BUYS THE TOP OF THE LADDER. With it the server can reach whatever
// supplier this person is pinned to — and, failing that, the TheTVDB person id a
// cast fetch already stored against their name — instead of handing the name to a
// search engine.
function Portrait({ person, busy, onPicked, onClear }) {
  const { faceButton, pictureEditor } = usePicturePicker({
    face: person.image_path ? personImgURL(person.image_path) : '',
    faceName: person.name,
    label: t('identity.person.portrait.aria', { name: person.name }),
    urlLabel: t('identity.person.portrait.url.aria', { name: person.name }),
    busy,
    onPicked,
    fallbackQuery: person.name,
    search: () => ({ kind: 'portrait', name: person.name, person_id: person.id }),
  })
  return (
    <div style={FIELDS}>
      <div className="flex flex-wrap items-center gap-3">
        {faceButton}
        {/* NO LABEL ON THE PORTRAIT — handoff §1.4. A round face with its picture
            verbs under a panel titled with the person's name does not need the
            word "Photograph"; a cover keeps its label because it sits among eleven
            other named fields and this does not. */}
        <div className="flex flex-col gap-1">
          {person.image_path ? (
            <button type="button" className="tp-link" style={{ fontSize: 'var(--type-ui-12)', color: 'var(--error)' }} disabled={busy} onClick={onClear}>
              {t('identity.person.portrait.clear.label')}
            </button>
          ) : (
            <span className="microcopy" style={{ color: 'var(--faint)' }}>{t('identity.person.portrait.none')}</span>
          )}
        </div>
      </div>
      {pictureEditor}
    </div>
  )
}

// A FACT THAT IS A DATE, and the two that are. The single-field picker below is
// generic over any column, which is how born and died came to be free text on
// this screen while the person FORM was validating and normalising them — two
// controls for one column, behaving differently, which is the thing the repo
// forbids outright. It is the same normalisation, called from the one place that
// still was not doing it.
const DATE_FACTS = new Set(['born', 'died'])

const factValue = (key, raw, stored = '') => {
  if (!DATE_FACTS.has(key)) return raw
  // UNCHANGED MEANS UNTOUCHED: what is stored is sent back exactly, however it was
  // written ("10/11/1938", "Third Age 2968"). A changed one has been through the
  // date field, which cannot produce anything it could not read.
  if (raw === factSeed(key, stored)) return stored
  const read = readDate(raw, LIFE_DATE)
  // Born and died have no circa column, so "c. " at the front of the value is the
  // only place the estimate can be kept.
  return (read.circa ? 'c. ' : '') + read.value
}

const factSeed = (key, stored) => (DATE_FACTS.has(key) ? partialDateInputValue(stored) : stored)

function PersonBody({ stack, id, work, onOpenWork: given = null }) {
  // THE SHELL'S DOOR, read rather than demanded. See personOpen.jsx's `WorkDoor`:
  // as a prop this was passed by none of the app's callers, so every tile below
  // said it could not be opened. FIRST, ahead of every other hook and every early
  // return, because a hook that moves is a hook that renders a different number
  // of them on the second pass.
  const onOpenWork = useWorkDoor(given)
  const { data, err, setErr, load } = useRecord(`/people/id/${id}`)
  // Same disclosure as the character screen, for the same reason. See there.
  const [form, setForm] = useState(null)
  const [busy, setBusy] = useState(false)
  const [linkDialog, setLinkDialog] = useState(false)
  // The one-field sheet a row opens — the shape the local character sheet has
  // used since 3.1, and what replaces the form this screen used to carry under
  // its own rows. null = closed.
  const [picker, setPicker] = useState(null)
  const [merging, setMerging] = useState(false)
  // Which person this record is, where the name alone does not settle it.
  const chooser = usePersonChooser({ onClosed: load })
  const [asking, setAsking] = useState(false)

  useEffect(() => {
    if (!data) return
    setForm({
      name: data.name || '',
      sort_name: data.sort_name || '',
      born: data.born || '',
      died: data.died || '',
      // The pack's screen shows the links as a pill strip, and there was nowhere
      // to type one: the panel drew ProviderChips off the same column read-only.
      links: data.links || '',
      // THE ONE FIELD THIS FORM HAD NOTHING FOR, and it stopped being a small gap
      // the moment every credit in the app started opening this panel: `bio` is
      // stored, served, printed by `PersonModal`, and accepted by
      // `PUT /people/id/{id}` — and the only editor for it was on the older panel,
      // which is now reachable from one screen. So a fact the app holds became a
      // fact the app could show and not change.
      bio: data.bio || '',
      note: data.note || '',
    })
  }, [data, work])

  // ── LOOK THE PERSON UP, ONCE, WHEN THE PANEL FIRST SEES THEM ────────────────
  //
  // THIS IS THE ADAM SMITH BUG. The owner, over a person's panel: "It can't even
  // look up adam smith!" — and the cause was not the lookup. `POST /people/portrait`
  // pins a person to a stable identity and stores their photo and reference links,
  // and it was called from exactly one place in the whole app: `PersonModal`, on
  // mount, whenever a person had no photo or no bio. This panel — the surface that
  // replaced it, and the one every credit in the app now opens — never called it at
  // all. A person opened here was therefore never looked up, for any role.
  //
  // GATED ON WHAT IS MISSING, NOT ON HAVING RUN. The bio needs the one provider
  // call inside the portrait fetch, so a person with a photo and no bio still wants
  // it; the server's upsert fills an empty bio and never overwrites a set one, so
  // re-running is safe. `enriched` stops it firing twice for one open — the record
  // reloads after a successful fetch, and without the ref that reload would ask
  // again.
  const enriched = useRef(false)
  useEffect(() => {
    if (!data || enriched.current) return
    // A question about who this is, asked or answered "None of these", is not
    // looked up again by opening the record.
    if (data.choice || (data.image_path && data.bio)) return
    enriched.current = true
    ;(async () => {
      const r = await json('POST', '/people/portrait', { kind: (data.kinds || [])[0] || 'author', name: data.name })
      // BEST-EFFORT, AND SILENT ON A MISS. A provider that does not know this
      // person is the ordinary case, not an error to put on the screen: the manual
      // photo field and the paste-a-link box are both right there, and a red line
      // over them saying a lookup found nothing would be the panel complaining
      // about a question the reader never asked.
      if (r.ok && (r.data?.person || r.data?.links)) load()
    })()
  }, [data, load])

  // THE SAME THREE VERBS ON THE PERSON'S CARD. `Portrait` below already builds a
  // picker for the panel's own form; this is the RECORD card's, which had one
  // control — "remove the picture" — and no way to put one there. The fourth verb
  // is absent by the pack's own rule: `s.scope === 'person' ? [] : [...]`, because
  // a person IS the identity and there is no wider scope to set a picture for.
  //
  // ABOVE THE EARLY RETURNS, and that is the rules of hooks rather than tidiness.
  // Placed below them this hook ran on a loaded render and not on a loading or a
  // failed one, which is a different hook count between two renders of one
  // component — React throws over the whole panel and the reader gets a blank
  // screen. `data` is null until the record lands, so every read of it is
  // optional; the handlers are reached through arrows because they are `const`
  // declarations further down and naming one directly here would read it before
  // it exists.
  const personPicture = usePicturePicker({
    face: data?.image_path ? personImgURL(data.image_path) : '',
    faceName: data?.name || '',
    label: t('identity.person.portrait.aria', { name: data?.name || '' }),
    urlLabel: t('identity.person.portrait.url.aria', { name: data?.name || '' }),
    busy,
    named: true,
    onPicked: (url, source) => setPortrait(url, source),
    onUpload: (file) => uploadPortrait(file),
    fallbackQuery: data?.name || '',
    search: () => ({ kind: 'portrait', name: data?.name || '', person_id: id }),
  })

  // ONLY WHERE THERE IS NOTHING TO SHOW. A lookup that failed is a line above the record, not
  // a reason to take the record away.
  if (err && !data) return <ErrorText>{err}</ErrorText>
  if (!data || !form) return <EmptyState>{t('common.state.loading')}</EmptyState>

  // A STUDIO, A COMPANY OR A PERSON, decided once and read below — the headings,
  // the founded/born rows, and the id spaces the link popup offers. Derived from
  // the record's own credit ROWS rather than passed in, because a `people` row
  // does not carry a kind: what it IS is what the library credits it as.
  //
  // THE ROWS AND NOT THEIR ROLES. This read `.map(c => c.role)` and got a studio
  // wrong every time: a studio's role is `director`, since movies.director holds
  // both facts and only media_type separates them. `data.kinds` looks like the
  // better source and is worse — person_kinds is empty for a record a credit sync
  // created, which is every studio and publisher in a seeded library.
  const noun = organisationNoun(data.credits || [])
  const org = noun !== 'person'

  const save = async (over = null) => {
    setBusy(true)
    const r = await json('PUT', `/people/id/${id}`, over || form)
    setBusy(false)
    if (!r.ok) { setErr(errText(r)); return false }
    toast(t('identity.person.saved'))
    load()
    return true
  }

  // ONE FIELD, IN A SHEET THE ROW OPENS — the local sheet's shape since 3.1, and
  // what replaces the form this screen used to carry under its rows. `rows`
  // makes a textarea; `required` is the name, because a record with no name is a
  // record nobody can find again.
  // THE PANEL GETS OUT OF THE WAY BEFORE THE SHELL MOVES — see `leaveTo`.
  // `onOpenWork` changes the tab and the detail UNDERNEATH this panel, which is
  // still a fixed overlay on top of them: the reader presses a cover, the sheet
  // that asked what they meant closes, and they are looking at this screen again
  // over a screen they cannot see. "the Anand pill still does not open", three
  // times, for a press that was wired the whole way.
  const goToWork = (kind, workId) => {
    if (!onOpenWork) return
    if (stack?.leaveTo) stack.leaveTo(() => onOpenWork(kind, workId))
    else onOpenWork(kind, workId)
  }

  const openPersonFact = (key, label, { rows = 0, required = false } = {}) => setPicker({
    id: `person-${key}`,
    title: label,
    saveTip: t('identity.picker.save.tip'),
    fields: [{ key, label, value: factSeed(key, data?.[key] || ''), rows, required, date: DATE_FACTS.has(key) ? LIFE_DATE : null }],
    save: async (d) => {
      if (await save({ ...form, [key]: factValue(key, d[key] ?? '', data?.[key] || '') })) setPicker(null)
    },
  })

  // THE PICTURE SAVES ON ITS OWN, unlike the fields below it. A reader who picks a
  // face out of a strip has finished an act; making them find Save afterwards is
  // the difference between choosing a portrait and filling in a form, and it is
  // also how the character page and the cast row already behave.
  const uploadPortrait = async (file) => {
    setBusy(true)
    const body = new FormData()
    body.append('file', file)
    const r = await uploadWithProgress(`/people/id/${id}/portrait`, body)
    setBusy(false)
    if (!r.ok) return setErr(errText(r, t('error.upload.generic')))
    setErr('')
    load()
  }

  // `source`: the supplier a picture from the strip came from, so the portrait
  // is credited to it; a pasted address sends none and is the reader's.
  const setPortrait = async (url, source) => {
    setBusy(true)
    const r = await json('PUT', `/people/id/${id}`, url ? { image_url: url, ...(source ? { image_source: source } : {}) } : { clear_image: true })
    setBusy(false)
    if (!r.ok) return setErr(errText(r))
    setErr('')
    load()
  }

  // WHERE ONE ROLE TILE GOES, factored out because the choose sheet opens the
  // same door from a list. Where the cast row points at no character record there
  // is nothing to open, so it opens that work's credit instead.
  const roleDoor = (a) => (a.character_id
    ? characterPanel(stack, {
      id: a.character_id,
      name: a.character,
      onOpenWork,
      work: { kind: a.kind, id: a.work_id, title: a.work_title, media_type: a.media_type, castId: a.cast_id },
    })
    : personPanel(stack, { id, name: data?.name || '', work: { kind: a.kind, id: a.work_id, title: a.work_title, role: 'performer' } }))

  // NOTHING WRITES credit_as FROM HERE ANY MORE, and that is a capability the app
  // has lost rather than moved — recorded here because a deleted handler leaves
  // no other trace. `PUT /credits` (handleCreditAs) is still the server's route
  // and `work_person.credit_as` is still the column a work prints a name from;
  // the only UI that ever set it was the person's per-work scope, which the
  // owner's ruling retires ("people is always global"). The cast list is not a
  // substitute: it edits work_CAST — characters and performers — and credit_as
  // lives on work_PERSON. So this needs a home, and the two candidates are the
  // work's own credit list and the tile on the person's record that already
  // prints "as Harry". It is the owner's call, not a thing to guess at.

  // ASKED AFRESH, for a record that is the wrong person: the sources are searched
  // again and the chooser opens with what they said today.
  const askWho = async () => {
    setAsking(true)
    const r = await json('POST', `/people/id/${id}/choices`)
    setAsking(false)
    if (!r.ok) return setErr(errText(r))
    setErr('')
    chooser.open(r.data.id, r.data)
    load()
  }

  // APPENDED TO THE FREE-TEXT FIELD, not written to a column of its own. `links`
  // has been one whitespace-separated list since the table had the column, and
  // parseLinks reads it that way — so a link built from an id and a link pasted
  // by hand are the same kind of thing, and the pills below cannot tell them
  // apart. Which is the point: the popup is a typing aid, not a second store.
  // `linkLine`, NOT a bare url: it is the ONE writer of a stored link, so this
  // screen and the work's ＋ cannot disagree about what a named link looks like
  // in the field they both read.
  // ONE WRITER FOR BOTH ＋s — see useLinkAdder. Only the endpoint is this
  // screen's own.
  const linkAdder = useLinkAdder({ form, setBusy, setErr, setDialog: setLinkDialog, load })
  const addProviderLink = linkAdder(`/people/id/${id}`)

  // SPLIT IS NOT UNDO AND THE TOAST SAYS SO. It hands back a record with the name;
  // the works stay with this one, because the schema does not remember which of
  // them was credited to the record that got folded in. Saying that in the toast
  // is cheaper than a reader discovering it by counting books.
  const splitAlias = async (alias) => {
    const r = await json('POST', `/people/id/${id}/split`, { alias })
    if (!r.ok) return setErr(errText(r))
    toast(t('identity.alias.split.done', { alias }))
    load()
  }

  // ---- people-global, and it is the ONLY person screen ---------------------
  //
  // A PERSON IS ALWAYS GLOBAL — the owner's ruling. A `work` handed in here is
  // ignored rather than honoured: a person is one record however many works
  // credit them, and the place to change what one work PRINTS is that work's own
  // cast list, which is the screen that holds the row. Every credit is a tile on
  // the strip below and each already says "as Harry".
    return (
      <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1fr)', gap: 'calc(var(--row) * 1.6)' }}>
        <ErrorText>{err}</ErrorText>
        <PersonGlobal
          record={data}
          credits={data.credits || []}
          roles={data.roles || []}
          noun={noun}
          // WHAT THEY DO BEFORE HOW MUCH OF IT, which is the pack's crumb —
          // "performer · author · 3 works". `roles` is what they PLAYED (cast
          // rows, so its `kind` is the shelf and not a role name, which is the
          // trap here); `credits` is what they MADE, and its `role` is the noun.
          kinds={[
            // `unit.role.actor` AND NOT A NEW "performer" NOUN. The pack's crumb
            // says "performer"; the app's own vocabulary — work_person.role, the
            // unit.role.* family, every cast screen — says actor, and one thing
            // with two names in one interface is the glossary's whole complaint.
            ...((data.roles || []).length ? [t('unit.role.actor', { count: 1 })] : []),
            // creditKind, not `.role`: a game's studio is filed under `director`.
            ...[...new Set((data.credits || []).map(creditKind))].map((r) => t(`unit.role.${r}`, { count: 1 })),
          ]}
          portrait={data.image_path ? personImgURL(data.image_path) : ''}
          portraitActions={
            <>
              {personPicture.verbs}
              {data.image_path ? (
                <GhostButton className="cs-verb" onClick={() => setPortrait('')} disabled={busy}>
                  {t('identity.person.portrait.clear.label')}
                </GhostButton>
              ) : null}
            </>
          }
          portraitEditor={personPicture.pictureEditor}
          // A COMPANY SIGNED NOTHING, so a studio's record has no slot.
          signature={org ? null : (
            <SignatureSlot
              id={id}
              name={data.name}
              path={data.signature_path || ''}
              busy={busy}
              onChanged={load}
              onError={setErr}
              onChoice={chooser.offer}
            />
          )}
          which={(
            <div className="choice-door">
              {data.choice ? (
                <>
                  <p className="microcopy">
                    {t(data.choice.state === 'none' ? 'people.choice.panel.none'
                      : org ? 'people.choice.panel.waiting-company' : 'people.choice.panel.waiting')}
                  </p>
                  <GhostButton type="button" onClick={() => chooser.open(data.choice.id)}>
                    {t(data.choice.state === 'none' ? 'people.choice.reopen'
                      : org ? 'people.choice.panel.choose-company' : 'people.choice.panel.choose')}
                  </GhostButton>
                </>
              ) : (
                <GhostButton type="button" onClick={askWho} disabled={asking}>
                  {t(asking ? 'people.choice.asking'
                    : org ? 'people.choice.not-this-company.label' : 'people.choice.not-this.label')}
                </GhostButton>
              )}
            </div>
          )}
          onNames={() => setPicker(recordNamesPicker({
            table: 'people', id, name: data.name, aliases: data.aliases,
            setPicker, setErr, load,
          }))}
          onSort={() => openPersonFact('sort_name', t('identity.field.sort'))}
          onBorn={() => openPersonFact('born', org ? t('people.form.founded.label') : t('identity.field.born'))}
          onDied={() => openPersonFact('died', org ? t('people.form.closed.label') : t('identity.field.died'))}
          onBio={() => openPersonFact('bio', t('common.field.bio.label'), { rows: 5 })}
          onNote={() => openPersonFact('note', t('identity.field.note'), { rows: 3 })}
          onLinkAdd={() => setLinkDialog(true)}
          // THE WORK, NOT THE PERSON AGAIN. See usePersonOpener for what this
          // used to do and why the press produced a copy of the screen it was
          // pressed on. Null where no screen threaded a door, and the tile then
          // says it cannot be opened rather than pretending.
          onOpenWork={onOpenWork ? (c) => goToWork(c.kind, c.work_id) : null}
          // A ROLE TILE OPENS THE CHARACTER — the owner's ruling read in the
          // direction a reader travels.
          //
          // UNLESS THE WORK HOLDS MORE THAN ONE THING, which is the pack's own
          // reason for the choose sheet: a performer with two roles in one film,
          // or one who also made it, has two things behind that cover, and
          // picking either silently means opening the wrong one. Asked only where
          // there IS a choice — one role behind a tile still just opens.
          onOpenRole={(a) => {
            const onThis = (r) => r.kind === a.kind && r.work_id === a.work_id
            // One entry a character: a dub is a second cast row for the same one.
            const sameWork = [...new Map((data.roles || []).filter(onThis)
              .map((r) => [r.character_id || r.character, r])).values()]
            const credited = !!onOpenWork && (data.credits || []).some(onThis)
            if (sameWork.length < 2 && !credited) return stack.push(roleDoor(a))
            // A PANEL AND NOT A POPUP, because every row navigates: see choosePanel.
            return stack.push(choosePanel(stack, {
              title: a.work_title,
              hint: t('identity.choose.roles.hint'),
              options: [
                ...(onOpenWork ? [{
                  key: 'work',
                  label: a.work_title,
                  sub: t('identity.choose.work.sub'),
                  icon: <NavIcon name={GLYPH_NAME[mediumOf(a)] || 'movies'} />,
                  onPick: () => goToWork(a.kind, a.work_id),
                }] : []),
                ...sameWork.map((r) => ({
                  key: `r${r.cast_id}`,
                  label: r.character || t('identity.credit.unnamed'),
                  sub: t('identity.choose.role.sub'),
                  face: r.image || '',
                  onPick: () => stack.open(roleDoor(r)),
                })),
              ],
            }))
          }}
          onMerge={() => setMerging(true)}
        >
          {/* NO QUOTE LIST HERE EITHER, and for the same reason it left the
              character's: the pack's people-global is the person, their links,
              their works and the two acts that end the screen
              (`character-popup.dc.html:1109-1168`), and a list of lines is none of
              those. Search is where a list of quotes belongs. */}
          {/* WHERE SPLIT LIVES, and it no longer hangs off the pencil. That pencil
              toggled this block at the FOOT of the sheet — far below the row that
              opened it — which is why the row read as doing nothing, and it could
              not change the name in any case. The names are one field now; these
              chips carry the one verb that has nowhere to be in a textarea, and
              they draw only when there is a spelling to split. */}
          {(data.aliases || []).length ? (
            <div className="cs-inset">
              <MonoLabel>{t('identity.alias.title')}</MonoLabel>
              <p className="microcopy" style={{ color: 'var(--soft)' }}>{t('identity.alias.body')}</p>
              <AliasRow aliases={data.aliases} onSplit={splitAlias} />
            </div>
          ) : null}
          {/* ONE EDITOR, NOT TWO. This screen drew the pack's rows — Name, Sort
              name, Born, the links — AND, underneath them, a form carrying the
              same six fields again, plus a SECOND picture block under the one in
              the header. Every fact on the record was on screen twice, and the
              rows "edited" by scrolling you down to their twin. §3.1 of the audit
              fixed exactly this on the local sheet; the two global sheets kept
              the shape, and were merely doubled rather than broken, which is why
              nobody had looked at them.

              A row opens a sheet carrying its one field now, the way the local
              sheet's rows have since 3.1 — so the row IS the editor's door and
              the screen states each fact once. */}
          {/* BEHIND ITS ROW, not beside it. This block sat inline at the foot of
              the screen AND the section above offered "Merge with another
              person" as a row — two doors to one act, and the row's was
              `focusField('person-merge')`, which scrolled you down to the other
              one. The same "a row states a value, pressing it opens the editor"
              rule the fields follow, applied to the one control that was still
              exempt. */}
          {merging ? (
            <MergeSheet
              into={data}
              noun={noun}
              onClose={() => setMerging(false)}
              onMerged={() => { setMerging(false); load() }}
              onError={setErr}
            />
          ) : null}
        </PersonGlobal>
        {/* KEYED ON THE SPEC so a new question is a new instance — see FieldPicker's
            header for why seeding the draft in an effect flashes an armed tick. */}
        {picker ? (
          <FieldPicker
            key={picker.id}
            spec={picker}
            busy={busy}
            onClose={() => setPicker(null)}
            onSave={picker.save}
          />
        ) : null}
        <ProviderLinkDialog
          open={linkDialog}
          onClose={() => setLinkDialog(false)}
          onAdd={addProviderLink}
          busy={busy}
          // THE CREDITS DECIDE THE LIST. A studio or a publisher credited on a
          // game gets IGDB's company id space; an author gets IMDb, TMDB, TVDB and
          // the Amazon author page. Same source as `org` above, and the same
          // answer — one predicate, so the popup and the heading cannot disagree.
          credits={data.credits || []}
        />
        {chooser.node}
      </div>
    )

  // NO FALL-THROUGH HERE EITHER. A person is on a work or they are not, and the
  // two branches above are those two answers — the three-scope presentation that
  // stood here repeated the record's own fields inside a work, which is the
  // confusion the credit spelling exists to prevent.
}

// ---- the character ---------------------------------------------------------
//
// THE COMPLETE CHARACTER DESTINATION, which is the owner's own word for it: "this
// is the complete character metadata destination". Everything a character record
// can be changed from is here and nowhere else — the works they are in, the
// performer on each, the picture each work holds of them, which of those pictures
// IS them, the spellings that find them, and the merge that folds a duplicate in.
//
// WHY IT IS A GRID OF CARDS AND NOT A LIST OF TITLES. The appearances used to be
// one line per work: a bold title and, if there was one, a performer's name. That
// is a list a reader has to READ, and it hid the two facts the screen exists to
// show — that a work holds a picture of this character, and that the picture might
// be a different person's face. A shelf is recognised by its spines. So each
// appearance carries the WORK's cover and, over it, the character's own picture on
// that work, which makes "eight Harry Potters, and four of them have Dobby's
// face" a thing you see rather than a thing you audit.
//
// THE THREE ACTS ON A CARD ARE DELIBERATELY DIFFERENT WEIGHTS. Changing the
// picture is reversible and unremarkable. Promoting one to the record is a
// judgement and says so. Taking the work off is refused while its quotes still
// name the character — see character_works.go — and the refusal opens the dialog
// that offers the two ways forward.

function CharacterBody({ stack, id, work, onSearch: givenSearch = null, onOpenWork: given = null }) {
  // See PersonBody above, and personOpen.jsx's `WorkDoor` for why this is read
  // from the shell rather than threaded through every screen that opens a panel.
  const onOpenWork = useWorkDoor(given)
  // AND THE SEARCH DOOR FOR THE SAME REASON, and it had the same fate: not one
  // caller in the app passed `onSearch`, so the pack's two pressable counts were
  // live buttons with no handler on every route into this screen.
  const onSearch = useSearchDoor(givenSearch)
  const [linkDialog, setLinkDialog] = useState(false)
  const { data, err, setErr, load } = useRecord(`/characters/${id}`)
  // THE PACK'S TWO COUNTS, from the route that has served them since it was
  // written and that nothing had ever called. /whos-in-it answers per cast row —
  // how many of this character's lines this work holds, and how many distinct
  // places in it they speak from — which is exactly the pair the local sheet
  // prints and a question the character record cannot answer, because it is a
  // fact about one work.
  const [counts, setCounts] = useState(null)
  const [form, setForm] = useState(null)
  const [busy, setBusy] = useState(false)
  // WHOSE NOTE THE NOTE BOX IS, because the note is the one field on this form
  // that belongs to a CREDIT rather than to the casting the sheet is about. A
  // character billed twice on one work — the case 0063 re-cut its pair index for
  // — has a note per credit, and null means "the sheet's own".
  const [noteCredit, setNoteCredit] = useState(null)
  // The pack's one sheet, as a spec. null = closed. See the picker block below.
  const [picker, setPicker] = useState(null)
  // Merge, behind its row — see MergeSheet.
  const [merging, setMerging] = useState(false)
  // The works picker, behind the strip's own add tile — see AddWork.
  const [adding, setAdding] = useState(false)
  // The removal a work refused, with the number of quotes standing in its way.
  const [drop, setDrop] = useState(null)
  // THE ONE PRESS ON A LOCAL SHEET WHOSE EFFECT LEAVES THE WORK, so it asks
  // first — the pack draws the verb dashed and in the danger colour and hangs its
  // own confirmation off it (`character-popup.dc.html:1265-1274`). Every other
  // verb on that strip changes one work's picture and is undone by choosing
  // another; this one changes what the character looks like on every work that has
  // not set its own, and the reader cannot see those works from here to know what
  // they just changed. Holding the appearance rather than a boolean because the
  // body names the work it came from.
  const [promoteAsk, setPromoteAsk] = useState(null)
  // THE NAME ROW IS A DISPLAY AND ITS EDITOR IS BEHIND IT, which is the pack's
  // model for every row it draws. It is also the only way the two can coexist:
  // the row lists every spelling as its second line, so an always-open chip list
  // under it printed each alias twice and a reader had to work out whether the
  // two lists were the same thing.
  // THE PACK'S CHOOSE SHEET, which the strip's tiles open. This was a disclosure
  // holding an inline card, and the card's own comment set the condition for its
  // retirement: "every per-work act — this work's picture, promoting it to the
  // record, taking the character off the work — belongs to char-book / char-film
  // / char-game, which are the local screens and are not built yet." They are,
  // and the sheet reaches them. null = closed.
  const [choose, setChoose] = useState(null)

  useEffect(() => {
    if (!data) return
    setForm({
      name: data.name || '',
      sort_name: data.sort_name || '',
      // 0063's column, and the record's links, which the pack's screen shows as a
      // row and a pill strip — both were already served and neither had a field.
      born: data.born || '',
      links: data.links || '',
      description: data.description || '',
      note: data.note || '',
    })
  }, [data])

  const save = async (over = null) => {
    setBusy(true)
    const r = await json('PUT', `/characters/${id}`, over || form)
    setBusy(false)
    if (!r.ok) { setErr(errText(r)); return false }
    toast(t('identity.character.saved'))
    load()
    return true
  }

  // ONE FIELD, IN A SHEET THE ROW OPENS — the same shape `PersonBody` took one
  // commit earlier and the local sheet has had since 3.1. What it replaces is a
  // form carrying all six fields under rows that already stated them, with the
  // rows "editing" by scrolling you down to their twin.
  // THE PANEL GETS OUT OF THE WAY BEFORE THE SHELL MOVES — see `leaveTo`.
  // `onOpenWork` changes the tab and the detail UNDERNEATH this panel, which is
  // still a fixed overlay on top of them: the reader presses a cover, the sheet
  // that asked what they meant closes, and they are looking at this screen again
  // over a screen they cannot see. "the Anand pill still does not open", three
  // times, for a press that was wired the whole way.
  const goToWork = (kind, workId) => {
    if (!onOpenWork) return
    if (stack?.leaveTo) stack.leaveTo(() => onOpenWork(kind, workId))
    else onOpenWork(kind, workId)
  }

  const openCharFact = (key, label, { rows = 0, required = false } = {}) => setPicker({
    id: `char-${key}`,
    title: label,
    saveTip: t('identity.picker.save.tip'),
    fields: [{ key, label, value: factSeed(key, data?.[key] || ''), rows, required, date: DATE_FACTS.has(key) ? LIFE_DATE : null }],
    save: async (d) => {
      if (await save({ ...form, [key]: factValue(key, d[key] ?? '', data?.[key] || '') })) setPicker(null)
    },
  })
  // SPLIT REACHES THE CHARACTER TABLE TOO, and always could — 0056 shipped
  // `/characters/{id}/split` beside the person one and only the person panel ever
  // offered it. A reader who merged two Wolands by mistake had a way back on one
  // of the two tables.
  const splitAlias = async (alias) => {
    const r = await json('POST', `/characters/${id}/split`, { alias })
    if (!r.ok) return setErr(errText(r))
    toast(t('identity.alias.split.done', { alias }))
    load()
  }

  // WHAT THIS CHARACTER IS ON ONE WORK, which is the finer grain 0056 built the
  // columns for and nothing had ever written. A character legitimately has a
  // different name on each work — Woland is "the professor" in one chapter and
  // "Messire" in another, and a film bills a role differently from the novel — and
  // a different description too. Both are per-row and neither touches the record.
  const saveAppearance = async (a, fields) => {
    setBusy(true)
    const r = await json('PUT', `/cast/${a.cast_id}`, {
      character: fields.character,
      // A BOOK IS REFUSED AN ACTOR rather than quietly cleared (0047's line, which
      // the API follows), so the field is absent for one — not empty.
      ...(a.kind === 'book' ? {} : { actor: fields.actor }),
      description: fields.description,
      // THE PACK'S LOCAL FACTS, sent only when the caller has them. The cast
      // editor has accepted all six since 0063 and this panel never offered
      // them; `undefined` is left out of the body, so the older callers here
      // (the local sheet's own rows) still send exactly what they always did.
      ...(fields.part === undefined ? {} : { part: fields.part }),
      ...(fields.first_appears === undefined ? {} : { first_appears: fields.first_appears }),
      ...(fields.age_here === undefined ? {} : { age_here: fields.age_here }),
      ...(fields.credit_note === undefined ? {} : { credit_note: fields.credit_note }),
      ...(fields.credit_lang === undefined ? {} : { credit_lang: fields.credit_lang }),
      ...(fields.aliases === undefined ? {} : { aliases: fields.aliases }),
    })
    setBusy(false)
    if (!r.ok) {
      setErr(errText(r))
      return false
    }
    setErr('')
    load()
    return true
  }

  // A picture for ONE work, fetched and stored against that work's cast row. The
  // record's own picture is a separate act — see promote.
  // The character side of the same verb — see PersonBody's for why it appends to
  // the free-text field rather than writing a column.
  // ONE WRITER FOR BOTH ＋s — see useLinkAdder. Only the endpoint is this
  // screen's own.
  const linkAdder = useLinkAdder({ form, setBusy, setErr, setDialog: setLinkDialog, load })
  const addProviderLink = linkAdder(`/characters/${id}`)

  const setWorkImage = async (castID, url, source) => {
    setBusy(true)
    const r = await json('POST', `/cast/${castID}/image`, url ? { image_url: url, ...(source ? { image_source: source } : {}) } : undefined)
    setBusy(false)
    if (!r.ok) return setErr(errText(r))
    setErr('')
    load()
  }
  // THE UPLOAD HALF OF THE PACK'S THIRD VERB, shared by both scopes of this
  // panel: the work's own picture and the identity's are two routes and one
  // shape. `uploadWithProgress` rather than `json` because a picture is a
  // multipart body and `json` sends JSON — the same call every other upload in
  // this app makes.
  const uploadPicture = async (path, file) => {
    setBusy(true)
    const form = new FormData()
    form.append('file', file)
    const r = await uploadWithProgress(path, form)
    setBusy(false)
    if (!r.ok) return setErr(errText(r, t('error.upload.generic')))
    setErr('')
    load()
  }
  // A PASTED ADDRESS FOR THE RECORD ITSELF, which `PUT /characters/{id}/image`
  // grew for this: `promote` sends a cast_id and points the record at a picture
  // one of its works already holds, and that is the ordinary path — but a reader
  // with a picture of the character that none of their works has could not use it
  // at all before.
  const setRecordImage = async (url, source) => {
    setBusy(true)
    const r = await json('PUT', `/characters/${id}/image`, { image_url: url, ...(source ? { image_source: source } : {}) })
    setBusy(false)
    if (!r.ok) return setErr(errText(r))
    setErr('')
    load()
  }
  const promote = async (castID, title) => {
    setBusy(true)
    const r = await json('PUT', `/characters/${id}/image`, castID ? { cast_id: castID } : { path: '' })
    setBusy(false)
    if (!r.ok) return setErr(errText(r))
    setErr('')
    toast(castID ? t('identity.character.promote.done', { title }) : t('identity.character.promote.cleared'))
    load()
  }
  // The plain removal, and the one that has answered for the quotes. A 409 is not
  // an error here — it is the question — so it opens the dialog instead of
  // printing a failure the reader can do nothing with.
  const removeWork = async (a, quotes = '') => {
    setBusy(true)
    const r = await json('DELETE', `/characters/${id}/works/${a.cast_id}${quotes}`)
    setBusy(false)
    if (r.status === 409) {
      setDrop({ appearance: a, quotes: r.data?.quotes || 0 })
      return
    }
    if (!r.ok) return setErr(errText(r))
    setErr('')
    setDrop(null)
    toast(t('identity.character.works.remove.done', { title: a.work_title }))
    load()
  }
  // OPENING THE WORK CHOOSER, AS ONE FUNCTION BOTH SHEETS REACH. It was written
  // inline on the global sheet's works strip, and the local sheet is the second
  // caller — so the repo's directive applies: "A control drawn by one component
  // on two screens has ONE behaviour, and it lives in one function that both
  // screens call — not in a line each, which is how one of them goes on being
  // right while the other quietly stops." The chooser itself is already outside
  // both sheets, so it serves either without moving.
  const openAddWork = () => setAdding(true)

  const addWork = async (work, actor = '') => {
    setBusy(true)
    const r = await json('POST', `/characters/${id}/works`, {
      kind: work.kind, work_id: work.id, ...(actor ? { actor } : {}),
    })
    setBusy(false)
    if (!r.ok) return setErr(errText(r))
    setErr('')
    toast(t('identity.character.works.add.done', { title: work.title }))
    load()
  }

  // NO EARLY RETURN ABOVE THE REMAINING HOOKS. There was one here — `if (err &&
  // !data) return <ErrorText/>` — and three hooks below it: the two pickers and
  // the /whos-in-it effect. A load that FAILS goes render-1 (no data, no error,
  // every hook runs) → render-2 (an error, still no data, return before the
  // hooks), which is fewer hooks than the render before it, and React throws
  // "Rendered more hooks than during the previous render" over the whole panel.
  // So the reader who most needs to be told what went wrong got a blank screen
  // instead. The error now renders BELOW, beside the loading state, where every
  // hook has already run.
  const works = data?.appearances || []
  // THE APPEARANCE THE READER CAME IN THROUGH, when they came in through one.
  //
  // A character record is a library-wide thing and this panel has always drawn it
  // that way: one grid of every work, in whatever order the query returned. That
  // is the right shape from the metadata console, where the question is "who is
  // this". It is the wrong shape from a film's cast list, where the reader has
  // already said which work they mean and the card they want is one of eight.
  //
  // So the work they arrived from is lifted OUT of the grid and given the first
  // scope, and the grid below says "the others". Not a copy in both places: a card
  // that appears twice invites the reader to edit the wrong one, and the two edit
  // the same row.
  //
  // BY ROW FIRST, BY WORK ONLY AS A FALLBACK. The fallback is not dead code: a
  // caller may legitimately know the work and not the row — "this character, on
  // this film" from somewhere that never touched the cast table — and for the
  // overwhelmingly common case of one billing per work the two agree.
  const here = !work
    ? null
    : (work.castId && works.find((a) => a.cast_id === work.castId))
      || works.find((a) => a.kind === work.kind && a.work_id === work.id)
      || null
  const elsewhere = here ? works.filter((a) => a.cast_id !== here.cast_id) : works
  // WHICH OF THE FIVE SHEETS THIS IS, from the resolver rather than from a chain
  // of questions asked again per section. identityScope.js was written with the
  // local sheets in mind and nothing had imported it, so its answers — the
  // locator noun, whether there is a performer to pair with the part, whether a
  // dub can be credited — sat unused beside screens that needed them. It is live
  // from here: the sheets below read `scope.id`, and a new medium stays a row in
  // that table rather than a branch in this file.
  // RESOLVED FROM THE ROW, NOT FROM THE ARGUMENT, and that is what makes the six
  // scopes total. A caller can name a work the character has no cast row on —
  // stale data, or a row removed since the press — and keying the scope off
  // `work` alone called that a local sheet with nothing local to show. It is the
  // global record: the honest answer to "this character, on a work they are not
  // in" is the character.
  const scope = identityScope({ table: 'character', work: here ? { ...work, ...here } : null })

  // THE LOCAL SHEET'S PORTRAIT CONTROLS, hoisted here for the rules of hooks
  // rather than for tidiness: this component used to bail out on a missing record
  // before `here` was derived, so any hook that needs the cast row could only be
  // called from a child — which is why the per-work picture has always lived
  // inside the strip's inline card, which is retired. The pack's local sheet
  // puts the picture at the top of the
  // screen, so the row is derived first and the guard follows.
  //
  // AND THE LADDER IS FED, which is the half this call left out. `useCharacterPicture`
  // has resolved three rungs since it was written — this work's picture of the
  // role, then the RECORD's, then the performer's headshot — and this call handed
  // it the first rung only, so a character whose identity carries a portrait drew
  // a silhouette on every local sheet while the same character's global card drew
  // the picture. The owner reported it as two screens disagreeing about one fact.
  const localPicture = useCharacterPicture({
    row: here
      ? {
        id: here.cast_id,
        character: here.character,
        actor: here.actor,
        character_image_path: here.image,
        character_record_image: data.image_path || '',
      }
      : { id: 0, character: '', actor: '', character_image_path: '', character_record_image: '' },
    actor: here ? { name: here.actor || '', image_path: here.actor_image || '' } : null,
    // The performer is still handed over — the picture SEARCH needs their name
    // to find the role — but their headshot does not stand in for the
    // character's here. See useCharacterPicture.
    actorFace: false,
    workTitle: here?.work_title || '',
    mediaType: here?.media_type || '',
    busy,
    onImage: (url, source) => here && setWorkImage(here.cast_id, url, source),
    named: true,
    onUpload: here ? (file) => uploadPicture(`/cast/${here.cast_id}/image/upload`, file) : null,
  })

  // AND THE RECORD'S OWN PICTURE GETS THE SAME THREE VERBS. The pack draws the
  // media block on all five artboards and drops only the FOURTH verb on a global
  // one — `s.scope === 'global' || s.scope === 'person' ? [] : [['Set for the
  // identity', …]]` — because on the identity there is no wider scope to set it
  // for. Fetch, Upload and Paste URL are the same three everywhere, and the
  // global card had none of them: its only control was "clear their picture",
  // which is an undo for a thing there was no way to do from that screen.
  const globalPicture = usePicturePicker({
    face: data?.image_path ? coverImgURL(data.image_path) : '',
    faceName: data?.name || '',
    label: t('cast.picture.aria', { name: data?.name || '' }),
    urlLabel: t('cast.picture.url.aria', { name: data?.name || '' }),
    busy,
    named: true,
    onPicked: (url, source) => setRecordImage(url, source),
    onUpload: (file) => uploadPicture(`/characters/${id}/image/upload`, file),
    fallbackQuery: data?.name || '',
    // THE WORK THIS CHARACTER IS IN, WHICH THIS SENT NOTHING OF — and that is the
    // whole of "Itkovian yields zero hits".
    //
    // A name alone reaches the server with no title, no medium and no cast row,
    // and three things then go wrong at once. Every PINNED rung is skipped for
    // want of a work: Fandom cannot pick a wiki, TheTVDB has no role to look up.
    // The search sentence loses its subject — "Itkovian character in …" has no
    // "in". And the medium falls back to the server's default, which is `movie`,
    // so the one rung that does run asks Google for "Itkovian character movie":
    // a book character, searched for as a film that does not exist.
    //
    // THE RECORD ALREADY KNOWS. `appearances` is on the payload this sheet is
    // drawn from and carries the cast row, the work's title, its kind and its
    // media type — everything the ladder needs, thrown away at the last step.
    //
    // THE FIRST APPEARANCE, and that is a choice rather than an oversight: a
    // character in six works has six equally true answers and no screen has asked
    // which. The list is ordered by the work, so the first is stable; a reader who
    // wants a particular one opens that work's cast row, where the picker already
    // sends everything. What it must not do is send nothing.
    search: () => {
      const where = (data?.appearances || [])[0]
      return {
        kind: 'character',
        name: data?.name || '',
        title: where?.work_title || '',
        // A book's appearance leaves media_type empty because its `kind` says
        // everything — so the kind is what answers here, and only a screen work
        // has a finer noun to give.
        media_type: where ? (where.kind === 'book' ? 'book' : where.media_type || 'movie') : '',
        cast_id: where?.cast_id || 0,
      }
    },
  })

  // /whos-in-it, once per work, for the two counts the sheet prints. Guarded on
  // `here`: a global sheet has no work to ask about, and asking anyway would be a
  // request whose answer is discarded.
  useEffect(() => {
    if (!here) { setCounts(null); return }
    let alive = true
    const path = here.kind === 'book' ? 'books' : 'movies'
    json('GET', `/${path}/${here.work_id}/whos-in-it`).then((r) => {
      if (!alive || !r.ok) return
      const row = (r.data?.characters || []).find((c) => c.cast_id === here.cast_id)
      setCounts(row ? { quotes: row.quotes || 0, favourites: row.favourites || 0 } : { quotes: 0, favourites: 0 })
    })
    return () => { alive = false }
  }, [here?.cast_id, here?.work_id, here?.kind])

  if (err && !data) return <ErrorText>{err}</ErrorText>
  if (!data || !form) return <EmptyState>{t('common.state.loading')}</EmptyState>

  // ---- char-global, the pack's own screen ----------------------------------
  //
  // OPENED WITH NO WORK, this is `char-global` and it is drawn by the pack's
  // vocabulary in the pack's order — see identityGlobal.jsx for what moved and
  // for the departures. The three local scopes still wear the panel's older
  // presentation; they are the next increment, and the split is here rather than
  // inside the screen so neither has to carry the other's shape.
  //
  // EVERY HANDLER STAYS ABOVE THIS LINE. The screen fetches nothing and saves
  // nothing; it is handed finished functions, which is why it can be rendered
  // from a fixture in a test.
  // THE COUNTS ARE DOORS INTO SEARCH — the owner's instruction. Both cells land
  // on the same query, because both numbers are summaries of it: this character,
  // in this work. The chips are seeded rather than the text, so the reader can
  // widen by removing one instead of retyping.
  // THE COUNT IS A DOOR INTO SEARCH — the pack's own design, and the panel has to
  // get off the screen for the reader to see where it went: `onSearch` moves the
  // shell's tab UNDERNEATH this panel, which is a fixed overlay still on top of
  // it. Same fault and same fix as the work tile above; see `usePanelStack`'s
  // `leaveTo`.
  // ONE BUILDER FOR BOTH COUNTS, and the flag is the only difference. Written as
  // two functions they would drift the first time the chip list gained a field —
  // which is the "a control drawn twice has one behaviour" rule applied to a door.
  const quoteSearch = (extra = []) => !onSearch || !here ? undefined : () => {
    const go = () => onSearch(here.kind === 'book' ? 'annotations' : 'dialogues', [
      { field: 'character', value: here.character || data.name, label: here.character || data.name },
      { field: here.kind === 'book' ? 'book' : 'movie', value: here.work_title, label: here.work_title },
      ...extra,
    ])
    if (stack?.leaveTo) stack.leaveTo(go)
    else go()
  }
  const openQuoteSearch = quoteSearch()
  // `yes` IS ONE OF THE FLAG'S OWN WORDS — parseFacetFlag takes 1/true/yes/y/on,
  // so this is not a spelling this screen invented.
  const openFavouriteSearch = quoteSearch([
    // THE APP'S OWN CHIP FOR THIS FACET, not a second spelling of it. A chip
    // renders as `field:label` (facets.js chipText), so a label of "favourites"
    // read "favourite:favourites" — and a reader who builds the same filter by
    // hand gets `favourite:Yes` off the field's own yes/no vocabulary. Two
    // spellings of one filter is the directive's failure case in miniature: the
    // seeded chip and the typed one have to be the same chip.
    { field: 'favourite', value: 'yes', label: t('vocab.yesno.yes.label') },
  ])

  // The portrait's controls: the picture picker this work already had, plus the
  // pack's "Set for the identity" — which is `promote`, the verb that makes one
  // work's picture the record's own.
  // AND `pictureEditor` GOES WITH IT, which is the half this sheet left out.
  //
  // usePicturePicker returns a PAIR: the face is the trigger and the editor is
  // what the trigger reveals — the URL field, the upload, the provider search.
  // This sheet took the button alone, so pressing the portrait toggled a block
  // that was not on the page: no dialog, no field, no request, nothing. Pressing
  // every control on this panel is how it was found, and it was indistinguishable
  // from a feature nobody had built. The person sheet above destructures both,
  // which is why the same picker works there and not here.
  //
  // THE FACE BUTTON IS GONE FROM THIS STRIP, and its absence is the fix rather
  // than a loss. `PortraitBlock` draws the face itself, a 96px disc at the head of
  // the block; `faceButton` is the CAST ROW's small pressable face. Putting it in
  // the actions slot drew a second, smaller face of the same person beside the
  // first, which is the "two pictures of one thing" the glyph rule names. The
  // trigger it provided is now the pack's own `Paste URL`.
  const localPortraitActions = here ? (
    <>
      {localPicture.verbs}
      {/* NO keepLabel — see useCharacterPicture's verbs, which this stands beside
          and must collapse with. It was the widest of the four (176px of label
          against a column about 167px wide at 320px), so it was also the one that
          pushed the panel body into scrolling sideways. */}
      <GhostButton
        className="cs-verb cs-verb-wide"
        icon={<IconGlobe />}
        onClick={() => setPromoteAsk(here)}
        disabled={busy || !here.image}
        title={t('identity.picture.promote.tip')}
      >
        {t('identity.picture.promote.label')}
      </GhostButton>
    </>
  ) : null

  // THE ROWS ARE DISPLAYS AND THEIR EDITORS ARE BEHIND THEM, which is this
  // panel's own established shape: a row states the value and pressing it focuses
  // the field that changes it. Which credit the note belongs to is whichever ✎
  // was pressed — see `noteCredit` above.
  const noteFor = noteCredit && here && noteCredit.cast_id !== here.cast_id ? noteCredit : (here || {})

  // ---- the pack's picker, and what it replaced -----------------------------
  //
  // A ROW STATES ITS VALUE AND OPENS A SHEET TO CHANGE IT. That is the whole
  // shape of these screens in `character-popup.dc.html`, where every editable
  // thing routes through one `openPicker` — "both answer one question about one
  // credit, and two dialogs for that would drift apart".
  //
  // WHAT WAS HERE INSTEAD, and why it was a defect and not a variation: a
  // `<details className="cs-local-fields">` holding seven plain inputs and one
  // `GhostButton` reading "Save". Three things wrong with it at once.
  //   - `cs-local-fields` matches NOTHING in the stylesheet, so it drew as the
  //     browser's own disclosure triangle in the middle of a designed panel.
  //   - A "Save" button is neither half of the standing tick/cross pair: it
  //     cannot go red, carries no count, and the panel's own ✓ stayed absent
  //     because nothing had registered with the host. `InlineField`'s own header
  //     names this exact arrangement as the thing it was written to replace.
  //   - Reaching a field meant `focusField` opening a fold and moving a caret,
  //     which is how six of these rows came to be dead in the first place: the
  //     fold was closed, so the element was unrendered and unfocusable.
  // Routing to `FormModal` gets the pair, the count, the red ✕ and the "you have
  // unsaved changes" ask for free, and none of it can drift from the rest of the
  // app, because it IS the rest of the app.
  //
  // A full-state PUT needs the row's other columns, so each spec sends the three
  // `saveAppearance` always writes (`character`, `actor`, `description`) from the
  // record and overrides the one field the sheet asked about. Sending `{ part }`
  // alone cleared every column it did not mention — the mistake
  // work-put-shape.test.js exists for.
  const localRow = (a, patch) => ({
    character: a.character || '',
    actor: a.actor || '',
    description: a.description || '',
    ...patch,
  })
  // ONE FIELD FOR THE NAME AND EVERY OTHER NAME — the pack's ruling, in its own
  // words: "'Called here' and 'Also called here' were two rows editing one fact:
  // what this work calls the character. Splitting them made the canonical name
  // look like a different KIND of thing from its aliases, when it is only the
  // first of them." So one multi-line value, and THE FIRST LINE IS THE ONE THAT
  // PRINTS — promoting a spelling is a line move rather than a two-field dance.
  //
  // The storage stays as it was: `character` is the printing name and `aliases`
  // is the `·`-joined rest, which is the separator identityLocal.jsx already
  // splits the sub-line on. The merge is in the sheet, not in the column.
  const ALIAS_SPLIT = /[·,;\n]/
  const namesValue = (a) => [
    a.character || '',
    ...String(a.aliases || '').split(ALIAS_SPLIT).map((x) => x.trim()).filter(Boolean),
  ].join('\n')
  const openNames = (a) => setPicker({
    id: `names-${a.cast_id}`,
    title: t('identity.row.called.label'),
    hint: t('identity.local.names.hint'),
    saveTip: t('identity.picker.save.tip'),
    fields: [{ key: 'names', label: t('identity.row.called.label'), value: namesValue(a), rows: 4,
      placeholder: t('identity.local.names.placeholder'), required: true }],
    save: async (d) => {
      const lines = String(d.names || '').split('\n').map((x) => x.trim()).filter(Boolean)
      if (!lines.length) return
      if (await saveAppearance(a, localRow(a, {
        character: lines[0],
        aliases: lines.slice(1).join(' · '),
      }))) { setPicker(null); toast(t('identity.local.names.saved')) }
    },
  })
  // The three facts, and the note. One shape, because they are one question.
  // `hint` IS THE SCOPE SENTENCE, and it belongs in the editor rather than only on
  // the row that opens it. Two of these fields — the per-work description and the
  // credit note — look exactly like the record's own one door away, and a reader
  // who cannot tell them apart renames a character on thirty-one other works by
  // accident. The row's sub-line says it before the press; this says it while
  // they are typing, which is when it matters.
  const openFact = (a, key, label, hint = '') => setPicker({
    id: `${key}-${a.cast_id}`,
    title: label,
    hint,
    saveTip: t('identity.picker.save.tip'),
    fields: [{ key, label, value: a[key] || '', rows: key === 'credit_note' ? 3 : 0 }],
    save: async (d) => {
      if (await saveAppearance(a, localRow(a, { [key]: d[key] ?? '' }))) {
        setPicker(null)
        toast(t('identity.credit.saved', { title: a.work_title || here?.work_title || '' }))
      }
    },
  })
  // THE NOTE BELONGS TO A CREDIT, NOT TO THE SHEET, and `noteCredit` is recorded
  // as well as opened because the sub-line the sheet prints names whose note it is
  // showing. A character with two credits on one film — the case 0063 re-cut
  // `idx_work_cast_pair` for, an on-screen performer and a dub — has two notes,
  // and the ✎ that was pressed says which. Before `noteFor`, `onCreditNote` was
  // `() => focusField(…)`, an arrow taking NO parameter, so the credit the sheet
  // handed it was discarded and the dub's ✎ saved the performer's note.
  // REASSIGN WHO IS ON THIS CREDIT — the door the face has promised since the
  // tooltip was written ("Change who this is") and never had. It is the pack's
  // `mode:'person'` picker, which is now the same sheet "Add another performer"
  // opens, so choosing an existing person is a press rather than a spelling test
  // — and re-typing a name that is nearly one you have is exactly how a second
  // record for one person gets made.
  //
  // A PUT ON THE ROW, not a delete and an add: the credit keeps its note, its
  // language and its billing, all of which are facts about the CASTING rather
  // than about who is in it.
  const openCreditPick = (a) => setPicker({
    id: `pick-${a.cast_id}`,
    title: t('identity.credit.pick.tip'),
    saveTip: t('identity.picker.save.tip'),
    blocked: t('identity.credit.add.blocked'),
    personKind: 'actor',
    fields: [{ key: 'actor', label: t('identity.picker.person.label'), value: a.actor || '', required: true }],
    save: async (d) => {
      if (await saveAppearance(a, localRow(a, { actor: String(d.actor || '').trim() }))) {
        setPicker(null)
        toast(t('identity.credit.saved', { title: a.work_title || here?.work_title || '' }))
      }
    },
  })
  const openCreditNote = (a) => {
    setNoteCredit(a)
    openFact(a, 'credit_note', t('identity.row.note.for', {
      name: a.actor || t('identity.credit.unnamed'),
    }))
  }
  // AND THE ONE THAT CREATES A ROW RATHER THAN EDITING ONE. Two fields, because a
  // dub is a language: `credit_lang` is the only thing that makes a credit a dub —
  // `creditsFor` splits on it — so "add a performer" and "add a dub" are one sheet
  // with the language pre-focused or not, exactly as the pack's picker carries its
  // `langValue`. The performer is required; the language is what sorts it.
  const openAddCredit = (a, dub) => setPicker({
    id: `add-${a.cast_id}-${dub ? 'dub' : 'cast'}`,
    title: t(dub ? 'identity.credit.add.dub' : 'identity.credit.add.performer'),
    hint: t('identity.credit.add.save.tip'),
    saveTip: t('identity.credit.add.save.label'),
    blocked: t('identity.credit.add.blocked'),
    // `personKind` IS WHAT MAKES THIS THE PACK'S LIST rather than a box — see
    // identityPicker.jsx. 'actor' is the kind because that is the role this row
    // credits somebody in; the list is the account's, not this work's, which is
    // the point of it: the performer you are adding is usually somebody the
    // library already knows, and typing their name again slightly differently
    // makes a second record with its own portrait and its own page.
    personKind: 'actor',
    // THE LANGUAGES ARE A SHORTCUT, NOT A SET. The pack lists five and an
    // "Other…"; this offers the five as chips over a box that takes anything,
    // because "Other…" opening nothing is the shape of a control that lies.
    langs: dub ? t('identity.picker.lang.suggestions').split('·').map((x) => x.trim()).filter(Boolean) : null,
    fields: [
      { key: 'actor', label: t('identity.credit.add.performer'), value: '', required: true },
      { key: 'lang', label: t('identity.credit.add.dub.lang.label'), value: '' },
    ],
    save: async (d) => { if (await addCredit(a, d.actor, d.lang)) setPicker(null) },
  })

  // THE PERFORMER BLOCK'S VERBS. A credit is a cast ROW, so every one of these
  // acts on `a.cast_id` — which is what lets a character billed twice in one
  // work (0063 re-cut the pair index for exactly that) have two of them.
  // PUT /movies/{id} IS FULL-STATE, so the body starts from the record and the
  // one field overrides on top. Sending `{ cast_role }` alone cleared every
  // field it did not mention — work-put-shape.test.js exists for exactly that
  // mistake and caught this one, which is the whole argument for keeping it.
  const setRole = async (next) => {
    if (!here || here.kind === 'book') return
    setBusy(true)
    const cur = await json('GET', `/movies/${here.work_id}`)
    if (!cur.ok) { setBusy(false); setErr(errText(cur)); return }
    const r = await json('PUT', `/movies/${here.work_id}`, { ...movieState(cur.data), cast_role: next })
    setBusy(false)
    if (!r.ok) { setErr(errText(r)); return }
    setErr('')
    load()
  }
  // ADD ONE CREDIT TO THIS WORK'S CASTING OF THIS CHARACTER, which is the verb
  // the two add rows name and the only one this sheet lacked. Its opposite,
  // removeCredit, has been here the whole time.
  //
  // A NEW CAST ROW, not an edit of `here`. A work can bill one character twice —
  // 0063 re-cut `idx_work_cast_pair` for exactly that, a young Vito and an old
  // one, an on-screen performer and a dub — so a second performer is a second
  // row rather than a second name in one. The character is `here`'s, because
  // that is what this sheet is about.
  //
  // THE LANGUAGE IS WHAT MAKES IT A DUB. Empty and it joins the original cast;
  // filled and creditsFor sorts it under "Dubbed by" — one field, no flag.
  const addCredit = async (a, actor, lang) => {
    const name = String(actor || '').trim()
    if (!name) return
    setBusy(true)
    const path = a.kind === 'book' ? `/books/${a.work_id}/cast` : `/movies/${a.work_id}/cast`
    const body = { character: a.character || data.name, actor: name }
    if (String(lang || '').trim()) body.credit_lang = String(lang).trim()
    const r = await json('POST', path, body)
    setBusy(false)
    if (!r.ok) { setErr(errText(r)); return false }
    setErr('')
    load()
    // TRUE SO THE SHEET CAN CLOSE ITSELF, and false so it stays open with the
    // reason showing. `saveAppearance` has answered this way since it was
    // written; this one returned nothing, so a failed POST left the picker open
    // with no error and a successful one left it open too.
    return true
  }
  // THE PERFORMER, NOT THE CASTING. This called `DELETE /cast/{id}`, which
  // removes the whole cast row — so pressing the ✕ on a credit took the CHARACTER
  // off the work, its chip on every quote of that work went dead, and the quote
  // went on printing "played by" a performer the casting no longer had. The
  // owner found it by accident: "that should not make the character card
  // inaccessible. and that should also remove the actor from the quote (not the
  // work, because that is via a different route)." Removing the character from
  // the work IS a different route — `removeWork`, the sheet's own dashed verb.
  const removeCredit = async (a) => {
    setBusy(true)
    const r = await json('DELETE', `/cast/${a.cast_id}/actor`)
    setBusy(false)
    if (!r.ok) { setErr(errText(r)); return }
    setErr('')
    load()
  }

  // EVERY SHEET THIS SCREEN CAN OPEN, ONCE, FOR BOTH BRANCHES.
  //
  // The state that opens them is one set of hooks; the sheets that answer it were
  // a copy per branch, and every defect this screen has had came out of that gap.
  // The field sheet was on the local branch alone, so four field rows on the global
  // screen set a picker nothing drew. Then AddWork was on the global branch alone,
  // so "Also in another work" on a work-level character set `adding` and rendered
  // nothing at all — the door the owner asked for, opening onto nothing. And the
  // two copies of DropWorkDialog had drifted: the local one sent `?quotes=move`,
  // which the server answers 400 (`character_works.go` takes clear or replace), so
  // the one press that keeps a character's lines was broken on that branch only.
  //
  // That is the repo's rule about two things that look the same, one layer down: a
  // sheet a screen can open lives in ONE place, and a branch that needs something
  // different passes it in. None of these do — they all read the same state — so
  // there is nothing to pass and no reason for a second copy to exist.
  const sheets = (
    <>
      {/* KEYED ON THE SPEC so a new question is a new instance — see FieldPicker's
          header for why seeding the draft in an effect flashes an armed tick. */}
      {picker ? (
        <FieldPicker
          key={picker.id}
          spec={picker}
          busy={busy}
          onClose={() => setPicker(null)}
          onSave={picker.save}
        />
      ) : null}
      {choose ? (
        <ChoosePicker spec={choose} busy={busy} onClose={() => setChoose(null)} />
      ) : null}
      <AddWork open={adding} busy={busy} have={works} onAdd={addWork} onClose={() => setAdding(false)} />
      {/* A CHARACTER IS NEVER AN ORGANISATION, so its list is the person one —
          which is right: a character has an IMDb page under /name/ the way a
          performer does, and no company id space at all. */}
      <ProviderLinkDialog
        open={linkDialog}
        onClose={() => setLinkDialog(false)}
        onAdd={addProviderLink}
        busy={busy}
      />
      {/* THE REFUSAL'S DIALOG BELONGS TO EVERY SCREEN THAT CAN REMOVE, and both
          can: a removal the server refused — the character still speaks on twelve
          lines — showed nothing at all on a branch without it, so the press looked
          like it had failed silently. */}
      <DropWorkDialog
        drop={drop}
        name={data.name}
        busy={busy}
        onCancel={() => setDrop(null)}
        onClear={() => removeWork(drop.appearance, '?quotes=clear')}
        onReplace={(to) => removeWork(drop.appearance, `?quotes=replace&to=${encodeURIComponent(to)}`)}
      />
      {/* THE PACK'S OWN CONFIRMATION, word for word from its `ask` block: what
          it becomes, everywhere it reaches, and the one reassurance a reader
          needs before pressing — "This work keeps its own picture either way."
          A dashed red button with no question behind it would be a warning
          colour on a press that never warns. */}
      <ConfirmDialog
        open={!!promoteAsk}
        title={t('identity.picture.promote.ask.title')}
        body={<p className="microcopy">{t('identity.picture.promote.ask.body')}</p>}
        confirmLabel={t('identity.picture.promote.ask.verb')}
        onCancel={() => setPromoteAsk(null)}
        onConfirm={() => {
          const a = promoteAsk
          setPromoteAsk(null)
          if (a) promote(a.cast_id, a.work_title)
        }}
      />
    </>
  )


  // ---- char-book, the first of the pack's local sheets ---------------------
  //
  // ALL THREE MEDIA NOW. What differs between them is what identityScope says
  // differs — a book has no performer block at all, a game's facts row has two
  // cells rather than three because a playable character has no single age, and
  // only a film or a show can credit a dub. None of that is a branch here.
  if (scope.local) {
    return (
      <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1fr)', gap: 'calc(var(--row) * 1.6)' }}>
        <ErrorText>{err}</ErrorText>
        <CharacterLocal
          record={data}
          work={work}
          here={here}
          scope={scope}
          counts={counts}
          works={works}
          portrait={localPicture.face}
          portraitFrom={localPicture.from}
          portraitActions={localPortraitActions}
          portraitEditor={here ? localPicture.pictureEditor : null}
          onCalled={() => openNames(here)}
          onPart={() => openFact(here, 'part', t('identity.facts.part'))}
          onFirst={() => openFact(here, 'first_appears', t('identity.facts.first'))}
          onAge={() => openFact(here, 'age_here', t('identity.facts.age'))}
          onDescription={() => openFact(here, 'description', t('identity.row.local-desc.label'), t('identity.row.local-desc.sub'))}
          onQuotes={openQuoteSearch}
          onFavourites={openFavouriteSearch}
          onOpenGlobal={() => stack.open(characterPanel(stack, { id, name: data.name, onSearch }))}
          onAddWork={openAddWork}
          onRemove={() => removeWork(here)}
          onRole={setRole}
          onOpenCredit={(a) => a.actor_id && stack.open(personPanel(stack, { id: a.actor_id, name: a.actor }))}
          onCreditPick={openCreditPick}
          onCreditNote={openCreditNote}
          onCreditRemove={removeCredit}
          onAddCredit={() => openAddCredit(here, false)}
          onAddDub={() => openAddCredit(here, true)}
        />
        {sheets}
      </div>
    )
  }

  // WHAT A WORK TILE COULD MEAN, as the pack's list. A row with nothing behind it
  // is still DRAWN and says so — the pack's own list carries one ("Available once
  // no work is linked") — but it does not make the press ambiguous.
  // `rows` is every cast row the tile stands for: two performers of one part in
  // one film are one cover, and each still has a way in.
  const workChoice = (a, rows = [a]) => ({
    title: a.work_title,
    hint: t('identity.choose.work.hint'),
    options: [
      {
        key: 'work',
        label: a.work_title,
        sub: t('identity.choose.work.sub'),
        icon: <NavIcon name={GLYPH_NAME[mediumOf(a)] || 'movies'} />,
        onPick: onOpenWork ? () => goToWork(a.kind, a.work_id) : null,
        title: onOpenWork ? undefined : t('identity.choose.work.unreachable'),
      },
      {
        key: 'local',
        label: data.name,
        sub: t('identity.choose.local.sub'),
        face: a.image || '',
        meta: a.character && a.character !== data.name ? a.character : '',
        onPick: () => stack.open(characterPanel(stack, {
          id,
          name: data.name,
          onSearch,
          onOpenWork,
          work: { kind: a.kind, id: a.work_id, title: a.work_title, media_type: a.media_type, castId: a.cast_id },
        })),
      },
      ...[...new Map(rows.filter((r) => r.actor).map((r) => [r.actor_id || r.actor, r])).values()].map((r) => ({
        key: `actor-${r.actor_id || r.actor}`,
        label: r.actor,
        sub: t('identity.choose.actor.sub'),
        face: r.actor_image || '',
        onPick: r.actor_id
          ? () => stack.open(personPanel(stack, { id: r.actor_id, name: r.actor, onOpenWork }))
          : null,
        title: r.actor_id ? undefined : t('identity.credit.unnamed.tip'),
      })),
    ],
  })

  // "WHEN THERE IS A CHOICE, IT ASKS; WHEN THERE IS ONLY ONE THING BEHIND THE
  // TILE, IT JUST OPENS IT." A sheet offering one answer is a sheet the reader
  // has to dismiss to reach the thing they already asked for, and it teaches them
  // to dismiss the ones that matter.
  const openWorkTile = (a, rows) => {
    const spec = workChoice(a, rows)
    const live = spec.options.filter((o) => o.onPick)
    // A PANEL AND NOT A POPUP. These rows navigate, and a popup closing walks
    // history back one step, which took the panel a row had just opened with it.
    if (live.length > 1) return stack.push(choosePanel(stack, spec))
    return live[0]?.onPick?.()
  }

  if (scope.id === 'char-global') {
    return (
      <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1fr)', gap: 'calc(var(--row) * 1.6)' }}>
        <ErrorText>{err}</ErrorText>
        <CharacterGlobal
          record={data}
          works={works}
          // THE LIBRARY-WIDE PAIR'S DOORS. `character:<name>` and no work chip,
          // which is exactly the scope the number is over — and the facet reaches
          // a book highlight as well as a film line (search_facets.go), so one
          // chip covers both shelves rather than half of them.
          {...quotePairDoors({
            onSearch,
            stack,
            scope: 'all',
            chips: [{ field: 'character', value: data.name, label: data.name }],
          })}
          portraitActions={
            <>
              {globalPicture.verbs}
              {/* THE CLEAR IS THE APP'S AND NOT THE PACK'S, and it stays. The pack
                  has no clear on any artboard because the prototype never had a
                  picture to remove; the app does, and a picture a reader can set
                  three ways and un-set none is a one-way door. Drawn last, after
                  the three that put a picture there. */}
              {data.image_path ? (
                <GhostButton className="cs-verb" onClick={() => promote(0, '')} disabled={busy}>
                  {t('identity.character.promote.clear.label')}
                </GhostButton>
              ) : null}
            </>
          }
          portraitEditor={globalPicture.pictureEditor}
          onNames={() => setPicker(recordNamesPicker({
            table: 'characters', id, name: data.name, aliases: data.aliases,
            setPicker, setErr, load,
          }))}
          onSort={() => openCharFact('sort_name', t('identity.field.sort'))}
          onBorn={() => openCharFact('born', t('identity.field.born'))}
          onDescription={() => openCharFact('description', t('identity.field.description'), { rows: 5 })}
          onNote={() => openCharFact('note', t('identity.field.note'), { rows: 3 })}
          onLinkAdd={() => setLinkDialog(true)}
          // THE TILE ASKS WHAT YOU MEANT — the pack's `choose` sheet, offering the
          // work, this character as that work has them, and the performer
          // (`character-popup.dc.html:885-897`). "A tile cannot assume what you
          // meant by tapping it… When there is a choice, it asks; when there is
          // only one thing behind the tile, it just opens it."
          //
          // AND THE INLINE CARD THIS USED TO OPEN IS GONE, on the condition its
          // own comment set: "every per-work act — this work's picture, promoting
          // it to the record, taking the character off the work — belongs to
          // char-book / char-film / char-game, which are the local screens and
          // are not built yet. Dropping the controls now would leave a reader
          // unable to promote a picture at all." They are built, the chooser
          // reaches them, and every act the card held is on them — so the card
          // was the stopgap it always said it was.
          onOpenWork={(a, rows) => openWorkTile(a, rows)}
          onAddWork={openAddWork}
          // THE OWNER'S ADDITION TO THE PACK — who has played this character —
          // and its door is the performer's own record, which is the only thing a
          // reader can want from a name on that list.
          onOpenPerformer={(p) => stack.push(personPanel(stack, { id: p.id, name: p.name, onOpenWork }))}
          onMerge={() => setMerging(true)}
          // THE PACK'S REMOVAL ROW, drawn now because the sheet it opens exists.
          // Its whole design is that it does NOT act in bulk — "'Delete' here
          // would reach into three works at once and quietly strip a name off
          // each — the one edit on this screen whose damage you could not see
          // before it happened. So the verb states the reach and then hands back
          // the list… Slower on purpose, and the slowness is the safety." Each row
          // unlinks one work and the sheet stays open, so three become two under
          // the reader's hand.
          onRemoveAll={works.length ? () => setChoose({
            title: t('identity.remove-all.ask.title'),
            hint: t('identity.remove-all.ask.body'),
            options: works.map((a) => ({
              key: `w${a.cast_id}`,
              label: a.work_title,
              sub: t('identity.remove-all.unlink.sub'),
              icon: <NavIcon name={GLYPH_NAME[mediumOf(a)] || 'movies'} />,
              danger: true,
              stay: true,
              onPick: () => removeWork(a),
            })),
          }) : null}
        >
          {/* NO QUOTE LIST. It was argued here for three rounds — "which quotes are
              this character's" is what `speaker_cast_id` exists to answer — and
              the owner has now overruled it three times, the last of them: "there
              is still a quote list on the character card. please check the
              prototype, and i am saying this for the 100th time". The pack's
              char-global has four blocks and this is not one of them
              (`character-popup.dc.html:942-984`). The lines are not lost: the
              appearance counts are doors into search, which is the screen built to
              hold a list of quotes.

              WHAT STANDS IN ITS PLACE IS THE OWNER'S OWN ADDITION — "a list of
              actors assigned to the character in various different works" — drawn
              by `CharacterGlobal` from the appearances it already holds. */}
          {/* SPLIT HAS NOWHERE TO LIVE IN A ROW OF NAMES — it is a verb per
              spelling, and the row is one line of them — so the chips stay, as
              the row's editor rather than as a section of their own. */}
          {/* WHERE SPLIT LIVES, and it no longer hangs off the pencil. That pencil
              toggled this block at the FOOT of the sheet — far below the row that
              opened it — which is why the row read as doing nothing, and it could
              not change the name in any case. The names are one field now; these
              chips carry the one verb that has nowhere to be in a textarea, and
              they draw only when there is a spelling to split. */}
          {(data.aliases || []).length ? (
            <div className="cs-inset">
              <MonoLabel>{t('identity.alias.title')}</MonoLabel>
              <p className="microcopy" style={{ color: 'var(--soft)' }}>{t('identity.alias.body')}</p>
              <AliasRow aliases={data.aliases} onSplit={splitAlias} />
            </div>
          ) : null}
          {/* ONE EDITOR, NOT TWO — the same fix `PersonBody` took one commit
              earlier, and this screen is why the commit that claimed both was
              wrong about one of them. A form carrying six fields sat under rows
              that already stated every one, plus an inline merge the row above it
              scrolled to. A row opens a sheet carrying its one field now. */}
          {merging ? (
            <MergeSheet
              into={data}
              table="characters"
              onClose={() => setMerging(false)}
              onMerged={() => { setMerging(false); load() }}
              onError={setErr}
            />
          ) : null}
        </CharacterGlobal>
        {sheets}
      </div>
    )
  }

  // NO FALL-THROUGH, AND THAT IS PROVABLE RATHER THAN HOPED. identityScope
  // returns exactly six ids — the two tables crossed with no-work, and the four
  // media collapsing to three character sheets because a show is film-like — and
  // the two branches above take all five a character can be in. The three-scope
  // presentation that used to stand here is gone: it was reachable only when a
  // work was named that the character had no cast row on, which the scope now
  // resolves to the global record instead, because that is the honest answer.
}

// workNoun names what a row is, from the two fields that say so. A book is a book;
// the film side carries media_type, which is 'movie', 'show' or 'game'.
function workNoun(a) {
  if (a.kind === 'book') return 'book'
  return a.media_type === 'show' ? 'show' : a.media_type === 'game' ? 'game' : 'film'
}

// AddWork — put this character into a work they are not in yet.
//
// THE LISTS ARE FETCHED ONCE, WHEN IT IS OPENED, and filtered here. A search
// endpoint over both shelves does not exist and inventing one for a picker would
// be a new route, a new query and a new pair of tests for a control that is
// reaching a few hundred titles the browser is about to hold anyway — the library
// screen loads exactly this and always has.
//
// WORKS THIS CHARACTER IS ALREADY IN ARE NOT OFFERED. The server answers 409 and
// the reader would have learned it by pressing.
// AddWork — the works picker, in a sheet the strip's own add tile opens.
//
// WHAT IT REPLACES, and both halves were reported: the strip's "Add a work" tile
// called `focusField('char-add-work')`, which SCROLLED to a collapsed block
// further down the sheet — so on a phone the press moved the page and nothing
// opened ("the add work beside the cover doesn't work"). And that block drew its
// own `+ Add a work` button, stranded under the quote list, which is a second
// control for one act in a place the pack has no control at all ("the add button
// below the quote works — that should not even exist").
//
// One door, on the tile, opening the thing the tile promises.
function AddWork({ open, busy, have, onAdd, onClose }) {
  const [q, setQ] = useState('')
  const [all, setAll] = useState(null)
  // WHO PLAYED THEM, OPTIONALLY, AT THE MOMENT OF TAGGING — the owner's own
  // ruling: "this lands a character without a tagged actor (which can also be
  // tagged when adding)". One box above the grid rather than a second step after
  // the pick: naming the performer is the same thought as naming the film, and a
  // form that asks afterwards makes it a separate act nobody completes.
  //
  // It is DROPPED FOR A BOOK rather than sent and refused. 0047's line is that a
  // book has characters and not a cast, and the API rejects the field — so a
  // reader who typed a performer and then picked a novel would get an error about
  // a box they were told was optional.
  const [actor, setActor] = useState('')

  useEffect(() => {
    if (!open || all) return
    let stale = false
    Promise.all([json('GET', '/books'), json('GET', '/movies')]).then(([b, m]) => {
      if (stale) return
      setAll([
        ...((b.ok && b.data.books) || []).map((x) => ({ kind: 'book', id: x.id, title: x.title, cover: x.cover_path, media_type: '' })),
        ...((m.ok && m.data.movies) || []).map((x) => ({ kind: 'movie', id: x.id, title: x.title, cover: x.poster_path, media_type: x.media_type || 'movie' })),
      ])
    })
    return () => {
      stale = true
    }
  }, [open, all])

  const hasKey = new Set((have || []).map((a) => `${a.kind}:${a.work_id}`))
  const term = q.trim().toLowerCase()
  const hits = (all || [])
    .filter((w) => !hasKey.has(`${w.kind}:${w.id}`))
    .filter((w) => !term || w.title.toLowerCase().includes(term))
    .slice(0, 24)

  if (!open) return null
  return (
    <FormModal
      open
      onClose={onClose}
      title={t('identity.character.works.add.label')}
      maxWidth={460}
    >
    <div style={FIELDS}>
      <SearchField
        autoFocus
        placeholder={t('identity.character.works.add.placeholder')}
        value={q}
        onChange={(e) => setQ(e.target.value)}
      />
      <FieldShell label={t('identity.character.works.add.actor.label')}>
        <Field
          placeholder={t('identity.character.works.add.actor.placeholder')}
          value={actor}
          onChange={(e) => setActor(e.target.value)}
        />
      </FieldShell>
      {!all ? (
        <p className="microcopy" style={{ color: 'var(--faint)' }}>{t('common.state.loading')}</p>
      ) : hits.length === 0 ? (
        <p className="microcopy" style={{ color: 'var(--faint)' }}>{t('identity.character.works.add.none')}</p>
      ) : (
        // A SCROLLER RATHER THAN A BARE overflow, which is the standing rule and
        // not a preference: the fade is what says there is more below, and the
        // press-drag is what lets a mouse reach it. A grid capped at 22em with
        // plain overflow gives a reader neither.
        <Scroller axis="v" className="char-picks">
          {hits.map((w) => (
            <button
              key={`${w.kind}:${w.id}`}
              type="button"
              className="char-pick"
              disabled={busy}
              onClick={async () => {
                await onAdd(w, w.kind === 'book' ? '' : actor.trim())
                setQ('')
                setActor('')
                onClose()
              }}
            >
              {w.cover ? <img src={coverImgURL(w.cover)} alt="" loading="lazy" /> : <span className="char-pick-blank" aria-hidden="true" />}
              <span className="char-pick-title">{w.title}</span>
            </button>
          ))}
        </Scroller>
      )}
      {/* NO CANCEL BUTTON. The sheet's own head carries the way out — the back
          key inside a panel, the ✕ outside one — and a third control saying the
          same thing is the duplication this screen keeps being reported for. */}
    </div>
    </FormModal>
  )
}

// DropWorkDialog — the question a refused removal asks.
//
// THE COUNT IS IN THE TITLE, because it is the whole of what the reader needs to
// decide with: rewriting three lines and rewriting ninety are different acts and
// only the number tells them apart. It comes from the server's 409 rather than
// from a count this panel makes, so it is the number the write will actually
// touch.
//
// TWO WAYS FORWARD AND NO THIRD. Doing nothing about the quotes is not offered
// because it does not work — a character named on a work's own line is adopted
// back onto its cast on the next read, for ever (cast_from_quotes.go), so a
// removal that leaves the lines alone undoes itself.
function DropWorkDialog({ drop, name, busy, onCancel, onClear, onReplace }) {
  const [to, setTo] = useState('')
  useEffect(() => {
    if (drop) setTo('')
  }, [drop])
  if (!drop) return null
  const n = drop.quotes
  return (
    <ConfirmDialog
      open
      title={t('identity.character.drop.title', { n, count: n, name, title: drop.appearance.work_title })}
      body={
        <div style={FIELDS}>
          <p className="microcopy">{t('identity.character.drop.body', { n, count: n, name })}</p>
          <FieldShell label={t('identity.character.drop.replace.label')}>
            <Field
              autoFocus
              placeholder={t('identity.character.drop.replace.placeholder')}
              value={to}
              onChange={(e) => setTo(e.target.value)}
              onKeyDown={(e) => {
                if (e.key !== 'Enter' || busy || !to.trim()) return
                e.preventDefault()
                onReplace(to.trim())
              }}
            />
          </FieldShell>
          {/* CLEARING IS THE DESTRUCTIVE ONE OF THE TWO and is not the dialog's
              primary button: the name comes off every line and nothing takes its
              place, so a line that named only this character ends with no speaker
              at all. It is offered because a reader who typed a character in by
              mistake wants exactly that, and it is a link because the button that
              keeps the meaning should be the one under the thumb. */}
          <div>
            <button type="button" className="tp-link" style={{ color: 'var(--error)' }} disabled={busy} onClick={onClear}>
              {t('identity.character.drop.clear.action', { n, count: n })}
            </button>
          </div>
        </div>
      }
      confirmLabel={t('identity.character.drop.replace.action')}
      confirmDisabled={busy || !to.trim()}
      onConfirm={() => onReplace(to.trim())}
      onCancel={onCancel}
    />
  )
}
