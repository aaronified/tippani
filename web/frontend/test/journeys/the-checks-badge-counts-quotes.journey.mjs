// The Checks row carries a figure beside the quote glyph. It is the number of quotes with something odd left in
// them, so a quote with two such finds counts once (#226, W-286).
//
// WHAT WAS WRONG. The figure was the number of finds, under a glyph that says quotes.
//
// SETUP KNOWS: POST /books {title, author} and POST /annotations {book_id, quote}.
//
// THE MUTATION, built, run and put back: the row given the number of finds again, which counts one find too many.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('two quotes holding three finds are counted as two quotes', async () => {
  const book = await app.setup('POST', '/books', { title: 'Ferry Notes', author: 'Ida Quell' })
  await app.goto('/')
  const figure = async () => Number(/\d+/.exec(await app.said(/^Checks \d+ quotes?$/))?.[0] || 0)
  const before = await figure()

  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'Two  spaces here , and a space before a comma.' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'One  double space only.' })
  await app.goto('/')

  await expect.poll(figure, { timeout: 10000, message: 'the figure on the Checks row' }).toBe(before + 2)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
