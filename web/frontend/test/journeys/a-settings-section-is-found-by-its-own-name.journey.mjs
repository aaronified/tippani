// A reader on a phone types the name of a Settings section into the box, and the
// section is there.
//
// WHY THIS EXISTS. "theme" answered "Nothing in Settings matches", with a section
// called Theme: the search read the words on the cards and not the sections' own.
//
// THE MUTATION, made red and put back: a section's name taken out of what the
// search reads.
//
// It knows the words on the screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('keeps the section whose name was typed, with its cards', async () => {
  await app.goto('/settings')
  await app.see('Language and font')

  await app.type('Search settings', 'theme')

  await app.gone('Language and font')
  await app.gone('Nothing in Settings matches')
  await app.press('Theme')
  await app.see('Which one you see')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
