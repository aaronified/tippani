// A highlight colour the reader has not renamed is called by the app's name for it, in the reader's language, in
// Search's filter panel and in the chooser for what goes in an anthology (#235, W-300).
//
// WHAT WAS WRONG. The server sends the slot's token when there is no name, so both printed "yellow", in Bengali too.
//
// The second case takes the purple slot, which the seeded library has nothing under.
//
// SETUP KNOWS: `POST /quotes` with `quote` and `color`, and `PUT /auth/me/preferences` with `locale`.
//
// THE MUTATIONS, built, run and put back: the token shown as the label again (red at "yellow"), and the panel handing
// the chip the translated label (red at "colour:Default" after the language changes).

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const YELLOW = 'A lantern is lit for whoever comes late'
const PURPLE = 'Sedge grows where the ledger ends'

it('a Bengali reader narrows by a colour under its Bengali name, and the chip follows the language', async () => {
  await app.setup('POST', '/quotes', { quote: YELLOW, color: 'yellow' })
  await app.setup('POST', '/quotes', { quote: PURPLE, color: 'purple' })
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })
  await app.goto('/search')
  await app.press('ফিল্টার')
  await app.see('মেটা')
  await app.gone('yellow')
  await app.press('সাধারণ')
  await app.press('হয়ে গেছে')
  await app.see('colour:সাধারণ')
  await app.see(YELLOW)
  await app.gone(PURPLE)

  await app.setup('PUT', '/auth/me/preferences', { locale: 'en' })
  await app.goto('/search')
  await app.see('colour:Default')
  await app.see(YELLOW)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the chooser for an anthology offers the colour under the same name', async () => {
  await app.goto('/anthologies')
  await app.press('New anthology')
  await app.type('Title', 'Plain ones')
  await app.press('What goes in it')
  await app.press('A colour')
  await app.type('A colour', 'Meta')
  await app.press('Save')
  await app.see('A colour: Meta')
  await app.press('Create')
  await app.press('Plain ones')
  await app.see(PURPLE)
  await app.gone(YELLOW)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
