// The line an apply answers with opens with what the row is — a book, a show, a person's role — in the reader's
// language, not the server's type word (W-328).
//
// Rendered rather than driven: only a supplier that answers gives a re-verify anything to apply, and a journey reaches
// none.
//
// WHAT THE TEST KNOWS, DECLARED: a reverify job's result is items of `type`, `id`, `kind`, `name`, `title`,
// `media_type`, `status`, `source` and `diffs`; its apply's is `type`, `id`, `kind`, `name` and `ok`.

import { afterAll, beforeAll, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { jobsServer } from './helpers/jobsServer.js'

const JOBS = jobsServer()

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => JOBS.answer(method, path, body) || { ok: true, data: {} }),
}))

const { applyLocale, ensureBuiltins, t } = await import('../../src/i18n.js')
const { ReverifyFlow } = await import('../../src/ReverifyReview.jsx')

beforeAll(ensureBuiltins)
afterAll(() => applyLocale('en'))

const filled = (field, fresh) => ({ status: 'ok', source: 'tmdb', diffs: [{ field, stored: null, fresh }] })

async function apply() {
  JOBS.plan('reverify', {
    result: [
      { type: 'book', id: 3, title: 'The Paper Boat', ...filled('published_year', 1921) },
      { type: 'movie', id: 4, title: 'Sluice', media_type: 'movie', ...filled('release_year', 1999) },
      { type: 'movie', id: 5, title: 'Lantern Street', media_type: 'show', ...filled('release_year', 2004) },
      { type: 'movie', id: 6, title: 'Quarry', media_type: 'game', ...filled('release_year', 2011) },
      { type: 'person', kind: 'actor', name: 'Ines Quill', ...filled('bio', 'Born by the river.') },
    ],
  })
  JOBS.plan('reverify-apply', {
    result: [
      { type: 'book', id: 3, ok: true },
      { type: 'movie', id: 4, ok: true },
      { type: 'movie', id: 5, ok: true },
      { type: 'movie', id: 6, ok: true },
      { type: 'person', kind: 'actor', name: 'Ines Quill', ok: true },
    ],
  })
  render(<ReverifyFlow selection={{ book_ids: [3], movie_ids: [4, 5, 6] }} onClose={() => {}} onDone={() => {}} />)
  fireEvent.click(await screen.findByRole('button', { name: t('reverify.apply.label', { count: 5, n: 5 }) }))
}

it.each([
  ['en', ['book 3', 'film 4', 'show 5', 'game 6', 'actor Ines Quill'], 'applied'],
  ['bn', ['বই 3', 'সিনেমা 4', 'শো 5', 'গেম 6', 'অভিনেতা Ines Quill'], null],
])('each line opens with the kind, in %s', async (locale, rows, applied) => {
  applyLocale(locale)
  await apply()
  const said = applied || t('reverify.result.applied')
  for (const row of rows) expect(await screen.findByText(`${row}: ${said}`)).toBeTruthy()
})
