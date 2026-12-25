// The typed half of Search's colour filter (#235, W-300): a slot with no name of
// the reader's own is offered under the app's name for it, is still found by its
// token, and makes a chip that follows the language. The Filters panel's half is
// a journey.

import { afterAll, afterEach, beforeAll, expect, it } from 'vitest'

import { chipText, facetOptions, makeChip, narrowFacetOptions } from '../../src/facets.js'
import { applyLocale, ensureBuiltin, resetLocaleForTests, t } from '../../src/i18n.js'

beforeAll(() => ensureBuiltin('bn'))
afterEach(() => applyLocale(''))
afterAll(() => resetLocaleForTests())

// What the server sends: a slot nobody named carries its token as its name.
const vocabulary = { colours: [{ key: 'yellow', name: 'yellow' }, { key: 'blue', name: 'blue' }, { key: 'pink', name: 'doubt' }] }
const offered = () => facetOptions('colour', vocabulary)

it('offers an unnamed slot by the app’s name for it and a named one by the reader’s', () => {
  expect(offered().map((o) => o.label)).toEqual([t('vocab.category.unset.label'), t('vocab.category.blue.label'), 'doubt'])
})

it('still finds a slot by its token', () => {
  expect(narrowFacetOptions(offered(), 'yellow').map((o) => o.value)).toEqual(['yellow'])
})

it('makes a chip that says the slot in whatever language is on now', () => {
  applyLocale('bn')
  const chip = makeChip('colour', offered()[0])
  expect(chipText(chip)).toBe('colour:সাধারণ')
  applyLocale('en')
  expect(chipText(chip)).toBe('colour:Default')
  expect(chipText(makeChip('colour', offered()[2]))).toBe('colour:doubt')
})
