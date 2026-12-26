// THE ONE DATE FIELD. Every place on the web that takes a date or a year draws
// this component, and a difference between two of them is a PROP, never a second
// component. The owner: "All date fields must be the same. Use a single template
// for all. So that changing them is easy." (ADR-0992; the rule is in CLAUDE.md and
// test/rules/date-fields-are-one-template.test.js.)
//
// WHAT IT IS. A box that takes digits and date dividers and nothing else, a
// picker of wheels that can stop at a year, a month or a day and goes before the
// common era, and the two switches, CE/BCE and Circa. Where the data cannot hold
// an era or an estimate, the switch is not drawn.
//
// WHAT IT HOLDS is a PHRASE, one string, because that is what every caller already
// kept: "", "1890", "04/03/1890", "c. 399 BCE". The box shows the digits of it and
// the switches show the rest, so the two cannot disagree. `readDate` turns the
// phrase into the stored form, `YYYY[-MM[-DD]]` with a leading "-" for BCE, or
// says why it cannot. Where an estimate has a column of its own (`onCirca`), the
// flag is passed beside the phrase instead of in it.
//
// A PHRASE IT CANNOT READ, which is only ever something already stored, such as
// "Third Age 2968", is printed under the empty box and left exactly as it is until
// the reader types a date of their own or clears it.
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'

import { t } from './i18n.js'
import {
  IconCalendar,
  InfoDot,
  GhostButton,
  MONTH_KEYS,
  MonoLabel,
  SCRIM,
  StickerButton,
  Tooltip,
  backdropClose,
  dateShape,
  dayFirst,
  daysInMonth,
  filterChipClass,
  formatYear,
  parsePartialDate,
  partialDateValue,
  returnFocus,
  useBackToClose,
  useBodyScrollLock,
  useEdgeScroll,
  useEscape,
  yearInputValue,
} from './ui.jsx'

// ---- what a field may hold ---------------------------------------------------
//
// THE DIFFERENCES BETWEEN ONE DATE AND ANOTHER, as props. `precision` is the
// finest a date may be kept to, `minPrecision` the coarsest it may stop at, `bce`
// whether an era can be said, `circaInValue` whether an estimate is kept in the
// phrase itself (a column of its own is `onCirca` instead), and the years are
// signed, so -399 is 399 BCE.

// A date in history: when a line was said, when a person lived. The server takes
// any year to 3000 in either era.
export const HISTORY_DATE = { bce: true, minYear: -3000, maxYear: 3000 }
// Born and died keep an estimate as a "c. " in front of the value: there is no
// column for it.
export const LIFE_DATE = { ...HISTORY_DATE, circaInValue: true }
// A date in the reader's own life: a finished book. A year before 1000 is a slip.
export const LOG_DATE = { minYear: 1000, maxYear: 3000 }
// A work's year, with the month and day where they are known (ADR-0993). The
// year bounds are the server's own, validYear.
export const WORK_YEAR = { bce: true, circaInValue: true, minYear: -4000, maxYear: 3000 }
// A year typed to narrow a supplier search.
export const SEARCH_YEAR = { precision: 'year', minYear: 1, maxYear: 3000 }
// A day a quote was saved, the two ends of a range: nothing coarser means anything.
export const SAVED_DAY = { precision: 'day', minPrecision: 'day', minYear: 1, maxYear: 9999 }

const CIRCA = /^\s*(?:circa\s|ca\.?\s|c\.\s*|~\s*)/i
const ERA = /\s*(b\.?\s*c\.?(?:\s*e\.?)?|a\.?\s*d\.?|c\.?\s*e\.?)\.?\s*$/i
const BOX = /^[0-9/.-]*$/

// splitDate takes a phrase apart into the digits the box shows and the two
// switches, or says it holds something the box could not have produced.
function splitDate(phrase) {
  let s = String(phrase ?? '').trim()
  let circa = false
  let bce = false
  const c = s.match(CIRCA)
  if (c) {
    circa = true
    s = s.slice(c[0].length).trim()
  }
  const era = s.match(ERA)
  if (era) {
    bce = era[1].replace(/[^a-z]/gi, '').toLowerCase().startsWith('b')
    s = s.slice(0, era.index).trim()
  }
  if (s.startsWith('-')) {
    bce = true
    s = s.slice(1)
  }
  if (!BOX.test(s)) return { kept: String(phrase), text: '', circa: false, bce: false }
  return { text: s, circa, bce }
}

const composeDate = (text, bce, circa) => (text ? (circa ? 'c. ' : '') + text + (bce ? ' BCE' : '') : '')

// readDate — the phrase as the value to store, or the sentence saying why it is
// not a date. `error` is null when there is nothing wrong, and then `value` is
// what to send: "" for no date. `kept` marks a phrase that was only ever stored
// and is handed back untouched.
export function readDate(phrase, rules = {}) {
  const { precision = 'day', minPrecision = 'year', bce: era = false, minYear = 1000, maxYear = 3000 } = rules
  const parts = splitDate(phrase)
  if (parts.kept !== undefined) return { value: parts.kept, kept: true, year: 0, circa: false, error: null }
  const none = { value: '', year: 0, circa: parts.circa, error: null }
  if (!parts.text) return none
  const bad = (key, vars) => ({ ...none, error: t(key, vars) })
  if (parts.bce && !era) return bad('error.validate.date.no-era')
  const m = dateShape(parts.text)
  if (!m) {
    const dashed = parts.text.match(/^(\d{1,2})-(\d{1,2})-(\d{3,4})$/)
    if (dashed) {
      return bad('error.validate.date.year-first', {
        example: `${dashed[3]}-${dashed[2].padStart(2, '0')}-${dashed[1].padStart(2, '0')}`,
      })
    }
    return bad(precision === 'year' ? 'error.validate.date.year-only' : 'error.validate.date.shape')
  }
  if (precision === 'year' && m.month != null) return bad('error.validate.date.year-only')
  if (precision === 'month' && m.day != null) return bad('error.validate.date.no-day')
  if (minPrecision === 'day' && m.day == null) return bad('error.validate.date.full')
  const year = (parts.bce ? -1 : 1) * Number(m.year)
  if (year === 0) return bad('error.validate.date.year-zero')
  if (year < minYear || year > maxYear) {
    return bad('error.validate.date.range', { a: formatYear(minYear), b: formatYear(maxYear) })
  }
  const month = m.month == null ? null : Number(m.month)
  const day = m.day == null ? null : Number(m.day)
  if (month != null && (month < 1 || month > 12)) return bad('error.validate.date.month', { n: month })
  // The absolute year: February's length repeats every four years either side.
  if (day != null && (day < 1 || day > daysInMonth(Math.abs(year), month))) {
    return bad('error.validate.date.day', {
      month: t(MONTH_KEYS[month - 1]),
      year: formatYear(year),
      n: daysInMonth(Math.abs(year), month),
    })
  }
  return { value: partialDateValue({ year, month, day }), year, circa: parts.circa, error: null }
}

// ---- a work's date -------------------------------------------------------------
//
// A work keeps its year in a number and the month and day beside it, "", "MM" or
// "MM-DD". The field holds one phrase, so these take it apart and put it back.

// readWorkDate is readDate under a work's rules, with the month and day apart.
export function readWorkDate(phrase) {
  const read = readDate(phrase, WORK_YEAR)
  return { ...read, md: read.year ? read.value.replace(/^-?\d{4}-?/, '') : '' }
}

const monthDay = (md) => {
  const [month, day] = String(md || '').split('-').map(Number)
  return { month: month || null, day: day || null }
}

// keepsOwnDay is whether the reader set or cleared this record's month and day (mdKey), so that a lookup may show the
// day it has and never tick it for them.
export function keepsOwnDay(record, mdKey) {
  return !!record?.field_sources?.some((f) => f.field === mdKey && f.source === 'manual')
}

// workDateInput is the stored date as a phrase a reader can edit.
export function workDateInput(year, md, circa = false) {
  const y = Number(year)
  const { month, day } = monthDay(md)
  if (!y || !month) return yearInputValue(y, circa)
  return composeDate(dayFirst(Math.abs(y), month, day), y < 0, circa)
}

// formatWorkDate is the stored date as it is read: "1938", "Nov 1938",
// "10 Nov 1938", with the era and the estimate the year carries.
export function formatWorkDate(year, md, circa = false) {
  if (!Number(year)) return ''
  const y = formatYear(year, circa)
  const { month, day } = monthDay(md)
  if (!month) return y
  const word = t(MONTH_KEYS[month - 1])
  return day
    ? t('common.date.full.label', { day, month: word, year: y })
    : t('common.date.month-year.label', { month: word, year: y })
}

// What a keyboard may put in the box. A Bengali or Devanagari keyboard's digits
// are numbers too: both runs of ten start six past a multiple of sixteen.
const asciiDigits = (s) => s.replace(/[\u09E6-\u09EF\u0966-\u096F]/g, (d) => String((d.charCodeAt(0) - 6) & 0xf))

// dateHelp — the sentence in the box's info dot, built from the same rules the
// box enforces, so it cannot promise what the box refuses.
function dateHelp({ precision, minPrecision, bce, circa }) {
  const shape = precision === 'year' ? 'common.field.date.help.year'
    : minPrecision === 'day' ? 'common.field.date.help.full'
      : 'common.field.date.help.date'
  return [
    t(shape),
    bce ? t('common.field.date.help.bce') : '',
    circa ? t('common.field.date.help.circa') : '',
    t('common.field.date.help.picker'),
  ].filter(Boolean).join(' ')
}

// ---- the picker ---------------------------------------------------------------
//
// WHEELS: Day, Month, Century, Decade, Year (ADR-0993). The owner: "Wheels are
// the correct way". Each wheel offers only what the field can hold, "—" on Day
// and Month keeps a coarser date, and there is no year 0: with century and decade
// at 0 the Year wheel starts at 1. Nothing is written until "Use <date>".

// The twelve months in words, for the date written out at the top.
const LONG_MONTH_KEYS = [
  'common.month.jan.long', 'common.month.feb.long', 'common.month.mar.long',
  'common.month.apr.long', 'common.month.may.long', 'common.month.jun.long',
  'common.month.jul.long', 'common.month.aug.long', 'common.month.sep.long',
  'common.month.oct.long', 'common.month.nov.long', 'common.month.dec.long',
]

// The years the field can hold in one era, without its sign.
const yearBounds = (bce, { minYear = 1000, maxYear = 3000 }) =>
  (bce ? [Math.max(1, -maxYear), -minYear] : [Math.max(1, minYear), maxYear])

const range = (a, b) => Array.from({ length: Math.max(0, b - a + 1) }, (_, i) => a + i)

// fitDate brings a draft inside what the field and the calendar allow.
function fitDate(draft, rules) {
  const { precision = 'day', minPrecision = 'year' } = rules
  const [lo, hi] = yearBounds(draft.bce, rules)
  const year = Math.min(hi, Math.max(lo, draft.year))
  let { month, day } = draft
  if (minPrecision === 'day') {
    month = month || 1
    day = day || 1
  }
  if (precision === 'year') month = 0
  if (precision !== 'day' || !month) day = 0
  if (day) day = Math.min(day, daysInMonth(year, month))
  return { ...draft, year, month, day }
}

// wheelsFor — the columns this field draws, each with what it offers now.
function wheelsFor(draft, rules) {
  const { precision = 'day', minPrecision = 'year' } = rules
  const { year, month, day, bce } = draft
  const [lo, hi] = yearBounds(bce, rules)
  const century = Math.floor(year / 100)
  const decade = Math.floor(year / 10) % 10
  const unit = year % 10
  const blank = minPrecision === 'day' ? [] : [0]
  const pad = String(Math.floor(hi / 100)).length
  const out = []
  if (precision === 'day') {
    out.push({
      key: 'day', value: day, values: [...blank, ...range(1, month ? daysInMonth(year, month) : 31)],
      text: (v) => (v ? String(v) : '—'), none: 'common.date.picker.no-day.label',
      // A day with no month means nothing, so choosing one starts at January.
      put: (v) => ({ day: v, month: v && !month ? 1 : month }),
    })
  }
  if (precision !== 'year') {
    out.push({
      key: 'month', wide: true, value: month, values: [...blank, ...range(1, 12)],
      text: (v) => (v ? t(MONTH_KEYS[v - 1]) : '—'), none: 'common.date.picker.no-month.label',
      put: (v) => ({ month: v }),
    })
  }
  const within = (a, b) => b >= lo && a <= hi
  out.push({
    key: 'century', value: century, values: range(Math.floor(lo / 100), Math.floor(hi / 100)),
    text: (v) => String(v).padStart(pad, '0'),
    put: (v) => ({ year: v * 100 + (year % 100) }),
  })
  out.push({
    key: 'decade', value: decade, values: range(0, 9).filter((d) => within(century * 100 + d * 10, century * 100 + d * 10 + 9)),
    text: String,
    put: (v) => ({ year: century * 100 + v * 10 + unit }),
  })
  out.push({
    key: 'year', value: unit, values: range(0, 9).filter((u) => within(year - unit + u, year - unit + u)),
    text: String,
    put: (v) => ({ year: year - unit + v }),
  })
  return out
}

const reducedMotion = () => !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches

// Wheel — one column. A spinbutton to a keyboard and a screen reader, a scrolling
// list to a thumb or a mouse; both move the same value.
function Wheel({ label, wide, value, values, text, none, onPick }) {
  const box = useRef(null)
  const index = Math.max(0, values.indexOf(value))
  const live = useRef()
  live.current = { index, values, onPick }
  // While the app is scrolling the wheel itself, the rows it passes are not picks.
  const heading = useRef(null)
  const settle = useRef(0)
  const typed = useRef({ text: '', at: 0 })
  const shown = useRef(false)

  const rowHeight = () => box.current?.firstElementChild?.offsetHeight || 44
  // The fade at either end, and press-and-drag for a mouse.
  useEdgeScroll(box, { axis: 'v' })

  useLayoutEffect(() => {
    const el = box.current
    const top = index * rowHeight()
    if (Math.abs(el.scrollTop - top) > 1) {
      heading.current = top
      if (el.scrollTo) el.scrollTo({ top, behavior: shown.current && !reducedMotion() ? 'smooth' : 'auto' })
      else el.scrollTop = top
    }
    shown.current = true
  }, [index, values.length])
  useEffect(() => () => clearTimeout(settle.current), [])

  const scrolled = () => {
    clearTimeout(settle.current)
    settle.current = setTimeout(() => {
      const el = box.current
      const { index: now, values: list, onPick: pick } = live.current
      if (heading.current != null) {
        const arrived = Math.abs(el.scrollTop - heading.current) <= 1
        heading.current = null
        if (arrived) return
      }
      const i = Math.min(list.length - 1, Math.max(0, Math.round(el.scrollTop / rowHeight())))
      if (i !== now) pick(list[i])
    }, 140)
  }
  // The reader's own hand takes the wheel back from a scroll the app started.
  const taken = () => { heading.current = null }

  const to = (i) => onPick(values[Math.min(values.length - 1, Math.max(0, i))])

  // Type to choose: "03" on Century, "nov" or "11" on Month.
  const typeAhead = (key) => {
    const now = Date.now()
    const buf = (now - typed.current.at < 1000 ? typed.current.text : '') + asciiDigits(key).toLowerCase()
    const find = (s) => {
      if (/^\d+$/.test(s)) return values.find((v) => v === Number(s) && (v > 0 || !none))
      return values.find((v) => v && text(v).toLowerCase().startsWith(s))
    }
    let hit = find(buf)
    let kept = buf
    if (hit === undefined) {
      kept = asciiDigits(key).toLowerCase()
      hit = find(kept)
    }
    typed.current = { text: kept, at: now }
    if (hit !== undefined) onPick(hit)
  }

  const onKeyDown = (e) => {
    const step = { ArrowUp: -1, ArrowDown: 1, PageUp: -5, PageDown: 5 }[e.key]
    if (step) to(index + step)
    else if (e.key === 'Home') to(0)
    else if (e.key === 'End') to(values.length - 1)
    else if ((e.key === 'Backspace' || e.key === 'Delete') && none) {
      if (values[0] === 0) onPick(0)
    } else if (e.key.length === 1 && e.key !== ' ' && !e.ctrlKey && !e.metaKey && !e.altKey) typeAhead(e.key)
    else return
    e.preventDefault()
  }

  const said = value === 0 && none ? t(none) : text(value)
  return (
    <div className={'date-col' + (wide ? ' is-wide' : '')}>
      <span className="date-col-label" aria-hidden="true">{label}</span>
      <div className="date-band">
        <div
          ref={box}
          className="date-wheel"
          role="spinbutton"
          tabIndex={0}
          aria-label={label}
          aria-valuenow={value}
          aria-valuemin={values[0]}
          aria-valuemax={values[values.length - 1]}
          aria-valuetext={said}
          onScroll={scrolled}
          onWheel={taken}
          onPointerDown={taken}
          onKeyDown={onKeyDown}
        >
          {values.map((v) => (
            <div key={v} className={'date-wheel-row' + (v === value ? ' is-chosen' : '')} onClick={() => onPick(v)}>
              {text(v)}
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

// The draft a picker opens on: the date in the box, or this year.
function opened(parts, rules, circaOn) {
  const read = parts.text ? dateShape(parts.text) : null
  const today = new Date()
  const full = rules.minPrecision === 'day'
  return fitDate({
    year: read ? Number(read.year) : today.getFullYear(),
    month: read ? Number(read.month || 0) : full ? today.getMonth() + 1 : 0,
    day: read ? Number(read.day || 0) : full ? today.getDate() : 0,
    bce: parts.bce,
    circa: circaOn,
  }, rules)
}

function DateWheels({ parts, rules, circaOn, circaShown, onUse, onClose }) {
  const [draft, setDraft] = useState(() => opened(parts, rules, circaOn))
  const change = (patch) => setDraft((d) => fitDate({ ...d, ...patch }, rules))
  const box = useRef(null)
  useEffect(() => { box.current?.focus({ preventScroll: true }) }, [])
  useEscape(true, onClose)
  useBodyScrollLock(true)
  useBackToClose(true, onClose)

  const year = formatYear(draft.bce ? -draft.year : draft.year, draft.circa)
  const month = draft.month ? t(LONG_MONTH_KEYS[draft.month - 1]) : ''
  const words = !month ? year
    : draft.day ? t('common.date.full.label', { day: draft.day, month, year })
      : t('common.date.month-year.label', { month, year })

  return (
    <div className={SCRIM + ' date-scrim'} onMouseDown={backdropClose(onClose)}>
      <div
        ref={box}
        tabIndex={-1}
        className="hand-card hc-r2 date-picker"
        role="dialog"
        aria-modal="true"
        aria-label={t('common.date.picker.aria')}
        // The form this field sits in must not hear the picker's Enter as its own.
        onKeyDown={(e) => { if (e.key === 'Enter') e.stopPropagation() }}
      >
        <div className="date-words" aria-live="polite">{words}</div>
        {(rules.bce || circaShown) && (
          <Switches
            era={rules.bce}
            bce={draft.bce}
            circaShown={circaShown}
            circaOn={draft.circa}
            onBce={(on) => change({ bce: on })}
            onCirca={(on) => change({ circa: on })}
          />
        )}
        <div className="date-wheels">
          {wheelsFor(draft, rules).map(({ key, put, ...wheel }) => (
            <Wheel key={key} {...wheel} label={t(`common.date.picker.${key}.label`)} onPick={(v) => change(put(v))} />
          ))}
        </div>
        <div className="date-actions">
          <GhostButton type="button" onClick={onClose}>{t('common.action.cancel.label')}</GhostButton>
          <StickerButton
            type="button"
            onClick={() => onUse({
              text: dayFirst(draft.year, draft.month || null, draft.day || null),
              bce: draft.bce,
              circa: draft.circa,
            })}
          >
            {t('common.date.picker.use.label', { date: words })}
          </StickerButton>
        </div>
      </div>
    </div>
  )
}

// The CE/BCE pair and Circa, drawn the same in the field and in the calendar.
function Switches({ era, bce, circaShown, circaOn, onBce, onCirca, disabled = false }) {
  return (
    <span className="date-switches">
      {era && (
        <span className="date-era" role="group" aria-label={t('common.field.date.era.aria')}>
          {[[false, 'common.field.date.ce.label'], [true, 'common.field.date.bce.label']].map(([v, key]) => (
            <button
              key={key}
              type="button"
              className={filterChipClass(bce === v)}
              aria-pressed={bce === v}
              disabled={disabled}
              onClick={() => onBce(v)}
            >
              {t(key)}
            </button>
          ))}
        </span>
      )}
      {circaShown && (
        <button
          type="button"
          className={filterChipClass(circaOn)}
          aria-pressed={circaOn}
          disabled={disabled}
          onClick={() => onCirca(!circaOn)}
        >
          {t('common.field.date.circa.label')}
        </button>
      )}
    </span>
  )
}

// ---- the field ---------------------------------------------------------------
export function DateField({
  label,
  ariaLabel,
  value,
  onChange,
  circa,
  onCirca,
  circaInValue = false,
  precision = 'day',
  minPrecision = 'year',
  bce = false,
  minYear = 1000,
  maxYear = 3000,
  placeholder,
  hint,
  info = true,
  className = '',
  inputRef,
  autoFocus,
  onKeyDown,
}) {
  const rules = { precision, minPrecision, bce, minYear, maxYear }
  const id = useId()
  const parts = splitDate(value)
  const kept = parts.kept
  // The switches keep their place while the box is empty, when there is no phrase
  // for them to be part of.
  const [pending, setPending] = useState({ bce: parts.bce, circa: parts.circa })
  const isBce = parts.text ? parts.bce : pending.bce
  const isCirca = onCirca ? !!circa : parts.text ? parts.circa : pending.circa
  const circaShown = !!onCirca || circaInValue

  const [open, setOpen] = useState(false)
  const [focused, setFocused] = useState(false)
  const trigger = useRef(null)
  const close = () => {
    setOpen(false)
    returnFocus(trigger.current)
  }

  const set = (text, era = isBce, est = isCirca) => {
    setPending({ bce: era, circa: est })
    onChange(composeDate(text, era, circaInValue && est))
  }
  const flag = ({ bce: era, circa: est }) => {
    if (est !== undefined && onCirca) return onCirca(est)
    set(parts.text, era ?? isBce, est ?? isCirca)
  }

  function typed(raw) {
    let s = asciiDigits(raw).replace(/\s+/g, '')
    let era = isBce
    let est = isCirca
    if (/[^0-9/.,-]/.test(s)) {
      // A whole date pasted with its words ("399 BCE", "c. 1500") fills the
      // switches. Anything else is refused: the box is left as it was, rather
      // than keeping the digits and dropping what they meant.
      const whole = asciiDigits(raw).trim()
      if (!parsePartialDate(whole, { historical: true })) return
      const got = splitDate(whole)
      s = got.text
      era = got.bce
      est = got.circa
      if (onCirca && got.circa) onCirca(true)
    }
    s = s.replace(/[.,]/g, '/')
    if (bce && s.startsWith('-')) era = true
    s = s.replace(/^[/-]+/, '')
    if (s.length > 10) return
    set(s, era, est)
  }

  const read = readDate(value, rules)
  // Said as it is typed, but not against a date still being written.
  const error = read.error && !(focused && /[/-]$/.test(parts.text)) ? read.error : ''
  const name = ariaLabel || label
  const note = id + '-note'
  return (
    <div className={'tp-field date-field ' + (precision === 'year' ? '' : 'is-full ') + className}>
      {label && (
        <label htmlFor={id} className="date-label">
          <MonoLabel>{label}</MonoLabel>
        </label>
      )}
      <span className="date-line">
        <input
          id={id}
          ref={inputRef}
          autoFocus={autoFocus}
          className="tp-input"
          value={parts.text}
          // A number pad with a divider on it, on both phone keyboards.
          inputMode={precision === 'year' ? 'numeric' : 'decimal'}
          autoComplete="off"
          placeholder={placeholder || t(
            precision === 'year' ? 'common.field.year.placeholder'
              : minPrecision === 'day' ? 'common.field.date.full.placeholder'
                : 'common.field.date.placeholder',
          )}
          aria-label={label ? undefined : name}
          aria-invalid={error ? true : undefined}
          aria-describedby={error || kept !== undefined || hint ? note : undefined}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          onChange={(e) => typed(e.target.value)}
          onKeyDown={onKeyDown}
        />
        <Tooltip label={t('common.date.pick.tip')} className="shrink-0">
          <button
            ref={trigger}
            type="button"
            className="tp-btn tp-btn-ghost tactile date-open"
            aria-label={t('common.date.pick.aria', { field: name || t('common.date.pick.field.fallback') })}
            aria-expanded={open}
            aria-haspopup="dialog"
            onClick={() => setOpen((o) => !o)}
          >
            <IconCalendar />
          </button>
        </Tooltip>
        {info && (
          <InfoDot
            title={t(precision === 'year' ? 'common.field.year.info.title' : 'common.field.date.info.title')}
            text={dateHelp({ precision, minPrecision, bce, circa: circaShown })}
          />
        )}
      </span>
      {(bce || circaShown) && (
        <Switches
          era={bce}
          bce={isBce}
          circaShown={circaShown}
          circaOn={isCirca}
          disabled={kept !== undefined}
          onBce={(on) => flag({ bce: on })}
          onCirca={(on) => flag({ circa: on })}
        />
      )}
      {kept !== undefined ? (
        <span id={note} className="date-note">
          {t('common.field.date.kept', { value: kept })}{' '}
          <button type="button" className="tp-link" onClick={() => onChange('')}>
            {t('common.field.date.kept.clear')}
          </button>
        </span>
      ) : (error || hint) ? (
        <span id={note} className={'date-note' + (error ? ' is-error' : '')} role={error ? 'alert' : undefined}>
          {error || hint}
        </span>
      ) : null}
      {open && createPortal(
        <DateWheels
          parts={{ text: parts.text, bce: isBce }}
          rules={rules}
          circaOn={isCirca}
          circaShown={circaShown}
          onUse={(picked) => {
            set(picked.text, picked.bce, picked.circa)
            if (onCirca && picked.circa !== isCirca) onCirca(picked.circa)
            close()
          }}
          onClose={close}
        />,
        document.body,
      )}
    </div>
  )
}
