// A reader on a phone, with an e-reader paired, opens a book and presses KOReader. The panel comes up as tall as what it
// has to say: the words are there and the device's tick box is under the thumb, with no scrolling.
//
// WHAT A DOM TEST CANNOT SEE: the sheet's height. Its contents arrive after it has opened, and it kept the height it had
// while empty, about 85px, with the words behind a one-line scroll (#157). `see` passes over that, because a clipped word
// is still text, so the question asked is whether the box can be pressed where it is.
//
// Mutation, run before the commit: removing the observer on the sheet's body (useSheetDrag) leaves the sheet at its
// head's height and `inReach` stays false.
//
// SETUP KNOWS: POST /koreader/setup, POST /auth/devices/claim {code,name} and GET /books.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('the KOReader panel on a phone opens tall enough to show what is in it', async () => {
  const made = await app.setup('POST', '/koreader/setup')
  await app.setup('POST', '/auth/devices/claim', { code: made.code, name: 'Kobo Libra' })
  const { books } = await app.setup('GET', '/books')

  await app.goto('/library')
  await app.press(books[0].title)
  await app.press('KOReader')
  await app.see('has no ebook in a library folder')
  // The sheet slides to its height, so the question is asked until it has arrived.
  await expect
    .poll(() => app.inReach('On the shelf of Kobo Libra', { whole: true }), { message: 'the tick box is out of reach in the opened panel', timeout: 8000 })
    .toBe(true)
})
