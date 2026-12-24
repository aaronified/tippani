// Three things a reader reads on the Metadata lists: why the People list is empty, that a work is complete, and
// what the button beside a figure will do.
//
// WHAT THIS GUARDS (issue 182). A search or a pill that matched nobody said "no people in the library yet" over a
// library full of people. A whole work said "complete ✓" with a typed tick. And the prune was a bin and a bare
// number beside buttons that said what they did.
//
// SETUP KNOWS POST /books with `title`, `author`, `series`, `published_year`, `genres`, `isbn` and `description`; a
// cover upload for it (`fixture/pictures`, a full-size one); and POST /people/ensure with `kind` and `name`. The
// second reader is there because theirs is a library with nobody in it.
//
// WHAT IT KNOWS OF THE PAGE, the one exception: the tick case counts the drawings inside the element holding the
// word "complete" that is not a button. A drawing has no words, and no verb says one is there: `offTheLine` answers
// "none off the line" for no glyph at all.
//
// THE MUTATIONS, each built and run, each reddening the journey named: the People list's message picked by role alone
// again, or picked by role alone whenever the search box is empty (both the search and pill journey); "nobody matches" said whatever the library holds (the empty-role and empty-
// library journeys); the tick glyph taken out of the complete mark (the complete journey); and the prune's label back
// to the bare number (the prune journey).

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const NOMATCH = 'Nobody matches these filters.'
const WHOLE = 'Quillon Entire'

beforeAll(async () => {
  const book = await app.setup('POST', '/books', {
    title: WHOLE, author: 'Ysmay Tollervey', series: 'Quillon Papers', published_year: 1931, genres: ['History'],
    isbn: '9780000000019', description: 'A ledger of a harbour town, kept by its harbourmaster.',
  })
  await app.setupCover('books', book.id, 'pictures/cover-full-size.png')
  // Two records nothing points at.
  await app.setup('POST', '/people/ensure', { kind: 'author', name: 'Percival Unread' })
  await app.setup('POST', '/people/ensure', { kind: 'author', name: 'Sabine Adrift' })
})

async function people() {
  await app.goto('/metadata/people')
  await app.see('Rhoda Thurlow')
}

it('a search or a pill that matches nobody says so, not that the library has nobody', async () => {
  await people()
  await app.type('Search people in this library', 'zzzz')
  await app.see(NOMATCH)
  await app.gone('no people in the library yet')

  // A pill alone, over a role: every actor in this library is in a work.
  await people()
  await app.choose('Roles', 'Actors')
  await app.press('in no work 0')
  await app.see(NOMATCH)
  await app.gone('no actors on any quote yet')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a role nobody in the library has still says which role', async () => {
  await people()
  await app.choose('Roles', 'Publishers')
  await app.see('nothing in the library names a publisher yet')
  await app.gone(NOMATCH)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a work with nothing missing says complete behind a drawn tick', async () => {
  await app.goto('/metadata/works')
  await app.see('shown')
  const all = (await app.onScreen()).match(/\nall\n(\d+)/i)
  expect(all, 'the "all" pill and its count should be on screen').toBeTruthy()
  await app.press(`all ${all[1]}`)
  await app.see(WHOLE)
  await app.gone('✓')
  const drawings = await app.page.evaluate(() => [...document.querySelectorAll('body *')]
    .filter((el) => !el.closest('button') && el.innerText?.trim().toLowerCase() === 'complete' && !el.querySelector('span'))
    .map((el) => el.querySelectorAll('svg').length))
  expect(drawings, 'one work is complete, and its word has one drawing with it').toEqual([1])
  expect(await app.offTheLine('complete')).toEqual([])
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the prune says what it does, on People and on Characters', async () => {
  await people()
  await app.see('Prune 2')
  await app.goto('/metadata/characters')
  await app.see('shown')
  await app.see('Prune 2')
  await app.press('Prune 2')
  await app.see('Nothing in your library refers to these.')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

// Last, because it signs the second reader in and leaves them there.
it('a reader with an empty library is still told there is nobody yet', async () => {
  await app.secondReader({ username: 'nobody-yet', password: 'nobody-yet-pw' })
  await app.goto('/metadata/people')
  await app.see('no people in the library yet')
  await app.gone(NOMATCH)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
