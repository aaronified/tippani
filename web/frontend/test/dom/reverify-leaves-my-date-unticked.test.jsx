// A re-verify never ticks a month and day for a reader who set or cleared theirs: they tick it, or it stays as they left it.
//
// The server says which with `yours` on the finding (ADR-0993), which is what this knows.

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

const found = (yours) => ({
  result: [
    { type: 'book', id: 1, title: 'Nausea', status: 'ok', source: 'google', diffs: [{ field: 'published_md', stored: '', fresh: '1938-04-01', yours }] },
  ],
})

async function ticked(yours) {
  JOBS.plan('reverify', found(yours))
  render(<ReverifyFlow selection={{ book_ids: [1] }} onClose={() => {}} onFlash={() => {}} onDone={() => {}} />)
  await screen.findByText('Nausea')
  return screen.getAllByRole('checkbox').map((b) => b.checked)
}

it('ticks an empty month and day nobody has touched', async () => {
  expect(await ticked(false)).toContain(true)
})

it('leaves unticked one the reader set or cleared', async () => {
  expect(await ticked(true)).not.toContain(true)
})
