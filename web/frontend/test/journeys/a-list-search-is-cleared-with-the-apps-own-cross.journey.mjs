// A reader narrows a list by typing, then presses the ✕ in the box to have the
// whole list back.
//
// THE MUTATIONS, made red and put back: the ✕ removed from `SearchField`; its
// press left empty.
//
// It knows the words on the screen. Its setup knows `POST /books` with `title`.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('clears what was typed and brings the list back', async () => {
  await app.setup('POST', '/books', { title: 'Zymurgy for Lighthouses' })
  await app.setup('POST', '/books', { title: 'Quoins and Quadrats' })
  await app.goto('/metadata/works')
  await app.see('Quoins and Quadrats')

  await app.type('Search…', 'Zymurgy')
  await app.gone('Quoins and Quadrats')
  await app.press('Clear the search box')

  await app.see('Quoins and Quadrats')
  expect(await app.valueOf('Search…')).toBe('')
  await expect(app.press('Clear the search box', { timeout: 1000 }), 'an empty box still offers to clear').rejects.toThrow()
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
