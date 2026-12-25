// The re-verify review names a supplier as a reader knows it (#233, W-297). It
// printed the server's token beside each item, "movie · tvdb".

import { render, screen } from '@testing-library/react'
import { beforeEach, expect, it, vi } from 'vitest'
import { jobsServer } from './helpers/jobsServer.js'

let JOBS

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => JOBS.answer(method, path, body) || { ok: true, data: {} }),
}))

const { ReverifyFlow } = await import('../../src/ReverifyReview.jsx')

beforeEach(() => { JOBS = jobsServer() })

it('says TheTVDB beside an item, and in the line about a missing key', async () => {
  JOBS.plan('reverify', {
    result: [
      { type: 'movie', id: 1, media_type: 'show', title: 'Ferry Bell', status: 'ok', source: 'tvdb', diffs: [{ field: 'description', stored: '', fresh: 'A bell.' }] },
      { type: 'person', kind: 'actor', name: 'Ida Mott', status: 'no_source', source: 'tvdb', diffs: [] },
    ],
  })
  render(<ReverifyFlow selection={{ movie_ids: [1] }} onClose={() => {}} onFlash={() => {}} onDone={() => {}} />)
  await screen.findByText('Ferry Bell')
  expect(document.body.textContent).toContain('· TheTVDB')
  expect(document.body.textContent).toContain('TheTVDB needs its key')
  expect(document.body.textContent).not.toMatch(/· tvdb|(?<!The)TVDB needs/)
})
