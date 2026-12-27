// A reader on a phone taps the search box over the list of works, and the ring
// that says it has the focus is drawn all the way round.
//
// WHY THIS EXISTS. The row the box stands on scrolls sideways, which cuts what
// reaches past it, and the ring was cut off at both ends and top and bottom.
//
// THE MUTATION, made red and put back: the room the row leaves for the ring
// taken away.
//
// EXCEPTION, DECLARED: nothing on the screen says how much of a ring is missing,
// so it is measured: the ring round the focused box against every box that cuts.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

// How many pixels of the focused control's ring fall outside what draws it.
const cutOff = () => app.page.evaluate(() => {
  const el = document.activeElement
  const s = getComputedStyle(el)
  if (s.outlineStyle === 'none') return 'no ring at all'
  const reach = parseFloat(s.outlineWidth) + Math.max(0, parseFloat(s.outlineOffset))
  const r = el.getBoundingClientRect()
  let worst = 0
  for (let p = el.parentElement; p && p !== document.body; p = p.parentElement) {
    const o = getComputedStyle(p)
    if (o.overflowX === 'visible' && o.overflowY === 'visible') continue
    const b = p.getBoundingClientRect()
    const left = b.left + p.clientLeft
    const top = b.top + p.clientTop
    worst = Math.max(worst, left - (r.left - reach), top - (r.top - reach),
      r.right + reach - (left + p.clientWidth), r.bottom + reach - (top + p.clientHeight))
  }
  return Math.round(worst)
})

it('draws the whole ring round the works search box', async () => {
  await app.goto('/metadata/works')
  await app.see('flagged')
  await app.type('Search…', 'a')
  expect(await cutOff()).toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
