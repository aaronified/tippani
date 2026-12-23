// A reader presses Re-verify on a list of performers nobody has looked up. One sentence says how many were not
// checked, their names are folded behind it, a button offers to fetch them, and the ways out of the window stay on
// the screen however long the names run.
//
// WHAT THIS GUARDS (issue 161). "66 skipped (no pinned id)", then "everything checked is already up to date" though
// nothing had been checked, then one identical line for every person, with the window's buttons screens further down
// and its ✕ scrolling away with them.
//
// THE WINDOW IS SHORT ON PURPOSE, 1280 by 500, so that ninety unfolded names are taller than it.
//
// SETUP KNOWS POST /movies with its field `title`, POST /movies/{id}/cast with `character` and `actor`, and GET of
// the same (reading a cast is what files the people). The server runs offline, so a fetch finds nothing new.
//
// THE MUTATIONS, built and run and put back, each reddening this journey: the line-per-item list and the old summary
// put back (the sentence); the "everything checked" note shown whenever nothing changed (the note); the names drawn
// unfolded (the fold); the Fetch button's press doing nothing (the lookup); and the card given no height of its own,
// so the whole of it scrolls (the ways out).

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({ viewport: { width: 1280, height: 500 } })

const PEOPLE = 90
const name = (i) => `Thistlewick Marrowby-Quillfeather ${String(i).padStart(3, '0')}`

beforeAll(async () => {
  const film = await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms' })
  for (let i = 1; i <= PEOPLE; i++) {
    await app.setup('POST', `/movies/${film.id}/cast`, { character: `Voice ${i}`, actor: name(i) })
  }
  await app.setup('GET', `/movies/${film.id}/cast`)
}, 120000)

it('a check that reached nobody says so once, and offers to fetch them', async () => {
  await app.goto('/')
  await app.press('Metadata')
  await app.press('People')
  await app.type('Search people in this library', 'Thistlewick')
  await app.press('Re-verify saved')

  await app.see(`${PEOPLE} people had nothing saved, so they were not checked.`)
  await app.gone('already up to date')
  await app.gone('fetch it from the People console first')
  await app.gone('approved change')
  const listed = `${name(1)}, ${name(2)}`
  await app.gone(listed)
  await app.press('Show names')
  await app.see(listed)
  expect(await app.inReach('Close', { every: true }), 'a way out of the window has left the screen').toBe(true)

  await app.press(`Fetch ${PEOPLE}`)
  await app.see(`nothing new for ${PEOPLE} people`)

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
