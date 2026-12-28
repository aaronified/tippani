// THE AUDIOBOOKSHELF CARD, as a reader uses it: connect, sign in again, choose libraries, press Sync now, disconnect.
//
// WHAT IT PINS, in the reader's words. The card says "Not connected" with three fields until it is connected; connecting
// sends the address, the username and the password and then empties the password field; a connection whose sign-in
// ABS refused says so in words and asks for the password again; a server in offline mode says so; a refusal from the
// server stays on the screen in its own words; the libraries a reader ticks are what Save sends; Sync now asks the server
// at once and says "Sync started" without locking anything; Disconnect returns the card to its fields.
//
// DECLARED EXCEPTION: this file knows the network seam every Settings test here fakes — api.js's `json(method, path,
// body)` — and the addresses and field names the card sends: PUT /integrations/abs {address, username, password}, PUT
// .../libraries {libraries}, POST .../sync, DELETE. They are the only observable result of pressing Connect or Save: the
// card keeps nothing else, and "it sent the password" cannot be seen on a screen. Every other assertion is on what is
// shown.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'

let STATUS
let LIBRARIES
let CALLS
let REFUSE // path+method → error words the fake server answers with

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => {
    CALLS.push({ method, path, body })
    const key = `${method} ${path}`
    if (REFUSE[key]) return { ok: false, status: 400, data: { error: REFUSE[key] } }
    if (key === 'GET /integrations/abs') return { ok: true, status: 200, data: STATUS }
    if (key === 'GET /integrations/abs/libraries') return { ok: true, status: 200, data: { libraries: LIBRARIES } }
    if (key === 'PUT /integrations/abs') {
      STATUS = { connected: true, offline: false, address: body.address, username: body.username, libraries: [], linked: 0, missing: 0, syncing: false }
      return { ok: true, status: 200, data: STATUS }
    }
    if (key === 'PUT /integrations/abs/libraries') {
      STATUS = { ...STATUS, libraries: body.libraries }
      return { ok: true, status: 200, data: STATUS }
    }
    if (key === 'POST /integrations/abs/sync') return { ok: true, status: 202, data: { job_id: 7, running: false } }
    if (key === 'DELETE /integrations/abs') return { ok: true, status: 200, data: { connected: false, offline: false, libraries: [] } }
    return { ok: false, status: 404, data: { error: 'no such route in the test' } }
  }),
}))

const { AudiobookshelfCard } = await import('../../src/absCard.jsx')
const { default: Settings, SECTION_CARDS, SETTINGS_CARDS, sectionOfCard } = await import('../../src/Settings.jsx')
const { entriesFor } = await import('../../src/settingsFind.jsx')

const connected = (extra = {}) => ({
  connected: true, offline: false, address: 'https://abs.example.com', username: 'ana', libraries: ['lib1'],
  last_run_at: new Date(Date.now() - 5 * 60000).toISOString(), last_outcome: 'ok', linked: 12, missing: 2, syncing: false, ...extra,
})
const sent = (method, path) => CALLS.filter((c) => c.method === method && c.path === path)

beforeEach(() => {
  cleanup()
  CALLS = []
  REFUSE = {}
  STATUS = { connected: false, offline: false, libraries: [], linked: 0, missing: 0, syncing: false }
  LIBRARIES = [
    { id: 'lib1', name: 'Novels', media_type: 'book', chosen: true },
    { id: 'lib2', name: 'Essays', media_type: 'book', chosen: false },
    { id: 'pod', name: 'Podcasts', media_type: 'podcast', chosen: false },
  ]
})
afterEach(() => cleanup())

const fill = (label, value) => fireEvent.change(screen.getByLabelText(label), { target: { value } })

describe('the Audiobookshelf card', () => {
  it('starts as Not connected with the three fields and a Connect button', async () => {
    render(<AudiobookshelfCard />)
    expect(await screen.findByText('Not connected')).toBeTruthy()
    expect(screen.getByLabelText('Server address')).toBeTruthy()
    expect(screen.getByLabelText('Username')).toBeTruthy()
    expect(screen.getByPlaceholderText('Only needed to connect or sign in again')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Connect' })).toBeTruthy()
    // Each box has its name written above it, not only said to a screen reader.
    for (const name of ['Server address', 'Username', 'Password']) expect(screen.getByText(name)).toBeTruthy()
    expect(screen.getByText(/Your books and listening progress stay the same here and in Audiobookshelf/)).toBeTruthy()
  })

  it('after a refused connect, marks the boxes still empty and not the one filled', async () => {
    REFUSE['PUT /integrations/abs'] = 'Enter the Audiobookshelf username and password.'
    render(<AudiobookshelfCard />)
    await screen.findByText('Not connected')
    fill('Server address', 'https://abs.example.com')
    const marked = (name) => screen.getByLabelText(name).getAttribute('aria-invalid') === 'true'
    expect(marked('Username')).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: 'Connect' }))
    await screen.findByText('Enter the Audiobookshelf username and password.')
    expect(marked('Username')).toBe(true)
    expect(marked('Password')).toBe(true)
    expect(marked('Server address')).toBe(false)
    fill('Username', 'ana')
    expect(marked('Username')).toBe(false)
  })

  it('connect sends the address, username and password, then empties the password field', async () => {
    render(<AudiobookshelfCard />)
    await screen.findByText('Not connected')
    fill('Server address', ' https://abs.example.com ')
    fill('Username', 'ana')
    fill('Password', 'hunter2')
    fireEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(await screen.findByText('Connected')).toBeTruthy()
    expect(sent('PUT', '/integrations/abs')).toEqual([
      { method: 'PUT', path: '/integrations/abs', body: { address: 'https://abs.example.com', username: 'ana', password: 'hunter2' } },
    ])
    // Connected, the card draws no password field at all, so nothing typed can be left on the screen.
    expect(screen.queryByDisplayValue('hunter2')).toBeNull()
    expect(screen.queryByLabelText('Password')).toBeNull()
    // And it is not waiting in the card to reappear: disconnecting brings the fields back, with an empty password.
    fireEvent.click(await screen.findByRole('button', { name: 'Disconnect' }))
    expect((await screen.findByLabelText('Password')).value).toBe('')
  })

  it('a refused password stays on screen in the server\'s words, and keeps what was typed to try again', async () => {
    REFUSE['PUT /integrations/abs'] = 'Audiobookshelf did not accept that username and password.'
    render(<AudiobookshelfCard />)
    await screen.findByText('Not connected')
    fill('Server address', 'https://abs.example.com')
    fill('Username', 'ana')
    fill('Password', 'wrong')
    fireEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(await screen.findByText('Audiobookshelf did not accept that username and password.')).toBeTruthy()
    expect(screen.getByText('Not connected')).toBeTruthy()
    expect(screen.getByLabelText('Password').value).toBe('wrong')
  })

  it('needs signing in again: says so in words, keeps the address and username, offers Sign in', async () => {
    STATUS = connected({ needs_login: true })
    render(<AudiobookshelfCard />)
    expect(await screen.findByText('Needs signing in again')).toBeTruthy()
    expect(screen.getByText(/refused the saved sign-in/)).toBeTruthy()
    expect(screen.getByLabelText('Server address').value).toBe('https://abs.example.com')
    expect(screen.getByLabelText('Username').value).toBe('ana')
    fill('Password', 'new-secret')
    // The libraries are not asked for while the sign-in is dead: the server would refuse. Filling a box has run
    // whatever the card does on its first draw, so a request it was going to make then has been made.
    expect(sent('GET', '/integrations/abs/libraries').length).toBe(0)
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByText('Connected')).toBeTruthy()
    // "Connected" is drawn before the libraries are asked for, so the count waits for the list they bring.
    await screen.findByLabelText('Novels')
    expect(sent('PUT', '/integrations/abs')[0].body).toEqual({ address: 'https://abs.example.com', username: 'ana', password: 'new-secret' })
    expect(sent('GET', '/integrations/abs/libraries').length).toBe(1)
  })

  it('offline mode shows its warning', async () => {
    STATUS = { connected: false, offline: true, libraries: [], linked: 0, missing: 0, syncing: false }
    render(<AudiobookshelfCard />)
    expect(await screen.findByText('Offline mode is on, so Audiobookshelf is not contacted.')).toBeTruthy()
  })

  it('connected: lists the book libraries ticked as the server has them, and the last sync in words', async () => {
    STATUS = connected()
    render(<AudiobookshelfCard />)
    expect(await screen.findByLabelText('Novels')).toBeTruthy()
    expect(screen.getByLabelText('Novels').checked).toBe(true)
    expect(screen.getByLabelText('Essays').checked).toBe(false)
    expect(screen.getByLabelText('Podcasts').disabled).toBe(true)
    expect(screen.getByText('(not books)')).toBeTruthy()
    expect(screen.getByText(/Last sync 5 min ago: 12 books linked, 2 missing\. Runs every 15 minutes\./)).toBeTruthy()
  })

  it('Save sends the ids that are ticked', async () => {
    STATUS = connected()
    render(<AudiobookshelfCard />)
    fireEvent.click(await screen.findByLabelText('Essays'))
    fireEvent.click(screen.getByLabelText('Novels'))
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(await screen.findByText('Libraries saved.')).toBeTruthy()
    expect(sent('PUT', '/integrations/abs/libraries').map((c) => c.body)).toEqual([{ libraries: ['lib2'] }])
  })

  it('Sync now asks the server once, says Sync started, and never greys a button', async () => {
    STATUS = connected()
    render(<AudiobookshelfCard />)
    await screen.findByLabelText('Novels')
    const press = screen.getByRole('button', { name: 'Sync now' })
    fireEvent.click(press)
    expect(await screen.findByText('Sync started')).toBeTruthy()
    expect(sent('POST', '/integrations/abs/sync').length).toBe(1)
    for (const name of ['Sync now', 'Save', 'Disconnect']) {
      expect(screen.getByRole('button', { name }).disabled, name).toBe(false)
    }
  })

  it('a running sync says so', async () => {
    STATUS = connected({ syncing: true, job_id: 7 })
    render(<AudiobookshelfCard />)
    expect(await screen.findByText(/Syncing now\./)).toBeTruthy()
  })

  it('a refused Sync now stays on the screen in the server\'s words', async () => {
    STATUS = connected()
    REFUSE['POST /integrations/abs/sync'] = 'Choose at least one Audiobookshelf library first.'
    render(<AudiobookshelfCard />)
    await screen.findByLabelText('Novels')
    fireEvent.click(screen.getByRole('button', { name: 'Sync now' }))
    expect(await screen.findByText('Choose at least one Audiobookshelf library first.')).toBeTruthy()
    expect(screen.queryByText('Sync started')).toBeNull()
  })

  it('Disconnect asks the server and returns to the fields, with the address still there', async () => {
    STATUS = connected()
    render(<AudiobookshelfCard />)
    await screen.findByLabelText('Novels')
    fireEvent.click(screen.getByRole('button', { name: 'Disconnect' }))
    expect(await screen.findByText('Not connected')).toBeTruthy()
    expect(sent('DELETE', '/integrations/abs').length).toBe(1)
    expect(screen.queryByLabelText('Novels')).toBeNull()
    expect(screen.getByRole('button', { name: 'Connect' })).toBeTruthy()
  })
})

describe('the Audiobookshelf card on Settings', () => {
  it('is registered, on the Connections section, and found by its own words', () => {
    expect(SETTINGS_CARDS).toContain('abs')
    expect(sectionOfCard('abs')).toBe('connections')
    expect(SECTION_CARDS.connections).toContain('abs')
    // The words are the server's to match (settings_search_test.go); what is this
    // app's is where the id it answers with leads.
    expect(entriesFor(['audiobookshelf'], false).map((e) => [e.key, e.section])).toEqual([['abs', 'connections']])
  })

  it('is drawn for a reader who is not an admin', async () => {
    render(<Settings user={{ username: 'a', is_admin: false, preferences: {} }} onPreferences={() => {}} update={null} onUpdateInfo={() => {}} section="connections" />)
    expect(await screen.findByText('Not connected')).toBeTruthy()
  })
})
