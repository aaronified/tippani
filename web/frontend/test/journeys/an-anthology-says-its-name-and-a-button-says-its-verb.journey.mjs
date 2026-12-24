// A reader on a phone looks for the way to start an anthology or a board, and for the way to hear one read;
// then opens an anthology with a long name under a poster of their own (#197). New anthology and Read
// aloud were a glyph alone there, and so was New board, the twin of the first; the long name was cut in the
// top bar, which was the only place that page showed it.
//
// DECLARED EXCEPTIONS, and what each knows:
//   - SETUP uses the API: POST /anthologies {title}, and PUT /auth/me/preferences with `sizeDisplay`,
//     `sizeUi`, `sizeMono` and `sizeHand`; GET /boards and PUT /boards/{id} with `name`, `description`,
//     `color`, `image_path`, `kind`, `languages` and `hidden`, to put a board away. The poster goes up
//     through the page's own picker.
//   - THE DEVICE IS GIVEN A VOICE. This browser has none, and "Read aloud" is not drawn without one, so
//     `speechSynthesis` is stood in for with a list of one.
//   - `app.page` MEASURES, because these questions are paint, which no word of the vocabulary reads: whether
//     a button's words are painted or clipped away to its glyph, and whether a printing of the anthology's
//     name is whole or cut (a clipped or ellipsised name is still all there in the page's text).
//
// THE MUTATIONS, each run red and put back:
//   - `keepLabel` off New anthology: its words are not painted;
//   - `keepLabel` off New board: the same;
//   - `keepLabel` off the Read aloud button: the board's and the anthology's are both glyphs;
//   - the anthology's heading never drawn: the long name is printed whole nowhere, on either width;
//   - the heading drawn whether or not there is a poster: the set banner's name is said a second time;
//   - the boards header's switch and button not allowed to wrap: the 320 phone slides sideways.

import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const POSTER = join(dirname(fileURLToPath(import.meta.url)), 'fixture', 'assets', 'book-1.png')
const LONG = 'Notes on Weather, Patience and the Long Way Home, Gathered Over One Slow Winter of Reading'

const giveAVoice = (app) => app.page.evaluateOnNewDocument(() => {
  Object.defineProperty(window, 'speechSynthesis', {
    configurable: true,
    value: { getVoices: () => [{ name: 'Stand-in', lang: 'en-GB' }], speak() {}, cancel() {}, addEventListener() {}, removeEventListener() {} },
  })
})

// The words of the buttons named, as painted: a clipped label sits in a 1px box.
const painted = (app, names) => app.page.evaluate((wanted) => wanted.map((name) => {
  const b = [...document.querySelectorAll('button')].find((x) => x.innerText.trim().toLowerCase() === name.toLowerCase() && x.getBoundingClientRect().width > 0)
  if (!b) return [name, false]
  const walker = document.createTreeWalker(b, NodeFilter.SHOW_TEXT)
  let node
  while ((node = walker.nextNode())) if (node.textContent.trim()) return [name, node.parentElement.getBoundingClientRect().width > 8]
  return [name, false]
}), names)

// Every printing of these words that a reader can see, sorted into the whole ones and the cut ones.
const printings = (app, words) => app.page.evaluate((wanted) => {
  const out = { whole: 0, cut: 0 }
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  let node
  while ((node = walker.nextNode())) {
    if (node.textContent.trim() !== wanted) continue
    const el = node.parentElement
    const box = el.getBoundingClientRect()
    if (box.width <= 8 || box.height <= 8) continue
    const cut = el.scrollWidth > el.clientWidth + 1 || el.scrollHeight > el.clientHeight + 4
    out[cut ? 'cut' : 'whole'] += 1
  }
  return out
}, words)

const phone = openApp({ viewport: PHONE })

it('on a phone the buttons that start a gathering and read one aloud say so', async () => {
  await giveAVoice(phone)
  await phone.goto('/anthologies')
  await phone.see('New anthology')
  expect(await painted(phone, ['New anthology']), 'down to a bare +').toEqual([['New anthology', true]])

  await phone.goto('/quotes')
  await phone.see('New board')
  expect(await painted(phone, ['New board']), 'down to a bare +').toEqual([['New board', true]])

  await phone.press('Speeches')
  await phone.press('Filters')
  await phone.see('Show only')
  expect(await painted(phone, ['Read aloud']), 'the board’s is a glyph alone').toEqual([['Read aloud', true]])

  await phone.setup('POST', '/anthologies', { title: 'Short one' })
  await phone.goto('/anthologies')
  await phone.press('Short one')
  await phone.see('Nothing here yet')
  expect(await painted(phone, ['Read aloud']), 'the anthology’s is a glyph alone').toEqual([['Read aloud', true]])
  expect(await phone.sideways(), 'the page slides sideways').toBe(0)
  expect(phone.pageErrors(), 'the page threw on the way').toEqual([])
})

// The smallest phone, with a board put away so the header carries its switch too.
const small = openApp({ viewport: { ...PHONE, width: 320 } })

it('on the smallest phone at 175% the worded New board stays on the screen beside the switch', async () => {
  const { boards } = await small.setup('GET', '/boards')
  const { name, description, color, image_path, kind, languages } = boards[0]
  await small.setup('PUT', `/boards/${boards[0].id}`, { name, description, color, image_path, kind, languages, hidden: true })
  await small.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
  await small.goto('/quotes')
  await small.see('In use')
  expect(await painted(small, ['New board']), 'down to a bare +').toEqual([['New board', true]])
  expect(await small.sideways(), 'the page slides sideways').toBe(0)
  expect(small.pageErrors(), 'the page threw on the way').toEqual([])
})

const large = openApp({ viewport: PHONE })

it('on a phone at 175% a long name under the reader’s own poster is printed whole', async () => {
  const made = await large.setup('POST', '/anthologies', { title: LONG })
  await large.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })

  // Under the banner the app draws there is one name on the page and no second heading above it.
  await large.goto(`/anthologies/${made.id}`)
  await large.see('Nothing here yet')
  expect((await printings(large, LONG)).whole, 'the name is printed over its own banner').toBe(0)

  await large.press('Front matter')
  await large.upload('Choose a poster picture', POSTER)
  await large.see('Remove the poster')
  await large.goto(`/anthologies/${made.id}`)
  await large.see('Nothing here yet')
  const now = await printings(large, LONG)
  expect(now.cut, 'the bar is meant to be too small for this name, or the case proves nothing').toBeGreaterThan(0)
  expect(now.whole, 'the whole name is printed nowhere on the page').toBe(1)
  expect(await large.sideways(), 'the page slides sideways').toBe(0)
  expect(large.pageErrors(), 'the page threw on the way').toEqual([])
})

const desk = openApp()

it('on a desk too the name under a poster is printed whole, though the crumb is cut', async () => {
  const made = await desk.setup('POST', '/anthologies', { title: LONG })
  await desk.goto(`/anthologies/${made.id}`)
  await desk.press('Front matter')
  await desk.upload('Choose a poster picture', POSTER)
  await desk.see('Remove the poster')
  await desk.goto(`/anthologies/${made.id}`)
  await desk.see('Nothing here yet')
  const now = await printings(desk, LONG)
  expect(now.cut, 'the crumb is meant to be too small for this name').toBeGreaterThan(0)
  expect(now.whole, 'the whole name is printed nowhere on the page').toBe(1)
  expect(desk.pageErrors(), 'the page threw on the way').toEqual([])
})
