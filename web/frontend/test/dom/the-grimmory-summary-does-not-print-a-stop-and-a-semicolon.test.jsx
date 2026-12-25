// The line under a Grimmory sync joins the run's clauses with semicolons, and when sending was switched off one of them
// is a whole sentence: the card prints its full stop and no semicolon after it (W-331).
//
// Rendered rather than driven: only a Grimmory that refuses a write ends a run this way, and a journey reaches none.
//
// WHAT THE TEST KNOWS, DECLARED: `GET /integrations/grimmory` answers `connected`, `last_outcome`, `last_run_at` and
// `last_message`.

import { beforeAll, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'

const SENTENCE = "Grimmory did not take a rating (it answered 403), so nothing more is sent. Sending is switched off; turn it on again once that is sorted out."

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path) => (path === '/integrations/grimmory'
    ? {
        ok: true,
        data: {
          connected: true, address: 'http://grimmory.local', username: 'reader', last_outcome: 'ok',
          last_run_at: '2026-12-01T08:00:00Z',
          last_message: `1 books made, 0 joined to books you had, 0 missing from Grimmory; ${SENTENCE}; 2 could not be done`,
        },
      }
    : { ok: true, data: { libraries: [] } })),
}))

const { ensureBuiltins } = await import('../../src/i18n.js')
const { GrimmoryCard } = await import('../../src/grimmoryCard.jsx')

beforeAll(ensureBuiltins)

it('ends the sentence once and goes on', async () => {
  render(<GrimmoryCard />)
  expect(await screen.findByText(
    `1 books made, 0 joined to books you had, 0 missing from Grimmory; ${SENTENCE} 2 could not be done`,
  )).toBeTruthy()
})
