// Two more words the Bengali style sheet settles (#233, W-299): a reader's own
// note is নোট, never টীকা or টিপ্পনি, and the app's name is টিপ্পনী with the long
// vowel (§2.1). পাদটীকা, a footnote, is its own word and stays.
//
// A SOURCE SCANNER, like bengali-keeps-the-sheets-words.test.js: values only.

import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, it } from 'vitest'

import { SRC } from '../src-files.js'

const values = readFileSync(join(SRC, '..', '..', '..', 'internal', 'i18n', 'bn.txt'), 'utf8')
  .split('\n')
  .filter((l) => !l.startsWith('#') && l.includes(' = '))

it('spells the name টিপ্পনী and calls a note নোট', () => {
  expect(values.length).toBeGreaterThan(1000)
  expect(values.filter((l) => /টিপ্পনি|(?<!পাদ)টীকা/u.test(l))).toEqual([])
})
