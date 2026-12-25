// Getting a passage INTO an anthology — the picker, the request, and the list
// they both read.
//
// WHY THIS IS NOT IN anthologies.jsx, which is where it started and where the rest
// of the feature still lives. The search screen has to reach this dialog (a reader
// asks a question and wants the answer kept), and `anthologies.jsx` imports
// `SearchBox` FROM `SearchPage.jsx` — deliberately, so that a rule is written in
// the same box a search is. Importing the dialog back out of `anthologies.jsx`
// would close that edge into a cycle, and an import cycle's failure is not a build
// error but a binding that is `undefined` for as long as it takes one of the two
// modules to finish evaluating — which is to say, intermittently, at runtime, on
// whichever screen happened to load first.
//
// So the three things every gathering surface needs sit here, importing nothing
// that could point back: the list hook, the request, and the dialog.
// `anthologies.jsx` reads them from here like everybody else.
import { useCallback, useEffect, useState } from 'react'

import { errText, json } from './api.js'
import { searchQueryString, workSeedChip } from './facets.js'
import { t } from './i18n.js'
// THE BOX THAT FINDS ONE OR MAKES ONE. Free text with suggestions rather than a
// picker, which is what lets one control answer "which anthology" and "a new one
// called this" — see AddToAnthologyDialog.
import { SuggestCombo } from './suggest.jsx'
import { ErrorText, FormModal, MonoLabel, Toggle, toast, useFormHost } from './ui.jsx'

// useAnthologies is the list plus its reload, in one place, because the list
// screen and the picker both need it.
//
// `rows` starts null and becomes an array, so an empty state can be gated on
// "loaded AND empty" rather than flashing "nothing here yet" while the request is
// still out.
export function useAnthologies() {
  const [rows, setRows] = useState(null)
  const [error, setError] = useState('')
  const reload = useCallback(async () => {
    const r = await json('GET', '/anthologies')
    if (!r.ok) return setError(errText(r, t('error.load.anthologies')))
    setRows(r.data.anthologies || [])
    setError('')
  }, [])
  useEffect(() => {
    reload()
  }, [reload])
  return { rows, error, reload }
}

// gatherInto — EVERY WAY INTO AN ANTHOLOGY, IN ONE FUNCTION.
//
// The repo's directive, in the owner's words: "similar things should act
// similarly", and a control drawn on two screens has one behaviour living in one
// function "not in a line each, which is how one of them goes on being right while
// the other quietly stops". A work's menu, the search screen and the create form
// all ask this question, and the answer has two moving parts (make it if it is
// new, then fill it from the query, remembering the query if asked).
//
// `target` IS `{ id }` OR `{ title }`, which is what the picker returns. Creating
// on `{ title }` is a second call and not a server change: POST /anthologies takes
// no rule (see its handler), so a rule is always the fill that follows — and the
// fill endpoint needs an id, so a new anthology has to land first whichever route
// asked for it.
export async function gatherInto(target, { rule = '', auto = false } = {}) {
  let id = target?.id
  if (!id) {
    const made = await json('POST', '/anthologies', { title: target?.title, intro: '' })
    if (!made.ok) return { ok: false, error: errText(made, t('error.add.generic')) }
    id = made.data?.id
  }
  if (!rule) return { ok: true, id, added: 0, skipped: 0 }
  const r = await json('POST', `/anthologies/${id}/fill`, { rule, auto })
  if (!r.ok) return { ok: false, id, error: errText(r, t('error.add.generic')) }
  return { ok: true, id, added: r.data?.added ?? 0, skipped: r.data?.skipped ?? 0 }
}

// gatheredPhrase — what happened, in one of two sentences. Here because every
// door reports the same result and a duplicate is a duplicate.
//
// A DUPLICATE IS A SKIP AND NOT AN ERROR — the server ignores a passage already in
// the anthology — so this reports what the response says rather than assuming the
// whole lot landed. "5 added" over a gathering where two were already there is the
// kind of small lie that makes somebody stop trusting the count.
export function gatheredPhrase({ added = 0, skipped = 0 }) {
  // Two whole sentences rather than one plus an optional clause: the clause does
  // not necessarily come last in another language.
  return skipped
    ? t('common.selection.toast.gathered-some', { n: added, count: added, skipped })
    : t('common.selection.toast.gathered', { n: added, count: added })
}

// workRule — the query that means "the passages in this work".
//
// A BOOK CANNOT BE AN ENTRY, so a work's menu has to mean something else, and the
// owner chose which: it gathers the passages the work has now AND offers to keep
// the anthology fed as more are highlighted. Both halves are this one string —
// `gatherInto` fills from it immediately, and the auto switch is what makes the
// same string keep working afterwards.
//
// IT IS A CHIP AND NOT A HAND-BUILT PARAMETER, so the rule a work produces is
// spelled by the same grammar the search bar writes and can be pasted into it. The
// chip SENDS THE ID rather than the title, because two editions and the film of the
// book can share a name and only an id says which one was meant — see workSeedChip.
export const workRule = (kind, id) => worksRule(kind, [id])

// worksRule — the same question over several works.
//
// `book` and `movie` both combine as OR (facets.js), so several ids in one rule mean
// "the passages in any of these".
export const worksRule = (kind, ids = []) =>
  searchQueryString({
    scope: 'all',
    chips: ids.map((id) => workSeedChip(kind, id, '')).filter(Boolean),
  })

// useGatherDoor — the state, the dialog and the reporting, for any surface with
// something to gather.
//
// A HOOK, so a card that opens it gets the state, the dialog and the report in one
// line. A work's tile is the card that does.
//
// `open` TAKES WHAT TO GATHER, `{ rule }`, a query, and the caller renders `node`
// beside its own dialogs.
export function useGatherDoor() {
  const [pending, setPending] = useState(null)
  const open = useCallback((what) => setPending(what), [])
  const close = useCallback(() => setPending(null), [])
  const node = pending ? (
    <AddToAnthologyDialog
      onApply={async (target, { auto }) => {
        setPending(null)
        const r = await gatherInto(target, { rule: pending.rule, auto })
        toast(r.ok ? gatheredPhrase(r) : r.error)
      }}
      onClose={close}
    />
  ) : null
  return { open, node }
}

// A COMBOBOX AND NOT A `Select`, which is the whole of what changed here and the
// reason this dialog is now reachable from three more places.
//
// `Select` is a closed list, so this could only ever put a passage into an
// anthology that already existed — and with none it drew an error naming a screen
// the reader had to go to, make one on, and come back from, having lost the
// selection that brought them here. `SuggestCombo` is free text with suggestions
// and is explicitly "not a picker: nothing is ever restricted to the pool" (see
// suggest.jsx), so the name you type IS the create path and the list under it is
// the find path. One box, both answers, which is what the owner asked for.
//
// THE MATCH IS BY FOLDED NAME, so typing the name of one you already have picks it
// rather than making a second with the same title. Two anthologies may share a
// title (the form's own header says so), but that is a thing you do deliberately
// from the anthologies screen, never a thing a picker should do to you because of
// your capitalisation.
//
// `rule` IS WHAT THE SEARCH AND A WORK HAND IN, and the dialog offers to keep the
// anthology fed from that same query — the 0075 machinery, reached from the two
// places a reader actually has a question in front of them rather than only from
// an anthology they already made.
export function AddToAnthologyDialog({ busy, onApply, onClose }) {
  const { rows, error } = useAnthologies()
  const list = rows || []
  const [name, setName] = useState('')
  const [auto, setAuto] = useState(false)
  const typed = name.trim()
  const match = list.find((a) => String(a.title || '').trim().toLowerCase() === typed.toLowerCase())
  // `{ id }` for one that exists, `{ title }` for one that does not. The caller
  // creates it — see gatherInto — because only the caller knows what to do with the
  // anthology once it is there.
  const target = typed ? (match ? { id: match.id } : { title: typed }) : null
  return (
    <FormModal
      open
      onClose={onClose}
      title={t('common.anthology.gather.title')}
      maxWidth={460}
      // The pair, and the count is one because this press changes one thing: which
      // anthology the passages go into.
      dirty={target ? 1 : 0}
    >
      <AnthologyPickerForm
        list={list}
        name={name}
        setName={setName}
        typed={typed}
        match={match}
        target={target}
        auto={auto}
        setAuto={setAuto}
        busy={busy}
        error={error}
        onApply={() => onApply(target, { auto })}
      />
    </FormModal>
  )
}

// KeepFedRow — "Keep it fed" and its switch, for both dialogs that ask it.
//
// THE LINE BREAKS BEFORE THE SWITCH IS CUT. The words take the slack and the switch keeps its own width; where
// they cannot both have 16ch and the switch, it drops under them. In a row that could not break, the hint took
// the room and the switch's well clipped "On" away (W-309).
export function KeepFedRow({ auto, setAuto }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <span className="min-w-0 flex-[1_1_16ch]">
        <MonoLabel>{t('anthologies.rule.auto.label')}</MonoLabel>
        <p className="microcopy mt-0.5">{t('anthologies.rule.auto.hint')}</p>
      </span>
      <Toggle
        ariaLabel={t('anthologies.rule.auto.label')}
        value={auto ? 'on' : 'off'}
        onChange={(v) => setAuto(v === 'on')}
        options={[['off', t('common.toggle.off.label')], ['on', t('common.toggle.on.label')]]}
      />
    </div>
  )
}

// The body, SEPARATE for the reason identityPicker.jsx states: `useFormHost` reads
// the context `FormModal` puts around its CHILDREN, so calling it in the component
// that renders the modal registers with whatever surface is further out, and this
// dialog would draw no ✓ at all.
function AnthologyPickerForm({ list, name, setName, typed, match, target, auto, setAuto, busy, error, onApply }) {
  const blocked = busy ? t('common.action.save.busy') : target ? '' : t('common.anthology.add.blocked')
  const host = useFormHost(blocked)
  return (
    <form
      id={host?.formId}
      className="space-y-3"
      onSubmit={(e) => {
        e.preventDefault()
        if (!blocked) onApply()
      }}
    >
      <p className="microcopy">{t('common.anthology.gather.body')}</p>
      <SuggestCombo
        label={t('common.field.anthology.label')}
        value={name}
        onChange={setName}
        placeholder={t('common.anthology.add.combo.placeholder')}
        options={list.map((a) => ({ name: a.title }))}
      />
      {/* WHICH OF THE TWO THIS PRESS WILL DO, said before it happens rather than in
          a toast afterwards. A reader who typed a name one letter off an existing
          anthology is about to make a second one, and this line is the only place
          that can tell them while it is still cheap to fix. */}
      {typed && (
        <p className="microcopy opacity-80">
          {match ? t('common.anthology.add.existing') : t('common.anthology.add.creating', { title: typed })}
        </p>
      )}
      <KeepFedRow auto={auto} setAuto={setAuto} />
      <ErrorText>{error}</ErrorText>
    </form>
  )
}
