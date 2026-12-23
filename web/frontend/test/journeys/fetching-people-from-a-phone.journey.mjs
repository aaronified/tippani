// A reader looks after their people and characters from a phone: the two verbs
// are words they can read and press, a row says who without saying it twice, and
// a lookup that fails says so where they are looking.
//
// WHAT WENT WRONG (#160). The toolbar's buttons were "69" and a double arrow, one
// of them cut off by the screen's edge. A character's chip opened with the
// character's own name. A record with no links printed a bare dash. A row with no
// bin moved its fetch arrow into the bin's column. A failed lookup was reported
// at the head of the list, screens above the row pressed, and the whole run's
// report was a red line counting failures as if the rest had been found.
//
// EVERY JOURNEY SERVER RUNS WITH TIPPANI_OFFLINE=1, so every lookup here fails or
// finds nothing, which is the case this file is about.
//
// DECLARED EXCEPTION: `app.page` MEASURES where buttons and a message are drawn.
// No word of the vocabulary says a column is straight, or that a message is on
// the part of the page in front of the reader.
//
// SETUP KNOWS: `POST /movies` with `title`, `media_type` and `release_year`, and
// `POST /movies/{id}/cast` with `character` and `actor`.
//
// THE MUTATIONS, each run and put back:
//   - the phone's verb line taken out of `PeopleConsole`: red, no "Fetch missing";
//   - `ProviderChips` printing its dash on a row again: red;
//   - the empty seat for a missing bin taken out: red, two columns of arrows;
//   - a row's failure sent back to the head of the list: red, off the screen;
//   - the filter on a performer with the character's name taken out: red, the
//     name is printed twice;
//   - the performer put back before the work: red on the order.

import { beforeAll, expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const SAME = 'Wilhelmina Strand-Okafor'
const CHARACTER = 'Bramwell Tace'
const PERFORMER = 'Honora Vasquez-Lind'
const FILM = 'The Glasswright'

beforeAll(async () => {
  const film = await app.setup('POST', '/movies', { title: FILM, media_type: 'movie', release_year: 1987 })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: SAME, actor: SAME })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: CHARACTER, actor: PERFORMER })
}, 60000)

it('the toolbar says what its two buttons do, and no row prints a bare dash', async () => {
  await app.goto('/metadata/people')
  await app.see('Re-verify saved')

  expect(await app.onScreen()).toMatch(/Fetch missing \d+/i)
  expect(await app.inReach('Re-verify saved'), 'the second verb is off the screen').toBe(true)
  expect((await app.onScreen()).split('\n').filter((l) => l.trim() === '—'), 'bare dashes').toEqual([])

  const columns = await app.page.evaluate(() => {
    const at = (prefix) => [...document.querySelectorAll(`button[aria-label^="${prefix}"]`)]
      .map((b) => Math.round(b.getBoundingClientRect().left))
    return { fetch: at('Fetch a photo and links for'), bin: at('Delete ') }
  })
  expect(columns.bin.length, 'this needs rows without a bin').toBeLessThan(columns.fetch.length)
  expect(columns.bin.length, 'and rows with one').toBeGreaterThan(0)
  expect([...new Set(columns.fetch)], 'the fetch arrows are not in one column').toHaveLength(1)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a character’s chip leads with the work, and names a performer only when they differ', async () => {
  await app.goto('/metadata/characters')
  await app.see(PERFORMER)

  const screen = (await app.onScreen()).toLowerCase()
  expect(screen.split(SAME.toLowerCase()).length - 1, 'the name is printed twice').toBe(1)
  const row = screen.slice(screen.indexOf(CHARACTER.toLowerCase()))
  expect(row.indexOf(FILM.toLowerCase()), 'the work comes after the performer')
    .toBeLessThan(row.indexOf(PERFORMER.toLowerCase()))
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a lookup that fails is said on the row pressed, and a whole run says what it found', async () => {
  await app.goto('/metadata/people')
  await app.press('Fetch a photo and links for Lioba Thurlow')
  await app.see('lookup failed')

  const inView = await app.page.evaluate(() => {
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
    for (let n = walk.nextNode(); n; n = walk.nextNode()) {
      if (!n.data.includes('lookup failed')) continue
      const r = n.parentElement.getBoundingClientRect()
      return r.top >= 0 && r.bottom <= innerHeight
    }
    return false
  })
  expect(inView, 'the message is somewhere the reader is not looking').toBe(true)

  await app.press('Fetch missing')
  await app.see('could not be looked up')
  await app.gone('0 fetched')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
