// A reader presses "Cast from TheTVDB" on a film that has no TheTVDB id, with no TheTVDB key saved, and then with one
// saved on a server that is kept offline: each time the screen says what stopped it (W-330).
//
// WHAT THE SETUP KNOWS, DECLARED: `POST /movies` with `title`, `media_type` and `release_year` adds a film and answers
// its `id`; `PUT /admin/metadata-keys` saves `tmdb_key` and `tvdb_key`; `/movies/{id}` is the film's own address. The
// journeys' binary has no key built into it.

import { expect, it } from 'vitest'
import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

let film

async function castFromTheTVDB() {
  film ??= await app.setup('POST', '/movies', { title: 'Lantern Street', media_type: 'movie', release_year: 2004 })
  await app.goto(`/movies/${film.id}`)
  await app.press('Everything this screen can do')
  await app.press('Details')
  await app.press('Fetch metadata')
  await app.press('Cast from TheTVDB')
}

it('with only a TMDB key, it says there is no TheTVDB key', async () => {
  await app.setup('PUT', '/admin/metadata-keys', { tmdb_key: 'a-tmdb-key' })
  await castFromTheTVDB()
  await app.see('no TheTVDB key configured')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('with a TheTVDB key that cannot be used offline, it says TheTVDB was not reached', async () => {
  await app.setup('PUT', '/admin/metadata-keys', { tvdb_key: 'a-tvdb-key' })
  await castFromTheTVDB()
  await app.see('Could not reach TheTVDB: the server is set to stay offline')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
