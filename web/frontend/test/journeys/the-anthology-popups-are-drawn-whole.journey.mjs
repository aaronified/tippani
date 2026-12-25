// A reader chooses what goes in an anthology. The switch that keeps it fed shows
// both its ends, and the way back says in full where it goes.
//
// WHY THIS EXISTS (W-309). The line beside the switch took its room, so the switch
// was cut after "Off": most of "On" was missing on a desk and all of it on a phone.
// The way back said "New ant…" with room to spare beside it. The dialog that
// gathers a search into an anthology drew the same switch the same way.
//
// THE MUTATIONS, each run and put back: the switch's row made one line that cannot
// break again (red, "On" cut, both widths and the gathering); the way back held to
// its narrow width on a desk (red, the name cut).

import { expect, it } from 'vitest'

import { openApp, PHONE } from './harness/world.mjs'

const desk = openApp()
const phone = openApp({ viewport: PHONE })

const whole = async (app) => {
  // Scrolled to first, as a thumb would: the sheet on a phone is taller than it shows.
  await app.press('Off')
  expect(await app.inReach('Off', { sides: true }), '"Off" is cut').toBe(true)
  expect(await app.inReach('On', { sides: true }), '"On" is cut').toBe(true)
}

it('on a desk, the way back names the form and the switch is whole', async () => {
  await desk.goto('/anthologies')
  await desk.press('New anthology')
  await desk.press('What goes in it')
  await desk.see('New anthology', { uncut: true })
  await desk.press('My favourites')
  await whole(desk)
  expect(desk.pageErrors(), 'the page threw on the way').toEqual([])
})

it('on a phone, the switch is whole', async () => {
  await phone.goto('/anthologies')
  await phone.press('New anthology')
  await phone.press('What goes in it')
  await phone.press('My favourites')
  await whole(phone)
  expect(phone.pageErrors(), 'the page threw on the way').toEqual([])
})

it('gathering a search into an anthology draws the same switch whole', async () => {
  await desk.goto('/')
  await desk.type('Search everything', 'thistle')
  await desk.pressKey('Enter')
  await desk.press('Add to anthology')
  await whole(desk)
  expect(desk.pageErrors(), 'the page threw on the way').toEqual([])
})
