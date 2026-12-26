// Every date is typed into the same field: digits and dividers, a picker of wheels
// that goes before the common era, and CE/BCE and Circa beside it.
//
// WHAT THIS GUARDS (issue 263). "The date fields need a redesign. They must remain
// inline, but, A) should only allow numbers and the different date dividers.
// B) have a calendar picker option (which must support BCE) C) a circa flag."
// And: "All date fields must be the same." So one journey each through a person's
// birth year, a quote's date, a work's year, a read date and a saved-between
// range: letters do not go in, an impossible date says why and is not saved, and
// what is saved is what the page shows afterwards.
//
// SETUP KNOWS POST /movies with `title`, POST /movies/{id}/cast with `character`
// and `actor`, GET of the same (reading a cast is what files the character
// records), PUT /people with `kind`, `name` and `born`, which is how another
// client writes a birth date in words, and POST /books with `title`.
//
// THE MUTATIONS, built, run red and put back: the box keeping the letters typed
// into it (reddens the birth-date and work-year journeys); readDate passing a day
// the month does not have (birth date, quote and read date); the era dropped from
// what the switches write (both BCE journeys); an unreadable date handed back
// empty by the field and the identity screen (the unreadable one); the
// saved-between range handing on what was typed instead of the stored form (the
// last one).

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const ACTOR = 'Ottilie Marne'
const CHARACTER = 'Brother Anselm'
const UNREAD_ACTOR = 'Peregrine Hollow'
const BOOK = 'The Ledger of Small Hours'
const LINE = 'The lamps were counted twice and the second count was shorter.'

let bookId

beforeAll(async () => {
  const film = await app.setup('POST', '/movies', { title: 'Saltmarsh Vigil' })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: CHARACTER, actor: ACTOR })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: 'Sister Wen', actor: UNREAD_ACTOR })
  await app.setup('GET', `/movies/${film.id}/cast`)
  await app.setup('PUT', '/people', { kind: 'actor', name: UNREAD_ACTOR, born: 'Third Age 2968' })
  bookId = (await app.setup('POST', '/books', { title: BOOK })).id
})

it('a birth year before the common era is picked on the wheels, marked circa, and kept', async () => {
  await app.goto('/metadata/characters')
  await app.type('Search characters in this library', CHARACTER)
  await app.press(CHARACTER)
  await app.press('Born')

  await app.press('Pick Born')
  await app.press('BCE')
  // Three wheels to 399 BCE: the century, the decade and the year. Day and Month
  // are left at "—", so only the year is kept.
  await app.type('Century', '03')
  await app.type('Decade', '9')
  await app.type('Year', '9')
  await app.press('Use 399 BCE')
  expect(await app.valueOf('Born')).toBe('399')
  expect(await app.chosen('BCE')).toBe(true)
  await app.press('Circa')
  await app.press('Save')
  await app.see('c. 399 BCE')

  await app.press('Born')
  expect(await app.valueOf('Born'), 'the box opened on something else').toBe('399')
  expect(await app.chosen('BCE')).toBe(true)
  expect(await app.chosen('Circa')).toBe(true)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a birth date takes no letters, and a day the month lacks is said and not saved', async () => {
  await app.goto('/metadata/people')
  await app.type('Search people in this library', ACTOR)
  await app.press(ACTOR)
  await app.press('Born')

  await app.type('Born', 'born 31/02/1890')
  expect(await app.valueOf('Born'), 'letters went into the box').toBe('31/02/1890')
  await app.see('Feb 1890 has 28 days.')
  await app.press('Save')
  expect(await app.valueOf('Born'), 'the sheet closed over a date that is not one').toBe('31/02/1890')

  // A number pad has a dot and no slash.
  await app.type('Born', '04.03.1890')
  expect(await app.valueOf('Born')).toBe('04/03/1890')
  await app.press('Save')
  await app.see('4 Mar 1890')

  await app.goto('/metadata/people')
  await app.type('Search people in this library', ACTOR)
  await app.press(ACTOR)
  await app.see('4 Mar 1890')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a date the box cannot read is printed and left as it was until the reader writes one', async () => {
  await app.goto('/metadata/people')
  await app.type('Search people in this library', UNREAD_ACTOR)
  await app.press(UNREAD_ACTOR)
  await app.press('Born')
  await app.see('Kept as written: Third Age 2968')
  expect(await app.valueOf('Born')).toBe('')
  // Saved without being touched: the words go back as they came.
  await app.press('Save')
  await app.gone('Kept as written')

  await app.goto('/metadata/people')
  await app.type('Search people in this library', UNREAD_ACTOR)
  await app.press(UNREAD_ACTOR)
  await app.see('Third Age 2968')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it("a quote's date is typed day first, marked circa, and read back that way", async () => {
  await app.goto('/quotes')
  await app.press('Add or capture')
  await app.press('A quote')
  await app.press('Speech')
  await app.press('Show every field')
  await app.type('Quote', LINE)

  await app.type('When', '30/02/1890')
  await app.see('Feb 1890 has 28 days.')
  await app.press('Save')
  expect(await app.valueOf('When'), 'the form let a date that is not one through').toBe('30/02/1890')

  await app.type('When', '04/03/1890')
  await app.press('Circa')
  await app.press('Save')
  await app.gone('Show every field')

  await app.goto('/quotes')
  await app.press('All quotes')
  await app.see(LINE)
  await app.see('4 Mar c. 1890')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it("a work's date says why it refuses, and its year can be before the common era", async () => {
  await app.goto(`/books/${bookId}`)
  await app.press('Details')
  await app.press('Edit year')

  await app.type('Year', 'MMXX 31/02/1890')
  expect(await app.valueOf('Year'), 'letters went into the box').toBe('31/02/1890')
  await app.see('Feb 1890 has 28 days.')
  await app.press('Save year')
  expect(await app.valueOf('Year'), 'the row closed over a date that is not one').toBe('31/02/1890')

  await app.type('Year', '380')
  await app.press('BCE')
  await app.press('Save year')
  await app.see('380 BCE')

  await app.goto(`/books/${bookId}`)
  await app.see('380 BCE')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a read date has no era or circa, and a day the month lacks is not saved', async () => {
  await app.goto(`/books/${bookId}`)
  await app.press('Wishlist')
  await app.press('Mark as read')

  await app.type('Finished', '31/04/2024')
  await app.see('Apr 2024 has 30 days.')
  await app.gone('Circa')
  await app.press('Save')
  expect(await app.valueOf('Finished'), 'the question went away over a date that is not one').toBe('31/04/2024')

  await app.type('Finished', '03/2024')
  await app.press('Save')
  await app.gone('Finished')

  // No web screen prints a read's dates, so what is left to read is the shelf it went on.
  await app.goto(`/books/${bookId}`)
  await app.see('Completed')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a saved-between range takes whole days, typed day first', async () => {
  await app.goto('/anthologies')
  await app.press('New anthology')
  await app.type('Title', 'Between two days')
  await app.press('What goes in it')
  await app.press('Saved between')

  await app.type('From', '2020')
  await app.see('Write the whole date: DD/MM/YYYY.')
  await app.type('From', '01/01/2020')
  await app.type('To', '31/12/2035')
  await app.press('Save')
  // The row on the form says what will be taken, in the stored form.
  await app.see('saved between 2020-01-01 and 2035-12-31')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
