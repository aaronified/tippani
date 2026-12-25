// A reader who reads the app in Bengali is told in Bengali which medium a work is: on a show's
// poster, on each row of the Add picker, and beside a title in Search.
//
// WHY THIS EXISTS. The poster said "SHOW" and the picker said "BOOK", "FILM", "SHOW" or "GAME",
// all in English, in the middle of a Bengali screen (#178). Search spoke Bengali and called a game
// a film.
//
// EVERY ASSERTION IS A PRESS ON A NAME THAT HOLDS THE WORD, so a control still saying it in
// English, or saying another medium's, is a control the reader cannot find.
//
// THE MUTATIONS, each built, run red and put back:
//   (1) the poster printing the word SHOW itself: no control is named "শো Tallow Watch".
//   (2) `workFromMovie` handing every screen work the film's word: no row is named for the show.
//   (3) `workFromBook` handing a book the film's word: no row is named for the book.
//   (4) Search choosing only between the show's word and the film's: no "Tallow Quest গেম".
//   (5) Search printing the medium's word against the title with no space: no "Tallow Quest গেম".
//
// Its setup knows `POST /books` with `title` and `author`, `POST /movies` with `title`,
// `media_type` and `release_year`, `POST /dialogues` with `movie_id` and `quote`, the `id` a
// movie answers with, and `PUT /auth/me/preferences` with `locale`.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const SHOW_LINE = 'The tide tables were wrong again.'
// No "Quest" in it, so Search for "Quest" cannot print it and only the game's own page can.
const GAME_LINE = 'The lamp went out at noon.'

let made = null
const arranged = () => {
  made ??= (async () => {
    await app.setup('POST', '/books', { title: 'Tallow Ledger', author: 'Ada Marsh' })
    for (const [title, media_type, release_year] of [['Tallow Nights', 'movie', 1998], ['Tallow Watch', 'show', 2004], ['Tallow Quest', 'game', 2015]]) {
      const work = await app.setup('POST', '/movies', { title, media_type, release_year })
      if (media_type === 'show') await app.setup('POST', '/dialogues', { movie_id: work.id, quote: SHOW_LINE })
      if (media_type === 'game') await app.setup('POST', '/dialogues', { movie_id: work.id, quote: GAME_LINE })
    }
    await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })
  })()
  return made
}

it('the poster of a show says it is a show', async () => {
  await arranged()
  await app.goto('/catalogue')
  await app.press('শো Tallow Watch')
  await app.see(SHOW_LINE)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})

it('the Add picker says what each work is', async () => {
  await arranged()
  for (const [title, row] of [
    ['Tallow Ledger', 'Tallow Ledger · Ada Marsh বই'],
    ['Tallow Nights', 'Tallow Nights · 1998 সিনেমা'],
    ['Tallow Watch', 'Tallow Watch · 2004 শো'],
    ['Tallow Quest', 'Tallow Quest · 2015 গেম'],
  ]) {
    await app.goto('/')
    await app.press('যোগ করুন বা তুলে রাখুন')
    await app.type('বই, সিনেমা, শো আর গেমের মধ্যে খুঁজুন', title)
    await app.press(row)
    // The form for that work: it takes its name from the work that was picked.
    await app.see(title)
  }
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})

it('Search says a game is a game', async () => {
  await arranged()
  await app.goto('/search')
  await app.type('খোঁজ', 'Quest')
  // The name Chrome reads, which is what a screen reader says: two words, not one (#208).
  await app.press('Tallow Quest গেম')
  await app.see(GAME_LINE)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
