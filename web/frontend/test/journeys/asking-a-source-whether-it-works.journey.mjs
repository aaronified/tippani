// The owner of a server wants to know whether a metadata supplier is answering —
// and finds out by pressing Test, rather than by adding a book and seeing what
// comes back thin.
//
// WHY THIS SCREEN NEEDED A LIST OF SUPPLIERS AT ALL. It drew one row per
// CREDENTIAL FIELD — a TheTVDB key, a TheTVDB pin — so a supplier that needs no
// key had no row, and "nothing is stored because nothing is needed" looked exactly
// like "nothing is stored and nothing will answer". A Go test can assert the
// endpoint's shape; only a person pressing the button can say whether the screen
// asks anything and whether it reports what came back.
//
// THE SERVER IN THIS WORLD RUNS WITH TIPPANI_OFFLINE=1, which is what makes the
// failing case assertable at all: the supplier is genuinely unreachable, the app
// says so on the row, and nothing leaves this container. A journey that needed the
// real internet to pass would be a journey that fails on a train.
//
// THE MUTATION: have the Test button call nothing (drop the POST in SourceRows'
// `test`) and the last assertion fails — the row goes on saying nothing.
//
// THE SECOND CASE IS EVERY SUPPLIER ON THE LIST, the owner's "why can i not test
// all the metadata sources?" Test all asks each one that can be asked, and in this
// world, offline with no film key, no IGDB pair and Google's image results switched
// off, every row but those four says it could not be reached, and those four say
// nothing. Offline is the point: four
// rungs used to report a supplier they could not reach as "answered · found
// nothing", and here nothing can be reached. THE MUTATIONS, run: `testableSources`
// in metadata_sources.go put back to the four keyed suppliers, and it is red with
// six more rows unasked; the host check in `testSource` removed, and it is red with
// Amazon, Letterboxd, Wikimedia and Fandom saying "answered".
//
// IT WAITS FOR THE ROWS TO CHANGE, NOT FOR A WORD. "Could not reach" is already on
// the screen from the first case, and "Asking…" clears before the rows reload, so
// either wait read the rows early now and then — once in five runs, and every run
// with the reload slowed by 400ms. So it reads the rows until they settle on the
// answer or the wait runs out.
//
// It knows only the words on the screen and nothing else.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('an owner asks a supplier whether it answers, and the row says what came back', async () => {
  await app.goto('/metadata/sources')

  // THE SUPPLIER AND WHAT IT SUPPLIES. A name on its own is the thing this list
  // replaced. The column's caption, "records supplied", went on the owner's word
  // ("has no need to be there").
  await app.see('All sources')
  await app.see('Google Books')
  await app.gone('records supplied')
  // A supplier that needs no key of its own is on the list too, which is the
  // half a list of credential fields could not show.
  await app.see('Open Library')

  // Nothing has been asked yet, so nothing claims to have answered.
  await app.gone('Could not reach')

  await app.press('Ask Google Books a test question')

  // AND THE ROW SAYS WHAT HAPPENED. This server is offline by construction, so
  // the honest answer is that the supplier could not be reached — and the row
  // saying so is the whole point of the button.
  await app.see('Could not reach Google Books: the server is set to stay offline')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

// WHAT EACH ROW SAYS AFTER ITS NAME, read in the order the screen draws it: the
// first line before the next supplier's name that reports an answer, and '' for a
// row that reports none.
const SAID = /^(could not reach|answered)/i
async function rowSays() {
  const lines = (await app.onScreen()).split('\n').map((l) => l.trim())
  const out = {}
  for (const name of NAMES) {
    const at = lines.indexOf(name)
    expect(at, `no row for ${name}`).toBeGreaterThanOrEqual(0)
    const under = lines.slice(at + 1, at + 6)
    const next = under.findIndex((l) => NAMES.includes(l))
    out[name] = (next < 0 ? under : under.slice(0, next)).find((l) => SAID.test(l)) || ''
  }
  return out
}
const NAMES = ['Google Books', 'Open Library', 'Amazon', 'TMDB', 'TheTVDB', 'IMDb', 'Letterboxd', 'IGDB', 'Wikidata', 'Google Images', 'Wikimedia', 'Fandom']

it('an owner tests every source at once, and every one that can be asked answers', async () => {
  await app.goto('/metadata/sources')
  await app.see('All sources')
  await app.press('Test all')
  const notDidNotAnswer = async () => {
    const says = await rowSays()
    return NAMES.filter((n) => !says[n].startsWith('Could not reach'))
  }
  await expect
    .poll(notDidNotAnswer, { timeout: 45_000, message: 'the rows that do not say "Could not reach" after Test all, offline' })
    .toEqual(['TMDB', 'TheTVDB', 'IGDB', 'Google Images'])
  const says = await rowSays()
  for (const n of ['TMDB', 'TheTVDB', 'IGDB', 'Google Images']) {
    expect(says[n], `${n} cannot be asked here`).toBe('')
  }
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
