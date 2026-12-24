// A reader searches for a line from a film and sees the character's face beside it; they search
// the actor's name and the same line, listed under the actor, wears no character art.
//
// WHY THIS EXISTS (#195, W-224). Every result section drew a film's line with the list index where
// the choice of face belonged, so the character's picture the reader had chosen was never drawn in
// search.
//
// DECLARED EXCEPTION: `app.page` COUNTS the pictures actually drawn inside the line's own button,
// because a face has no words: a role with no picture is drawn as initials, which every name and
// sentence reads the same as a photograph. Only the character is given a picture here and the actor
// none, so one picture is the character's face and none is the actor's.
//
// SETUP KNOWS: `POST /movies` with `title`, `POST /movies/{id}/cast` with `character` and `actor`,
// `POST /dialogues` with `movie_id`, `quote`, `character` and `actor`, and the `id` a movie answers
// with.
//
// THE MUTATIONS, each built, run red and put back: the search handing a line's face to whatever
// `.map` passes it again (the first case); the Actors section asking for the character's face
// (the second).

import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()
const PICTURE = join(dirname(fileURLToPath(import.meta.url)), 'fixture', 'assets', 'work-3.png')
const LINE = 'Keep the lantern low and the door shut.'

// How many pictures are drawn beside the line, once the ones asked for have arrived.
const faces = () => app.page.evaluate(async (line) => {
  const hit = [...document.querySelectorAll('button')].find((b) => b.innerText.includes(line.split(' lantern')[1].trim()))
  if (!hit) return null
  for (const i of hit.querySelectorAll('img')) {
    i.scrollIntoView({ block: 'center' })
    await i.decode().catch(() => {})
  }
  return [...hit.querySelectorAll('img')].filter((i) => i.complete && i.naturalWidth > 0).length
}, LINE)

beforeAll(async () => {
  const film = await app.setup('POST', '/movies', { title: 'Harbour Lights' })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: 'The Keeper', actor: 'Marta Quell' })
  await app.setup('POST', '/dialogues', { movie_id: film.id, quote: LINE, character: 'The Keeper', actor: 'Marta Quell' })
})

it('a line found by its words wears the character’s face', async () => {
  await app.goto('/metadata/characters')
  await app.press('The Keeper')
  await app.upload('Upload', PICTURE)
  await app.see('Adjust portrait')
  await app.press('Show it all')
  await app.press('Save')
  await app.gone('Adjust portrait')

  await app.goto('/search')
  await app.type('Search', 'lantern')
  await app.see('door shut')
  await expect.poll(faces, { timeout: 8000, message: 'the character’s picture is not beside the line' }).toBe(1)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the same line found by its actor’s name does not', async () => {
  await app.goto('/search')
  await app.type('Search', 'Marta')
  await app.see('Actors')
  await app.see('door shut')
  expect(await faces(), 'the character’s art is drawn under Actors').toBe(0)
})
