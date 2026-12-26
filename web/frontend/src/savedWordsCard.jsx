import { useCallback, useEffect, useState } from 'react'
import { errText, json } from './api.js'
import { Card, ErrorText, MonoLabel, FormModal, GhostButton, IconDelete, IconEdit, useConfirm, useFormHost, FieldShell } from './ui.jsx'
import { PrefGroup } from './prefRow.jsx'
import { ProseArea } from './proseField.jsx'
import { languageLabel } from './languages.jsx'
import { t } from './i18n.js'

// savedWordsCard.jsx — the dictionary words a reader saved in the app's ebook reader, on Settings > Language and font
// (ADR-0970). The list is the server's, so a word saved on the phone is here and a note written here is on the phone at
// its next sync; there is nothing to sync by hand.
//
// GROUPED BY LANGUAGE, because a word means nothing without the language it was looked up in and a reader of two
// languages saves the same spelling twice. The heading is the language's NAME, not the dictionary's tag: "en" and
// "en-US" are one heading, and each word keeps its own tag for the way it is drawn.
//
// A WORD IS NOT RETYPED HERE. What was saved is the word; the only thing a reader changes on this screen is their own
// note, and the only other press is delete, which asks first because the phone loses the word too.
//
// A COUNT IS NOT PRINTED, and the list is the page's own length: a reader's saved words are read down the page, not in a box.

// group — the list by language name, each language's words in the order the server sent them (newest first).
export function groupByLanguage(words) {
  const groups = new Map()
  for (const w of words) {
    const name = languageLabel(w.language)
    if (!groups.has(name)) groups.set(name, [])
    groups.get(name).push(w)
  }
  return [...groups.entries()].sort(([a], [b]) => a.localeCompare(b)).map(([name, items]) => ({ name, items }))
}

export function SavedWordsCard() {
  const [words, setWords] = useState(null)
  const [error, setError] = useState('')
  const [editing, setEditing] = useState(null)
  const { ask, confirmDialog } = useConfirm()

  const refresh = useCallback(async () => {
    const r = await json('GET', '/saved-words')
    if (r.ok && r.data) setWords(r.data.saved_words || [])
    else if (r.status !== 404) setError(errText(r, t('error.generic')))
  }, [])
  useEffect(() => { refresh() }, [refresh])

  async function remove(w) {
    if (!(await ask(t('settings.savedwords.delete.confirm', { word: w.word }), {
      confirmLabel: t('common.action.delete.label'), danger: true, reversible: false, note: t('settings.savedwords.delete.note'),
    }))) return
    setError('')
    const r = await json('DELETE', `/saved-words/${w.id}`)
    if (!r.ok) setError(errText(r, t('error.generic')))
    await refresh()
  }

  if (!words) return null
  return (
    <Card>
      {confirmDialog}
      <PrefGroup title={t('settings.savedwords.title')} sub={t('settings.savedwords.sub')}>
        {words.length === 0 && <p style={{ fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }}>{t('settings.savedwords.empty')}</p>}
        {groupByLanguage(words).map((g, i) => (
          // A heading stands off the buttons above it, or it reads as the foot of that word.
          <section key={g.name} aria-label={g.name} style={{ marginTop: i ? 'var(--row)' : 0 }}>
            <MonoLabel>{g.name}</MonoLabel>
              <ul style={{ listStyle: 'none', margin: 0, padding: 0, display: 'flex', flexDirection: 'column', gap: 'var(--row)' }}>
                {g.items.map((w) => (
                  <li key={w.id} aria-label={w.word} style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 'var(--row)' }}>
                    <div>
                      <b dir="auto" lang={w.language} style={{ fontSize: 'var(--type-ui-15)' }}>{w.word}</b>
                      {w.note && <div dir="auto" style={{ fontSize: 'var(--type-ui-13)', color: 'var(--soft)', whiteSpace: 'pre-wrap' }}>{w.note}</div>}
                    </div>
                    <div style={{ display: 'flex', gap: 'var(--row)' }}>
                      <GhostButton type="button" className="wraps-to-fit" icon={<IconEdit />} keepLabel aria-label={t('settings.savedwords.edit.aria', { word: w.word })} onClick={() => setEditing(w)}>
                        {t('settings.savedwords.edit.label')}
                      </GhostButton>
                      <GhostButton type="button" className="wraps-to-fit" icon={<IconDelete />} keepLabel aria-label={t('settings.savedwords.delete.aria', { word: w.word })} onClick={() => remove(w)}>
                        {t('settings.savedwords.delete.label')}
                      </GhostButton>
                    </div>
                  </li>
                ))}
              </ul>
          </section>
        ))}
        <ErrorText>{error}</ErrorText>
      </PrefGroup>

      {editing && (
        <NoteDialog
          key={editing.id}
          word={editing}
          onClose={() => setEditing(null)}
          onDone={() => { setEditing(null); refresh() }}
        />
      )}
    </Card>
  )
}

// The note's text is held here, above the form, so the dialog's ✓ can be told whether it differs.
function NoteDialog({ word, onClose, onDone }) {
  const [note, setNote] = useState(word.note || '')
  return (
    <FormModal
      onClose={onClose}
      title={t('settings.savedwords.dialog.title', { word: word.word })}
      maxWidth={460}
      dirty={note !== (word.note || '') ? 1 : 0}
      saveTip={t('settings.savedwords.save.tip')}
    >
      {/* A CHILD, because useFormHost reads the context FormModal puts around its children. */}
      <NoteForm word={word} note={note} setNote={setNote} onDone={onDone} />
    </FormModal>
  )
}

function NoteForm({ word, note, setNote, onDone }) {
  const [problem, setProblem] = useState('')
  const [saving, setSaving] = useState(false)
  const host = useFormHost(saving ? t('common.action.save.busy') : '')

  const save = async () => {
    if (saving) return
    setSaving(true)
    const r = await json('PATCH', `/saved-words/${word.id}`, { note })
    setSaving(false)
    if (!r.ok) return setProblem(errText(r, t('error.generic')))
    onDone()
  }

  return (
    <form id={host?.formId} style={{ display: 'flex', flexDirection: 'column', gap: 'var(--row)' }} onSubmit={(e) => { e.preventDefault(); save() }}>
      <FieldShell label={t('settings.savedwords.note.label')}>
        <ProseArea rows="4" maxLength={2000} language={word.language} value={note} onChange={(e) => setNote(e.target.value)} />
      </FieldShell>
      <ErrorText>{problem}</ErrorText>
    </form>
  )
}
