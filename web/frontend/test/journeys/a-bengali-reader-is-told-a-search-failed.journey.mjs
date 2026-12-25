// A Bengali reader searches for a book, a film and a game to add while the sources
// cannot be reached. Each says so in Bengali.
//
// WHY THIS EXISTS (W-308). The server writes its reason in English, and the three
// searches on the add screen printed it as it came.
//
// The journeys run offline, so nothing answers. The install has a TMDB key and an
// IGDB pair, so the film and the game are asked about rather than refused for want
// of a key.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with `locale`, and
// `PUT /admin/metadata-keys` with `tmdb_key`, `igdb_client_id` and `igdb_secret`.
//
// THE MUTATION, made red and put back: the three sentences taken out of the ones
// the web says in the reader's language.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const TITLE = 'Quillfeather Harbour'

it('a search that reached nothing says so in the reader’s language', async () => {
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })
  await app.setup('PUT', '/admin/metadata-keys', { tmdb_key: 'a-key-nothing-answers', igdb_client_id: 'nobody', igdb_secret: 'nothing' })
  await app.goto('/library')
  await app.press('যোগ করুন বা তুলে রাখুন')
  await app.type('বই, সিনেমা, শো আর গেমের মধ্যে খুঁজুন…', TITLE)
  await app.press(TITLE)

  for (const [kind, box, said] of [
    ['বই', 'ISBN বা বইয়ের নাম', 'বই খোঁজা গেল না'],
    ['সিনেমা', 'সিনেমার নাম', 'সিনেমা খোঁজা গেল না'],
    ['গেম', 'গেমের নাম', 'গেম খোঁজা গেল না'],
  ]) {
    await app.press(kind)
    await app.type(box, TITLE)
    await app.press('খুঁজুন')
    await app.see(said)
    await app.gone('lookup failed')
  }
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
