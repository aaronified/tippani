// A reader on a phone opens Add and reads the box they are about to type in: the list of works stands above
// it and does not cover it.
//
// WHY THIS EXISTS. The list's last row names every kind of work, and on a phone it takes two lines (#208).
// The list was placed by the height it had at one line, so it stood a line low, over the box.
//
// DECLARED EXCEPTION: `app.page` reads where the box and the last row are drawn. Nothing in the vocabulary
// says whether one thing on the screen lies over another that cannot be pressed.
//
// THE MUTATION, built, run and put back: the list's height read before its width is set.

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const drawn = async (role, name) => {
  const el = await app.page.waitForSelector(`::-p-aria([name="${name}"][role="${role}"])`, { visible: true })
  return el.boundingBox()
}

it('the list of works does not cover the box it hangs from', async () => {
  await app.goto('/')
  await app.press('Add or capture')
  await app.type('search your books, films, shows & games…', '')
  await app.see('＋ Add a new work — book, film, show or game')

  const row = await drawn('button', '＋ Add a new work — book, film, show or game')
  const box = await drawn('textbox', 'search your books, films, shows & games…')
  expect(row.y + row.height, 'the list ends above the box').toBeLessThanOrEqual(box.y)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
