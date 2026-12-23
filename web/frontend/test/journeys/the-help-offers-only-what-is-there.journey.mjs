// A reader on a phone reads the Library's help. It names what a book's own menu offers, and speaks of no selection
// mode, which the web page no longer has (ADR-0945).
//
// WHAT THIS GUARDS (issue 187, W-210). The help described ticking cards and the bar that opened, and offered "Select",
// "Fill gaps" and a quiz from a cover's own menu. An empty anthology sent the reader to the same bar.
//
// SETUP KNOWS: `POST /books` with `title` and `author`, and `POST /anthologies` with `title`.
//
// THE MUTATIONS, built, run and put back, each reddening the journey named: the selecting entry put back (the help);
// the old sentence for a cover's menu (the help); and the old empty-anthology sentence (the anthology).

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({ viewport: { width: 390, height: 844, hasTouch: true } })

it('the help names what a book’s menu offers, and no selection', async () => {
  await app.setup('POST', '/books', { title: 'Marlow Ledger', author: 'Ysolde Penhallow' })
  await app.goto('/library')
  await app.press('Everything this screen can do')
  await app.press('What’s on this screen')
  await app.pressAll('▸ more')
  await app.see('for Add source file, Edit, Add to anthology and Delete.')
  await app.see('On a card, it opens the card’s menu.')
  await app.see('press Fetch empty… to fill only their empty fields.')
  await app.gone('Selecting several')
  await app.gone('selection bar')
  await app.gone('Fill gaps')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('an empty anthology points at controls that are there', async () => {
  const made = await app.setup('POST', '/anthologies', { title: 'Nothing Yet' })
  await app.goto(`/anthologies/${made.id}`)
  await app.see('choose Add to anthology on the results, or choose it from a book’s or film’s own menu.')
  await app.gone('selection bar')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
