// A reader merges two people, two characters, and a pair of duplicate spellings. The message after each offers Undo,
// which puts the records back, and nothing sends the reader to a bin.
//
// WHAT THIS GUARDS (issue 184, W-204). The merge question said "Undo it from the bin", which the web page does not
// have (ADR-0945), and the message after merging offered no Undo. The help for anthologies and for a card's actions spoke
// of the same bin.
//
// DECLARED EXCEPTION: `app.page` presses the message's Undo after a merge made on a record's own sheet. The sheet is
// still up, the message lies over it, and `press` looks only inside an open sheet. The button is found by its word in
// the message, and pressed with the mouse where it is drawn, so one that something covers is not pressed.
//
// SETUP KNOWS: `POST /books` with `title` and `author`; `POST /people/ensure` with `kind` and `name`; `POST /movies`
// with `title`, `POST /movies/{id}/cast` with `character` and `actor`, and GET of the same.
//
// THE MUTATIONS, built, run and put back, each reddening the journey named: the plain message in place of the one with
// Undo (the person, and the character); no Undo from a duplicate card (the duplicates); the Undo not re-reading the
// record it put back (the person); and the bin sentences put back in the two help entries (the help).

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

beforeAll(async () => {
  await app.setup('POST', '/books', { title: 'Marlow Ledger', author: 'Ysolde Penhallow' })
  await app.setup('POST', '/books', { title: 'Sedge Accounts', author: 'Corvin Ashby' })
  for (const name of ['Bramwell Teasdale', 'Bramwell Teasdal', 'Bramwell Teasdall']) {
    await app.setup('POST', '/people/ensure', { kind: 'author', name })
  }
  const film = await app.setup('POST', '/movies', { title: 'Tallow Harbour Nights' })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: 'Ninian Marrowby', actor: 'Oriel Thistlewick' })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: 'Perpetua Vale', actor: 'Halla Voss' })
  await app.setup('GET', `/movies/${film.id}/cast`)
})

// The Undo in the message, pressed as a reader presses it over an open sheet.
async function pressUndoInTheMessage() {
  const at = await app.page.waitForFunction(() => {
    const button = [...document.querySelectorAll('[role="status"] button')].find((b) => b.textContent.trim() === 'Undo')
    if (!button) return null
    const r = button.getBoundingClientRect()
    return { x: r.left + r.width / 2, y: r.top + r.height / 2 }
  }, { timeout: 5000 }).then((found) => found.jsonValue())
  await app.page.mouse.click(at.x, at.y)
}

// The question, as it is asked, and the merge.
async function merge(verb, find, other) {
  await app.press(verb)
  await app.type('find the record to fold into', find)
  await app.press(other)
  await app.see('Can be undone')
  await app.see('Press Undo in the message that follows.')
  await app.gone('the bin')
  await app.press('Merge them')
}

it('two people merged come apart with Undo', async () => {
  await app.goto('/metadata/people')
  await app.press('Ysolde Penhallow')
  await app.see('author · 1 work')
  await merge('Merge with another person', 'Corvin', 'Corvin Ashby')
  await app.see('Corvin Ashby is part of Ysolde Penhallow now')
  await app.see('author · 2 works')
  await pressUndoInTheMessage()
  await app.see('Restored')
  await app.see('author · 1 work')
  await app.goto('/metadata/people')
  await app.see('Corvin Ashby')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('two characters merged come apart with Undo', async () => {
  await app.goto('/metadata/characters')
  await app.press('Ninian Marrowby')
  await merge('Merge with another character', 'Perpetua', 'Perpetua Vale')
  await app.see('Perpetua Vale is part of Ninian Marrowby now')
  await pressUndoInTheMessage()
  await app.see('Restored')
  await app.goto('/metadata/characters')
  await app.see('Perpetua Vale')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('duplicate spellings merged from their card come apart with Undo', async () => {
  await app.goto('/metadata/people')
  await app.press('Merge into “Bramwell Teasdale”')
  await app.see('2 records are part of Bramwell Teasdale now')
  await app.gone('Possible duplicates')
  await app.press('Undo')
  await app.see('Restored')
  await app.see('Possible duplicates')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the help for anthologies and for a cover’s menu names no bin', async () => {
  await app.goto('/anthologies')
  await app.press('Help for Anthologies')
  await app.pressAll('▸ more')
  await app.see('There is no Undo for this, so it asks first.')
  await app.gone('the bin')
  await app.goto('/library')
  await app.press('Help for Library')
  await app.pressAll('▸ more')
  await app.see('says how many quotes go with it, and offers Undo.')
  await app.gone('the bin')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
