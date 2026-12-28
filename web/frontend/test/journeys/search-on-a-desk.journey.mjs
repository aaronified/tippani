// A reader at a desk: one search box on a screen, a hint that fits in it, and
// results that use the width, with every "more here" arrow in the middle of its
// quote and titles that grow with the reader's type size.
//
// DECLARED EXCEPTION to "a test uses the app": the last four cases are about
// WHERE things are drawn, which no name or sentence carries. They measure the
// rectangles of words the reader can see, the drawings inside a quote's button,
// the nearest bordered box round a title (a card has no name), and the hint's own
// width against its field's.
//
// SETUP: POST /books (title, author, genres), POST /annotations (book_id, quote,
// note), PUT /auth/me/preferences (the four size dials). The interface face is
// the machine's own, so the hint is asked for 30px to spare, not just to fit.
//
// THE MUTATIONS, each run and put back:
//   - the shell's field drawn on Search again: red, it is found there;
//   - the Works console's own box drawn on a desk again: red, "search…" is found;
//   - the system logs card's own keyword box drawn on a desk again: red, it is found;
//   - the long hint put back: red, it is wider than the field;
//   - the consoles' short names taken out of the hint: red, the characters one is
//     cut;
//   - the columns of masonry put back: red, two quotes of one book are stacked;
//   - `h-full` off the card: red, cards of one row end at different heights;
//   - the windowed quote's arrows back in a plain block: red, one sits at the left;
//   - the title put back to 16.5px: red, it does not grow.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const nothingThrew = () => expect(app.pageErrors(), 'the page threw on the way').toEqual([])
const absent = (name) => expect(app.valueOf(name, { timeout: 1500 })).rejects.toThrow('nothing a person could type in')

// The painted rectangle of the first line of the first text holding these words.
const lineOf = (words) => app.page.evaluate((want) => {
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (!n.textContent.includes(want)) continue
    const range = document.createRange()
    range.selectNodeContents(n)
    const r = [...range.getClientRects()].find((x) => x.width > 0 && x.height > 0)
    if (r) return { top: r.top, left: r.left, height: r.height }
  }
  return null
}, words)

const long = 'and the water lay flat under it for the whole of the morning while nobody crossed, '
const QUOTES = [
  'oarlock the first', 'oarlock the second', 'oarlock the third', 'oarlock the fourth',
  `${long.repeat(3)}then the oarlock knocked, ${long.repeat(3)}and stopped.`,
]

it('a book with many hits spreads them across the page', async () => {
  const book = await app.setup('POST', '/books', { title: 'Ferry Ledger', author: 'Ida Quell' })
  for (const [i, quote] of QUOTES.entries()) {
    await app.setup('POST', '/annotations', { book_id: book.id, quote, ...(i === 0 ? { note: long.repeat(5) } : {}) })
  }
  // A second book with one hit, so the ledger is not the only card in its section.
  const other = await app.setup('POST', '/books', { title: 'Oarlock', author: 'Ida Quell' })
  await app.setup('POST', '/annotations', { book_id: other.id, quote: 'oarlock alone' })
  await app.setup('POST', '/books', { title: 'Oarlock and the very long name of a second book about boats, ropes and tar', author: 'Ida Quell', genres: ['Essays', 'History'] })

  await app.goto('/search')
  await app.type('Search', 'oarlock')
  await app.see('oarlock the fourth')

  const rows = new Map()
  for (const q of QUOTES.slice(0, 4)) {
    const at = await lineOf(q.replace('oarlock ', ''))
    rows.set(Math.round(at.top), (rows.get(Math.round(at.top)) || 0) + 1)
  }
  expect(Math.max(...rows.values()), 'every quote of the book is under the one before').toBeGreaterThan(1)
  nothingThrew()
})

it('the cards of one row are one height', async () => {
  const ends = await app.page.evaluate(() => {
    const card = (words) => {
      const el = [...document.querySelectorAll('p')].find((p) => p.innerText.trim() === words)
      let box = el
      while (box && !parseFloat(getComputedStyle(box).borderTopWidth)) box = box.parentElement
      const r = box.getBoundingClientRect()
      return { top: Math.round(r.top), bottom: Math.round(r.bottom) }
    }
    return [card('Oarlock'), card('Oarlock and the very long name of a second book about boats, ropes and tar')]
  })
  expect(ends[0].top, 'the two books are not on one row, so there is nothing to compare').toBe(ends[1].top)
  expect(ends[0].bottom).toBe(ends[1].bottom)
})

it('every arrow that says there is more sits in the middle of its quote', async () => {
  const off = await app.page.evaluate(() => {
    const found = []
    for (const quote of document.querySelectorAll('button')) {
      if (!quote.innerText.includes('oarlock')) continue
      const box = quote.getBoundingClientRect()
      for (const svg of quote.querySelectorAll('svg')) {
        const r = svg.getBoundingClientRect()
        // The quote's left edge is its colour bar, so the middle is 2px or so off.
        found.push(Math.abs((r.left + r.right) / 2 - (box.left + box.right) / 2))
      }
    }
    return found
  })
  expect(off.length, 'the long quote draws an arrow above and below it, the note one').toBeGreaterThanOrEqual(3)
  expect(Math.max(...off)).toBeLessThan(8)
})

it('a title in the results grows with the type size', async () => {
  const at100 = (await lineOf('Ferry Ledger')).height
  await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
  try {
    await app.goto('/search')
    await app.see('Ferry Ledger')
    expect((await lineOf('Ferry Ledger')).height / at100).toBeGreaterThan(1.5)
  } finally {
    await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 100, sizeUi: 100, sizeMono: 100, sizeHand: 100 })
  }
})

it('a screen that is a search has one search box', async () => {
  await app.goto('/search')
  await app.see('Ferry Ledger')
  await app.valueOf('Search')
  await absent('Search everything')

  await app.goto('/metadata/works')
  await app.type('Search works and films', 'Ferry Ledger')
  await app.gone('The Idiot')
  await absent('search…')

  await app.goto('/metadata/characters')
  await app.valueOf('Search characters in this library')
  await absent('search…')

  await app.goto('/metadata/people')
  await app.valueOf('Search people in this library')
  await absent('search…')

  // Updates & logs keeps two searches apart: the top bar finds settings, and the
  // log's own box filters its lines. The bar no longer takes the log's over.
  await app.goto('/settings/updates')
  await app.see('Server log')
  await app.valueOf('Search settings')
  await app.valueOf('Search the server log')
  await absent('Search system logs')
  nothingThrew()
})

it('the hint in the top bar fits the field it is in', async () => {
  for (const path of ['/library', '/metadata/works', '/metadata/characters', '/metadata/people']) {
    await app.goto(path)
    await app.see('Add')
    const spare = await app.page.waitForFunction(() => {
      const input = [...document.querySelectorAll('input[placeholder]')].find((i) => i.getAttribute('aria-label')?.startsWith('Search '))
      if (!input) return null
      const style = getComputedStyle(input)
      const pen = document.createElement('canvas').getContext('2d')
      pen.font = `${style.fontSize} ${style.fontFamily}`
      const room = input.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight)
      return { hint: input.placeholder, spare: room - pen.measureText(input.placeholder).width }
    }).then((h) => h.jsonValue())
    expect(spare.spare, `"${spare.hint}" is cut on ${path}`).toBeGreaterThanOrEqual(30)
  }
})
