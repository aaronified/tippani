// A reader fetches one person's photo and links while the source cannot be
// reached, and the row says the lookup failed.
//
// WHY THIS EXISTS (W-281). The supplier's silence was dropped on the way up, so
// the press ended with nothing said, as if there were nothing to find.
//
// The install has a TMDB key, so the director is asked about, and the journeys
// run offline, so nothing answers.
//
// SETUP KNOWS: `PUT /admin/metadata-keys` with `tmdb_key`, `POST /movies` with
// `title` and `director`, and `POST /people/ensure` with `kind` and `name`.
//
// THE MUTATION, made red and put back: `fetchPerson` saving an unanswered find as
// an answer again.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const WHO = 'Oriel Thistlewick'

it('one person whose source did not answer is said as a failed lookup', async () => {
  await app.setup('PUT', '/admin/metadata-keys', { tmdb_key: 'a-key-nothing-answers' })
  await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms', director: WHO })
  await app.setup('POST', '/people/ensure', { kind: 'director', name: WHO })
  await app.goto('/metadata/people')
  await app.press(`Fetch a photo and links for ${WHO}`)
  await app.see('lookup failed — try again in a moment')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
