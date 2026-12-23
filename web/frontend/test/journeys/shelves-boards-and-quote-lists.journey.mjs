// A reader walks their shelves, boards and quote lists on a desk and on a phone, and each says what
// it holds where they can read it.
//
// WHAT THE REVIEW FOUND (#165), each one below: the SHOW label was cream on cream; a speaker's name
// was cut with half the card empty; a board's menu button lay over its picture; a film's quotes were
// "film lines"; a genre read "Role-playing (rpg)"; a starter the reader already had wore a tick that
// read as chosen, and the order chips opened with the first one cut; the stuck toolbar hid under the
// header at large type and drew a double line under the tabs; the rail's counts were two bare figures
// in 9px beside "vdev"; a setup note sat beside Export; the counts in headings had no glyph; a book
// with no quotes hung lower than its neighbours; the colour menu's dots were washed out and its
// button vanished; the favourites filter left the totals alone; the hero's two count lines touched;
// and a board put three nearly empty rows above its quotes.
//
// SETUP KNOWS: POST /books (`title`, `author`), POST
// /annotations (`book_id`, `quote`, `favorite`), POST /movies (`title`, `media_type`, `genres`),
// POST /movies/{id}/cast (`character`, `actor`), POST /dialogues (`movie_id`, `quote`, `character`),
// POST /quotes (`quote`, `speaker`), the `id` each answers with, and PUT /auth/me/preferences
// (`sizeDisplay`, `sizeUi`, `sizeMono`, `sizeHand`).
//
// DECLARED EXCEPTIONS: `app.page` MEASURES, because most of these are paint and geometry, which no
// word of the vocabulary reads. It reads computed colour, opacity, border style, font size, shadow
// and the boxes of things found by their words or accessible names. It knows four things about the
// markup: a menu button carries `aria-haspopup`; the sticky things are whatever computes to
// `position: sticky` around "select all shown" and "Source files"; a colour menu's dot is
// `.color-dot`; and the glyphs are `svg`.
//
// THE MUTATIONS, each built, run red and put back:
//   (1) the dark fill off `.tp-scrim-deep`: the SHOW label has no contrast.
//   (2) CHIP_NAME_CHARS back to 18: "Somebody In The Serial" never appears.
//   (3) `.board-tile-tools` floated top right again: the menu overlaps the picture.
//   (4) `unit.line` back to "line": the film page never says "2 quotes".
//   (5) the abbreviation left on in titleCaseGenre (Go): "(rpg)" is on the page.
//   (6) the tick back on a taken starter: the chip holds a drawing.
//   (7) the order chips back in their Scroller: the first one starts left of its group.
//   (8) `--bar-h` not published: the toolbar's top is behind the phone's header.
//   (9) the stuck pair's shared edge rule out: the tabs cast a shadow on the toolbar.
//  (10) NavCount back to plain figures: the rail row holds one drawing, in 9px.
//  (11) the Library's lookup aside back: "lookup:" is on the page.
//  (12) CountLine drawing words only: the heading holds no drawing.
//  (13) the air under a tile with no strip out: the two titles are 5px apart.
//  (14) the full-strength rule for menu dots out: a dot is drawn at .65.
//  (15) the `aria-expanded` selectors out: the colour button is gone while its menu is open.
//  (16) `shown` not handed to the header: no "of" under a filtered shelf.
//  (17) the hero's gap out: the two count lines touch.
//  (18) the back button and filters in rows of their own again: Export is a row below "All boards".

import { expect, it } from 'vitest'

import { DESKTOP, PHONE, openApp } from './harness/world.mjs'

const SPEAKER = 'Somebody In The Serial'

// The world both widths walk: a show with a long-named speaker, a game, a film, a favourite, two
// books (one with quotes and so no shelf strip, one with nothing on it and so a "want to" strip) and
// a long-named speaker of a saying.
function arranged(app) {
  let made = null
  return () => {
    made ??= (async () => {
      const show = await app.setup('POST', '/movies', { title: 'A Serial Of Lines', media_type: 'show' })
      await app.setup('POST', `/movies/${show.id}/cast`, { character: SPEAKER, actor: 'Quilla Orrindale' })
      for (const n of ['first', 'second']) {
        await app.setup('POST', '/dialogues', { movie_id: show.id, quote: `The ${n} of them.`, character: SPEAKER })
      }
      const game = await app.setup('POST', '/movies', { title: 'A Game Of Roles', media_type: 'game', genres: ['Role-playing (RPG)'] })
      const bare = await app.setup('POST', '/books', { title: 'Level bare', author: 'Quilla Orrindale' })
      const quoted = await app.setup('POST', '/books', { title: 'Level quoted', author: 'Quilla Orrindale' })
      await app.setup('POST', '/annotations', { book_id: quoted.id, quote: 'A kept line.', favorite: true })
      await app.setup('POST', '/annotations', { book_id: quoted.id, quote: 'Another kept line.' })
      await app.setup('POST', '/quotes', { quote: 'Freedom is not given.', speaker: 'Subhas Chandra Bose' })
      return { show, game, bare, quoted }
    })()
    return made
  }
}

// Every element under `root` whose words match, smallest first; returns a description of the first.
const measure = (app, fn, ...args) => app.page.evaluate(fn, ...args)

// What a thing is painted at once every ancestor's opacity is multiplied in, for each match.
const paintedAt = (app, selector) => measure(app, (sel) => [...document.querySelectorAll(sel)].map((el) => {
  let o = 1
  for (let e = el; e; e = e.parentElement) o *= Number(getComputedStyle(e).opacity)
  return o
}), selector)

// The smallest visible element whose text matches, with how many drawings it holds.
const heading = (app, source) => measure(app, (src) => {
  const re = new RegExp(src, 'i')
  const hits = [...document.querySelectorAll('body *')]
    .filter((e) => re.test(e.innerText || '') && e.getBoundingClientRect().height > 0)
    .sort((a, b) => a.innerText.length - b.innerText.length || b.querySelectorAll('svg').length - a.querySelectorAll('svg').length)
  return hits.length ? { words: hits[0].innerText, drawings: hits[0].querySelectorAll('svg').length } : null
}, source)

// The box of the button whose words are these.
const box = (app, words) => measure(app, (w) => {
  const b = [...document.querySelectorAll('button')]
    .find((e) => e.getBoundingClientRect().height > 0 && e.textContent.replace(/[^\p{L} ]/gu, '').trim().toLowerCase() === w)
  const r = b.getBoundingClientRect()
  return { y: r.y, height: r.height }
}, words.toLowerCase())

const desk = openApp({ viewport: DESKTOP })
const onTheDesk = arranged(desk)

it('on a desk the rail and the headings say what they count, and no setup note sits by Export', async () => {
  await onTheDesk()
  await desk.goto('/library')
  await desk.see('Level bare')
  await desk.gone('lookup:')
  await desk.gone('vdev')

  const head = await heading(desk, '\\d+ books?\\b[\\s\\S]*\\d+ quotes?')
  expect(head, 'there is no heading count').not.toBeNull()
  expect(head.drawings, `"${head.words}" has no glyph beside its counts`).toBeGreaterThanOrEqual(2)

  const rail = await measure(desk, () => {
    const row = [...document.querySelectorAll('nav button, nav a')]
      .find((e) => /^\s*Library\s*\d/.test(e.textContent))
    if (!row) return null
    const figures = [...row.querySelectorAll('*')].filter((e) => [...e.childNodes].some((n) => n.nodeType === 3 && /\d/.test(n.textContent)))
    return { drawings: row.querySelectorAll('svg').length, sizes: figures.map((e) => parseFloat(getComputedStyle(e).fontSize)) }
  })
  expect(rail, 'no Library row with a count').not.toBeNull()
  // The row's own glyph and one for each of the two counts.
  expect(rail.drawings).toBeGreaterThanOrEqual(3)
  expect(Math.min(...rail.sizes), 'the counts are too small to read').toBeGreaterThanOrEqual(11)

  await desk.goto('/catalogue')
  await desk.see('A Serial Of Lines')
  await desk.gone('TMDB key')
  await desk.gone('lookup:')
  expect(desk.pageErrors()).toEqual([])
})

it('on a desk a quoted book stands level with an empty one, and a filtered shelf counts what it shows', async () => {
  await onTheDesk()
  await desk.goto('/library')
  await desk.see('Level bare')
  const tops = await measure(desk, () => ['Level quoted', 'Level bare'].map((title) => {
    const el = [...document.querySelectorAll('p')].find((e) => e.textContent.trim() === title)
    return el.getBoundingClientRect().top
  }))
  expect(Math.abs(tops[0] - tops[1]), `the two titles sit at ${tops.join(' and ')}`).toBeLessThan(1)

  const all = /(\d+) books?\b[\s\S]*?(\d+) quotes?/i.exec(await desk.onScreen())
  expect(all, 'the shelf does not say how much it holds').not.toBeNull()
  await desk.press('favourites')
  await desk.see(`of ${all[1]} book`)
  await desk.see(`of ${all[2]} quote`)
  await desk.press('favourites')
})

it('a speaker is named in full, a film holds quotes and a genre reads as a word', async () => {
  const { show, game } = await onTheDesk()
  await desk.goto(`/catalogue/${show.id}`)
  await desk.see(SPEAKER)
  await desk.goto('/catalogue')
  await desk.see('A Serial Of Lines')
  expect(await heading(desk, '\\d+ titles?\\b[\\s\\S]*\\d+ quotes'), 'the catalogue does not count quotes').not.toBeNull()
  await desk.gone('film lines')
  await desk.goto(`/catalogue/${game.id}`)
  await desk.see('Role-playing')
  await desk.gone('(rpg)')
  await desk.goto('/quotes/all')
  await desk.see('Subhas Chandra Bose')
})

it('on a book page the two count lines have air between them', async () => {
  const { quoted } = await onTheDesk()
  await desk.goto(`/books/${quoted.id}`)
  await desk.see('1 favourite')
  const gap = await measure(desk, () => {
    const small = (re) => [...document.querySelectorAll('body *')]
      .filter((e) => re.test((e.innerText || '').replace(/\s+/g, ' ').trim()))
      .sort((a, b) => a.innerText.length - b.innerText.length)[0]
    return small(/^1 favourite/i).getBoundingClientRect().top - small(/^2 ?quotes$/i).getBoundingClientRect().bottom
  })
  expect(gap, 'the favourites line touches the count above it').toBeGreaterThanOrEqual(4)
})

it('on a desk a board has one row above its quotes', async () => {
  await onTheDesk()
  await desk.goto('/quotes/all')
  await desk.see('Freedom is not given.')
  const middles = []
  for (const name of ['All boards', 'favourites', 'Export']) {
    const b = await box(desk, name)
    middles.push(b.y + b.height / 2)
  }
  expect(Math.max(...middles) - Math.min(...middles), `their middles are at ${middles.join(', ')}`).toBeLessThan(12)
})

it('the colour menu shows the real colours, and its button stays while it is open', async () => {
  await onTheDesk()
  await desk.goto('/quotes/all')
  await desk.see('Freedom is not given.')
  await desk.pressKey('Escape')
  const button = await desk.page.$('::-p-aria(Colour category[role="button"])')
  await button.evaluate((e) => e.scrollIntoView({ block: 'center' }))
  await button.hover()
  await button.click()
  await desk.see('Inspirational')
  const dots = await paintedAt(desk, '[role="listbox"] .color-dot, [role="menu"] .color-dot, .cs-menu .color-dot')
  expect(dots.length, 'there are no dots in the menu').toBeGreaterThan(1)
  expect(Math.min(...dots), 'a dot in the menu is washed out').toBe(1)

  // The pointer leaves and focus goes elsewhere, as it does where a press does not focus a button.
  await desk.page.evaluate(() => document.activeElement?.blur())
  await desk.page.mouse.move(2, 2)
  await expect.poll(() => button.evaluate((el) => {
    let o = 1
    for (let e = el; e; e = e.parentElement) o *= Number(getComputedStyle(e).opacity)
    return o
  }), { message: 'the button its menu came from is gone' }).toBe(1)
  await button.dispose()
})

// The sticky box round these words.
const STUCK = `(words) => {
  let e = [...document.querySelectorAll('body *')].reverse().find((x) => (x.textContent || '').trim().toLowerCase() === words)
  while (e && getComputedStyle(e).position !== 'sticky') e = e.parentElement
  return e
}`

const atLargeType = async (app, walk) => {
  const size = (n) => app.setup('PUT', '/auth/me/preferences', { sizeDisplay: n, sizeUi: n, sizeMono: n, sizeHand: n })
  await size(175)
  try {
    await app.goto('/metadata/works')
    await app.see('select all shown')
    await app.page.evaluate(() => window.scrollTo(0, 900))
    await walk()
  } finally {
    await size(100)
  }
}

it('on a desk the stuck tabs and toolbar share one edge', async () => {
  await onTheDesk()
  await atLargeType(desk, () => expect.poll(() => measure(desk, (stuck) => {
    const tabs = eval(stuck)('source files')
    // A shadow falls downward when it is offset down (dropped) or up (inset, drawn on the foot).
    return getComputedStyle(tabs).boxShadow.split(/,(?![^(]*\))/).filter((s) => {
      if (s.trim() === 'none') return false
      const [, y] = s.replace(/rgba?\([^)]*\)|oklab\([^)]*\)|color\([^)]*\)/g, '').match(/-?[\d.]+px/g).map(parseFloat)
      return /inset/.test(s) ? y < 0 : y > 0
    }).length
  }, STUCK), { message: 'shadows the tabs cast on the toolbar under them' }).toBe(0))
})

const phone = openApp({ viewport: PHONE })
const onThePhone = arranged(phone)

it('on a phone the SHOW label can be read', async () => {
  await onThePhone()
  await phone.goto('/catalogue')
  await phone.see('A Serial Of Lines')
  const contrast = await measure(phone, () => {
    const label = [...document.querySelectorAll('body *')].find((e) => e.children.length === 0 && e.textContent.trim() === 'SHOW')
    const rgba = (s) => s.match(/[\d.]+/g).map(Number)
    const s = getComputedStyle(label)
    const ink = rgba(s.color)
    const fill = rgba(s.backgroundColor)
    const alpha = fill[3] ?? 1
    const lum = (c) => {
      const [r, g, b] = c.map((v) => { const x = v / 255; return x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4 })
      return 0.2126 * r + 0.7152 * g + 0.0722 * b
    }
    // The poster behind it can be anything, so the worst of a white one and a black one.
    return Math.min(...[255, 0].map((under) => {
      const a = lum(ink.slice(0, 3))
      const b = lum(fill.slice(0, 3).map((v) => v * alpha + under * (1 - alpha)))
      return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05)
    }))
  })
  expect(contrast).toBeGreaterThan(4.5)
})

it('on a phone a board tile keeps its menu off its picture', async () => {
  await onThePhone()
  await phone.goto('/quotes')
  await phone.see('Speeches')
  const overlap = await measure(phone, () => {
    const face = [...document.querySelectorAll('button')].find((b) => /^\s*Speeches/.test(b.textContent))
    const menu = [...face.parentElement.querySelectorAll('button[aria-haspopup]')].find((b) => b !== face)
    const m = menu.getBoundingClientRect()
    // The picture is the tallest drawing on the face, whether an image or the plate drawn for one.
    const c = [...face.querySelectorAll('img, [aria-hidden="true"]')].map((e) => e.getBoundingClientRect())
      .sort((a, b) => b.height - a.height)[0]
    if (!c || c.height < 40) return 'no picture to measure'
    const w = Math.min(m.right, c.right) - Math.max(m.left, c.left)
    const h = Math.min(m.bottom, c.bottom) - Math.max(m.top, c.top)
    return w > 0 && h > 0 ? w * h : 0
  })
  expect(overlap, 'the menu button lies over the picture').toBe(0)
})

it('on a phone a new board ticks nothing and shows its order chips from the first', async () => {
  await onThePhone()
  await phone.goto('/quotes')
  await phone.press('New board')
  await phone.see('translation only')
  expect(await phone.chosen('Speeches'), 'a board already made reads as chosen').toBe(false)
  const look = await measure(phone, () => {
    const chip = (words) => [...document.querySelectorAll('[role="dialog"] button')].find((b) => b.textContent.trim() === words)
    const first = chip('translation only')
    const group = first.closest('[role="radiogroup"]')
    return {
      tick: chip('Speeches').querySelectorAll('svg').length,
      made: getComputedStyle(chip('Speeches')).borderTopStyle,
      free: getComputedStyle(chip('Proverbs')).borderTopStyle,
      cut: Math.max(0, group.getBoundingClientRect().left - first.getBoundingClientRect().left),
    }
  })
  expect(look).toEqual({ tick: 0, made: 'dashed', free: 'solid', cut: 0 })
})

it('on a phone at large type the stuck toolbar stays under the header', async () => {
  await onThePhone()
  await atLargeType(phone, () => expect.poll(() => measure(phone, (stuck) => {
    const bar = eval(stuck)('select all shown')
    const header = [...document.querySelectorAll('header')].find((h) => h.getBoundingClientRect().height > 0)
    return Math.round(header.getBoundingClientRect().bottom - bar.getBoundingClientRect().top)
  }, STUCK), { message: 'pixels of the toolbar hidden behind the header' }).toBeLessThanOrEqual(1))
})
