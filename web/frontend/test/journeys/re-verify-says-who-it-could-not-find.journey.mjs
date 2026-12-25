// A reader re-verifies the saved people. One whose source could not be reached is said as not checked, and is not
// counted as up to date.
//
// WHAT THIS GUARDS (issue 184, W-205). The window said "1 checked · 0 with changes · 1 up to date" for a person
// nothing had been compared for. AND (issue 189, W-215) with the network failing it said "No confident match was
// found", though nobody had answered.
//
// The install has a TMDB key, so the director is asked about, and the journeys run offline, so nothing answers.
//
// SETUP KNOWS: `PUT /admin/metadata-keys` with `tmdb_key`, `POST /movies` with `title` and `director`, and
// `POST /people/ensure` with `kind` and `name`.
//
// THE MUTATIONS, built, run and put back: the server answering "ok" for an unmatched person again: red, the window says
// everything checked is up to date and never names them; and the failed ask swallowed again: red, the window says no
// match was found.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const WHO = 'Oriel Thistlewick'

it('a person whose source did not answer is said as not checked, not as up to date', async () => {
  await app.setup('PUT', '/admin/metadata-keys', { tmdb_key: 'a-key-nothing-answers' })
  await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms', director: WHO })
  await app.setup('POST', '/people/ensure', { kind: 'director', name: WHO })
  await app.goto('/metadata/people')
  await app.type('Search people in this library', WHO)
  await app.press('Re-verify saved')
  await app.see(`${WHO} could not be checked: lookup failed — try again in a moment`)
  await app.gone('No confident match')
  await app.gone('up to date')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
