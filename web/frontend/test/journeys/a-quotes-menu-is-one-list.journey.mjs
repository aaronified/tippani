// A reader at a desk opens the ⋯ on a quote and finds Share in it, as a right-click and a phone's ⋯ already offer.
//
// WHAT WAS WRONG (issue 167, W-088). The desk's ⋯ held only what the card's row did not, so it listed Edit, Favourite
// and Delete while the right-click on the same card listed Share first.
//
// SETUP KNOWS: `POST /books` with `title` and `author`, and `POST /annotations` with `book_id` and `quote`.
//
// THE MUTATION, built, run and put back: the ⋯ given the old half of the list, which reddens on "Share".

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('the ⋯ on a quote shares it', async () => {
  const book = await app.setup('POST', '/books', { title: 'Tidewater Notes', author: 'Orla Vance' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'The ferry leaves when the water allows.' })
  await app.goto(`/books/${book.id}`)
  await app.see('The ferry leaves when the water allows.')
  await app.press('More actions')
  await app.press('Share')
  // The share window, open on this quote.
  await app.see('Markdown')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
