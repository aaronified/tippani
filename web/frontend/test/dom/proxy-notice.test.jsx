// THE SIGN-IN SCREEN SAYS WHY A PROXY SIGN-IN DID NOT CARRY OVER.
//
// With forward-auth on (ADR-0965) the proxy can sign a reader in as a name Tippani has no account for. The server refuses
// that and says so in /auth/status (`forward_auth: {state: 'unknown', user}`); this is the screen's half of the answer.
// Without it the reader meets a plain sign-in form and no hint that the proxy's sign-in is why they are here.

import { afterEach, describe, expect, it } from 'vitest'
import { cleanup, render } from '@testing-library/react'

import ProxyNotice from '../../src/proxyNotice.jsx'

afterEach(() => cleanup())

describe('the proxy notice on the sign-in screen', () => {

  it('names the account the proxy signed in as and says what to do', () => {
    const { container } = render(<ProxyNotice fwd={{ enabled: true, state: 'unknown', user: 'carol' }} />)
    expect(container.textContent).toContain('carol')
    expect(container.textContent).toMatch(/no account with that name/i)
    expect(container.textContent).toMatch(/sign in here with a password/i)
  })

  it('draws nothing when forward-auth is off, or the proxy did not sign this reader in', () => {
    for (const fwd of [null, undefined, { enabled: true }, { enabled: true, state: 'limited', user: 'carol' }]) {
      const { container } = render(<ProxyNotice fwd={fwd} />)
      expect(container.textContent, JSON.stringify(fwd)).toBe('')
      cleanup()
    }
  })

})
