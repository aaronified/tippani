// A reader has chosen dark, a sepia light ground and an olive accent, then presses Reset section on Theme. The switch and
// the three colour doors on the screen they are standing on must show what a new account wears, and the next thing they
// press must not bring the old choices back.
//
// WHY A JOURNEY. The reset reaches the screen through three pieces: the settings screen clears the stored choices, the
// app applies what is left to the page, and the controls draw what is applied. Each was right on its own while the
// controls went on showing the old choice until a reload.
//
// NO RELOAD BEFORE THE FIRST CHECKS, because a reload is what hid it: a freshly drawn screen was always right.
//
// THE MUTATION. Give Appearance in Settings.jsx its own copy of the applied theme again (`useState(getResolvedTheme)` in
// place of the subscription) and this goes red at `chosen('Match system')`.
//
// It ends on a second Reset section, so the fixture is left as it was found. It knows only the words on the screen.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const resetTheme = async () => {
  await app.press('Reset section')
  await app.press('Reset it')
}

it('a section reset shows on the controls at once and stays reset', async () => {
  await app.goto('/settings')
  await app.press('Look & language')

  await app.press('Dark')
  await app.press('The light ground')
  await app.press('Sepia')
  await app.press('The accent')
  await app.press('Olive')
  await app.press('Hide the options')
  expect(await app.chosen('Dark'), 'the pressed mode should be the chosen one').toBe(true)

  await resetTheme()

  expect(await app.chosen('Match system'), 'the switch still shows the old mode').toBe(true)
  expect(await app.chosen('Dark'), 'the switch still shows the old mode').toBe(false)
  await app.said('The light ground — Cream')
  await app.said('The accent — Terracotta')

  // One more choice. What it saves is what the controls hold, so a stale one would save the old choices with it.
  await app.press('The accent')
  await app.press('Slate')
  await app.goto('/settings')
  await app.press('Look & language')
  expect(await app.chosen('Match system'), 'the old mode was saved back').toBe(true)
  await app.said('The light ground — Cream')
  await app.said('The accent — Slate: changed')

  await resetTheme()
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
