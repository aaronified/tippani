import { useEffect, useState } from 'react'
import { errText, json } from './api.js'
import { when } from './absCard.jsx'
import { CheckBox, ErrorText, IconBooks, IconButton } from './ui.jsx'
import { t } from './i18n.js'

// koreaderShelf.jsx — a book's KOReader control: put this book on a device's shelf, or take it off (ADR-0972, ADR-0974).
//
// ONE PANEL, ASKED WHEN OPENED. The hero's button opens a panel of the work's own kind (the same chrome Details wears), and the
// panel asks the server for the reader's devices, the book's files and each device's shelf at that moment. Nothing is cached on
// the page and nothing is asked on a timer: a shelf changed from another tab is read afresh by opening the panel again.
//
// DISABLED WITH A REASON, NOT HIDDEN. A book with no ebook in a library folder has nothing to send, so every box is greyed and
// the sentence beside them says why, in the words a reader can act on (attach a file from a library folder). The server says the
// same with a 409 if a press gets through anyway, and that answer is shown as it comes, in plain words, under the row.
//
// WHAT COUNTS AS "AN EBOOK IN A LIBRARY FOLDER" is the server's own rule: a source of origin 'mount' whose format is one of the
// three KOReader opens. It is repeated here only to grey the boxes before a press; the server remains the authority.

const EBOOKS = new Set(['epub', 'pdf', 'mobi'])
const soft = { fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }
const stack = { display: 'flex', flexDirection: 'column', gap: 'var(--row)' }

// KOReaderShelfPanel — the panel's body.
function KOReaderShelfPanel({ bookId }) {
  const [state, setState] = useState(null) // { devices, shelves: {deviceId: bool}, eligible }
  const [loadError, setLoadError] = useState('')
  const [errors, setErrors] = useState({}) // deviceId -> message
  const [said, setSaid] = useState('')

  useEffect(() => {
    let live = true
    ;(async () => {
      const [dev, src] = await Promise.all([
        json('GET', '/koreader/devices'),
        json('GET', `/sources?subject=book&subject_id=${bookId}`),
      ])
      if (!live) return
      if (!dev.ok) return setLoadError(errText(dev, t('common.work.koreader.failed')))
      const devices = dev.data?.devices || []
      const shelves = {}
      await Promise.all(devices.map(async (d) => {
        const r = await json('GET', `/koreader/devices/${d.id}/shelf`)
        shelves[d.id] = !!r.ok && (r.data?.books || []).some((b) => b.book_id === bookId)
      }))
      if (!live) return
      const rows = src.ok ? src.data?.sources || [] : []
      setState({ devices, shelves, eligible: rows.some((s) => s.origin === 'mount' && EBOOKS.has(s.format)) })
    })()
    return () => { live = false }
  }, [bookId])

  async function set(d, on) {
    setSaid('')
    setErrors((e) => ({ ...e, [d.id]: '' }))
    const r = await json(on ? 'PUT' : 'DELETE', `/koreader/devices/${d.id}/shelf/${bookId}`)
    if (!r.ok) return setErrors((e) => ({ ...e, [d.id]: errText(r, t('error.generic')) }))
    setState((s) => ({ ...s, shelves: { ...s.shelves, [d.id]: on } }))
    setSaid(t(on ? 'common.work.koreader.added' : 'common.work.koreader.removed', { name: d.name }))
  }

  if (loadError) return <ErrorText>{loadError}</ErrorText>
  if (!state) return null
  const { devices, shelves, eligible } = state

  return (
    // THE PANEL'S OWN INSET IS FOR ROWS THAT BRING THEIR OWN; these words bring none and sat against its edge.
    <div style={{ ...stack, paddingBlock: 'var(--row)' }}>
      <p style={soft}>{t('common.work.koreader.intro')}</p>
      {!eligible && <p role="alert" style={{ fontSize: 'var(--type-ui-13)', color: 'var(--error)' }}>{t('common.work.koreader.nofile')}</p>}
      {devices.length === 0 ? (
        <p style={soft}>{t('common.work.koreader.none')}</p>
      ) : (
        <ul style={{ ...stack, margin: 0, padding: 0, listStyle: 'none' }}>
          {devices.map((d) => (
            <li key={d.id} style={stack}>
              <label className="flex items-center gap-3">
                <CheckBox
                  checked={!!shelves[d.id]}
                  disabled={!eligible && !shelves[d.id]}
                  ariaLabel={t('common.work.koreader.device.aria', { name: d.name })}
                  onChange={(on) => set(d, on)}
                />
                <span style={{ flex: '1 1 0', minWidth: 0 }}>
                  <strong>{d.name}</strong>
                  <span style={{ ...soft, display: 'block' }}>
                    {d.last_seen_at ? t('common.work.koreader.device.sub', { when: when(d.last_seen_at) }) : t('common.work.koreader.device.unseen')}
                  </span>
                </span>
              </label>
              {errors[d.id] && <ErrorText>{errors[d.id]}</ErrorText>}
            </li>
          ))}
        </ul>
      )}
      {said && <p role="status" style={soft}>{said}</p>}
    </div>
  )
}

// koreaderShelfPanel — the descriptor `usePanelStack().open` takes.
export function koreaderShelfPanel(book) {
  return {
    title: t('common.work.koreader.title'),
    render: () => <KOReaderShelfPanel bookId={book.id} />,
  }
}

// KOReaderControl — the hero's button. A book only: films, shows and games have no ebook.
export function KOReaderControl({ stack: panels, book }) {
  return (
    <IconButton
      icon={<IconBooks />}
      label={t('common.work.koreader.label')}
      keepLabel
      ariaLabel={t('common.work.koreader.label')}
      tooltip={t('common.work.koreader.tip')}
      onClick={() => panels.open(koreaderShelfPanel(book))}
    />
  )
}
