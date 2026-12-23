// A reader with two spellings of the same characters folds them together, one
// pair after the other, then looks for what is left over.
//
// WHAT WENT WRONG (#160). Each card asked "which spelling?" under a heading that
// had already said it, and a long name pushed the merge button off the phone.
// After one merge the next card came up with neither name ticked. With every
// character in a work, the "in no work" filter said there were no characters at
// all, and a scan that found no duplicates said so twice.
//
// DECLARED EXCEPTION: `app.page` reads which of the radios is ticked, because
// the platform's own radio announces that in a way `chosen` does not read.
//
// SETUP KNOWS: `POST /characters` with `name`, `GET /characters` with `id` and
// `works`, `DELETE /characters/{id}`, and `PUT /auth/me/preferences` with
// sizeDisplay, sizeUi, sizeMono and sizeHand.
//
// THE MUTATIONS, each run and put back:
//   - the question put back on every card: red, asked twice;
//   - `.tp-btn.dup-merge` taken out of index.css: red, the screen slides;
//   - the cards keyed by their position again: red, nothing is ticked;
//   - the one empty message put back for every filter: red;
//   - the "0 groups" aside put back: red.

import { beforeAll, expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const LONG = 'Marmaduke Featherstonehaugh Wrenlow of the Eastern Marches'
const NAMES = [LONG, LONG.replace('Featherstonehaugh ', 'Featherstonehaugh-'), 'Oriel Bannister', 'Oriel Banister']

const dials = (n) => app.setup('PUT', '/auth/me/preferences', { sizeDisplay: n, sizeUi: n, sizeMono: n, sizeHand: n })

beforeAll(async () => {
  for (const name of NAMES) await app.setup('POST', '/characters', { name })
}, 60000)

it('the question is asked once, and a long name stays on the phone', async () => {
  await dials(175)
  await app.goto('/metadata/characters')
  await app.see('Oriel Banister')

  expect((await app.onScreen()).toLowerCase().split('keep which spelling').length - 1).toBe(1)
  expect(await app.sideways(), 'the merge button runs off the screen').toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('after one merge the next pair still has a name ticked', async () => {
  await dials(100)
  await app.goto('/metadata/characters')
  await app.press('Merge into “Marmaduke')
  await app.gone(NAMES[1])

  const ticked = await app.page.evaluate(() => [...document.querySelectorAll('input[type="radio"]')]
    .filter((r) => r.checked)
    .map((r) => r.closest('label').innerText.split('·')[0].trim()))
  expect(ticked, 'neither spelling is ticked').toHaveLength(1)
  expect(ticked[0]).toMatch(/^Oriel Ban/)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a filter that finds nobody does not say there are no characters', async () => {
  const { characters } = await app.setup('GET', '/characters')
  for (const c of characters) if (!c.works) await app.setup('DELETE', `/characters/${c.id}`)

  await app.goto('/metadata/characters')
  await app.press('in no work')

  await app.see('Every character is in a work.')
  await app.gone('No characters yet')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a scan that finds no duplicates says so once', async () => {
  await app.goto('/metadata/works')
  await app.press('Scan for duplicate works')

  await app.see('no duplicate works found')
  await app.gone('0 groups')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
