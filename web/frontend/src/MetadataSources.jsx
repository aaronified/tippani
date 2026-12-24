// Where the facts about a work come from: the keys, and the two settings that
// decide what a lookup's answer means.
//
// IT WAS A CARD ON THE SETTINGS PAGE, and the owner moved it: "the metadata
// sources section will land here from settings as well." The argument is the one
// the card's own comments were already making without following. Everything on it
// — eight keys, a Google fallback, the separators that split "Gaiman & Pratchett",
// the mark a proverb wears where a credit would go — configures the screen it was
// two clicks away from. A reader looking at a book with no cover and a filter
// called "no source" had to leave the console, find a settings card, and come back
// to press Fetch.
//
// It is also the tallest thing Settings had — 780px of a page whose layout is
// balanced by measurement — so moving it is not only a regrouping. See
// SETTINGS_LAYOUT, which is rebalanced in the same commit and says so.
//
// NOTHING IN HERE CHANGED IN THE MOVE. The keys, the chips, the need labels, the
// IGDB half-pair warning, the separators and the language-marks door are the same
// components with the same copy; what changed is the screen they are on. A move
// that also rewrites is a move nobody can review.

import { useEffect, useState } from 'react'
import { json, errText } from './api.js'
import { placeholderFor, t } from './i18n.js'
import { Card, ErrorText, FieldIconButton, FormModal, GhostButton, IconCheck, IconClose, IconEdit, IconNavUsers, IconNavWorks, IconTest, InfoDot, MonoLabel, SourceIcon, sourceFailText, Tally, toast, Toggle, Tooltip } from './ui.jsx'
import { useMasonry } from './masonry.js'
import { CardHead } from './prefRow.jsx'

// The legend's words, in the order a reader meets them: the two that need nothing
// from you, then the two that do. The keys are literal, because a key assembled at
// runtime defeats locale-complete.test.js in both directions.
const KEY_STATES = [
  ['saved', 'settings.keys.saved.tip'],
  ['builtin', 'settings.keys.need.bundled.label'],
  ['optional', 'settings.keys.need.optional.label'],
  ['needed', 'settings.keys.need.required.label'],
]

// THE AMAZON MARKETPLACE, AS THE TWO LETTERS THAT DIFFER.
//
// THE OWNER: "for amazon domain, just use the in, com, au, etc., not the full url.
// that takes space." They are right about the space and right about the content:
// every marketplace host is `www.amazon.` plus a suffix, so the prefix is eleven
// characters of the same eleven characters on every install. This row already had
// the worst width on the card — its own note records the label breaking mid-word
// into "AMA / ZON / DOM / AIN" with `www.amazon.in` coming down the screen two
// characters at a time.
//
// THE COLUMN STILL HOLDS A HOST, and that is deliberate rather than lazy.
// `FetchAmazonBook` builds `https://<domain>/dp/<asin>` and defaults to
// `www.amazon.com`; a stored suffix would mean the server composing a hostname
// from a fragment, and every existing install's value would need migrating. So
// the SCREEN speaks suffixes and the wire keeps speaking hosts, which is one
// transform in one place rather than a data change reaching two layers.
//
// AND IT TAKES WHATEVER IS PASTED. `in`, `amazon.in`, `www.amazon.in` and
// `https://www.amazon.in/` all mean the same marketplace, and a reader who has
// just copied their address bar should not be told off. Same forgiveness the IMDb
// id field already extends for the same reason.
export function amazonSuffix(host) {
  const h = String(host || '').trim().toLowerCase()
  if (!h) return ''
  const m = h.match(/amazon\.([a-z.]+)/)
  return m ? m[1].replace(/\/$/, '') : h.replace(/^https?:\/\//, '').replace(/\/.*$/, '')
}

export function amazonHost(typed) {
  const suffix = amazonSuffix(typed)
  return suffix ? 'www.amazon.' + suffix : ''
}

// A FIELD NOTHING IS STORED IN OPENS AS A BOX. The row's pencil opened a line that
// repeated the supplier's mark and carried a second pencil (#162); a stored one
// stays a line with its own pencil, because saving its box blank clears the key.
function KeyField({ label, hint, set, placeholder, secret = true, value = '', onSave, busy, first = false }) {
  const saved = secret ? !!set : !!value
  const [editing, setEditing] = useState(() => !saved)
  const [pressed, setPressed] = useState(false)
  const [draft, setDraft] = useState(secret ? '' : value)
  useEffect(() => { if (!editing) setDraft(secret ? '' : value) }, [value, editing, secret])

  // A secret is write-only, so anything typed is a change; blank is one only where
  // there is a key for it to clear.
  const changed = secret ? !!draft.trim() || saved : draft.trim() !== value

  async function commit() {
    if (!changed) return
    const ok = await onSave(draft)
    if (ok) setEditing(false)
  }

  function cancel() {
    setEditing(false)
    setDraft(secret ? '' : value)
  }

  const state = !saved ? t('settings.keys.unset.label') : secret ? t('settings.keys.saved.tip') : editing ? '' : value

  return (
    <div className="inline-field">
      <div className={'inline-field-head key-head' + (editing ? '' : ' is-flush')}>
        {/* THE WORDS WRAP AMONG THEMSELVES, and the tick and cross stay on the first
            line's end. As three loose items beside the pair, a longer supplier's
            name ("Google Books key") sent the pair to a line of its own while a
            shorter one's stayed put. */}
        <span className="key-said">
          <MonoLabel>{label}</MonoLabel>
          {hint && <InfoDot text={hint} title={label} />}
          {state && <span className={'inline-field-inline' + (saved ? '' : ' is-empty')}>{state}</span>}
        </span>
        <span className="key-verbs">
        {!editing ? (
          <FieldIconButton
            icon={<IconEdit />}
            ariaLabel={t(set ? 'settings.keys.replace.aria' : 'settings.keys.add.aria', { name: label })}
            onClick={() => { setPressed(true); setEditing(true) }}
          />
        ) : (
          <>
            <FieldIconButton
              icon={<IconCheck />}
              ariaLabel={t('common.action.save.field.aria', { field: label })}
              disabled={busy || !changed}
              onClick={commit}
              tooltip={draft.trim() || !saved ? t('common.action.save.label') : t('settings.keys.save.blank.tip')}
              ok={changed}
            />
            <FieldIconButton
              icon={<IconClose />}
              ariaLabel={t('common.action.cancel.label')}
              disabled={busy}
              onClick={cancel}
            />
          </>
        )}
        </span>
      </div>
      {editing && (
        <input
          className="tp-input"
          aria-label={label}
          placeholder={placeholder}
          value={draft}
          autoFocus={first || pressed}
          autoComplete="off"
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') { e.preventDefault(); commit() }
            if (e.key === 'Escape') { e.preventDefault(); cancel() }
          }}
        />
      )}
    </div>
  )
}

// keyLabel composes a field's name out of the supplier and the noun beside it:
// "Google Books key", "IGDB client id", "Amazon domain". The supplier names are
// PROPER NOUNS and already live in vocab.source.*, so seven hardcoded labels
// would be seven more copies of a word the app spells in a dozen other places.
// Called during render, never at module scope.
// THE SUPPLIER'S OWN NAME, or the raw slug when the app has never named it.
//
// A FALLBACK RATHER THAN A MISSING KEY, because the fault list is open-ended by
// design: a rung added to the picture ladder tomorrow records itself here the moment
// it runs, and a card that drew "settings.metadata.source.wikiquote.label" would be
// worse than one that drew "wikiquote". The list is a report about the server, and a
// report that refuses to name a supplier it has never heard of is not a report.
const sourceName = (slug) => {
  const key = `vocab.source.${slug}.label`
  const named = t(key)
  // `t` DOES NOT RETURN THE KEY FOR A MISSING STRING — it returns
  // placeholderFor(key), which is the last segment title-cased, so every unnamed
  // supplier would draw the word "Label". Comparing against that function is how a
  // caller recognises the placeholder, which is what it is exported for; comparing
  // against the key is the mistake this line was written with first, and it fails
  // silently because the comparison is simply never true.
  return named === placeholderFor(key) ? slug : named
}

const keyLabel = (source, noun) =>
  t('settings.keys.field.label', {
    source: t(`vocab.source.${source}.label`),
    noun: t(`settings.keys.noun.${noun}`),
  })

// SourceRows — one row per supplier the app can ask, which is the question this
// console's heading has always asked and the key fields could never answer.
//
// A KEY FIELD KNOWS ONE THING: whether it is filled. It cannot say what the
// supplier is FOR, whether it answers without a credential at all, how much of
// this library came from it, or what it said last time — and a supplier that needs
// no key (Open Library, Wikimedia) has no field, so it appeared on this screen
// nowhere. The pack draws the list and titles it "Who the app can ask"
// (metadata.dc.html:805-821).
//
// THE NUMBERS ARE THE LIBRARY'S OWN. `records` counts the fields `work_field_source`
// says each supplier wrote, scoped to this reader — see metadata_sources.go.
function SourceRows({ admin, sources, faults = [], scrapeOn = false, info = null, editors = null, saveError = null, onTested }) {
  // WHICH ROW IS BEING ASKED, by slug, and '' for none. A single busy flag would
  // grey out twelve rows because one of them is being tested.
  const [asking, setAsking] = useState('')
  const [err, setErr] = useState('')
  // WHICH ROWS' SETUPS ARE OPEN, by slug. Opening one leaves the others as they
  // were: a reader pasting IGDB's pair beside TheTVDB's key is doing one job.
  const [open, setOpen] = useState(() => new Set())
  const flip = (slug) => (o) => {
    const next = new Set(o)
    if (!next.delete(slug)) next.add(slug)
    return next
  }
  const toggle = (slug) => setOpen(flip(slug))
  // WHICH ROWS SHOW WHAT THEIR SOURCE ACTUALLY SAID.
  const [detailed, setDetailed] = useState(() => new Set())

  async function test(slug) {
    setAsking(slug || 'all')
    setErr('')
    const r = await json('POST', '/admin/metadata/test', slug ? { source: slug } : {})
    setAsking('')
    if (!r.ok) return setErr(errText(r, t('error.check.updates')))
    // THE WHOLE STATUS, NOT THE ROWS THAT CAME BACK. A row also draws its
    // failures from `faults`, which this answer does not carry.
    onTested?.()
  }

  if (!sources?.length) return null
  const needKey = sources.filter((x) => x.state === 'needed').length
  const failuresOf = (slug) => faults.filter((f) => f.source === slug && f.kind === 'error')
  // Why a row's source failed: its newest answer where that is the failure.
  const reasonOf = (row) => (row.last && !row.last.ok ? row.last.reason : failuresOf(row.source)[0]?.reason)
  const down = sources.filter((x) => failuresOf(x.source).length > 0)
  const allOffline = down.every((x) => reasonOf(x) === 'offline')
  return (
    <div className="src-rows">
      {/* THE HEAD HOLDS ITS TITLE AND ONE VERB, ON ONE ROW. The owner: "The button
          on top of the 'who the app can ask' should be 'test all', and in the same
          row as the card header. 'Records supplied' text callout has no need to be
          there." The caption and the issues line beside it pushed the button onto a
          row of its own on a phone; the caption went, and each row's count keeps its
          own tooltip saying what it counts. */}
      <CardHead title={t('settings.sources.group.title')} info={info} numbered={false}>
        {admin && (
          <GhostButton
            icon={<IconTest />}
            keepLabel
            disabled={!!asking}
            onClick={() => test('')}
            tooltip={t('settings.sources.test-all.tip')}
          >
            {asking === 'all' ? t('settings.sources.testing.label') : t('settings.sources.test-all.label')}
          </GhostButton>
        )}
      </CardHead>
      {/* THE PACK'S ISSUES LINE (metadata.dc.html:845), under the head rather than
          in it: the one number on this list worth leading with, and silent when
          there is nothing to say, which is this console's rule. */}
      {needKey > 0 && (
        <p className="microcopy" style={{ color: 'var(--error)' }}>
          {t('settings.sources.need-key.prose', { count: needKey })}
        </p>
      )}
      {/* THE FAILURES, COUNTED ONCE. Each source's own is under its row; the list of
          them that used to close the card printed every one of those again (#162). */}
      {down.length > 0 && (
        <p className="microcopy" style={{ color: 'var(--error)' }}>
          {t(allOffline ? 'settings.sources.offline-count.prose' : 'settings.sources.failed-count.prose', { count: down.length })}
        </p>
      )}
      {sources.map((row) => {
        const name = sourceName(row.source)
        // WHAT IT SUPPLIES, COMPOSED FROM THE AREAS rather than written per
        // supplier. The areas have names of their own, so a supplier that gains one
        // says so without a new string — and there is no per-supplier prose here to
        // translate twelve times.
        const supplies = (row.areas || []).map((a) => t(`settings.metadata.area.${a}.label`)).join(' · ')
        const last = row.last
        const off = row.source === 'google-images' && !scrapeOn
        const editor = admin ? editors?.[row.source] : null
        // NOTHING IS SAID OF A SOURCE NOTHING HAS ASKED. The line repeated on every
        // row of a freshly started server told a reader nothing (#162).
        const failures = failuresOf(row.source)
        const why = failures.length > 0 ? reasonOf(row) : null
        // A run of empty answers long enough to be a fault (metadata_faults.go).
        const dry = faults.filter((f) => f.source === row.source && f.kind === 'empty')
        const said = []
        if (failures.length > 0) {
          said.push(['failed', sourceFailText(why, name)])
        }
        if (dry.length > 0) {
          said.push(['failed', t('settings.sources.dry.label', { n: Math.max(...dry.map((f) => f.run || 0)) })])
        } else if (last?.ok) {
          said.push(last.found > 0
            ? ['ok', t('settings.sources.answered.label', { n: last.found })]
            : ['empty', t('settings.sources.empty.label')])
        }
        // THE SOURCE'S OWN WORDS, NOT TRANSLATED, behind "Details": they arrive in
        // whatever language and at whatever length the provider or the network chose.
        const raw = [...failures, ...dry]
          .filter((f) => f.error || f.note)
          .map((f) => [f.area, t('settings.sources.details.line.prose', {
            area: t(`settings.metadata.area.${f.area}.label`),
            error: f.error || f.note,
          })])
        const counted = row.fields > 0 || row.works > 0 || row.people > 0
        return (
          <div className="src-row" key={row.source}>
            <SourceIcon source={row.source} side="right" state={row.state} stateOf={name} />
            <div className="src-row-said">
              <span className="src-row-name">{name}</span>
              <span className="microcopy">{supplies}</span>
            </div>
            {/* FIELDS | WORKS, and people where it filled any. The owner: "not just
                the count of works and peoples, but of fields. \"Fields | works\"".
                The works and people wear the console's own section glyphs, the
                doors beside this card; the word stays on fields. NOTHING AT ZERO:
                thirteen rows of "0 fields" were a column saying nothing (#162),
                and a source that needs a key has a red mark and the line above. */}
            {counted && (
              <Tooltip
                label={row.fields
                  ? t('settings.sources.records.tip', { count: row.fields, source: name })
                  : t('settings.sources.records.people.tip', { count: row.people, source: name })}
              >
                <span className="src-row-count">
                  {row.fields > 0 && t('settings.sources.fields', { count: row.fields, n: row.fields })}
                  {row.works > 0 && <> | <Tally n={row.works} icon={<IconNavWorks />} word={t('unit.work', { count: row.works })} /></>}
                  {row.people > 0 && <>{(row.fields > 0 || row.works > 0) && ' · '}<Tally n={row.people} icon={<IconNavUsers />} word={t('unit.person', { count: row.people })} /></>}
                </span>
              </Tooltip>
            )}
            {admin && (
              <span className="src-row-verbs">
              {/* THE ROW'S OWN KEYS, BEHIND ITS OWN DOOR. The owner: "who the app
                  can ask, and keys and credentials can be merged into one card …
                  Just add the edit buttons in the 'who the app can ask' card." A
                  supplier's credentials were on a second card, a scroll away from
                  the row whose mark they turn green. A supplier that takes nothing
                  draws no door. */}
              {editor && (
                <FieldIconButton
                  icon={<IconEdit />}
                  ariaLabel={t('settings.sources.setup.aria', { source: name })}
                  active={open.has(row.source)}
                  aria-expanded={open.has(row.source)}
                  onClick={() => toggle(row.source)}
                />
              )}
              <FieldIconButton
                icon={<IconTest />}
                ariaLabel={t('settings.sources.test.aria', { source: name })}
                tooltip={off
                  ? t('settings.sources.test.off.tip', { source: name })
                  : t('settings.sources.test.tip', { source: name })}
                // AND NOT FOR A SOURCE THAT CANNOT BE ASKED AT ALL. A press
                // that could only report "no key" is a press that tells the
                // reader what the mark beside it already says — and it used to
                // report nothing whatsoever, which a rating caught. Google's
                // image results are asked only once the instance has said yes to
                // them, and the tip says where that switch is.
                disabled={!!asking || row.state === 'needed' || off}
                onClick={() => test(row.source)}
              />
              </span>
            )}
            {/* WHAT IT SAID, UNDER THE ROW IT IS ABOUT. A press with no visible
                answer is a press a reader repeats. */}
            {asking === row.source ? (
              <p className="src-row-last">{t('settings.sources.testing.label')}</p>
            ) : said.map(([tone, words], i) => (
              <p className={'src-row-last is-' + tone} key={words}>
                <span>{words}</span>
                {i === 0 && raw.length > 0 && (
                  <button
                    type="button"
                    className="tp-link src-row-why"
                    aria-expanded={detailed.has(row.source)}
                    aria-label={t('settings.sources.details.aria', { source: name })}
                    onClick={() => setDetailed(flip(row.source))}
                  >
                    {t('settings.sources.details.label')}
                  </button>
                )}
              </p>
            ))}
            {detailed.has(row.source) && raw.length > 0 && (
              <div className="src-row-raw" dir="auto">
                {raw.map(([area, line]) => <p key={area}>{line}</p>)}
              </div>
            )}
            {editor && open.has(row.source) && (
              <div className="src-row-keys">
                {editor}
                {/* A FAILED SAVE SAYS SO UNDER THE SETUP IT FAILED IN, after all of
                    that row's fields (TheTVDB's key and pin, IGDB's id and secret).
                    It printed at the card's foot, below the legend, a phone's
                    screen away from the row a reader had just pressed Save in. */}
                {saveError?.source === row.source && <ErrorText>{saveError.text}</ErrorText>}
              </div>
            )}
          </div>
        )
      })}
      <ErrorText>{err}</ErrorText>
    </div>
  )
}

// Which row each key field belongs to, so a failed save is told under that row.
const KEY_SOURCE = {
  google_books_key: 'google', tmdb_key: 'tmdb', tvdb_key: 'tvdb', tvdb_pin: 'tvdb',
  igdb_client_id: 'igdb', igdb_secret: 'igdb', amazon_cookie: 'amazon', amazon_domain: 'amazon',
}

export function MetadataSources({ user, onPreferences }) {
  const admin = user.is_admin
  const [status, setStatus] = useState(null)
  const [keys, setKeys] = useState(null) // {tmdb_key_set, google_books_key_set, amazon_cookie_set, amazon_domain}
  // { source, text }: which row's setup failed to save, so its words print under
  // that row's fields rather than at the foot of a twelve-row card.
  const [error, setError] = useState(null)
  const [saving, setSaving] = useState(false)

  async function loadStatus() {
    const r = await json('GET', '/metadata/status')
    if (r.ok) setStatus(r.data)
  }
  async function loadKeys() {
    const r = await json('GET', '/admin/metadata-keys')
    if (r.ok) setKeys(r.data)
  }
  useEffect(() => {
    loadStatus()
    if (admin) loadKeys()
  }, [admin])

  // saveKey writes exactly one field. The endpoint decodes every key as a
  // pointer, so an omitted field is left alone and a present-but-empty one is
  // cleared — which is what makes a per-field save correct here rather than a
  // convenience that quietly wipes its neighbours. Secrets are write-only: GET
  // reports only whether each is set, never the value.
  async function saveKey(field, value) {
    setSaving(true)
    setError(null)
    const r = await json('PUT', '/admin/metadata-keys', { [field]: value.trim() })
    setSaving(false)
    if (!r.ok) {
      setError({ source: KEY_SOURCE[field], text: errText(r, t('error.save.generic')) })
      return false
    }
    await Promise.all([loadStatus(), loadKeys()])
    toast(value.trim() ? t('common.toast.saved') : t('settings.keys.toast.cleared'))
    return true
  }

  // EACH SUPPLIER'S SETUP, OPENED FROM ITS OWN ROW. The keys were a card of their
  // own, "Keys and credentials", under the list of suppliers: the row saying TMDB
  // needed a key was a scroll away from the field that fixes it. The owner: "who the
  // app can ask, and keys and credentials can be merged into one card (full width in
  // desktop). Just add the edit buttons in the 'who the app can ask' card. The
  // combined card can be renamed to 'all sources'." So a row that takes a key, a pin,
  // a cookie or a switch carries a door to exactly those, and nothing else changed:
  // the same fields, the same per-field save, the same admin gate (a reader who is not
  // one sees the rows and no doors, as the second card was simply absent for them).
  // NOT BEFORE THE KEYS ARE KNOWN: a field opens as a box when nothing is stored
  // in it, and before the answer arrives every field looks that way.
  const editors = admin && keys ? {
    google: (
      <KeyField
        label={keyLabel('google', 'key')}
        first
        hint={t('settings.keys.google.hint')}
        set={keys.google_books_key_set}
        placeholder={t('settings.keys.google.placeholder')}
        busy={saving}
        onSave={(v) => saveKey('google_books_key', v)}
      />
    ),
    tmdb: (
      <KeyField
        label={keyLabel('tmdb', 'key')}
        first
        hint={t('settings.keys.tmdb.hint')}
        set={keys.tmdb_key_set}
        placeholder={t('settings.keys.tmdb.placeholder')}
        busy={saving}
        onSave={(v) => saveKey('tmdb_key', v)}
      />
    ),
    // THE KEY FIRST AND THE PIN UNDER IT, which is both the order they are needed
    // in and the order the copy claims: a project key, the kind bundled with the
    // app, authenticates on its own and never sends a pin (login() in tvdb.go
    // omits it when empty); only the free user-supported key needs one.
    tvdb: (
      <>
        <KeyField
          first
          label={keyLabel('tvdb', 'key')}
          hint={t('settings.keys.tvdb.hint')}
          set={keys.tvdb_key_set}
          placeholder={t('settings.keys.tvdb.placeholder')}
          busy={saving}
          onSave={(v) => saveKey('tvdb_key', v)}
        />
        <KeyField
          label={keyLabel('tvdb', 'pin')}
          hint={t('settings.keys.tvdb-pin.hint')}
          set={keys.tvdb_pin_set}
          placeholder={t('settings.keys.tvdb-pin.placeholder')}
          busy={saving}
          onSave={(v) => saveKey('tvdb_pin', v)}
        />
      </>
    ),
    // IGDB IS A PAIR, AND BOTH HALVES GET A ROW, with no built-in fallback: IGDB
    // credentials are per-application and rate-limited, so a shared key would be a
    // shared quota. Half a pair fails at Twitch's token exchange with "invalid
    // client", which reads as games being broken when one field is blank, so that
    // one state is named under the pair.
    igdb: (
      <>
        <KeyField
          first
          label={keyLabel('igdb', 'client-id')}
          hint={t('settings.keys.igdb-id.hint')}
          set={keys.igdb_client_id_set}
          placeholder={t('settings.keys.igdb-id.placeholder')}
          busy={saving}
          onSave={(v) => saveKey('igdb_client_id', v)}
        />
        <KeyField
          label={keyLabel('igdb', 'secret')}
          hint={t('settings.keys.igdb-secret.hint')}
          set={keys.igdb_secret_set}
          placeholder={t('settings.keys.igdb-secret.placeholder')}
          busy={saving}
          onSave={(v) => saveKey('igdb_secret', v)}
        />
        {(!!keys.igdb_client_id_set !== !!keys.igdb_secret_set) && (
          <p className="microcopy mt-1" style={{ color: 'var(--error)' }}>
            {t('settings.metadata.igdb.half.prose', {
              half: t(keys.igdb_client_id_set ? 'settings.keys.noun.secret' : 'settings.keys.noun.client-id'),
            })}
          </p>
        )}
      </>
    ),
    // THE COOKIE IS A .caveat, NOT A .hint: a security warning with a procedure in
    // it (fragile, against Amazon's terms, grants account access) that runs past the
    // dot's 240-character budget and cannot lose a clause to fit. The marketplace is
    // the two letters that differ; see amazonSuffix.
    amazon: (
      <>
        <KeyField
          first
          label={keyLabel('amazon', 'cookie')}
          hint={t('settings.keys.amazon-cookie.caveat')}
          set={keys.amazon_cookie_set}
          placeholder={t('settings.keys.amazon-cookie.placeholder')}
          busy={saving}
          onSave={(v) => saveKey('amazon_cookie', v)}
        />
        <KeyField
          label={keyLabel('amazon', 'domain')}
          hint={t('settings.keys.amazon-domain.hint')}
          secret={false}
          value={amazonSuffix(keys.amazon_domain)}
          set={!!keys.amazon_domain}
          placeholder={t('settings.keys.amazon-domain.placeholder')}
          busy={saving}
          onSave={(v) => saveKey('amazon_domain', amazonHost(v))}
        />
      </>
    ),
    // GOOGLE'S IMAGE RESULTS TAKE A SWITCH, NOT A KEY, and the switch is the
    // consent: reading the results page needs no credential, so the yes has nowhere
    // else to live. It is the picture ladder's last rung, so it is that rung's row
    // it opens from. Short on the page, whole in the accessible name (WCAG 2.5.3).
    'google-images': (
      <div className="inline-field">
        <div className="mb-2 flex items-center gap-1.5">
          <MonoLabel>{t('settings.keys.google-scrape.title')}</MonoLabel>
          <InfoDot text={t('settings.keys.google-scrape.info.body')} />
        </div>
        <Toggle
          ariaLabel={t('settings.keys.google-scrape.aria')}
          value={keys.google_scrape ? 'on' : 'off'}
          onChange={async (v) => {
            setSaving(true)
            setError(null)
            const r = await json('PUT', '/admin/metadata-keys', { google_scrape: v === 'on' })
            setSaving(false)
            if (!r.ok) { setError({ source: 'google-images', text: errText(r, t('error.save.generic')) }); return }
            await Promise.all([loadStatus(), loadKeys()])
            toast(t('common.toast.saved'))
          }}
          options={[['off', t('vocab.no.label')], ['on', t('vocab.yes.label')]]}
        />
      </div>
    ),
  } : null

  const worn = new Set((status?.sources || []).map((row) => row.state))
  const legend = KEY_STATES.filter(([state]) => worn.has(state))

  const packed = useMasonry()
  return (
    // TWO COLUMNS ON A DESK, ONE ON A PHONE, AND THE CARDS DECIDE WHERE THEY BREAK.
    //
    // The owner's: "desktop view: two column masonry". A console whose cards are a
    // six-row key list, a four-chip footnote and (after the language work) a door is
    // three boxes of wildly different heights — a grid would pad the short ones out
    // to the tall one's height, which is a column of whitespace where the reader is
    // looking for the next thing. Masonry packs them — the same `useMasonry` as
    // Settings' cards, which replaced the multicol this was: multicol reads down
    // each column, and "masonry, not grid" on both screens should mean one packing.
    //
    // See index.css for why the breakpoint is 900px — it is the width at which THIS
    // screen's rail already stops being a phone's.
    <div className="meta-columns" ref={packed}>
    <Card pad="" className="pref-group is-wide" data-tour="metadata-keys">
      {/* THE SECTION IS THE HEADING — see Settings.jsx's AppearanceCard. Metadata's
          Sources tab says "Sources" and carries the dot; this card said "Metadata
          sources" underneath it with a second one. */}

      {/* WHAT THE COLOUR OF EACH SUPPLIER'S MARK MEANS.
          The owner's, correcting where this was going to live: "not infodot, use a
          row to explain the colours." A legend behind a tap is a legend nobody
          opens, and the whole point of moving four words out of seven rows was to
          say them once — hiding them would have said them zero times.
          It reads as one line on a desk and wraps to two on a phone. */}
      {/* THE SUPPLIERS FIRST, THEN THE LEGEND THAT EXPLAINS THEIR MARKS, then the
          fields that fill them in. The legend used to lead because the marks it
          described were on the key rows; they are on the source rows now, and a
          legend above the thing it is about is a key to a map you have not seen. */}
      <SourceRows
        admin={admin}
        sources={status?.sources}
        faults={status?.faults || []}
        scrapeOn={!!keys?.google_scrape}
        info={t('settings.keys.card.info')}
        editors={editors}
        saveError={error}
        onTested={loadStatus}
      />

      {legend.length > 0 && (
        <div className="src-legend">
          <span>{t('settings.keys.legend.label')}</span>
          {legend.map(([state, word]) => (
            <span className="src-legend-item" key={state}>
              <span className={`src-legend-dot is-src-${state}`} aria-hidden="true" />
              <span>{t(word)}</span>
            </span>
          ))}
        </div>
      )}
    </Card>

    {/* THE CREDENTIALS HAD A CARD OF THEIR OWN HERE, on the owner's earlier ruling
        ("split the API keys into their own subsection with cards"), because the
        fields sat under the supplier list with no heading between them and a
        reader who was not an admin watched the card stop with nothing saying why.
        The owner has since merged them back, and the reason for the split is
        answered another way: each supplier's fields open from that supplier's own
        row (`editors` above), so the row is their heading, and a reader who is not
        an admin sees the rows with no doors on them. */}

      {/* A CARD OF ITS OWN NOW, on the owner's ruling: "multi author credits:
          separate card."

          IT WAS A FOOTNOTE BECAUSE THE PAGE WAS ONE COLUMN. The argument for
          keeping it inside — four chips and a label is not a subject, and a card
          with four chips claims the same share of a page as the keys every lookup
          runs on — was an argument about VERTICAL SPACE, and it stops applying the
          moment the cards pack into two columns: a short card beside a tall one
          costs nothing, and the thing it was buried under was six key fields and a
          security warning.

          AND IT IS A DIFFERENT QUESTION. Everything on the card above is "where do
          the facts come from"; this is "what does one of those facts MEAN" — a
          lookup hands back "Gaiman & Pratchett" as one string and this decides
          whether that is one person or two. */}
      <Card pad="" className="pref-group">
        <CreditSeparators user={user} onPreferences={onPreferences} />
      </Card>

      {/* AND LANGUAGE MARKS IS A CARD NOW TOO, on the owner's ruling and for the
          reason the credit separators moved: it was a footnote because the page
          was one column. It hung off the bottom of the keys card behind a rule,
          which is where a thing goes when there is nowhere else to put it — and
          the moment the cards pack into two columns there is somewhere.

          THE ARGUMENT FOR BURYING IT WAS ALWAYS ABOUT VERTICAL SPACE. The old
          note here said a mark "belongs on this card" because a mark is the same
          kind of fact as a title or an author. That reasoning was right and is
          why the door is on this PAGE rather than under Appearance; it never
          settled how much of the page the door should take, which is the question
          a card answers.

          STILL A DOOR RATHER THAN A SECTION, which is the part of the old note
          that holds unchanged: it is a row per language with a tray behind each,
          and standing ninety-one of those open on a page read at a glance is a
          column spent on a choice made once.

          A CARD, THOUGH, IS WHAT STOPS IT READING AS PART OF SOMETHING ELSE. At
          the foot of the keys card a rule was doing the whole job of saying "this
          is not about API keys", and a rule is a weaker signal than the thing
          every other subject on this page gets. */}
      {/* THE LANGUAGE-MARKS DOOR IS GONE FROM HERE, and the table it opened is a
          SECTION of this console now. It was a button on this card opening a
          FormModal, which was the right shape while it was a corner of the sources
          screen — and the wrong one the moment Settings started pointing at it for
          what a quote's language is. A pop-up inside another section is not an
          address another screen can send a reader to. The panel is unchanged; only
          where it hangs. */}
    </div>
  )
}

// CreditSeparators — which separators split a joined multi-author credit
// ("Gaiman & Pratchett") into distinct people, across group-by headings and
// the People console. Stored as the creditSeparators pref
// ("none" = splitting off). The author string stored on each book is never
// rewritten — only the people views split — so this is safe to flip freely.
// Chips show the bare symbol; the key doubles as the screen-reader name.
//
// A SECTION OF THE METADATA CARD, not a card of its own. Four chips and a label
// is not a subject; it is a footnote to one, and the subject is the card it now
// sits at the bottom of. A lookup returns "Gaiman & Pratchett" as one string and
// this decides whether that is one person or two, so the question only arises
// because of the sources above it — and a card with four chips in it was
// claiming the same share of a settings page as the keys every lookup runs on.
// Three columns now: the stored token, the SYMBOL the chip draws, and the key
// that names it aloud. The symbol is not copy — it is the character the splitter
// matches, and “and” is the English word an author line actually contains, so
// translating either would name a separator nothing splits on. The screen-reader
// name IS copy, and it used to be the stored token read out raw.
// Three columns, and the middle one is now a KEY like the third. The symbol is
// still not copy — its value is the same in every language — but it goes through
// the resolver so the pseudo-locale gate can see it, rather than standing on the
// screen as the one untokenised string on the card.
const CREDIT_SEP_OPTIONS = [
  ['comma', 'settings.credits.sep.comma.symbol', 'settings.credits.sep.comma.aria'],
  ['semicolon', 'settings.credits.sep.semicolon.symbol', 'settings.credits.sep.semicolon.aria'],
  ['amp', 'settings.credits.sep.amp.symbol', 'settings.credits.sep.amp.aria'],
  ['and', 'settings.credits.sep.and.symbol', 'settings.credits.sep.and.aria'],
]
function CreditSeparators({ user, onPreferences }) {
  const parse = (v) => {
    const raw = String(v || '').trim()
    if (!raw) return new Set(CREDIT_SEP_OPTIONS.map(([k]) => k)) // unset = all on
    if (raw.toLowerCase() === 'none') return new Set()
    return new Set(raw.split(',').map((s) => s.trim()).filter((s) => CREDIT_SEP_OPTIONS.some(([k]) => k === s)))
  }
  const [active, setActive] = useState(() => parse(user.preferences?.creditSeparators))
  function toggle(key) {
    const next = new Set(active)
    if (next.has(key)) next.delete(key)
    else next.add(key)
    setActive(next)
    // Canonical order, "none" as the explicit off switch (an empty string
    // would read as "unset" and fall back to the default on the server).
    const value = next.size === 0 ? 'none' : CREDIT_SEP_OPTIONS.map(([k]) => k).filter((k) => next.has(k)).join(',')
    onPreferences?.({ creditSeparators: value })
    json('PUT', '/auth/me/preferences', { creditSeparators: value })
  }
  return (
    <div>
      <CardHead title={t('settings.credits.title')} info={t('settings.credits.info.body')} />
      <p className="microcopy mb-2">{t('settings.credits.split.label')}</p>
      <div className="credit-chips flex flex-wrap items-center gap-2">
        {CREDIT_SEP_OPTIONS.map(([key, symbol, aria]) => (
          <Tooltip key={key} label={t('settings.credits.chip.tip')} side="top">
            <button
              type="button"
              className={'tp-filter-chip' + (active.has(key) ? ' active' : '')}
              aria-pressed={active.has(key)}
              aria-label={t(aria)}
              onClick={() => toggle(key)}
            >
              {t(symbol)}
            </button>
          </Tooltip>
        ))}
      </div>
      {active.size === 0 && (
        <p className="microcopy mt-2">{t('settings.credits.off.prose')}</p>
      )}
    </div>
  )
}
