// A reader turns the type right up on a phone, and the screens still hold them:
// nothing slides sideways, no word is cut in two, and the words and drawings that
// answer the type dials grow with them.
//
// ISSUE #155, "Large text breaks layouts": the theme screen and a long book's page
// slid under the thumb, quote boards and source names broke mid-word, the section
// menu printed "Catalogu" over an "e", and the shelf's author lines, the account
// card's sentences and every drawing stayed the size they were at 100%.
//
// DECLARED EXCEPTION: `app.page` MEASURES how tall some words are drawn, and how
// tall the drawing on the Menu button is, at 100% and again at 175%, because no
// word of the vocabulary measures a size and `see` passes over words that stayed
// small. It finds them by what a reader reads: the words on the screen, and the
// button's name.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with sizeDisplay, sizeUi, sizeMono and
// sizeHand, the four type dials, and `POST /books` with `title` and `author`, for a
// long title. Turning the dials on the Theme screen is that screen's journey, not
// this one's.
//
// THE MUTATIONS, each run and put back:
//   - a toggle's options put back on one line and the toggle let grow past its
//     card: red, the theme screen slides by 25px;
//   - `flex-wrap` taken off the book page's split: red, the title's words split.
//     (The page stays put under that alone, since the title may break anywhere;
//     with the whole of the old layout back it slid by 41px.)
//   - the boards' column floor put back to nine rem: red, "Bengali" and
//     "Proverbs" split;
//   - the source rows' narrow layout taken out: red, "Wikipedia" split;
//   - `.hand-card.more-menu` taken out: red, "Catalogue" split in the menu;
//   - the shelf's author line put back to 13px: red, it grew by 1.0;
//   - `--text-sm` taken out of the theme: red, "Sign in to another account" grew by 1.0;
//   - `zoom` taken off `.tp-glyph`: red, the Menu drawing grew by 1.0.

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const LONG_TITLE = 'The Long and Unreasonably Detailed Chronicle of a Household That Never Finished'

const dials = (n) => app.setup('PUT', '/auth/me/preferences', { sizeDisplay: n, sizeUi: n, sizeMono: n, sizeHand: n })

const nothingThrew = () => expect(app.pageErrors(), 'the page threw on the way').toEqual([])

// The height of the first painted line of the first text holding these words.
const tall = (words) => app.page.evaluate((want) => {
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (!n.data.includes(want)) continue
    const range = document.createRange()
    range.selectNodeContents(n)
    const line = [...range.getClientRects()].find((r) => r.width > 0 && r.height > 0)
    if (line) return line.height
  }
  return null
}, words)

// The height of the INK of the drawing on a button, through its viewBox.
async function drawingOn(name) {
  const button = await app.page.waitForSelector(`aria/${name}[role="button"]`)
  return button.evaluate((node) => {
    const svg = node.querySelector('svg')
    const box = svg.getBoundingClientRect()
    const vb = svg.viewBox.baseVal
    return svg.getBBox().height * Math.min(box.width / vb.width, box.height / vb.height)
  })
}

it('no screen slides sideways', async () => {
  await dials(175)

  await app.goto('/settings/theme')
  await app.see('Which one you see')
  expect(await app.sideways(), 'the theme screen slides').toBe(0)

  // A title of long words, which no book in the library has.
  const book = await app.setup('POST', '/books', { title: LONG_TITLE, author: 'Alba Quainton' })
  await app.goto(`/books/${book.id}`)
  await app.see('Capture a quote')
  expect(await app.sideways(), 'a long book’s page slides').toBe(0)
  expect(await app.splitWords(), 'in a long book’s title').toEqual([])

  nothingThrew()
})

it('no word is cut in two', async () => {
  await dials(175)

  await app.goto('/quotes')
  await app.see('Bengali Proverbs')
  expect(await app.splitWords(), 'on the quote boards').toEqual([])

  await app.goto('/metadata/sources')
  await app.see('Wikipedia')
  expect(await app.splitWords(), 'among the sources').toEqual([])

  await app.goto('/catalogue')
  await app.press('Sections')
  await app.see('Library')
  expect(await app.splitWords(), 'in the sections menu').toEqual([])

  nothingThrew()
})

it('the words and drawings grow with the type', async () => {
  const measure = async () => {
    await app.goto('/library')
    await app.see('Rhoda Thurlow')
    const author = await tall('Rhoda Thurlow')
    const drawing = await drawingOn('Menu')
    await app.goto('/profile')
    await app.see('Sign in to another account')
    return { author, drawing, account: await tall('Sign in to another account') }
  }

  await dials(100)
  const before = await measure()
  await dials(175)
  const after = await measure()

  expect(after.author / before.author, 'the author under a cover').toBeGreaterThan(1.5)
  expect(after.drawing / before.drawing, 'the drawing on Menu').toBeGreaterThan(1.5)
  expect(after.account / before.account, 'the account card').toBeGreaterThan(1.5)

  nothingThrew()
})
