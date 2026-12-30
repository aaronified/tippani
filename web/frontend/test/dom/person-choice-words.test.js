// The two sentences the person chooser builds from figures: the years under a
// candidate's name, and what a finished people fetch says about the names it left
// for the reader. Each function is the thing a reader reads.

import { describe, expect, it } from 'vitest'

import { peopleFlash } from '../../src/jobs.js'
import { choiceYears } from '../../src/personChoice.jsx'

describe('the years under a candidate', () => {
  it.each([
    [{ born: '1907', died: '1931' }, '1907 – 1931'],
    [{ born: '1965', died: '' }, 'born 1965'],
    [{ born: '', died: '1931' }, 'died 1931'],
    [{ born: '', died: '', founded: '1994' }, 'founded 1994'],
    [{ born: '', died: '', founded: '' }, ''],
  ])('%j reads %s', (option, words) => {
    expect(choiceYears(option)).toBe(words)
  })
})

describe('what a finished people fetch says', () => {
  const job = (counts) => ({ state: 'succeeded', counts })

  it('counts the names waiting to be chosen beside what it got', () => {
    const line = peopleFlash(job({ ok: 2, failed: 0, choose: 3 }))
    expect(line).toContain('3 need you to choose')
    expect(line).toContain('2 people')
  })

  it('says one in the singular', () => {
    expect(peopleFlash(job({ ok: 0, failed: 0, choose: 1 }))).toBe('1 needs you to choose')
  })

  it('says nothing about choosing where there is nothing to choose', () => {
    expect(peopleFlash(job({ ok: 1, failed: 0 }))).not.toMatch(/choose/)
  })
})
