// A reader on a phone makes an anthology and a board, and each sheet is answered the way every other sheet is: the
// tick and the cross in its head. There is no second pair at the bottom of the form.
//
// WHAT WAS WRONG (issue 167, W-017). Details closed with a tick and a cross at the right; the capture sheet had its
// cross at the left and its tick at the right; New board and New anthology had a cross at the left and a second pair,
// Cancel and Create, under the last field.
//
// SETUP KNOWS NOTHING: everything here is made through the screen.
//
// THE MUTATIONS, built, run and put back, each reddening the journey named: the Cancel button put back under the
// anthology form (the anthology); the same under the board form (the board); and the board door in the add surface no
// longer handing its save to the header (the door).

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('a new anthology is made with the tick in the sheet’s head', async () => {
  await app.goto('/anthologies')
  await app.press('New anthology')
  await app.see('Title')
  await app.gone('Cancel')
  await app.type('Title', 'Lines for a wet week')
  await app.press('Create')
  await app.see('Lines for a wet week')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a new board is made the same way', async () => {
  await app.goto('/quotes')
  await app.press('New board')
  await app.see('What it is for')
  await app.gone('Cancel')
  await app.type('Name', 'Harbour sayings')
  await app.press('Create')
  await app.see('Harbour sayings')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a board made from the add surface is saved by the same tick', async () => {
  await app.goto('/')
  await app.press('Add or capture')
  await app.press('A board')
  await app.press('A new board')
  await app.see('What it is for')
  await app.gone('Cancel')
  await app.type('Name', 'Ferry proverbs')
  await app.press('Save')
  await app.goto('/quotes')
  await app.see('Ferry proverbs')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
