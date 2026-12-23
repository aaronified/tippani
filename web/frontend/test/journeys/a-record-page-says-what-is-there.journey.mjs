// A reader opens the pages of an actor, a character, a game studio and a name
// with nothing on it, and each says what is there, once, in plain words.
//
// WHAT THIS GUARDS (issue 159). One film drawn and counted twice for an actor
// with two parts in it; a game studio headed "director" and "the company"; a
// delete question saying nothing credits a person whom the row behind it shows
// on a film; an empty Works block; "Remove from all works · One work at a time";
// and four phrases for a value nobody has filled in.
//
// SETUP KNOWS POST /movies with its fields `title`, `media_type` and `director`,
// POST /movies/{id}/cast with `character` and `actor`, GET of the same (reading a
// cast is what files the character records), POST /people/ensure with `kind` and
// `name`, and the `id` POST /movies answers with: a work opened at /movies/{id}.
//
// THE MUTATIONS, built and run and put back, each reddening the journey named:
// the person strip back to one tile a row (the actor); the crumb reading the
// credit's role instead of its kind, and the People list passing the credit's
// role on (the studio, each alone); the delete question back to the one sentence
// (the delete); the Works block drawn whatever it holds (the name with nothing);
// the old Remove row strings, and the character strip back to one tile a cast row
// (the character, each alone); and either question asked as a popup again (the
// actor's and the character's covers); and the film row of either list doing
// nothing (the film opened from the list).

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const ACTOR = 'Marta Quell'

beforeAll(async () => {
  const film = await app.setup('POST', '/movies', { title: 'Harbour Lights' })
  for (const [character, actor] of [['Ilse Varn', ACTOR], ['The Keeper', ACTOR], ['Ilse Varn', 'Piet Arden']]) {
    await app.setup('POST', `/movies/${film.id}/cast`, { character, actor })
  }
  await app.setup('GET', `/movies/${film.id}/cast`)
  await app.setup('POST', '/people/ensure', { kind: 'author', name: 'Orla Nothingyet' })
})

// The People list, narrowed to one name, as a reader finds one.
async function findPerson(name) {
  await app.goto('/')
  await app.press('Metadata')
  await app.press('People')
  await app.type('Search people in this library', name)
  await app.see(name)
}

it('an actor with two parts in one film is shown that film once, with both', async () => {
  await findPerson(ACTOR)
  await app.press(ACTOR)
  await app.see('This person')

  await app.see('actor · 1 work')
  await app.see('Works · 1')
  await app.see('Ilse Varn · The Keeper')
  // One phrase for what nobody has filled in, and plain words over the rows.
  await app.see('not set')
  await app.gone('not said')
  await app.see('Changes here apply to every work')

  // The one cover still leads to both parts: it asks which, and the answer opens.
  await app.press('Harbour Lights Ilse Varn · The Keeper')
  await app.see('They have more than one role in this')
  await app.press('The Keeper the character, as this work has them')
  // Only a character seen from inside one work has this row.
  await app.see('Who they are here')

  expect(await app.sideways(), 'the page slides sideways').toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the delete question says what happens to the films the person is in', async () => {
  await findPerson(ACTOR)
  await app.press(`Delete ${ACTOR}`)
  await app.see('Their name stays in the cast of 1 work')
  await app.gone('Nothing credits them')
  await app.press('Cancel')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it("a character's page counts a film once and its remove row says what it does", async () => {
  await app.goto('/')
  await app.press('Metadata')
  await app.press('Characters')
  await app.type('Search characters in this library', 'Ilse Varn')
  await app.press('Ilse Varn')

  await app.see('This character')
  await app.see('in 1 work')
  await app.see('No other spellings')
  await app.see('Pick which work to remove the character from')
  await app.gone('One work at a time')
  await app.press('Remove from works Pick which work to remove the character from')
  await app.see('remove from this work')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it("a character's film opens the character as that film has them", async () => {
  await app.goto('/')
  await app.press('Metadata')
  await app.press('Characters')
  await app.type('Search characters in this library', 'Ilse Varn')
  await app.press('Ilse Varn')
  await app.see('This character')

  // One cover for the film, and both performers of the part behind it.
  await app.press('Harbour Lights Ilse Varn')
  await app.see('Which do you want?')
  await app.see('Marta Quell')
  await app.see('Piet Arden')
  await app.press('Ilse Varn this character, as this work has them')
  await app.see('Who they are here')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the same list opens the film itself, from either page', async () => {
  const own = "Harbour Lights the work's own page"
  await findPerson(ACTOR)
  await app.press(ACTOR)
  await app.press('Harbour Lights Ilse Varn · The Keeper')
  await app.press(own)
  await app.gone('Which do you want?')
  await app.gone('This person')
  await app.see('no quotes yet')

  await app.goto('/')
  await app.press('Metadata')
  await app.press('Characters')
  await app.type('Search characters in this library', 'Ilse Varn')
  await app.press('Ilse Varn')
  await app.press('Harbour Lights Ilse Varn')
  await app.press(own)
  await app.gone('Which do you want?')
  await app.gone('This character')
  await app.see('no quotes yet')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it("a game's studio is called a studio on its page and in the People list", async () => {
  const game = await app.setup('POST', '/movies', { title: 'Marram Field', media_type: 'game', director: 'Netherfield Works' })
  await app.goto(`/movies/${game.id}`)
  await app.press('Netherfield Works')

  await app.see('The studio')
  await app.see('studio · 1 work')
  await app.see('This studio')
  await app.see('Merge with another studio')
  await app.gone('director')
  await app.gone('The company')

  // The list's own Studios filter finds it, which it did not while the list
  // called it a director.
  await findPerson('Netherfield Works')
  await app.choose('Roles', 'Studios')
  await app.see('Netherfield Works')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a name with nothing on it has no empty Works block', async () => {
  await findPerson('Orla Nothingyet')
  await app.press('Orla Nothingyet')
  await app.see('This person')
  await app.see('0 works')
  await app.gone('Works · 0')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
