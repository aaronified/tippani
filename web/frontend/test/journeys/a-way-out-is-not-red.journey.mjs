// A reader closes sheets that hold nothing to discard, and the ✕ on them is not red. A sheet with a tick keeps its
// red ✕, which is the half that discards.
//
// WHAT WAS WRONG (issue 199, W-233). The colour was on the drawing, so every cross was red: help, "Everything that
// needs work", "Choose a file".
//
// DECLARED EXCEPTION: A COLOUR READ OFF THE PAGE. Red is something a reader sees and the vocabulary has words, not
// colours. So `crosses` reads the drawing's ink in each control named Close on the dialog in front, and says whether
// it is the theme's danger colour (`--error`, the one thing here this file knows about the styling). It knows the
// dialog role, which is what a screen reader calls a sheet, and no class.
//
// SETUP KNOWS: PUT /admin/mounts {mounts:[{id,label,path}]}, POST /books {title,authors}, POST /annotations
// {book_id,quote}. The second reader owns one book with one line, so there is one "Attach from folder" and one "Share".
//
// THE MUTATIONS, built, run and put back, each reddening the cases named: the drawing red whatever it is told (every
// plain case); the dialog's ✕ told it is a way out although it has a tick (both "stays red" cases, and no other); the
// panel's ✕ no longer told it has no tick (the author's panel, and no other).

import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterAll, beforeAll, describe, expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const crosses = (app) => app.page.evaluate(() => {
  const probe = document.createElement('i')
  probe.style.color = 'var(--error)'
  document.body.appendChild(probe)
  const danger = getComputedStyle(probe).color
  probe.remove()
  const front = [...document.querySelectorAll('[role="dialog"][aria-modal="true"]')].pop()
  if (!front) return ['no dialog is open']
  return [...front.querySelectorAll('button[aria-label="Close"]')]
    .filter((b) => b.getClientRects().length)
    .map((b) => (getComputedStyle(b.querySelector('svg')).color === danger ? 'red' : 'plain'))
})

// WAITED FOR, NOT READ ONCE: a sheet is drawn first and its form registers the tick a moment after, so the ✕ of a
// form is plain for that moment.
const crossIs = (app, colour) => expect.poll(() => crosses(app), { timeout: 10000 }).toEqual([colour])

let folder
beforeAll(async () => {
  folder = await mkdtemp(join(tmpdir(), 'tippani-journey-mount-'))
  await writeFile(join(folder, 'A Plain Book.epub'), 'dummy')
})
afterAll(async () => {
  if (folder) await rm(folder, { recursive: true, force: true })
})

// A reader of their own with one book and one line, on a server with a mounted folder.
async function oneBookReader(app) {
  await app.setup('PUT', '/admin/mounts', { mounts: [{ id: 'library', label: 'Library', path: folder }] })
  const them = await app.secondReader({ username: 'cross-reader', password: 'cross-reader-pw' })
  const book = await them.setup('POST', '/books', { title: 'A Plain Book', authors: ['A Writer'] })
  await them.setup('POST', '/annotations', { book_id: book.id, quote: 'A line to be shared.' })
}

describe('on a phone', () => {
  const app = openApp({ viewport: PHONE })

  it('the help sheet closes with a plain ✕', async () => {
    await app.goto('/library')
    await app.press('Everything this screen can do')
    await app.press('What’s on this screen')
    await app.see('Shelf state')
    await crossIs(app, 'plain')
  })

  it('so does "Everything that needs work"', async () => {
    await app.goto('/metadata')
    await app.press('Everything that needs work')
    await app.see('low-res')
    await crossIs(app, 'plain')
  })

  it('a form with a tick stays red', async () => {
    await app.goto('/anthologies')
    await app.press('New anthology')
    await app.see('Title')
    await crossIs(app, 'red')
  })

  it('"Choose a file" closes with a plain ✕', async () => {
    await oneBookReader(app)
    await app.goto('/metadata/files')
    await app.press('Attach from folder')
    await app.see('A Plain Book.epub')
    await crossIs(app, 'plain')
    expect(app.pageErrors(), 'the page threw on the way').toEqual([])
  })
})

describe('at a desk', () => {
  const app = openApp()

  it('the help sheet closes with a plain ✕', async () => {
    await app.goto('/library')
    await app.press('Help for Library')
    await app.see('Everywhere')
    await crossIs(app, 'plain')
  })

  it('a form with a tick stays red', async () => {
    await app.goto('/anthologies')
    await app.press('New anthology')
    await app.see('Title')
    await crossIs(app, 'red')
  })

  it('so does an author’s panel, where nothing waits to be saved', async () => {
    await app.goto('/library')
    await app.press('On the Shortness of Life')
    await app.press('Seneca')
    await app.see('Sort name')
    await crossIs(app, 'plain')
  })

  it('"Choose a file" and the share window close with a plain ✕', async () => {
    await oneBookReader(app)
    await app.goto('/metadata/files')
    await app.press('Attach from folder')
    await app.see('A Plain Book.epub')
    await crossIs(app, 'plain')

    await app.goto('/library')
    await app.press('A Plain Book')
    await app.see('A line to be shared.')
    await app.press('Share')
    await app.see('Format')
    await crossIs(app, 'plain')
    expect(app.pageErrors(), 'the page threw on the way').toEqual([])
  })
})
