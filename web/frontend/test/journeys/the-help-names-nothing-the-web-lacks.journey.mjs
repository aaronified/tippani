// A reader opens the help, screen by screen on a phone and for the whole app at a desk. It names no screen, key,
// shortcut, button or switch the web app does not have.
//
// WHAT THIS GUARDS (issue 189, W-212 and W-213, and the rest of the same kind). The help sent the reader to Settings ›
// Sections and Metadata › Colours, promised home-screen shortcuts for a quiz and pending imports, told them to press ?
// for a list of keys and G then S for Stats, and described a copy button, an import list, grouping and a tab strip.
//
// Each screen is asked to show its new words first, so that the words it must not show are looked for in an open help.
//
// SETUP KNOWS: `POST /books` with `title` and `author`, `POST /annotations` with `book_id` and `quote`, and `POST
// /anthologies` with `title`.
//
// THE MUTATIONS, built, run and put back, each reddening the case named: the old words for turning anthologies off
// (the phone); the old installed-app sentence (the phone); the copy entry put back on the book page (the phone); the
// old keyboard sentence (the desk); and the old tab-strip sentence (the desk).

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const phone = openApp({ viewport: { width: 390, height: 844, hasTouch: true } })

it('on a phone, each screen’s help promises only what is there', async () => {
  const book = await phone.setup('POST', '/books', { title: 'Marlow Ledger', author: 'Ysolde Penhallow' })
  await phone.setup('POST', '/annotations', { book_id: book.id, quote: 'A ledger remembers what the clerk forgets.' })
  const made = await phone.setup('POST', '/anthologies', { title: 'Nothing Yet' })

  // [the screen, what its help now says, what it must no longer say]
  const screens = [
    [`/anthologies/${made.id}`,
      ['Off by default, and this web app has no switch for it.', 'long-press its icon for Capture a quote.',
        'Back, Search and Add within thumb’s reach'],
      ['Settings → Sections', 'Daily quiz', 'Pending imports', 'sends it straight to import', 'turned on in Settings',
        'a badge counts imports waiting', 'user management']],
    [`/books/${book.id}`, ['A colour’s name is used everywhere.'],
      ['Copies the quote and its credit', 'Metadata › Colours', 're-read count']],
    ['/quotes', ['Favourites, and a sort by recent or speaker.'],
      ['Copies the quote and its credit', 'Break the grid into sections', 'Grouping by language']],
    ['/search', ['Where to search'], ['A globe in the lens']],
    ['/checks', ['what a file scan proposes for your works'], ['Imports waiting', 'Rows here only open the work']],
    ['/settings/theme', ['Light or dark, the material set, colours and the accent.'],
      ['cover sizes', 'Button labels', 'Which sections of the app', 'shown doing its own job', 'the font draws that row']],
    ['/metadata', [], ['Language marks']],
    ['/settings/connections', ['Which separators split'], []],
    ['/profile', ['Your username: the name you sign in with.'], ['user list']],
  ]
  for (const [path, says, not] of screens) {
    await phone.goto(path)
    await phone.press('Everything this screen can do')
    await phone.press('What’s on this screen')
    await phone.pressAll('▸ more')
    for (const words of says) await phone.see(words)
    for (const words of not) await phone.gone(words)
  }
  expect(phone.pageErrors(), 'the page threw on the way').toEqual([])
})

const desk = openApp()

it('at a desk, the help names the keys and the sidebar the web has', async () => {
  await desk.goto('/library')
  await desk.press('Help for Library')
  await desk.press('Everywhere')
  await desk.pressAll('▸ more')
  await desk.see('G then H, L, C or Q goes to Home, Library, Catalogue or Quotes.')
  await desk.see('Every screen, down the left edge')
  await desk.see('for share, edit, favourite and delete')
  await desk.gone('Press ? for the full list')
  await desk.gone('Quotes or Stats')
  await desk.gone('In a quiz')
  await desk.gone('always in the top bar')
  await desk.gone('for copy, share')
  expect(desk.pageErrors(), 'the page threw on the way').toEqual([])
})
