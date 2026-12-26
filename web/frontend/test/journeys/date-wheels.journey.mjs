// A date is picked on wheels: Day, Month, Century, Decade, Year, each turned by
// itself with a key, a click or a thumb, and written only by "Use <date>".
//
// WHAT THIS GUARDS (issue 263). The owner, over a playable mockup: "Wheels are the
// correct way". "0 in the year shouldn't be available when century and decade is
// already 0. And if it is 0 and then century+decade is pushed to 0, it will auto
// jump to 1." "The -- will be the way only year will be signified. A work may also
// have a date (e.g. a first publication date)."
//
// SETUP KNOWS POST /books with `title` and `published_year`.
//
// WHAT IT KNOWS BEYOND THE SCREEN: a wheel is found by the name a screen reader
// says for it, to read what that one wheel offers and to click or swipe a place on
// it, which no verb of the harness does; and the row under the chosen one is one
// fifth of the wheel's height below its middle, because five rows are what a
// reader sees.
//
// THE MUTATIONS, built, run red and put back: the Year wheel offering 0 with
// century and decade at 0 (the second); the wheels offering a year past the
// field's last (the third); "—" on Day keeping the day (the fourth);
// Cancel writing what the wheels held (the fifth); the work's month and day left
// out of the save (the sixth); a click or a swipe on a wheel changing nothing
// (the last two).

import { beforeAll, expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp()
const phone = openApp({ viewport: PHONE })

const BOOK = 'The Ledger of Small Hours'
let bookId

beforeAll(async () => {
  bookId = (await app.setup('POST', '/books', { title: BOOK, published_year: 1938 })).id
})

async function quoteDate(world, typed) {
  await world.goto('/quotes')
  await world.press('Add or capture')
  await world.press('A quote')
  await world.press('Speech')
  await world.press('Show every field')
  if (typed) await world.type('When', typed)
}

// Where a wheel sits on the screen: its middle, and the height of one row.
async function wheelAt(world, name) {
  const wheel = await world.page.waitForSelector(`::-p-aria([name="${name}"][role="spinbutton"])`)
  const box = await wheel.boundingBox()
  return { x: box.x + box.width / 2, y: box.y + box.height / 2, row: box.height / 5 }
}

it('a year before the common era is turned on three wheels, marked circa, and used', async () => {
  await quoteDate(app, '')
  await app.press('Pick When')
  await app.press('BCE')
  await app.type('Century', '03')
  await app.type('Decade', '9')
  await app.type('Year', '9')
  await app.press('Circa')
  await app.see('c. 399 BCE')
  await app.press('Use c. 399 BCE')
  expect(await app.valueOf('When')).toBe('399')
  expect(await app.chosen('BCE')).toBe(true)
  expect(await app.chosen('Circa')).toBe(true)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('there is no year 0: with century and decade turned to 0 the year goes to 1 and stops there', async () => {
  await quoteDate(app, '100')
  await app.press('Pick When')
  await app.type('Century', '0')
  await app.press('Use 1')
  expect(await app.valueOf('When')).toBe('1')

  await app.press('Pick When')
  // The wheel itself starts at 1: there is no 0 to turn to.
  const wheel = await app.page.waitForSelector('::-p-aria([name="Year"][role="spinbutton"])')
  expect(await wheel.evaluate((el) => el.innerText.split(/\s+/)[0])).toBe('1')
  // Turned as far up as it goes.
  await app.type('Year', '5')
  await app.pressKey('Home')
  await app.press('Use 1')
  expect(await app.valueOf('When')).toBe('1')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('the wheels stop at the last year the field holds', async () => {
  await quoteDate(app, '2999')
  await app.press('Pick When')
  await app.type('Century', '30')
  await app.see('Use 3000')
  const wheel = await app.page.waitForSelector('::-p-aria([name="Year"][role="spinbutton"])')
  expect(await wheel.evaluate((el) => el.innerText.split(/\s+/))).toEqual(['0'])
  await app.press('Use 3000')
  expect(await app.valueOf('When')).toBe('3000')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a whole date is picked, and "—" keeps only the month, then only the year', async () => {
  await quoteDate(app, '1938')
  await app.press('Pick When')
  await app.type('Month', 'nov')
  await app.type('Day', '10')
  await app.press('Use 10 November 1938')
  expect(await app.valueOf('When')).toBe('10/11/1938')

  await app.press('Pick When')
  await app.type('Day', '')
  await app.press('Use November 1938')
  expect(await app.valueOf('When')).toBe('11/1938')

  await app.press('Pick When')
  await app.type('Month', '')
  await app.press('Use 1938')
  expect(await app.valueOf('When')).toBe('1938')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('Cancel and Escape leave the date as it was', async () => {
  await quoteDate(app, '04/03/1890')
  await app.press('Pick When')
  await app.type('Year', '5')
  await app.see('4 March 1895')
  await app.press('Cancel')
  expect(await app.valueOf('When')).toBe('04/03/1890')

  await app.press('Pick When')
  await app.type('Year', '7')
  await app.pressKey('Escape')
  await app.gone('Century')
  expect(await app.valueOf('When')).toBe('04/03/1890')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a work is given a first publication date, and keeps it', async () => {
  await app.goto(`/books/${bookId}`)
  await app.press('Details')
  await app.press('Edit year')
  await app.press('Pick Year')
  await app.type('Month', 'apr')
  await app.type('Day', '1')
  await app.press('Use 1 April 1938')
  expect(await app.valueOf('Year')).toBe('01/04/1938')
  await app.press('Save year')
  await app.see('1 Apr 1938')

  await app.goto(`/books/${bookId}`)
  await app.press('Details')
  await app.see('1 Apr 1938')

  // Typed, a month and a year are enough.
  await app.press('Edit year')
  await app.type('Year', '05/1938')
  await app.press('Save year')
  await app.see('May 1938')
  await app.gone('1 May 1938')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a click on the row below turns a wheel by one', async () => {
  await quoteDate(app, '15/03/1890')
  await app.press('Pick When')
  const month = await wheelAt(app, 'Month')
  await app.page.mouse.click(month.x, month.y + month.row)
  await app.see('15 April 1890')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a thumb swipes a wheel on a phone, and the date follows', async () => {
  await phone.setup('GET', '/books')
  await quoteDate(phone, '1890')
  await phone.press('Pick When')
  const decade = await wheelAt(phone, 'Decade')
  // A thumb put down and drawn two rows down the glass, which turns the 90s back.
  const touch = await phone.page.touchscreen.touchStart(decade.x, decade.y - decade.row)
  for (let i = 1; i <= 8; i += 1) {
    await touch.move(decade.x, decade.y - decade.row + (decade.row * 2 * i) / 8)
    await new Promise((r) => setTimeout(r, 30))
  }
  await touch.end()
  // Where it settles depends on the speed of the swipe; that it left the 90s and
  // the words say what the wheel shows is what the reader gets.
  await phone.gone('Use 1890')
  expect(await phone.sideways()).toBe(0)
  expect(phone.pageErrors(), 'the page threw on the way').toEqual([])
})
