// A reader signing in on a phone picks Bengali, and the label over the first box
// is drawn bigger than the English one was.
//
// WHY THIS EXISTS (W-291). A label's size is drawn for spaced Latin capitals.
// Bengali has no capitals and takes no spacing, so at the same size it was too
// small to read on a phone.
//
// THE MUTATION, made red and put back: the `.mono-label:where(:lang(bn))` rule
// removed, and the Bengali label is the size of the English one.
//
// It knows the words on the screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('a field label in Bengali is bigger than the same label in English', async () => {
  await app.goto('/profile')
  await app.press('Log out')
  await app.see('Username')
  const english = await app.textSize('Username')

  await app.choose('Choose a language', 'বাংলা · 100%')
  await app.see('ইউজারনেম')
  expect(await app.textSize('ইউজারনেম'), 'the Bengali label is as small as the English one').toBeGreaterThan(english)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
