// On a phone, the Theme card of the Settings page draws its three colour doors on
// one line.
//
// WHY THIS EXISTS (W-278). At 390px the third door, Accent, was alone on a second
// line.
//
// THE MUTATION, made red and put back: the door's gap and padding as they were.
//
// It knows the words on the screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('light, dark and accent stand side by side', async () => {
  await app.goto('/settings')
  await app.see('Language and font')
  const light = await app.edgesOf('The light ground')
  const dark = await app.edgesOf('The dark ground')
  const accent = await app.edgesOf('The accent')
  expect(dark.left, 'the dark door is under the light one').toBeGreaterThanOrEqual(light.right)
  expect(accent.left, 'the accent door has wrapped to a line of its own').toBeGreaterThanOrEqual(dark.right)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
