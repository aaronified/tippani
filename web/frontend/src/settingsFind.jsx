// Finding a setting: the rows Settings can be searched for, the row that takes a
// reader somewhere, and the list a search answers with.
//
// THE SEARCH ITSELF IS THE SERVER'S (GET /settings/search, FTS5 over titles and
// synonyms in both languages). It answers with the ids of the whole product's
// settings; `SETTINGS_ENTRIES` says which of them this web app draws, where, and
// what each is called here. An id with no entry is a phone app's setting and is
// dropped.
import { useEffect, useState } from 'react'
import { json, errText } from './api.js'
import { LoadFailed } from './sources.jsx'
import { t } from './i18n.js'
import { Card, GhostButton, IconArrow } from './ui.jsx'

// `key` is the row's name on this page (its `data-setting`, what a press on a
// result scrolls to); `card` the card of SETTINGS_CARDS it stands in; `ids` the
// server's ids that mean it.
export const SETTINGS_ENTRIES = [
  { key: 'missing', card: 'fix', ids: ['missing_details'], section: 'library', label: 'settings.row.missing.label' },
  { key: 'duplicates', card: 'fix', ids: ['duplicates'], section: 'library', label: 'settings.row.duplicates.label' },
  { key: 'checks', card: 'fix', ids: ['checks'], section: 'library', label: 'checks.title' },
  { key: 'people', card: 'organise', ids: ['people'], section: 'library', label: 'settings.row.people.label' },
  { key: 'files', card: 'organise', ids: ['source_files', 'library_folders'], section: 'library', label: 'metadata.section.files.label' },
  { key: 'savedwords', card: 'savedwords', ids: ['saved_words'], section: 'reading', label: 'settings.savedwords.title' },
  { key: 'language', card: 'language', ids: ['app_language'], section: 'look', label: 'settings.language.title' },
  { key: 'theme', card: 'appearance', ids: ['theme'], section: 'look', label: 'settings.appearance.theme.title' },
  { key: 'material', card: 'appearance', ids: ['material'], section: 'look', label: 'settings.appearance.group.material.title' },
  { key: 'colours', card: 'appearance', ids: ['app_colours'], section: 'look', label: 'settings.appearance.colours.title' },
  { key: 'fonts', card: 'fonts', ids: ['fonts'], section: 'look', label: 'settings.fonts.title' },
  { key: 'abs', card: 'abs', ids: ['audiobookshelf', 'sync'], section: 'connections', label: 'settings.abs.title' },
  { key: 'grimmory', card: 'grimmory', ids: ['grimmory', 'sync'], section: 'connections', label: 'settings.grimmory.title' },
  { key: 'koreader', card: 'koreader', ids: ['ereaders', 'pairing'], section: 'connections', label: 'settings.koreader.title' },
  { key: 'lookups', card: 'lookups', ids: ['lookups'], section: 'connections', label: 'settings.group.lookups.title' },
  { key: 'credits', card: 'lookups', ids: ['credit_names'], section: 'connections', label: 'settings.credits.title' },
  { key: 'name', card: 'profile', ids: ['profile'], section: 'account', label: 'account.name.label' },
  { key: 'password', card: 'profile', ids: ['password'], section: 'account', label: 'account.password.label' },
  { key: 'logout', card: 'profile', ids: ['logout'], section: 'account', label: 'account.logout.title' },
  { key: 'updates', card: 'updates', ids: ['updates'], section: 'updates', label: 'settings.updates.title', admin: true },
  { key: 'logs', card: 'logs', ids: ['logs'], section: 'updates', label: 'settings.logs.title', admin: true },
  { key: 'speech', card: 'speech', ids: ['speech'], section: 'admin', label: 'settings.speech.title', admin: true },
  { key: 'search', card: 'search', ids: ['search_index'], section: 'admin', label: 'account.reindex.title', admin: true },
]

// A section typed by its own name leads to the section itself. No card and no
// row to mark: the press opens the section.
export const SECTION_ENTRIES = ['library', 'reading', 'look', 'connections', 'account', 'updates', 'admin'].map((s) => ({
  key: `section-${s}`,
  card: null,
  ids: [`section_${s}`],
  section: s,
  label: `settings.section.${s}.label`,
  admin: s === 'updates' || s === 'admin',
}))

// entriesFor — the server's ranked ids as this reader's rows, best first, each once.
export function entriesFor(ids, admin) {
  const out = []
  for (const id of ids) {
    for (const e of [...SETTINGS_ENTRIES, ...SECTION_ENTRIES]) {
      if (e.ids.includes(id) && (admin || !e.admin) && !out.includes(e)) out.push(e)
    }
  }
  return out
}

// useSettingsSearch — what the server says about the words typed. Null until it
// has answered once; the last answer stays up while the next is on its way, so
// the list does not blink at every letter.
export function useSettingsSearch(q) {
  const [answer, setAnswer] = useState(null)
  const [retry, setRetry] = useState(0)
  const words = q.trim()
  useEffect(() => {
    if (!words) {
      setAnswer(null)
      return undefined
    }
    let live = true
    json('GET', `/settings/search?q=${encodeURIComponent(words)}`).then((r) => {
      if (!live) return
      setAnswer(r.ok ? { words, ids: r.data?.results || [] } : { words, ids: [], error: errText(r, t('settings.find.failed')) })
    })
    return () => { live = false }
  }, [words, retry])
  return { answer: words ? answer : null, again: () => setRetry((n) => n + 1) }
}

// LinkRow — a row that takes the reader somewhere: the library's tools and the
// results of a search are drawn by it, so the two behave alike.
export function LinkRow({ name, icon = null, label, sub = null, onOpen }) {
  return (
    <button type="button" className="settings-link" data-setting={name} onClick={onOpen}>
      {icon && <span className="settings-link-icon" aria-hidden="true">{icon}</span>}
      <span className="settings-link-said">
        <span className="settings-link-label">{label}</span>
        {sub && <span className="settings-link-sub">{sub}</span>}
      </span>
      <span className="settings-link-chevron" aria-hidden="true"><IconArrow size={18} /></span>
    </button>
  )
}

export function SearchResults({ search, q, admin, sectionLabel, sectionIcon, onOpen }) {
  const { answer, again } = search
  if (!answer) return null
  if (answer.error) return <LoadFailed text={answer.error} onRetry={again} />
  const rows = entriesFor(answer.ids, admin)
  if (rows.length === 0) {
    // Only once the answer is about what is in the box: "nothing matches" said
    // over a word still being typed is a claim about a different word.
    return answer.words === q.trim() ? <p className="microcopy">{t('settings.search.none', { q: answer.words })}</p> : null
  }
  return (
    <section aria-label={t('settings.find.results.aria')}>
      <Card pad="p-2">
        {rows.map((e) => (
          <LinkRow
            key={e.key}
            icon={sectionIcon(e.section)}
            label={t(e.label)}
            sub={e.card ? sectionLabel(e.section) : null}
            onOpen={() => onOpen(e)}
          />
        ))}
      </Card>
    </section>
  )
}

// The problems a reader can start from, and the words each one searches. Only the
// ones this web app has a row for: the phone app has four more.
const CONCERNS = ['sync', 'password', 'fetch', 'dark']

export function Concerns({ onPick }) {
  return (
    // KEEPS THE SEARCH BOX FOCUSED: the chips stand while it is, and a press that
    // took the focus would take the chip away before the press landed.
    <div className="settings-concerns" onMouseDown={(e) => e.preventDefault()}>
      <p className="microcopy">{t('settings.find.start')}</p>
      <div className="settings-concern-chips">
        {CONCERNS.map((c) => (
          <GhostButton key={c} type="button" onClick={() => onPick(t(`settings.concern.${c}.label`))}>
            {t(`settings.concern.${c}.label`)}
          </GhostButton>
        ))}
      </div>
    </div>
  )
}

// useFound — after a result is pressed, scroll its row into view and mark it for
// a moment. The row may arrive after a fetch, so it is looked for a few times.
export function useFound() {
  const [found, setFound] = useState(null)
  useEffect(() => {
    if (!found) return undefined
    let tries = 0
    let timer
    const seek = () => {
      const el = document.querySelector(`[data-setting="${found}"]`)
      if (!el) {
        if (++tries < 30) timer = setTimeout(seek, 100)
        return
      }
      el.scrollIntoView?.({ block: 'center' })
      el.classList.add('is-found')
      setTimeout(() => el.classList.remove('is-found'), 2400)
      // Once more when the cards above it have their answers and their height.
      setTimeout(() => el.isConnected && el.scrollIntoView?.({ block: 'center' }), 600)
      setFound(null)
    }
    // After the shell's own scroll to the top of the screen it has just opened.
    timer = setTimeout(seek, 60)
    return () => clearTimeout(timer)
  }, [found])
  return setFound
}
