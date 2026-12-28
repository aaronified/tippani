// THE GRIMMORY CARD, as a reader uses it: connect, sign in again, choose libraries, press Sync now, say how many stars
// Grimmory counts to, switch sending on, disconnect.
//
// WHAT IT PINS, in the reader's words. The card says "Not connected" with three fields until it is connected; connecting
// sends the address, the username and the password and then empties the password field; a connection whose sign-in
// Grimmory refused says so in words and asks for the password again; a server in offline mode says so; a refusal from the
// server stays on the screen in its own words, a Grimmory validation message included; the libraries a reader ticks are
// what Save sends; Sync now asks at once and says "Sync started" without locking anything; the scale and the sending
// switch each save through one PATCH and show the words the server answers with; Disconnect returns the card to its fields.
//
// DECLARED EXCEPTION: this file knows the network seam every Settings test here fakes — api.js's `json(method, path,
// body)` — and the addresses and field names the card sends: PUT /integrations/grimmory {address, username, password},
// PUT .../libraries {libraries}, POST .../sync, PATCH {rating_scale | push | push_metadata}, DELETE. They are the only observable result of
// pressing Connect, Save or a switch: "it sent the password" cannot be seen on a screen. Every other assertion is on what
// is shown.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'

let STATUS
let LIBRARIES
let CALLS
let REFUSE // path+method → error words the fake server answers with

const RATING_WORDS = {
  0: "Nothing is taken from Grimmory as your rating until you say how many stars your own Grimmory rating counts to. The ratings of the sites it looks books up on are kept as provider ratings, not as yours.",
  10: 'Your Grimmory rating is out of 10.',
}
const PUSH_OFF = 'Nothing is sent to Grimmory.'
const PUSH_ON = 'Your reading state and book ratings are sent at each sync.'
const words = (s) => ({ ...s, rating_words: RATING_WORDS[s.rating_scale ?? 0], push_words: s.push ? PUSH_ON : PUSH_OFF })

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => {
    CALLS.push({ method, path, body })
    const key = `${method} ${path}`
    if (REFUSE[key]) return { ok: false, status: 400, data: { error: REFUSE[key] } }
    if (key === 'GET /integrations/grimmory') return { ok: true, status: 200, data: words(STATUS) }
    if (key === 'GET /integrations/grimmory/libraries') return { ok: true, status: 200, data: { libraries: LIBRARIES } }
    if (key === 'PUT /integrations/grimmory') {
      STATUS = { connected: true, offline: false, address: body.address, username: body.username, libraries: [], linked: 0, missing: 0, syncing: false, rating_scale: 10, push: false }
      return { ok: true, status: 200, data: words(STATUS) }
    }
    if (key === 'PUT /integrations/grimmory/libraries') {
      STATUS = { ...STATUS, libraries: body.libraries }
      return { ok: true, status: 200, data: words(STATUS) }
    }
    if (key === 'PATCH /integrations/grimmory') {
      STATUS = { ...STATUS, ...body }
      return { ok: true, status: 200, data: words(STATUS) }
    }
    if (key === 'POST /integrations/grimmory/sync') return { ok: true, status: 202, data: { job_id: 7, running: false } }
    if (key === 'DELETE /integrations/grimmory') return { ok: true, status: 200, data: { connected: false, offline: false, libraries: [] } }
    return { ok: false, status: 404, data: { error: 'no such route in the test' } }
  }),
}))

const { GrimmoryCard } = await import('../../src/grimmoryCard.jsx')
const { default: Settings, SECTION_CARDS, SETTINGS_CARDS, sectionOfCard } = await import('../../src/Settings.jsx')
const { entriesFor } = await import('../../src/settingsFind.jsx')

const connected = (extra = {}) => ({
  connected: true, offline: false, address: 'https://grimmory.example.com', username: 'aro', libraries: ['lib1'],
  last_run_at: new Date(Date.now() - 5 * 60000).toISOString(), last_outcome: 'ok', linked: 412, missing: 2, syncing: false,
  rating_scale: 10, push: false, ...extra,
})
const sent = (method, path) => CALLS.filter((c) => c.method === method && c.path === path)

beforeEach(() => {
  cleanup()
  CALLS = []
  REFUSE = {}
  STATUS = { connected: false, offline: false, libraries: [], linked: 0, missing: 0, syncing: false, rating_scale: 0, push: false }
  LIBRARIES = [
    { id: 'lib1', name: 'Books', chosen: true },
    { id: 'lib2', name: 'Comics', chosen: false },
  ]
})
afterEach(() => cleanup())

const fill = (label, value) => fireEvent.change(screen.getByLabelText(label), { target: { value } })

describe('the Grimmory card', () => {
  it('starts as Not connected with the three fields and a Connect button', async () => {
    render(<GrimmoryCard />)
    expect(await screen.findByText('Not connected')).toBeTruthy()
    expect(screen.getByLabelText('Server address')).toBeTruthy()
    expect(screen.getByLabelText('Username')).toBeTruthy()
    expect(screen.getByPlaceholderText('To connect or sign in again')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Connect' })).toBeTruthy()
    // Each box has its name written above it, not only said to a screen reader.
    for (const name of ['Server address', 'Username', 'Password']) expect(screen.getByText(name)).toBeTruthy()
    expect(screen.getByText(/your password is not kept/)).toBeTruthy()
  })

  it('after a refused connect, marks the boxes still empty and not the one filled', async () => {
    REFUSE['PUT /integrations/grimmory'] = 'Enter the Grimmory username and password.'
    render(<GrimmoryCard />)
    await screen.findByText('Not connected')
    fill('Server address', 'https://grimmory.example.com')
    const marked = (name) => screen.getByLabelText(name).getAttribute('aria-invalid') === 'true'
    expect(marked('Username')).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: 'Connect' }))
    await screen.findByText('Enter the Grimmory username and password.')
    expect(marked('Username')).toBe(true)
    expect(marked('Password')).toBe(true)
    expect(marked('Server address')).toBe(false)
    fill('Username', 'ana')
    expect(marked('Username')).toBe(false)
  })

  it('connect sends the address, username and password, then empties the password field', async () => {
    render(<GrimmoryCard />)
    await screen.findByText('Not connected')
    fill('Server address', ' https://grimmory.example.com ')
    fill('Username', 'aro')
    fill('Password', 'hunter2')
    fireEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(await screen.findByText('Connected')).toBeTruthy()
    expect(sent('PUT', '/integrations/grimmory')).toEqual([
      { method: 'PUT', path: '/integrations/grimmory', body: { address: 'https://grimmory.example.com', username: 'aro', password: 'hunter2' } },
    ])
    // Connected, the card draws no password field at all, so nothing typed can be left on the screen.
    expect(screen.queryByDisplayValue('hunter2')).toBeNull()
    expect(screen.queryByLabelText('Password')).toBeNull()
    fireEvent.click(await screen.findByRole('button', { name: 'Disconnect' }))
    expect((await screen.findByLabelText('Password')).value).toBe('')
  })

  it("a refusal stays on screen in the server's words, a Grimmory validation message included, and keeps what was typed", async () => {
    REFUSE['PUT /integrations/grimmory'] = 'Grimmory did not accept that: Validation error: username: Username must not be blank'
    render(<GrimmoryCard />)
    await screen.findByText('Not connected')
    fill('Server address', 'https://grimmory.example.com')
    fill('Password', 'wrong')
    fireEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(await screen.findByText(/Username must not be blank/)).toBeTruthy()
    expect(screen.getByText('Not connected')).toBeTruthy()
    expect(screen.getByLabelText('Password').value).toBe('wrong')
  })

  it('needs signing in again: says so in words, keeps the address and username, offers Sign in', async () => {
    STATUS = connected({ needs_login: true })
    render(<GrimmoryCard />)
    expect(await screen.findByText('Needs signing in again')).toBeTruthy()
    expect(screen.getByText(/refused the saved sign-in/)).toBeTruthy()
    expect(screen.getByLabelText('Server address').value).toBe('https://grimmory.example.com')
    expect(screen.getByLabelText('Username').value).toBe('aro')
    fill('Password', 'new-secret')
    // The libraries are not asked for while the sign-in is dead: the server would refuse. Filling a box has run
    // whatever the card does on its first draw, so a request it was going to make then has been made.
    expect(sent('GET', '/integrations/grimmory/libraries').length).toBe(0)
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByText('Connected')).toBeTruthy()
    // "Connected" is drawn before the libraries are asked for, so the count waits for the list they bring.
    await screen.findByLabelText('Books')
    expect(sent('PUT', '/integrations/grimmory')[0].body).toEqual({ address: 'https://grimmory.example.com', username: 'aro', password: 'new-secret' })
    expect(sent('GET', '/integrations/grimmory/libraries').length).toBe(1)
  })

  it('offline mode shows its warning', async () => {
    STATUS = { connected: false, offline: true, libraries: [], linked: 0, missing: 0, syncing: false }
    render(<GrimmoryCard />)
    expect(await screen.findByText('Offline mode is on, so Grimmory is not contacted.')).toBeTruthy()
  })

  it('connected: lists the libraries ticked as the server has them, and the last sync in words', async () => {
    STATUS = connected({ last_message: '3 books made, 1 joined to books you had' })
    render(<GrimmoryCard />)
    expect(await screen.findByLabelText('Books')).toBeTruthy()
    expect(screen.getByLabelText('Books').checked).toBe(true)
    expect(screen.getByLabelText('Comics').checked).toBe(false)
    expect(screen.getByText('Last sync 5 min ago: 412 books linked, 2 missing.')).toBeTruthy()
    // What the sync did, in the server's own words.
    expect(screen.getByText('3 books made, 1 joined to books you had')).toBeTruthy()
  })

  it('Save sends the ids that are ticked', async () => {
    STATUS = connected()
    render(<GrimmoryCard />)
    fireEvent.click(await screen.findByLabelText('Comics'))
    fireEvent.click(screen.getByLabelText('Books'))
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(await screen.findByText('Libraries saved.')).toBeTruthy()
    expect(sent('PUT', '/integrations/grimmory/libraries').map((c) => c.body)).toEqual([{ libraries: ['lib2'] }])
  })

  it('Sync now asks the server once, says Sync started, and never greys a button', async () => {
    STATUS = connected()
    render(<GrimmoryCard />)
    await screen.findByLabelText('Books')
    fireEvent.click(screen.getByRole('button', { name: 'Sync now' }))
    expect(await screen.findByText('Sync started')).toBeTruthy()
    expect(sent('POST', '/integrations/grimmory/sync').length).toBe(1)
    for (const name of ['Sync now', 'Save', 'Disconnect']) {
      expect(screen.getByRole('button', { name }).disabled, name).toBe(false)
    }
  })

  it("a refused Sync now stays on the screen in the server's words", async () => {
    STATUS = connected()
    REFUSE['POST /integrations/grimmory/sync'] = 'Choose at least one Grimmory library first.'
    render(<GrimmoryCard />)
    await screen.findByLabelText('Books')
    fireEvent.click(screen.getByRole('button', { name: 'Sync now' }))
    expect(await screen.findByText('Choose at least one Grimmory library first.')).toBeTruthy()
    expect(screen.queryByText('Sync started')).toBeNull()
  })

  it('a failed sync says why, in the words the server kept', async () => {
    STATUS = connected({ last_outcome: 'failed', last_message: 'Grimmory did not answer. Check the address and that the server is running' })
    render(<GrimmoryCard />)
    expect(await screen.findByText(/Last sync failed: Grimmory did not answer/)).toBeTruthy()
  })

  it('has no rating scale to choose: Grimmory counts out of 10', async () => {
    STATUS = connected({ rating_scale: 10 })
    render(<GrimmoryCard />)
    expect(await screen.findByText(PUSH_OFF)).toBeTruthy()
    expect(screen.queryByRole('tab', { name: '10 stars' })).toBeNull()
    expect(screen.queryByRole('tab', { name: '5 stars' })).toBeNull()
    expect(screen.queryByRole('tab', { name: 'Not said' })).toBeNull()
    expect(screen.queryByText(RATING_WORDS[10])).toBeNull()
  })

  it('sending is off at first, says what it does, and one press switches it on', async () => {
    STATUS = connected()
    render(<GrimmoryCard />)
    expect(await screen.findByText(PUSH_OFF)).toBeTruthy()
    const ratings = within(screen.getByRole('group', { name: 'Ratings' }))
    expect(ratings.getByRole('tab', { name: 'Off' }).getAttribute('aria-selected')).toBe('true')
    fireEvent.click(ratings.getByRole('tab', { name: 'On' }))
    expect(await screen.findByText(PUSH_ON)).toBeTruthy()
    expect(sent('PATCH', '/integrations/grimmory').map((c) => c.body)).toEqual([{ push: true }])
    expect(screen.getByText('Sending on.')).toBeTruthy()
  })

  it('sending details is its own switch, off at first, and one press switches only it on', async () => {
    STATUS = connected()
    render(<GrimmoryCard />)
    const details = within(await screen.findByRole('group', { name: 'Book details' }))
    expect(details.getByRole('tab', { name: 'Off' }).getAttribute('aria-selected')).toBe('true')
    expect(screen.getByText(/Nothing about a book's title, series, year or description is sent/)).toBeTruthy()
    fireEvent.click(details.getByRole('tab', { name: 'On' }))
    expect(await screen.findByText('Sending details on.')).toBeTruthy()
    expect(sent('PATCH', '/integrations/grimmory').map((c) => c.body)).toEqual([{ push_metadata: true }])
  })

  it("a refused setting stays on the screen in the server's words", async () => {
    STATUS = connected()
    REFUSE['PATCH /integrations/grimmory'] = 'Grimmory is not connected.'
    render(<GrimmoryCard />)
    await screen.findByText(PUSH_OFF)
    fireEvent.click(within(screen.getByRole('group', { name: 'Ratings' })).getByRole('tab', { name: 'On' }))
    expect(await screen.findByText('Grimmory is not connected.')).toBeTruthy()
  })

  it('says that audiobook ratings stay in Tippani', async () => {
    STATUS = connected()
    render(<GrimmoryCard />)
    expect(await screen.findByText(/Audiobook ratings stay in Tippani/)).toBeTruthy()
  })

  it('Disconnect asks the server and returns to the fields', async () => {
    STATUS = connected()
    render(<GrimmoryCard />)
    await screen.findByLabelText('Books')
    fireEvent.click(screen.getByRole('button', { name: 'Disconnect' }))
    expect(await screen.findByText('Not connected')).toBeTruthy()
    expect(sent('DELETE', '/integrations/grimmory').length).toBe(1)
    expect(screen.queryByLabelText('Books')).toBeNull()
    expect(screen.getByRole('button', { name: 'Connect' })).toBeTruthy()
  })
})

describe('the Grimmory card on Settings', () => {
  it('is registered, on the Connections section, and found by its own words', () => {
    expect(SETTINGS_CARDS).toContain('grimmory')
    expect(sectionOfCard('grimmory')).toBe('connections')
    expect(SECTION_CARDS.connections).toContain('grimmory')
    // The words are the server's to match (settings_search_test.go); what is this
    // app's is where the id it answers with leads.
    expect(entriesFor(['grimmory'], false).map((e) => [e.key, e.section])).toEqual([['grimmory', 'connections']])
  })

  it('is drawn for a reader who is not an admin', async () => {
    render(<Settings user={{ username: 'a', is_admin: false, preferences: {} }} onPreferences={() => {}} update={null} onUpdateInfo={() => {}} section="connections" />)
    // Both connection cards say "Not connected" here, so it is the Grimmory card's own title that proves it is drawn.
    expect(await screen.findByText('Grimmory')).toBeTruthy()
  })
})
