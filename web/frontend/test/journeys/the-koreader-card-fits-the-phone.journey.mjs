// A reader on the smallest phone, with the type dial at its largest, opens Settings, Server and finds the KOReader card:
// pressing "Make a pairing code" and its other controls are on the screen and the page does not slide sideways.
//
// WHAT A DOM TEST CANNOT SEE: that a button whose label is kept at every width is wider than the card at 175% type. The first
// cut of the card was 34px too wide here and nothing but a measured page said so.
//
// Mutation, run before the commit: taking the wrap off the pairing-code button (the first cut) made `sideways` read 34.
//
// THE TYPE DIAL IS SET THROUGH THE API, as settings-that-fit-the-phone does: PUT /auth/me/preferences {sizeDisplay, sizeUi,
// sizeMono, sizeHand}.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('the KOReader card keeps its controls inside the screen at the largest type on the smallest phone', async () => {
  await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
  await app.page.setViewport({ width: 320, height: 720 })
  await app.goto('/settings/server')
  await app.see('Make a pairing code')
  await app.press('Make a pairing code')
  expect(await app.valueOf('Pairing code')).toMatch(/\S{4,}/)
  expect(await app.sideways(), 'the KOReader card slides sideways at 175% type').toBe(0)
  // THE LOG CARD BELOW PRINTS ADDRESSES AND PATHS THAT BREAK WHERE THEY CAN, so only the card's own words are asked about.
  const cut = (await app.splitWords()).filter((w) => /^(pairing|code|KOReader|address|Waiting|Heard|catalogue|Tippani|connection|paired|Check|again|Copy|Steps)$/i.test(w))
  expect(cut, 'a word of the card is cut in two by a line break').toEqual([])
})
