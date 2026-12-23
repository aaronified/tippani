// A reader opens Settings, finds the Fonts card, hands it a font file, answers the
// three questions it asks (family, style, weight, pre-answered from the file's name),
// and the font is listed under its own name. After a reload it is still there, because
// the server kept it and not the page; pressing Delete and confirming takes it away.
//
// WHAT A GO TEST CANNOT SEE: whether the card draws at all, whether the file picker is
// reachable by a name, whether the file's NAME turns into sensible answers, and whether
// the delete asks first. WHAT THE API TEST OWNS is the list, the replace and the
// isolation between readers; this is the one sentence a person would say.
//
// The fixture is a file with a font container's first four bytes and nothing else, which
// is all the server looks at. The browser cannot draw it, so the row falls back to the
// page's own face; the journey never asserts on how a family looks.
//
// Mutation, run before the commit: removing the `press('Save')` leaves the dialog open
// and the family never appears in the list, so the first `see('Italic')` fails.
//
// The delete question given no label of its own (its button back to "Confirm") reddens the second `press('Delete')`.
//
// It knows only the words on the screen. The setup calls no API.

import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()
const HERE = dirname(fileURLToPath(import.meta.url))
const FONT = join(HERE, 'fixture', 'assets', 'Fraunces-BoldItalic.woff2')

it('a reader uploads a font, sees it listed, still sees it after a reload, and deletes it', async () => {
  await app.goto('/settings')
  await app.press('Language and font')
  await app.see('Libron')
  await app.see('Atkinson Hyperlegible')
  await app.see('Literata')
  expect((await app.onScreen()).toLowerCase(), 'a font nobody added is listed').not.toContain('fraunces')

  await app.upload('Upload fonts', FONT)
  await app.see('Add Fraunces-BoldItalic.woff2')
  // The file's name answered the questions.
  expect(await app.valueOf('Family name')).toBe('Fraunces')
  await app.press('Save')

  await app.see('Italic · 700 · WOFF2')
  await app.see('Fraunces')

  await app.goto('/settings')
  await app.press('Language and font')
  await app.see('Italic · 700 · WOFF2')

  await app.press('Delete font')
  await app.see('Delete Fraunces?')
  await app.gone('Confirm')
  await app.press('Delete')
  await app.gone('Italic · 700 · WOFF2')
  await app.see('You have not added a font yet.')

  expect(await app.sideways(), 'the page slides sideways').toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
