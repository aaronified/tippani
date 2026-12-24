// An owner types supplier keys in on a phone: the tick and cross stay up beside
// the field's name, and a hint longer than its box ends in an ellipsis.
//
// DECLARED EXCEPTION: `app.page` MEASURES two things no word of the vocabulary
// can. WHERE the tick is against the field's name (`see` passes whether it sits
// beside the name or on a line of its own), and HOW a hint too long for its box is
// drawn: a placeholder is painted by the browser and is in no text on the screen,
// so its computed `text-overflow` is read. Both find the field by what a reader
// reads, its name and its tick's name.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with sizeDisplay, sizeUi, sizeMono and
// sizeHand, the four type dials.
//
// THE MUTATIONS, each run and put back:
//   - the words and the pair put back as loose items of a wrapping head: red at
//     both sizes, the Google Books tick is below its name;
//   - `flex-wrap: nowrap` alone taken off the key field's head: red at 175% (at
//     100% the grouped words take the second line themselves);
//   - `text-overflow: ellipsis` taken off the inputs: red, the TMDB hint is cut.

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

// The suppliers that take a key, and the name of each one's first field.
const FIELDS = [
  ['Google Books', 'Google Books key'],
  ['Amazon', 'Amazon cookie'],
  ['TMDB', 'TMDB key'],
  ['TheTVDB', 'TheTVDB key'],
  ['IGDB', 'IGDB client id'],
]

// The tick is beside the name when it starts above the name's foot.
async function tickBeside(field) {
  const tick = await app.page.waitForSelector(`aria/Save ${field}[role="button"]`)
  return tick.evaluate((node, name) => {
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
    for (let n = walk.nextNode(); n; n = walk.nextNode()) {
      if (n.data.trim() !== name) continue
      const range = document.createRange()
      range.selectNodeContents(n)
      const words = range.getBoundingClientRect()
      if (words.width > 0) return node.getBoundingClientRect().top < words.bottom
    }
    return null
  }, field)
}

// What a reader sees of the hint in the box: whether it is too long, and how the
// browser ends it.
async function hint(field) {
  const box = await app.page.waitForSelector(`aria/${field}[role="textbox"]`)
  return box.evaluate((node) => {
    const style = getComputedStyle(node)
    const pen = document.createElement('canvas').getContext('2d')
    pen.font = `${style.fontStyle} ${style.fontWeight} ${style.fontSize} ${style.fontFamily}`
    const room = node.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight)
    return { tooLong: pen.measureText(node.placeholder).width > room, ends: style.textOverflow }
  })
}

for (const size of [100, 175]) {
  it(`at ${size}% text every key field keeps its tick beside its name`, async () => {
    await app.setup('PUT', '/auth/me/preferences', { sizeDisplay: size, sizeUi: size, sizeMono: size, sizeHand: size })
    await app.goto('/metadata/sources')
    for (const [supplier, field] of FIELDS) {
      await app.press(`Set up ${supplier}`)
      expect(await tickBeside(field), `the tick for ${field}`).toBe(true)
    }
    expect(await hint('TMDB key')).toEqual({ tooLong: true, ends: 'ellipsis' })
    expect(await app.sideways(), 'the page slides').toBe(0)
    expect(app.pageErrors(), 'the page threw on the way').toEqual([])
  })
}
