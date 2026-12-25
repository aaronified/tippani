import { useCallback, useEffect, useRef, useState } from 'react'
import { errText, json } from './api.js'
import { Card, CheckBox, ErrorText, Field, GhostButton, IconDelete, IconKey, IconJobs, IconCheck, StickerButton, Toggle } from './ui.jsx'
import { PrefGroup } from './prefRow.jsx'
import { when } from './absCard.jsx'
import { t } from './i18n.js'

// grimmoryCard.jsx — the reader's Grimmory, on Settings > Server (ADR-0959, built on ADR-0954 to ADR-0958).
//
// WHAT IS HERE AND WHAT IS NOT. Connecting, choosing which libraries to bring in, pressing Sync now, saying how many stars
// Grimmory's own rating counts to, switching on sending, and disconnecting. There is no book list and no reader on the web
// page, on purpose: Grimmory is the place to read, and the books Tippani learns of appear in Tippani's own Library.
//
// NOTHING IS GREYED OUT AND NOTHING LOCKS THE SCREEN. Every button stays pressable while a request is out, and Sync now
// answers at once: the server queues a job and the card goes on showing the status, asked again quietly every few seconds
// while one runs. A failure stays under the form in the server's own words. It is not a toast, because a toast is gone in
// four seconds and the reader has not finished reading it.
//
// THE PASSWORD IS USED ONCE. It is sent to connect or to sign in again, and emptied from the field when that works. The
// server never keeps it and neither does this card.
//
// THE WORDS ABOUT RATINGS AND SENDING COME FROM THE SERVER (`rating_words`, `push_words`), because the server is what knows
// what it will inherit and what it will send in the state the connection is in. This card shows them as they come.

const soft = { fontSize: 'var(--type-ui-13)', color: 'var(--soft)' }
const stack = { display: 'flex', flexDirection: 'column', gap: 'var(--row)' }
const POLL_MS = 3000

const books = (n) => (n === 1 ? t('settings.grimmory.linked.one') : t('settings.grimmory.linked.other', { n }))

// GrimmoryCard.
export function GrimmoryCard() {
  const [status, setStatus] = useState(null)
  const [libs, setLibs] = useState(null) // null while unasked, [] when Grimmory has none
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
    const r = await json('GET', '/integrations/grimmory')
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
    json('GET', '/integrations/grimmory/libraries').then((r) => {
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
    const r = await json('PUT', '/integrations/grimmory', { address: address.trim(), username: username.trim(), password })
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
    const r = await json('PUT', '/integrations/grimmory/libraries', { libraries: picked })
    if (!r.ok) return setError(errText(r, t('error.generic')))
    adopt(r.data)
    setFlash(t('settings.grimmory.libraries.saved'))
  }

  async function syncNow() {
    setError('')
    setFlash('')
    const r = await json('POST', '/integrations/grimmory/sync')
    if (!r.ok) return setError(errText(r, t('error.generic')))
    setFlash(t('settings.grimmory.sync.started'))
    refresh()
  }

  // The scale and the sending switch are one route. The answer is the whole status, so the words under them are the
  // server's own for the state they are now in.
  async function save(body, saidFlash) {
    setError('')
    setFlash('')
    seq.current++
    const r = await json('PATCH', '/integrations/grimmory', body)
    if (!r.ok) return setError(errText(r, t('error.generic')))
    adopt(r.data)
    setFlash(saidFlash)
  }

  async function disconnect() {
    setError('')
    setFlash('')
    seq.current++
    const r = await json('DELETE', '/integrations/grimmory')
    if (!r.ok) return setError(errText(r, t('error.generic')))
    setLibs(null)
    setPicked([])
    setPassword('')
    setRefused(false)
    setStatus({ libraries: [], offline: !!r.data?.offline, ...(r.data || {}), connected: false })
    setFlash(t('settings.grimmory.disconnected'))
  }

  const needsLogin = !!status.connected && !!status.needs_login
  const pill = needsLogin ? 'needs-login' : status.connected ? 'connected' : 'off'
  const toggle = (id) => setPicked((p) => (p.includes(id) ? p.filter((x) => x !== id) : [...p, id]))
  const hasRun = !!when(status.last_run_at)

  return (
    <Card>
      <PrefGroup
        title={t('settings.grimmory.title')}
        aside={<span role="status" data-state={pill}>{t(`settings.grimmory.pill.${pill}`)}</span>}
      >
        <p style={soft}>{t('settings.grimmory.intro')}</p>

        {status.offline && (
          <p className="mt-3" role="alert" style={{ fontSize: 'var(--type-ui-13)', color: 'var(--error)' }}>{t('settings.grimmory.offline')}</p>
        )}
        {needsLogin && (
          <p className="mt-3" role="alert" style={{ fontSize: 'var(--type-ui-13)', color: 'var(--error)' }}>{t('settings.grimmory.needs-login')}</p>
        )}

        {live ? (
          <p className="mt-3" style={soft}>{t('settings.grimmory.connected-as', { address: status.address, username: status.username })}</p>
        ) : (
          <form onSubmit={connect} className="form-measure mt-3 grid" style={{ gap: 'var(--row)' }}>
            <Field
              label={t('settings.grimmory.address.label')}
              placeholder={t('settings.grimmory.address.placeholder')}
              value={address}
              autoComplete="off"
              spellCheck={false}
              {...unfilled(address)}
              onChange={(e) => setAddress(e.target.value)}
            />
            <Field
              label={t('settings.grimmory.username.label')}
              value={username}
              autoComplete="off"
              spellCheck={false}
              {...unfilled(username)}
              onChange={(e) => setUsername(e.target.value)}
            />
            <Field
              label={t('settings.grimmory.password.label')}
              type="password"
              placeholder={t('settings.grimmory.password.placeholder')}
              value={password}
              autoComplete="off"
              {...unfilled(password)}
              onChange={(e) => setPassword(e.target.value)}
            />
            <div className="flex flex-wrap gap-2">
              <StickerButton icon={<IconKey />} keepLabel>
                {needsLogin ? t('settings.grimmory.signin.action') : t('settings.grimmory.connect.action')}
              </StickerButton>
              {needsLogin && (
                <GhostButton type="button" icon={<IconDelete />} keepLabel onClick={disconnect}>
                  {t('settings.grimmory.disconnect.action')}
                </GhostButton>
              )}
            </div>
          </form>
        )}

        {live && (
          <div className="mt-4" style={stack}>
            <fieldset style={{ ...stack, border: 0, padding: 0, margin: 0 }}>
              <legend className="pref-row-label">{t('settings.grimmory.libraries.label')}</legend>
              {libs === null && <p style={soft}>{t('settings.grimmory.libraries.loading')}</p>}
              {libs?.length === 0 && <p style={soft}>{t('settings.grimmory.libraries.none')}</p>}
              {libs?.map((l) => (
                <label key={l.id} className="flex items-center gap-2" style={{ fontSize: 'var(--type-ui-13)' }}>
                  <CheckBox checked={picked.includes(l.id)} ariaLabel={l.name} onChange={() => toggle(l.id)} />
                  <span>{l.name}</span>
                </label>
              ))}
            </fieldset>

            <p style={soft}>
              {status.syncing ? t('settings.grimmory.syncing') : hasRun ? (
                t('settings.grimmory.last', {
                  when: when(status.last_run_at),
                  linked: books(status.linked || 0),
                  missing: status.missing || 0,
                })
              ) : t('settings.grimmory.never')}
            </p>
            {/* The server joins the run's clauses with "; ", and one of them can be a whole sentence (W-331). Tidied here,
                not there: the Android app reads the summary by its exact clauses. */}
            {!status.syncing && status.last_outcome === 'ok' && status.last_message && <p style={soft}>{status.last_message.replaceAll('.; ', '. ')}</p>}
            {!status.syncing && status.last_outcome === 'failed' && status.last_message && (
              <p style={{ fontSize: 'var(--type-ui-13)', color: 'var(--error)' }}>{t('settings.grimmory.last.failed', { message: status.last_message })}</p>
            )}

            <div className="flex flex-wrap gap-2">
              <StickerButton type="button" icon={<IconJobs />} keepLabel onClick={syncNow}>{t('settings.grimmory.sync.action')}</StickerButton>
              <GhostButton type="button" icon={<IconCheck />} keepLabel onClick={saveLibraries}>{t('settings.grimmory.libraries.save.action')}</GhostButton>
              <GhostButton type="button" icon={<IconDelete />} keepLabel onClick={disconnect}>{t('settings.grimmory.disconnect.action')}</GhostButton>
            </div>

            <fieldset style={{ ...stack, border: 0, padding: 0, margin: 0 }}>
              <legend className="pref-row-label">{t('settings.grimmory.ratings.label')}</legend>
              <span className="pref-row-label">{t('settings.grimmory.push.label')}</span>
              <Toggle
                ariaLabel={t('settings.grimmory.push.label')}
                value={status.push ? 'on' : 'off'}
                onChange={(v) => (v === 'on') !== !!status.push && save({ push: v === 'on' }, v === 'on' ? t('settings.grimmory.push.on') : t('settings.grimmory.push.off'))}
                options={[['off', t('settings.grimmory.push.off.label')], ['on', t('settings.grimmory.push.on.label')]]}
              />
              {status.push_words && <p style={soft}>{status.push_words}</p>}
              <p style={soft}>{t('settings.grimmory.audio-note')}</p>
            </fieldset>

            <fieldset style={{ ...stack, border: 0, padding: 0, margin: 0 }}>
              <legend className="pref-row-label">{t('settings.grimmory.details.label')}</legend>
              <span className="pref-row-label">{t('settings.grimmory.details.send.label')}</span>
              <Toggle
                ariaLabel={t('settings.grimmory.details.send.label')}
                value={status.push_metadata ? 'on' : 'off'}
                onChange={(v) => (v === 'on') !== !!status.push_metadata && save({ push_metadata: v === 'on' }, v === 'on' ? t('settings.grimmory.details.on') : t('settings.grimmory.details.off'))}
                options={[['off', t('settings.grimmory.push.off.label')], ['on', t('settings.grimmory.push.on.label')]]}
              />
              <p style={soft}>{t(status.push_metadata ? 'settings.grimmory.details.words.on' : 'settings.grimmory.details.words.off')}</p>
            </fieldset>
          </div>
        )}

        <ErrorText>{error}</ErrorText>
        {flash && <p role="status" style={soft}>{flash}</p>}
      </PrefGroup>
    </Card>
  )
}
