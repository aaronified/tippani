// An English reader keeps a Hindi book. Its chapter is drawn as a small label,
// and the letters stay joined; an English chapter beside it keeps the spacing
// the label is drawn with.
//
// WHY THIS EXISTS (W-295). The rule that takes letter spacing off a script
// written along a headline knew Bengali only.
//
// THE MUTATION, made red and put back: the Devanagari line taken out of the
// script list in bengaliText.js.
//
// It knows the words on the screen. Its setup knows `POST /books` with `title`
// and `author`, and `POST /annotations` with `book_id`, `quote` and `chapter`.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('a Hindi chapter is not pulled apart, and an English one is as it was', async () => {
  const book = await app.setup('POST', '/books', { title: 'गोदान', author: 'प्रेमचंद' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'होरी ने कहा', chapter: 'पहला अध्याय' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'A second line', chapter: 'The Old Orchard' })

  await app.goto(`/books/${book.id}`)
  await app.see('पहला अध्याय')
  expect(await app.letterGap('पहला अध्याय'), 'the Hindi chapter is in loose letters').toBe(0)
  expect(await app.letterGap('The Old Orchard'), 'the English label lost its spacing').toBeGreaterThan(0)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
