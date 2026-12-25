// A single sign-on account link that fails brings the reader back to Profile,
// and Profile says why.
//
// WHY THIS EXISTS (W-292). The server sends a failed link back to Profile with
// its reason in the address, and Profile never read it.
//
// It knows the words on the screen, and the address the server sends a failed
// link back to, reason and all. That the server does send the reader there is
// TestARefusedSignOnRedirectsToAPage, in internal/httpapi.
//
// THE MUTATION, made red and put back: the reason not drawn on Profile.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('a failed account link says why on Profile', async () => {
  await app.goto('/profile?oidc_error=the+sign-in+provider+could+not+be+reached')
  await app.see('Display name')
  await app.see('Could not reach the sign-on provider.')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
