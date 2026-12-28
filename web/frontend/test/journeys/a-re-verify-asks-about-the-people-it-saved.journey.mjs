// A reader re-verifies the saved people on an install with no TMDB or IGDB key. A director and a studio saved with
// no works are found, and the window says nothing could be asked about them.
//
// WHAT THIS GUARDS (issue 187, W-208 and W-209). A saved person with no works was said to have "nothing saved", and a
// kind with no source set up was said to have "no confident match".
//
// SETUP KNOWS: `PUT /people` with `kind`, `name` and `bio`.
//
// THE MUTATIONS, built, run and put back: the record looked for under the role asked for only (red, "had nothing
// saved"), and the answer for an unset source dropped (red, "No confident match").

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('a saved person with no works is found, and an unset source is said', async () => {
  await app.setup('PUT', '/people', { kind: 'director', name: 'Oriel Thistlewick', bio: 'Made two films.' })
  await app.setup('PUT', '/people', { kind: 'studio', name: 'Ninefold Games', bio: 'Made one game.' })
  await app.goto('/metadata/people')
  await app.press('Re-verify saved')
  await app.see('Oriel Thistlewick was not checked: no source is set up for this kind. TMDB needs its key in Settings › Connections.')
  await app.see('Ninefold Games was not checked: no source is set up for this kind. IGDB needs its key in Settings › Connections.')
  await app.gone('No confident match')
  await app.gone('up to date')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
