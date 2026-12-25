// A Bengali reader applies a re-verify, and looks for a character's picture while TheTVDB answers with an error: what
// the server says about each is in Bengali (W-319).
//
// Rendered rather than driven: a picture that cannot be fetched, a field changed between the check and the press and a
// supplier's error each need a supplier or a second editor that a journey does not have.
//
// WHAT THE TEST KNOWS, DECLARED: a reverify job's result is items of `type`, `id`, `title`, `status`, `source` and
// `diffs`; its apply's is `type`, `id`, `ok` and `note`. The panel reads a cast from `GET /movies/{id}/cast` as `cast`
// rows, and `/images/search` answers `images` and `tried` rows of `source`, `supplier`, `hits` and `note`.

import { afterAll, beforeAll, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { jobsServer } from './helpers/jobsServer.js'

const JOBS = jobsServer()

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => {
    const job = JOBS.answer(method, path, body)
    if (job) return job
    if (method === 'GET' && path.endsWith('/cast')) {
      return { ok: true, data: { cast: [{ id: 11, character: 'Ada Ferrow', actor: 'Ines Quill' }], actor_role: 'actor' } }
    }
    if (path === '/images/search') {
      return {
        ok: true,
        data: {
          images: [],
          sources: { tvdb: true },
          tried: [
            { source: 'tvdb', supplier: 'tvdb', hits: 0, note: 'TheTVDB refused: tvdb: status 404' },
            { source: 'tvdb-role', supplier: 'tvdb', hits: 0, note: 'no role matching Ada Ferrow on TheTVDB movie 42' },
          ],
        },
      }
    }
    return { ok: true, data: {} }
  }),
}))

const { applyLocale, ensureBuiltins, t } = await import('../../src/i18n.js')
const { ReverifyFlow } = await import('../../src/ReverifyReview.jsx')
const { CastSection } = await import('../../src/cast.jsx')

beforeAll(async () => {
  await ensureBuiltins()
  applyLocale('bn')
})
afterAll(() => applyLocale('en'))

it('the lines an apply answers with are in the reader’s language', async () => {
  JOBS.plan('reverify', {
    result: [{ type: 'book', id: 3, title: 'The Paper Boat', status: 'ok', source: 'openlibrary', diffs: [{ field: 'published_year', stored: null, fresh: 1921 }] }],
  })
  JOBS.plan('reverify-apply', {
    result: [{ type: 'book', id: 3, ok: true, note: 'changed since the check, so left as it is: year, pages; cover: fetch failed — other fields applied' }],
  })
  render(<ReverifyFlow selection={{ book_ids: [3] }} onClose={() => {}} onDone={() => {}} />)
  fireEvent.click(await screen.findByRole('button', { name: t('reverify.apply.label', { count: 1, n: 1 }) }))
  expect(await screen.findByText(/মিলিয়ে দেখার পরে বদলে গেছে, তাই যেমন ছিল রাখা হল: সাল, পৃষ্ঠা/)).toBeTruthy()
  expect(screen.getByText(/কভার আনা গেল না — বাকি ফিল্ডগুলো বসেছে/)).toBeTruthy()
  expect(screen.queryByText(/left as it is|fetch failed/)).toBeNull()
})

it('TheTVDB’s notes on a picture search are in the reader’s language', async () => {
  render(<CastSection kind="movies" item={{ id: 7, title: 'Sluice', media_type: 'movie' }} onChanged={() => {}} />)
  fireEvent.click(await screen.findByRole('button', { name: t('cast.picture.aria', { name: 'Ada Ferrow' }) }))
  fireEvent.click(screen.getByRole('button', { name: t('people.form.image-search') }))
  expect(await screen.findByText(/TheTVDB-তে খোঁজা গেল না: tvdb: status 404/)).toBeTruthy()
  expect(screen.getByText(/TheTVDB-র সিনেমা 42-এ Ada Ferrow নামে কোনও চরিত্র মেলেনি/)).toBeTruthy()
})
