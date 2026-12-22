// An admin presses Fetch on the Metadata console, on a desk.
//
// WHAT WENT WRONG (#154). The button rose out of the tab row and the header bar
// sliced its top off; it stood over People, Sources and Source files, where it
// does nothing to the list shown; and what the run found arrived as a red line
// above the tabs, in the words "29 left as-is (no higher-res source)", pushing
// the whole page down.
//
// The server is offline, so a run finds nothing: that is the answer asserted.
//
// THE MUTATIONS, all run. Take the tab row's `min-height` away and the first case
// goes red. Offer the button on every section again and the second does. Put the
// result back on the page instead of in a pop-up and the third goes red waiting
// for it to leave. So does giving the pop-up and the hover label the same key
// (ui.jsx's ToastHost): the pointer is still on Fetch, its label is up, and the
// pop-up then never left.
//
// It knows the words on the screen and nothing else.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const FETCH = 'Fetch missing covers and metadata'

it('the Fetch button stands whole below the header', async () => {
  await app.goto('/metadata/works')
  await app.see('Duplicate works')
  expect(await app.inReach(FETCH, { whole: true })).toBe(true)
})

it('the Fetch button is offered on Works and not over the other lists', async () => {
  await app.goto('/metadata/works')
  await app.see('Fetch')
  await app.press('Source files')
  await app.see('Library folders')
  await app.gone('Fetch')
  await app.press('Works —')
  await app.see('Fetch')
})

it('a run that found nothing says so in a pop-up that leaves', async () => {
  await app.goto('/metadata/works')
  await app.press(FETCH)
  await app.see('Nothing new was found for')
  await app.gone('Nothing new was found for')
})
