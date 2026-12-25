// A reader fills a cast from TheTVDB while it does not answer: the screen says it was not reached, and not that
// TheTVDB has no match for the title (W-330).
//
// Rendered rather than driven: only a supplier that stops answering while another goes on brings this, and a journey
// reaches none.
//
// WHAT THE TEST KNOWS, DECLARED: `POST /movies/{id}/cast/tvdb` answers 409 for a title with no TheTVDB id;
// `POST /movies/lookup` then answers `candidates` tagged by `source`, or fails when TMDB found nothing, and either way
// carries `tvdb_failed` when TheTVDB did not answer: `timeout`, `unreachable`, `offline` or empty.

import { beforeAll, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

let LOOKUP

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path) => (path === '/movies/lookup'
    ? LOOKUP
    : { ok: false, status: 409, data: { error: 'this title has no TheTVDB id — set one, or use Look up to match it first' } })),
}))

const { ensureBuiltins, t } = await import('../../src/i18n.js')
const { CastFills } = await import('../../src/cast.jsx')

beforeAll(ensureBuiltins)

const tmdbHit = { source: 'tmdb', source_id: '42', title: 'Lantern Street' }

it.each([
  ['TMDB answers for the title', { ok: true, data: { candidates: [tmdbHit], tvdb_failed: 'timeout' } },
    'Could not reach TheTVDB: no answer in time'],
  ['TMDB finds nothing', { ok: false, status: 502, data: { error: 'movie lookup failed', tvdb_failed: 'timeout' } },
    'Could not reach TheTVDB: no answer in time'],
  ['TheTVDB answered with an error', { ok: true, data: { candidates: [tmdbHit], tvdb_failed: '' } },
    'TheTVDB returned an error'],
])('says so when %s', async (_, lookup, said) => {
  LOOKUP = lookup
  render(<CastFills item={{ id: 7, title: 'Lantern Street', media_type: 'movie' }} onFilled={() => {}} />)
  fireEvent.click(screen.getByRole('button', { name: t('cast.fill.tvdb.label') }))
  expect(await screen.findByText(said)).toBeTruthy()
  expect(screen.queryByText(t('cast.fill.match.none'))).toBeNull()
})
