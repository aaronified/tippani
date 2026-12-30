import { reportIfDatabaseBusy } from './databaseBusy.js'
import { t } from './i18n.js'

// Tiny fetch helpers (PLAN §10: fetch + useState suffice — no fetch libraries).
// Every response resolves to {ok, status, data}; API errors are {"error":"msg"}.

// The whole REST API is mounted under /api so the root path space is free for
// client-side routes. Callers still pass bare paths ("/books"); apiURL prefixes
// them. Covers (<img src>) and export links build /api URLs directly (see
// coverURL / exportURL in ui.jsx) since they don't go through these helpers.
export const API_BASE = '/api'
export const apiURL = (url) => (url && url.startsWith('/') ? API_BASE + url : url)

// DEMO — the read-only GitHub Pages build (VITE_DEMO=1). Lives here rather
// than App.jsx so any module can gate demo-only behavior without an import
// cycle through the app shell.
export const DEMO = import.meta.env.VITE_DEMO === '1'

// coverImgURL resolves a stored cover/poster/sticker/portrait path to its
// served URL — the ONE builder every <img src> uses. Demo fixtures carry
// data: URIs directly (a static host has no cover route); those pass through.
export const coverImgURL = (path) =>
  !path ? '' : String(path).startsWith('data:') ? path : `${API_BASE}/covers/${path}`

async function parse(r) {
  let data = null
  try {
    data = await r.json()
  } catch {
    // non-JSON or empty body — leave data null
  }
  return { ok: r.ok, status: r.status, data }
}

// fetch REJECTS on a transport failure (offline, Wi-Fi→cellular handover, a
// server restart mid-request, a backgrounded tab aborting). Callers uniformly
// write `const r = await json(...)` with no try/catch, so a rejection escaped as
// an unhandled promise rejection and every line after the await — including the
// setBusy(false) that re-enables the control — was skipped, stranding the UI
// with no error shown. Resolve to the same {ok:false} shape uploadWithProgress
// has always documented, so branching on r.ok is enough everywhere.
async function send(url, opts) {
  let res
  try {
    res = await globalThis.fetch(apiURL(url), opts)
  } catch {
    return { ok: false, status: 0, data: null }
  }
  const r = await parse(res)
  // The database door's refusal, heard once for the whole app (databaseBusy.js).
  reportIfDatabaseBusy(r)
  return r
}

// timeoutMs — A FETCH THAT NEVER RESOLVES IS A SCREEN THAT NEVER MOVES, and one
// screen in this app polls in a loop where that is fatal rather than annoying.
//
// fetch has no timeout of its own. It rejects on a transport failure, which is
// the case send() already handles — but a connection that is ACCEPTED and then
// never answered is not a failure, it is an open socket, and the promise simply
// stays pending. That is not a hypothetical: Docker's port proxy keeps listening
// on the host port while the container behind it is being recreated, so every
// poll aimed at a restarting Tippani — from the box itself as readily as from a
// laptop — can be accepted by something that will never reply.
//
// So the update poll (Settings.jsx) passes a bound and gets the same
// {ok:false, status:0} an unreachable server gives it. OFF BY DEFAULT: a timeout
// on an import or a backup would abort work the server is really doing, and
// "took a while" is not an error anywhere else in this app.
export async function json(method, url, body, { timeoutMs } = {}) {
  const opts = { method }
  if (body !== undefined) {
    opts.headers = { 'Content-Type': 'application/json' }
    opts.body = JSON.stringify(body)
  }
  if (timeoutMs > 0) opts.signal = AbortSignal.timeout(timeoutMs)
  return send(url, opts)
}

// upload posts a single file as multipart form data (field name "file").
//
// `fields` are extra form values sent beside it, and the one caller is the
// import target's "Read this as…" — the sniffer can be wrong in a way the
// staging queue cannot repair, so the reader's answer has to travel with the
// same bytes rather than as a second request.
// blobFromDataURL turns a data: URL into a Blob WITHOUT fetch. The page's Content-Security-Policy
// sets no connect-src, so it falls back to default-src 'self', and a fetch of a data: URL is a
// connection that policy refuses (checked in a real browser: 'Failed to fetch'). A picture the
// server hands back as a data: URL — a fetched signature — has to be decoded here.
export function blobFromDataURL(dataUrl) {
  const m = /^data:([^;,]*)(;base64)?,([\s\S]*)$/.exec(dataUrl || '')
  if (!m) throw new globalThis.Error('not a data: URL')
  const bytes = m[2]
    ? Uint8Array.from(globalThis.atob(m[3]), (c) => c.charCodeAt(0))
    : new globalThis.TextEncoder().encode(globalThis.decodeURIComponent(m[3]))
  return new Blob([bytes], { type: m[1] || 'application/octet-stream' })
}

export async function upload(url, file, fields) {
  const form = new FormData()
  form.append('file', file)
  for (const [k, v] of Object.entries(fields || {})) form.append(k, v)
  return send(url, { method: 'POST', body: form })
}

// uploadWithProgress POSTs a prepared FormData and reports upload progress —
// fetch has no upload-progress event, so this uses XMLHttpRequest. onProgress
// receives a 0..1 fraction while the body streams up (then 1 once it's fully
// sent and the server is working). Resolves to the same {ok, status, data}
// shape as the other helpers; a network/abort error resolves to {ok:false}
// rather than rejecting, so callers can branch on r.ok uniformly. Same-origin,
// so the browser attaches cookies + Sec-Fetch-Site for the auth/CSRF checks.
export function uploadWithProgress(url, form, onProgress) {
  return new Promise((resolve) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', apiURL(url))
    xhr.upload.onprogress = (e) => {
      if (onProgress && e.lengthComputable) onProgress(e.loaded / e.total)
    }
    xhr.upload.onload = () => onProgress && onProgress(1)
    xhr.onload = () => {
      let data = null
      try {
        data = JSON.parse(xhr.responseText)
      } catch {
        // non-JSON or empty body — leave data null
      }
      resolve({ ok: xhr.status >= 200 && xhr.status < 300, status: xhr.status, data })
    }
    xhr.onerror = () => resolve({ ok: false, status: 0, data: null })
    xhr.send(form)
  })
}

// downloadPost POSTs a JSON body and saves the response as a file (used for the
// export endpoints, which stream markdown rather than JSON). Same-origin, so the
// browser adds Sec-Fetch-Site + cookies for the CSRF/auth checks.
export async function downloadPost(url, body, filename) {
  const r = await globalThis.fetch(apiURL(url), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (!r.ok) return false
  const blob = await r.blob()
  const href = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = href
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  // Revoke LATER: browsers (mobile especially) save blob URLs asynchronously;
  // an immediate revoke races the save and truncates the file.
  setTimeout(() => URL.revokeObjectURL(href), 60_000)
  return true
}

// errText extracts the server's error message with a fallback.
// THE FALLBACK IS RESOLVED HERE RATHER THAN SPELLED AT THE CALL SITE, so a
// caller that names no failure still says something in the reader's language.
// The server's own `error` string wins when there is one — that half is Go's and
// is not this pass's.
// The sentences the server writes for a lookup that failed, said in the
// reader's language (W-282). The server keeps its English for programs, so they
// are told apart by their words; test/rules/lookup-sentences.test.js and
// book-lookup-sentences.test.js hold them to the Go. Any other words come back
// as they are.
export const LOOKUP_SENTENCES = {
  'Tippani is busy saving other changes and could not finish this. Try again in a minute.': 'error.busy',
  'lookup failed — try again in a moment': 'error.lookup.retry',
  'book lookup failed': 'error.lookup.book',
  'movie lookup failed': 'error.lookup.movie',
  'game lookup failed': 'error.lookup.game',
  "Google Books' shared quota is used up — add a free key in Settings › Connections": 'error.lookup.quota',
  "Google Books' free shared quota is used up for today, and Open Library had no match. Add your own free Google Books API key in Settings › Connections — it's instant and gives you a private quota.": 'error.lookup.books-quota',
  'Your Google Books API key was rejected or is out of quota, and Open Library had no match. Check the key in Settings › Connections.': 'error.lookup.books-key',
  'show lookup failed': 'error.lookup.show',
  'TMDB lookup failed': 'error.lookup.tmdb',
  'TheTVDB lookup failed': 'error.lookup.tvdb',
  'IGDB lookup failed': 'error.lookup.igdb',
  'that Wikidata record could not be read': 'error.lookup.wikidata-record',
  'that IGDB id did not resolve to a game': 'error.lookup.igdb-id',
  "TMDB rejected the key. A v4 token starts with 'ey' — paste the v3 API key (not the account username) in Settings › Connections, or re-check the token.": 'error.lookup.tmdb-rejected.token',
  'TMDB rejected the key — re-check it in Settings › Connections': 'error.lookup.tmdb-rejected',
  'TMDB rejected the key — re-check it in Settings › Connections.': 'error.lookup.tmdb-rejected.stop',
  'TheTVDB rejected the key — re-check it in Settings › Connections': 'error.lookup.tvdb-rejected',
  'TheTVDB rejected the key — re-check it in Settings › Connections.': 'error.lookup.tvdb-rejected.stop',
  "TheTVDB rejected the key, so these results are TMDB's. A free (user-supported) TheTVDB key also needs your subscriber PIN — add it in Settings › Connections.": 'error.lookup.tvdb-warning',
  'IGDB rejected the credentials. Twitch answers a wrong client id OR secret the same way, so re-check both in Settings › Connections.': 'error.lookup.igdb-rejected.twitch',
  'IGDB rejected the credentials — re-check BOTH the client id and the secret in Settings › Connections': 'error.lookup.igdb-rejected',
  'No film/show source is configured — add a TheTVDB key (the default) or a TMDB key in Settings › Connections': 'error.lookup.no-movie-source',
  'TMDB API key not configured (add one in Settings › Connections)': 'error.lookup.no-tmdb-key',
  'TheTVDB API key not configured (save a key in Settings › Connections)': 'error.lookup.no-tvdb-key',
  'no TheTVDB key configured': 'error.lookup.no-tvdb-key.cast',
  'this title has no TheTVDB id — set one, or use Look up to match it first': 'error.lookup.no-tvdb-id',
  'IGDB needs a Twitch client id AND secret (add both in Settings › Connections)': 'error.lookup.no-igdb-key',
  'company links come from IGDB — add the IGDB client id and secret in Settings › Connections first': 'error.lookup.company-links',
  'these links come from TMDB — add a TMDB key in Settings › Connections first': 'error.lookup.people-links',
  // Why a re-verify did not check a work, and what its apply says of a picture it could not get (W-319).
  'games are looked up in IGDB, which needs its client id and secret — add them in Settings › Connections': 'reverify.why.game-key',
  'IGDB has no game called exactly this — use Look up to pin it': 'reverify.why.game-none',
  'IGDB has several games called exactly this — use Look up to choose one': 'reverify.why.game-several',
  'IGDB answered with an id this app cannot read — use Look up to pin it': 'reverify.why.game-id',
  'the pinned source needs its key — add it in Settings › Connections': 'reverify.why.pinned-key',
  'no pinned identity (TMDB/TheTVDB id) — use Look up to pin this title first': 'reverify.why.unpinned',
  'could not read this book — try again': 'reverify.why.unread.book',
  'could not read this title — try again': 'reverify.why.unread.title',
  'no re-checkable identity (isbn, asin or google id) — use Look up to re-pin this book first': 'reverify.why.book-unpinned',
  'this book is pinned by ASIN — Amazon lookups need the cookie in Settings › Connections': 'reverify.why.asin-cookie',
  'the source no longer returns this identity': 'reverify.why.gone',
  'nothing saved for this name yet — fetch it from the People console first': 'reverify.why.unsaved',
  'no confident match found': 'reverify.why.no-match',
  'could not read what is stored now — try again': 'reverify.why.unread.stored',
  'cover: fetch failed — other fields applied': 'reverify.note.cover',
  'poster: fetch failed — other fields applied': 'reverify.note.poster',
  'portrait: fetch failed — other fields applied': 'reverify.note.portrait',
  'month and day left: the year kept is another, or the date is already there': 'reverify.note.month-day',
  // Choosing which person a name means (ADR-0995).
  'more than one person has this name: choose in Checks': 'reverify.why.choose',
  'you answered None of these for this name': 'reverify.why.none-of-these',
  'answer with exactly one of option, none or link': 'people.choice.error.one-answer',
  'paste a Wikipedia, Wikidata, Open Library or TMDB link': 'people.choice.error.link-kind',
  'that link does not lead to a person': 'people.choice.error.not-a-person',
  'paste a Wikipedia or Wikidata link': 'people.choice.error.link-kind-company',
  'that link does not lead to a company': 'people.choice.error.not-a-company',
  // Why Undo could not put a quote back (trash_undo.go).
  'the book this quote belongs to has been deleted for good, so it cannot be restored': 'error.undo.book-gone',
  'the film or show this quote belongs to has been deleted for good, so it cannot be restored': 'error.undo.screen-gone',
}
// The server's sentences with a name or a supplier's own error in the middle: the shape, the key, and what goes in it.
const LOOKUP_SHAPES = [
  [/^restore «(.*)» from the bin first: this quote belongs to it$/s, 'error.undo.work-first', ([title]) => ({ title })],
  [/^IGDB's game by this title is already «(.*)» in your library — use Look up to choose another$/s,
    'reverify.why.game-taken', ([title]) => ({ title })],
  [/^TheTVDB refused: (.*)$/s, 'cast.picture.tried.tvdb-refused', ([why]) => ({ why })],
  [/^no role matching (.*) on TheTVDB (movie|show) (\d+)$/s,
    'cast.picture.tried.tvdb-no-role', ([role, kind, id]) => ({ role, kind: t(`vocab.kind.${kind}.label`), id })],
]
export const inReadersWords = (words) => {
  if (Object.hasOwn(LOOKUP_SENTENCES, words)) return t(LOOKUP_SENTENCES[words])
  for (const [shape, key, vars] of LOOKUP_SHAPES) {
    const found = typeof words === 'string' && words.match(shape)
    if (found) return t(key, vars(found.slice(1)))
  }
  return words
}

export function errText(res, fallback) {
  return inReadersWords(res.data && res.data.error) || fallback || t('error.generic')
}

// copyText copies text to the clipboard, returning true on success. The async
// Clipboard API only exists in a secure context (HTTPS or localhost); a
// self-hosted instance reached over plain HTTP has navigator.clipboard
// undefined, so writeText silently no-ops. This falls back to a hidden
// <textarea> + execCommand('copy'), which works on insecure origins too.
export async function copyText(text) {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // permission denied / not focused — fall through to the legacy path
  }
  try {
    const ta = document.createElement('textarea')
    ta.value = text
    ta.setAttribute('readonly', '')
    ta.style.position = 'fixed'
    ta.style.top = '-1000px'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    ta.setSelectionRange(0, ta.value.length)
    const ok = document.execCommand('copy')
    ta.remove()
    return ok
  } catch {
    return false
  }
}

// putUpload is `upload` for a route that replaces rather than creates: a work's
// source file is PUT, because a second one takes the first's place.
export async function putUpload(url, file, fields) {
  const form = new FormData()
  form.append('file', file)
  for (const [k, v] of Object.entries(fields || {})) form.append(k, v)
  return send(url, { method: 'PUT', body: form })
}
