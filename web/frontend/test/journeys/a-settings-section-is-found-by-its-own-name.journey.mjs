// A reader on a phone types the name of a Settings section into the box, and the
// section is there.
//
// WHY THIS EXISTS. "theme" once answered "Nothing in Settings matches", with a
// section called Theme: the search read the words on the cards and not the
// sections' own. The server indexes each section's name, so typing one offers the
// section itself.
//
// THE MUTATION, made red and put back: the section rows taken out of what a
// result can be drawn from.
//
// It knows the words on the screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('keeps the section whose name was typed, with its cards', async () => {
  await app.goto('/settings')
  await app.see('Look & language')

  await app.type('Search settings', 'connections')

  await app.gone('Look & language')
  await app.gone('Nothing matches')
  await app.press('Connections')
  await app.see('Grimmory')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
