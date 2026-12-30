// Two or more people carry one name, so the app asks the reader which is meant instead of
// taking the one who wrote the most. The reader answers from Checks, puts a wrong answer
// right from the person's record, says "None of these", pastes a link, and is asked again by
// every button that looks a person up.
//
// THE SUPPLIERS ARE STOOD IN FOR, because which people share a name on the real Open Library
// is not this journey's to decide. The server is run online with its outward calls sent
// through a proxy this file starts, which answers for Open Library, Wikidata and Wikipedia
// over TLS with a certificate authority made here (the server is pointed at it with
// SSL_CERT_FILE, which Go reads on Linux only, so the file skips elsewhere). No option has a
// picture: a picture is downloaded past the proxy, and a journey may not reach the internet.
//
// SETUP KNOWS POST /books (`title`, `author`) and POST /annotations (`book_id`, `quote`), with
// the `id` the first answers with. A record is opened at /books/{id} by the author's name.
// And POST /movies (`title`, `media_type`, `director`, which on a game is its studio), with
// its `id`: the studio's record is opened at /movies/{id} by the studio's name.
//
// THE MUTATIONS, built and run and put back:
//   - the chooser's answer not sent (personChoice.jsx `answer` returning before its POST):
//     "Saved." never appears and both cases fail there;
//   - the signature slot ignoring the question (signature.jsx's `r.data?.choice` line removed):
//     the second case fails at "Which Steve McQueen?" after Fetch from Wikidata;
//   - the console row's Fetch not offering it (MetadataPage.jsx's `chooser.offer` removed):
//     the second case fails at "Which Steve McQueen?" after the row's Fetch;
//   - "Not this person?" asking but opening nothing (identity.jsx's `chooser.open` removed):
//     the first case fails at the second "Which Bhagat Singh?";
//   - "Choose in Checks" leading nowhere (personChoice.jsx's `goToChoices` emptied): the second
//     case fails at "2 possible";
//   - the nav not counting the people waiting (App.jsx's choiceCount held at 0): the first case
//     fails at "Checks 1 quote 1 person";
//   - a question asked afresh left on Checks (person_choice.go's `state = choiceAside` removed):
//     the first case fails at "Nothing waiting." after the cross;
//   - nothing said about what picking replaces (personChoice.jsx's `detail.replaces` line removed):
//     the first case fails at "Choosing replaces";
//   - "None of these" saying it left a filled record blank (`filled` not passed to the toast):
//     the first case fails at "Kept, never asked about again";
//   - a failed lookup taking the record away (identity.jsx's `err && !data` put back to `err`):
//     the first case fails at "Indian revolutionary" after "lookup failed";
//   - the finished fetch telling nobody (MetadataPage.jsx's `peopleChanged()` removed): the
//     second case fails at "Checks 1 quote 1 person";
//   - a studio's record asking about a person (identity.jsx's `org` taken out of the button's
//     words): the third case fails at "Not this company?".

import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import http from 'node:http'
import https from 'node:https'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

import { afterAll, beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

// ---- who the suppliers hold ------------------------------------------------------------

const computing = Array.from({ length: 19 }, (_, i) => `Computer Fundamentals ${i}`)

const AUTHORS = [
  { key: 'OL820117A', name: 'Bhagat Singh', works: ['Introduction to computer science', 'Jail Diary', ...computing] },
  { key: 'OL4769985A', name: 'Bhagat Singh', born: '1907', died: '1931', qid: 'Q377808', works: ['Keno Ami Nastik', 'Bhagat Singh Jail Note Book'] },
  { key: 'OL6600191A', name: 'Bhagat Singh', born: '1965', works: ['Celebrating nature'] },
  { key: 'OL111A', name: 'Steve McQueen', born: '1930', died: '1980', works: ['The Last Ride'] },
  { key: 'OL222A', name: 'Steve McQueen', born: '1969', works: ['Hunger screenplay'] },
]

const ITEMS = [
  { id: 'Q377808', label: 'Bhagat Singh', about: 'Indian revolutionary', born: '1907', died: '1931', article: 'Bhagat Singh', openLibrary: 'OL4769985A' },
]

const fold = (s) => String(s || '').toLowerCase().replace(/[^a-z0-9]+/g, '')

function entity(it) {
  const claim = (value) => [{ mainsnak: { datavalue: { value } }, rank: 'normal' }]
  const year = (y) => claim({ time: `+${y}-01-01T00:00:00Z`, precision: 9 })
  return {
    labels: { en: { value: it.label } },
    descriptions: { en: { value: it.about } },
    aliases: {},
    claims: { P31: claim({ id: 'Q5' }), P569: year(it.born), P570: year(it.died), P648: claim(it.openLibrary) },
    sitelinks: { enwiki: { title: it.article } },
  }
}

// What each supplier answers, by the host a request names. null is a 404.
const SUPPLIERS = {
  'openlibrary.org': (url) => {
    if (url.pathname === '/search/authors.json') {
      const q = fold(url.searchParams.get('q'))
      return {
        docs: AUTHORS.filter((a) => fold(a.name).startsWith(q)).map((a) => ({
          key: a.key, name: a.name, birth_date: a.born, death_date: a.died, work_count: a.works.length,
        })),
      }
    }
    const [, key, what] = url.pathname.match(/^\/authors\/([^/.]+)(\.json|\/works\.json)$/) || []
    const a = AUTHORS.find((x) => x.key === key)
    if (!a) return null
    if (what === '.json') return { name: a.name, birth_date: a.born, death_date: a.died, remote_ids: { wikidata: a.qid || '' } }
    return { entries: a.works.map((title) => ({ title })) }
  },
  'www.wikidata.org': (url) => {
    const action = url.searchParams.get('action')
    if (action === 'wbsearchentities') {
      const q = fold(url.searchParams.get('search'))
      return { search: ITEMS.filter((i) => fold(i.label).startsWith(q)).map((i) => ({ id: i.id })) }
    }
    if (action === 'wbgetentities') {
      const ids = url.searchParams.get('ids').split('|')
      return { entities: Object.fromEntries(ITEMS.filter((i) => ids.includes(i.id)).map((i) => [i.id, entity(i)])) }
    }
    if (action === 'wbgetclaims') {
      const item = ITEMS.find((i) => i.id === url.searchParams.get('entity'))
      const property = url.searchParams.get('property')
      const value = item && entity(item).claims[property]
      return { claims: value ? { [property]: value } : {} }
    }
    return null
  },
  'en.wikipedia.org': (url) => {
    const titles = (url.searchParams.get('titles') || '').split('|')
    return {
      query: {
        pages: ITEMS.filter((i) => titles.includes(i.article)).map((i) => ({
          title: i.article, extract: `${i.label} was an ${i.about}.`, pageprops: { wikibase_item: i.id },
        })),
      },
    }
  },
}

// ---- the proxy that answers for them ---------------------------------------------------

const linux = process.platform === 'linux'
let dir
let proxy
let env = {}
let down = false // every supplier answers 500 while this is set

if (linux) {
  dir = mkdtempSync(join(tmpdir(), 'tippani-journey-suppliers-'))
  const file = (name) => join(dir, name)
  const openssl = (...args) => execFileSync('openssl', args, { stdio: 'pipe' })
  openssl('req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '2', '-subj', '/CN=journey suppliers',
    '-keyout', file('ca.key'), '-out', file('ca.pem'))
  openssl('req', '-newkey', 'rsa:2048', '-nodes', '-subj', '/CN=openlibrary.org',
    '-keyout', file('leaf.key'), '-out', file('leaf.csr'))
  writeFileSync(file('san.ext'), `subjectAltName=${Object.keys(SUPPLIERS).map((h) => `DNS:${h}`).join(',')}\n`)
  openssl('x509', '-req', '-in', file('leaf.csr'), '-CA', file('ca.pem'), '-CAkey', file('ca.key'), '-CAcreateserial',
    '-days', '2', '-extfile', file('san.ext'), '-out', file('leaf.pem'))

  const suppliers = https.createServer({ key: readFileSync(file('leaf.key')), cert: readFileSync(file('leaf.pem')) }, (req, res) => {
    const url = new URL(req.url, `https://${req.headers.host}`)
    const body = down ? null : SUPPLIERS[url.hostname]?.(url) ?? null
    res.writeHead(down ? 500 : body ? 200 : 404, { 'content-type': 'application/json' })
    res.end(JSON.stringify(body ?? {}))
  })
  proxy = http.createServer((req, res) => { res.writeHead(502); res.end() })
  proxy.on('connect', (req, socket) => {
    socket.on('error', () => {})
    socket.write('HTTP/1.1 200 Connection Established\r\n\r\n')
    suppliers.emit('connection', socket)
  })
  await new Promise((r) => proxy.listen(0, '127.0.0.1', r))
  const address = `http://127.0.0.1:${proxy.address().port}`
  env = {
    TIPPANI_OFFLINE: '0',
    HTTPS_PROXY: address, https_proxy: address, HTTP_PROXY: address, http_proxy: address,
    NO_PROXY: '127.0.0.1,localhost', no_proxy: '127.0.0.1,localhost',
    SSL_CERT_FILE: file('ca.pem'),
  }
}

afterAll(() => {
  proxy?.close()
  if (dir) rmSync(dir, { recursive: true, force: true })
})

const app = openApp({ env })

let books = {}
beforeAll(async () => {
  if (!linux) return
  for (const [key, title, author] of [['bs', 'Why I Am an Atheist', 'Bhagat Singh'], ['mq', 'Night Ride', 'Steve McQueen']]) {
    books[key] = await app.setup('POST', '/books', { title, author })
  }
  await app.setup('POST', '/annotations', { book_id: books.bs.id, quote: 'Any man who stands for progress has to criticise.' })
  // A record that holds only a name and titles counts where it holds a book of the reader's, as
  // the mixed one does with this.
  await app.setup('POST', '/books', { title: 'Jail Diary', author: 'Bhagat Singh' })
})

// ---- the journeys ------------------------------------------------------------------------

it.skipIf(!linux)('a shared name waits on Checks until the reader picks who is meant, and a wrong pick can be put right', async () => {
  await app.goto(`/books/${books.bs.id}`)
  await app.press('Bhagat Singh')
  await app.see('More than one person has this name')

  await app.goto('/checks/people')
  await app.see('Why I Am an Atheist')
  await app.see('3 possible')
  // The Checks row counts the person waiting, beside the fixture's one stray mark.
  await app.press('Checks 1 quote 1 person')
  await app.goto('/checks/people')
  await app.press('Bhagat Singh')

  // The reader's own work and line, then each candidate by what tells them apart.
  await app.see('Which Bhagat Singh?')
  await app.see('In your library · Author')
  await app.see('Any man who stands for progress')
  await app.see('born 1965')
  await app.see('Keno Ami Nastik')

  // THE CROSS LEAVES IT WAITING.
  await app.press('Close')
  await app.see('3 possible')

  await app.press('Bhagat Singh')
  await app.press('Bhagat Singh, 1907 – 1931')
  await app.press('Use this person')
  await app.see('Saved.')
  await app.see('Nothing waiting.')

  await app.goto(`/books/${books.bs.id}`)
  await app.press('Bhagat Singh')
  await app.see('Indian revolutionary')
  await app.see('1907')
  await app.gone('More than one person has this name')

  // ASKED AFRESH AND CROSSED OUT LEAVES NOTHING: nothing on Checks, and the record as it was.
  await app.press('Not this person?')
  await app.see('Choosing replaces the biography and years on this page.')
  await app.press('Back to Bhagat Singh')
  await app.goto('/checks/people')
  await app.see('Nothing waiting.')
  await app.goto(`/books/${books.bs.id}`)
  await app.press('Bhagat Singh')
  await app.see('Indian revolutionary')

  // A SUPPLIER THAT CANNOT ANSWER is a line on the record, and the record stays.
  down = true
  try {
    await app.press('Not this person?')
    await app.see('lookup failed')
    await app.see('Indian revolutionary')
  } finally {
    down = false
  }

  // THE WRONG ONE, PUT RIGHT: asked again, and the record takes the other's years.
  await app.press('Not this person?')
  await app.see('Which Bhagat Singh?')
  await app.press('Bhagat Singh, born 1965')
  await app.press('Use this person')
  await app.see('Saved.')
  await app.see('1965')
  await app.gone('1907')

  // NONE OF THESE over a record that holds something keeps it, and says so.
  await app.press('Not this person?')
  await app.press('None of these')
  await app.press('Use this person')
  await app.see('Kept, never asked about again')
  await app.see('1965')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
}, 120000)

it.skipIf(!linux)('every button that looks a shared name up asks, and None of these or a link answers it', async () => {
  // FETCH MISSING says how many are left to choose, and leads to them.
  await app.goto('/metadata/people')
  await app.press('Fetch missing')
  await app.see('needs you to choose')
  // THE CHECKS ROW COUNTS IT THERE AND THEN, with nothing reloaded.
  expect(await app.inReach('Checks 1 quote 1 person')).toBe(true)
  await app.press('Choose in Checks')
  await app.see('2 possible')

  // THE ROW'S FETCH ON THE CONSOLE opens the chooser over the console.
  await app.goto('/metadata/people')
  await app.press('Fetch a photo and links for Steve McQueen')
  await app.see('Which Steve McQueen?')
  await app.press('Close')

  // THE SIGNATURE'S FETCH asks too, from the record.
  await app.goto(`/books/${books.mq.id}`)
  await app.press('Steve McQueen')
  await app.press('Fetch from Wikidata')
  await app.see('Which Steve McQueen?')
  await app.press('None of these')
  await app.press('Use this person')
  await app.see('Left blank, never asked again')
  await app.see('You answered None of these')

  await app.goto('/checks/people')
  await app.see('Nothing waiting.')

  // REOPENED FROM THE RECORD, and answered with a link this time.
  await app.goto(`/books/${books.mq.id}`)
  await app.press('Steve McQueen')
  await app.press('Show the choices')
  await app.see('born 1969')
  await app.type('Or paste their link', 'https://openlibrary.org/authors/OL222A')
  await app.press('Use this person')
  await app.see('Saved your link')
  await app.see('1969')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
}, 120000)

it.skipIf(!linux)('a studio’s record asks about a company', async () => {
  const game = await app.setup('POST', '/movies', { title: 'Night Shift', media_type: 'game', director: 'Monolith' })
  await app.goto(`/movies/${game.id}`)
  await app.press('Monolith')
  await app.see('Not this company?')
  await app.gone('Not this person?')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
}, 120000)
