// A reader copies out several lines from one book, one at a time. The next capture starts with the colour and the
// tags of the last one, and the chooser offers that book in one press (#226, W-285). Another account signing in on
// the same browser is offered none of it.
//
// WHAT WAS WRONG. Save closed the form in the same moment it asked for the sitting to be kept, so nothing was ever
// written, and the next form opened plain.
//
// SETUP KNOWS: POST /books {title, author}.
//
// THE MUTATIONS, built, run and put back, each reddening a case: nothing written on Save; the chooser offering no
// last book; what is kept not marked with the account it belongs to.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('the next capture starts with the last colour and tags, and offers the book', async () => {
  await app.setup('POST', '/books', { title: 'Ferry Notes', author: 'Ida Quell' })
  await app.goto('/library')
  await app.press('Ferry Notes')
  await app.press('Capture a quote')
  await app.type('Quote', 'The first line of the crossing.')
  await app.press('Fact')
  await app.type('Tags', 'ferrytag')
  await app.pressKey('Enter')
  await app.press('Save')
  await app.see('The first line of the crossing.')

  // From Home nothing says which book, so the chooser asks, and offers the last one.
  await app.goto('/')
  await app.press('Add')
  await app.see('Last time')
  await app.press('Ferry Notes')

  await app.said('Remove ferrytag')
  expect(await app.chosen('Fact'), 'the colour of the last capture').toBe(true)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('another account on this browser starts from a plain form', async () => {
  const them = await app.secondReader({ username: 'night-crossing', password: 'crossing-by-night' })
  await them.setup('POST', '/books', { title: 'Their Own Book', author: 'Nobody Else' })
  await app.goto('/library')
  await app.press('Their Own Book')
  await app.press('Capture a quote')
  await app.see('Save')

  await app.gone('ferrytag')
  expect(await app.chosen('Fact'), 'the other reader’s colour').toBe(false)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
