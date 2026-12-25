// The menu prints the running version beside Settings, with one "v" before it, however the build was stamped:
// `make build VERSION=v1.2.3` carries its own, the published images carry none.
//
// WHY NOT A JOURNEY: the journeys drive one binary, built once with no version, and a build with no version prints
// nothing here. So the shell is mounted with the account a stamped build would report, and the menu is read as a reader
// reads it: opened by its button, the Settings row's words.

import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async () => ({ ok: false, status: 500, error: 'refused by the mock' })),
}))

const settingsRow = async (version) => {
  const { Shell } = await import('../../src/App.jsx')
  const user = { id: 1, username: 'aaron', is_admin: true, preferences: {}, version }
  const noop = () => {}
  const view = render(<Shell user={user} onLogout={noop} onPreferences={noop} onUser={noop} />)
  fireEvent.click(screen.getByRole('button', { name: 'Menu' }))
  const drawer = screen.getAllByRole('navigation', { name: 'Primary' }).at(-1)
  const words = within(drawer).getByRole('button', { name: /^Settings/ }).textContent
  view.unmount()
  return words
}

describe('the version beside Settings in the menu', () => {
  it.each([['v1.2.3'], ['1.2.3']])('reads v1.2.3 for a build stamped %s', async (version) => {
    // Contained, not equal: the row also prints its key hint.
    expect(await settingsRow(version)).toContain('Settingsv1.2.3')
  })
})
