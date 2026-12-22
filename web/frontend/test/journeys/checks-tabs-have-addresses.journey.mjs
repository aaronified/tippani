// A reader moves between Checks' two tabs on a desk, then presses the browser's Back.
//
// The tabs took addresses so that "Found files" could open the Files tab (#154),
// and an address is only worth having if Back draws what it names: the first cut
// returned the address to Checks and left Files drawn under it.
//
// THE MUTATION. Let ChecksPage fall back to the tab last pressed when the address
// names none, and the Files sentence is still there after Back.
//
// Back is the browser's own, which the harness has no verb for: `app.page.goBack()`.

import { it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('Back from the Files tab draws Stray marks again', async () => {
  await app.goto('/checks')
  await app.press('Files')
  await app.see('Nothing is waiting here')
  await app.page.goBack()
  await app.gone('Nothing is waiting here')
})
