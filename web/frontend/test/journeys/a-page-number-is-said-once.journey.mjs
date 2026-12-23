// A reader looks at their highlights and shares them. "p." goes on a bare page number and nowhere else: the
// importers already store "p.157" and "loc.2041", and those stand as they are.
//
// WHAT THIS GUARDS (issue 185, W-207). The shared text read "p.p.157" and the card "P. p.157".
//
// SETUP KNOWS: `POST /books` with `title` and `author`, and `POST /annotations` with `book_id`, `quote` and
// `location`.
//
// THE MUTATIONS, built, run and put back: the page word put on every location in the share again, and on every
// location on the card again. Each red.

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const shelf = {}

beforeAll(async () => {
  for (const [title, location] of [['Marlow Ledger', 'p.157'], ['Sedge Accounts', 'loc.2041'], ['Tallow Almanac', '12']]) {
    const book = await app.setup('POST', '/books', { title, author: 'Ysolde Penhallow' })
    await app.setup('POST', '/annotations', { book_id: book.id, quote: 'Quiet is the presence of attention.', location })
    shelf[location] = { id: book.id, title }
  }
})

// The quote as plain text, with where it is in the book switched on. The credit and
// the location are read together, because the card behind prints the location too.
async function share(location) {
  await app.goto(`/books/${shelf[location].id}`)
  await app.press('Share')
  await app.press('Plain')
  await app.press('Location')
}

const credit = (location) => `Penhallow, ${shelf[location].title}\n\n`

it('a location that says what it is is printed as typed', async () => {
  for (const location of ['p.157', 'loc.2041']) {
    await app.goto(`/books/${shelf[location].id}`)
    await app.see(location)
    await app.gone(`P. ${location}`)
    await share(location)
    await app.see(`${credit(location)}${location}`)
    await app.gone(`p.${location}`)
  }
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a bare page number is given its page word', async () => {
  await app.goto(`/books/${shelf['12'].id}`)
  await app.see('P. 12')
  await share('12')
  await app.see(`${credit('12')}p.12`)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
