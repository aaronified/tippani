// A reader on a phone sees what Reading holds on the first page of Settings, and one press on it opens it.
//
// THE MUTATION, built, run and put back: the row taken off the card, and its words are never on the screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('the Reading card on the phone settings home lists the saved words, and they open from it', async () => {
  await app.goto('/settings')
  await app.see('Words you kept while reading')

  await app.press('Saved words')
  await app.see('You have not saved a word yet.')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
