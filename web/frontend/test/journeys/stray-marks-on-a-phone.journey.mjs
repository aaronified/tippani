// A reader opens Stray marks on a phone: the rule chips keep to one row, and the page does not
// say its own name a second time under the bar that already says it.
//
// SETUP KNOWS: a second reader (so the library holds these quotes and no others), POST /books
// {title, authors} and POST /annotations {book_id, quote}; and the address /checks/marks.
//
// THE DECLARED EXCEPTIONS: where things are drawn, which no word says. The tops of the chips
// (buttons reading "All" or ending in a count), and the size of the heading named Stray marks,
// which a screen reader still hears and an eye should not see.
//
// THE MUTATIONS: let the chips wrap again; draw the embedded heading again; take the phone's search
// box away, or stop it narrowing the list (#195 W-227: a phone draws no search field in its top
// bar, so this page had none).

import { beforeAll, expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

// The second reader's own session, kept for the case that adds a second book.
let marksReader

beforeAll(async () => {
  const them = marksReader = await app.secondReader({ username: 'phone-marks', password: 'phone-marks-pw' })
  const book = await them.setup('POST', '/books', { title: 'A Book of Stray Marks', authors: ['A. Writer'] })
  for (const quote of [
    'Be a good neigh- bour to them.',
    'See /very/long/ in the old edition.',
    'Call  me Ishmael.',
    'A space before the comma , here.',
    'Doubled,, punctuation.',
  ]) {
    await them.setup('POST', '/annotations', { book_id: book.id, quote })
  }
})

it('keeps the rule chips on one row that scrolls', async () => {
  await app.goto('/checks/marks')
  await app.see('select all')
  const tops = await app.page.$$eval('button', (all) => all
    .filter((b) => /^all$|×\d+$/i.test(b.innerText.trim()))
    .map((b) => Math.round(b.getBoundingClientRect().top)))
  expect(tops.length, 'All and at least three rules').toBeGreaterThan(3)
  expect(new Set(tops).size).toBe(1)
  expect(await app.sideways(), 'the row scrolls, not the page').toBe(0)
})

it('draws its name once', async () => {
  await app.goto('/checks/marks')
  await app.see('select all')
  const drawn = await app.page.$$eval('::-p-aria([name="Stray marks"][role="heading"])',
    (hs) => hs.filter((h) => h.getBoundingClientRect().width > 2).length)
  expect(drawn).toBe(0)
  await app.see('Stray marks')
})

it('is narrowed by what the reader types', async () => {
  const them = marksReader
  const book = await them.setup('POST', '/books', { title: 'Ferry Ledger', authors: ['A. Writer'] })
  await them.setup('POST', '/annotations', { book_id: book.id, quote: 'The  ferry is late.' })
  await app.goto('/checks/marks')
  await app.see('A Book of Stray Marks')
  await app.see('Ferry Ledger')
  await app.type('Search stray marks', 'ledger')
  await app.gone('A Book of Stray Marks')
  await app.see('Ferry Ledger')
})
