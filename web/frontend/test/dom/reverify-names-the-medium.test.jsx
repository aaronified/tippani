// The re-verify review names each title by its own medium: a game is a game, and the row for who made
// it says studio.
//
// WHY THIS IS NOT A JOURNEY: a diff row needs a supplier to have answered, and the journey tier's
// server has no supplier to answer it. The server's half (the item says which medium it is) is
// internal/httpapi/studio_facet_test.go; the jobs routes are answered by test/dom/helpers/jobsServer.js.
//
// MUTATIONS, each run red and put back: the card's chip taken from the item's `type` alone ("Film");
// the field's word taken from the fixed `director` key ("Director").
import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { jobsServer } from './helpers/jobsServer.js'

let JOBS

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => JOBS.answer(method, path, body) || { ok: true, data: {} }),
}))

const { ReverifyFlow } = await import('../../src/ReverifyReview.jsx')

describe('a game in the re-verify review', () => {
  it('is called a game, and who made it its studio', async () => {
    JOBS = jobsServer()
    JOBS.plan('reverify', {
      result: [{
        type: 'movie', media_type: 'game', id: 1, title: 'Tallow Quest', status: 'ok', source: 'igdb', sources: ['igdb'],
        diffs: [{ field: 'director', stored: '', fresh: 'Ostrander Forge' }],
      }],
    })
    render(<ReverifyFlow selection={{ movie_ids: [1] }} onClose={() => {}} onFlash={() => {}} onDone={() => {}} />)
    await screen.findByText('Tallow Quest')
    await screen.findByText('Studio')
    expect(screen.getByText(/^Game/)).toBeTruthy()
    expect(screen.queryByText('Director')).toBeNull()
    expect(screen.queryByText(/^Film/)).toBeNull()
  })
})
