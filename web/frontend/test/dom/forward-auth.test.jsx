// WHEN THE REVERSE PROXY SIGNED THE READER IN, LOG OUT HAS NOTHING TO DO.
//
// Tippani ending its own session is undone by the very next request: the proxy still vouches for the reader and the
// server signs them straight back in (internal/httpapi/forward_auth.go, ADR-0965). A Log out button that looks like it
// worked and did not is worse than no button, so Profile shows words saying where to sign out instead.
//
// WHAT A TEST WRITER NEEDS TO KNOW: `/auth/me` carries `forward_auth: {state: 'signed_in', user}` only for a request the
// proxy signed in; every other reader gets `null` (or no key on an older server) and the button as before.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen } from '@testing-library/react'

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async () => ({ ok: true, data: { users: [], sessions: [] } })),
  upload: vi.fn(async () => ({ ok: true, data: {} })),
}))

const { Profile } = await import('../../src/Account.jsx')

beforeEach(() => {})
afterEach(() => cleanup())

const draw = (user, logout = () => {}) => render(<Profile user={user} onUser={() => {}} logout={logout} />)

describe('Log out on Profile', () => {

  it('is the button it always was for a reader the proxy did not sign in', () => {
    draw({ id: 1, username: 'aro', is_admin: false, preferences: {}, forward_auth: null })
    expect(screen.getByRole('button', { name: 'Log out' }), 'a password reader lost the Log out button').toBeTruthy()
  })

  it('is the button on a server that has never heard of forward-auth', () => {
    draw({ id: 1, username: 'aro', is_admin: false, preferences: {} })
    expect(screen.getByRole('button', { name: 'Log out' })).toBeTruthy()
  })

  it('is still the button when forward-auth is on but this reader came in another way', () => {
    draw({ id: 1, username: 'aro', is_admin: false, preferences: {}, forward_auth: { enabled: true } })
    expect(screen.getByRole('button', { name: 'Log out' })).toBeTruthy()
  })

  it('gives way to words, and no button, for a reader the proxy signed in', () => {
    draw({ id: 1, username: 'aro', is_admin: false, preferences: {}, forward_auth: { enabled: true, state: 'signed_in', user: 'aro' } })
    expect(screen.queryByRole('button', { name: 'Log out' }), 'the button is there and the next request would undo it').toBeNull()
    expect(screen.getByText(/sign out of the proxy/i), 'nothing says where to sign out').toBeTruthy()
  })

})
