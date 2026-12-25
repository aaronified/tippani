// A reader presses the single sign-on button while the provider is down, and the
// sign-in page says so as a sentence, in the language they read.
//
// WHY THIS EXISTS (W-243). The reason came back from the server as lower-case
// English and was printed as it was, whatever the language.
//
// THE PROVIDER IS AN ADDRESS NOTHING ANSWERS ON, which is the failure being read.
//
// THE MUTATION, made red and put back: the page printing `oidc_error` as it came.
//
// It knows the words on the screen, plus one declared exception: the three
// settings an operator writes to switch single sign-on on, because nothing on a
// screen can configure a provider.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({
  env: {
    TIPPANI_OIDC_ISSUER: 'http://127.0.0.1:9',
    TIPPANI_OIDC_CLIENT_ID: 'tippani',
    TIPPANI_OIDC_NAME: 'Authelia',
  },
})

it('the sign-in page says why single sign-on failed, in the chosen language', async () => {
  await app.goto('/profile')
  await app.press('Log out')
  await app.press('Sign in with Authelia')
  await app.see('Could not reach the sign-on provider.')
  await app.gone('could not be reached')

  await app.choose('Choose a language', 'বাংলা · 100%')
  await app.see('সাইন-অন সার্ভিসের কাছে পৌঁছনো গেল না।')
  await app.gone('Could not reach')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
