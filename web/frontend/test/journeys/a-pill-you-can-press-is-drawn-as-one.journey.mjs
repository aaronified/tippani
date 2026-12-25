// A reader can tell which pills they can press, and which language they have picked. The character on
// a film line, Search's character chip, the work beside a character in Metadata, a person's link and
// the "Mark as read" on a full shelf each had only the hairline edge, which all but disappears on
// paper; and the picked language of a dubbing credit was drawn like the ones not picked (#206).
//
// DECLARED EXCEPTION: `app.page` LOOKS, because an edge and a fill are paint and no word of the
// vocabulary reads paint. It finds a pill by the words on it, pictures it with the paper round it, and
// compares colours. `around` measures the box holding the thing that says the words: the Metadata chip
// is one outline round the work and whoever played the part. It reads no class and no style.
//
// SETUP KNOWS: POST /movies (`title`, `media_type`) and the `id` it answers with, POST
// /movies/{id}/cast (`character`, `actor`), POST /dialogues (`movie_id`, `quote`, `character`), POST
// /books (`title`, `author`) and its `id`, PUT /books/{id}/status (`status`: "reading"), PUT /people
// (`kind`, `name`, `links`).
//
// THE MUTATIONS, each built, run red and put back, each turning its own case red:
//   (1) the person chip's edge rule out: the card.
//   (2) the character chip's out: Search.
//   (3) `.work-pill:has(button)` out: Metadata.
//   (4) the link pill's out: the person's link.
//   (5) `.tp-chip-btn`'s edge colour out: the full shelf.
//   (6) the dubbing chips back to `tp-chip tp-chip-btn active`: the picked language.

import { expect, it } from 'vitest'

import { DESKTOP, openApp } from './harness/world.mjs'

// The hairline measures about 1.1 on the desk's paper and the edge a field wears is over 2.
const STANDS_OUT = 2

const desk = openApp({ viewport: DESKTOP })
const night = openApp({ viewport: DESKTOP, theme: 'dark' })

const made = new Map()
const film = (app) => {
  if (!made.has(app)) {
    made.set(app, (async () => {
      const f = await app.setup('POST', '/movies', { title: 'Lantern Street', media_type: 'movie' })
      await app.setup('POST', `/movies/${f.id}/cast`, { character: 'Orla Quince', actor: 'Ines Brightwater' })
      await app.setup('POST', '/dialogues', { movie_id: f.id, quote: 'A line to keep.', character: 'Orla Quince' })
      return f
    })())
  }
  return made.get(app)
}

// Where the pill saying these words is, or null. The innermost dialog is the screen when one is open.
const whereIs = (app, words, around) => app.page.evaluate((w, up) => {
  const top = [...document.querySelectorAll('[role="dialog"], [role="alertdialog"]')].filter((e) => e.getBoundingClientRect().height > 0).pop()
  let el = [...(top ?? document).querySelectorAll('button, a')]
    .find((e) => e.getBoundingClientRect().height > 0 && e.innerText.trim().replace(/\s+/g, ' ').toLowerCase() === w.toLowerCase())
  if (!el) return null
  if (up) el = el.parentElement
  el.scrollIntoView({ block: 'center', inline: 'nearest' })
  const r = el.getBoundingClientRect()
  return { x: r.x, y: r.y, width: r.width, height: r.height }
}, words, around)

// The contrast, against the paper 4px outside, of the faintest of the four edges and of the fill just
// inside the left edge. A sheet can still be settling when first seen, so the picture counts only if
// the pill stood still across it.
async function paintOf(app, words, { around = false } = {}) {
  await app.page.mouse.move(1, 1)
  await app.page.evaluate(() => document.fonts.ready)
  const pad = 6
  for (let tries = 0; tries < 30; tries += 1) {
    const box = await whereIs(app, words, around)
    expect(box, `nothing on the screen says "${words}"`).not.toBeNull()
    await new Promise((r) => setTimeout(r, 200))
    const clip = { x: Math.floor(box.x) - pad, y: Math.floor(box.y) - pad, width: Math.ceil(box.width) + 2 * pad, height: Math.ceil(box.height) + 2 * pad }
    const scrolled = await app.page.evaluate(() => ({ x: scrollX, y: scrollY }))
    const png = await app.page.screenshot({ encoding: 'base64', clip: { ...clip, x: clip.x + scrolled.x, y: clip.y + scrolled.y }, captureBeyondViewport: false })
    if (JSON.stringify(await whereIs(app, words, around)) !== JSON.stringify(box)) continue
    return app.page.evaluate(async (data, at, cut) => {
      const img = new Image()
      img.src = `data:image/png;base64,${data}`
      await img.decode()
      const canvas = document.createElement('canvas')
      canvas.width = img.width
      canvas.height = img.height
      const pen = canvas.getContext('2d', { willReadFrequently: true })
      pen.drawImage(img, 0, 0)
      const scale = img.width / cut.width
      const luminance = (x, y) => {
        const [r, g, b] = [...pen.getImageData(Math.floor(x * scale), Math.floor(y * scale), 1, 1).data].map((v) => {
          const c = v / 255
          return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
        })
        return 0.2126 * r + 0.7152 * g + 0.0722 * b
      }
      const ratio = (a, b) => (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05)
      const median = (list) => list.sort((a, b) => a - b)[Math.floor(list.length / 2)]
      const left = at.x - cut.x
      const top = at.y - cut.y
      const right = left + at.width
      const bottom = top + at.height
      const side = (from, to, point) => {
        const seen = []
        for (let t = from + (to - from) * 0.3; t <= from + (to - from) * 0.7; t += 1) {
          const paper = luminance(...point(t, -4))
          seen.push(Math.max(...[-0.5, 0, 0.5, 1, 1.5].map((depth) => ratio(luminance(...point(t, depth)), paper))))
        }
        return median(seen)
      }
      return {
        edge: Math.min(
          side(left, right, (t, d) => [t, top + d]),
          side(left, right, (t, d) => [t, bottom - 0.5 - d]),
          side(top, bottom, (t, d) => [left + d, t]),
          side(top, bottom, (t, d) => [right - 0.5 - d, t]),
        ),
        fill: ratio(luminance(left + 4, (top + bottom) / 2), luminance(left - 4, (top + bottom) / 2)),
      }
    }, png, box, clip)
  }
  throw new Error(`"${words}" never stood still`)
}

async function edgeShows(app, words, opts) {
  const { edge } = await paintOf(app, words, opts)
  expect(edge, `the edge of "${words}" cannot be told from the paper`).toBeGreaterThanOrEqual(STANDS_OUT)
}

it('the character on a film line shows its edge', async () => {
  const f = await film(desk)
  await desk.goto(`/catalogue/${f.id}`)
  await desk.see('A line to keep.')
  await edgeShows(desk, 'Orla Quince Ines Brightwater')
  expect(desk.pageErrors()).toEqual([])
})

it('the character chip in Search shows its edge', async () => {
  await film(desk)
  await desk.goto('/search')
  await desk.type('Search', 'Orla')
  await desk.see('Characters · 1')
  await edgeShows(desk, 'Orla Quince')
  expect(desk.pageErrors()).toEqual([])
})

it('the work beside a character in Metadata shows its edge', async () => {
  await film(desk)
  await desk.goto('/metadata')
  await desk.press('Characters')
  await desk.see('Lantern Street')
  await edgeShows(desk, 'Lantern Street', { around: true })
  expect(desk.pageErrors()).toEqual([])
})

it('a link on a person shows its edge', async () => {
  await desk.setup('POST', '/books', { title: 'Tallow Ledger', author: 'Ada Marsh' })
  await desk.setup('PUT', '/people', { kind: 'author', name: 'Ada Marsh', links: 'https://en.wikipedia.org/wiki/Ada_Marsh' })
  await desk.goto('/metadata')
  await desk.press('People')
  await desk.press('Ada Marsh')
  await desk.see('Add link')
  await edgeShows(desk, 'Wikipedia')
  expect(desk.pageErrors()).toEqual([])
})

it('"Mark as read" on a full shelf shows its edge', async () => {
  for (const n of [1, 2, 3, 4, 5, 6]) {
    const book = await desk.setup('POST', '/books', { title: `Shelf Filler ${n}`, author: 'Ada Marsh' })
    if (n < 6) await desk.setup('PUT', `/books/${book.id}/status`, { status: 'reading' })
  }
  await desk.goto('/library')
  await desk.press('Shelf Filler 6')
  await desk.press('Wishlist')
  await desk.press('Reading')
  await desk.see('Start it anyway')
  await edgeShows(desk, 'Mark as read')
  expect(desk.pageErrors()).toEqual([])
})

for (const [when, app] of [['by day', desk], ['by night', night]]) {
  it(`${when}, the picked dubbing language is filled and the others are not`, async () => {
    const f = await film(app)
    await app.goto(`/catalogue/${f.id}`)
    await app.press('Orla Quince')
    await app.see('Which do you want?')
    await app.press('Orla Quince')
    await app.press('Add a dubbing credit')
    await app.see('Dubbed in which language')
    await app.press('English')
    expect((await paintOf(app, 'English')).fill, 'the picked language is drawn like the rest').toBeGreaterThanOrEqual(STANDS_OUT)
    expect((await paintOf(app, 'Français')).fill, 'a language not picked is filled').toBeLessThan(STANDS_OUT)
    expect(app.pageErrors()).toEqual([])
  })
}
