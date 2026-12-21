// A reader narrows the works console to what a work is missing, and then to the
// works that are complete — and a work missing any ONE thing is not among them.
//
// WHAT THIS GUARDS. The console's design is "see the library through what is
// MISSING from it; pick an issue and the list becomes only the works that have it"
// (`metadata.dc.html:850`). "Complete" is the far end of that question and it is the
// one that cannot be a hand-written test: it is "every other filter would reject
// this", or it goes stale the day a gap is added and starts calling a work finished
// that is not.
//
// WHY IT WAS REWRITTEN (#54). The first version of this file asserted that
// "complete" counted 0, because every work in the golden library is low-res and has
// no synopsis and no source. So a predicate that forgot any ONE gap still called
// nothing complete, and the mutation the file named stayed green. The library
// cannot answer that question, so this file arranges the works that can: one book
// and one film with nothing missing, and beside each, one work per gap missing that
// gap and nothing else. "Complete" must then list the two whole works and none of
// the others — so whichever gap a predicate forgets, the one work missing exactly
// that gap is listed as finished, by name.
//
// THE MUTATIONS, run:
//
//   (1) Delete the press of "no people" — red: the list stays at its full length,
//       which the assertion that narrowing narrows catches.
//   (2) Make a book's `ok` forget `no_series`, or a film's forget `no_director` —
//       red on the Complete step, "expected 3 to be 2"; make both forget
//       `no_synopsis` — "expected 4 to be 2".
//   (3) Delete the press of "complete" — red: the list is still the "no people"
//       one, and the whole book is not on it.
//
// A PILL IS ITS WORDS AND ITS COUNT, so every press below is also held to the
// number the pill promised before it was pressed (`pressPill`).
//
// WHAT IT KNOWS BEYOND THE SCREEN is its setup, which uses the API (CLAUDE.md's
// rule: arranging the world is not what is asserted): `POST /books` with `title`,
// `author`, `series`, `published_year`, `genres`, `isbn` and `description`;
// `POST /movies` with `title`, `media_type`, `director`, `release_year`, `genres` and
// `description`, then `PUT /movies/{id}` with the same and `tmdb_id`; `POST /movies/{id}/cast` with `actor` and `character`; and a cover
// upload for each, a 600×900 picture (`fixture/pictures`) for a full-size cover and
// one of the golden library's 300×450 ones for a low-res cover. The journey itself
// knows the words on the screen and nothing else.

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const FULL = 'pictures/cover-full-size.png'
const SMALL = 'assets/book-1.png'

// Every title is a word nothing in the golden library uses, and none is a part of
// another, so `see` and `gone` each answer about one work.
const WHOLE_BOOK = 'Quillon Entire'
const WHOLE_FILM = 'Marrowgate Entire'

const BOOK = {
  author: 'Ysmay Tollervey', series: 'Quillon Papers', published_year: 1931,
  genres: ['History'], description: 'A ledger of a harbour town, kept by its harbourmaster.',
}
// One book per gap, each missing that gap and nothing else.
const BOOKS_SHORT_ONE = {
  'Quillon Coverless': { cover: null },
  'Quillon Smallcover': { cover: SMALL },
  'Quillon Unsigned': { author: '' },
  'Quillon Standalone': { series: '' },
  'Quillon Undated': { published_year: 0 },
  'Quillon Ungenred': { genres: [] },
  'Quillon Unsourced': { isbn: '' },
  'Quillon Unsummarised': { description: '' },
}

const FILM = {
  director: 'Odile Farrancourt', release_year: 1959, genres: ['Drama'],
  description: 'A ferry crossing in winter, told by the people waiting for it.',
  cast: [{ actor: 'Peregrine Aske', character: 'The Ferryman' }],
}
const FILMS_SHORT_ONE = {
  'Marrowgate Posterless': { cover: null },
  'Marrowgate Smallposter': { cover: SMALL },
  'Marrowgate Uncast': { cast: [] },
  'Marrowgate Undirected': { director: '' },
  'Marrowgate Undated': { release_year: 0 },
  'Marrowgate Ungenred': { genres: [] },
  'Marrowgate Unsourced': { tmdb_id: null },
  'Marrowgate Unsummarised': { description: '' },
}

// AN ISBN EACH: the library refuses a second book with the same one, and one
// whose check digit does not check out.
const isbn = (i) => {
  const twelve = `97800000001${i % 10}`
  const sum = [...twelve].reduce((n, d, k) => n + Number(d) * (k % 2 ? 3 : 1), 0)
  return twelve + ((10 - (sum % 10)) % 10)
}

beforeAll(async () => {
  for (const [i, [title, change]] of [[WHOLE_BOOK, {}], ...Object.entries(BOOKS_SHORT_ONE)].entries()) {
    const { cover = FULL, ...fields } = { ...BOOK, isbn: isbn(i), ...change }
    const body = Object.fromEntries(Object.entries({ title, ...fields }).filter(([, v]) => v !== ''))
    const made = await app.setup('POST', '/books', body)
    if (cover) await app.setupCover('books', made.id, cover)
  }
  for (const [i, [title, change]] of [[WHOLE_FILM, {}], ...Object.entries(FILMS_SHORT_ONE)].entries()) {
    const { cover = FULL, cast, tmdb_id: tmdb, ...fields } = { ...FILM, tmdb_id: 990001 + i, ...change }
    const body = Object.fromEntries(Object.entries({ title, media_type: 'movie', ...fields }).filter(([, v]) => v !== ''))
    const made = await app.setup('POST', '/movies', body)
    // THE TMDB ID AFTERWARDS, ON AN EDIT: given to a create it is a request to
    // fetch the title from TMDB, which this offline server refuses.
    if (tmdb) await app.setup('PUT', `/movies/${made.id}`, { ...body, tmdb_id: tmdb })
    if (cover) await app.setupCover('movies', made.id, cover)
    for (const c of cast) await app.setup('POST', `/movies/${made.id}/cast`, c)
  }
})

// The console prints how many rows are shown, as "41 works shown".
async function shownCount() {
  const m = (await app.onScreen()).match(/(\d+)\s+works?\s+shown/i)
  expect(m, 'the console should say how many works it is showing').toBeTruthy()
  return Number(m[1])
}

// A PILL IS ITS WORDS AND ITS NUMBER, so pressing one means reading the number
// first — which is what a reader does too. `\n<label>\n<digits>` because the
// pill's words are also a chip on every row it selected, and the pill row comes
// first. It waits for "shown": the pills arrive with the library's fetch, after
// the tab is drawn.
async function pressPill(label) {
  await app.see('shown')
  const m = (await app.onScreen()).match(new RegExp(`\\n${label}\\n(\\d+)`, 'i'))
  expect(m, `the "${label}" filter should be on screen with its count`).toBeTruthy()
  const promised = Number(m[1])
  await app.press(`${label} ${promised}`)
  expect(await shownCount(), `the "${label}" filter left a different number of rows than it promised`)
    .toBe(promised)
  return promised
}

it('a reader narrows the works to what is missing, and "complete" is only the works missing nothing', async () => {
  await app.goto('/')
  await app.press('Metadata')
  await app.press('Works')

  const everything = await pressPill('all')
  // THE "ALL" LIST HOLDS THE WORKS MISSING ONE THING, so their absence under
  // "complete" below is the filter's doing and not the list's.
  for (const title of [...Object.keys(BOOKS_SHORT_ONE), ...Object.keys(FILMS_SHORT_ONE)]) await app.see(title)

  // ONE ISSUE, AND ONLY THE WORKS THAT HAVE IT.
  const nobody = await pressPill('no people')
  expect(nobody, 'narrowing to one issue cannot leave the list its full length').toBeLessThan(everything)
  await app.see('Quillon Unsigned')
  await app.see('Marrowgate Uncast')
  await app.gone(WHOLE_BOOK)

  // THE OTHER END OF THE SAME QUESTION. A work missing any one thing is not
  // complete, so the two whole works are the only ones listed — this library
  // has nothing else whole in it — and each work short by one is named as absent,
  // because the work a forgotten gap lets through is the one missing only that.
  expect(await pressPill('complete'), 'only the two works missing nothing are complete').toBe(2)
  await app.see(WHOLE_BOOK)
  await app.see(WHOLE_FILM)
  for (const title of [...Object.keys(BOOKS_SHORT_ONE), ...Object.keys(FILMS_SHORT_ONE)]) {
    await app.gone(title)
  }

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
