// A Bengali reader looks a film up while TheTVDB refuses its key and TMDB answers: the warning above the matches is in
// Bengali (W-312).
//
// Rendered rather than driven: only a supplier that really refuses a key brings the warning, and a journey reaches none.

import { afterAll, beforeAll, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async () => ({
    ok: true,
    data: {
      candidates: [],
      warning: "TheTVDB rejected the key, so these results are TMDB's. A free (user-supported) TheTVDB key also needs your subscriber PIN — add it in Settings › Connections.",
    },
  })),
}))

const { applyLocale, ensureBuiltins } = await import('../../src/i18n.js')
const { MovieLookupPicker } = await import('../../src/CoverPicker.jsx')

beforeAll(async () => {
  await ensureBuiltins()
  applyLocale('bn')
})
afterAll(() => applyLocale('en'))

it('the warning is in the reader’s language', async () => {
  render(<MovieLookupPicker auto title="Lantern Street" onPick={() => {}} />)
  expect(await screen.findByText(/TheTVDB চাবিটা নেয়নি, তাই এই ফলগুলো TMDB-র/)).toBeTruthy()
  expect(screen.queryByText(/rejected the key/)).toBeNull()
})
