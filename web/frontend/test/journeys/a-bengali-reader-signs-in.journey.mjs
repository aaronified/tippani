// A reader who reads Bengali meets the sign-in page in English, picks their
// language on it, and stays in it: through a wrong password, a reload, signing
// in, and the next visit.
//
// WHY THIS EXISTS. The sign-in page had no way to choose a language (W-138), and
// an account that had never chosen one answered "nothing", which put the app back
// into English the moment the reader got in, even from the first-run screen that
// did have a picker. Beside it, the same screens: the refusal printed as the
// server's "invalid credentials" (W-058), the film-strip caption folded onto two
// lines on a phone (W-059), and Bengali labels pushed apart letter from letter by
// the tracking meant for English capitals (W-139).
//
// THE MUTATIONS, each made red and put back:
//   - the picker taken off the sign-in page: there is nothing to choose.
//   - the pick not remembered: signing in lands in English.
//   - the pick not written to the account: English again after a reload.
//   - the pick written over an account that had chosen: the second case is red.
//   - the pick forgotten while the password is still the admin's: the third is red.
//   - the sign-in page printing the server's words: "invalid credentials" is back.
//   - the caption's wrap and its narrower spacing removed together (either one
//     alone keeps it on a line), and, separately, the Bengali spacing rule.
//
// It knows the words on the screen. Its setup knows `PUT /auth/me/preferences`
// with `locale`, and `POST /admin/users` with `username` and `password`: a second
// account is the admin's to make, and no screen of the web app makes one.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

async function signOut() {
  await app.goto('/profile')
  await app.press('Log out')
  await app.see('Locked out?')
}

it('the sign-in page offers Bengali, and the reader stays in it once inside', async () => {
  await signOut()
  // Opened afresh, as a reader meets it: the page left behind by signing out
  // still wears the account's smaller type.
  await app.goto('/')
  await app.see('Locked out?')
  expect(await app.linesOf('TIPPANI · SAFETY FILM'), 'the film-strip caption folded').toBe(1)

  await app.type('Username', 'journey-reader')
  await app.type('Password', 'not-the-password')
  await app.press('Sign in')
  await app.see('Wrong username or password.')
  await app.gone('invalid credentials')

  // The refusal already on the screen follows the language, as the rest does.
  await app.choose('Choose a language', 'বাংলা · 100%')
  await app.see('ইউজারনেম বা পাসওয়ার্ড ভুল।')
  await app.see('ঢুকতে পারছেন না?')
  await app.gone('Locked out?')
  expect(await app.letterGap('ইউজারনেম'), 'the Bengali label is in loose letters').toBe(0)

  // A reload between choosing and signing in, which is what a single sign-on's
  // round trip to the provider is to the page.
  await app.goto('/')
  await app.type('ইউজারনেম', 'journey-reader')
  await app.type('পাসওয়ার্ড', app.account.password)
  await app.press('লগ ইন')
  await app.see('হোম')

  // The account holds it now: a reload reads the account and nothing else.
  await app.goto('/')
  await app.see('হোম')
  await app.gone('Home')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})

it('an account that has chosen a language keeps it, whatever the page was in', async () => {
  await app.setup('PUT', '/auth/me/preferences', { locale: 'en' })
  await app.goto('/profile')
  await app.press('Log out')
  await app.see('Locked out?')
  await app.choose('Choose a language', 'বাংলা · 100%')
  await app.type('ইউজারনেম', 'journey-reader')
  await app.type('পাসওয়ার্ড', app.account.password)
  await app.press('লগ ইন')
  // Signing in leaves the reader where they were, on their profile.
  await app.see('Log out')
  await app.goto('/')
  await app.see('Home')
  await app.gone('হোম')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})

it('a temporary password keeps the pick until the reader has their own', async () => {
  await app.setup('POST', '/admin/users', { username: 'notun-pathok', password: 'from-the-admin' })
  await signOut()
  await app.choose('Choose a language', 'বাংলা · 100%')
  await app.type('ইউজারনেম', 'notun-pathok')
  await app.type('পাসওয়ার্ড', 'from-the-admin')
  await app.press('লগ ইন')

  await app.see('নিজের পাসওয়ার্ড বেছে নিন')
  await app.type('এখনকার পাসওয়ার্ড', 'from-the-admin')
  await app.type('নতুন পাসওয়ার্ড', 'amar-nijer-pass')
  await app.type('নতুন পাসওয়ার্ড আবার', 'amar-nijer-pass')
  await app.press('পাসওয়ার্ড বদলান')
  await app.see('লগ আউট')

  // Written to the new account now that it may be: a reload reads only that.
  await app.goto('/')
  await app.see('হোম')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
