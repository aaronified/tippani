// Whoever fills an empty Tippani with the screenshot seed script gets the whole library even when the
// server cannot fetch a portrait. The server answered 502 and the seed stopped there, with no
// anthologies, no bin and nothing staged (#206).
//
// DECLARED EXCEPTION: the thing a person does here is run `scripts/screenshots/seed.mjs`, so this
// knows that file's path and its `--base-url` flag, and the account it makes (its `--help` prints
// both). The server is offline, so it cannot fetch the portrait. The script's own lookups of Wikimedia
// and Open Library are answered by a stand-in `fetch`: a portrait has an address, and no cover does.
//
// THE MUTATION, built, run red and put back: the portrait's `try` around `PUT /people` out.

import { execFile } from 'node:child_process'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { promisify } from 'node:util'

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({ empty: true, env: { TIPPANI_OFFLINE: '1' } })

const SEED = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', '..', 'scripts', 'screenshots', 'seed.mjs')

const standIn = (base) => `
const real = globalThis.fetch
globalThis.fetch = async (url, opts) => {
  const to = String(url)
  if (to.startsWith(${JSON.stringify(base)})) return real(url, opts)
  if (to.startsWith('https://commons.wikimedia.org/w/api.php') && to.includes('Tagore')) {
    return Response.json({ query: { pages: { 1: { imageinfo: [{ url: 'https://upload.wikimedia.org/portrait.jpg' }] } } } })
  }
  return new Response('not here', { status: 404 })
}
`

it('the seed finishes, and the library it leaves has its anthologies', async () => {
  const hook = `data:text/javascript,${encodeURIComponent(standIn(app.baseUrl))}`
  const run = await promisify(execFile)(process.execPath, ['--import', hook, SEED, '--base-url', app.baseUrl], { timeout: 60000 })
    .then((r) => ({ code: 0, said: r.stdout }), (e) => ({ code: e.code, said: `${e.stdout}\n${e.stderr}` }))
  expect(run.code, run.said).toBe(0)

  await app.goto('/')
  await app.type('Username', 'screenshot-bot')
  await app.type('Password', 'screenshot-bot-pw')
  await app.pressKey('Enter')
  await app.see('Home')
  await app.goto('/anthologies')
  await app.see('Openings')
  expect(app.pageErrors()).toEqual([])
})
