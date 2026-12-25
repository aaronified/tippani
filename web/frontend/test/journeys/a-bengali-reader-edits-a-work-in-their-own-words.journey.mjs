// A reader who reads the app in Bengali is asked in Bengali when they edit: the buttons under a
// book's and a film's edit form, who played the part beside a film line, and what pressing a name in
// Search does. Each was English in the middle of a Bengali screen (#208).
//
// DECLARED EXCEPTION: `app.page` right-clicks a cover and a line, and rests the pointer on a name.
// The vocabulary has no word for either, and both are how a reader at a desk reaches these.
//
// SETUP KNOWS: POST /books (`title`, `author`), POST /movies (`title`, `media_type`) and its `id`,
// POST /movies/{id}/cast (`character`, `actor`), POST /dialogues (`movie_id`, `quote`, `character`)
// and PUT /auth/me/preferences (`locale`).
//
// THE MUTATIONS, each built, run red and put back:
//   (1) `EditBook`'s Save and Cancel as the English words again: the book.
//   (2) `EditMovie`'s: the film.
//   (3) "played by" written in the form again: the line.
//   (4) Search's heading tooltip written in English again: the name.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

let made = null
const arranged = () => {
  made ??= (async () => {
    await app.setup('POST', '/books', { title: 'Tallow Ledger', author: 'Ada Marsh' })
    const film = await app.setup('POST', '/movies', { title: 'Lantern Street', media_type: 'movie' })
    await app.setup('POST', `/movies/${film.id}/cast`, { character: 'Orla Quince', actor: 'Ines Brightwater' })
    await app.setup('POST', '/dialogues', { movie_id: film.id, quote: 'A line to keep.', character: 'Orla Quince' })
    await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })
    return film
  })()
  return made
}

// The middle of the smallest thing on the screen that says these words.
async function at(words) {
  const point = await app.page.evaluate((w) => {
    const holding = [...document.querySelectorAll('body *')].filter((e) => {
      const r = e.getBoundingClientRect()
      return r.width > 0 && r.height > 0 && (e.innerText || '').includes(w)
    })
    const el = holding.find((e) => !holding.some((o) => o !== e && e.contains(o)))
    if (!el) return null
    el.scrollIntoView({ block: 'center' })
    const r = el.getBoundingClientRect()
    return { x: r.x + r.width / 2, y: r.y + r.height / 2 }
  }, words)
  expect(point, `nothing on the screen says "${words}"`).not.toBeNull()
  return point
}

async function editOf(words) {
  const p = await at(words)
  await app.page.mouse.click(p.x, p.y, { button: 'right' })
  await app.press('এডিট')
}

for (const [what, path, title] of [['a book', '/library', 'Tallow Ledger'], ['a film', '/catalogue', 'Lantern Street']]) {
  it(`the buttons under ${what}'s edit form are in Bengali`, async () => {
    await arranged()
    await app.goto(path)
    await app.see(title)
    await editOf(title)
    await app.see('সেভ')
    await app.press('বাতিল')
    await app.gone('বাতিল')
    expect(app.pageErrors()).toEqual([])
  })
}

it('who played the part is said in Bengali beside the line being edited', async () => {
  const film = await arranged()
  await app.goto(`/catalogue/${film.id}`)
  await app.see('A line to keep.')
  await editOf('A line to keep.')
  await app.see('অভিনয়ে Ines Brightwater')
  expect(app.pageErrors()).toEqual([])
})

it('resting on a name in Search says in Bengali what pressing it does', async () => {
  await arranged()
  await app.goto('/search')
  await app.type('খোঁজ', 'Ada Marsh')
  await app.see('লেখক')
  const p = await at('Ada Marsh')
  await app.page.mouse.move(p.x, p.y)
  await app.see('এঁর খুঁটিনাটি দেখুন')
  expect(app.pageErrors()).toEqual([])
})
