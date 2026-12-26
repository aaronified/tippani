// A reader looking for a day in the calendar turns to the next or the previous
// month without going up a level.
//
// WHAT THIS GUARDS (issue 263, the calendar picker). The year turns at either end
// of it, before the common era the later year is the smaller number, and the
// arrows stop rather than reach a year 0 or a year past what the field holds.
//
// THE MUTATIONS, built, run red and put back: the year not turning with the month
// (reddens all three); the year turning the common-era way before the common era
// (the second and third); the arrows never disabled (the third).

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

async function quoteDate(typed) {
  await app.goto('/quotes')
  await app.press('Add or capture')
  await app.press('A quote')
  await app.press('Speech')
  await app.press('Show every field')
  await app.type('When', typed)
}

it('a reader turns from December to January and back, and picks a day there', async () => {
  await quoteDate('15/12/1890')
  await app.press('Pick When')
  await app.press('Next')
  await app.see('Just Jan 1891')
  await app.press('Previous')
  await app.see('Just Dec 1890')
  await app.press('Next')
  await app.press('5')
  expect(await app.valueOf('When')).toBe('05/01/1891')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('before the common era the month after December is in the year with the smaller number', async () => {
  await quoteDate('15/12/400')
  await app.press('BCE')
  await app.press('Pick When')
  await app.press('Next')
  await app.see('Just Jan 399 BCE')
  await app.press('Previous')
  await app.see('Just Dec 400 BCE')
  await app.press('Next')
  await app.press('5')
  expect(await app.valueOf('When')).toBe('05/01/399')
  expect(await app.chosen('BCE')).toBe(true)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the arrows stop before a year 0 and at the last year the field holds', async () => {
  await quoteDate('15/01/1')
  await app.press('Pick When')
  await app.press('Previous')
  await app.see('Just Jan 1')
  await app.gone('Just Dec 0')
  await app.pressKey('Escape')

  await app.type('When', '15/12/1')
  await app.press('BCE')
  await app.press('Pick When')
  await app.press('Next')
  await app.see('Just Dec 1 BCE')
  await app.pressKey('Escape')

  await app.press('CE')
  await app.type('When', '15/12/3000')
  await app.press('Pick When')
  await app.press('Next')
  await app.see('Just Dec 3000')
  await app.gone('Just Jan 3001')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
