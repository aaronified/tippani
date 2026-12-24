// The person setting up a Tippani of their own picks Bengali on the first screen,
// makes the first account, and is still reading Bengali on the other side of it.
//
// WHY THIS EXISTS. The first-run screen had a language picker and nothing kept
// its answer: the new account had never chosen a language, said so, and the app
// went back into English on the press that created it (W-138).
//
// THE MUTATION, made red and put back: the first-run picker's pick not remembered
// (its `onPick` removed), and the screen after "Create admin account" is in
// English.
//
// Its world is `empty: true`, for the reason onboarding.journey.mjs gives.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({ empty: true })

it('the language picked on the first screen is the one the new account reads', async () => {
  await app.goto('/')
  await app.see('This first account becomes the admin.')
  await app.choose('Choose a language', 'বাংলা · 100%')
  await app.see('এই প্রথম অ্যাকাউন্টটাই হবে অ্যাডমিন।')

  await app.type('ইউজারনেম', 'protham')
  await app.type('পাসওয়ার্ড', 'a-first-run-pass')
  await app.press('অ্যাডমিন অ্যাকাউন্ট তৈরি করুন')

  await app.see('হোম')
  await app.gone('Home')

  // And it is the account's now, not only this page's.
  await app.goto('/')
  await app.see('হোম')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
