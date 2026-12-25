// A picture found for a cast row is captioned with its supplier's name, not with the word the server
// files it under.
//
// WHY (#215, W-264). The strip printed "google" and "amazon" under the pictures and named each button
// "Use this picture from google" — and that "google" is a web image search, which the cover picker
// beside it calls Google Images.
//
// WHAT THE TEST KNOWS, DECLARED: the panel reads a work's cast from `GET /movies/{id}/cast` as `cast`
// rows of `id`, `character` and `actor`, and its pictures from `/images/search` as `images` of `url`
// and `source`. No supplier can be reached from a test, so the answer is stubbed here.

import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path) => {
    if (method === 'GET' && path.endsWith('/cast')) {
      return { ok: true, data: { cast: [{ id: 11, character: 'Ada Ferrow', actor: 'Ines Quill' }], actor_role: 'actor' } }
    }
    if (method === 'GET') return { ok: true, data: { people: [] } }
    if (path === '/images/search') {
      return {
        ok: true,
        data: {
          images: [{ url: 'https://img.example/one.jpg', source: 'google' }, { url: 'https://img.example/two.jpg', source: 'amazon' }],
          sources: { google: true, amazon: true },
        },
      }
    }
    return { ok: true, data: {} }
  }),
}))

const { CastSection } = await import('../../src/cast.jsx')

describe('the pictures offered for a cast row', () => {
  it('name their suppliers as the rest of the app does', async () => {
    render(<CastSection kind="movies" item={{ id: 7, title: 'Sluice', media_type: 'movie' }} onChanged={() => {}} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Picture for Ada Ferrow' }))
    fireEvent.click(screen.getByRole('button', { name: 'search images' }))

    const fromWeb = await screen.findByRole('button', { name: 'Use this picture from Google Images' })
    const fromShop = screen.getByRole('button', { name: 'Use this picture from Amazon' })
    expect(fromWeb.textContent).toBe('Google Images')
    expect(fromShop.textContent).toBe('Amazon')
  })
})
