import { useCallback, useEffect, useRef, useState } from 'react'
import { errText, json } from './api.js'
import { Card, ErrorText, GhostButton, IconDelete, IconDownload, InfoDot, StickerButton } from './ui.jsx'
import { PrefGroup } from './prefRow.jsx'
import { t } from './i18n.js'

// speechModelsCard.jsx — the speech models the server holds for the Android app, on Settings > Server, admin only
// (ADR-0944, over the routes of ADR-0941).
//
// WHAT IS HERE. One row per model: its name, size, where it stands (Not on the server, Fetching, Ready, Failed), its
// licences behind the dot beside its name, and the one action that fits: Fetch to server when it is absent or failed, Remove from server when it is
// ready. While one is fetching the row links to Jobs, where the per-file log is. THERE IS NO STOP: the server has no
// route to stop a fetch, so a button for it would be a promise nothing keeps.
//
// NOTHING IS GREYED OUT AND NOTHING ASKS TWICE. Every button stays pressable while a request is out (a second press on
// the one that is running is dropped here instead), and Remove has no confirmation dialog because a phone that already
// has the model keeps it and the server can fetch it again. A refusal or a failure stays on the card in the server's own
// words. It is not a toast, which is gone before it has been read.
//
// THE CARD ASKS AGAIN, QUIETLY, every few seconds while any model is fetching and stops when none is.
//
// NOT GATED ON THE `speech-models` CAPABILITY, on purpose: this page ships inside the same binary as the routes, so the
// capability cannot be missing from the server that served it. A server that does not know the route (a proxy or an
// older build in front) answers 404 and the card draws nothing.

const soft = { fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }
const bad = { fontSize: 'var(--type-ui-13)', color: 'var(--error)' }
const POLL_MS = 3000

// The models the server offers (ADR-0941, ADR-0977), by the word the card gives each. An id this table does not know is shown
// as the server names it.
const NAME = {
  'whisper-tiny.en-int8': 'tiny',
  'whisper-base.en-int8': 'base',
  'whisper-tiny-attention-int8': 'tiny-timed',
  'whisper-base-attention-int8': 'base-timed',
}

// The state is the thing a row is read for, so it is in the ink and not the grey of the size beside it.
const STATE_INK = { ready: 'var(--ok)', failed: 'var(--error)' }

const megabytes = (bytes) => t('settings.speech.size', { n: Math.round((bytes || 0) / 1e6) })

// SpeechModelsCard. `onJobs` opens Settings > Jobs, where the fetch job is.
export function SpeechModelsCard({ onJobs = null }) {
  const [models, setModels] = useState(null)
  const [error, setError] = useState('')
  // A refused press is said under the model that was pressed, not at the foot of the card, three models away.
  const [refusal, setRefusal] = useState(null) // { id, words }
  const [flash, setFlash] = useState('')
  // The models with a request out, so a second press on one of them is ignored rather than sent again.
  const busy = useRef(new Set())

  const refresh = useCallback(async () => {
    const r = await json('GET', '/models/speech')
    if (r.ok && r.data) setModels(r.data.models || [])
    else if (r.status !== 404) setError((e) => e || errText(r, t('error.generic')))
  }, [])

  useEffect(() => { refresh() }, [refresh])

  const fetching = !!models?.some((m) => m.state === 'fetching')
  useEffect(() => {
    if (!fetching) return
    const id = globalThis.setInterval(refresh, POLL_MS)
    return () => globalThis.clearInterval(id)
  }, [fetching, refresh])

  if (!models || models.length === 0) return null

  async function act(id, method, path, done) {
    if (busy.current.has(id)) return
    busy.current.add(id)
    setError('')
    setRefusal(null)
    setFlash('')
    try {
      const r = await json(method, path)
      if (!r.ok) setRefusal({ id, words: errText(r, t('error.generic')) })
      else if (done) setFlash(done)
      await refresh()
    } finally {
      busy.current.delete(id)
    }
  }

  const fetchModel = (m) => act(m.id, 'POST', `/admin/models/speech/${encodeURIComponent(m.id)}/fetch`)
  const removeModel = (m) => act(m.id, 'DELETE', `/admin/models/speech/${encodeURIComponent(m.id)}`, t('settings.speech.removed'))

  const ready = models.filter((m) => m.state === 'ready')
  const disk = ready.reduce((n, m) => n + (m.size_bytes || 0), 0)

  return (
    <Card>
      <PrefGroup
        title={t('settings.speech.title')}
        aside={<span role="status" data-state={ready.length === models.length ? 'ready' : 'partial'}>{t('settings.speech.count', { ready: ready.length, total: models.length })}</span>}
      >
        <p style={soft}>{t('settings.speech.intro')}</p>

        <ul className="mt-3" style={{ listStyle: 'none', margin: 0, padding: 0, display: 'flex', flexDirection: 'column', gap: 'var(--row)' }}>
          {models.map((m) => {
            const name = NAME[m.id] ? t(`settings.speech.model.${NAME[m.id]}`) : m.id
            const canFetch = m.state === 'absent' || m.state === 'failed'
            return (
              <li key={m.id} aria-label={name} style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 'var(--row)', borderTop: '1px solid var(--line)', paddingTop: 'var(--row)' }}>
                <div>
                  <span className="flex items-baseline gap-1.5">
                    <b>{name}</b>
                    {/* WHOSE MODEL AND UNDER WHAT TERMS is read once, so it waits behind the dot. */}
                    <InfoDot title={t('settings.speech.licence.title', { name })} text={t('settings.speech.licence.body', { licence: m.licence })} />
                  </span>
                  <div style={soft}>
                    {megabytes(m.size_bytes)}{' · '}
                    <span data-state={m.state} style={{ color: STATE_INK[m.state] || 'var(--ink)', fontWeight: 600 }}>{t(`settings.speech.state.${m.state}`)}</span>{' '}
                    {m.state === 'fetching' && onJobs && (
                      <button type="button" className="tp-link" onClick={onJobs}>{t('settings.speech.job.link')}</button>
                    )}
                  </div>
                  {m.state === 'failed' && m.message && <p style={bad}>{m.message}</p>}
                </div>
                <div className="flex flex-wrap gap-2">
                  {canFetch && (
                    <StickerButton type="button" className="wraps-to-fit" icon={<IconDownload />} keepLabel onClick={() => fetchModel(m)}>
                      {t('settings.speech.fetch.action')}
                    </StickerButton>
                  )}
                  {m.state === 'ready' && (
                    <GhostButton type="button" className="wraps-to-fit" icon={<IconDelete />} keepLabel onClick={() => removeModel(m)}>
                      {t('settings.speech.remove.action')}
                    </GhostButton>
                  )}
                </div>
                {refusal?.id === m.id && <div style={{ flexBasis: '100%' }}><ErrorText>{refusal.words}</ErrorText></div>}
              </li>
            )
          })}
        </ul>

        <p className="mt-3" style={soft}>{t('settings.speech.disk', { n: Math.round(disk / 1e6) })}</p>
        <ErrorText>{error}</ErrorText>
        {flash && <p role="status" style={soft}>{flash}</p>}
      </PrefGroup>
    </Card>
  )
}
