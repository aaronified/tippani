// A reader opens a book on their phone to read its quotes, and the page stays
// where they put it, at the default type and at the largest.
//
// THE BAR ABOVE THE QUOTES SLID THE PAGE, AND SO DID THE TWO BUTTONS ABOVE IT.
// Found while measuring #60 (the quote's own action row, which is one line at
// every width and size this fixture can draw). The favourites chip, the sort and
// "Capture a quote" were one row that was not allowed to wrap: 21px wider than a
// 360 phone at the default type, 151px wider than a 390 one at 175%, with the
// capture button half off the screen. And at 175% on a 360 phone "Details" and
// "KOReader" were an even pair whose halves could not hold "KOReader": 6px more.
// Measured before the fix, on this fixture.
//
// WHY #60 HAS NO CASE HERE. Its row is one line now, measured at 320, 390 and 412
// at 100% and 175%. But the defect needs a quote with "in context" in its row —
// a quote whose source file is stored — and the golden library has none, so a
// case asking whether the ⋯ is on the row's line stayed green with the phone's
// row split like a desk's. A case that cannot fail is not kept.
//
// "The Idiot" BECAUSE IT SURVIVES A FIXTURE REBUILD: one of the four real books the
// curator keeps by name.
//
// THE MUTATIONS, run:
//
//   (1) `.board-head` back to `flex-wrap: nowrap` and `.board-head-verbs` back to
//       `flex: none` — red, "expected 21 to be +0" at 360 and 100%.
//   (2) `.work-hero-actions` back to halves that may not wrap — red, "expected 6
//       to be +0" at 360 and 175%.
//   (3) Delete the press of the book — red: "Capture a quote" never appears.
//
// WHAT IT KNOWS BEYOND THE SCREEN: the type size, set through
// `PUT /auth/me/preferences` with `sizeDisplay`, `sizeUi`, `sizeMono` and `sizeHand`
// (the dial was cut from the web app, ADR-0945, but the app still draws the size
// the server holds).

import { afterAll, expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

async function setType(factor) {
  await app.setup('PUT', '/auth/me/preferences', {
    sizeDisplay: factor, sizeUi: factor, sizeMono: factor, sizeHand: factor,
  })
}
afterAll(() => setType(100))

async function openTheBook(width) {
  await app.page.setViewport({ ...PHONE, width })
  await app.goto('/library')
  await app.press('The Idiot')
  await app.see('Capture a quote')
}

it('a book\'s quotes do not slide sideways on a phone, at the default type or the largest', async () => {
  for (const size of [100, 175]) {
    await setType(size)
    for (const width of [360, 390]) {
      await openTheBook(width)
      expect(await app.sideways(), `the book's page slides sideways at ${width} wide and ${size}% type`).toBe(0)
    }
  }
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
