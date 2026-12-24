// A reader with the largest type opens their Profile on a phone and starts to
// switch account: the page stays where they put it, and the face beside "Signed in now as
// <you>" is a circle.
//
// WHAT WAS WRONG (#46). The issue's 5px slide came from the factory reset's button,
// which the web app no longer draws (ADR-0945), and its square avatars were made
// round in 3.9.1. What was left was found by this file's first run: the face on the
// switch form was a 24px inline style in a row whose sentence wraps at 175%, so the
// row squeezed it to 12×24 — an egg with half a letter in it, which CLAUDE.md's
// rule ("a face is a circle") is there to stop.
//
// THE MUTATIONS, run:
//
//   (1) Put the chip's 24px inline size back and drop `.switch-from .user-chip` —
//       red on the face, "a face 12×24".
//   (2) Delete the press of "Switch" — red: there is no "Signed in now as" on the screen.
//
// WHAT IT KNOWS BEYOND THE SCREEN: the type size, set through
// `PUT /auth/me/preferences` with `sizeDisplay`, `sizeUi`, `sizeMono` and
// `sizeHand`; and, for the face, `page`, the harness's escape hatch. A face has no
// words — it is the reader's initial in a round box, hidden from a screen reader —
// so the case finds the words "Signed in now as", takes the box beside them that holds a
// single letter, and measures it. No class, no component.

import { afterAll, expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

afterAll(() => app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 100, sizeUi: 100, sizeMono: 100, sizeHand: 100 }))

// The boxes beside the words that hold one letter and nothing else, and the ones
// among them that are not round: wider than tall or taller than wide, or with
// corners less than half their side.
const misshapenFacesBeside = (words) => app.page.evaluate((want) => {
  const holding = [...document.querySelectorAll('body *')].filter((el) => (el.innerText || '').includes(want))
  const smallest = holding.filter((el) => !holding.some((o) => o !== el && el.contains(o)))
  const row = smallest[0]?.parentElement
  if (!row) throw new Error(`nothing on this screen says ${JSON.stringify(want)}`)
  const faces = [...row.querySelectorAll('*')].filter((el) => (el.innerText || '').trim().length === 1)
    .filter((el) => !el.parentElement || (el.parentElement.innerText || '').trim().length > 1 || el.parentElement === row)
  if (faces.length === 0) throw new Error(`no face beside ${JSON.stringify(want)}`)
  return faces.flatMap((el) => {
    const r = el.getBoundingClientRect()
    const radius = parseFloat(getComputedStyle(el).borderTopLeftRadius)
    const side = Math.min(r.width, r.height)
    return Math.abs(r.width - r.height) > 1 || radius < side / 2 - 0.5
      ? [`a face ${Math.round(r.width)}×${Math.round(r.height)}, corners ${Math.round(radius)}px`]
      : []
  })
}, words)

it('Profile at the largest type stays on the phone, and the face on the switch form is round', async () => {
  await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
  for (const width of [390, 320]) {
    await app.page.setViewport({ ...PHONE, width })
    await app.goto('/profile')
    await app.see('Log out')
    await app.press('Switch')
    await app.see('Signed in now as')
    expect(await app.sideways(), `Profile slides sideways at ${width} wide`).toBe(0)
    expect(await misshapenFacesBeside('Signed in now as'), `at ${width} wide`).toEqual([])
  }
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
