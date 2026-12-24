// A reader on a phone asks for something and sees the answer: the year pressed on
// a film's page arrives as results, not under a list of search words; the box
// offers its fields when it is tapped, in plain words; a search that finds
// nothing says what its buttons do; and the filters offer only what would find
// something, one entry per language.
//
// FOUR DECLARED EXCEPTIONS to "a test uses the app". A button whose words are
// hidden from the eye keeps them in its name and in the page's text, so whether
// the words are DRAWN is asked of the button's shape: a lone cross is square. A headless browser draws no
// keyboard, so "the keyboard did not come up over the answer" is asked of
// document.activeElement. And a tap on a box that already has the cursor is not a
// verb this harness has, so the box is clicked by its accessible name. And no
// verb says how large some words are set, so a title is measured as painted,
// here and again with the same page widened to a desk's.
//
// SETUP: POST /movies (title, release_year), POST /books (title, author),
// POST /annotations (book_id, quote, language, tags), PUT /auth/me/preferences
// (the four size dials).
//
// THE MUTATIONS, each run and put back:
//   - the People console's box taken off the phone: red, there is nothing to type
//     in;
//   - the menu opened on focus again: red, "tag:love" is on the empty screen;
//   - the box focused on every arrival again: red, the year press leaves the
//     cursor in the box;
//   - `keepLabel` off the no-results buttons, or off the panel's Clear all: red,
//     the button is drawn as a square;
//   - the field menu listing every field: red, "speaker:" is shown unasked;
//   - the zero counts listed again: red, "idlemark" is offered;
//   - the languages left one per spelling: red, no "Bengali 2";
//   - a language chip counted against itself (search_facet_counts.go): red, no
//     "Arabic 1" beside a Bengali chip;
//   - the title's size set inline, which beats the phone's rule: red, a phone
//     sets it no larger than a desk does.

import { expect, it } from 'vitest'

import { DESKTOP, openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const nothingThrew = () => expect(app.pageErrors(), 'the page threw on the way').toEqual([])
const typingIn = () => app.page.evaluate(() => document.activeElement?.tagName)
const tapTheBox = () => app.page.click('aria/Search[role="textbox"]')
// How many times as wide as it is tall the button of this name is drawn.
const shape = async (name) => {
  const button = await app.page.waitForSelector(`aria/${name}[role="button"]`)
  return button.evaluate((b) => b.getBoundingClientRect().width / b.getBoundingClientRect().height)
}
// How tall the first line holding these words is painted.
const tall = (words) => app.page.evaluate((want) => {
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  while (walk.nextNode()) {
    if (!walk.currentNode.textContent.includes(want)) continue
    const range = document.createRange()
    range.selectNodeContents(walk.currentNode)
    const r = [...range.getClientRects()].find((x) => x.width > 0 && x.height > 0)
    if (r) return r.height
  }
  return 0
}, words)
const dials = (n) => app.setup('PUT', '/auth/me/preferences', { sizeDisplay: n, sizeUi: n, sizeMono: n, sizeHand: n })

it('the box offers its fields when it is tapped, in plain words', async () => {
  await app.goto('/search')
  await app.see('type to search')
  await app.gone('tag:love')

  await tapTheBox()
  await app.see('tag:love')
  await app.gone('speaker:')
  await app.gone('narrows')

  await app.press('More (')
  await app.see('speaker:')

  await app.press('Tag tag:love')
  expect(await app.valueOf('Search')).toBe('tag:')
  nothingThrew()
})

// A phone draws no shell field, so each console brings its own box.
it('the people list can be narrowed on a phone', async () => {
  await app.goto('/metadata/people')
  await app.see('Fyodor Dostoyevsky')
  await app.type('search…', 'Grimm')
  await app.gone('Fyodor Dostoyevsky')
  await app.see('Grimm')
  expect(await app.sideways(), 'the screen slides').toBe(0)
  nothingThrew()
})

it('a search that finds nothing says what its button does', async () => {
  await app.goto('/search')
  await app.type('Search', 'qqzzvv')
  await app.see('no results for')
  expect(await shape('Clear search'), 'a bare cross, with its words hidden').toBeGreaterThan(2)

  await app.press('Clear search')
  await app.see('type to search')
  nothingThrew()
})

it('a title in the results is larger on a phone than on a desk, and follows the dials', async () => {
  await app.setup('POST', '/books', { title: 'Tideline Almanac', author: 'Ida Quell' })
  await app.goto('/search')
  // By its author: a title that matched is drawn in pieces, round the mark.
  await app.type('Search', 'Quell')
  await app.see('Tideline Almanac')
  const onPhone = await tall('Tideline Almanac')
  expect(onPhone, 'the title was not found to measure').toBeGreaterThan(0)

  // hasTouch kept, so widening the window does not reload the page.
  await app.page.setViewport({ ...DESKTOP, hasTouch: true })
  try {
    await app.see('Tideline Almanac')
    expect(onPhone / await tall('Tideline Almanac'), 'the phone title over the desk one').toBeGreaterThan(1.2)
  } finally {
    await app.page.setViewport(PHONE)
  }

  await dials(175)
  try {
    await app.goto('/search')
    await app.see('Tideline Almanac')
    expect(await tall('Tideline Almanac') / onPhone, 'the phone title at 175% over 100%').toBeGreaterThan(1.5)
  } finally {
    await dials(100)
  }
  await app.type('Search', '')
  nothingThrew()
})

it('the filters offer what would find something, one entry a language', async () => {
  const book = await app.setup('POST', '/books', { title: 'Ferry Notes', author: 'Ida Quell' })
  const quote = (body) => app.setup('POST', '/annotations', { book_id: book.id, ...body })
  await quote({ quote: 'rowlock one', language: 'bn', tags: ['rowlocktag'] })
  await quote({ quote: 'rowlock two', language: 'Bengali' })
  await quote({ quote: 'rowlock three', language: 'ar' })
  await quote({ quote: 'something else entirely', tags: ['idlemark'] })

  await app.goto('/search')
  await app.type('Search', 'rowlock')
  await app.see('rowlock three')
  await app.press('Filters')

  await app.said(/^Bengali ?2$/)
  await app.said(/^Arabic ?1$/)
  await app.see('rowlocktag')
  await app.gone('idlemark')

  // Both spellings come back from the one entry, and the other language is still
  // there to be added to it.
  await app.press('Bengali')
  await app.gone('rowlock three')
  await app.see('rowlock one')
  await app.see('rowlock two')
  await app.said(/^Arabic ?1$/)
  nothingThrew()
})

it('filters with nothing to offer say so', async () => {
  await app.goto('/search')
  // Whatever the case before left in the box and its chips.
  await app.type('Search', '')
  await app.type('Search', 'qqzzvv')
  await app.see('no results for')
  await app.press('Filters')
  await app.see('Nothing here would match this search.')
  expect(await shape('Clear all'), 'a bare cross, with its words hidden').toBeGreaterThan(1.5)
  nothingThrew()
})

// LAST, because the year leaves a chip and a scope behind it.
it('a year pressed on a film arrives as results with the keyboard down', async () => {
  // The box remembers the last words, which would narrow the year's answer too.
  await app.goto('/search')
  await app.type('Search', '')
  const film = await app.setup('POST', '/movies', { title: 'The Salt Ferry', release_year: 1923 })
  await app.goto(`/catalogue/${film.id}`)
  await app.press('1923')

  await app.see('year:1923')
  await app.see('The Salt Ferry')
  await app.gone('tag:love')
  expect(await typingIn(), 'the cursor is in the box, so the keyboard is over the results').not.toBe('INPUT')
  nothingThrew()
})
