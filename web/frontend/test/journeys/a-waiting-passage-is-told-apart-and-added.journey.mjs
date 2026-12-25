// A reader takes the passages waiting for an anthology. Each box carries its own passage for a screen reader, so
// three boxes with one name can be told apart (#222, W-275), and pressing Add puts the passage in the anthology
// (#222, W-274).
//
// WHAT WAS WRONG. Every box was "Add this passage" and nothing else. And the journey about an anthology that keeps
// itself fed stopped at the sheet, so nothing held that Add adds.
//
// DECLARED EXCEPTION: `app.page` reads the accessibility tree for each box's DESCRIPTION, which a screen reader
// says after the name and which no word of the vocabulary reads.
//
// SETUP KNOWS: POST /books {title, authors}, POST /annotations {book_id, quote, tags}, POST /anthologies {title},
// POST /anthologies/{id}/fill {rule, auto}. The writes after the fill are what is left waiting.
//
// THE MUTATIONS, built, run and put back: the boxes given no description; the tick adding nothing.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const boxes = async () => {
  const found = []
  const walk = (node) => {
    if (!node) return
    if (node.role === 'checkbox' && node.name === 'Add this passage') found.push(node.description || '')
    for (const c of node.children || []) walk(c)
  }
  walk(await app.page.accessibility.snapshot({ interestingOnly: false }))
  return found
}

it('each waiting passage is described by its own words, and Add puts them in', async () => {
  const book = await app.setup('POST', '/books', { title: 'A Book Of Tides', authors: ['A Writer'] })
  const write = (quote) => app.setup('POST', '/annotations', { book_id: book.id, quote, tags: ['harbour'] })
  await write('The first line, taken at once.')
  const made = await app.setup('POST', '/anthologies', { title: 'Harbour lines' })
  await app.setup('POST', `/anthologies/${made.id}/fill`, { rule: 'tag=harbour', auto: true })
  await write('Nobody argues with fog.')
  await write('A rope remembers every knot.')

  await app.goto('/anthologies')
  await app.press('Harbour lines')
  await app.press('Add 2 waiting')
  await app.see('Untick any you do not want')
  const said = await boxes()
  expect(said.length, 'the boxes on the sheet').toBe(2)
  for (const line of ['Nobody argues with fog.', 'A rope remembers every knot.']) {
    expect(said.filter((d) => d.includes(line)).length, `the box for "${line}"`).toBe(1)
  }

  await app.press('Add 2')
  await app.gone('Untick any you do not want')
  await app.gone('Add 2 waiting')
  await app.see('Nobody argues with fog.')
  await app.see('A rope remembers every knot.')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
