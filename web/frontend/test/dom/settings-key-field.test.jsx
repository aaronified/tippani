// The Metadata sources block's key rows.
//
// Six API keys, each of which used to carry a permanent second line reading
// "•••••••••• saved". That line spends a row of vertical space restating one bit
// of information in a form that cannot be read: the dots are not the key and are
// not even the right number of characters, because a secret here is write-only
// on purpose and the server never sends it back. The badge carries the same bit
// in no space at all.
//
// What is worth testing is that the box saves what is typed and only that: a box
// that opens with its row must not write a blank over nothing, and a stored key
// is cleared only from behind its pencil.

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'

// The card loads its status and its keys on mount, so the module is mocked
// before it is imported. Each case sets KEYS/STATUS and renders.
let KEYS
let STATUS
let PUTS
let PUT_ANSWER

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => {
    if (method === 'PUT') { PUTS.push([path, body]); return PUT_ANSWER }
    if (path === '/metadata/status') return { ok: true, data: STATUS }
    if (path === '/admin/metadata-keys') return { ok: true, data: KEYS }
    return { ok: true, data: {} }
  }),
}))

// THE BLOCK, NOT THE PAGE IT USED TO BE ON. These rows were a card on Settings
// and are a section of the Metadata screen now; mounting the block directly is
// what the move makes possible, and it is what the cases were always about — the
// old mount rendered a whole settings page to reach six inputs.
const { MetadataSources } = await import('../../src/MetadataSources.jsx')

const ADMIN = { username: 'a', is_admin: true, preferences: {} }

beforeEach(() => {
  KEYS = {}
  STATUS = { tmdb: { source: 'builtin' }, books_lookup: { ok: true } }
  PUTS = []
  PUT_ANSWER = { ok: true, data: {} }
})

// EVERY SUPPLIER ON THE LIST, as GET /metadata/status names them.
const EVERY_SOURCE = ['google', 'openlibrary', 'amazon', 'tmdb', 'tvdb', 'imdb', 'letterboxd', 'igdb', 'wikidata', 'google-images', 'wikimedia', 'fandom']

// THE KEY FIELDS OPEN FROM THEIR SUPPLIER'S ROW. They were a card of their own and
// are a tray under each row of "All sources" now, so the mount hands the block the
// rows (unless a case sent its own) and opens every row's setup, which is what a
// reader does to reach them.
const page = async () => {
  if (!STATUS.sources) {
    STATUS = { ...STATUS, sources: EVERY_SOURCE.map((source) => ({ source, state: 'optional', areas: ['books'], fields: 0, works: 0, people: 0 })) }
  }
  render(<MetadataSources user={ADMIN} onPreferences={() => {}} />)
  await screen.findByText('All sources')
  for (const b of await screen.findAllByRole('button', { name: /^Set up / })) fireEvent.click(b)
  await screen.findByText('TMDB key')
}

const tick = () => screen.getByRole('button', { name: /save tmdb key/i })
const box = () => screen.queryByRole('textbox', { name: 'TMDB key' })

describe('a key row', () => {
  it('still saves what you type into it', async () => {
    await page()
    fireEvent.change(box(), { target: { value: 'k123' } })
    fireEvent.click(tick())
    await waitFor(() => expect(PUTS.some(([p, b]) => p === '/admin/metadata-keys' && b.tmdb_key === 'k123')).toBe(true))
  })

  // A box that opens with the row must not arm a press that writes a blank, and a
  // stored key is not opened for the reader at all: saving its box blank clears it.
  it('arms the tick only for a change, and keeps a stored key shut behind its pencil', async () => {
    KEYS = { tvdb_key_set: true }
    await page()
    expect(tick().disabled).toBe(true)
    fireEvent.click(tick())
    fireEvent.keyDown(box(), { key: 'Enter' })
    expect(PUTS).toEqual([])
    fireEvent.change(box(), { target: { value: 'k123' } })
    expect(tick().disabled).toBe(false)

    expect(screen.queryByRole('textbox', { name: 'TheTVDB key' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Replace the TheTVDB key' }))
    fireEvent.click(screen.getByRole('button', { name: /save thetvdb key/i }))
    await waitFor(() => expect(PUTS).toEqual([['/admin/metadata-keys', { tvdb_key: '' }]]))
  })
})
