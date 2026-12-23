// A reader tidies their works from a phone: they open the problem they came for
// and see which one is lit, and with the type turned up a row still says who
// wrote the book and how many quotes it has.
//
// WHAT WENT WRONG (#160, #177). The pill row opened at "all" however far along
// the chosen pill was, so the short list under it had no reason on screen. And a
// row gave the three buttons so much of 390px that the author and count broke to
// four lines at large type, with the book's glyph alone on a line above them.
//
// DECLARED EXCEPTION: `app.page` MEASURES where words and buttons are drawn,
// because no word of the vocabulary says that two things share a line. It finds
// them by what a reader reads: the author's name and the Edit button's name.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with sizeDisplay, sizeUi, sizeMono and
// sizeHand, the four type dials.
//
// THE MUTATIONS, each run and put back:
//   - the scroll taken out of `IssuePills`: red, "no series" is off the screen;
//   - `.record-row-work .record-row-actions` taken out of index.css: red, Edit
//     sits beside the author rather than under;
//   - the medium's glyph left on the name's line on a phone (`head` as on a
//     desk): red, no drawing is on the author's line.

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const AUTHOR = 'Rhoda Kettleby-Underhill'

const dials = (n) => app.setup('PUT', '/auth/me/preferences', { sizeDisplay: n, sizeUi: n, sizeMono: n, sizeHand: n })

it('the problem a reader picked is the pill they can see', async () => {
  await app.goto('/metadata')
  await app.press('no series')
  await app.see('select all shown')

  expect(await app.inReach('no series'), 'the chosen pill is scrolled out of sight').toBe(true)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('at large type a row keeps its author and count on one line, with the buttons under them', async () => {
  await dials(175)
  await app.goto('/metadata/works')
  await app.see(AUTHOR)

  const row = await app.page.evaluate((author) => {
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
    let node = walk.nextNode()
    while (node && node.data !== author) node = walk.nextNode()
    const line = node.parentElement.parentElement
    const boxes = (n) => {
      const range = document.createRange()
      range.selectNodeContents(n)
      return [...range.getClientRects()].filter((r) => r.width > 0)
    }
    const mid = (r) => r.top + r.height / 2
    const name = boxes(node)
    const onIt = (r) => Math.abs(mid(r) - mid(name[0])) < name[0].height / 2
    const words = document.createTreeWalker(line, NodeFilter.SHOW_TEXT)
    const off = []
    for (let n = words.nextNode(); n; n = words.nextNode()) {
      if (n.data.trim() && !boxes(n).every(onIt)) off.push(n.data)
    }
    const drawing = line.querySelector('[role="img"][aria-label="book"]')
    // The first Edit button drawn below the top of this line is this row's own.
    const edit = [...document.querySelectorAll('button[aria-label^="Edit "]')]
      .map((b) => b.getBoundingClientRect())
      .find((r) => r.bottom > name[0].top)
    return {
      // A CLIPPED line can be painted in two pieces, so lines are counted by their tops.
      nameLines: new Set(name.map((r) => Math.round(r.top))).size,
      // What is SEEN of the name, not the width of text clipped away.
      nameWidth: node.parentElement.getBoundingClientRect().width,
      off,
      drawing: !!drawing && onIt(drawing.getBoundingClientRect()),
      under: edit.top >= name[0].bottom,
    }
  }, AUTHOR)

  expect(row.nameLines, 'the author wrapped').toBe(1)
  expect(row.nameWidth, 'the author has no room to be read').toBeGreaterThan(100)
  expect(row.off, 'words off the author’s line').toEqual([])
  expect(row.drawing, 'the book’s drawing is not on the author’s line').toBe(true)
  expect(row.under, 'the buttons are beside the text, squeezing it').toBe(true)
  expect(await app.sideways()).toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
