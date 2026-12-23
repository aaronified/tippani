// THE SPEECH MODELS CARD, as an admin uses it: see which models are on the server, fetch one, watch it, remove one.
//
// WHAT IT PINS, in the admin's words. The card says "1 of 2 ready" and names each model with its size, its licence behind
// the model's own "i" and not on the row; a
// model that is not on the server has Fetch to server and no Remove; a ready one has Remove from server and no Fetch; a
// fetching one links to Jobs and has neither, and there is no Stop anywhere; Fetch and Remove act on the model whose
// row they are in; Remove asks nothing first; a failed model, an offline server, a refusal and a model still being
// fetched all stay on the card, under the model they are about, in the server's own words and never as a toast; no button is greyed while a request is
// out; the card asks again by itself while a model is fetching and stops when none is; a reader who is not an admin has
// no card on Settings; a server that has no such route draws nothing.
//
// DECLARED EXCEPTION: this file knows the network seam every Settings test here fakes — api.js's `json(method, path,
// body)` — and the addresses the card sends: GET /models/speech, POST /admin/models/speech/{id}/fetch, DELETE
// /admin/models/speech/{id}. Pressing Fetch or Remove has no other observable result than the request, because the
// fake server is what changes the model's state. "It asked again by itself" is likewise only visible as a second GET,
// the timer being the thing under test, so it runs on fake timers. Every other assertion is on what is shown.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'

const TINY = 'whisper-tiny.en-int8'
const BASE = 'whisper-base.en-int8'
const LICENCE = 'Whisper model: Apache-2.0 (OpenAI). Silero voice-activity model: MIT.'

let MODELS
let CALLS
let REFUSE // "METHOD path" → {status, error} the fake server answers with
let HOLD // "METHOD path" → a promise the fake server waits on before answering

const model = (id, state, extra = {}) => ({
  id, language: 'en', state, message: '', files: [], licence: LICENCE, source: 'https://huggingface.co/x',
  size_bytes: id === TINY ? 104_270_000 : 161_450_000, ...extra,
})

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => {
    CALLS.push({ method, path, body })
    const key = `${method} ${path}`
    if (HOLD[key]) await HOLD[key]
    if (REFUSE[key]) return { ok: false, status: REFUSE[key].status, data: { error: REFUSE[key].error } }
    if (key === 'GET /integrations/abs') return { ok: true, status: 200, data: { connected: false, offline: false, libraries: [], linked: 0, missing: 0, syncing: false } }
    if (key === 'GET /models/speech') return { ok: true, status: 200, data: { models: MODELS } }
    let m = key.match(/^POST \/admin\/models\/speech\/([^/]+)\/fetch$/)
    if (m) {
      MODELS = MODELS.map((x) => (x.id === m[1] ? { ...x, state: 'fetching' } : x))
      return { ok: true, status: 202, data: { job_id: 3, running: true, state: 'fetching' } }
    }
    m = key.match(/^DELETE \/admin\/models\/speech\/([^/]+)$/)
    if (m) {
      MODELS = MODELS.map((x) => (x.id === m[1] ? { ...x, state: 'absent' } : x))
      return { ok: true, status: 200, data: {} }
    }
    return { ok: false, status: 404, data: { error: 'no such route in the test' } }
  }),
}))

const { SpeechModelsCard } = await import('../../src/speechModelsCard.jsx')
const { default: Settings, SECTION_CARDS, SETTINGS_CARDS, sectionOfCard, settingsMatches } = await import('../../src/Settings.jsx')

const sent = (method, pathPart) => CALLS.filter((c) => c.method === method && c.path.includes(pathPart))
const rowOf = (name) => screen.getByRole('listitem', { name })
const inRow = (name, button) => within(rowOf(name)).queryByRole('button', { name: button })

const SMALL = 'English, small (tiny.en)'
const LARGER = 'English, larger (base.en)'

beforeEach(() => {
  cleanup()
  CALLS = []
  REFUSE = {}
  HOLD = {}
  MODELS = [model(TINY, 'absent'), model(BASE, 'ready')]
})
afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

describe('the speech models card', () => {
  it('counts what is ready, names each model with its size, and keeps the licence behind the model\'s i', async () => {
    render(<SpeechModelsCard />)
    expect(await screen.findByText('1 of 2 ready')).toBeTruthy()
    expect(screen.getByText('Speech models')).toBeTruthy()
    expect(screen.getByText(/The Tippani app on a phone downloads its own speech model from this server/)).toBeTruthy()
    expect(rowOf(SMALL).textContent).toContain('about 104 MB · Not on the server')
    expect(rowOf(LARGER).textContent).toContain('about 161 MB · Ready')
    expect(screen.getByText('Disk used: 161 MB. Models are not included in backups.')).toBeTruthy()
    expect(screen.queryByText(/Apache-2\.0/)).toBeNull()
    fireEvent.click(within(rowOf(SMALL)).getByRole('button', { name: `More information: Licences: ${SMALL}` }))
    expect(await screen.findByText(`From Hugging Face. ${LICENCE}`)).toBeTruthy()
  })

  it('each state wears its own words and the one action that fits, and nothing offers to stop a fetch', async () => {
    MODELS = [model(TINY, 'absent'), model(BASE, 'ready')]
    const { unmount } = render(<SpeechModelsCard />)
    await screen.findByText('1 of 2 ready')
    expect(within(rowOf(SMALL)).getByText('Not on the server')).toBeTruthy()
    expect(inRow(SMALL, 'Fetch to server')).toBeTruthy()
    expect(inRow(SMALL, 'Remove from server')).toBeNull()
    expect(within(rowOf(LARGER)).getByText('Ready')).toBeTruthy()
    expect(inRow(LARGER, 'Remove from server')).toBeTruthy()
    expect(inRow(LARGER, 'Fetch to server')).toBeNull()
    unmount()

    MODELS = [model(TINY, 'fetching'), model(BASE, 'failed', { message: 'The file from Hugging Face did not match its checksum, so nothing was kept.' })]
    render(<SpeechModelsCard onJobs={() => {}} />)
    await screen.findByText('Fetching')
    expect(inRow(SMALL, 'Fetch to server')).toBeNull()
    expect(inRow(SMALL, 'Remove from server')).toBeNull()
    expect(within(rowOf(SMALL)).getByRole('button', { name: 'View job' })).toBeTruthy()
    expect(within(rowOf(LARGER)).getByText('Failed')).toBeTruthy()
    expect(inRow(LARGER, 'Fetch to server')).toBeTruthy()
    expect(screen.queryByRole('button', { name: /stop/i })).toBeNull()
  })

  it('View job opens Settings > Jobs', async () => {
    MODELS = [model(TINY, 'fetching'), model(BASE, 'ready')]
    const onJobs = vi.fn()
    render(<SpeechModelsCard onJobs={onJobs} />)
    fireEvent.click(await screen.findByRole('button', { name: 'View job' }))
    expect(onJobs).toHaveBeenCalledTimes(1)
  })

  it('Fetch to server posts to that model\'s own fetch address and the row turns to Fetching', async () => {
    render(<SpeechModelsCard />)
    await screen.findByText('1 of 2 ready')
    fireEvent.click(inRow(SMALL, 'Fetch to server'))
    expect(await within(rowOf(SMALL)).findByText('Fetching')).toBeTruthy()
    expect(sent('POST', '/fetch').map((c) => c.path)).toEqual([`/admin/models/speech/${TINY}/fetch`])
    expect(sent('DELETE', '/').length).toBe(0)
  })

  it('Remove from server sends DELETE at once, with no dialog, and says phones keep their copy', async () => {
    const confirm = vi.spyOn(globalThis, 'confirm').mockReturnValue(false)
    render(<SpeechModelsCard />)
    await screen.findByText('1 of 2 ready')
    fireEvent.click(inRow(LARGER, 'Remove from server'))
    expect(await screen.findByText('Removed from the server. Phones that already downloaded it keep it.')).toBeTruthy()
    expect(sent('DELETE', '/').map((c) => c.path)).toEqual([`/admin/models/speech/${BASE}`])
    expect(confirm).not.toHaveBeenCalled()
    expect(within(rowOf(LARGER)).getByText('Not on the server')).toBeTruthy()
    expect(screen.getByText('0 of 2 ready')).toBeTruthy()
    confirm.mockRestore()
  })

  it('a failed model keeps the server\'s own words on the card', async () => {
    MODELS = [model(TINY, 'failed', { message: 'The file tiny.en-decoder.int8.onnx from Hugging Face is not the file this version of Tippani expects, so nothing was kept.' }), model(BASE, 'absent')]
    render(<SpeechModelsCard />)
    expect(await screen.findByText(/is not the file this version of Tippani expects, so nothing was kept\./)).toBeTruthy()
  })

  it.each([
    ['offline mode (503)', 503, 'This server is switched to offline mode, so it cannot download the speech model.'],
    ['a reader who is not an admin (403)', 403, 'Only an admin can do that.'],
  ])('a refused fetch because of %s is said under the model pressed, in the server\'s words, and no toast is raised', async (_n, status, words) => {
    REFUSE[`POST /admin/models/speech/${TINY}/fetch`] = { status, error: words }
    render(<SpeechModelsCard />)
    await screen.findByText('1 of 2 ready')
    fireEvent.click(inRow(SMALL, 'Fetch to server'))
    expect(await within(rowOf(SMALL)).findByText(words)).toBeTruthy()
    expect(within(rowOf(SMALL)).getByText('Not on the server')).toBeTruthy()
    expect(screen.queryByRole('alert', { name: /toast/i })).toBeNull()
  })

  it('a Remove refused while the model is fetching (409) stays on the card in the server\'s words', async () => {
    const words = 'That model is being fetched right now, so it cannot be removed.'
    REFUSE[`DELETE /admin/models/speech/${BASE}`] = { status: 409, error: words }
    render(<SpeechModelsCard />)
    await screen.findByText('1 of 2 ready')
    fireEvent.click(inRow(LARGER, 'Remove from server'))
    expect(await within(rowOf(LARGER)).findByText(words)).toBeTruthy()
    expect(within(rowOf(LARGER)).getByText('Ready')).toBeTruthy()
  })

  it('never greys a button while a request is out, and a second press on the running one is ignored', async () => {
    let release
    HOLD[`POST /admin/models/speech/${TINY}/fetch`] = new Promise((r) => { release = r })
    render(<SpeechModelsCard />)
    await screen.findByText('1 of 2 ready')
    const fetchIt = inRow(SMALL, 'Fetch to server')
    fireEvent.click(fetchIt)
    fireEvent.click(fetchIt)
    fireEvent.click(fetchIt)
    expect(sent('POST', '/fetch').length).toBe(1)
    expect(fetchIt.disabled).toBe(false)
    expect(inRow(LARGER, 'Remove from server').disabled).toBe(false)
    release()
    expect(await within(rowOf(SMALL)).findByText('Fetching')).toBeTruthy()
    expect(sent('POST', '/fetch').length).toBe(1)
  })

  it('asks again by itself while a model is fetching, and stops once none is', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    MODELS = [model(TINY, 'fetching'), model(BASE, 'absent')]
    render(<SpeechModelsCard />)
    await screen.findByText('Fetching')
    const asked = () => sent('GET', '/models/speech').length
    expect(asked()).toBe(1)
    await act(async () => { await vi.advanceTimersByTimeAsync(3100) })
    expect(asked()).toBe(2)
    MODELS = [model(TINY, 'ready'), model(BASE, 'absent')]
    await act(async () => { await vi.advanceTimersByTimeAsync(3100) })
    expect(await screen.findByText('1 of 2 ready')).toBeTruthy()
    const settled = asked()
    await act(async () => { await vi.advanceTimersByTimeAsync(20000) })
    expect(asked()).toBe(settled)
  })

  it('does not ask again while nothing is fetching', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    render(<SpeechModelsCard />)
    await screen.findByText('1 of 2 ready')
    await act(async () => { await vi.advanceTimersByTimeAsync(20000) })
    expect(sent('GET', '/models/speech').length).toBe(1)
  })

  it('draws nothing when the server has no such route', async () => {
    REFUSE['GET /models/speech'] = { status: 404, error: 'not found' }
    const { container } = render(<SpeechModelsCard />)
    await waitFor(() => expect(sent('GET', '/models/speech').length).toBe(1))
    expect(container.textContent).toBe('')
  })
})

describe('the speech models card on Settings', () => {
  const settings = (is_admin) => render(
    <Settings user={{ username: 'a', is_admin, preferences: {} }} onPreferences={() => {}} update={null} onUpdateInfo={() => {}} section="server" />,
  )

  it('is registered on the Server section and found by its own words', () => {
    expect(SETTINGS_CARDS).toContain('speech')
    expect(sectionOfCard('speech')).toBe('server')
    expect(SECTION_CARDS.server).toContain('speech')
    expect(settingsMatches('speech', 'speech')).toBe(true)
    expect(settingsMatches('speech', 'zebra')).toBe(false)
  })

  it('is drawn for an admin', async () => {
    settings(true)
    expect(await screen.findByText('1 of 2 ready')).toBeTruthy()
  })

  it('is not drawn, and not even asked for, when the reader is not an admin', async () => {
    settings(false)
    expect(await screen.findByText('Not connected')).toBeTruthy() // the page is up: Audiobookshelf is every reader's
    expect(screen.queryByText('Speech models')).toBeNull()
    expect(sent('GET', '/models/speech').length).toBe(0)
  })
})
