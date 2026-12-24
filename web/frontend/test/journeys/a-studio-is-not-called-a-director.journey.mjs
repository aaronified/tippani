// A game's studio is called a studio wherever Search and Metadata name it, and a game is called a
// game.
//
// WHY THIS EXISTS. The record page said "Studio", and everywhere else said "director" about the same
// name (#180): Search listed studios under "Directors", the filters offered them as `director:`, a
// game with no studio was flagged "no director", and a game's quote opened on "Open film".
//
// THE MUTATIONS, each built, run red and put back:
//   (1) Search drawing every screen credit under Directors: no "Studios · 1".
//   (2) the vocabulary's `directors` keeping games: `director:` offers the studio.
//   (3) `studio` dropped from the server's facets: pressing the studio finds nothing.
//   (4) the quote window choosing between the book's verb and the film's: no "Open game".
//   (5) the quiz mark handed the film's word for every screen line: no "Skipped with its game".
//   (6) the Metadata row flagging `no director` for every medium: no "no studio" on the game's row.
//
// Its setup knows `POST /movies` with `title`, `media_type`, `director` and `release_year`, `POST
// /dialogues` with `movie_id` and `quote`, `POST /movies/bulk` with `ids` and `review`, and the
// `id` a movie answers with.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const GAME_LINE = 'The lamp went out at noon.'
const SKIPPED_LINE = 'The bell rang twice for the ferry.'

let made = null
const arranged = () => {
  made ??= (async () => {
    const film = await app.setup('POST', '/movies', { title: 'Tallow Nights', director: 'Quillon Vasse', release_year: 1998 })
    const game = await app.setup('POST', '/movies', { title: 'Tallow Quest', media_type: 'game', director: 'Ostrander Forge', release_year: 2015 })
    await app.setup('POST', '/movies', { title: 'Tallow Relay', media_type: 'game', release_year: 2019 })
    const skipped = await app.setup('POST', '/movies', { title: 'Ferry Bell', media_type: 'game', director: 'Ostrander Forge', release_year: 2020 })
    await app.setup('POST', '/dialogues', { movie_id: film.id, quote: 'The tide tables were wrong again.' })
    await app.setup('POST', '/dialogues', { movie_id: game.id, quote: GAME_LINE })
    await app.setup('POST', '/dialogues', { movie_id: skipped.id, quote: SKIPPED_LINE })
    await app.setup('POST', '/movies/bulk', { ids: [skipped.id], review: false })
  })()
  return made
}

const nothingThrew = () => expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])

it('Search lists a studio under Studios and a director under Directors', async () => {
  await arranged()
  await app.goto('/search')
  await app.type('Search', 'Ostrander')
  await app.see('Studios · 1')
  await app.gone('Directors ·')
  await app.type('Search', 'Quillon')
  await app.see('Directors · 1')
  await app.gone('Studios ·')
  nothingThrew()
})

// The filters run panel first: Search keeps its chips between visits, and each case takes its own off.
const clearChip = async () => {
  await app.type('Search', '')
  await app.pressKey('Backspace')
}

it('the Filters panel holds a studio once, under Studio', async () => {
  await arranged()
  await app.goto('/search')
  await app.type('Search', '')
  await app.pressKey('Escape')
  await app.press('Filters')
  await app.press('Ostrander Forge')
  await app.press('Done')
  await app.see('studio:Ostrander Forge')
  await app.gone('director:Ostrander Forge')
  await clearChip()
  await app.gone('studio:Ostrander Forge')
  nothingThrew()
})

it('the typed filters offer a studio as a studio', async () => {
  await arranged()
  await app.goto('/search')
  await app.type('Search', 'director:Quil')
  await app.see('director:Quillon Vasse')
  await app.type('Search', 'director:Ostr')
  await app.gone('director:Ostrander Forge')
  await app.type('Search', 'studio:Ostr')
  await app.press('studio:Ostrander Forge')
  await app.see('Tallow Quest')
  await app.gone('Tallow Nights')
  await clearChip()
  nothingThrew()
})

it('a line from a game opens on the game, and its quiz mark names the game', async () => {
  await arranged()
  await app.goto('/search')
  await app.type('Search', 'lamp')
  await app.press(GAME_LINE)
  await app.see('Open game')
  await app.gone('Open film')
  await app.pressKey('Escape')
  await app.goto('/search')
  await app.type('Search', 'ferry')
  await app.said(/(?=.*the bell rang twice)(?=.*skipped with its game)/i)
  nothingThrew()
})

it('Metadata says a game has no studio', async () => {
  await arranged()
  await app.goto('/metadata/works')
  await app.choose('Type', 'Games')
  await app.see('no studio')
  await app.gone('no director')
  nothingThrew()
})
