// A reader opens a sheet and can see that each choice offered on it is something to press: every one
// they have not picked is drawn with an edge that stands out from the paper around it, on a desk and
// on a phone, by day and by night (#176). The New board sheet's chips, search's "Narrow the search"
// pills, and a character's "Played by / Voiced by" and dub languages. On a desk by day these edges
// were drawn in the hairline colour, and the choices read as plain words.
//
// DECLARED EXCEPTION: `app.page` LOOKS, because an edge is paint and no word of the vocabulary reads
// it. It finds each choice by the word on it in the dialog on top (the search pills are the buttons
// there whose words end in a count, their values being the fixture's own), pictures the screen around
// it, and compares the colour along its four sides with the paper a few pixels outside. It reads no
// class and no style.
//
// SETUP KNOWS: POST /movies (`title`, `media_type`), POST /movies/{id}/cast (`character`, `actor`),
// POST /dialogues (`movie_id`, `quote`, `character`) and the `id` the first answers with. The rest of
// the library is the fixture's, which has no board called "Proverbs" (so that starter is a live chip)
// and no board-wide text order.
//
// THE MUTATIONS, each built, run red and put back, each turning its three cases red:
//   (1) the unchosen chip's border back to the hairline colour (`--line`): the New board cases.
//   (2) `.facet-pill`'s border back to it: the search cases.
//   (3) `.cs-seg-opt`'s border back to it: the character cases, at "Voiced by".
//   (4) the pressed-or-not chip's border rule out: the character cases, at "English".

import { expect, it } from 'vitest'

import { DESKTOP, PHONE, openApp } from './harness/world.mjs'

// Chips the sheet offers and has not chosen on opening.
const UNCHOSEN = ['Proverbs', 'translation only', 'translation first', 'quotation only']

// How far the faintest of a chip's four sides stands out from the paper, as a WCAG contrast ratio.
// The hairline measured 1.07 on the desk's paper and 1.33 on a phone's; the edge a field wears is over 2.
const STANDS_OUT = 2

// Where the button with these words is, in the dialog on top, or null.
const whereIs = (app, words) => app.page.evaluate((w) => {
  const top = [...document.querySelectorAll('[role="dialog"]')].filter((e) => e.getBoundingClientRect().height > 0).pop()
  const b = [...(top ?? document).querySelectorAll('button')]
    .find((e) => e.getBoundingClientRect().height > 0 && e.innerText.trim().replace(/\s+/g, ' ').toLowerCase() === w.toLowerCase())
  if (!b) return null
  b.scrollIntoView({ block: 'nearest' })
  const r = b.getBoundingClientRect()
  return { x: r.x, y: r.y, width: r.width, height: r.height }
}, words)

// The first few buttons on the dialog on top whose words end in a count, where the reader can see them.
const counted = (app) => app.page.evaluate(() => {
  const top = [...document.querySelectorAll('[role="dialog"]')].filter((e) => e.getBoundingClientRect().height > 0).pop()
  return [...top.querySelectorAll('button')]
    .filter((e) => /\S\s*\d+$/.test(e.innerText.trim()))
    .map((e) => ({ e, r: e.getBoundingClientRect() }))
    .filter(({ e, r }) => r.height > 0 && r.bottom < innerHeight - 8 && e.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)))
    .slice(0, 6)
    .map(({ e }) => e.innerText.trim().replace(/\s+/g, ' '))
})

// A picture of the button and the paper round it. A sheet can still be settling when it is first
// seen, so the picture counts only if the button stands where it stood before and after it.
async function pictureOf(app, words) {
  const pad = 6
  for (let tries = 0; tries < 30; tries += 1) {
    const box = await whereIs(app, words)
    expect(box, `the sheet offers no "${words}"`).not.toBeNull()
    await new Promise((r) => setTimeout(r, 200))
    const clip = { x: Math.floor(box.x) - pad, y: Math.floor(box.y) - pad, width: Math.ceil(box.width) + 2 * pad, height: Math.ceil(box.height) + 2 * pad }
    // The picture is cut from the page, which may have scrolled under the sheet.
    const scrolled = await app.page.evaluate(() => ({ x: scrollX, y: scrollY }))
    const shot = await app.page.screenshot({ encoding: 'base64', clip: { ...clip, x: clip.x + scrolled.x, y: clip.y + scrolled.y }, captureBeyondViewport: false })
    if (JSON.stringify(await whereIs(app, words)) === JSON.stringify(box)) return { box, clip, shot }
  }
  throw new Error(`"${words}" never stood still`)
}

async function edgeContrast(app, words) {
  const { box, clip, shot } = await pictureOf(app, words)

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

// The pointer rests clear of the sheet, so nothing is measured under a hover.
async function atRest(app) {
  await app.page.mouse.move(1, 1)
  await app.page.evaluate(() => document.fonts.ready)
}

async function edgeShows(app, words) {
  expect(await edgeContrast(app, words), `the edge of "${words}" cannot be told from the paper`).toBeGreaterThanOrEqual(STANDS_OUT)
}

async function everyChipShowsItsEdge(app) {
  await app.goto('/quotes')
  await app.press('New board')
  await app.see('Which text leads')
  await atRest(app)
  for (const words of UNCHOSEN) await edgeShows(app, words)
  expect(app.pageErrors()).toEqual([])
}

async function everyPillShowsItsEdge(app) {
  await app.goto('/search')
  await app.press('Filters')
  await app.see('Narrow the search')
  await atRest(app)
  await expect.poll(async () => (await counted(app)).length, { timeout: 15000 }).toBeGreaterThanOrEqual(3)
  for (const words of await counted(app)) await edgeShows(app, words)
  expect(app.pageErrors()).toEqual([])
}

async function everyCharacterChoiceShowsItsEdge(app) {
  const film = await app.setup('POST', '/movies', { title: 'A Film With A Cast', media_type: 'movie' })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: 'Orla Quince', actor: 'Ines Brightwater' })
  await app.setup('POST', '/dialogues', { movie_id: film.id, quote: 'A line to keep.', character: 'Orla Quince' })
  await app.goto(`/catalogue/${film.id}`)
  await app.press('Orla Quince')
  await app.see('Which do you want?')
  await app.press('Orla Quince')
  await app.see('Add a dubbing credit')
  await atRest(app)
  await edgeShows(app, 'Voiced by')

  await app.press('Add a dubbing credit')
  await app.see('Dubbed in which language')
  await atRest(app)
  for (const words of ['English', 'Français']) await edgeShows(app, words)
  expect(app.pageErrors()).toEqual([])
}

const desk = openApp({ viewport: DESKTOP })
const phone = openApp({ viewport: PHONE })
const night = openApp({ viewport: DESKTOP, theme: 'dark' })

for (const [where, app] of [['on a desk', desk], ['on a phone', phone], ['by night', night]]) {
  it(`${where}, every unchosen chip on the New board sheet shows its edge`, () => everyChipShowsItsEdge(app))
  it(`${where}, the values on "Narrow the search" show their edges`, () => everyPillShowsItsEdge(app))
  it(`${where}, a character's unpicked choices show their edges`, () => everyCharacterChoiceShowsItsEdge(app))
}
