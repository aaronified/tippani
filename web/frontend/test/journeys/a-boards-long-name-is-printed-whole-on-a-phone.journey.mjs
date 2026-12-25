// A reader on a phone opens a board with a long name. The top bar cuts it, so the page prints it whole (#220,
// W-271).
//
// WHAT WAS WRONG. The board page's own heading was kept off the screen, and the bar's cut copy was the only one.
//
// DECLARED EXCEPTION: `app.page` MEASURES. A clipped name is still all there in the page's text, so whether a
// printing of it is whole or cut is paint, which no word of the vocabulary reads.
//
// SETUP KNOWS: POST /boards {name} and POST /quotes {quote, board_id}.
//
// THE MUTATION, built, run and put back: the heading kept off the screen again, and no printing is whole.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const LONG = 'Overheard on the Harwich night ferry to the Hook of Holland, kept for Ida'
const app = openApp({ viewport: PHONE })

// Every printing of these words that a reader can see, sorted into the whole ones and the cut ones.
const printings = () => app.page.evaluate((wanted) => {
  const out = { whole: 0, cut: 0 }
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  let node
  while ((node = walker.nextNode())) {
    if (node.textContent.trim() !== wanted) continue
    const el = node.parentElement
    const box = el.getBoundingClientRect()
    if (box.width <= 8 || box.height <= 8) continue
    out[el.scrollWidth > el.clientWidth + 1 || el.scrollHeight > el.clientHeight + 4 ? 'cut' : 'whole'] += 1
  }
  return out
}, LONG)

it('a long board name is printed whole on the board’s page', async () => {
  const board = await app.setup('POST', '/boards', { name: LONG })
  await app.setup('POST', '/quotes', { quote: 'The sea keeps no minutes.', board_id: board.id })
  await app.goto(`/quotes/${board.id}`)
  await app.see('The sea keeps no minutes.')

  const now = await printings()
  expect(now.cut, 'the bar is meant to be too small for this name, or the case proves nothing').toBeGreaterThan(0)
  expect(now.whole, 'the whole name is printed nowhere on the page').toBe(1)
  expect(await app.sideways(), 'the page slides sideways').toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
