// At the largest text on a phone, a character named in one very long word stays inside its own tile
// on the performer's sheet, and the row to the character's page is read whole.
//
// WHY THIS EXISTS (#210, W-260 and W-261). The name ran out of its tile and printed over the next
// work's, and "Open the character's page" faded off the right edge of its row.
//
// DECLARED EXCEPTION: `app.page` MEASURES where the words are painted against the control that holds
// them. `see` reads words that run over a neighbour, or out of sight under a fade, as readily as words
// that are clear. It finds each by what a reader reads, in the sheet on top.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with sizeDisplay, sizeUi, sizeMono and sizeHand; `POST
// /movies` with `title`; `POST /movies/{id}/cast` with `character` and `actor`; and `GET /characters`
// with `characters` of `id` and `name`, and `POST /characters/merge` with `keep_id` and `drop_id`,
// which make the two castings one character in two works.
//
// THE MUTATIONS, each built, run red and put back: the tile's caption no longer breaking a word (the
// first case), and the row's label held to one line again (the second).

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const LONG = 'Featheringstonehaughvandermeerschoenbrunnington'

let made = null
const arranged = () => {
  made ??= (async () => {
    await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
    const films = []
    for (const title of ['Weir Cottage', 'Weir Cottage Returns']) {
      const film = await app.setup('POST', '/movies', { title })
      await app.setup('POST', `/movies/${film.id}/cast`, { character: LONG, actor: 'Hesper Vale' })
      films.push(film)
    }
    const [keep, drop] = (await app.setup('GET', '/characters')).characters.filter((c) => c.name === LONG)
    if (drop) await app.setup('POST', '/characters/merge', { keep_id: keep.id, drop_id: drop.id })
    return films
  })()
  return made
}

// How far, in pixels, the painted words stick out of the control that holds them or of a box of
// their own that hides what does not fit: 0 is read whole. null where the words are not there.
const overrun = (words) => app.page.evaluate((want) => {
  const top = [...document.querySelectorAll('[role="dialog"]')].filter((e) => e.getClientRects().length).at(-1)
  const walk = document.createTreeWalker(top, NodeFilter.SHOW_TEXT)
  let worst = null
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (!n.data.toLowerCase().includes(want.toLowerCase())) continue
    const holder = n.parentElement.closest('button')
    if (!holder) continue
    const range = document.createRange()
    range.selectNodeContents(n)
    const right = Math.max(...[...range.getClientRects()].map((r) => r.right))
    let edge = holder.getBoundingClientRect().right
    for (let box = n.parentElement; box !== holder; box = box.parentElement) {
      if (getComputedStyle(box).overflowX !== 'visible') edge = Math.min(edge, box.getBoundingClientRect().right)
    }
    worst = Math.max(worst ?? 0, Math.round(right - edge))
  }
  return worst
}, words)

const nothingThrew = () => expect(app.pageErrors(), 'the page threw on the way').toEqual([])

it('a long character name stays inside its tile on the performer’s sheet', async () => {
  await arranged()
  await app.goto('/metadata/people')
  await app.press('Hesper Vale')
  await app.see('Weir Cottage Returns')
  const out = await overrun(LONG)
  expect(out, 'the name is not on a tile').not.toBeNull()
  expect(out, 'the name runs past its tile').toBeLessThanOrEqual(1)
  nothingThrew()
})

it('the row to the character’s page is read whole', async () => {
  const [film] = await arranged()
  await app.goto(`/movies/${film.id}`)
  await app.press('Everything this screen can do')
  await app.press('Details')
  await app.press(LONG)
  await app.see('Across every work')
  const out = await overrun('Open the character’s page')
  expect(out, 'the row is not there').not.toBeNull()
  expect(out, 'the row’s words are cut off').toBeLessThanOrEqual(1)
  nothingThrew()
})
