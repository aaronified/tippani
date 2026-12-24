import { useCallback, useEffect, useState } from 'react'
import { apiURL, errText, json, upload } from './api.js'
import { Card, ErrorText, Field, MonoLabel, FormModal, GhostButton, IconDelete, IconUpload, Select, useConfirm, useFilePick, useFormHost } from './ui.jsx'
import { PrefGroup } from './prefRow.jsx'
import { t } from './i18n.js'

// fontsCard.jsx — the typefaces a reader has, on Settings > Language and font (ADR-0969).
//
// TWO LISTS. The three ebook faces the app ships (Libron, Atkinson Hyperlegible, Literata) cannot be deleted and are
// there before anything loads; the reader's own are the server's list, so a font added from the phone appears here and
// one added here appears on the phone with nothing to sync by hand.
//
// EVERY FAMILY IS PRINTED IN ITSELF. An uploaded face is registered as a FontFace under a name of its own (the id and the
// file's digest, so a replaced file is a new face and not the stale one), never a class a stylesheet has to know about.
// A face that fails to load leaves its row printed in the page's own font, which is honest: the row is still there to delete.
//
// THE FILE IS PICKED, THEN EACH ONE ASKS ITS THREE QUESTIONS. Family, style and weight default from the file's name
// ("Literata-BoldItalic.ttf" is Literata, italic, 700), so the common case is one press of the tick per file.

const ACCEPT = '.ttf,.otf,.woff2,font/ttf,font/otf,font/woff2'

// The shipped ones, with the variants each carries.
export const BUILT_IN = ['Libron', 'Atkinson Hyperlegible', 'Literata']

// The words are keys written out, not built from the weight, so the scan that finds an unused key can find these.
const weightOptions = () => [
  ['100', t('settings.fonts.weight.thin')], ['200', t('settings.fonts.weight.extralight')],
  ['300', t('settings.fonts.weight.light')], ['400', t('settings.fonts.weight.regular')],
  ['500', t('settings.fonts.weight.medium')], ['600', t('settings.fonts.weight.semibold')],
  ['700', t('settings.fonts.weight.bold')], ['800', t('settings.fonts.weight.extrabold')],
  ['900', t('settings.fonts.weight.black')],
].map(([n, word]) => [n, `${n} ${word}`])
const styleWord = (style) => (style === 'italic' ? t('settings.fonts.style.italic') : t('settings.fonts.style.normal'))
const WEIGHT_WORDS = {
  thin: 100, hairline: 100, extralight: 200, ultralight: 200, light: 300, regular: 400, normal: 400, book: 400,
  medium: 500, semibold: 600, demibold: 600, bold: 700, extrabold: 800, ultrabold: 800, black: 900, heavy: 900,
}

// guessFace — family, style and weight from a file name. Pure, and the only reason the form can open with sensible answers.
export function guessFace(filename) {
  const base = String(filename || '').replace(/\.[^.]*$/, '').replace(/([a-z])([A-Z])/g, '$1 $2').replace(/[_-]+/g, ' ')
  let style = 'normal'
  let weight = 400
  const keep = []
  const words = base.split(/\s+/).filter(Boolean)
  for (let i = 0; i < words.length; i++) {
    const w = words[i].toLowerCase()
    const two = (words[i] + (words[i + 1] || '')).toLowerCase()
    if (w === 'italic' || w === 'oblique') { style = 'italic'; continue }
    if (WEIGHT_WORDS[two] && /^(extra|ultra|semi|demi)$/.test(w)) { weight = WEIGHT_WORDS[two]; i++; continue }
    if (WEIGHT_WORDS[w]) { weight = WEIGHT_WORDS[w]; continue }
    keep.push(words[i])
  }
  const family = keep.join(' ').slice(0, 80) || 'Uploaded font'
  return { family, style, weight }
}

const kilobytes = (bytes) => (bytes >= 1048576 ? `${(bytes / 1048576).toFixed(1)} MB` : `${Math.max(1, Math.round(bytes / 1024))} KB`)

// The face a row prints itself in: loaded once per (id, digest). Best effort, like the app's own registration.
const loaded = new Set()
function faceName(f) {
  return `TippaniFont${f.id}x${String(f.sha256 || '').slice(0, 8)}`
}
async function ensureFace(f) {
  const name = faceName(f)
  if (loaded.has(name)) return
  if (typeof document === 'undefined' || !document.fonts || typeof FontFace === 'undefined') return
  loaded.add(name)
  try {
    const face = new FontFace(name, `url(${apiURL(`/fonts/${f.id}/file`)})`, { style: f.style, weight: String(f.weight) })
    await face.load()
    document.fonts.add(face)
  } catch {
    loaded.delete(name)
  }
}

export function FontsCard() {
  const [fonts, setFonts] = useState(null)
  const [error, setError] = useState('')
  const [queue, setQueue] = useState([]) // files waiting for their three answers
  const { ask, confirmDialog } = useConfirm()

  const refresh = useCallback(async () => {
    const r = await json('GET', '/fonts')
    if (r.ok && r.data) {
      setFonts(r.data.fonts || [])
      await Promise.all((r.data.fonts || []).map(ensureFace))
      setFonts((cur) => (cur ? cur.slice() : cur))
    } else if (r.status !== 404) {
      setError(errText(r, t('error.generic')))
    }
  }, [])
  useEffect(() => { refresh() }, [refresh])

  const pick = useFilePick({
    accept: ACCEPT,
    multiple: true,
    ariaLabel: t('settings.fonts.upload.label'),
    onFiles: (files) => { setError(''); setQueue((q) => [...q, ...files]) },
  })

  async function remove(f) {
    if (!(await ask(t('settings.fonts.delete.confirm', { name: f.family }), {
      confirmLabel: t('common.action.delete.label'), danger: true, reversible: false, note: t('settings.fonts.delete.note'),
    }))) return
    setError('')
    const r = await json('DELETE', `/fonts/${f.id}`)
    if (!r.ok) setError(errText(r, t('error.generic')))
    await refresh()
  }

  if (!fonts) return null
  const next = queue[0]
  return (
    <Card>
      {confirmDialog}
      <PrefGroup title={t('settings.fonts.title')} sub={t('settings.fonts.sub')}>
        <MonoLabel>{t('settings.fonts.builtin.title')}</MonoLabel>
        <ul style={{ listStyle: 'none', margin: 0, padding: 0, display: 'flex', flexDirection: 'column', gap: 'var(--row)' }}>
          {BUILT_IN.map((family) => (
            <li key={family}>
              <b lang="en" style={{ fontFamily: `'${family}', serif`, fontSize: 'var(--type-ui-15)' }}>{family}</b>
              <div style={{ fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }}>{t('settings.fonts.builtin.note')}</div>
            </li>
          ))}
        </ul>

        {/* THE SAME 8px THE LINE ABOVE "Built in" LEAVES. The margin is on a box, because a label is inline and drops it. */}
        <div className="mt-2">
          <MonoLabel>{t('settings.fonts.yours.title')}</MonoLabel>
        </div>
        {fonts.length === 0 && <p style={{ fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }}>{t('settings.fonts.yours.empty')}</p>}
        <ul style={{ listStyle: 'none', margin: 0, padding: 0, display: 'flex', flexDirection: 'column', gap: 'var(--row)' }}>
          {fonts.map((f) => (
            <li key={f.id} aria-label={f.family} style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 'var(--row)' }}>
              <div>
                <b style={{ fontFamily: `'${faceName(f)}', serif`, fontStyle: f.style, fontWeight: f.weight, fontSize: 'var(--type-ui-15)' }}>{f.family}</b>
                <div style={{ fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }}>
                  {t('settings.fonts.detail', {
                    style: styleWord(f.style),
                    weight: f.weight,
                    format: String(f.format).toUpperCase(),
                    size: kilobytes(f.size || 0),
                  })}
                </div>
              </div>
              <GhostButton type="button" className="wraps-to-fit" icon={<IconDelete />} keepLabel onClick={() => remove(f)}>
                {t('settings.fonts.delete.label')}
              </GhostButton>
            </li>
          ))}
        </ul>

        <div className="mt-3">
          <GhostButton type="button" className="wraps-to-fit" icon={<IconUpload />} keepLabel title={t('settings.fonts.upload.tip')} onClick={pick.open}>
            {t('settings.fonts.upload.label')}
          </GhostButton>
          {pick.input}
        </div>
        <ErrorText>{error}</ErrorText>
      </PrefGroup>

      {next && (
        <FormModal
          key={queue.length + next.name}
          onClose={() => setQueue((q) => q.slice(1))}
          title={t('settings.fonts.dialog.title', { name: next.name })}
          maxWidth={460}
          dirty={true}
          closeDanger
          saveTip={t('settings.fonts.save.tip')}
        >
          {/* A CHILD, because useFormHost reads the context FormModal puts around its children. */}
          <FontForm file={next} onDone={() => { setQueue((q) => q.slice(1)); refresh() }} />
        </FormModal>
      )}
    </Card>
  )
}

function FontForm({ file, onDone }) {
  const guess = guessFace(file.name)
  const [family, setFamily] = useState(guess.family)
  const [style, setStyle] = useState(guess.style)
  const [weight, setWeight] = useState(String(guess.weight))
  const [problem, setProblem] = useState('')
  const [saving, setSaving] = useState(false)

  const blocked = saving ? t('common.action.save.busy') : family.trim() ? '' : t('settings.fonts.family.blocked')
  const host = useFormHost(blocked)

  const save = async () => {
    if (blocked) return
    setSaving(true)
    const r = await upload('/fonts', file, { family: family.trim(), style, weight })
    setSaving(false)
    if (!r.ok) return setProblem(errText(r, t('error.upload.generic')))
    onDone()
  }

  return (
    <form id={host?.formId} style={{ display: 'flex', flexDirection: 'column', gap: 'var(--row)' }} onSubmit={(e) => { e.preventDefault(); save() }}>
      <Field label={t('settings.fonts.family.label')} value={family} maxLength={80} nameCase onChange={(e) => setFamily(e.target.value)} />
      <Select
        ariaLabel={t('settings.fonts.style.label')}
        value={style}
        onChange={setStyle}
        options={[['normal', styleWord('normal')], ['italic', styleWord('italic')]]}
      />
      <Select
        ariaLabel={t('settings.fonts.weight.label')}
        value={weight}
        onChange={setWeight}
        options={weightOptions()}
      />
      <ErrorText>{problem}</ErrorText>
    </form>
  )
}
