// Photographs every screen and overlay of the web app for a screenshots-only review.
//
//   node ui-polish/web/shoot.cjs <tippani-binary> <out-dir> [variant ...]
//
// Boots its own offline server on an empty data dir, seeds the journeys' curated library plus some hostile rows,
// then walks every route and presses every control, keeping each new overlay. Progress tooling, not a test.
const { chromium } = require('playwright')
const fs = require('node:fs')
const path = require('node:path')
const { execFileSync } = require('node:child_process')

const REPO = path.resolve(__dirname, '..', '..')
const [BINARY, OUT, ...ONLY] = process.argv.slice(2)
const USER = { username: 'journey-reader', password: 'journey-reader-pw' }

const VARIANTS = [
  { id: 'phone', width: 390, height: 844, phone: true, crawl: true, prefs: { theme: 'light' } },
  { id: 'desk', width: 1280, height: 900, crawl: true, prefs: { theme: 'light' } },
  { id: 'phone-dark', width: 390, height: 844, phone: true, prefs: { theme: 'dark' } },
  { id: 'desk-dark', width: 1280, height: 900, prefs: { theme: 'dark' } },
  { id: 'phone-big', width: 390, height: 844, phone: true, crawl: true, prefs: { theme: 'light', sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 } },
  { id: 'phone-bn', width: 390, height: 844, phone: true, prefs: { theme: 'light', locale: 'bn' } },
  // in-page states: tabs, pills, switches and expanders, which open nothing over the page
  { id: 'phone-states', width: 390, height: 844, phone: true, states: true, prefs: { theme: 'light' } },
  { id: 'desk-states', width: 1280, height: 900, states: true, prefs: { theme: 'light' } },
]
const PLAIN_PREFS = { theme: 'light', sizeDisplay: 100, sizeUi: 100, sizeMono: 100, sizeHand: 100, locale: 'en' }

// never pressed: they end the session, restart the server or wipe the scratch library mid-run
const NEVER = /sign ?out|log ?out|update now|reset|restore|delete (account|everything)|factory|switch account|restart/i

let shots = 0
const manifest = []
const notes = []
const seenOverlay = new Set()
const pressed = new Map()

async function shot(page, variant, screen, state) {
  const n = String(++shots).padStart(4, '0')
  const slug = (s) => String(s).toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 50)
  const name = `${n}-${slug(screen)}-${slug(state)}-${variant}.png`
  await page.screenshot({ path: path.join(OUT, name) })
  manifest.push([n, name, screen, state, variant].join('\t'))
}

const settle = async (page) => {
  await page.waitForLoadState('networkidle', { timeout: 5000 }).catch(() => {})
  await page.waitForTimeout(250)
}

// ---- the world ----------------------------------------------------------------------

function epub(dir) {
  const py = `
import zipfile, sys
lines = ["It was the best of times, it was the worst of times.", "Call me Ishmael.", "All happy families are alike."]
z = zipfile.ZipFile(sys.argv[1], "w")
z.writestr("mimetype", "application/epub+zip")
z.writestr("META-INF/container.xml", '<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="c.opf" media-type="application/oebps-package+xml"/></rootfiles></container>')
z.writestr("c.opf", '<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="2.0" unique-identifier="i"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Sample</dc:title><dc:identifier id="i">x</dc:identifier><dc:language>en</dc:language></metadata><manifest><item id="a" href="a.html" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>')
z.writestr("a.html", "<html><body><h1>Chapter the First</h1>" + "".join("<p>%s</p>" % l for l in lines) + "</body></html>")
`
  execFileSync('python3', ['-I', '-c', py, path.join(dir, 'A Sample Book.epub')])
  fs.writeFileSync(path.join(dir, 'Some Film (1999).srt'), '1\n00:01:10,000 --> 00:01:12,000\nHere is looking at you.\n\n2\n00:05:00,000 --> 00:05:03,000\nWe will always have Paris.\n')
}

async function extras(api, library) {
  const tried = async (what, f) => { try { return await f() } catch (e) { notes.push(`seed ${what}: ${e.message.slice(0, 200)}`) } }
  const long = await tried('long book', () => api('POST', '/books', {
    title: 'The Extraordinarily Long and Unreasonably Detailed Chronicle of a Household That Never Once Managed to Finish a Sentence, Volume the Third',
    authors: ['Maximiliana Wolfeschlegelsteinhausenbergerdorff-Featherstonehaugh'], year: 1847,
  }))
  const bare = await tried('empty book', () => api('POST', '/books', { title: 'A book with nothing in it', authors: ['Nobody'] }))
  if (long) {
    await tried('verse', () => api('POST', '/annotations', { book_id: long.id, quote: 'Shall I compare thee\n    to a summer’s day?\nThou art more lovely\n    and more temperate.', note: 'indented verse' }))
    await tried('url', () => api('POST', '/annotations', { book_id: long.id, quote: 'https://example.org/a/very/long/path/that/never/breaks/anywhere/at/all/because/it/has/no/spaces.html', tags: ['reading.list_for_winter@home.shelf_of.unread'] }))
    await tried('arabic', () => api('POST', '/annotations', { book_id: long.id, quote: 'الكتاب خير جليس في الزمان، لا يملّ منه صاحبه ولا يشكو.', language: 'ar' }))
    await tried('bengali', () => api('POST', '/annotations', { book_id: long.id, quote: 'যেথায় থাকে সবার অধম দীনের হতে দীন, সেইখানে যে চরণ তোমার রাজে।', language: 'bn' }))
    await tried('marks', () => api('POST', '/annotations', { book_id: long.id, quote: 'this  quote has  double spaces , a space before the comma and an "unclosed quotation' }))
    await tried('short', () => api('POST', '/annotations', { book_id: long.id, quote: 'No.' }))
  }
  await tried('second reader', () => api('POST', '/admin/users', { username: 'a.rather.long.username@example.org', password: 'second-reader-pw' }))
  for (const w of ['sonder', 'petrichor', 'antidisestablishmentarianism']) await tried('word', () => api('POST', '/saved-words', { word: w, language: 'en' }))
  const items = ((await tried('list quotes', () => api('GET', '/books/' + (long?.id ?? 1)))) || {}).annotations || []
  const full = await tried('anthology', () => api('POST', '/anthologies', { title: 'Things worth reading twice, and then once more for luck', description: 'Lines I keep coming back to.' }))
  if (full && items.length) await tried('entries', () => api('POST', `/anthologies/${full.id}/entries`, { items: items.map((a) => ({ kind: 'annotation', item_id: a.id })) }))
  await tried('empty anthology', () => api('POST', '/anthologies', { title: 'Empty so far' }))
  await tried('mounts', async () => {
    await api('PUT', '/admin/mounts', { mounts: [{ id: 'library', label: 'Library', path: library }] })
    const { books } = await api('GET', '/books')
    await api('POST', '/sources/attach-mounted', { mount: 'library', rel: 'A Sample Book.epub', subject: 'book', id: books[0].id })
    const movies = await api('GET', '/movies')
    await api('POST', '/sources/attach-mounted', { mount: 'library', rel: 'Some Film (1999).srt', subject: 'screen', id: movies.movies[0].id })
  })
  await tried('show preference', () => api('PUT', '/auth/me/preferences', { showAnthologies: true }))
}

async function ids(api) {
  const out = { books: [], movies: [], boards: [], anthologies: [] }
  const books = (await api('GET', '/books')).books || []
  const movies = (await api('GET', '/movies')).movies || []
  const boards = (await api('GET', '/boards')).boards || []
  const anth = (await api('GET', '/anthologies')).anthologies || []
  const pick = (list, f) => { const x = list.find(f); return x ? x.id : list[0]?.id }
  out.books = [...new Set([pick(books, (b) => b.title.startsWith('The Extraordinarily')), books[0]?.id, pick(books, (b) => b.title.startsWith('A book with nothing'))])]
  out.movies = [...new Set([movies[0]?.id, pick(movies, (m) => /show|series/i.test(`${m.kind} ${m.type} ${m.media_type}`)), movies[movies.length - 1]?.id])]
  out.boards = boards.slice(0, 2).map((b) => b.id)
  out.anthologies = anth.map((a) => a.id)
  return out
}

function routes(x) {
  return [
    ['Home', '/'],
    ['Library', '/library'],
    ...x.books.map((id, i) => [`Book page ${i + 1}`, `/books/${id}`]),
    ['Catalogue', '/catalogue'],
    ...x.movies.map((id, i) => [`Film or show page ${i + 1}`, `/catalogue/${id}`]),
    ['Quotes boards', '/quotes'],
    ['All quotes', '/quotes/all'],
    ...x.boards.map((id, i) => [`Board page ${i + 1}`, `/quotes/${id}`]),
    ['Anthologies', '/anthologies'],
    ...x.anthologies.map((id, i) => [`Anthology page ${i + 1}`, `/anthologies/${id}`]),
    ['Search', '/search'],
    ['Metadata', '/metadata'],
    ['Metadata works', '/metadata/works'],
    ['Metadata people', '/metadata/people'],
    ['Metadata characters', '/metadata/characters'],
    ['Metadata sources', '/metadata/sources'],
    ['Metadata source files', '/metadata/files'],
    ['Settings', '/settings'],
    ['Settings theme', '/settings/theme'],
    ['Settings language and font', '/settings/lang'],
    ['Settings server', '/settings/server'],
    ['Checks', '/checks'],
    ['Stray marks', '/cleanup'],
    ['Profile', '/profile'],
    ['Tags', '/tags'],
    ['Unknown address', '/nowhere'],
  ]
}

// ---- in-page states -----------------------------------------------------------------

const TOGGLES = 'button, [role="tab"], [role="radio"], [role="switch"], [role="checkbox"], input[type="checkbox"], summary, [aria-expanded], [aria-pressed]'

// what the page says, and which of its controls are on: two states that differ in neither are one picture
const faceOf = (page) => page.evaluate(() => {
  const main = document.querySelector('main') || document.body
  const on = [...main.querySelectorAll('[aria-pressed="true"],[aria-selected="true"],[aria-checked="true"],[aria-expanded="true"],input:checked,.active')]
    .map((e) => (e.getAttribute('aria-label') || e.innerText || e.name || '').trim().slice(0, 30))
  return `${main.innerText}|${on.join(',')}`.replace(/\d+/g, '#')
})

async function states(page, variant, base, screen, route, reset) {
  await open(page, base, route)
  const start = await faceOf(page)
  const faces = new Set([start])
  const list = sample(await togglesOn(page)).slice(0, 30)
  for (const c of list) {
    try {
      await open(page, base, route)
      await togglesOn(page)
      await press(page, c.i)
      if (await overlay(page)) continue
      const face = await faceOf(page)
      if (faces.has(face)) continue
      faces.add(face)
      const state = `after pressing ${c.name || 'an unnamed control'}`
      await shot(page, variant, screen, state)
      if (route.startsWith('/settings') || route === '/search') await reset()
    } catch (e) { notes.push(`${variant} ${route} state [${c.name}]: ${e.message.split('\n')[0]}`) }
  }
  await reset()
}

async function togglesOn(page) {
  return page.evaluate((sel) => {
    let i = 0
    document.querySelectorAll('[data-shoot-c]').forEach((e) => e.removeAttribute('data-shoot-c'))
    const main = document.querySelector('main') || document.body
    return [...main.querySelectorAll(sel)].flatMap((el) => {
      const r = el.getBoundingClientRect()
      const st = getComputedStyle(el)
      if (!r.width || !r.height || st.visibility === 'hidden' || st.display === 'none' || el.disabled) return []
      const name = (el.getAttribute('aria-label') || el.innerText || el.getAttribute('title') || el.parentElement?.innerText || '').trim().replace(/\s+/g, ' ').slice(0, 80)
      el.setAttribute('data-shoot-c', String(i))
      return [{ i: i++, name, cls: el.className && String(el.className).slice(0, 60) }]
    })
  }, TOGGLES)
}

// the screens no press reaches: the picture framer and a finished re-verify
async function extraScreens(page, variant, base, api, x, picture) {
  try {
    await open(page, base, `/books/${x.books[1]}`)
    await page.getByRole('button', { name: /^details$/i }).first().click({ timeout: 3000 })
    await page.waitForTimeout(600)
    await shot(page, variant, 'Book page', 'details, before a cover is chosen')
    const file = page.locator('input[type="file"]').first()
    if (await file.count()) {
      await file.setInputFiles(picture)
      await page.waitForTimeout(900)
      await shot(page, variant, 'Book page', 'a wide picture chosen as the cover')
    }
  } catch (e) { notes.push(`${variant} cover: ${e.message.split('\n')[0]}`) }
  try {
    await open(page, base, '/metadata/people')
    const name = page.getByText('Albert Einstein', { exact: true }).first()
    await name.click({ timeout: 3000 })
    await page.waitForTimeout(700)
    await shot(page, variant, 'Person record', 'open')
    const file = page.locator('input[type="file"]').first()
    if (await file.count()) {
      await file.setInputFiles(picture)
      await page.waitForTimeout(900)
      await shot(page, variant, 'Person record', 'a wide picture chosen as the portrait')
    }
  } catch (e) { notes.push(`${variant} portrait: ${e.message.split('\n')[0]}`) }
  try {
    const r = await api('POST', '/metadata/reverify', { book_ids: x.books.slice(0, 2), movie_ids: x.movies.slice(0, 1) })
    const job = r.job_id ?? r.job?.id ?? r.id
    notes.push(`${variant} reverify answered ${JSON.stringify(r).slice(0, 200)}`)
    if (job) {
      await page.waitForTimeout(4000)
      await open(page, base, `/metadata/reverify/${job}`)
      await page.waitForTimeout(1000)
      await shot(page, variant, 'Re-verify review', 'a finished check that reached no catalogue')
      await scrollShots(page, variant, 'Re-verify review', 'page')
    }
  } catch (e) { notes.push(`${variant} reverify: ${e.message.split('\n')[0]}`) }
}

// ---- the walk -----------------------------------------------------------------------

const CONTROLS = 'button, [role="button"], [role="tab"], [role="combobox"], [aria-haspopup], summary'
const OVERLAYS = '[role="dialog"], [role="alertdialog"], [role="menu"], [role="listbox"], dialog[open]'

// the controls on top right now, each with the name a reader would call it by
async function controls(page, within) {
  return page.evaluate(([sel, within]) => {
    const root = within ? document.querySelector(`[data-shoot="${within}"]`) : document
    if (!root) return []
    let i = 0
    return [...root.querySelectorAll(sel)].flatMap((el) => {
      const r = el.getBoundingClientRect()
      const st = getComputedStyle(el)
      if (!r.width || !r.height || st.visibility === 'hidden' || st.display === 'none' || el.disabled) return []
      const name = (el.getAttribute('aria-label') || el.innerText || el.getAttribute('title') || '').trim().replace(/\s+/g, ' ').slice(0, 80)
      el.setAttribute('data-shoot-c', String(i))
      return [{ i: i++, name, cls: el.className && String(el.className).slice(0, 60) }]
    })
  }, [CONTROLS, within || null])
}

// what is open over the page: a signature to tell one overlay from another, and a mark on the topmost
async function overlay(page) {
  return page.evaluate((sel) => {
    const all = [...document.querySelectorAll(sel)].filter((el) => {
      const r = el.getBoundingClientRect()
      return r.width > 40 && r.height > 30 && getComputedStyle(el).visibility !== 'hidden'
    })
    document.querySelectorAll('[data-shoot]').forEach((e) => e.removeAttribute('data-shoot'))
    const top = all[all.length - 1]
    if (!top) return null
    top.setAttribute('data-shoot', 'top')
    const head = top.getAttribute('aria-label') || top.querySelector('h1,h2,h3,h4,[class*="title"]')?.innerText || ''
    const acts = [...top.querySelectorAll('button,[role="option"],[role="menuitem"]')].slice(0, 14).map((b) => (b.getAttribute('aria-label') || b.innerText || '').trim().slice(0, 20))
    return { title: head.trim().replace(/\s+/g, ' ').slice(0, 60), sig: `${top.getAttribute('role')}|${head}|${acts.join(',')}`.replace(/\d+/g, '#'), count: all.length }
  }, OVERLAYS)
}

async function scrollShots(page, variant, screen, base) {
  for (let i = 1; i <= 6; i++) {
    const moved = await page.evaluate(() => {
      const el = [document.scrollingElement, ...document.querySelectorAll('main, [class*="scroll"]')]
        .find((e) => e && e.scrollHeight > e.clientHeight + 24 && (e === document.scrollingElement || /auto|scroll/.test(getComputedStyle(e).overflowY)))
      if (!el) return false
      const before = el.scrollTop
      el.scrollTop = before + el.clientHeight * 0.85
      return el.scrollTop > before + 8
    })
    if (!moved) return
    await page.waitForTimeout(150)
    await shot(page, variant, screen, `${base} scrolled ${i}`)
  }
}

async function overlayScroll(page, variant, screen, state) {
  for (let i = 1; i <= 3; i++) {
    const moved = await page.evaluate(() => {
      const top = document.querySelector('[data-shoot="top"]')
      if (!top) return false
      const el = [top, ...top.querySelectorAll('*')].find((e) => e.scrollHeight > e.clientHeight + 24 && /auto|scroll/.test(getComputedStyle(e).overflowY))
      if (!el) return false
      const before = el.scrollTop
      el.scrollTop = before + el.clientHeight * 0.85
      return el.scrollTop > before + 8
    })
    if (!moved) return
    await page.waitForTimeout(150)
    await shot(page, variant, screen, `${state} scrolled ${i}`)
  }
}

async function open(page, base, route) {
  await page.goto(base + route, { waitUntil: 'domcontentloaded' })
  await settle(page)
}

async function press(page, i) {
  const el = page.locator(`[data-shoot-c="${i}"]`).first()
  // a control under the floating dock is pressed from script, as a reader would after nudging the page
  await el.click({ timeout: 1200 }).catch(() => el.evaluate((e) => e.click(), null, { timeout: 1200 }))
  await page.waitForTimeout(450)
}

// at most two of a kind, so forty cards do not mean forty presses
function sample(list) {
  const per = new Map()
  return list.filter((c) => {
    if (NEVER.test(c.name)) return false
    const key = `${c.name.replace(/\d+/g, '#').split(' ').slice(0, 3).join(' ')}|${c.cls}`
    const byClass = `class|${c.cls}`
    const n = (per.get(key) || 0) + 1
    const m = (per.get(byClass) || 0) + 1
    per.set(key, n)
    per.set(byClass, m)
    return n <= 2 && m <= 6
  })
}

async function crawl(page, variant, base, screen, route) {
  await open(page, base, route)
  // the bars on every screen are tried on three routes, then left alone
  const first = sample(await controls(page)).filter((c) => {
    const key = `${variant}|${c.name}|${c.cls}`
    const n = (pressed.get(key) || 0) + 1
    pressed.set(key, n)
    return n <= 3
  })
  for (const c of first) {
    try {
      await open(page, base, route)
      await controls(page)
      await press(page, c.i)
      const o = await overlay(page)
      if (!o) continue
      const key = `${variant}|${o.sig}`
      if (seenOverlay.has(key)) continue
      seenOverlay.add(key)
      const state = `pressed ${c.name || 'an unnamed control'}`
      await shot(page, variant, screen, state)
      await overlayScroll(page, variant, screen, state)
      // one level further: what opens from inside what just opened
      await overlay(page)
      const inner = sample(await controls(page, 'top')).filter((d) => !/^(close|cancel|back|done|discard)\b|^[✕✓×]$/i.test(d.name)).slice(0, 14)
      for (const d of inner) {
        try {
          await open(page, base, route)
          await controls(page)
          await press(page, c.i)
          if (!(await overlay(page))) break
          await controls(page, 'top')
          await press(page, d.i)
          const p = await overlay(page)
          if (!p || seenOverlay.has(`${variant}|${p.sig}`)) continue
          seenOverlay.add(`${variant}|${p.sig}`)
          await shot(page, variant, screen, `${state}, then ${d.name || 'an unnamed control'}`)
          await overlayScroll(page, variant, screen, `${state}, then ${d.name}`)
        } catch (e) { notes.push(`${variant} ${route} [${c.name} > ${d.name}]: ${e.message.split('\n')[0]}`) }
      }
    } catch (e) { notes.push(`${variant} ${route} [${c.name}]: ${e.message.split('\n')[0]}`) }
  }
  // a right click or long press on the first card
  try {
    await open(page, base, route)
    const card = page.locator('article, [class*="quote-card"], [class*="hand-card"]').first()
    if (await card.count()) {
      await card.click({ button: 'right', timeout: 1000 })
      await page.waitForTimeout(400)
      const o = await overlay(page)
      if (o && !seenOverlay.has(`${variant}|${o.sig}`)) {
        seenOverlay.add(`${variant}|${o.sig}`)
        await shot(page, variant, screen, 'right-clicked the first card')
      }
    }
  } catch { /* no card to open a menu on */ }
}

async function signIn(page, base, who) {
  await page.goto(base + '/', { waitUntil: 'domcontentloaded' })
  await page.locator('input[autocomplete="username"]').fill(who.username)
  await page.locator('input[type="password"]').first().fill(who.password)
  await page.keyboard.press('Enter')
  await page.locator('input[type="password"]').first().waitFor({ state: 'hidden', timeout: 15000 })
  await settle(page)
}

function contextFor(browser, v) {
  return browser.newContext({
    viewport: { width: v.width, height: v.height },
    deviceScaleFactor: v.phone ? 2 : 1,
    isMobile: !!v.phone,
    hasTouch: !!v.phone,
    reducedMotion: 'reduce',
    colorScheme: v.prefs.theme,
  })
}

async function main() {
  fs.mkdirSync(OUT, { recursive: true })
  const harness = path.join(REPO, 'web/frontend/test/journeys/harness')
  const { startServer } = await import(path.join(harness, 'server.mjs'))
  const { seedFixture, apiSession } = await import(path.join(harness, 'seed-fixture.mjs'))
  const browser = await chromium.launch()

  // the screens nobody is signed in on: an empty instance, then the sign-in form
  const blank = await startServer({ binary: BINARY, goldenData: null })
  for (const v of VARIANTS) {
    if (ONLY.length && !ONLY.includes(v.id)) continue
    const ctx = await contextFor(browser, v)
    const page = await ctx.newPage()
    await open(page, blank.baseUrl, '/')
    await shot(page, v.id, 'First run', 'create the first account')
    await scrollShots(page, v.id, 'First run', 'create the first account')
    await ctx.close()
  }
  await blank.stop()

  const server = await startServer({ binary: BINARY, goldenData: null })
  const base = server.baseUrl
  const library = fs.mkdtempSync('/tmp/shoot-library-')
  epub(library)
  await seedFixture({ baseUrl: base, ...USER })
  const { api } = apiSession(base)
  await api('POST', '/auth/login', USER)
  await extras(api, library)
  const x = await ids(api)
  const list = routes(x)

  for (const v of VARIANTS) {
    if (ONLY.length && !ONLY.includes(v.id)) continue
    await api('PUT', '/auth/me/preferences', { ...PLAIN_PREFS, ...v.prefs }).catch((e) => notes.push(`prefs ${v.id}: ${e.message}`))
    const ctx = await contextFor(browser, v)
    const page = await ctx.newPage()
    page.on('pageerror', (e) => notes.push(`${v.id} page error: ${e.message.split('\n')[0]}`))

    await open(page, base, '/')
    await shot(page, v.id, 'Sign in', 'empty form')
    await page.locator('input[autocomplete="username"]').fill(USER.username)
    await page.locator('input[type="password"]').first().fill('not the password')
    await page.keyboard.press('Enter')
    await settle(page)
    await shot(page, v.id, 'Sign in', 'wrong password')
    await signIn(page, base, USER)

    if (v.states) {
      const reset = () => api('PUT', '/auth/me/preferences', { ...PLAIN_PREFS, ...v.prefs, showAnthologies: true }).catch(() => {})
      const picture = path.join(library, 'wide.png')
      execFileSync('python3', ['-I', '-c', 'import sys\nfrom PIL import Image, ImageDraw\nim = Image.new("RGB", (1600, 700), (190, 120, 60))\nd = ImageDraw.Draw(im)\nd.ellipse((600, 150, 1000, 550), fill=(40, 60, 90))\nim.save(sys.argv[1])', picture])
      await extraScreens(page, v.id, base, api, x, picture)
      for (const [screen, route] of list) {
        await states(page, v.id, base, screen, route, reset)
        fs.writeFileSync(path.join(OUT, 'manifest.tsv'), manifest.join('\n') + '\n')
        fs.writeFileSync(path.join(OUT, 'notes.txt'), notes.join('\n') + '\n')
        console.log(`${v.id} ${route}: ${shots} pictures`)
      }
      await ctx.close()
      continue
    }
    for (const [screen, route] of list) {
      try {
        await open(page, base, route)
        await shot(page, v.id, screen, 'top')
        await scrollShots(page, v.id, screen, 'page')
      } catch (e) { notes.push(`${v.id} ${route}: ${e.message.split('\n')[0]}`) }
    }
    // search with results and with none
    for (const [state, q] of [['results', 'the'], ['no results', 'zzzzqqq']]) {
      try {
        await open(page, base, '/search')
        await page.locator('input.tp-input').first().fill(q)
        await settle(page)
        await page.waitForTimeout(600)
        await shot(page, v.id, 'Search', `${state}, suggestions open`)
        await page.keyboard.press('Escape')
        await page.keyboard.press('Enter')
        await settle(page)
        await page.waitForTimeout(600)
        await shot(page, v.id, 'Search', state)
        await scrollShots(page, v.id, 'Search', state)
      } catch (e) { notes.push(`${v.id} search ${state}: ${e.message.split('\n')[0]}`) }
    }
    if (v.crawl) {
      for (const [screen, route] of list) {
        await crawl(page, v.id, base, screen, route)
        fs.writeFileSync(path.join(OUT, 'manifest.tsv'), manifest.join('\n') + '\n')
        fs.writeFileSync(path.join(OUT, 'notes.txt'), notes.join('\n') + '\n')
        console.log(`${v.id} ${route}: ${shots} pictures`)
      }
    }
    await ctx.close()
    fs.writeFileSync(path.join(OUT, 'manifest.tsv'), manifest.join('\n') + '\n')
    fs.writeFileSync(path.join(OUT, 'notes.txt'), notes.join('\n') + '\n')
    console.log(`done ${v.id}: ${shots} pictures`)
  }
  await browser.close()
  await server.stop()
  fs.rmSync(library, { recursive: true, force: true })
}

main().catch((e) => { console.error(e); process.exit(1) })
