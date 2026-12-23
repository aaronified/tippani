// A reader merges two copies of one book. The question says the merge cannot be undone, as the app's other questions
// of that kind do, and Cancel leaves both copies where they were.
//
// WHAT THIS GUARDS (issue 187, W-211). The question wore no such mark, though the merge deletes the other copy and
// keeps nothing to restore.
//
// SETUP KNOWS: `POST /books` with `title` and `author`.
//
// THE MUTATION, built, run and put back: the question asked without its mark again: red, "Cannot be undone" never
// appears.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('the question over two copies of a work says it cannot be undone', async () => {
  await app.setup('POST', '/books', { title: 'The Salt Almanac', author: 'Perpetua Vale' })
  await app.setup('POST', '/books', { title: 'The Salt Almanac!', author: 'Perpetua Vale' })
  await app.goto('/metadata/works')
  await app.press('Scan for duplicate works')
  await app.press('Merge into keeper')
  await app.see('Cannot be undone')
  await app.see('There is no Undo for this.')
  await app.press('Cancel')
  await app.gone('Cannot be undone')
  await app.see('Merge into keeper')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
