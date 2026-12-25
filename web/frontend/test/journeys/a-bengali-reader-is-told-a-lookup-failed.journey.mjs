// A Bengali reader re-verifies the saved people, then fetches one, while the
// source cannot be reached. Both say so in Bengali.
//
// WHY THIS EXISTS (W-282). The server writes its reason in English, and it was
// printed as it came in the middle of a Bengali sentence.
//
// The install has a TMDB key, so the director is asked about, and the journeys
// run offline, so nothing answers.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with `locale`, `PUT /admin/metadata-keys`
// with `tmdb_key`, `POST /movies` with `title` and `director`, and
// `POST /people/ensure` with `kind` and `name`.
//
// THE MUTATION, made red and put back: `inReadersWords` returning what it was given.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const WHO = 'Oriel Thistlewick'
const WHY = 'খোঁজা গেল না — একটু পরে আবার চেষ্টা করুন'

it('the reason a lookup failed is in the reader’s language', async () => {
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })
  await app.setup('PUT', '/admin/metadata-keys', { tmdb_key: 'a-key-nothing-answers' })
  await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms', director: WHO })
  await app.setup('POST', '/people/ensure', { kind: 'director', name: WHO })
  await app.goto('/metadata/people')
  await app.type('এই লাইব্রেরির মানুষ খুঁজুন', WHO)
  await app.press('সেভ করাগুলো আবার মিলিয়ে দেখুন')
  await app.see(`${WHO} মিলিয়ে দেখা গেল না: ${WHY}`)
  await app.gone('lookup failed')

  await app.goto('/metadata/people')
  await app.press(`${WHO}-এর ছবি ও লিংক আনুন`)
  await app.see(WHY)
  await app.gone('lookup failed')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
