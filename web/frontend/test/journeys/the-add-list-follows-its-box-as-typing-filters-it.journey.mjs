// A reader on a phone types into Add's box and the list above it shrinks to what matches: it still stands on the box.
//
// WHY THIS EXISTS (W-326). The list was placed when it opened and not again as typing filtered it, so a list standing
// above its box hung where its longer self had begun, with a gap under it.
//
// DECLARED EXCEPTION: `app.page` reads where the box and the last row are drawn. Nothing in the vocabulary says how
// far apart two things on the screen are.
//
// THE MUTATION, built, run and put back: the list not placed again when its height changes.

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const BOX = 'search your books, films, shows & games…'

const drawn = async (role, name) => {
  const el = await app.page.waitForSelector(`::-p-aria([name="${name}"][role="${role}"])`, { visible: true })
  return el.boundingBox()
}

const gap = async (last) => {
  const row = await drawn('button', last)
  const box = await drawn('textbox', BOX)
  return box.y - (row.y + row.height)
}

it('a list that typing shortens stays on the box it hangs from', async () => {
  await app.goto('/')
  await app.press('Add or capture')
  await app.type(BOX, '')
  await app.see('＋ Add a new work — book, film, show or game')
  await expect.poll(() => gap('＋ Add a new work — book, film, show or game'), { message: 'the full list stands on the box' }).toBeLessThan(24)

  // Typed on into the box that has the cursor: nothing matches, and only the row that adds it is left.
  for (const letter of 'Quince') await app.pressKey(letter)
  await app.see('＋ Add “Quince” — book, film, show or game')
  const last = '＋ Add “Quince” — book, film, show or game'
  await expect.poll(() => gap(last), { message: 'the short list still stands on the box' }).toBeLessThan(24)
  expect(await gap(last), 'and does not cover it').toBeGreaterThanOrEqual(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
