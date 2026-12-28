// A reader on their Profile opens the form for another account, types into the
// password boxes, and rebuilds the search index.
//
// WHAT WAS WRONG (#168). The three password boxes had only placeholders, so a
// filled box said nothing and the length rule left with the first letter (W-194).
// The account form said "Leaving you", "Their password" and explained a grey
// button before anything was typed (W-166). Good news from the rebuild was a red
// line that stayed, under the phone's bottom bar (W-165, W-193).
//
// THE MUTATIONS, run:
//   (1) Give the password boxes their placeholders back in place of labels — red at
//       `type('Current password', …)`.
//   (2) Show the account form's hint over empty boxes again — red at
//       `gone('Enter the account name')`.
//   (3) Put the rebuild's line back on the card instead of the pop-up — red at
//       `gone('Search index rebuilt')`: a line stays, a pop-up goes.
//
// It knows only the words on the screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('the password boxes keep their names and their rule once filled', async () => {
  await app.goto('/profile')
  await app.type('Current password', 'something-old')
  await app.type('New password', 'abc')
  await app.type('Repeat new password', 'abc')

  await app.see('Current password')
  await app.see('New password')
  await app.see('Repeat new password')
  await app.see('8 to 20 characters')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the form for another account says who you are, and nags only once you type', async () => {
  await app.goto('/profile')
  await app.see('Sign in to another account')
  await app.press('Switch')
  await app.see('Signed in now as journey-reader.')
  await app.gone('Enter the account name', { timeout: 500 })

  // Its two boxes are named for the account form, beside the three below it.
  await app.type('Account name', 'somebody')
  await app.see('Enter that account’s password')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a rebuilt search index is said in a pop-up that goes', async () => {
  await app.goto('/settings/admin')
  await app.press('Rebuild')
  await app.see('Search index rebuilt')
  await app.gone('Search index rebuilt', { timeout: 20000 })

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
