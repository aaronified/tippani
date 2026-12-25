// A Bengali label is one step up the mono scale, because Bengali has no capitals
// and takes no letter spacing (W-291). A kicker is the same kind of label and was
// left at 12px, smaller than the field labels under it (#237, W-307).
//
// This reads the stylesheet: no screen draws a kicker today, so there is nothing
// a journey could look at. The order matters, since both selectors are one class
// strong and the later one wins.

import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

import { cssRules } from '../css-rules.js'

const css = readFileSync(new URL('../../src/index.css', import.meta.url), 'utf8')

it('sizes a Bengali kicker as it sizes a Bengali field label', () => {
  const rules = cssRules(css)
  const at = (sel) => rules.findIndex((r) => r.sel === sel)
  const size = (sel) => rules[at(sel)]?.body.match(/font-size:\s*([^;]+);/)?.[1].trim()
  expect(size('.kicker:where(:lang(bn))')).toBe(size('.mono-label:where(:lang(bn))'))
  expect(at('.kicker:where(:lang(bn))'), 'it must come after the rule it overrides').toBeGreaterThan(at('.kicker'))
})
