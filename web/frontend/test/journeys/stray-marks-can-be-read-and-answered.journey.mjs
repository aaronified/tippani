// A reader works through Stray marks on a desk: reads what was found, ticks some, folds a
// work away, opens a quote to fix it.
//
// SETUP KNOWS: a second reader (so the library holds these quotes and no others), POST /books
// {title, authors}, POST /annotations {book_id, quote}, POST /movies {title, media_type},
// POST /dialogues {movie_id, quote, characters, season, episode, timestamp}, POST /quotes {quote}
// with a double space, so that Stray marks lists each of them; and the addresses
// /checks/marks, /cleanup and /library.
//
// THE DECLARED EXCEPTIONS, each a thing a sighted reader sees that no word on the screen says:
//   - what is highlighted: the accessible role `mark`, its text, and that it has a width;
//   - the look of the tick: the computed colour of the button named Save, compared only with
//     itself before and after a change;
//   - that the quote box cuts nothing off: its hidden overflow, on the field named Quote;
//   - that the one work's card takes the row: the width of the list item holding the button
//     "Open <title>" against the list it sits in.
//
// THE MUTATIONS, one per journey: show the server's marked string instead of the highlight;
// take the count wording back to "3 quotes · 4 quotes read"; let the arrow's glyph be a block;
// keep Accept drawn at nought; leave folded works out of Select all; light Checks for the
// "checks" address alone; drop the lone card's full-width rule; take `grow` off the quote box;
// open the edit dialog with its tick already lit.

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const TITLE = 'A Book of Stray Marks'
const HYPHEN = 'Be a good neigh- bour to them.'
const LONG = `${'All that you touch you change, and all that you change changes you. '.repeat(6)}Be kind to the neigh- bour.`
let workBook

beforeAll(async () => {
  const them = await app.secondReader({ username: 'marks-reader', password: 'marks-reader-pw' })
  const book = await them.setup('POST', '/books', { title: TITLE, authors: ['A. Writer'] })
  for (const quote of [
    LONG,
    HYPHEN,
    'See /very/long/ in the old edition.',
    'Call  me Ishmael.',
    'A soft\u00adhyphen hides here.',
    'Nothing is wrong with this one.',
  ]) {
    await them.setup('POST', '/annotations', { book_id: book.id, quote })
  }
  workBook = await them.setup('POST', '/books', { title: 'A Book With One Line', authors: ['A. Writer'] })
  await them.setup('POST', '/annotations', { book_id: workBook.id, quote: 'One clean line.' })
  const show = await them.setup('POST', '/movies', { title: 'A Long Show', media_type: 'show' })
  await them.setup('POST', '/dialogues', {
    movie_id: show.id, quote: 'A line  from the film.', characters: ['Somebody'], season: 2, episode: 3, timestamp: '0:10:00',
  })
  await them.setup('POST', '/quotes', { quote: 'A line  on its own.' })
})

const marks = async () => {
  await app.goto('/checks/marks')
  await app.see('select all')
}

it('says what was found, highlighted in the words, and how much of the library it is', async () => {
  await marks()
  await app.see('7 to check of 9 quotes')
  await app.see(HYPHEN)
  await app.gone('»')
  await app.gone('«')
  const found = await app.page.$$('::-p-aria([role="mark"])')
  const seen = await Promise.all(found.map((m) => m.evaluate((e) => ({ text: e.textContent, width: e.getBoundingClientRect().width }))))
  expect(seen.map((m) => m.text), 'the double space is one of the things highlighted').toContain('  ')
  // The soft hyphen has no width of its own, and still has to be somewhere to look at.
  expect(seen.find((m) => m.text === '\u00ad')?.width).toBeGreaterThan(1)
})

it('draws the arrow on the line it points to', async () => {
  await marks()
  expect(await app.offTheLine('good neighbour to them')).toEqual([])
})

it('says why a ticked find cannot be accepted, instead of offering to accept nothing', async () => {
  await marks()
  await app.press('Pick this Pronunciation glosses find')
  await app.see('1 selected')
  await app.see('1 cannot be corrected automatically')
  await app.gone('Accept 0')
  await app.press('select all 7')
  await app.see('Accept 6')
  await app.see('1 cannot be corrected automatically')
})

it('counts the same "select all" with a work folded shut', async () => {
  await marks()
  await app.see('select all 7')
  await app.press(`Hide the quotes of ${TITLE}`)
  await app.gone(HYPHEN)
  await app.see('select all 7')
})

it('gives a lone work the whole row', async () => {
  await marks()
  // Narrowed to one work's finds, so there is one card on the page.
  await app.type('Search stray marks', 'be kind to')
  await app.gone('from the film')
  const share = await app.page.$eval(`::-p-aria([name="Open ${TITLE}"][role="button"])`, (b) => {
    const card = b.closest('li')
    return card.getBoundingClientRect().width / card.parentElement.getBoundingClientRect().width
  })
  expect(share).toBeGreaterThan(0.95)
})

it('keeps Checks lit on the page own address', async () => {
  await app.goto('/cleanup')
  await app.see('select all')
  expect(await app.chosen('Checks 7')).toBe(true)
})

const tick = () => app.page.$eval('::-p-aria([name="Save"][role="button"])', (b) => getComputedStyle(b).backgroundColor)

// Opens nothing: given an edit form that is open, changes the words and puts them back.
async function theTickWaitsForAChange() {
  const words = await app.valueOf('Quote')
  const plain = await tick()
  await app.type('Quote', `${words} More.`)
  expect(await tick(), 'a changed quote lights the tick').not.toBe(plain)
  await app.type('Quote', words)
  expect(await tick(), 'the words as stored are not a change').toBe(plain)
}

it('opens a quote from Checks with a tick that waits for a change, in a box that shows all of it', async () => {
  await marks()
  // Narrowed to the long quote, so there is one Edit to press.
  await app.type('Search stray marks', 'be kind to')
  await app.gone(HYPHEN)
  await app.press('Edit')
  await app.see('Edit quote')
  await app.valueOf('Quote') // waits for the form to arrive
  // Chrome's own name for the box is in the capitals the label is drawn in.
  const box = await app.page.waitForSelector('::-p-aria([name="QUOTE"][role="textbox"])')
  const hidden = await box.evaluate((e) => e.scrollHeight - e.clientHeight)
  expect(hidden, 'no line of the quote is sliced off').toBeLessThanOrEqual(1)
  await theTickWaitsForAChange()
})

it('lights the same tick the same way from the work page', async () => {
  await app.goto('/library')
  await app.press('A Book With One Line')
  await app.press('More actions')
  await app.press('Edit')
  await app.see('Edit quote')
  await theTickWaitsForAChange()
})

// A film's line and a quote of its own are edited in two other forms, which have more that could
// fill itself in on opening (a cast, a season, a shelf).
for (const [what, narrow] of [['a film line', 'from the film'], ['a quote of its own', 'on its own']]) {
  it(`opens ${what} with its tick waiting for a change`, async () => {
    await marks()
    await app.type('Search stray marks', narrow)
    await app.gone(HYPHEN)
    await app.press('Edit')
    await app.see('Edit quote')
    await theTickWaitsForAChange()
  })
}
