// A reader turns the type right up on a phone, and the sheets still hold what is in them: the rows of
// a "Which do you want?" list stay inside the sheet and wrap, and the header's title keeps its own
// room between the back key and the tick.
//
// WHY THIS EXISTS (#180). One long character name set every row of the chooser wider than the sheet,
// more than twice the phone, with the question above them running off too. And on a sheet with three
// keys in its header the keys spilled left over the title, so "Details" ran under the tick.
// AND (#189, W-217) the re-verify sheet's title read "Re-verify met..." at this size, which the two lines
// #167 gave a sheet's title put right.
//
// DECLARED EXCEPTION: `app.page` MEASURES where a header's title words are painted, because a title
// is not a control (`edgesOf` asks only about those) and `see` reads words that are under a key as
// readily as words that are clear of it. It finds them by what a reader reads, in the sheet on top.
//
// THE MUTATIONS, each built, run red and put back:
//   (1) the list's one column taken off (`grid-template-columns`): a name of one long word sets every
//       row past 390.
//   (2) the row's name put back on one scrolling line: it is drawn on 1 line.
//   (3) the right-hand slot let shrink below its keys: the tick starts before "Details" ends.
//   (4) the back key's slot let shrink below the key (#167's rule): the title starts before it ends.
//   (5) every sheet title back on one line (#189): "Re-verify metadata" ends in an ellipsis.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with sizeDisplay, sizeUi, sizeMono and sizeHand, `POST
// /movies` with `title`, and `POST /movies/{id}/cast` with `character` and `actor`, and the `id` a
// movie answers with.

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const LONG_NAME = 'Professor Augustina Featheringstonehaugh of the Northern Marshes'
// One word, so there is nowhere to break it but inside it.
const ONE_WORD = 'Featheringstonehaughvandermeerschoenbrunnington'
const LONG_TITLE = 'The Long and Unreasonably Detailed Chronicle of a Household That Never Finished'

let made = null
const arranged = () => {
  made ??= (async () => {
    await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
    for (const title of ['Harbour Lights', LONG_TITLE]) {
      const film = await app.setup('POST', '/movies', { title })
      for (const character of [LONG_NAME, 'The Keeper', ...(title === 'Harbour Lights' ? [ONE_WORD] : [])]) {
        await app.setup('POST', `/movies/${film.id}/cast`, { character, actor: 'Marta Quell' })
      }
    }
  })()
  return made
}

// Where the first painted words of the sheet on top begin and end across the phone.
const painted = (words) => app.page.evaluate((want) => {
  const top = [...document.querySelectorAll('[role="dialog"]')].filter((e) => e.getClientRects().length).at(-1)
  const walk = document.createTreeWalker(top, NodeFilter.SHOW_TEXT)
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (!n.data.includes(want) || n.parentElement.closest('button')) continue
    const range = document.createRange()
    range.selectNodeContents(n)
    const boxes = [...range.getClientRects()].filter((r) => r.width > 0 && r.height > 0)
    if (boxes.length) return { left: Math.min(...boxes.map((r) => r.left)), right: Math.max(...boxes.map((r) => r.right)) }
  }
  return null
}, words)

// Whether some of a header's title is painted outside its own box: an ellipsis leaves the words in the
// page, where `see` still finds them, and out of sight.
const cut = (words) => app.page.evaluate((want) => {
  const top = [...document.querySelectorAll('[role="dialog"]')].filter((e) => e.getClientRects().length).at(-1)
  const walk = document.createTreeWalker(top, NodeFilter.SHOW_TEXT)
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (n.data !== want || n.parentElement.closest('button')) continue
    const box = n.parentElement.getBoundingClientRect()
    const range = document.createRange()
    range.selectNodeContents(n)
    return [...range.getClientRects()].some((r) => r.right > box.right + 1 || r.bottom > box.bottom + 2)
  }
  return null
}, words)

const nothingThrew = () => expect(app.pageErrors(), 'the page threw on the way').toEqual([])

const openChooser = async (title) => {
  await app.goto('/metadata/people')
  await app.press('Marta Quell')
  await app.press(`${title} ${LONG_NAME}`)
  await app.see('They have more than one role in this')
}

it('every row of the chooser fits the phone and its name wraps', async () => {
  await arranged()
  await openChooser('Harbour Lights')
  for (const row of ['Harbour Lights the work', 'The Keeper the character', `${LONG_NAME} the character`, `${ONE_WORD} the character`]) {
    expect((await app.edgesOf(row)).right, `the row "${row}" runs off the phone`).toBeLessThanOrEqual(PHONE.width)
  }
  expect(await app.linesOf(LONG_NAME), 'the name did not wrap').toBeGreaterThan(1)
  nothingThrew()
})

it('the back key stays clear of a long title', async () => {
  await arranged()
  await openChooser(LONG_TITLE)
  const back = await app.edgesOf('Back to Marta Quell')
  const title = await painted('The Long and Unreasonably')
  expect(title, 'the chooser has no title').not.toBeNull()
  expect(title.left, 'the back key runs under the title').toBeGreaterThanOrEqual(back.right)
  nothingThrew()
})

it('the tick stays clear of the title of a sheet with three keys', async () => {
  await arranged()
  await app.goto('/metadata/people')
  // The work's pill on the person's row: its Details sheet has a way to the work beside the tick.
  await app.press('Harbour Lights')
  await app.said('Go to Harbour Lights')
  const title = await painted('Details')
  expect(title, 'the sheet has no title').not.toBeNull()
  expect((await app.edgesOf('Save')).left, 'the tick runs over "Details"').toBeGreaterThanOrEqual(title.right)
  nothingThrew()
})

it('the title of the re-verify sheet is read whole', async () => {
  await arranged()
  await app.goto('/metadata/people')
  await app.press('Re-verify saved')
  await app.see('Re-verify metadata')
  expect(await cut('Re-verify metadata'), '"Re-verify metadata" is cut short').toBe(false)
  nothingThrew()
})
