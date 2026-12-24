// A reader opens the New board sheet and can see that each word offered on it is something to press:
// every chip they have not chosen is drawn with an edge that stands out from the paper around it, on
// a desk and on a phone, by day and by night (#176). On a desk by day the edge was drawn in the
// hairline colour, and "Proverbs" and the text-order choices read as plain bold words.
//
// DECLARED EXCEPTION: `app.page` LOOKS, because an edge is paint and no word of the vocabulary reads
// it. It finds each chip by the word on it, pictures the screen around it, and compares the colour
// along the chip's four sides with the paper a few pixels outside. It reads no class and no style.
//
// SETUP KNOWS: nothing; the library is the fixture's, which has no board called "Proverbs" (so that
// starter is a live chip) and no board-wide text order.
//
// THE MUTATION, built, run red and put back: the unchosen chip's border back to the hairline colour
// (`--line`), and all three cases go red.

import { expect, it } from 'vitest'

import { DESKTOP, PHONE, openApp } from './harness/world.mjs'

// Chips the sheet offers and has not chosen on opening.
const UNCHOSEN = ['Proverbs', 'translation only', 'translation first', 'quotation only']

// How far the faintest of a chip's four sides stands out from the paper, as a WCAG contrast ratio.
// The hairline measured 1.07 on the desk's paper and 1.33 on a phone's; the edge a field wears is over 2.
const STANDS_OUT = 2

async function edgeContrast(app, words) {
  const box = await app.page.evaluate((w) => {
    const b = [...document.querySelectorAll('button')]
      .find((e) => e.getBoundingClientRect().height > 0 && e.innerText.trim().toLowerCase() === w.toLowerCase())
    if (!b) return null
    const r = b.getBoundingClientRect()
    return { x: r.x, y: r.y, width: r.width, height: r.height }
  }, words)
  expect(box, `the sheet offers no "${words}"`).not.toBeNull()

  const pad = 6
  const clip = { x: Math.floor(box.x) - pad, y: Math.floor(box.y) - pad, width: Math.ceil(box.width) + 2 * pad, height: Math.ceil(box.height) + 2 * pad }
  const shot = await app.page.screenshot({ encoding: 'base64', clip, captureBeyondViewport: false })

  return app.page.evaluate(async (png, at) => {
    const img = new Image()
    img.src = `data:image/png;base64,${png}`
    await img.decode()
    const canvas = document.createElement('canvas')
    canvas.width = img.width
    canvas.height = img.height
    const pen = canvas.getContext('2d', { willReadFrequently: true })
    pen.drawImage(img, 0, 0)
    const scale = img.width / at.clip.width
    const luminance = (x, y) => {
      const [r, g, b] = [...pen.getImageData(Math.floor(x * scale), Math.floor(y * scale), 1, 1).data].map((v) => {
        const c = v / 255
        return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
      })
      return 0.2126 * r + 0.7152 * g + 0.0722 * b
    }
    const ratio = (a, b) => (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05)
    const median = (list) => list.sort((a, b) => a - b)[Math.floor(list.length / 2)]

    const left = at.box.x - at.clip.x
    const top = at.box.y - at.clip.y
    const right = left + at.box.width
    const bottom = top + at.box.height
    // One side: walk its middle (the corners are rounded), and at each step take the pixel within
    // 2px of the chip's edge that differs most from the paper 4px outside. The words start further in.
    const side = (from, to, point) => {
      const seen = []
      for (let t = from + (to - from) * 0.25; t <= from + (to - from) * 0.75; t += 1) {
        const paper = luminance(...point(t, -4))
        seen.push(Math.max(...[-0.5, 0, 0.5, 1, 1.5].map((depth) => ratio(luminance(...point(t, depth)), paper))))
      }
      return median(seen)
    }
    return Math.min(
      side(left, right, (t, d) => [t, top + d]),
      side(left, right, (t, d) => [t, bottom - 0.5 - d]),
      side(top, bottom, (t, d) => [left + d, t]),
      side(top, bottom, (t, d) => [right - 0.5 - d, t]),
    )
  }, shot, { box, clip })
}

async function everyChipShowsItsEdge(app) {
  await app.goto('/quotes')
  await app.press('New board')
  await app.see('Which text leads')
  // The pointer rests clear of the sheet, so no chip is measured under a hover.
  await app.page.mouse.move(1, 1)
  await app.page.evaluate(() => document.fonts.ready)
  for (const words of UNCHOSEN) {
    expect(await edgeContrast(app, words), `the edge of "${words}" cannot be told from the paper`).toBeGreaterThanOrEqual(STANDS_OUT)
  }
  expect(app.pageErrors()).toEqual([])
}

const desk = openApp({ viewport: DESKTOP })
const phone = openApp({ viewport: PHONE })
const night = openApp({ viewport: DESKTOP, theme: 'dark' })

it('on a desk, every unchosen chip on the New board sheet shows its edge', () => everyChipShowsItsEdge(desk))

it('on a phone, every unchosen chip on the New board sheet shows its edge', () => everyChipShowsItsEdge(phone))

it('by night, every unchosen chip on the New board sheet shows its edge', () => everyChipShowsItsEdge(night))
