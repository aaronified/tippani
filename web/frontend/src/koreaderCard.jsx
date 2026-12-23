import { useCallback, useEffect, useRef, useState } from 'react'
import { copyText, errText, json } from './api.js'
import { Card, ErrorText, GhostButton, IconBooks, IconCheck, IconKey, MonoLabel, StickerButton, Tally, toast } from './ui.jsx'
import { PrefGroup } from './prefRow.jsx'
import { when } from './absCard.jsx'
import { t } from './i18n.js'

// koreaderCard.jsx — the reader's KOReaders, on Settings > Server (ADR-0972, ADR-0973; this screen is ADR-0974).
//
// WHAT IS HERE. Where a KOReader should point, a button that makes a pairing code, one numbered list of what to do (four of
// its steps tick themselves), the devices already paired and when each was last heard from, and the catalogue address for
// KOReader's own OPDS browser. WHICH BOOKS GO TO WHICH DEVICE IS NOT HERE: that is chosen on a book's own page, where the book
// is, and this card says so in one line.
//
// A STEP IS TICKED BY WHAT THE SERVER HAS HEARD, never by the reader saying they did it. The server answers the four facts and
// this card draws them. It asks when the card opens, when Check again is pressed, when the code is made and when the tab is
// shown again after the reader has been away at the device. NOTHING ASKS ON A TIMER: the app's rule is that nothing wakes on a
// clock, and a reader who has just pressed a button on an e-reader can press one here.
//
// THE CODE IS SHOWN ONCE, in the answer to the press that made it, and is not kept: it is spent by the plugin that claims it.

const soft = { fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }
const stack = { display: 'flex', flexDirection: 'column', gap: 'var(--row)' }

// The four steps, in the order a reader does them. `key` is the server's name for the fact, `copy` the locale key of the words.
const STEPS = [
  ['paired', 'settings.koreader.step.paired'],
  ['connected', 'settings.koreader.step.connected'],
  ['progress_sent', 'settings.koreader.step.progress'],
  ['notes_sent', 'settings.koreader.step.notes'],
]

// minutesLeft — whole minutes until a stamp, never below one while it is still ahead of now.
function minutesLeft(stamp, now = Date.now()) {
  const at = Date.parse(stamp)
  if (!stamp || Number.isNaN(at)) return 0
  return Math.max(0, Math.ceil((at - now) / 60000))
}

// CopyButton — puts `value` on the clipboard and says so in the toast every other copy in the app speaks through, so
// nothing on the card moves. `label` names what is copied, since there are three of these on one card.
function CopyButton({ label, value }) {
  async function copy() {
    const ok = await copyText(value)
    toast(ok ? t('common.toast.copied') : t('error.copy.generic'))
  }
  return (
    <GhostButton type="button" keepLabel onClick={copy} aria-label={`${t('settings.koreader.copy.label')} ${label}`}>
      {t('settings.koreader.copy.label')}
    </GhostButton>
  )
}

// ReadOnlyLine — an address the reader copies out. A field rather than a paragraph, so a long address scrolls instead of
// wrapping and a thumb can select all of it.
function ReadOnlyLine({ label, value, note }) {
  return (
    <div className="form-measure" style={stack}>
      <div className="flex flex-wrap items-center gap-2">
        <input className="tp-input" style={{ flex: '1 1 16ch' }} aria-label={label} value={value} readOnly spellCheck={false} onFocus={(e) => e.target.select()} />
        <CopyButton label={label} value={value} />
      </div>
      {note && <p style={soft}>{note}</p>}
    </div>
  )
}

// KOReaderCard.
export function KOReaderCard() {
  const [setup, setSetup] = useState(null)
  const [code, setCode] = useState(null) // { code, minutes }
  const [error, setError] = useState('')
  // An answer to a question asked before a later one is stale: the card keeps the newest only.
  const seq = useRef(0)

  const refresh = useCallback(async () => {
    const mine = ++seq.current
    const r = await json('GET', '/koreader/setup')
    if (mine !== seq.current) return
    if (r.ok && r.data) {
      setSetup(r.data)
      setError('')
    } else setError(errText(r, t('settings.koreader.failed')))
  }, [])

  useEffect(() => { refresh() }, [refresh])

  // Coming back to this tab from the device is the moment the steps have usually moved.
  useEffect(() => {
    const onShow = () => { if (document.visibilityState === 'visible') refresh() }
    document.addEventListener('visibilitychange', onShow)
    return () => document.removeEventListener('visibilitychange', onShow)
  }, [refresh])

  async function makeCode() {
    setError('')
    const mine = ++seq.current
    const r = await json('POST', '/koreader/setup')
    if (mine !== seq.current) return
    if (!r.ok || !r.data) return setError(errText(r, t('settings.koreader.code.failed')))
    setSetup(r.data)
    setCode({ code: r.data.code, minutes: minutesLeft(r.data.expires_at) })
  }

  if (!setup) {
    return error ? (
      <Card><ErrorText>{error}</ErrorText></Card>
    ) : null
  }

  const devices = setup.devices || []
  const steps = setup.steps || {}
  const pill = steps.connected ? 'connected' : steps.paired ? 'paired' : 'off'
  const opds = `${setup.server_address || ''}/opds/`

  return (
    <Card>
      <PrefGroup
        title={t('settings.koreader.title')}
        aside={<span role="status" data-state={pill}>{t(`settings.koreader.pill.${pill}`)}</span>}
      >
        <p style={soft}>{t('settings.koreader.intro')}</p>

        <div className="mt-3" style={stack}>
          <ReadOnlyLine label={t('settings.koreader.address.label')} value={setup.server_address || ''} note={t('settings.koreader.address.note')} />

          <div className="flex flex-wrap items-center gap-2">
            <StickerButton type="button" icon={<IconKey />} keepLabel onClick={makeCode} style={{ maxWidth: '100%', whiteSpace: 'normal' }}>{t('settings.koreader.code.make')}</StickerButton>
          </div>
          {/* THE CODE IS READ OFF AND TYPED INTO A DEVICE, so it is large plain type and not a box, which reads as
              something to fill in. One tap selects the whole of it. */}
          {code && (
            <div style={stack}>
              <div className="flex flex-wrap items-center gap-3">
                <output className="pair-code" aria-label={t('settings.koreader.code.label')}>{code.code}</output>
                <CopyButton label={t('settings.koreader.code.label')} value={code.code} />
              </div>
              <p style={soft}>{t('settings.koreader.code.note', { count: code.minutes })}</p>
            </div>
          )}
        </div>

        <div className="mt-3" style={stack}>
          <MonoLabel>{t('settings.koreader.steps.label')}</MonoLabel>
          {/* ONE LIST, copying the plugin over included, because it is the first thing to do. The server cannot hear that
              one, so it has no Heard or Waiting of its own. */}
          <ol style={{ ...stack, margin: 0, padding: 0, listStyle: 'none' }}>
            {[['install', 'settings.koreader.install'], ...STEPS].map(([key, copy], i) => {
              const heard = key !== 'install'
              const done = !!steps[key]
              return (
                <li key={key} className="flex items-baseline gap-2" data-done={heard ? String(done) : undefined}>
                  <span style={{ flex: 'none', minWidth: '1.5em' }}>{i + 1}.</span>
                  <span className="flex flex-wrap items-baseline justify-between gap-x-3" style={{ flex: '1 1 0', minWidth: 0 }}>
                    <span style={{ flex: '1 1 24ch', minWidth: 0 }}>{t(copy)}</span>
                    {heard && (
                      <span className="inline-flex items-center gap-1" style={soft}>
                        {done && <span aria-hidden="true" className="inline-flex" style={{ color: 'var(--accent)' }}><IconCheck size={16} /></span>}
                        {done ? t('settings.koreader.step.done') : t('settings.koreader.step.waiting')}
                      </span>
                    )}
                  </span>
                </li>
              )
            })}
          </ol>
          <div className="flex flex-wrap gap-2">
            <GhostButton type="button" keepLabel onClick={refresh}>{t('settings.koreader.steps.refresh')}</GhostButton>
          </div>
        </div>

        <div className="mt-3" style={stack}>
          <MonoLabel>{t('settings.koreader.devices.label')}</MonoLabel>
          {devices.length === 0 ? (
            <p style={soft}>{t('settings.koreader.devices.none')}</p>
          ) : (
            <ul style={{ ...stack, margin: 0, padding: 0, listStyle: 'none' }}>
              {devices.map((d) => (
                <li key={d.id} className="flex flex-wrap items-baseline gap-2">
                  <strong style={{ flex: '1 1 12ch', minWidth: 0 }}>{d.name}</strong>
                  <span style={soft}>
                    {d.last_seen_at ? t('settings.koreader.device.seen', { when: when(d.last_seen_at) }) : t('settings.koreader.device.unseen')}
                  </span>
                  <Tally n={d.shelf_count} icon={<IconBooks size={16} />} word={t('settings.koreader.device.books')} />
                </li>
              ))}
            </ul>
          )}
          <p style={soft}>{t('settings.koreader.shelf.note')}</p>
        </div>

        <div className="mt-3">
          <ReadOnlyLine label={t('settings.koreader.opds.label')} value={opds} note={t('settings.koreader.opds.note')} />
        </div>

        {error && <div className="mt-3"><ErrorText>{error}</ErrorText></div>}
      </PrefGroup>
    </Card>
  )
}
