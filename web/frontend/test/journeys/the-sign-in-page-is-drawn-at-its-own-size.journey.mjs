// The sign-in page is drawn at the same size whether the reader has just signed
// out of an account with large text or opened it with nobody ever signed in.
//
// WHY THIS EXISTS (W-242). No type size was set until somebody signed in, so the
// page opened at the browser's inherited size; straight after signing out it
// wore whatever the last reader had chosen.
//
// THE MUTATION, made red and put back: the sizes no longer set when there is no
// reader (`applyTypeScale({})` removed from App).
//
// It knows the words on the screen. Its setup knows `PUT /auth/me/preferences`
// with `sizeUi`, `sizeDisplay`, `sizeMono` and `sizeHand`.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const SMALL_PRINT = 'Locked out? An admin can reset your password.'

it('the sign-in page is one size, after signing out and opened afresh', async () => {
  await app.setup('PUT', '/auth/me/preferences', { sizeUi: 175, sizeDisplay: 175, sizeMono: 175, sizeHand: 175 })
  await app.goto('/profile')
  await app.press('Log out')
  await app.see(SMALL_PRINT)
  const signedOut = { print: await app.textSize(SMALL_PRINT), label: await app.textSize('Username') }

  await app.goto('/')
  await app.see(SMALL_PRINT)
  expect({ print: await app.textSize(SMALL_PRINT), label: await app.textSize('Username') }).toEqual(signedOut)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
