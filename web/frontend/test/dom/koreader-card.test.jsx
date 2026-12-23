// THE KOREADER CARD'S COPY BUTTONS, as a reader uses them: press Copy and be told it was copied the way the rest of the
// app tells it, in the pop-up, with nothing added to the card to push what is below it down the page (#157).
//
// DECLARED EXCEPTION: this file knows the network seam every Settings test here fakes — api.js's `json(method, path,
// body)` — the address GET /koreader/setup and its answer's `server_address`, and api.js's `copyText`, which jsdom has
// no clipboard for.
import { afterEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  copyText: vi.fn(async () => true),
  json: vi.fn(async () => ({ ok: true, status: 200, data: { server_address: 'http://box.local:8080', devices: [], steps: {} } })),
}))

const { KOReaderCard } = await import('../../src/koreaderCard.jsx')
const { ToastHost } = await import('../../src/ui.jsx')

afterEach(() => cleanup())

describe('the KOReader card', () => {
  it('says a copy in the pop-up and adds nothing to the card', async () => {
    render(<><KOReaderCard /><ToastHost /></>)
    fireEvent.click(await screen.findByRole('button', { name: 'Copy Server address' }))
    expect(await screen.findByText('copied')).toBeTruthy()
    expect(within(screen.getByRole('region', { name: 'KOReader' })).queryByText('copied')).toBeNull()
  })
})
