// A field Grimmory holds only in a nearest form wears an info dot, and nothing else about the row changes (ADR-0978).
//
// WHAT IT KNOWS, declared because a test here may not know the code: the book's own JSON (`grimmory_limited`, an array of
// {field, why} the server serves), and what a person sees and can press on the Details form of a book: the row's label, an
// info button, and the words it opens. The network is mocked to the one read the panel makes of its own record, because no
// Grimmory exists for a browser test to sync with (the server side is proved by the Go journey that does sync with one).

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'

let ITEM

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path) => {
    if (method === 'GET' && /^\/(books|movies)\/\d+$/.test(path)) return { ok: true, data: ITEM }
    if (method === 'GET' && path.endsWith('/cast')) return { ok: true, data: { cast: [], actor_role: 'none' } }
    if (method === 'GET' && path.startsWith('/people')) return { ok: true, data: { people: [] } }
    return { ok: true, data: {} }
  }),
}))

const { workDetailsPanel } = await import('../../src/WorkDetails.jsx')
const { PanelHarness, resetPanelHistory } = await import('../panel-harness.jsx')

const book = (extra) => ({
  id: 7, title: 'The Republic', author: 'Plato', translator: '', editor: '', isbn: '', asin: '', description: 'A dialogue.',
  published_year: -380, published_circa: true, language: 'English', orig_language: 'Greek', subtitle: '', publisher: 'Penguin',
  pages: 416, genres: [], series: '', series_index: 0, favorite: false, grimmory_limited: [], ...extra,
})

beforeEach(() => resetPanelHistory())

const open = async (item) => {
  ITEM = item
  render(<PanelHarness panel={(stack) => workDetailsPanel(stack, { kind: 'book', item, onChanged: () => {}, onDelete: null })} />)
  await waitFor(() => expect(screen.getByRole('button', { name: /Edit Title/i })).toBeTruthy())
}

describe('the Grimmory info dot', () => {
  it('is beside a year Grimmory cannot hold, names the field, and says what Tippani does about it', async () => {
    await open(book({ grimmory_limited: [{ field: 'published_year', why: 'range' }] }))
    const dot = await screen.findByRole('button', { name: /More information: Year in Grimmory/i })
    fireEvent.click(dot)
    expect(await screen.findByText(/Tippani keeps the true value/i)).toBeTruthy()
  })

  it('says why, in the words of the reason: an "about" year is not the same limit as one out of range', async () => {
    await open(book({ published_year: 1923, grimmory_limited: [{ field: 'published_year', why: 'circa' }] }))
    fireEvent.click(await screen.findByRole('button', { name: /More information: Year in Grimmory/i }))
    expect(await screen.findByText(/no "about" for a year/i)).toBeTruthy()
  })

  it('is on the field that is limited and on no other', async () => {
    await open(book({ grimmory_limited: [{ field: 'publisher', why: 'length' }] }))
    expect(await screen.findByRole('button', { name: /More information: Publisher in Grimmory/i })).toBeTruthy()
    expect(screen.queryByRole('button', { name: /Year in Grimmory/i })).toBeNull()
    expect(screen.queryByRole('button', { name: /Title in Grimmory/i })).toBeNull()
  })

  it('is absent for a book Grimmory holds faithfully', async () => {
    await open(book())
    expect(screen.queryByRole('button', { name: /in Grimmory/i })).toBeNull()
  })
})
