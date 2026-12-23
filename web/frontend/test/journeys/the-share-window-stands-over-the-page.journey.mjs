// A reader presses Share on a quote and can reach every part of the window that
// opens: each way of writing the quote down, and the ✕ that puts it away.
//
// ISSUE #156, W-084: on a desk the window was drawn inside the book page's quote
// column. Once that column scrolled, the column clipped it: the title beside the
// column covered its left half and the top bar cut off its ✕.
//
// THE COLUMN HAS TO SCROLL for this, which is why the type is turned up and the
// window is a short laptop's: with everything on screen at once nothing was
// clipped, and the journey would pass over the defect.
//
// SETUP KNOWS: `POST /books` with `title` and `author`, `POST /annotations` with
// `book_id`, `quote`, `translation` and `note`, and `PUT /auth/me/preferences` with sizeDisplay, sizeUi,
// sizeMono and sizeHand, the four type dials.
//
// THE MUTATION: the window drawn in place again, without its portal to the page:
// red, the title column is drawn over "Image".

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({ viewport: { width: 1280, height: 560 } })

const LINE = 'Whether the heather forgives them is the only question the weather leaves open, ' +
  'and nobody in the house would put it to the heather in so many words.'

it('the share window stands over the whole page', async () => {
  await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
  const book = await app.setup('POST', '/books', { title: 'The Weather Household', author: 'Alba Quainton' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: LINE, translation: LINE, note: LINE })

  await app.goto(`/books/${book.id}`)
  await app.press('Share')

  // `press` refuses a control something else is drawn over, so each of these is
  // the question the reader asks: can I get at it?
  // The picture is the first choice and the leftmost, so it is the one the title
  // column covered.
  await app.press('Plain')
  await app.see('Preview')
  await app.press('Image')
  await app.press('Close')
  await app.gone('Preview')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
