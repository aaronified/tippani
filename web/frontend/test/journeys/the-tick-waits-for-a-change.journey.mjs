// The ✓ in the head of a form is greyed until there is something to write, and
// stays pressable where it is the way out of a screen whose rows save
// themselves.
//
// THE MUTATIONS, made red and put back: the grey taken off a resting tick; the
// "done" mark taken off the Details panel; a saved word's dialog no longer told
// what changed.
//
// EXCEPTION, DECLARED: whether a button is greyed is read from how faint the
// browser draws it, since the words on the screen are the same either way.
//
// Its setup knows `POST /movies` and `POST /movies/{id}/cast`, with `title`,
// `character` and `actor`, `GET /movies/{id}/cast`, and `POST /saved-words` with
// `language` and `word`.

import { expect, it } from 'vitest'

import { DESKTOP, PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

// The last one drawn is the one on top.
async function greyed(name) {
  const buttons = await app.page.$$(`::-p-aria([name="${name}"][role="button"])`)
  if (!buttons.length) return 'no such button'
  return buttons.at(-1).evaluate((b) => Number(getComputedStyle(b).opacity) < 1)
}

let filmId

it('greys a person’s Born tick until the date differs', async () => {
  const film = await app.setup('POST', '/movies', { title: 'Saltmarsh Vigil' })
  filmId = film.id
  await app.setup('POST', `/movies/${film.id}/cast`, { character: 'Brother Anselm', actor: 'Ottilie Marne' })
  await app.setup('GET', `/movies/${film.id}/cast`)
  await app.goto('/metadata/people')
  await app.type('Search…', 'Ottilie')
  await app.press('Ottilie Marne')
  await app.press('Born')
  await app.see('Circa')

  await expect.poll(() => greyed('Save'), { message: 'nothing is typed' }).toBe(true)
  await app.type('Born', '1901')
  await expect.poll(() => greyed('Save'), { message: 'a year is typed' }).toBe(false)
  await app.type('Born', '')
  await expect.poll(() => greyed('Save'), { message: 'the year is taken out again' }).toBe(true)
})

it('greys the tick on what goes in a new anthology until something is chosen', async () => {
  await app.goto('/anthologies')
  await app.press('New anthology')
  await app.press('What goes in it')
  await app.see('Everything in the library')

  await expect.poll(() => greyed('Save'), { message: 'nothing is chosen' }).toBe(true)
  await app.press('My favourites')
  await expect.poll(() => greyed('Save'), { message: 'a source is chosen' }).toBe(false)
})

it('leaves the Details tick pressable, which closes the panel', async () => {
  await app.page.setViewport(DESKTOP)
  await app.goto(`/catalogue/${filmId}`)
  await app.press('Details')
  await app.see('Brother Anselm')

  await expect.poll(() => greyed('Save'), { message: 'the way out is greyed' }).toBe(false)
  await app.press('Save')
  await app.gone('Brother Anselm')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('greys a saved word’s note tick until the note differs', async () => {
  await app.page.setViewport(PHONE)
  await app.setup('POST', '/saved-words', { language: 'en', word: 'gloaming' })
  await app.goto('/settings')
  await app.press('Language and font')
  await app.press('Edit note for gloaming')

  await expect.poll(() => greyed('Save'), { message: 'nothing is written' }).toBe(true)
  await app.type('Note', 'the light going')
  await expect.poll(() => greyed('Save'), { message: 'a note is written' }).toBe(false)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
