// A picture the reader gives a person, or a character, is on the roles it is drawn beside: the
// person's on a role that has no picture of its own, and the character's on the row that leads to
// the character as a whole.
//
// WHY THIS EXISTS (#180). Both rows built the picture's address twice, so it could not load and a
// silhouette stood where the person's own face should have been, on the screen whose header showed
// that face.
//
// DECLARED EXCEPTION: `app.page` COUNTS the pictures actually drawn on the sheet on top, because a
// portrait has no words: a picture that failed is replaced by a silhouette, which `see` and every
// name read exactly as they read the picture. It asks only how many images decoded.
//
// THE MUTATIONS, each built, run red and put back:
//   (1) the person's sheet handing its tiles an address already built: one picture, not two.
//   (2) the character's row on a work doing the same: one picture, not two.
//
// Its setup knows `POST /movies` with `title`, `POST /movies/{id}/cast` with `character` and `actor`,
// `GET /movies/{id}/cast` with each row's `character_id`, `POST /characters/{id}/works` with `kind`,
// `work_id` and `actor`, and the `id` a movie answers with.

import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()
const PICTURE = join(dirname(fileURLToPath(import.meta.url)), 'fixture', 'assets', 'work-3.png')

let made = null
const arranged = () => {
  made ??= (async () => {
    const song = await app.setup('POST', '/movies', { title: 'Anchor Song' })
    const tide = await app.setup('POST', '/movies', { title: 'Second Tide' })
    await app.setup('POST', `/movies/${song.id}/cast`, { character: 'Doctor Nobody', actor: 'Marta Quell' })
    const cast = await app.setup('GET', `/movies/${song.id}/cast`)
    const doctor = (cast.cast || cast).find((r) => r.character === 'Doctor Nobody')
    await app.setup('POST', `/characters/${doctor.character_id}/works`, { kind: 'movie', work_id: tide.id, actor: 'Marta Quell' })
  })()
  return made
}

// How many pictures are drawn on the sheet on top. One that is still below the fold is scrolled to
// first, since it has not been asked for until then.
const pictures = () => app.page.evaluate(async () => {
  const top = [...document.querySelectorAll('[role="dialog"]')].filter((e) => e.getClientRects().length).at(-1)
  if (!top) return 0
  for (const i of top.querySelectorAll('img')) {
    i.scrollIntoView({ block: 'center', inline: 'center' })
    await i.decode().catch(() => {})
  }
  return [...top.querySelectorAll('img')].filter((i) => i.complete && i.naturalWidth > 0).length
})

const giveAPicture = async () => {
  await app.upload('Upload', PICTURE)
  await app.see('Adjust portrait')
  await app.press('Show it all')
  await app.press('Save')
  await app.gone('Adjust portrait')
}

const nothingThrew = () => expect(app.pageErrors(), 'the page threw on the way').toEqual([])

it("a person's portrait is on the role that has no picture of its own", async () => {
  await arranged()
  await app.goto('/metadata/people')
  await app.press('Marta Quell')
  await giveAPicture()
  await app.see('Doctor Nobody')
  // The portrait at the head of the sheet, and the disc on each of the two roles' covers.
  await expect.poll(pictures, { timeout: 8000 }).toBe(3)
  nothingThrew()
})

it("a character's picture is on the row that leads to the whole character", async () => {
  await arranged()
  await app.goto('/metadata/characters')
  await app.press('Doctor Nobody')
  await giveAPicture()
  await app.press('Anchor Song Doctor Nobody')
  await app.press('Doctor Nobody this character, as this work has them')
  await app.see('Open the character’s page')
  // The picture at the head of the sheet and in its picture block, and the one beside the way to the
  // character everywhere.
  await expect.poll(pictures, { timeout: 8000 }).toBe(3)
  nothingThrew()
})
