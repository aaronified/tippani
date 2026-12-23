// A reader opens a work's Details and presses Delete there. It asks what the menu's Delete asks, so nothing goes until
// the phrase is typed, and the Undo in the message that follows brings the work back.
//
// WHAT THIS GUARDS (issue 184, W-203). The sheet's Delete removed the work at the press, while the same verb in the
// screen's menu asked first.
//
// SETUP KNOWS: `POST /books` and `POST /movies` with `title`, and the `id` each answers with (a book is opened at
// /books/{id}, a film at /movies/{id}).
//
// THE MUTATION, built, run and put back: the sheet handed the delete itself again, in place of the question: red in
// both, the question never appears.

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

async function deleteFromDetails(path, noun) {
  await app.goto(path)
  await app.press('Everything this screen can do')
  await app.press('Details')
  await app.press(`Delete this ${noun}`)
}

async function asksThenDeletes({ path, noun, title }) {
  await deleteFromDetails(path, noun)
  await app.see(`Delete ${title}?`)
  await app.see(`Type delete 1 ${noun} to confirm.`)
  await app.press('Cancel')
  await app.gone(`Delete ${title}?`)
  // Nothing went: the sheet is still up over the work, and the work still opens.
  await app.see('Fetch metadata')
  await deleteFromDetails(path, noun)
  await app.type('Type the confirmation phrase', `delete 1 ${noun}`)
  await app.press('Delete')
  await app.see(`${noun} deleted`)
  await app.gone('Fetch metadata')
  await app.press('Undo')
  await app.see('Restored')
  await app.goto(path)
  await app.see(title)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
}

it('a book deleted from its Details is asked about first', async () => {
  const book = await app.setup('POST', '/books', { title: 'The Lantern Almanac' })
  await asksThenDeletes({ path: `/books/${book.id}`, noun: 'book', title: 'The Lantern Almanac' })
})

it('a film deleted from its Details is asked about first', async () => {
  const film = await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms' })
  await asksThenDeletes({ path: `/movies/${film.id}`, noun: 'title', title: 'Sedge Lantern Rooms' })
})
