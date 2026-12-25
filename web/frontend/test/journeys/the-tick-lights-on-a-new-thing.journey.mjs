// A reader adding something watches the ✓: plain while the form is as it opened, then
// filled, with the number of boxes the press will save.
//
// WHY THIS EXISTS. The ✓ on the add surface and on "Add manually" never lit (W-222): it
// looked the same over an untouched form and over a finished one.
//
// SETUP KNOWS: POST /books {title, authors}, POST /boards {name, kind}; the addresses
// /books/:id, /quotes/:id, /library, /catalogue and /quotes.
//
// THE DECLARED EXCEPTIONS, each a thing a sighted reader sees that no word on the screen
// says: the fill of the button named Save, compared only with itself before and after a
// change, and the figure drawn on that button's corner.
//
// THE MUTATIONS, each made red and put back: stop the quote form telling the header what
// changed; count the quote form from an empty draft instead of the one it opened with;
// stop the board form telling the header; drop the tick's frame from "Add manually".

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const tick = () => app.page.$eval('::-p-aria([name="Save"][role="button"])', (button) => {
  const box = button.getBoundingClientRect()
  const walker = document.createTreeWalker(button.closest('[role="dialog"]'), NodeFilter.SHOW_TEXT)
  let figure = ''
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (!/^\d+$/.test(node.textContent.trim())) continue
    const range = document.createRange()
    range.selectNodeContents(node)
    const r = range.getBoundingClientRect()
    const x = r.x + r.width / 2
    const y = r.y + r.height / 2
    if (x >= box.left && x <= box.right + 4 && y >= box.top - 4 && y <= box.bottom) figure = node.textContent.trim()
  }
  return { fill: getComputedStyle(button).backgroundColor, figure }
})

// Waited for, because a form says what changed one render after the keystroke.
const tickReads = (figure) => expect.poll(async () => (await tick()).figure, { timeout: 5000 }).toBe(figure)

it('lights on a new highlight by the boxes filled, and saves it', async () => {
  const book = await app.setup('POST', '/books', { title: 'A Ticked Book', authors: ['A. Writer'] })
  await app.goto(`/books/${book.id}`)
  await app.press('Capture a quote')
  await app.see('Show every field')
  const plain = await tick()
  expect(plain.figure, 'nothing typed, nothing counted').toBe('')

  // Looking is not changing: a box visited and left, and the rare fields opened.
  await app.press('Show every field')
  await app.type('Chapter name', '')
  await app.type('Quote', '')
  await tickReads('')

  await app.type('Quote', 'A line that was not there before.')
  await tickReads('1')
  expect((await tick()).fill, 'a tick with something to save is filled').not.toBe(plain.fill)
  await app.type('Note', 'why it stuck')
  await tickReads('2')
  await app.type('Note', '')
  await tickReads('1')
  await app.type('Tags', 'kept')
  await app.pressKey('Enter')
  await tickReads('2')
  await app.press('Save')
  await app.goto(`/books/${book.id}`)
  await app.see('A line that was not there before.')
  expect(app.pageErrors(), 'the page threw').toEqual([])
})

it('counts nothing a board filled in for the reader, and leaving asks nothing', async () => {
  const board = await app.setup('POST', '/boards', { name: 'Ticked Sayings', kind: 'proverb' })
  await app.goto(`/quotes/${board.id}`)
  await app.press('Add or capture')
  // The board is already chosen: the reader answered by standing on it.
  await app.see('Show every field')
  await tickReads('')
  await app.type('Quote', 'Still waters run deep.')
  await tickReads('1')
  await app.type('Quote', '')
  await tickReads('')
  await app.press('Close')
  await app.gone('Show every field')
  expect(app.pageErrors(), 'the page threw').toEqual([])
})

it('lights on a board made from the + surface', async () => {
  await app.goto('/library')
  await app.press('Add or capture')
  await app.press('A board')
  await app.press('A new board')
  await app.see('What it holds')
  await tickReads('')
  const plain = await tick()

  await app.type('Name', 'A Ticked Board')
  await tickReads('1')
  expect((await tick()).fill).not.toBe(plain.fill)
  await app.press('Save')
  await app.goto('/quotes')
  await app.see('A Ticked Board')
  expect(app.pageErrors(), 'the page threw').toEqual([])
})

// "Add manually" is reached through the look-up, which opens from the picker's last row.
const byHand = async (door, kind) => {
  await app.press(door)
  await app.type('search your books, films, shows & games…', 'zzz')
  await app.press('＋ Add “zzz” — book, film, show or game')
  if (kind) await app.press(kind)
  await app.press('＋ Skip the lookup — add manually')
  await app.see('manually')
}

it('lights on a book added by hand, and saves it', async () => {
  await app.goto('/library')
  await byHand('Add or capture')
  await tickReads('')
  const plain = await tick()

  await app.type('Title', 'A Hand Made Book')
  await tickReads('1')
  expect((await tick()).fill).not.toBe(plain.fill)
  await app.type('Author', 'A. Hand')
  await tickReads('2')
  await app.press('Save')
  await app.goto('/library')
  await app.see('A Hand Made Book')
  expect(app.pageErrors(), 'the page threw').toEqual([])
})

it('lights on a film added by hand, and saves it', async () => {
  await app.goto('/catalogue')
  await byHand('Add a film or show', 'Film')
  await tickReads('')

  await app.type('Title (required)', 'A Hand Made Film')
  await app.type('Description', 'two boxes of it')
  await tickReads('2')
  await app.press('Save')
  await app.goto('/catalogue')
  await app.see('A Hand Made Film')
  expect(app.pageErrors(), 'the page threw').toEqual([])
})
