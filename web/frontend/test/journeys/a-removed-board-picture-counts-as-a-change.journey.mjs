// A reader gives a board that had no picture one, thinks better of it and presses
// Remove. The ✓ lights, and pressing it takes the picture off the board.
//
// WHY THIS EXISTS. An upload is kept the moment it is made, so Remove after it is
// a change the ✓ has to write. The count compared against the picture the form
// opened with, found none both times, and left the ✓ grey.
//
// THE MUTATION, made red and put back: the count comparing against the picture
// the form opened with, not the last one the server kept.
//
// EXCEPTION, DECLARED: whether a button is greyed is read from how faint the
// browser draws it, since the words on the screen are the same either way.
//
// Its setup makes a second reader, who has no boards of their own, and knows
// `POST /boards` with `name`.

import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()
const PICTURE = join(dirname(fileURLToPath(import.meta.url)), 'fixture', 'assets', 'book-1.png')

// The last one drawn is the one on top.
async function greyed(name) {
  const buttons = await app.page.$$(`::-p-aria([name="${name}"][role="button"])`)
  if (!buttons.length) return 'no such button'
  return buttons.at(-1).evaluate((b) => Number(getComputedStyle(b).opacity) < 1)
}

const openTheBoard = async () => {
  await app.press('More actions')
  await app.press('Edit')
  await app.see('Edit board')
}

it('lights the ✓ for a picture uploaded and then removed, and the press clears it', async () => {
  const reader = await app.secondReader({ username: 'harbour', password: 'one-board-only' })
  await reader.setup('POST', '/boards', { name: 'Saltmarsh' })
  await app.goto('/quotes')
  await openTheBoard()

  // The file is not the board's shape, so it is framed first, then kept at once.
  await app.upload('Picture', PICTURE)
  await app.see('Adjust picture')
  await app.press('Save')
  await app.see('picture saved')
  await expect.poll(() => greyed('Save'), { message: 'the picture is already kept' }).toBe(true)

  await app.press('Remove')
  await expect.poll(() => greyed('Save'), { message: 'the kept picture is removed' }).toBe(false)
  await app.press('Save')
  await app.gone('Edit board')

  await openTheBoard()
  await app.gone('Remove')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
