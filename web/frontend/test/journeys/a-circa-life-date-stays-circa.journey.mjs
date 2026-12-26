// A reader changes a birth or death year that is only roughly known, and it is
// still "c." afterwards.
//
// WHAT THIS GUARDS (issue 261). Born and died have no box of their own for
// "about": the "c. " in front of the value is all there is. Editing "c. 1881" to
// "c. 1882" saved "1882", and the box opened on "1881" with the "c." already
// gone, so correcting only the year claimed a certainty nobody had.
//
// SETUP KNOWS POST /movies with `title`, POST /movies/{id}/cast with `character`
// and `actor`, GET of the same (reading a cast is what files the character
// records), and PUT /people with `kind`, `name`, `born` and `died`, which is how
// another client writes an estimate: the "c. " at the front of the value.
//
// THE MUTATIONS, built, run red and put back: the save dropping the "c. "
// (reddens both journeys), and the box's opening value dropping it (the same).

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const ACTOR = 'Ottilie Marne'
const CHARACTER = 'Brother Anselm'

beforeAll(async () => {
  const film = await app.setup('POST', '/movies', { title: 'Saltmarsh Vigil' })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: CHARACTER, actor: ACTOR })
  await app.setup('GET', `/movies/${film.id}/cast`)
  await app.setup('PUT', '/people', { kind: 'actor', name: ACTOR, born: 'c. 1881', died: 'c. 1950' })
})

it("a person's rough birth and death years are still rough after a change", async () => {
  await app.goto('/metadata/people')
  await app.type('Search people in this library', ACTOR)
  await app.press(ACTOR)
  await app.see('c. 1881')
  await app.see('c. 1950')

  await app.press('Born')
  expect(await app.valueOf('Born')).toBe('1881')
  expect(await app.chosen('Circa'), 'the field opened without the estimate').toBe(true)
  await app.type('Born', '1882')
  await app.press('Save')
  await app.see('c. 1882')

  // The second date keeps its estimate too.
  await app.press('Died')
  expect(await app.valueOf('Died')).toBe('1950')
  expect(await app.chosen('Circa'), 'the field opened without the estimate').toBe(true)
  await app.type('Died', '1951')
  await app.press('Save')
  await app.see('c. 1951')
  // The first change is still there after the second.
  await app.see('c. 1882')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a character born about some year BCE is shown and reopened that way', async () => {
  await app.goto('/metadata/characters')
  await app.type('Search characters in this library', CHARACTER)
  await app.press(CHARACTER)
  await app.see('This character')

  await app.press('Born')
  await app.type('Born', '384')
  await app.press('BCE')
  await app.press('Circa')
  await app.press('Save')
  await app.see('c. 384 BCE')

  await app.press('Born')
  expect(await app.valueOf('Born')).toBe('384')
  expect(await app.chosen('BCE'), 'the field opened without the era').toBe(true)
  expect(await app.chosen('Circa'), 'the field opened without the estimate').toBe(true)
  await app.type('Born', '383')
  await app.press('Save')
  await app.see('c. 383 BCE')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
