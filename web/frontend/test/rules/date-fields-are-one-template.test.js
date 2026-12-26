// ONE TEMPLATE FOR EVERY DATE FIELD.
//
// THE OWNER'S RULING: "All date fields must be the same. Use a single template for
// all. So that changing them is easy." The template is `DateField`, and
// `dateField.jsx` is the only file that may make a box a date or a year is typed
// into, or draw a calendar (CLAUDE.md, "ONE TEMPLATE PER KIND OF FIELD").
//
// WHAT IT READS is every JSX element in src/ that takes typing, and whether
// anything on it says it is a date: a browser date type, or a label, placeholder,
// value or handler named for a year, a date, a birth or a death. A difference a
// screen needs is a prop on the template, so the answer to a failure here is a
// `<DateField>` with that prop.
//
// WHAT IT CANNOT SEE, said rather than claimed away: a box built from a table of
// field specs whose words arrive as variables. Those go through InlineField and
// FieldPicker, which the journeys drive (one-date-field.journey.mjs).

import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { parse } from '@babel/parser'
import _traverse from '@babel/traverse'
import { describe, expect, it } from 'vitest'

import { sourcesUnder } from '../src-files.js'

const traverse = _traverse.default || _traverse
const SRC = process.env.TIPPANI_SRC
const TEMPLATE = 'dateField.jsx'

const BOXES = new Set(['input', 'textarea', 'Field', 'NameInput', 'SuggestCombo', 'Combo', 'PickerField', 'TokenInput'])
const BROWSER_TYPES = new Set(['date', 'month', 'week', 'datetime-local'])
// A word for a date, as it is spelt in a locale key or an identifier.
const DATE_WORDS = /(\byear|year\b|Year|\byr\b|setYr|born|died|\bdate\b|Date\b|_date\b|\.date\.|\bwhen\b|\.when\.|started_at|finished_at)/

const nameOf = (n) => (n.type === 'JSXIdentifier' ? n.name : n.type === 'JSXMemberExpression' ? n.property.name : '')

function offences(file, code) {
  const out = []
  const ast = parse(code, { sourceType: 'module', plugins: ['jsx'] })
  traverse(ast, {
    JSXOpeningElement(path) {
      const tag = nameOf(path.node.name)
      const attrs = path.node.attributes.filter((a) => a.type === 'JSXAttribute')
      const src = (a) => (a.value ? code.slice(a.value.start, a.value.end) : '')
      const type = attrs.find((a) => a.name.name === 'type')
      const literal = type?.value?.type === 'StringLiteral' ? type.value.value : ''
      const where = `${file}:${path.node.loc.start.line} <${tag}>`
      if (BROWSER_TYPES.has(literal)) {
        out.push(`${where} type="${literal}"`)
        return
      }
      const cls = attrs.find((a) => a.name.name === 'className')
      if (cls && /\bdate-(picker|grid|pop)\b/.test(src(cls))) {
        out.push(`${where} draws a calendar`)
        return
      }
      if (!BOXES.has(tag) || ['checkbox', 'radio', 'file', 'hidden'].includes(literal)) return
      const said = attrs
        .filter((a) => ['label', 'placeholder', 'aria-label', 'ariaLabel', 'value', 'onChange', 'name', 'id'].includes(a.name.name))
        .map(src)
        .join(' ')
      if (DATE_WORDS.test(said)) out.push(`${where} ${said.slice(0, 80)}`)
    },
  })
  return out
}

describe('one date field', () => {
  const files = sourcesUnder((n) => n.endsWith('.jsx'), 40).filter((f) => f !== TEMPLATE)

  it('is the only place a date or a year box is made', () => {
    const found = files.flatMap((f) => offences(f, readFileSync(join(SRC, f), 'utf8')))
    expect(found, 'use <DateField> (dateField.jsx) and pass the difference as a prop').toEqual([])
  })

  // The sweep itself, on the shapes this app has had: a scanner that matches
  // nothing passes forever.
  it('and it would catch the ones this app has had', () => {
    const had = [
      '<Field label={t(\'anthologies.fill.from.label\')} type="date" value={from} />',
      '<input placeholder={t(\'capture.lookup.year.placeholder\')} value={year} />',
      '<input value={yr} onChange={(e) => setYr(e.target.value)} />',
      '<Field label={t(\'identity.field.born\')} value={v} />',
      '<input className="tp-input" value={occasionDate} />',
      '<div className="date-picker" />',
    ]
    const missed = had.filter((jsx) => offences('x.jsx', `const a = ${jsx}`).length === 0)
    expect(missed).toEqual([])
  })
})
