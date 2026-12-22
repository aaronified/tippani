import { describe, expect, it } from 'vitest'
import { guessFace } from '../../src/fontsCard.jsx'

// The function IS the observable unit: it is what the upload form opens pre-answered with.
describe('a file name answers the family, style and weight questions', () => {
  it.each([
    ['Literata-BoldItalic.ttf', { family: 'Literata', style: 'italic', weight: 700 }],
    ['Open_Sans-ExtraBold.otf', { family: 'Open Sans', style: 'normal', weight: 800 }],
    ['Libron.woff2', { family: 'Libron', style: 'normal', weight: 400 }],
    ['Atkinson Hyperlegible Light Italic.ttf', { family: 'Atkinson Hyperlegible', style: 'italic', weight: 300 }],
    ['.ttf', { family: 'Uploaded font', style: 'normal', weight: 400 }],
  ])('%s', (name, want) => {
    expect(guessFace(name)).toEqual(want)
  })
})
