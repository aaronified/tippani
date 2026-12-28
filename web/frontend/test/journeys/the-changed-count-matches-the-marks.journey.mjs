// A reader on a phone changes the look one setting at a time, and the number of
// changes Settings reports is the number of settings it marks.
//
// WHAT WAS WRONG (#168, W-156). Picking any one colour saved all of them, so a
// ground nobody had touched was counted: the screen said 3 changed over one dot.
// And the colour names started small beside grounds that start capital (W-158).
//
// THE MARK IS SAID, not only drawn: each dot's name ends ": changed", which is what
// this reads. A colour door with no dot is named without it.
//
// THE MUTATIONS, run:
//   (1) Take the colour grounds out of the client's defaults — red at
//       `see('1 changed')`: picking Dark saves both grounds and they are counted.
//   (2) Name the colour doors without their ": changed" — red at
//       `said('The accent — Ochre: changed')`.
//   (3) Put "ochre" and "release line" back in lower case — red at
//       `said(/^Ochre$/)` and `said(/^Release line$/)`.
//
// It knows only the words on the screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('the changed count is the number of marked settings', async () => {
  await app.goto('/settings')

  await app.press('Dark')
  await app.see('1 changed')
  await app.said('Light or dark: changed')

  await app.press('The accent')
  await app.said(/^Ochre$/)
  await app.press('Ochre')
  await app.press('Hide the options')
  await app.see('2 changed')
  await app.said('The accent — Ochre: changed')
  // The two grounds nobody touched carry no mark and are not in the count.
  await app.said('The light ground — Cream')
  await app.said('The dark ground — Night')

  await app.press('The light ground')
  await app.press('Sepia')
  await app.see('3 changed')
  await app.said('The light ground — Sepia: changed')
  // Choosing the shipped ground by hand is not a change.
  await app.press('Cream')
  await app.see('2 changed')
  await app.said('The light ground — Cream')

  // And it is what the server kept, not only what the screen remembers.
  await app.goto('/settings')
  await app.see('2 changed')
  await app.said('The accent — Ochre: changed')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the release line and its two choices start with a capital', async () => {
  await app.goto('/settings')
  await app.press('Updates & logs')
  await app.press('Check for updates')
  await app.said(/^Release line$/)
  await app.said(/^Stable$/)
  await app.said(/^Pre-release$/)

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
