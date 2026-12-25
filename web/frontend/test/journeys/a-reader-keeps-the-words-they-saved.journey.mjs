// A reader saved two words in the app's ebook reader, in two languages. They open Settings, Language and font, find the
// Saved words card, see each word under its language, write a note on one, still see it after a reload, and delete the
// other after the app asks.
//
// WHAT A GO TEST CANNOT SEE: whether the card draws, whether the words are grouped by their language on the screen,
// whether the note's form is reachable by a name, and whether the delete asks first. WHAT THE API TEST OWNS is the
// upsert, the isolation between readers and the backup; this is the one sentence a person would say.
//
// Mutation, run before the commit: removing `press('Save')` leaves the dialog open and the note never reaches the list,
// so the second `see('wandering far')` fails; removing the second `press('Delete')` leaves the word listed,
// so `gone('flâner')` fails. The delete question given no label of its own (its button back to "Confirm") reddens that press.
// Heading the groups with the stored tag again reddens `said(/^English$/)` (#168, W-061: the card said "EN").
//
// THE WORDS ARE SAVED THROUGH THE API, as the phone saves them: the app is what writes them, the web page only lists them.
// Setup knows the address /saved-words and its fields language and word.
//
// THE SPACE ABOVE A HEADING has no word, so it is measured where it is drawn: from the buttons of the last English word to
// the word "French", against the space between two English words. Removing the margin on the groups in the card reddens it.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('a reader sees the words saved on their phone by language, adds a note, and deletes one', async () => {
  await app.setup('POST', '/saved-words', { language: 'en', word: 'peregrination' })
  await app.setup('POST', '/saved-words', { language: 'fr', word: 'flâner' })
  await app.setup('POST', '/saved-words', { language: 'en-US', word: 'gloaming' })

  await app.goto('/settings')
  await app.press('Language and font')
  await app.see('Saved words')
  await app.see('peregrination')
  await app.see('flâner')
  expect(await app.onScreen()).not.toContain('You have not saved a word yet.')

  // Each language under its name, and one heading for a language however the dictionary tagged it.
  await app.said(/^English$/)
  await app.said(/^French$/)
  expect((await app.onScreen()).toLowerCase(), 'a tag is printed as a heading').not.toContain('en-us')

  // A heading stands at least as far from the word above it as that word stands from the one before.
  const air = await app.page.evaluate(() => {
    const box = (name) => document.querySelector(`[aria-label="${name}"]`).getBoundingClientRect()
    const heading = [...document.querySelectorAll('[aria-label="French"] *')].find((e) => e.innerText.trim().toLowerCase() === 'french')
    const words = document.createRange()
    words.selectNodeContents(heading)
    return {
      betweenWords: box('peregrination').top - box('gloaming').bottom,
      aboveHeading: words.getBoundingClientRect().top - box('Delete word peregrination').bottom,
    }
  })
  expect(air.aboveHeading, 'the French heading sits tight against the buttons above it').toBeGreaterThanOrEqual(air.betweenWords)

  await app.press('Edit note for peregrination')
  await app.type('Note', 'wandering far')
  await app.press('Save')
  await app.see('wandering far')

  await app.goto('/settings')
  await app.press('Language and font')
  await app.see('wandering far')

  await app.press('Delete word flâner')
  await app.see('Delete flâner?')
  await app.gone('Confirm')
  await app.press('Delete')
  await app.gone('flâner')
  await app.see('peregrination')

  expect(await app.sideways(), 'the page slides sideways').toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
