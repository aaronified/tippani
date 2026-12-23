// A reader opens one of their works and its Details, and both say what is there.
//
// WHAT THE REVIEW FOUND (#158), each one below: Details counted no quotes for a work that held
// some; a film or show page's sort read "Select…"; a show and a game were "this film" in the
// search bar; a cast row whose character and performer share a name printed it twice; an empty
// book pointed at a + "in the bar above"; a book's page on a phone did not say how many quotes
// it held; a game opened from People showed a film's fields; and on a phone the capture button
// sat alone at the right, one pencil dropped below its card's head, and the tick was an oval.
//
// SETUP KNOWS: POST /books (`title`, `author`), POST /annotations (`book_id`, `quote`,
// `favorite`), POST /movies (`title`, `media_type`, `director`), POST /dialogues (`movie_id`,
// `quote`), POST /movies/{id}/cast (`character`, `actor`), the `id` each answers with, and
// PUT /auth/me/preferences (`sizeDisplay`, `sizeUi`, `sizeMono`, `sizeHand`), for the type size
// a phone or the Android app sets.
//
// THE SHAPES ARE MEASURED BY NAME. A button found the way a screen reader finds it, and where its
// edges are: a person sees an oval, a pencil a line lower, a button that does not reach the edge.
//
// THE MUTATIONS, each built and run and put back, with the line it turned red:
//   (1) the two count subqueries out of the single-work fetch: Details never says "1 favourited".
//   (2) the film sort starting at its old column: "Select…" is on the page.
//   (3) the medium not published to the bar: no field is named "Search this show".
//   (4) the tile's second line kept when it repeats the first: the name is printed twice.
//   (5) the old empty sentence in en.txt: "Press Capture a quote" never appears.
//   (6) the count not handed to the board head: "3 quotes" is not on the phone.
//   (7) the sheet's field list read from the route's kind and not the work's media type:
//       "Publisher" never appears from People.
//   (8) the full-width rule out of the stylesheet: the capture button is narrower than 300.
//   (9) `flex-wrap: nowrap` out of a half card's head: the two pencils are not level.
//  (10) the old 34px inline size back on the sheet's tick: it is narrower than it is tall.
//  (11) the long-title rules out: Details is below the window at the largest type.

import { afterAll, expect, it } from 'vitest'

import { DESKTOP, PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: DESKTOP })

async function setType(factor) {
  await app.setup('PUT', '/auth/me/preferences', {
    sizeDisplay: factor, sizeUi: factor, sizeMono: factor, sizeHand: factor,
  })
}
afterAll(() => setType(100))

const text = async () => (await app.onScreen()).replace(/\s+/g, ' ')

// Where a control with this name is drawn, waiting for it.
async function box(name) {
  const el = await app.page.waitForSelector(`::-p-aria(${name})`, { visible: true })
  const b = await el.boundingBox()
  await el.dispose()
  return b
}

async function makeBook(title, quotes, favourites = 0) {
  const book = await app.setup('POST', '/books', { title, author: 'Quilla Orrindale' })
  for (let i = 0; i < quotes; i++) {
    await app.setup('POST', '/annotations', { book_id: book.id, quote: `${title}, line ${i + 1}.`, favorite: i < favourites })
  }
  return book
}

it('Details counts what a book holds, and the page says it on a phone with a full-width capture button', async () => {
  const book = await makeBook('The Tidal Almanac', 3, 1)

  await app.page.setViewport(PHONE)
  await app.goto(`/books/${book.id}`)
  await app.see('Capture a quote')
  expect(await text(), 'the page on a phone does not say how many quotes the book holds').toMatch(/\b3 quotes\b/i)
  // The page's button, with its ＋: the phone's bottom bar holds one under the bare words.
  expect((await box('＋ Capture a quote')).width, 'the capture button sits alone at one side').toBeGreaterThan(300)

  // A phone has two keys named Details, the page's and the bottom bar's, and they open the same
  // sheet; `press` refuses a shared name, so this presses the page's by the same name.
  const keys = []
  for (const key of await app.page.$$('::-p-aria(Details)')) keys.push({ key, width: (await key.boundingBox())?.width || 0 })
  await keys.sort((a, z) => z.width - a.width)[0].key.click()
  // The figure and its word are two lines of one tile, so the words are read with the breaks
  // taken out.
  await expect.poll(text, { timeout: 15000, message: 'Details does not count the favourite' }).toMatch(/\b1 favourited\b/i)
  expect(await text(), 'Details says the book holds nothing').not.toMatch(/\b0 quotes\b/i)
  expect(await text()).not.toMatch(/0\s*×\s*0/)

  // The tick is as wide as it is tall, and the two cards of a pair keep their pencils level.
  const tick = await box('Save')
  expect(Math.round(tick.width), 'the tick is an oval').toBe(Math.round(tick.height))
  const translator = await box('Edit translator')
  const editor = await box('Edit editor')
  expect(Math.abs(translator.y - editor.y), 'one pencil is a line below its neighbour').toBeLessThan(2)

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a book with no quotes points at the button that captures one', async () => {
  const book = await makeBook('A Quiet Ledger', 0)

  await app.page.setViewport(PHONE)
  await app.goto(`/books/${book.id}`)
  await app.see('No quotes yet. Press Capture a quote.')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a show and a game are named as themselves, sort in an order they state, and print a shared name once', async () => {
  const show = await app.setup('POST', '/movies', { title: 'The Weather Serial', media_type: 'show' })
  await app.setup('POST', '/dialogues', { movie_id: show.id, quote: 'Rain by noon.' })
  await app.setup('POST', `/movies/${show.id}/cast`, { character: 'Nuala Ivenshaw', actor: 'Nuala Ivenshaw' })
  await app.setup('POST', `/movies/${show.id}/cast`, { character: 'The Harbourmaster', actor: 'Tamsin Grimsby' })

  await app.page.setViewport(DESKTOP)
  await app.goto(`/catalogue/${show.id}`)
  await app.see('Capture a quote')
  await app.see('Episode')
  await app.gone('Select…')
  expect(await app.valueOf('Search this show')).toBe('')

  await app.press('Details')
  await app.see('The Harbourmaster')
  await app.see('Tamsin Grimsby')
  expect(await text(), 'the shared name is printed twice').not.toMatch(/nuala ivenshaw nuala ivenshaw/i)
  expect(await text()).toMatch(/nuala ivenshaw/i)

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a game opened from People has a game\'s fields', async () => {
  const game = await app.setup('POST', '/movies', { title: 'Lantern Keeper', media_type: 'game', director: 'Wray Pellworth' })

  await app.page.setViewport(DESKTOP)
  await app.goto(`/catalogue/${game.id}`)
  await app.see('Capture a quote')
  expect(await app.valueOf('Search this game')).toBe('')

  await app.goto('/metadata/people')
  await app.press('Lantern Keeper')
  await app.see('Publisher')
  await app.see('Studio')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a long title leaves Details on the first screen at the largest type', async () => {
  const book = await makeBook('The Extraordinarily Long and Unreasonably Detailed Chronicle of a Household That Never Once Managed to Finish a Sentence, Volume the Third', 6, 0)

  await setType(175)
  await app.page.setViewport(DESKTOP)
  await app.goto(`/books/${book.id}`)
  await app.see('Capture a quote')
  expect(await app.inReach('Details', { whole: true }), 'the title pushed Details off the screen').toBe(true)

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
