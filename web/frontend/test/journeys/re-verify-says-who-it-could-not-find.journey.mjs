// A reader re-verifies the saved people. One no source can be matched to is said as not found, and is not counted as
// up to date.
//
// WHAT THIS GUARDS (issue 184, W-205). The window said "1 checked · 0 with changes · 1 up to date" for a person
// nothing had been compared for.
//
// The install has a TMDB key, so the director is asked about, and the journeys run offline, so nothing answers.
//
// SETUP KNOWS: `PUT /admin/metadata-keys` with `tmdb_key`, `POST /movies` with `title` and `director`, and
// `POST /people/ensure` with `kind` and `name`.
//
// THE MUTATION, built, run and put back: the server answering "ok" for an unmatched person again: red, the window says
// everything checked is up to date and never names them.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const WHO = 'Oriel Thistlewick'

it('a person no source matched is said as not found, not as up to date', async () => {
  await app.setup('PUT', '/admin/metadata-keys', { tmdb_key: 'a-key-nothing-answers' })
  await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms', director: WHO })
  await app.setup('POST', '/people/ensure', { kind: 'director', name: WHO })
  await app.goto('/metadata/people')
  await app.type('Search people in this library', WHO)
  await app.press('Re-verify saved')
  await app.see(`No confident match was found for ${WHO}, so it was not checked.`)
  await app.gone('up to date')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
