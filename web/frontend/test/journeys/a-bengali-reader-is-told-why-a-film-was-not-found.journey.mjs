// A Bengali reader looks up a film the library holds while no film source has a key, and searches for a show to add
// while the sources cannot be reached. Each says so in Bengali, and the show search says শো, not সিনেমা.
//
// WHY THIS EXISTS (W-312). The missing-key sentence printed in the server's English, and a failed show search said a
// film had not been found.
//
// The journeys run offline, so nothing answers.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with `locale`, `POST /movies` with `title` (answering `id`, opened at
// /movies/{id}), and `PUT /admin/metadata-keys` with `tmdb_key`.
//
// THE MUTATIONS, made red and put back: the missing-key sentence taken out of the ones the web says in the reader's
// language; the server answering a show search with the film's sentence.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('a film with no source to ask and a show that was not reached say so in Bengali', async () => {
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })
  const film = await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms' })
  await app.goto(`/movies/${film.id}`)
  await app.press('এই স্ক্রিনে যা যা করা যায়')
  await app.press('খুঁটিনাটি')
  await app.press('মেটাডেটা আনুন')
  await app.see('সিনেমা বা শো-র কোনও উৎস বসানো নেই')
  await app.gone('source is configured')

  await app.setup('PUT', '/admin/metadata-keys', { tmdb_key: 'a-key-nothing-answers' })
  await app.goto('/library')
  await app.press('যোগ করুন বা তুলে রাখুন')
  await app.type('বই, সিনেমা, শো আর গেমের মধ্যে খুঁজুন…', 'Quillfeather Harbour')
  await app.press('Quillfeather Harbour')
  await app.press('শো')
  await app.type('শো-র নাম', 'Quillfeather Harbour')
  await app.press('খুঁজুন')
  await app.see('শো খোঁজা গেল না')
  await app.gone('সিনেমা খোঁজা গেল না')
  await app.gone('lookup failed')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
