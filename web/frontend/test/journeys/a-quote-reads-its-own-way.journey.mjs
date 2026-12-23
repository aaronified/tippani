// An Arabic quote reads from the right, with its full stop at the left end, on its
// book's page and in a search result, and a search marks the letters it found without pushing the rest of the word apart.
//
// ISSUE #156: an Arabic quote was laid out left to right, its full stop at the
// right end (W-006); a match inside a word had air on both sides, so "whether"
// read "whe the r" (W-032).
//
// DECLARED EXCEPTION: `app.page` MEASURES where letters are drawn, because no word
// of the vocabulary does. The words read the same whichever way round they are
// drawn, and `see` passes over a word with a gap in it. It finds the text by what
// a reader reads.
//
// SETUP KNOWS: `POST /books` with `title` and `author`, and `POST /annotations`
// with `book_id`, `quote`, `note` and `language`.
//
// THE MUTATIONS, each run and put back:
//   - the quote's own direction taken off: red, the full stop is right of the
//     first letter;
//   - the same for the note: red, its full stop too;
//   - the alignment rule for right-to-left text taken out: red, in the search
//     result the quote and the note end far apart;
//   - the search mark's side padding put back: red, "whether" has a gap of 3px.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const ARABIC = 'الكتاب خير جليس.'
const NOTE = 'ملاحظة على الهامش.'
// Long enough to fill its line, so the right edge of the text is where it starts.
const LONG_ARABIC = 'والمؤانسة خير من الوحدة، ' + 'والقراءة زاد العقل في كل زمان، '.repeat(6) + 'والسلام.'
// "the" is a word of this line, which is what finds it, and also sits inside
// "whether".
const ENGLISH = 'Nobody asks whether the rain will stop.'

const nothingThrew = () => expect(app.pageErrors(), 'the page threw on the way').toEqual([])

// Where the first letter and the full stop of these words are drawn, in pixels
// from the left of the window.
const ends = (words) => app.page.evaluate((want) => {
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    const at = n.data.indexOf(want)
    if (at < 0) continue
    const left = (i) => {
      const r = document.createRange()
      r.setStart(n, i)
      r.setEnd(n, i + 1)
      return r.getBoundingClientRect().left
    }
    return { first: left(at), stop: left(at + want.length - 1) }
  }
  return null
}, words)

// The furthest right that any line of the text holding these words is drawn.
const rightEdge = (words) => app.page.evaluate((want) => {
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (!n.data.includes(want)) continue
    const range = document.createRange()
    range.selectNodeContents(n)
    return Math.max(...[...range.getClientRects()].map((r) => r.right))
  }
  return null
}, words)

// The widest space between two neighbouring letters of this word, in pixels,
// however many pieces the screen drew it in.
const widestGap = (word) => app.page.evaluate((want) => {
  const holders = [...document.querySelectorAll('body *')].filter((el) => el.textContent.includes(want))
  const inner = holders.filter((el) => !holders.some((o) => o !== el && el.contains(o)))
  let widest = null
  for (const el of inner) {
    const letters = []
    const walk = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
    for (let n = walk.nextNode(); n; n = walk.nextNode()) {
      for (let i = 0; i < n.data.length; i++) letters.push([n, i])
    }
    const at = el.textContent.indexOf(want)
    const boxes = letters.slice(at, at + want.length).map(([n, i]) => {
      const r = document.createRange()
      r.setStart(n, i)
      r.setEnd(n, i + 1)
      return r.getBoundingClientRect()
    })
    for (let i = 1; i < boxes.length; i++) widest = Math.max(widest ?? 0, boxes[i].left - boxes[i - 1].right)
  }
  return widest
}, word)

it('an Arabic quote and its note read from the right', async () => {
  const book = await app.setup('POST', '/books', { title: 'The Best Companion', author: 'Alba Quainton' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: ARABIC, note: NOTE, language: 'ar' })

  await app.goto(`/books/${book.id}`)
  await app.see(ARABIC)

  for (const words of [ARABIC, NOTE]) {
    const at = await ends(words)
    expect(at.stop, `the full stop of "${words}" is at the left end`).toBeLessThan(at.first)
  }
  nothingThrew()
})

it('a search result starts an Arabic quote at the right', async () => {
  const book = await app.setup('POST', '/books', { title: 'A Companion for Evenings', author: 'Alba Quainton' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: LONG_ARABIC, note: 'هامش قصير.', language: 'ar' })

  await app.goto('/')
  await app.type('Search everything', 'والمؤانسة')
  await app.pressKey('Enter')
  await app.see('هامش قصير.')

  const at = await ends('هامش قصير.')
  expect(at.stop, 'the full stop of the note is at the left end').toBeLessThan(at.first)
  // A short note starts where the long quote above it does: at the right.
  const apart = Math.abs((await rightEdge('هامش قصير.')) - (await rightEdge('والمؤانسة')))
  expect(apart, 'the note starts away from the right edge the quote starts at').toBeLessThan(40)
  nothingThrew()
})

it('a match inside a word leaves the word whole', async () => {
  const book = await app.setup('POST', '/books', { title: 'Weather Glass', author: 'Alba Quainton' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: ENGLISH })

  await app.goto('/')
  await app.type('Search everything', 'the rain')
  await app.pressKey('Enter')
  await app.see(ENGLISH)

  expect(await widestGap('whether'), 'the found letters are drawn apart from the rest').toBeLessThan(1)
  nothingThrew()
})
