// What a language is called, and what finds it, when the interface is Bengali.
import { afterAll, beforeAll, describe, expect, it } from 'vitest'
import { narrowFacetOptions } from '../../src/facets.js'
import { applyLocale, ensureBuiltin, resetLocaleForTests } from '../../src/i18n.js'
import { languageLabel, languageOptions } from '../../src/languages.jsx'

beforeAll(async () => {
  await ensureBuiltin('bn')
  applyLocale('bn')
})
afterAll(() => resetLocaleForTests())

describe('a language in a Bengali interface', () => {
  it('is named in Bengali, however it was stored', () => {
    expect(languageLabel('Bengali')).toBe('বাংলা')
    expect(languageLabel('hi')).toBe('হিন্দি')
  })

  it('keeps the stored name where this app does not know the language', () => {
    expect(languageLabel('Sylheti Nagri notes')).toBe('Sylheti Nagri notes')
  })

  // The filter shows বাংলা, and a reader with an English keyboard types
  // "Bengali", whatever code or spelling their quotes carry.
  it('is still found in the search filter by its English name', () => {
    const found = narrowFacetOptions(languageOptions(['bn', 'Hindi']), 'beng')
    expect(found.map((o) => o.label)).toEqual(['বাংলা'])
  })
})
