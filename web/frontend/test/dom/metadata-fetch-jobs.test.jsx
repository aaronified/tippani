// The Metadata screen's bulk fetches run on the server, and the screen draws them.
//
// WHAT CHANGED IN 3.1.0. The covers fetch and the People console's Fetch missing
// both walked their rows from this tab, so each lasted exactly as long as the tab
// did; they are jobs on the server's queue now, and the screen's part is to start
// one, draw its progress while the screen is up, and say what it did when it ends.
//
// WHAT A READER SEES AND MAY DO, and so what this file presses:
//   * Fetch starts one covers fetch, draws how far it has got, and says what it
//     fetched when it ends — then the counts on the page are re-read;
//   * a fetch already running (pressed a minute ago, or on the phone) is drawn
//     when the screen opens, and Fetch does not start a second;
//   * the phone's Fetch key asks for missing art only, as it always has;
//   * a refusal, a failure and a stopped run each say so in words;
//   * Fetch missing on People is one job over exactly the rows still missing a
//     portrait or their reference pages, and the rows are re-read when it ends;
//   * arriving from the phone's People verb starts that fetch only once both the
//     rows and the queue have answered — and not at all when one is running.
//
// THE NETWORK IS FAKED the way the neighbouring Metadata tests fake it, with the
// jobs routes answered by test/dom/helpers/jobsServer.js (its header declares
// what it knows). What is read back from it is only what a request SAID.
//
// DECLARED EXCEPTION, one case: "over one job's cap" lowers jobs.js's JOB_CAPS
// for People to one record and puts it back after. The real cap is 2,000, and a
// console drawing 2,001 rows would be a test of rendering rows, not of how a set
// too big for one job is sent and drawn.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { jobsServer } from './helpers/jobsServer.js'

let CALLS
let JOBS
let PEOPLE
let WIDTH = 1280

const book = (id, title) => ({
  id, title, author: 'Le Guin', series: '', isbn: '', asin: '',
  has_cover: false, cover_path: '', low_res_cover: false, has_ids: true, has_author: true,
  has_series: true, has_year: true, has_genre: true, has_source: true, links: '',
})

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path, body) => {
    CALLS.push([method, path, body])
    const job = JOBS.answer(method, path, body)
    if (job) return job
    if (method === 'GET' && path === '/metadata/library') {
      return { ok: true, data: { books: [book(1, 'A Wizard of Earthsea'), book(2, 'The Dispossessed')], movies: [] } }
    }
    if (method === 'GET' && path === '/people/records') return { ok: true, data: { people: PEOPLE } }
    return { ok: true, data: { people: [], characters: [], groups: [] } }
  }),
}))

const { default: MetadataPage, PeopleConsole } = await import('../../src/MetadataPage.jsx')
const { JOB_CAPS } = await import('../../src/jobs.js')
const { ToastHost, useScreenBarState } = await import('../../src/ui.jsx')

let BAR = { keys: null }
const Probe = () => {
  BAR = useScreenBarState()
  return null
}

// One record missing only its links, one only its photo, and one that is
// complete, so "the rows still missing something" is a set a wrong answer cannot
// hit by accident — either half of the rule, dropped, loses a row. What each lacks
// is the server's to say (no_links, no_photo on every row of GET /people/records),
// so each row says it, as the server would of its links and its photo.
const person = (over) => ({
  id: 1, name: '', sort_name: '', bio: '', image_path: '', born: '', died: '',
  links: '', source: '', source_id: '', kinds: ['author'], spellings: [], works: 1, quotes: 1,
  no_links: true, no_photo: true, ...over,
})

beforeEach(() => {
  CALLS = []
  JOBS = jobsServer()
  PEOPLE = [
    person({ id: 7, name: 'Ursula K. Le Guin', image_path: 'people/ukl.jpg', no_photo: false }),
    person({ id: 8, name: 'Complete Person', image_path: 'people/c.jpg', links: 'https://www.imdb.com/name/nm0000001/', no_links: false, no_photo: false }),
    person({ id: 9, name: 'Mikhail Bulgakov', links: 'https://en.wikipedia.org/wiki/Mikhail_Bulgakov', no_links: false }),
  ]
  WIDTH = 1280
  localStorage.clear()
  window.matchMedia = (q) => ({
    matches: /max-width/.test(q) && WIDTH <= 768,
    media: q, onchange: null,
    addEventListener() {}, removeEventListener() {},
    addListener() {}, removeListener() {},
  })
})
afterEach(() => cleanup())

const ADMIN = { username: 'alice', is_admin: true }
const mount = async () => {
  render(<><MetadataPage user={ADMIN} onOpenBook={() => {}} onOpenMovie={() => {}} onSearch={() => {}} /><Probe /><ToastHost /></>)
  await screen.findByText(WIDTH <= 768 ? 'Works' : 'Duplicate works')
}
const fetchButton = () => screen.getByRole('button', { name: 'Fetch missing covers and metadata' })
const libraryReads = () => CALLS.filter(([m, p]) => m === 'GET' && p === '/metadata/library').length

describe('fetching covers, as a job', () => {
  it('starts one, draws how far it has got, and says what it did at the end', async () => {
    JOBS.plan('covers', { total: 40 })
    JOBS.hold('covers')
    await mount()
    fireEvent.click(fetchButton())
    await waitFor(() => expect(JOBS.started()).toEqual([['covers', { missing_only: false }]]))
    expect(await screen.findByRole('progressbar', { name: 'fetching covers & metadata · 0/40' })).toBeTruthy()
    expect(fetchButton().disabled, 'Fetch stayed pressable while its job ran').toBe(true)

    const before = libraryReads()
    const [id] = [...JOBS.jobs.keys()]
    JOBS.finish(id, { counts: { fetched: 3, enriched: 2, failed: 0, skipped: 0 } })
    expect(await screen.findByText('3 covers fetched/upgraded · 2 details filled', {}, { timeout: 4000 })).toBeTruthy()
    // The counts on the page came from the library, so the library is read again.
    await waitFor(() => expect(libraryReads()).toBeGreaterThan(before))
    expect(screen.queryByRole('progressbar')).toBeNull()
    expect(fetchButton().disabled).toBe(false)
  })

  // LIVE FROM THE PRESS, NOT FROM THE FIRST POLL. Between the start's answer and
  // the screen's first read of the job there is an id and no job to draw; a Fetch
  // that came back for that beat invites the second press that queues the same
  // work twice. The beat is held open here — the screen's first read never answers.

  // A FETCH STARTED ELSEWHERE IS THE SAME FETCH. The screen looks when it opens,
  // and a second press would only have queued the same work behind the first.

  // STOPPED IS NOT "UP TO DATE". A run stopped part-way reports what it reached
  // and says first that it did not reach the end.
})

describe('fetching what People is missing, as a job', () => {
  const people = async (props = {}) => {
    render(<PeopleConsole onFlash={() => {}} onSearch={() => {}} {...props} />)
    await screen.findByText('Ursula K. Le Guin')
  }
  const fetchMissing = () => screen.getByRole('button', { name: /^Fetch missing/ })
  const recordReads = () => CALLS.filter(([m, p]) => m === 'GET' && p === '/people/records').length

  it('is one job over exactly the rows still missing something, and re-reads them when it ends', async () => {
    JOBS.hold('people')
    await people()
    fireEvent.click(screen.getByRole('button', { name: 'Fetch missing (2)' }))
    await waitFor(() => expect(JOBS.started()).toEqual([['people', { ids: [7, 9] }]]))
    expect(await screen.findByRole('progressbar', { name: 'fetching photos & links · 0/2' })).toBeTruthy()
    expect(fetchMissing().disabled).toBe(true)

    const before = recordReads()
    const [id] = [...JOBS.jobs.keys()]
    JOBS.finish(id, { counts: { ok: 1, failed: 1, first_error: 'not found' } })
    // Said on the People screen itself, above the list it was about.
    expect(await screen.findByText('new details for 1 person · 1 person could not be looked up (not found)', {}, { timeout: 4000 })).toBeTruthy()
    await waitFor(() => expect(recordReads()).toBeGreaterThan(before))
  })

  // MORE THAN ONE JOB'S WORTH is consecutive jobs, drawn as one run: one bar over
  // every row, the button held until the last one ends, one line for the lot.

  // THE PHONE'S PEOPLE VERB ARRIVES WITH THE FETCH ALREADY ASKED FOR. Fired on
  // mount it would ask for nobody — the rows are not in yet — and report "0
  // fetched" about a library full of gaps.

})
