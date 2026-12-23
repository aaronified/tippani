// A reader with the type turned up presses Share. The row of formats stays inside the window and scrolls there, with a
// mouse, to the last of them.
//
// WHAT THIS GUARDS (issue 184, W-206). At 1280 and 175% the row ran past the window's right edge, and the "i" beside
// it dropped onto a line of its own.
//
// DECLARED EXCEPTION: `app.page` asks what is DRAWN where, and moves the mouse. No verb says a control stands inside a
// window or is cut off by its row, `press` scrolls its target into view before pressing it, so it cannot tell a row
// that scrolls from one that spills, and no verb drags. The page is found only by what a reader sees: the window
// named "Share quote", the tabs by their words, and the button that opens a format's explanation.
//
// SETUP KNOWS: `POST /books` with `title`, `POST /annotations` with `book_id` and `quote`, and
// `PUT /auth/me/preferences` with sizeDisplay, sizeUi, sizeMono and sizeHand, the four type dials.
//
// THE MUTATIONS, built, run and put back, each reddening the journey named:
//   - the row of tabs outside its scrolling wrapper again: red in both ("Reddit" is drawn outside the window);
//   - a pressed tab not brought into view: red in the first, "Reddit" cannot be reached by pressing;
//   - the toggle's thumb left draggable inside a scrolling row: red in the second, the drag picks a format.

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({ viewport: { width: 1280, height: 900 } })

let book = null

beforeAll(async () => {
  await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
  book = await app.setup('POST', '/books', { title: 'The Weather Household' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'Whether the heather forgives them.' })
})

// Where the tab of that name stands: the part of it a reader can see (the part inside every box that clips it), whether
// any of it is painted outside the window, and whether it is the chosen one.
const tab = (name) => app.page.evaluate((want) => {
  const win = document.querySelector('[role="dialog"][aria-label="Share quote"]')
  const el = [...win.querySelectorAll('[role="tab"]')].find((t) => t.textContent.trim() === want)
  const box = el.getBoundingClientRect()
  let [left, right] = [box.left, box.right]
  for (let up = el.parentElement; up && up !== win; up = up.parentElement) {
    if (getComputedStyle(up).overflowX === 'visible') continue
    const clip = up.getBoundingClientRect()
    left = Math.max(left, clip.left)
    right = Math.min(right, clip.right)
  }
  const edge = win.firstElementChild.getBoundingClientRect()
  const y = box.top + box.height / 2
  return {
    seen: Math.max(0, right - left),
    whole: box.width,
    at: { x: (left + right) / 2, y },
    spills: right > edge.right + 1 || left < edge.left - 1,
    chosen: el.getAttribute('aria-selected') === 'true',
    y,
  }
}, name)

// The "i" stands on the tabs' own line, not on one of its own.
const dotY = () => app.page.evaluate(() => {
  const b = document.querySelector('[role="dialog"][aria-label="Share quote"] button[aria-label="More information: Image"]')
  const r = b.getBoundingClientRect()
  return r.top + r.height / 2
})

async function share() {
  await app.goto(`/books/${book.id}`)
  await app.press('Share')
  await app.see('Preview')
}

it('a format past the edge is reached by pressing along the row', async () => {
  await share()
  for (const name of ['Image', 'WhatsApp', 'Plain', 'Markdown', 'Reddit']) {
    expect((await tab(name)).spills, `"${name}" is drawn outside the window`).toBe(false)
  }
  expect(Math.abs((await dotY()) - (await tab('Image')).y), 'the "i" is off the line of the tabs').toBeLessThan(10)
  const before = await tab('Reddit')
  expect(before.seen, 'the row has nothing past its edge, so this proves nothing').toBeLessThan(before.whole / 2)

  let at = (await tab('Markdown')).at
  await app.page.mouse.click(at.x, at.y)
  await expect.poll(async () => (await tab('Markdown')).chosen).toBe(true)
  const sliver = await tab('Reddit')
  expect(sliver.seen, 'pressing "Markdown" brought no more of "Reddit" into view').toBeGreaterThan(before.seen + 5)
  await app.page.mouse.click(sliver.at.x, sliver.at.y)
  await expect.poll(async () => (await tab('Reddit')).chosen).toBe(true)
  const reddit = await tab('Reddit')
  expect(reddit.seen, '"Reddit" is still cut off').toBeGreaterThan(reddit.whole - 1)
  expect(reddit.spills, '"Reddit" is drawn outside the window').toBe(false)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the row drags with a mouse, and dragging it picks nothing', async () => {
  await share()
  // From the right-hand end towards the middle: a thumb that followed this drag would stop on another format.
  const from = (await tab('Markdown')).at
  await app.page.mouse.move(from.x, from.y)
  await app.page.mouse.down()
  await app.page.mouse.move(from.x - 220, from.y, { steps: 12 })
  await app.page.mouse.up()
  expect((await tab('Image')).chosen, 'the drag picked a format').toBe(true)
  const reddit = await tab('Reddit')
  expect(reddit.seen, 'the drag did not bring "Reddit" into view').toBeGreaterThan(reddit.whole - 1)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
