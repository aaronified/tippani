// A reader makes a first anthology and opens it while it is still empty, on a phone and at a desk (#166).
// The new-anthology sheet sent them to a quote's menu, which has no such row; the page had two Back
// keys, two pencils, a bare + and two ⋯ menus, one of them missing Save PDF; EPUB wore the Read glyph
// and Save PDF the printer's; Read opened a title over a red block; and at a desk the page stopped
// short of where every other page ends.
//
// DECLARED EXCEPTIONS, and what each knows:
//   - SETUP uses the API: POST /anthologies {title}, POST /anthologies/{id}/fill {rule, auto}, GET /books
//     and POST /annotations {book_id, quote, tags}.
//   - `app.page` MEASURES, because these questions are paint and geometry, which no word of the
//     vocabulary reads: (1) whether a button's words are painted or clipped away to its glyph (a
//     clipped word is still in the page's text); (2) how many buttons that open a menu are drawn beside
//     the top bar's own (by `aria-haspopup`); (3) the drawing inside a menu row or a button, to say two are different; (4) how
//     far right the set banner and the header's buttons reach, against the top bar's ⋯, and how tall
//     the banner is.
//
// THE MUTATIONS, each run red and put back:
//   - the old "from any quote's menu" sentence back in `anthologies.fill.none`: the sheet says it;
//   - the in-page Back drawn on a phone again: "All anthologies" is on the screen;
//   - `keepLabel` off the Add a section button: its words are not painted;
//   - `keepLabel` off the waiting button: its count is not painted;
//   - the page's own ⋯ put back: the page draws a menu of its own;
//   - EPUB's glyph back to IconReading: it matches Read's;
//   - Front matter's glyph back to the pencil: it matches Edit's;
//   - the reader's empty line removed: it never appears;
//   - the old "from any passage's menu" sentence back in `anthologies.list.empty`: the empty list says it;
//   - Save PDF's glyph back to the printer: two rows share a glyph;
//   - `.anthology-read { max-width: 56rem }` back: the Read button stops 108px short of the ⋯;
//   - the page's rule for the set banner removed: the banner stops short of the ⋯;
//   - that rule's `max-height` removed: the banner grows with the page, past 420px.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const EMPTY = 'Empty so far'
const NOTHING = 'There is nothing in this anthology yet.'
const MENU = 'Everything this screen can do'

// The words of the buttons named, as painted: a clipped label sits in a 1px box.
const painted = (app, names) => app.page.evaluate((wanted) => wanted.map((name) => {
  const b = [...document.querySelectorAll('button')].find((x) => x.innerText.trim().toLowerCase() === name.toLowerCase() && x.getBoundingClientRect().width > 0)
  if (!b) return [name, false]
  const walker = document.createTreeWalker(b, NodeFilter.SHOW_TEXT)
  let node
  while ((node = walker.nextNode())) if (node.textContent.trim()) return [name, node.parentElement.getBoundingClientRect().width > 8]
  return [name, false]
}), names)

// An empty anthology has no passage or heading with a menu of its own, so the only menu button the
// screen should draw is the top bar's.
const pageMenus = (app) => app.page.evaluate((bar) =>
  [...document.querySelectorAll('main button[aria-haspopup="menu"]')]
    .filter((b) => b.getBoundingClientRect().width > 0 && b.getAttribute('aria-label') !== bar).length, MENU)

const glyphOf = (app, selector, name) => app.page.evaluate((sel, wanted) => {
  const el = [...document.querySelectorAll(sel)].find((x) => x.innerText.trim().toLowerCase() === wanted.toLowerCase())
  return el?.querySelector('svg')?.innerHTML ?? ''
}, selector, name)

const phone = openApp({ viewport: PHONE })

it('on a phone the page has one Back, one menu and worded buttons, and an empty reading says so', async () => {
  // No anthology yet: neither the empty list nor the new sheet sends the reader to a quote's menu.
  await phone.goto('/anthologies')
  await phone.see('choose Add to anthology on search results')
  await phone.gone('any passage’s menu')
  await phone.press('New anthology')
  await phone.see('Add passages later from search results')
  await phone.gone('any quote')

  await phone.setup('POST', '/anthologies', { title: EMPTY })
  await phone.goto('/anthologies')
  await phone.press(EMPTY)
  await phone.see('Nothing here yet')
  await phone.gone('All anthologies')
  expect(await pageMenus(phone), 'the page draws a menu of its own beside the bar’s').toBe(0)
  expect(await painted(phone, ['Edit', 'Read', 'Add a section', 'Front matter']), 'a button is down to its glyph')
    .toEqual([['Edit', true], ['Read', true], ['Add a section', true], ['Front matter', true]])
  expect(await glyphOf(phone, 'button', 'Front matter'), 'two pencils').not.toBe(await glyphOf(phone, 'button', 'Edit'))
  const read = await glyphOf(phone, 'button', 'Read')

  await phone.press(MENU)
  await phone.see('Save PDF')
  const rows = ['Edit', 'Export', 'EPUB', 'Print', 'Save PDF', 'What goes in it', 'Delete']
  const glyphs = []
  for (const row of rows) glyphs.push(await glyphOf(phone, '[role="menuitem"]', row))
  expect(glyphs.filter(Boolean), 'a row with no glyph').toHaveLength(rows.length)
  expect(new Set(glyphs).size, 'two actions share a glyph').toBe(rows.length)
  expect(glyphs[rows.indexOf('EPUB')], 'EPUB wears the Read glyph').not.toBe(read)
  await phone.pressKey('Escape')

  await phone.press('Read')
  await phone.see(NOTHING)
  expect(phone.pageErrors(), 'the page threw on the way').toEqual([])
})

const fed = openApp({ viewport: PHONE })

it('on a phone a fed anthology says how many are waiting', async () => {
  const made = await fed.setup('POST', '/anthologies', { title: 'Kept fed' })
  await fed.setup('POST', `/anthologies/${made.id}/fill`, { rule: 'tag=Hope', auto: true })
  const { books } = await fed.setup('GET', '/books')
  await fed.setup('POST', '/annotations', { book_id: books[0].id, quote: 'A line written after the anthology.', tags: ['Hope'] })

  await fed.goto(`/anthologies/${made.id}`)
  await fed.see('Add 1 waiting')
  expect(await painted(fed, ['Add 1 waiting']), 'the count is down to a bare +').toEqual([['Add 1 waiting', true]])
  expect(fed.pageErrors(), 'the page threw on the way').toEqual([])
})

const desk = openApp()

it('on a desk the page ends where the top bar does, and an empty reading says so', async () => {
  await desk.setup('POST', '/anthologies', { title: EMPTY })
  await desk.goto('/anthologies')
  await desk.press(EMPTY)
  await desk.see('Nothing here yet')
  const edges = await desk.page.evaluate((menu) => {
    const right = (el) => Math.round(el.getBoundingClientRect().right)
    const by = (name) => [...document.querySelectorAll('button')].find((b) => b.innerText.trim() === name)
    const banner = [...document.querySelectorAll('[data-title]')].find((e) => e.getBoundingClientRect().height > 0)
    return {
      bar: right([...document.querySelectorAll(`[aria-label="${menu}"]`)].find((b) => b.getBoundingClientRect().width > 0)),
      read: right(by('Read')),
      banner: right(banner),
      tall: Math.round(banner.getBoundingClientRect().height),
    }
  }, MENU)
  expect(Math.abs(edges.read - edges.bar), `the header stops short ${JSON.stringify(edges)}`).toBeLessThanOrEqual(2)
  expect(Math.abs(edges.banner - edges.bar), `the banner stops short ${JSON.stringify(edges)}`).toBeLessThanOrEqual(2)
  expect(edges.tall, 'the banner grew with the page and fills the first screen').toBeLessThan(420)
  await desk.see('All anthologies')
  expect(await pageMenus(desk), 'the page draws a menu of its own beside the bar’s').toBe(0)

  await desk.press('Read')
  await desk.see(NOTHING)
  expect(desk.pageErrors(), 'the page threw on the way').toEqual([])
})
