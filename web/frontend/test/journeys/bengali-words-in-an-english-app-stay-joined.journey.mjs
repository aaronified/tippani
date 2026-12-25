// An English reader keeps a Bengali book. Its chapter is drawn as a small label,
// and the letters stay joined; an English chapter beside it keeps the spacing
// the label is drawn with.
//
// WHY THIS EXISTS (W-247). The rule that takes letter spacing off Bengali asked
// for `lang="bn"`, and a reader's own words in an English app carried none.
//
// THE MUTATION, made red and put back: `markBengaliText()` removed from main.
//
// It knows the words on the screen. Its setup knows `POST /books` with `title`
// and `author`, and `POST /annotations` with `book_id`, `quote` and `chapter`.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('a Bengali chapter is not pulled apart, and an English one is as it was', async () => {
  const book = await app.setup('POST', '/books', { title: 'পথের পাঁচালী', author: 'বিভূতিভূষণ বন্দ্যোপাধ্যায়' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'আম আঁটির ভেঁপু', chapter: 'বল্লালী বালাই' })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'A second line', chapter: 'The Old Orchard' })

  await app.goto(`/books/${book.id}`)
  await app.see('বল্লালী বালাই')
  expect(await app.letterGap('বল্লালী বালাই'), 'the Bengali chapter is in loose letters').toBe(0)
  expect(await app.letterGap('The Old Orchard'), 'the English label lost its spacing').toBeGreaterThan(0)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
