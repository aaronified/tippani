// ONE TEMPLATE PER KIND OF FIELD OR CONTROL.
//
// THE OWNER'S RULING: "Use a single template for all. So that changing them is
// easy." A text box, a tick box, a radio, a chip, an error line and an empty line
// each have one component in `ui.jsx` (CLAUDE.md, "ONE TEMPLATE PER KIND OF
// FIELD OR CONTROL"); `proseField.jsx` holds the prose box and `dateField.jsx` the
// date. What a screen needs that the component lacks is a prop on the component.
// Dates have their own scanner beside this one.
//
// WHAT IT READS is every JSX element in src/ outside those three files: a raw
// <input> or <textarea>, a class that belongs to one of the components, a call of
// `filterChipClass`, and a <p> painted in the error colour by hand.
//
// THE MUTATIONS, built, run red and put back: a raw <input> in Settings.jsx; a
// `tp-filter-chip` button in boards.jsx; a <p> in the error colour in
// absCard.jsx. Each is named at its line.
//
// WHAT IT CANNOT SEE: a class string put together from parts, and a control drawn
// from a `div` with a click handler.

import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { parse } from '@babel/parser'
import _traverse from '@babel/traverse'
import { describe, expect, it } from 'vitest'

import { sourcesUnder } from '../src-files.js'

const traverse = _traverse.default || _traverse
const SRC = process.env.TIPPANI_SRC
const TEMPLATES = new Set(['ui.jsx', 'proseField.jsx', 'dateField.jsx'])

const OWNED = /(?<![\w-])(tp-input|tp-field|tp-search|tp-check|tp-radio|tp-filter-chip|tp-error|tp-empty)(?![\w-])/

// Each exception is a file, the kind of finding, how many, and why the component
// does not fit. One more than the number is a failure.
const EXCEPTIONS = [
  ['App.jsx', 'raw', 1, 'the top bar\'s search is the bar itself: no label, no field border, its own keys'],
  ['identity.jsx', 'class', 1, 'an alias is a chip-shaped name holding two buttons, not a chip that is on or off'],
  ['CoverPicker.jsx', 'red', 1, 'the warning that saving clears the cover: nothing has failed'],
  ['ReverifyReview.jsx', 'red', 1, 'a result row, red or plain in one list'],
  ['identity.jsx', 'red', 1, 'a note that is red or faint by what was typed'],
]

function findings(file, code) {
  const out = []
  const ast = parse(code, { sourceType: 'module', plugins: ['jsx'] })
  const add = (kind, node, what) => out.push({ file, kind, at: `${file}:${node.loc.start.line} ${what}` })
  traverse(ast, {
    JSXOpeningElement(path) {
      const tag = path.node.name.name
      if (tag === 'input' || tag === 'textarea') add('raw', path.node, `<${tag}>`)
      for (const a of path.node.attributes) {
        if (a.type !== 'JSXAttribute' || !a.value) continue
        const text = code.slice(a.value.start, a.value.end)
        if (a.name.name === 'className' && OWNED.test(text)) add('class', a, `class ${text.match(OWNED)[1]}`)
        if (tag === 'p' && a.name.name === 'style' && text.includes('var(--error)')) add('red', a, '<p> in the error colour')
      }
    },
    CallExpression(path) {
      if (path.node.callee.name === 'filterChipClass') add('class', path.node, 'filterChipClass()')
    },
  })
  return out
}

describe('one template per control', () => {
  const files = sourcesUnder((n) => n.endsWith('.jsx'), 40).filter((f) => !TEMPLATES.has(f))
  const found = files.flatMap((f) => findings(f, readFileSync(join(SRC, f), 'utf8')))

  it('draws every one of them through its component', () => {
    const over = []
    for (const file of files) {
      for (const kind of ['raw', 'class', 'red']) {
        const here = found.filter((x) => x.file === file && x.kind === kind)
        const allowed = EXCEPTIONS.find((e) => e[0] === file && e[1] === kind)?.[2] ?? 0
        if (here.length > allowed) over.push(...here.map((x) => x.at))
      }
    }
    expect(over, 'use the component in ui.jsx (Field, CheckBox, Radio, FilterChip, ChipRadios, ErrorText, ' +
      'EmptyState) and pass the difference as a prop').toEqual([])
  })

  it('and keeps no exception that nothing uses', () => {
    const stale = EXCEPTIONS.filter(([file, kind, n]) => found.filter((x) => x.file === file && x.kind === kind).length !== n)
    expect(stale).toEqual([])
  })

  // A SEARCH INPUT'S CLEAR MARK IS THE BROWSER'S OWN DRAWING, in its own blue, and the app's ✕ takes its place
  // (`SearchField`). No screen can be asked whether the browser's is gone, so the stylesheet is read.
  it('and hides the browser\u2019s own clear mark on the search box', () => {
    const css = readFileSync(join(SRC, 'index.css'), 'utf8')
    expect(css).toMatch(/\.tp-search > \.tp-input::-webkit-search-cancel-button\s*\{[^}]*appearance:\s*none/)
  })

  // The sweep itself: a scanner that matches nothing passes forever.
  it('and it would catch the shapes this app has had', () => {
    const had = [
      '<input className="tp-input" />',
      '<textarea />',
      '<div className="tp-field" />',
      '<button className={"tp-filter-chip" + on} />',
      '<button className={filterChipClass(on)} />',
      '<p className="tp-error" />',
      "<p style={{ color: 'var(--error)' }} />",
    ]
    for (const jsx of had) expect(findings('x.jsx', `const a = ${jsx}`).length, jsx).toBeGreaterThan(0)
  })
})
