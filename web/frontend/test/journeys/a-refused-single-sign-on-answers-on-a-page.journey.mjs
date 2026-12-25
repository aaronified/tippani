// Single sign-on that fails brings the reader back to a page of the app that says
// why: to Profile when they were linking their account, and to a sentence rather
// than the server's raw answer when they have pressed too many times.
//
// WHY THIS EXISTS (W-292, W-293). A failed link came back to Profile, which never
// read the reason. A rate-limited press left the browser showing JSON.
//
// THE PROVIDER IS AN ADDRESS NOTHING ANSWERS ON, which is the failure being read.
//
// THE MUTATIONS, each made red and put back: the reason not drawn on Profile; and
// the server answering the rate limit with JSON again.
//
// It knows the words on the screen and the address the sign-in button opens, with
// and without `link=1`, plus one declared exception: the three settings an
// operator writes to switch single sign-on on, because nothing on a screen can
// configure a provider.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({
  env: {
    TIPPANI_OIDC_ISSUER: 'http://127.0.0.1:9',
    TIPPANI_OIDC_CLIENT_ID: 'tippani',
    TIPPANI_OIDC_NAME: 'Authelia',
  },
})

it('a failed account link says why on Profile', async () => {
  // The reader starts on Profile, with the app loaded, as somebody linking does.
  await app.goto('/profile')
  await app.see('Display name')
  await app.goto('/api/auth/oidc/login?link=1')
  await app.see('Display name')
  await app.see('Could not reach the sign-on provider.')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})

it('too many tries is said as a sentence on a page of the app', async () => {
  for (let i = 0; i < 7; i++) await app.goto('/api/auth/oidc/login?link=1')
  await app.see('Too many tries. Wait a minute, then try again.')
  await app.gone('too many attempts')
  await app.see('Display name')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
