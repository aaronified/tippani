// Search's filter panel and the anthology chooser list games beside films and shows, and their headings name all
// three (#233, W-298). They said "Film or show".
//
// SETUP KNOWS: `POST /movies` with `title` and `media_type`, `POST /dialogues` with `movie_id` and `quote`, and
// `PUT /auth/me/preferences` with `locale`.
//
// THE MUTATION, made red and put back: the heading's old words.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('the headings over a list with a game in it name games', async () => {
  const game = await app.setup('POST', '/movies', { title: 'Lanterns of Vell', media_type: 'game' })
  await app.setup('POST', '/dialogues', { movie_id: game.id, quote: 'The gate remembers you.' })
  await app.goto('/search')
  await app.press('Filters')
  await app.see('Film, show or game')

  await app.goto('/anthologies')
  await app.press('New anthology')
  await app.press('What goes in it')
  await app.see('A film, show or game')

  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })
  await app.goto('/search')
  await app.press('ফিল্টার')
  await app.see('সিনেমা, শো বা গেম')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
