// A reader noted a line without saying which book it was from, and says so later: the quote
// leaves the Quotes board and is on the book's page, with what a book has no field for in its
// note.
//
// SETUP KNOWS POST /books (`title`, `author`) and POST /boards (`name`), each with the `id`
// it answers with; POST /annotations (`book_id`, `quote`); and POST /quotes (`quote`,
// `speaker`, `occasion`, `place`, `board_id`). A book's page is opened at /books/{id} and a
// board at /quotes/{id}. Each case has a board of its own so that its quote is the only card
// on the screen: the seeded library's quotes all carry the same "More actions".
//
// THE DECISIVE PRESS is the tick: with `press('Attach')` removed every case fails, the first
// and third at "Attached to …" and the second at "already has this quote".
//
// THE MUTATIONS, built and run and put back:
//   - the card never offering it (Library.jsx's `attach:` line removed): all three cases fail
//     at "Attach to a work";
//   - the board not read again (Quotes.jsx's `onAttached` removed): the first case fails with
//     the quote still on the board;
//   - the search pop-up left open (SearchPage.jsx's `onAttached` removed): the third case fails
//     at "Open", which the pop-up keeps a reader from pressing.

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const QUOTE = 'Science is a candle in the dark.'

// A board holding one quote, at the address it is read from.
async function onItsOwnBoard(name, quote) {
  const board = await app.setup('POST', '/boards', { name })
  await app.setup('POST', '/quotes', { board_id: board.id, ...quote })
  return `/quotes/${board.id}`
}

it('moves a quote from the Quotes screen onto the book it came from', async () => {
  const book = await app.setup('POST', '/books', { title: 'The Demon-Haunted World', author: 'Carl Sagan' })
  const board = await onItsOwnBoard('Science shelf', { quote: QUOTE, speaker: 'Carl Sagan', occasion: 'Preface', place: 'Ithaca' })

  await app.goto(board)
  await app.see(QUOTE)
  await app.press('More actions')
  await app.press('Attach to a work')
  await app.see('Anything that does not fit is added to the note.')
  await app.type('search your books', 'demon')
  await app.press('The Demon-Haunted World')
  await app.press('Attach')

  await app.see('Attached to The Demon-Haunted World')
  await app.gone(QUOTE)
  await app.press('Open')
  await app.see(QUOTE)
  // The speaker is the book's author, so the note holds the occasion, the place and the board.
  await app.see('Preface Ithaca Science shelf')
  await app.gone('Carl Sagan Preface')

  await app.goto(board)
  await app.gone(QUOTE)
  await app.goto(`/books/${book.id}`)
  await app.see(QUOTE)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('keeps the quote where the book already has the line, and says so', async () => {
  const line = 'Extraordinary claims require extraordinary evidence.'
  const book = await app.setup('POST', '/books', { title: 'Broca Notes', author: 'Carl Sagan' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: line })
  const board = await onItsOwnBoard('Claims', { quote: line, place: 'Pasadena' })

  await app.goto(board)
  await app.press('More actions')
  await app.press('Attach to a work')
  await app.type('search your books', 'broca')
  await app.press('Broca Notes')
  await app.press('Attach')
  await app.see('Broca Notes already has this quote. Nothing was changed.')

  await app.press('Close')
  await app.gone('Anything that does not fit')
  await app.see('Pasadena')
  await app.goto(board)
  await app.see(line)
})

it('does the same from a search result', async () => {
  await app.setup('POST', '/books', { title: 'Pale Blue Dot', author: 'Carl Sagan' })
  await app.setup('POST', '/quotes', { quote: 'A mote of dust suspended in a sunbeam.', place: 'Voyager' })

  await app.goto('/search')
  await app.type('Search', 'sunbeam')
  await app.pressKey('Enter')
  await app.press('A mote of dust')
  await app.press('More actions')
  await app.press('Attach to a work')
  await app.type('search your books', 'pale')
  await app.press('Pale Blue Dot')
  await app.press('Attach')

  await app.see('Attached to Pale Blue Dot')
  await app.gone('Attach to a work')
  await app.press('Open')
  await app.see('A mote of dust suspended in a sunbeam.')
  await app.see('Voyager')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
