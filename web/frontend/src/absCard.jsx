import { useCallback, useEffect, useRef, useState } from 'react'
import { errText, json } from './api.js'
import { Card, CheckBox, ErrorText, Field, GhostButton, IconDelete, IconKey, IconJobs, IconCheck, StickerButton } from './ui.jsx'
import { PrefGroup } from './prefRow.jsx'
import { t } from './i18n.js'

// absCard.jsx — the reader's Audiobookshelf, on Settings > Server (ADR-0937).
//
// WHAT IS HERE AND WHAT IS NOT. Connecting, choosing which book libraries to keep the same, pressing Sync, and
// disconnecting. There is no player, no browse and no listening on this card, on purpose: the server mirrors books and
// progress, and listening is Audiobookshelf's own player or the Android app.
//
// NOTHING IS GREYED OUT AND NOTHING LOCKS THE SCREEN. Every button stays pressable while a request is out, and Sync now
// answers at once: the server queues a job and the card goes on showing the status, asked again quietly every few
// seconds while one runs. A failure stays under the form in the server's own words. It is not a toast, because a toast
// is gone in four seconds and the reader has not finished reading it.
//
// THE PASSWORD IS USED ONCE. It is sent to connect or to sign in again, and emptied from the field when that works.
// The server never keeps it and neither does this card.

const soft = { fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }
const stack = { display: 'flex', flexDirection: 'column', gap: 'var(--row)' }
const POLL_MS = 3000

// when — "just now", "5 min ago", "3 h ago", "2 d ago". An unreadable stamp says nothing rather than a wrong thing.
export function when(stamp, now = Date.now()) {
  const at = Date.parse(stamp)
  if (!stamp || Number.isNaN(at)) return ''
  const mins = Math.max(0, Math.floor((now - at) / 60000))
  if (mins < 1) return t('settings.abs.ago.now')
  if (mins < 60) return t('settings.abs.ago.minutes', { n: mins })
  if (mins < 1440) return t('settings.abs.ago.hours', { n: Math.floor(mins / 60) })
  return t('settings.abs.ago.days', { n: Math.floor(mins / 1440) })
}

const books = (n) => (n === 1 ? t('settings.abs.linked.one') : t('settings.abs.linked.other', { n }))

// AudiobookshelfCard. `onJobs` opens Settings > Jobs, where the sync job is.
export function AudiobookshelfCard({ onJobs = null }) {
  const [status, setStatus] = useState(null)
  const [libs, setLibs] = useState(null) // null while unasked, [] when ABS has none
  const [picked, setPicked] = useState([])
  const [address, setAddress] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [flash, setFlash] = useState('')
  // A connect was refused, so a box still empty is marked as one of the things it lacked.
  const [refused, setRefused] = useState(false)
  // A reply to a question asked before the latest act is stale: a status read that was in flight when the reader pressed
  // Disconnect must not bring the connection back on the screen.
  const seq = useRef(0)

  const adopt = useCallback((s) => {
    setStatus(s)
    if (s.connected) {
      setAddress((a) => s.address || a)
      setUsername((u) => s.username || u)
    }
  }, [])

  const refresh = useCallback(async () => {
    const mine = ++seq.current
    const r = await json('GET', '/integrations/abs')
    if (mine !== seq.current) return
    if (r.ok && r.data) adopt(r.data)
    else if (!r.ok) setError(errText(r, t('error.generic')))
  }, [adopt])

  useEffect(() => { refresh() }, [refresh])

  const live = !!status?.connected && !status?.needs_login
  useEffect(() => {
    if (!live) return
    // Cleaned up when the card stops being live, so an answer that lands after Disconnect is dropped.
    let dead = false
    json('GET', '/integrations/abs/libraries').then((r) => {
      if (dead) return
      if (r.ok) {
        const list = r.data?.libraries || []
        setLibs(list)
        setPicked(list.filter((l) => l.chosen).map((l) => l.id))
      } else setError(errText(r, t('error.generic')))
    })
    return () => { dead = true }
  }, [live])

  // Asked again, quietly, while a sync is queued or running, so the line under the buttons catches up by itself.
  const syncing = !!status?.syncing
  useEffect(() => {
    if (!syncing) return
    const id = globalThis.setInterval(refresh, POLL_MS)
    return () => globalThis.clearInterval(id)
  }, [syncing, refresh])

  if (!status) return null

  async function connect(e) {
    e.preventDefault()
    setError('')
    setFlash('')
    seq.current++
    const r = await json('PUT', '/integrations/abs', { address: address.trim(), username: username.trim(), password })
    setRefused(!r.ok)
    if (!r.ok) return setError(errText(r, t('error.generic')))
    setPassword('')
    setLibs(null)
    adopt(r.data)
  }

  const unfilled = (value) => ({ 'aria-invalid': (refused && !value.trim()) || undefined })

  async function saveLibraries() {
    setError('')
    setFlash('')
    seq.current++
    const r = await json('PUT', '/integrations/abs/libraries', { libraries: picked })
    if (!r.ok) return setError(errText(r, t('error.generic')))
    adopt(r.data)
    setFlash(t('settings.abs.libraries.saved'))
  }

  async function syncNow() {
    setError('')
    setFlash('')
    const r = await json('POST', '/integrations/abs/sync')
    if (!r.ok) return setError(errText(r, t('error.generic')))
    setFlash(t('settings.abs.sync.started'))
    refresh()
  }

  async function disconnect() {
    setError('')
    setFlash('')
    seq.current++
    const r = await json('DELETE', '/integrations/abs')
    if (!r.ok) return setError(errText(r, t('error.generic')))
    setLibs(null)
    setPicked([])
    setPassword('')
    setRefused(false)
    setStatus({ libraries: [], offline: !!r.data?.offline, ...(r.data || {}), connected: false })
    setFlash(t('settings.abs.disconnected'))
  }

  const needsLogin = !!status.connected && !!status.needs_login
  const pill = needsLogin ? 'needs-login' : status.connected ? 'connected' : 'off'
  const toggle = (id) => setPicked((p) => (p.includes(id) ? p.filter((x) => x !== id) : [...p, id]))
  const hasRun = !!when(status.last_run_at)

  return (
    <Card>
      <PrefGroup
        title={t('settings.abs.title')}
        aside={<span role="status" data-state={pill}>{t(`settings.abs.pill.${pill}`)}</span>}
      >
        <p style={soft}>{t('settings.abs.intro')}</p>

        {status.offline && (
          <p className="mt-3" role="alert" style={{ fontSize: 'var(--type-ui-13)', color: 'var(--error)' }}>{t('settings.abs.offline')}</p>
        )}
        {needsLogin && (
          <p className="mt-3" role="alert" style={{ fontSize: 'var(--type-ui-13)', color: 'var(--error)' }}>{t('settings.abs.needs-login')}</p>
        )}

        {live ? (
          <p className="mt-3" style={soft}>{t('settings.abs.connected-as', { address: status.address, username: status.username })}</p>
        ) : (
          <form onSubmit={connect} className="form-measure mt-3 grid" style={{ gap: 'var(--row)' }}>
            <Field
              label={t('settings.abs.address.label')}
              placeholder={t('settings.abs.address.placeholder')}
              value={address}
              autoComplete="off"
              spellCheck={false}
              {...unfilled(address)}
              onChange={(e) => setAddress(e.target.value)}
            />
            <Field
              label={t('settings.abs.username.label')}
              value={username}
              autoComplete="off"
              spellCheck={false}
              {...unfilled(username)}
              onChange={(e) => setUsername(e.target.value)}
            />
            <Field
              label={t('settings.abs.password.label')}
              type="password"
              placeholder={t('settings.abs.password.placeholder')}
              value={password}
              autoComplete="off"
              {...unfilled(password)}
              onChange={(e) => setPassword(e.target.value)}
            />
            <div className="flex flex-wrap gap-2">
              <StickerButton icon={<IconKey />} keepLabel>
                {needsLogin ? t('settings.abs.signin.action') : t('settings.abs.connect.action')}
              </StickerButton>
              {needsLogin && (
                <GhostButton type="button" icon={<IconDelete />} keepLabel onClick={disconnect}>
                  {t('settings.abs.disconnect.action')}
                </GhostButton>
              )}
            </div>
          </form>
        )}

        {live && (
          <div className="mt-4" style={stack}>
            <fieldset style={{ ...stack, border: 0, padding: 0, margin: 0 }}>
              <legend className="pref-row-label">{t('settings.abs.libraries.label')}</legend>
              {libs === null && <p style={soft}>{t('settings.abs.libraries.loading')}</p>}
              {libs?.length === 0 && <p style={soft}>{t('settings.abs.libraries.none')}</p>}
              {libs?.map((l) => {
                const isBooks = (l.media_type || l.mediaType || 'book') === 'book'
                return (
                  <label key={l.id} className="flex items-center gap-2" style={{ fontSize: 'var(--type-ui-13)' }}>
                    <CheckBox
                      checked={isBooks && picked.includes(l.id)}
                      disabled={!isBooks}
                      ariaLabel={l.name}
                      onChange={() => toggle(l.id)}
                    />
                    <span>{l.name}</span>
                    {!isBooks && <span style={{ color: 'var(--soft)' }}>({t('settings.abs.libraries.not-books')})</span>}
                  </label>
                )
              })}
            </fieldset>

            <p style={soft}>
              {status.syncing ? (
                <>
                  {t('settings.abs.syncing')}{' '}
                  {onJobs && <button type="button" className="tp-link" onClick={onJobs}>{t('settings.abs.job.link')}</button>}
                </>
              ) : hasRun ? (
                <>
                  {t('settings.abs.last', {
                    when: when(status.last_run_at),
                    linked: books(status.linked || 0),
                    missing: status.missing || 0,
                  })}{' '}
                  {onJobs && <button type="button" className="tp-link" onClick={onJobs}>{t('settings.abs.job.link')}</button>}
                </>
              ) : t('settings.abs.never')}
            </p>
            {!status.syncing && status.last_outcome === 'failed' && status.last_message && (
              <p style={{ fontSize: 'var(--type-ui-13)', color: 'var(--error)' }}>{t('settings.abs.last.failed', { message: status.last_message })}</p>
            )}

            <div className="flex flex-wrap gap-2">
              <StickerButton type="button" icon={<IconJobs />} keepLabel onClick={syncNow}>{t('settings.abs.sync.action')}</StickerButton>
              <GhostButton type="button" icon={<IconCheck />} keepLabel onClick={saveLibraries}>{t('settings.abs.libraries.save.action')}</GhostButton>
              <GhostButton type="button" icon={<IconDelete />} keepLabel onClick={disconnect}>{t('settings.abs.disconnect.action')}</GhostButton>
            </div>
          </div>
        )}

        <ErrorText>{error}</ErrorText>
        {flash && <p role="status" style={soft}>{flash}</p>}
      </PrefGroup>
    </Card>
  )
}
