// Somebody setting up a Tippani of their own, reading Bengali, picks a file that
// is not a backup and is told so in Bengali, in type the same size as the
// sign-in page's.
//
// WHY THIS EXISTS. The first-run screen printed the server's English under the
// Restore button (W-244), and drew its text at the inherited size, larger than
// the same kind of text one screen later (W-242).
//
// THE MUTATIONS, each made red and put back:
//   - the screen printing the server's words: "not a valid tar.gz" is back.
//   - the sizes no longer set when there is no reader: the two small prints are
//     different sizes.
//
// Its world is `empty: true`, for the reason onboarding.journey.mjs gives.

import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

import { afterAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp({ empty: true })

let dir
afterAll(async () => { if (dir) await rm(dir, { recursive: true, force: true }) })

it('a file that is not a backup is refused in the language on the screen', async () => {
  dir = await mkdtemp(join(tmpdir(), 'tippani-not-a-backup-'))
  const file = join(dir, 'holiday.tpbk')
  await writeFile(file, 'these are not the bytes of a backup')

  await app.goto('/')
  await app.see('This first account becomes the admin.')
  const firstRun = await app.textSize('This page closes once the first account exists.')

  await app.upload('Choose backup file…', file)
  await app.press('Restore')
  await app.see('That file could not be read as a Tippani backup.')
  await app.gone('tar.gz')

  // The refusal already on the screen follows the language, as the rest does.
  await app.choose('Choose a language', 'বাংলা · 100%')
  await app.see('ফাইলটা Tippani-র ব্যাকআপ হিসেবে পড়া গেল না।')
  await app.gone('That file could not be read')

  await app.choose('ভাষা বাছুন', 'English · 100%')
  await app.type('Username', 'protham')
  await app.type('Password', 'a-first-run-pass')
  await app.press('Create admin account')
  await app.see('Home')
  await app.goto('/profile')
  await app.press('Log out')
  await app.see('Locked out?')
  expect(await app.textSize('Locked out? An admin can reset your password.'), 'first run is drawn at another size').toBe(firstRun)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
