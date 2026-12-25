// The version beside Settings in the menu: a release wears a "v", a build named
// for a branch is printed as it is stamped (W-277). No browser journey can show
// it, because the version is stamped into the binary when it is built.

import { describe, expect, it } from 'vitest'

import { navBadge } from '../../src/App.jsx'

const badge = (version) => navBadge('settings', { version })

describe('the version beside Settings', () => {
  it('puts one "v" before a release number', () => {
    expect(badge('3.10.0')).toBe('v3.10.0')
    expect(badge('v3.10.0')).toBe('v3.10.0')
  })

  it('puts none before a build from a branch', () => {
    expect(badge('edge.main.849ae95')).toBe('edge.main.849ae95')
  })
})
