// A reader reads the messages that send them somewhere: the source files console, two copies of a film about to be
// merged, a re-verify they close while it is still running, and the search index they try to rebuild under it. None of
// them names a page, a place or a thing the web app does not have.
//
// WHAT THIS GUARDS (issue 189, W-212 and W-214, and the rest of the same kind). The console offered "Add folders in
// Settings > Server", which has no folders; merging two films asked about "books"; closing a running check said to
// find it in Settings → Jobs; and a rebuild refused under it said to stop it there.
//
// SETUP KNOWS: `POST /movies` with `title` and `director`, `POST /people/ensure` with `kind` and `name`, and `PUT
// /admin/metadata-keys` with `tmdb_key`. THE SERVER is given a proxy that takes a connection and never answers
// (`HTTPS_PROXY`), and is not put offline (`TIPPANI_OFFLINE`), so that a check stays running for as long as the
// reader looks at it.
//
// THE MUTATIONS, built, run and put back, each reddening the case named: the folders link put back (the console); the
// word "book" in the merge question (the merge); the old words under the running check and in its toast (the check);
// and the server's sentence shown for a refused rebuild (the check).

import { createServer } from 'node:net'

import { afterAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const held = new Set()
const silent = createServer((socket) => {
  held.add(socket)
  socket.on('error', () => {})
})
await new Promise((resolve) => silent.listen(0, '127.0.0.1', resolve))
const proxy = `http://127.0.0.1:${silent.address().port}`
afterAll(() => {
  for (const socket of held) socket.destroy()
  silent.close()
})

const app = openApp({ env: { TIPPANI_OFFLINE: '', HTTPS_PROXY: proxy, HTTP_PROXY: proxy, NO_PROXY: '127.0.0.1,localhost' } })

it('the source files console offers no folders page', async () => {
  await app.goto('/metadata/files')
  await app.see('Review found files on Checks')
  await app.gone('Add folders in Settings')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('two copies of a film are asked about as copies, not books', async () => {
  await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms' })
  await app.setup('POST', '/movies', { title: 'Sedge Lantern Rooms!' })
  await app.goto('/metadata/works')
  await app.press('Scan for duplicate works')
  await app.press('Merge into keeper')
  await app.see('Merge 1 copy into the one you keep?')
  await app.gone('Merge 1 book')
  await app.press('Cancel')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('closing a running check names no jobs page', async () => {
  await app.setup('PUT', '/admin/metadata-keys', { tmdb_key: 'a-key-nothing-answers' })
  // Several, each waiting out its own lookup, so that the check is still running at the end.
  for (const director of ['Oriel Thistlewick', 'Perpetua Vale', 'Ysolde Penhallow', 'Lioba Thurlow']) {
    await app.setup('POST', '/movies', { title: `A film by ${director}`, director })
    await app.setup('POST', '/people/ensure', { kind: 'director', name: director })
  }
  await app.goto('/metadata/people')
  await app.press('Re-verify saved')
  await app.see('Closing does not stop the check.')
  await app.gone('Settings → Jobs')
  await app.press('Close')
  // The toast, whole: it fades by itself, so words waited to be gone from it would be gone either way.
  await app.said('Still running')
  // The server refuses a rebuild under a running job, and its own sentence sends the reader to a jobs page.
  await app.goto('/settings/admin')
  await app.press('Rebuild')
  await app.see('A job is running. Try this again when it has finished.')
  await app.gone('Settings → Jobs')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
