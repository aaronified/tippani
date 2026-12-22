// A reader opens Metadata > Source files on their phone, and reads the list.
//
// WHAT WENT WRONG (#154). Each work's two buttons would not shrink, so the title
// beside them did: it printed one letter a line down two screens, the second
// button ran off the right edge, and the page slid sideways under a thumb (which
// is also what threw the help pop-up half off the screen). And the "Found files"
// shortcut opened the Checks menu rather than the found files.
//
// THE MUTATIONS, both run. Put `flex-none` back on the two buttons' group (and
// take the name's 12em basis away) and the first case goes red on the split words
// and the slide. Point "Found files" back at /checks and the second goes red on
// the menu.
//
// SETUP KNOWS: PUT /admin/mounts {mounts:[{id,label,path}]}, POST /books {title,authors},
// POST /annotations {book_id,quote}. An admin mounts folders, and the reader here is one.

import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterAll, beforeAll, expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const TITLE = 'The Extraordinarily Long and Unreasonably Detailed Chronicle of a Household'
let folder

beforeAll(async () => {
  folder = await mkdtemp(join(tmpdir(), 'tippani-journey-mount-'))
  await app.setup('PUT', '/admin/mounts', { mounts: [{ id: 'library', label: 'Library', path: folder }] })
  const book = await app.setup('POST', '/books', { title: TITLE, authors: ['A Writer'] })
  await app.setup('POST', '/annotations', { book_id: book.id, quote: 'No.' })
})

afterAll(async () => {
  if (folder) await rm(folder, { recursive: true, force: true })
})

it('a long title reads in words, with its buttons on the screen', async () => {
  await app.goto('/metadata/files')
  await app.see(TITLE)
  await app.see('Attach from folder')
  expect(await app.splitWords()).toEqual([])
  expect(await app.sideways()).toBe(0)
})

it('the Found files shortcut opens the found files, and Back returns', async () => {
  await app.goto('/metadata')
  await app.press('Found files')
  await app.see('Nothing is waiting here')
  await app.press('Back')
  await app.see('Found files')
})
