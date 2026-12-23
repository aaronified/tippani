// An owner reads Metadata › Sources and is told each thing once: nothing about a
// source nothing has asked, a failure in words with the source's own message
// behind "Details", and a key field they can type in as soon as its row is opened.
//
// WHAT WENT WRONG (#162). Thirteen rows each said "0 fields" and "no answer
// recorded since the server started"; a failed source printed the whole request it
// had made, and the card closed with every one of those again under a dozen
// capital-letter labels; and setting up a key took the row's pencil and then a
// second one.
//
// WHY A JOURNEY. Each is what the screen says after a press, over a real server.
// THE SERVER IN THIS WORLD RUNS WITH TIPPANI_OFFLINE=1, so a tested supplier
// cannot be reached and the wording for that is what a reader meets.
//
// THE CASES RUN IN ORDER: the last one stores a key, which the first two must not
// find.
//
// THE MUTATIONS, each run and put back:
//   - the row's counts drawn at zero again (MetadataSources.jsx): red, "0 fields";
//   - `failureReason` returning "" (metadata_faults.go): red, the summary never says
//     the server is offline;
//   - the row printing `f.error` in place of the sentence: red, "Could not reach
//     Open Library" never appears;
//   - `KeyField` starting closed (`useState(false)`): red, nothing a person could
//     type in is named "Amazon cookie".

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const lines = async (words) => (await app.onScreen()).split('\n').filter((l) => l.trim().toLowerCase() === words).length

it('an untouched page says nothing it has nothing to say about', async () => {
  await app.goto('/metadata/sources')
  await app.see('All sources')
  await app.see('Wikipedia')
  await app.see('Test all')
  await app.gone('0 fields')
  await app.gone('no answer recorded')
  await app.gone('1 · All sources')
  // The key to the marks names the ones the rows wear, and nothing here is saved.
  await app.see('Marks:')
  await app.see('optional')
  await app.gone('saved')
  await app.see('Split names at')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a failed source is told in words, once, with its own message behind Details', async () => {
  await app.goto('/metadata/sources')
  await app.press('Test all')
  await app.see('9 sources did not answer because the server is offline')
  await app.see('Could not reach Open Library: the server is set to stay offline')
  await app.gone('https://')
  await app.gone('TIPPANI_OFFLINE')
  await app.gone('failing')
  await app.gone('last error')

  await app.press('Details: Open Library')
  await app.see('openlibrary.org')
  await app.see('TIPPANI_OFFLINE')
  await app.press('Details: Open Library')
  await app.gone('TIPPANI_OFFLINE')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a key is typed as soon as its row is opened, and each field says whether it is set', async () => {
  await app.goto('/metadata/sources')
  await app.press('Set up Amazon')
  await app.see('Amazon domain')
  expect(await lines('not set'), 'the cookie and the domain each say they are not set').toBe(2)
  await app.type('Amazon cookie', 'session-id=123')
  await app.press('Save Amazon cookie')
  await app.see('saved')
  await app.press('Replace the Amazon cookie')
  expect(await app.valueOf('Amazon cookie'), 'a stored secret is never sent back').toBe('')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
