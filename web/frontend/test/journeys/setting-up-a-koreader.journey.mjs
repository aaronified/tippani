// A reader opens Settings, Server, finds the KOReader card, makes a pairing code and gets one to type into the device. They
// pair the device (here a second client does what KOReader's plugin does), come back, press Check again, and the card now
// names the device and ticks the first two steps. Before that press it says the steps are still waiting.
//
// WHAT A GO TEST CANNOT SEE: whether the card is on the Server screen at all, whether the button makes a code a person can read
// off the screen, and whether the steps tick from what the server heard and not from what the page assumes. WHAT THE API TEST
// OWNS is the claim, the credential and the step flags; this is the one sentence a person would say.
//
// Mutation, run before the commit: removing `press('Check again')` leaves the card on its first answer, so `see('Kobo Libra')`
// fails; removing `press('Make a pairing code')` leaves no code, so `press('Copy Pairing code')` has nothing to find;
// removing that press leaves the clipboard without the code, so the claim has nothing to send. Against the card as it was
// (#157), the numbered list does not match and there is no Copy beside the code.
//
// THE CLIPBOARD IS READ through the page's own `navigator.clipboard` (permission overridden), as the system-logs journey
// does: what a copy button promises is what lands there, and a toast is only the app saying so.
//
// THE DEVICE IS PAIRED THROUGH THE API, as KOReader's plugin pairs it. Setup knows the address /auth/devices/claim and its
// fields code and name; the code itself is the one the screen showed, copied off it, never fetched from /koreader/setup.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('a reader makes a pairing code, pairs a device with it, and the card shows the device and the steps heard', async () => {
  await app.goto('/settings')
  await app.press('Connections')
  await app.see('KOReader')
  await app.see('Nothing paired')
  await app.see('Tools, then Tippani, then Pair with Tippani')
  // The note says where it is approved, and that place is not on this site.
  await app.see('waits for your approval in the Tippani app')
  // ONE numbered list, copying the plugin over first, and the button that asks again after the last of it.
  expect(await app.onScreen()).toMatch(/1\.\s*First copy[^]*?5\.\s*Highlight[^]*?Check again/i)
  expect(await app.onScreen()).not.toContain('Kobo Libra')
  expect(await app.onScreen()).not.toContain('Heard')

  await app.press('Make a pairing code')
  await app.page.browserContext().overridePermissions(app.baseUrl, ['clipboard-read', 'clipboard-write', 'clipboard-sanitized-write'])
  await app.press('Copy Pairing code')
  await app.see('copied')
  const code = await app.page.evaluate(() => navigator.clipboard.readText())
  expect(code).toMatch(/^\S{4,}$/)
  expect(await app.onScreen(), 'what was copied is not the code on the screen').toContain(code)

  await app.setup('POST', '/auth/devices/claim', { code, name: 'Kobo Libra' })

  // Nothing on the screen has moved yet: the card asks when it is opened and when it is pressed, never by itself.
  expect(await app.onScreen()).not.toContain('Kobo Libra')

  await app.press('Check again')
  await app.see('Kobo Libra')
  await app.gone('Nothing paired')
  const shown = await app.onScreen()
  expect(shown).toContain('Heard')
  expect(shown).toContain('Not heard from yet')
})
