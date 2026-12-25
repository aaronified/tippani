// The line of facts under a quote on the share picture is drawn spaced for Latin
// capitals, and unspaced for Devanagari, whose letters hang from one headline
// (W-295).
//
// DECLARED EXCEPTION: it knows buildModel and drawQuoteCard, and records what the
// canvas was told: nothing on a screen can be read out of a painted picture.

import { expect, it, vi } from 'vitest'

import { buildModel, drawQuoteCard } from '../../src/quoteImage.js'
import { paletteTheme } from '../../src/theme.js'

function spacingOf(chapter) {
  const drawn = []
  const ctx = {
    globalAlpha: 1, font: '', fillStyle: '', strokeStyle: '', lineWidth: 1, textBaseline: '',
    letterSpacing: '0px', shadowColor: '', shadowBlur: 0, shadowOffsetX: 0, shadowOffsetY: 0,
    globalCompositeOperation: 'source-over',
    measureText: (s) => ({ width: String(s).length * 7 }),
    createLinearGradient: () => ({ addColorStop() {} }),
    save() {}, restore() {}, scale() {}, clip() {}, stroke() {}, beginPath() {}, closePath() {},
    moveTo() {}, lineTo() {}, arc() {}, arcTo() {}, drawImage() {}, fillRect() {}, fill() {},
    fillText: (s) => drawn.push({ text: String(s), spacing: ctx.letterSpacing }),
  }
  const spy = vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(ctx)
  const share = { quote: 'A line', meta: [{ id: 'chapter', value: chapter }] }
  drawQuoteCard(document.createElement('canvas'), buildModel(share, { quote: true, chapter: true }), paletteTheme(false, '#B4482D'))
  spy.mockRestore()
  return drawn.find((d) => d.text.includes(chapter.split(' ')[0].toUpperCase())).spacing
}

it('spaces a Latin line of facts and not a Devanagari one', () => {
  expect(spacingOf('ORCHARD ROAD')).toBe('1px')
  expect(spacingOf('पहला अध्याय')).toBe('0px')
})
