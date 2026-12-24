// A reader fetches an author's portrait on a server that cannot reach anyone, and
// both the picker and Metadata Sources say nobody was reached, rather than that
// nothing was found.
//
// THE SERVER IN THIS WORLD RUNS WITH TIPPANI_OFFLINE=1, so every supplier really
// is unreachable and nothing leaves this container.
//
// SETUP KNOWS: `POST /books` with `title` and `author`, and
// `PUT /admin/metadata-keys` with `google_scrape`.
//
// THE MUTATIONS, each run and put back:
//   - `failed` given to `recordAsk` as nil in the image search: red, the Sources
//     page has no line about Wikimedia;
//   - the failed branch of the picker's trace removed: red, the picker says
//     "Wikimedia: 0 pictures".

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('a search that reached nobody says so, in the picker and on the Sources page', async () => {
  const book = await app.setup('POST', '/books', { title: 'The Dispossessed', author: 'Ursula K. Le Guin' })
  await app.setup('PUT', '/admin/metadata-keys', { google_scrape: true })

  await app.goto(`/books/${book.id}`)
  await app.press('Ursula K. Le Guin')
  await app.press('Fetch')

  await app.see('2 sources did not answer because the server is offline')
  await app.see('Could not reach Wikimedia: the server is set to stay offline')
  await app.see('Could not reach Google Images: the server is set to stay offline')
  await app.gone('Nothing came back')
  await app.gone('0 pictures')

  await app.goto('/metadata/sources')
  await app.see('Could not reach Wikimedia: the server is set to stay offline')
  await app.see('Could not reach Google Images: the server is set to stay offline')
  await app.gone('found nothing')

  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
