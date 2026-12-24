// A reader's bars keep room for the words in them: the search field on a desk at the largest text, the title of a
// phone's sheet, and the back key over a sheet opened from another.
//
// WHAT WAS WRONG (issue 167). At 175% the desk's search field was squeezed to about one letter beside its scope chip
// (C-2); "Everything that needs work" ended in an ellipsis on a phone with the sheet empty under it (W-055); and at
// 175% the back key to "Details" read "D.." (C-1).
//
// SETUP KNOWS: `POST /books` with `title` and `author`, a cover uploaded to a book, and `PUT /auth/me/preferences`
// with `sizeDisplay`, `sizeUi`, `sizeMono` and `sizeHand`.
//
// WHAT IT KNOWS BEYOND THE SCREEN: `page`, the harness's escape hatch. A field's width and whether a word is cut off
// are not words: `innerText` reports a clipped name whole. The case finds each thing by its role or its accessible
// name, never by a class, and measures the box a reader reads it in.
//
// THE MUTATIONS, built, run and put back, each reddening the journey named: the search field allowed to shrink to
// nothing again (the search); the sheet title held to one line (the sheet); and the back key's slot allowed to give up
// its width (the back key).

import { afterAll, expect, it } from 'vitest'

import { DESKTOP, PHONE, openApp } from './harness/world.mjs'

const app = openApp()

const size = (n) => app.setup('PUT', '/auth/me/preferences', { sizeDisplay: n, sizeUi: n, sizeMono: n, sizeHand: n })
afterAll(() => size(100))

// Whether any of the words under this element, or the element itself, is cut off by its box.
const cut = (handle) => handle.evaluate((el) => [el, ...el.querySelectorAll('*')].some((n) =>
  getComputedStyle(n).overflow !== 'visible' && (n.scrollWidth > n.clientWidth + 1 || n.scrollHeight > n.clientHeight + 2)))

it('the search field at large text still has room to type in', async () => {
  await size(175)
  const book = await app.setup('POST', '/books', {
    title: 'The Extraordinarily Long and Unreasonably Detailed Chronicle of a Household', author: 'Orla Vance' })
  await app.page.setViewport(DESKTOP)
  await app.goto(`/books/${book.id}`)
  await app.see('Chronicle of a Household')
  const field = await app.page.waitForSelector('[role="search"] input')
  const { width, letter } = await field.evaluate((el) => ({
    width: el.getBoundingClientRect().width, letter: parseFloat(getComputedStyle(el).fontSize) }))
  expect(width, 'the search field is too narrow to read what is typed in it').toBeGreaterThanOrEqual(4 * letter)
})

it('a sheet’s title at large text is read whole on a phone', async () => {
  await size(175)
  await app.page.setViewport(PHONE)
  await app.goto('/metadata')
  await app.press('needs work')
  const title = await app.page.waitForSelector('::-p-aria([name="Everything that needs work"][role="heading"])')
  expect(await cut(title), 'the sheet’s title is cut off').toBe(false)
})

it('the back key at large text says where it goes', async () => {
  await size(175)
  const book = await app.setup('POST', '/books', { title: 'Short Ledger', author: 'Orla Vance' })
  await app.setupCover('books', book.id, 'pictures/cover-full-size.png')
  await app.page.setViewport(PHONE)
  await app.goto(`/books/${book.id}`)
  await app.press('Everything this screen can do')
  await app.press('Details')
  await app.press('Reframe')
  const back = await app.page.waitForSelector('::-p-aria(Back to Details)')
  expect(await cut(back), 'the back key is cut off').toBe(false)
})
