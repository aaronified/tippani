// A reader opens Settings, finds the Fonts card, hands it a font file, answers the
// three questions it asks (family, style, weight, pre-answered from the file's name),
// and the font is listed under its own name. After a reload it is still there, because
// the server kept it and not the page; pressing Delete and confirming takes it away.
//
// WHAT A GO TEST CANNOT SEE: whether the card draws at all, whether the file picker is
// reachable by a name, whether the file's NAME turns into sensible answers, and whether
// the delete asks first. WHAT THE API TEST OWNS is the list, the replace and the
// isolation between readers; this is the one sentence a person would say.
//
// The fixture is a file with a font container's first four bytes and nothing else, which
// is all the server looks at. The browser cannot draw it, so the row falls back to the
// page's own face; the journey never asserts on how a family looks.
//
// Mutation, run before the commit: removing the `press('Save')` leaves the dialog open
// and the family never appears in the list, so the first `see('Italic')` fails.
//
// The delete question given no label of its own (its button back to "Confirm") reddens the second `press('Delete')`.
//
// TWO THINGS ABOUT THE SAME SCREEN THAT HAVE NO WORDS (#168). "Yours" sat closer to
// the text above it than "Built in" did (W-131), and at the largest type the language
// box printed "English · 10…". Mutations, run: the label's old `mt-3` in place of the
// box round it reddens the gaps; the box's fixed 230px width reddens the clip.
//
// IT KNOWS MORE THAN THE SCREEN FOR THOSE TWO: where words are painted, through
// `page`. A gap and a clipped word are both invisible to `innerText`. And the type
// size is set through `PUT /auth/me/preferences` with `sizeDisplay`, `sizeUi` and
// `sizeMono`. No class, no component.

import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

// The room between a heading and whatever text is painted above it.
const roomAbove = (heading) => app.page.evaluate((want) => {
  const texts = []
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (!n.textContent.trim()) continue
    const range = document.createRange()
    range.selectNodeContents(n)
    const box = range.getBoundingClientRect()
    if (box.width) texts.push({ text: n.textContent.trim().toLowerCase(), top: box.top, bottom: box.bottom, left: box.left, right: box.right })
  }
  const head = texts.find((x) => x.text === want.toLowerCase())
  if (!head) throw new Error(`nothing on this screen says ${want}`)
  // Text in the same column only: the sidebar has lines at every height.
  const above = texts.filter((x) => x.bottom <= head.top && x.left < head.right && x.right > head.left)
  return Math.round(head.top - Math.max(...above.map((x) => x.bottom)))
}, heading)

// Whether any of these words are cut off where they are printed.
const cutShort = (words) => app.page.evaluate((want) => [...document.querySelectorAll('body *')]
  .filter((el) => el.children.length === 0 && el.textContent === want)
  .map((el) => el.scrollWidth > el.clientWidth + 1), words)
const HERE = dirname(fileURLToPath(import.meta.url))
const FONT = join(HERE, 'fixture', 'assets', 'Fraunces-BoldItalic.woff2')

it('a reader uploads a font, sees it listed, still sees it after a reload, and deletes it', async () => {
  await app.goto('/settings')
  await app.press('Language and font')
  await app.see('Libron')
  await app.see('Atkinson Hyperlegible')
  await app.see('Literata')
  expect((await app.onScreen()).toLowerCase(), 'a font nobody added is listed').not.toContain('fraunces')

  await app.upload('Upload fonts', FONT)
  await app.see('Add Fraunces-BoldItalic.woff2')
  // The file's name answered the questions.
  expect(await app.valueOf('Family name')).toBe('Fraunces')
  await app.press('Save')

  await app.see('Italic · 700 · WOFF2')
  await app.see('Fraunces')

  // Two pixels of play: the two lines above the headings are set at different leadings.
  expect(await roomAbove('Yours'), '"Yours" is glued to the font above it').toBeGreaterThanOrEqual(await roomAbove('Built in') - 2)

  await app.goto('/settings')
  await app.press('Language and font')
  await app.see('Italic · 700 · WOFF2')

  await app.press('Delete font')
  await app.see('Delete Fraunces?')
  await app.gone('Confirm')
  await app.press('Delete')
  await app.gone('Italic · 700 · WOFF2')
  await app.see('You have not added a font yet.')

  expect(await app.sideways(), 'the page slides sideways').toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the language box shows its whole name at the largest type', async () => {
  await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175 })
  await app.page.setViewport({ width: 390, height: 844, hasTouch: true })
  await app.goto('/settings')
  await app.press('Language and font')
  await app.see('English · 100%')

  expect(await cutShort('English · 100%'), 'the language box clips its own name').toEqual([false])
  expect(await app.sideways(), 'the page slides sideways').toBe(0)
})
