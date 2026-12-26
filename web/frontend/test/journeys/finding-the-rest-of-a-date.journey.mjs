// A reader whose works hold only a year presses Find dates once on the Metadata console, reads what happened to each
// work, finds the date on the work itself, and finds the list again on a later visit.
//
// The server is offline, so the only thing that can answer is a file attached to a book: that is the filled case, the
// disagreeing one, and the reason a book linked to an online record is reported as not fetched.
//
// THE MUTATIONS, all run. Take the card off the console and the first case goes red waiting for Find dates. Press
// nothing and it goes red waiting for Filled. Have the job write no date and the work's page never says 22 Sep 2009.
// Take the look for an earlier run out of the card and the last case goes red: nothing offers the list again.
//
// Setup knows: POST /books {title, author, published_year, google_id} and PUT /sources (a book's file).

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const EPUB = 'sources/dated-2009-09-22.epub'
const LIST = 'What the last search found'
let dated

beforeAll(async () => {
  const book = (title, year, extra = {}) => app.setup('POST', '/books', { title, author: 'Somebody', published_year: year, ...extra })
  dated = await book('A Dated Copy', 2009)
  await app.setupSource('book', dated.id, EPUB)
  const other = await book('A Later Printing', 1990)
  await app.setupSource('book', other.id, EPUB)
  await book('Known To Google', 1938, { google_id: 'vol1' })
})

it('one press fills what it can and says what happened to the rest', async () => {
  await app.goto('/metadata/works')
  await app.press('Find dates')
  await app.see('22 Sep 2009, from the attached EPUB')
  await app.see('Yours is 1990; the attached EPUB says 22 Sep 2009. Nothing changed.')
  await app.see('Google Books: network calls are switched off')
  await app.see('Linked to nothing that has a date')
  for (const heading of ['Filled', 'Year disagrees', 'Could not fetch', 'No linked source']) await app.see(heading)
})

it('the date is on the work', async () => {
  await app.goto(`/books/${dated.id}`)
  await app.press('Details')
  await app.see('22 Sep 2009')
})

it('the list is there again on a later visit', async () => {
  await app.goto('/metadata/works')
  await app.see('1 date filled')
  await app.gone('Yours is 1990')
  await app.press(LIST)
  await app.see('Yours is 1990')
  expect(await app.sideways()).toBe(0)
})
