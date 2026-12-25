// On a phone with the text at its largest, the hint in each empty supplier-key box says what the box is
// for before anything is cut off, in English and in Bengali.
//
// TMDB's hint is longer than its box and ends in an ellipsis (supplier-keys-on-a-phone.journey.mjs
// holds that), so for it the words before the dash are what must be read whole.
//
// WHY THIS EXISTS (#215, W-265). "Twitch client id — need…" stopped before the part that said what the
// box was for.
//
// DECLARED EXCEPTION: `app.page` MEASURES a hint against the box it is drawn in. A hint is not words on
// the screen: its box reports it whole however little of it is painted.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with `locale`, sizeDisplay, sizeUi, sizeMono and sizeHand.
//
// THE MUTATIONS, each built, run red and put back: the old, longer hints (both cases), and TMDB's old
// hint alone, which led with the key's kind and left what it does past the edge (both cases).

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

// How far the words that must be read are past the room in their box, in pixels: 0 or less is read
// whole. That is the whole hint, or for TMDB the words before the dash.
const hints = () => app.page.evaluate(() => [...document.querySelectorAll('input[placeholder]')]
  .filter((el) => el.getClientRects().length && !el.value && el.getAttribute('aria-label'))
  .map((el) => {
    const style = getComputedStyle(el)
    const pen = document.createElement('canvas').getContext('2d')
    pen.font = `${style.fontStyle} ${style.fontWeight} ${style.fontSize} ${style.fontFamily}`
    const room = el.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight)
    const box = el.getAttribute('aria-label')
    const must = box.startsWith('TMDB') ? el.placeholder.split(' — ')[0] : el.placeholder
    return { box, hint: el.placeholder, over: pen.measureText(must).width - room }
  }))

const SUPPLIERS = ['Google Books', 'TMDB', 'TheTVDB', 'IGDB', 'Amazon']
const TMDB_FIRST = { en: 'Replaces built-in', bn: 'ভেতরের চাবির বদলে' }

for (const [language, locale, door] of [
  ['English', 'en', (name) => `Set up ${name}`],
  ['Bengali', 'bn', (name) => `${name} সেটআপ করুন`],
]) {
  it(`every key hint says what its box is for in ${language}`, async () => {
    await app.setup('PUT', '/auth/me/preferences', { locale, sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
    await app.goto('/metadata/sources')
    let seen = 0
    for (const name of SUPPLIERS) {
      await app.press(door(name))
      await app.see(`${name} `)
      const found = await hints()
      seen += found.length
      const tmdb = found.filter((h) => h.box.startsWith('TMDB'))
      if (name === 'TMDB') expect(tmdb.map((h) => h.hint.split(' — ')[0]), 'TMDB’s hint does not lead with what the key does').toEqual([TMDB_FIRST[locale]])
      expect(found.filter((h) => h.over > 0.5), `a hint under ${name} is cut`).toEqual([])
    }
    expect(seen, 'no key box was measured').toBeGreaterThanOrEqual(SUPPLIERS.length)
    expect(app.pageErrors(), 'the page threw on the way').toEqual([])
  })
}
