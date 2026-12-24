// On the narrowest phone, 320 wide, the language list stays inside its card on
// the first screen a new instance shows and on the sign-in screen: no wider than
// the button that shares the card, or the card above it.
//
// WHY THIS EXISTS. The list keeps a minimum width so that a language's name is
// not cut at large text, and that minimum was wider than the sign-in card at 320:
// the list ran out past the fields and the button on both sides, nearly to the
// card's edges (#169).
//
// THE MUTATIONS, each made red and put back:
//   - the rule that lets the minimum give way removed: all three are red.
//   - the list's box not given the card's width: the large-text case is red.
//
// Its world is `empty: true`, so that the first screen is there to be measured.
// The account it then makes is the harness's own reader, so that its setup can
// sign in: it knows `PUT /auth/me/preferences` with `sizeDisplay`, `sizeUi`,
// `sizeMono` and `sizeHand`.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({ empty: true, viewport: { width: 320, height: 700, hasTouch: true } })

// The button spans the card's inside from one padding to the other.
async function within(button) {
  const list = await app.edgesOf('Choose a language')
  const card = await app.edgesOf(button)
  expect(list.left, 'the list begins outside its card').toBeGreaterThanOrEqual(card.left)
  expect(list.right, 'the list ends outside its card').toBeLessThanOrEqual(card.right)
}

it('the first screen keeps the list in line with the account form', async () => {
  await app.goto('/')
  await app.see('This first account becomes the admin.')
  await within('Create admin account')
})

it('the sign-in screen keeps the list inside the card', async () => {
  await app.type('username', app.account.username)
  await app.type('password', app.account.password)
  await app.press('Create admin account')
  await app.see('Home')
  await app.goto('/profile')
  await app.press('Log out')
  await app.see('Locked out?')
  await within('Sign in')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})

// Signing out leaves the reader's text size on the sign-in screen until it is
// loaded afresh, and a language's name at 175% is wider than this card.
it('the list stays inside the card at the largest text too', async () => {
  await app.type('Username', app.account.username)
  await app.type('Password', app.account.password)
  await app.press('Sign in')
  await app.see('Log out')
  await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
  await app.goto('/profile')
  await app.press('Log out')
  await app.see('Locked out?')
  await within('Sign in')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
