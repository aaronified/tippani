// A date is written in the interface's language, not the browser's (W-245). The
// first-run screen's backup date and the date the app writes on quotes are both
// read here; the test environment's browser speaks English throughout.

import { render, screen } from '@testing-library/react'
import { afterEach, beforeAll, describe, expect, it } from 'vitest'

import { Onboarding } from '../../src/App.jsx'
import { applyLocale, ensureBuiltins } from '../../src/i18n.js'
import { fmtDate } from '../../src/ui.jsx'

beforeAll(() => ensureBuiltins())
afterEach(() => applyLocale('en'))

describe('dates follow the interface language', () => {
  it('writes the month in Bengali, with the digits the app counts in', () => {
    applyLocale('bn')
    expect(fmtDate('2026-03-05 10:00:00')).toContain('মার্চ')
    expect(fmtDate('2026-03-05 10:00:00')).toContain('2026')
  })

  it('writes it in English in English', () => {
    applyLocale('en')
    expect(fmtDate('2026-03-05 10:00:00')).toBe('Mar 5, 2026')
  })

  it('dates the backup on the first-run screen the same way', () => {
    applyLocale('bn')
    render(<Onboarding onDone={() => {}} backup={{ created: '2026-03-05T10:00:00Z' }} />)
    expect(screen.getByText(/মার্চ/).textContent).toContain('2026')
  })
})
