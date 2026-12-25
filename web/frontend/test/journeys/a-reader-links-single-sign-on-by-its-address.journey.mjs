// A reader signs in with the single sign-on button before their account is linked, is told the address that links it,
// opens it, is told it worked, and from then on the button signs them in (#237, W-304 and W-305).
//
// WHAT WAS WRONG. The sign-in refusal and the documentation sent readers to a button on Profile that the web app no
// longer has (ADR-0945), and a link that did succeed said nothing at all.
//
// SETUP KNOWS: the operator's TIPPANI_OIDC_* variables, and a provider that signs in whoever arrives
// (harness/fake-provider.mjs).
//
// THE MUTATIONS, built, run and put back: the confirmation taken off Profile (red at "Linked to Authelia"), and the
// refusal's old words, which name no address (red at the address).

import { afterAll, expect, it } from 'vitest'

import { startProvider } from './harness/fake-provider.mjs'
import { openApp } from './harness/world.mjs'

const provider = await startProvider()
afterAll(() => provider.stop())
const app = openApp({
  env: {
    TIPPANI_OIDC_ISSUER: provider.issuer,
    TIPPANI_OIDC_CLIENT_ID: 'tippani',
    TIPPANI_OIDC_CLIENT_SECRET: 's3cret',
    TIPPANI_OIDC_NAME: 'Authelia',
  },
})

const ADDRESS = '/api/auth/oidc/login?link=1'

it('a reader links their account by the address the sign-in page gives them', async () => {
  await app.goto('/profile')
  await app.press('Log out')
  await app.press('Sign in with Authelia')
  await app.see('No account is linked to this sign-on identity.')
  await app.see(ADDRESS)

  await app.type('Username', app.account.username)
  await app.type('Password', app.account.password)
  await app.press('Sign in')
  await app.gone('Sign in with Authelia')
  await app.goto(ADDRESS)
  await app.see('Linked to Authelia. You can sign in with either.')

  await app.press('Log out')
  await app.press('Sign in with Authelia')
  await app.gone('Sign in with Authelia')
  await app.see('Library')
  await app.gone('No account is linked')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
