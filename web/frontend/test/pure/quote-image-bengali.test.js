// The letter spacing a share image draws with (W-246): the small line under the
// credit is spaced for Latin capitals, and Bengali on it is not, since Bengali
// is written joined along its headstroke. A canvas has no DOM to read, so what
// is asked is the spacing in force when each word is painted.

import { describe, expect, it } from 'vitest'
import { buildModel, drawQuoteCard, readTheme } from '../../src/quoteImage.js'
import { bookShare } from '../../src/share.jsx'

const ALL = new Proxy({}, { get: () => true })

function spacingByWord(chapter) {
  const painted = []
  const ctx = new Proxy({}, {
    get(target, key) {
      if (key === 'measureText') return (s) => ({ width: String(s).length * 7 })
      if (key === 'fillText') return (s) => painted.push([String(s), target.letterSpacing || '0px'])
      if (key === 'createLinearGradient' || key === 'createRadialGradient') return () => ({ addColorStop() {} })
      if (key === 'getImageData') return () => ({ data: new Uint8ClampedArray(4) })
      if (key in target) return target[key]
      return () => undefined
    },
  })
  const canvas = { getContext: () => ctx, width: 0, height: 0, style: {} }
  const model = buildModel(bookShare({ quote: 'A line', author: 'A Writer', title: 'A Book', chapter }), ALL)
  drawQuoteCard(canvas, model, readTheme())
  return Object.fromEntries(painted)
}

describe('the share image and letter spacing', () => {
  it('draws Bengali as the face joins it', () => {
    expect(spacingByWord('বল্লালী').বল্লালী).toBe('0px')
  })

  it('keeps the spacing on a Latin line', () => {
    expect(spacingByWord('Orchard').ORCHARD).toBe('1px')
  })
})
