// A reader fills a cast from TheTVDB while it refuses their key: the screen says the key was rejected, and not that
// TheTVDB has no match for the title (W-329).
//
// Rendered rather than driven: only a supplier that really refuses a key brings this, and a journey reaches none.
//
// WHAT THE TEST KNOWS, DECLARED: `POST /movies/{id}/cast/tvdb` answers 409 for a title with no TheTVDB id;
// `POST /movies/lookup` then answers `candidates` tagged by `source` with a `warning` when TheTVDB refused its key and
// TMDB found the title, or fails with that refusal when TMDB found nothing.

import { afterEach, beforeAll, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

let LOOKUP

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path) => (path === '/movies/lookup'
    ? LOOKUP
    : { ok: false, status: 409, data: { error: 'this title has no TheTVDB id — set one, or use Look up to match it first' } })),
}))

const { applyLocale, ensureBuiltins, t } = await import('../../src/i18n.js')
const { CastFills } = await import('../../src/cast.jsx')

beforeAll(ensureBuiltins)
afterEach(() => applyLocale('en'))

const REJECTED = 'TheTVDB rejected the key — re-check it in Settings › Connections.'

async function fill(locale = 'en') {
  applyLocale(locale)
  render(<CastFills item={{ id: 7, title: 'Lantern Street', media_type: 'movie' }} onFilled={() => {}} />)
  fireEvent.click(screen.getByRole('button', { name: t('cast.fill.tvdb.label') }))
}

const tmdbOnly = {
  ok: true,
  data: {
    candidates: [{ source: 'tmdb', source_id: '42', title: 'Lantern Street' }],
    warning: "TheTVDB rejected the key, so these results are TMDB's. A free (user-supported) TheTVDB key also needs your subscriber PIN — add it in Settings › Connections.",
  },
}

it('says so when TMDB answers for the title', async () => {
  LOOKUP = tmdbOnly
  await fill()
  expect(await screen.findByText(REJECTED)).toBeTruthy()
  expect(screen.queryByText(t('cast.fill.match.none'))).toBeNull()
})

it('says so in the reader’s language', async () => {
  LOOKUP = tmdbOnly
  await fill('bn')
  expect(await screen.findByText('TheTVDB চাবিটা নেয়নি — সেটিংস › সংযোগ-এ আবার দেখে নিন।')).toBeTruthy()
})

it('says so when nothing answers for the title', async () => {
  LOOKUP = { ok: false, status: 502, data: { error: REJECTED } }
  await fill()
  expect(await screen.findByText(REJECTED)).toBeTruthy()
  expect(screen.queryByText(/has no TheTVDB id/)).toBeNull()
})
