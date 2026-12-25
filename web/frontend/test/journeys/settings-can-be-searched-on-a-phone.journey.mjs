// A reader on a phone types a word to find a setting. A phone draws no search field in the top bar, so Settings
// brings its own box (#218, W-269).
//
// WHAT WAS WRONG. The filter was handed the top bar's words only, so on a phone there was nowhere to type them.
//
// THE MUTATION, built, run and put back: the box taken off the page, and there is nothing to type into.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('a word typed on a phone narrows Settings to what answers it', async () => {
  await app.goto('/settings')
  await app.see('Language and font')

  await app.type('Search settings', 'zzqx')
  await app.see('Nothing in Settings matches')

  await app.type('Search settings', 'update')
  await app.see('Update now')
  await app.gone('Nothing in Settings matches')
  await app.gone('Language and font')
  await app.gone('Colours')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
