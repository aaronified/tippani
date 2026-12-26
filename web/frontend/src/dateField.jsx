// THE ONE DATE FIELD. Every place on the web that takes a date or a year draws
// this component, and a difference between two of them is a PROP, never a second
// component. The owner: "All date fields must be the same. Use a single template
// for all. So that changing them is easy." (ADR-0992; the rule is in CLAUDE.md and
// test/rules/date-fields-are-one-template.test.js.)
//
// WHAT IT IS. A box that takes digits and date dividers and nothing else, a
// calendar that can stop at a year, a month or a day and goes before the common
// era, and the two switches, CE/BCE and Circa. Where the data cannot hold an era
// or an estimate, the switch is not drawn.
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
import { useEffect, useId, useRef, useState } from 'react'
import { createPortal } from 'react-dom'

import { t } from './i18n.js'
import {
  IconCalendar,
  InfoDot,
  MONTH_KEYS,
  MonoLabel,
  Tooltip,
  dateShape,
  dayFirst,
  daysInMonth,
  filterChipClass,
  formatYear,
  parsePartialDate,
  partialDateValue,
  returnFocus,
  useAnchoredPosition,
  useDismiss,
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
// A work's year, and nothing finer. The server's own bounds, validYear.
export const WORK_YEAR = { precision: 'year', bce: true, circaInValue: true, minYear: -4000, maxYear: 3000 }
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
    t('common.field.date.help.calendar'),
  ].filter(Boolean).join(' ')
}

// ---- the calendar -----------------------------------------------------------
//
// FIVE LEVELS, and three of them are legal answers: centuries, decades, years,
// months, days. The title of a level goes up one, which is how 399 BCE is five
// presses away from today rather than two hundred arrows. Years run in time
// order, so before the common era the numbers count DOWN and the left arrow still
// means earlier. No weekday is drawn for any date: before 1582 there is none to
// draw honestly, and one template draws one calendar.
function DateCalendar({ parts, rules, onPick, onFlag, circaOn, circaShown, onClose }) {
  const { precision = 'day', minPrecision = 'year', bce: era = false, minYear = 1000, maxYear = 3000 } = rules
  const read = parts.text ? dateShape(parts.text) : null
  const bce = parts.bce
  const held = read ? Number(read.year) : 0
  const heldMonth = read?.month == null ? 0 : Number(read.month)
  const heldDay = read?.day == null ? 0 : Number(read.day)
  const thisYear = new Date().getFullYear()

  // The year the levels are showing, as a number without its era.
  const [at, setAt] = useState(() => held || thisYear)
  const [month, setMonth] = useState(() => heldMonth || 1)
  const [view, setView] = useState(() => {
    if (!held) return bce ? 'century' : 'year'
    if (precision === 'year') return 'year'
    if (precision === 'month' || !heldMonth) return 'month'
    return 'day'
  })
  // Which page of twelve centuries.
  const [page, setPage] = useState(() => Math.floor((held || (bce ? 1 : thisYear)) / 1200))
  const box = useRef(null)
  useEffect(() => { box.current?.focus({ preventScroll: true }) }, [])

  const signed = (n) => (bce ? -n : n)
  const inRange = (a, b) => (bce ? -a >= minYear && -b <= maxYear : b >= minYear && a <= maxYear)
  // A span of years, earliest first: "1890–1899", "399–390 BCE".
  const span = (a, b) => t('common.date.picker.year-range.title', { a: bce ? b : a, b: formatYear(signed(bce ? a : b)) })
  const spanCell = (a, b) => t('common.date.picker.year-range.title', { a: bce ? b : a, b: bce ? a : b })
  const ordered = (list) => (bce ? [...list].reverse() : list)

  const emit = (year, m, d) => {
    onPick(dayFirst(year, m, d))
    onClose()
  }

  const cell = (key, label, active, disabled, onClick) => (
    <button
      key={key}
      type="button"
      className={'menu-item' + (active ? ' active' : '')}
      aria-pressed={active}
      disabled={disabled}
      onClick={onClick}
    >
      {label}
    </button>
  )
  const step = (dir, onClick, disabled) => (
    <Tooltip label={t(dir < 0 ? 'common.date.picker.prev.tip' : 'common.date.picker.next.tip')}>
      <button
        type="button"
        className="tp-btn tp-btn-ghost date-step"
        aria-label={t(dir < 0 ? 'common.date.picker.prev.aria' : 'common.date.picker.next.aria')}
        disabled={disabled}
        onClick={onClick}
      >
        {dir < 0 ? '‹' : '›'}
      </button>
    </Tooltip>
  )
  const head = (title, prev, next, up) => (
    <div className="date-head">
      {prev}
      {up ? (
        <Tooltip label={t('common.date.picker.up.tip')} className="date-title-wrap">
          <button type="button" className="date-title mono-label" onClick={up}>{title}</button>
        </Tooltip>
      ) : (
        <span className="date-title-wrap"><span className="date-title mono-label">{title}</span></span>
      )}
      {next}
    </div>
  )

  // A page of a level, moved one step in TIME: before the common era, later is a
  // smaller number.
  const arrows = (size, first, last) => {
    const to = (dir) => (bce ? -dir : dir) * size
    const can = (dir) => {
      const a = Math.max(1, first + to(dir))
      const b = last + to(dir)
      return b >= 1 && inRange(a, b)
    }
    return [
      step(-1, () => setAt((y) => Math.max(1, y + to(-1))), !can(-1)),
      step(1, () => setAt((y) => Math.max(1, y + to(1))), !can(1)),
    ]
  }

  // A month at a time. The year turns at either end, and before the common era
  // the later year is the smaller number. Never into year 0: the other era is the
  // switch's to choose.
  const monthStep = (dir) => {
    const m = month - 1 + dir
    const turn = Math.floor(m / 12)
    const y = at + (bce ? -turn : turn)
    return step(dir, () => { setAt(y); setMonth(m - turn * 12 + 1) }, y < 1 || !inRange(y, y))
  }

  const decade = Math.floor(at / 10) * 10
  const century = Math.floor(at / 100) * 100
  const years = ordered(Array.from({ length: 10 }, (_, i) => decade + i).filter((y) => y > 0))
  const decades = ordered(Array.from({ length: 10 }, (_, i) => century + i * 10))
  const centuries = ordered(Array.from({ length: 12 }, (_, i) => (page * 12 + i) * 100))
  const first = (n) => Math.max(1, n)

  let body
  if (view === 'century') {
    const lo = first(page * 1200)
    const hi = page * 1200 + 1199
    const can = (dir) => {
      const p = page + (bce ? -dir : dir)
      return p >= 0 && inRange(first(p * 1200), p * 1200 + 1199)
    }
    body = (
      <>
        {head(
          span(lo, hi),
          step(-1, () => setPage((p) => p + (bce ? 1 : -1)), !can(-1)),
          step(1, () => setPage((p) => p + (bce ? -1 : 1)), !can(1)),
        )}
        <div className="date-grid date-grid-3">
          {centuries.map((c) => cell(
            c,
            spanCell(first(c), c + 99),
            held >= first(c) && held <= c + 99,
            !inRange(first(c), c + 99),
            () => { setAt(first(c)); setView('decade') },
          ))}
        </div>
      </>
    )
  } else if (view === 'decade') {
    const [prev, next] = arrows(100, first(century), century + 99)
    body = (
      <>
        {head(span(first(century), century + 99), prev, next, () => { setPage(Math.floor(at / 1200)); setView('century') })}
        <div className="date-grid date-grid-3">
          {decades.map((d) => cell(
            d,
            spanCell(first(d), d + 9),
            held >= first(d) && held <= d + 9,
            !inRange(first(d), d + 9),
            () => { setAt(first(d)); setView('year') },
          ))}
        </div>
      </>
    )
  } else if (view === 'year') {
    const [prev, next] = arrows(10, first(decade), decade + 9)
    body = (
      <>
        {head(span(first(decade), decade + 9), prev, next, () => setView('decade'))}
        <div className="date-grid date-grid-3">
          {years.map((y) => cell(y, String(y), y === held, !inRange(y, y), () => {
            if (precision === 'year') return emit(y, null, null)
            setAt(y)
            setView('month')
          }))}
        </div>
      </>
    )
  } else if (view === 'month') {
    const [prev, next] = arrows(1, at, at)
    body = (
      <>
        {head(formatYear(signed(at)), prev, next, () => setView('year'))}
        <div className="date-grid date-grid-3">
          {MONTH_KEYS.map((key, i) => cell(key, t(key), at === held && i + 1 === heldMonth, false, () => {
            if (precision === 'month') return emit(at, i + 1, null)
            setMonth(i + 1)
            setView('day')
          }))}
        </div>
        {/* The point of a partial date: stop here and keep just the year. */}
        {minPrecision === 'year' && (
          <button type="button" className="date-coarse" onClick={() => emit(at, null, null)}>
            {t('common.date.picker.just-year.label', { year: formatYear(signed(at)) })}
          </button>
        )}
      </>
    )
  } else {
    body = (
      <>
        {head(t('common.date.month-year.label', { month: t(MONTH_KEYS[month - 1]), year: formatYear(signed(at)) }), monthStep(-1), monthStep(1), () => setView('month'))}
        <div className="date-grid date-grid-7">
          {Array.from({ length: daysInMonth(at, month) }, (_, i) => i + 1).map((d) => cell(
            d,
            String(d),
            at === held && month === heldMonth && d === heldDay,
            false,
            () => emit(at, month, d),
          ))}
        </div>
        {minPrecision !== 'day' && (
          <button type="button" className="date-coarse" onClick={() => emit(at, month, null)}>
            {t('common.date.picker.just-month.label', { month: t(MONTH_KEYS[month - 1]), year: formatYear(signed(at)) })}
          </button>
        )}
      </>
    )
  }

  return (
    <div ref={box} tabIndex={-1} className="hand-card hc-r2 date-picker" role="dialog" aria-modal="true" aria-label={t('common.date.picker.aria')}>
      {(era || circaShown) && (
        <Switches
          era={era}
          bce={bce}
          circaShown={circaShown}
          circaOn={circaOn}
          onBce={(on) => {
            onFlag({ bce: on })
            // With no date yet, the era is a choice of where to look.
            if (!held && on) { setPage(0); setView('century') }
            if (!held && !on) { setAt(thisYear); setView('year') }
          }}
          onCirca={(on) => onFlag({ circa: on })}
        />
      )}
      {body}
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
  const anchor = useRef(null)
  const trigger = useRef(null)
  // The picker is taller than a menu, so it asks for the room a calendar needs.
  const { popRef, style } = useAnchoredPosition(open, anchor, { minHeight: 320 })
  const close = () => {
    setOpen(false)
    returnFocus(trigger.current)
  }
  useDismiss(open, () => setOpen(false), [anchor, popRef], { onEscape: () => returnFocus(trigger.current) })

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
      <span className="date-line" ref={anchor}>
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
        <div ref={popRef} className="date-pop" style={style}>
          <DateCalendar
            parts={{ text: parts.text, bce: isBce }}
            rules={rules}
            circaOn={isCirca}
            circaShown={circaShown}
            onPick={(text) => set(text)}
            onFlag={flag}
            onClose={close}
          />
        </div>,
        document.body,
      )}
    </div>
  )
}
