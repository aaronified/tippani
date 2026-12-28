// A reader adding a film while TheTVDB refuses its key and TMDB answers is told above the matches that they are TMDB's
// (W-320).
//
// Rendered rather than driven: only a supplier that really refuses a key brings the warning, and a journey reaches none.
//
// WHAT THE TEST KNOWS, DECLARED: `POST /movies/lookup` answers `candidates` of `title` and `source`, and a `warning`.

import { expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

const WARNING = "TheTVDB rejected the key, so these results are TMDB's. A free (user-supported) TheTVDB key also needs your subscriber PIN — add it in Settings › Connections."

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path) => {
    if (path !== '/movies/lookup') return { ok: true, data: {} }
    return { ok: true, data: { candidates: [{ title: 'Lantern Street', source: 'tmdb' }], warning: WARNING } }
  }),
}))

const { AddLookup } = await import('../../src/AddSurface.jsx')

it('the warning stands above the matches', async () => {
  render(<AddLookup initialKind="film" onAdded={() => {}} />)
  fireEvent.change(screen.getByRole('textbox', { name: 'Film title' }), { target: { value: 'Lantern Street' } })
  fireEvent.click(screen.getByRole('button', { name: 'Search' }))
  const warning = await screen.findByText(WARNING)
  const match = screen.getByText('Lantern Street')
  expect(warning.compareDocumentPosition(match) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
})
