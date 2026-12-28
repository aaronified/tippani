// A reader knows what is wrong, not what the setting is called. They type it in their own words, in either language,
// or pick one of the problems offered, press what comes back and land on the control.
//
// WHAT THIS GUARDS. The search is the server's (words in English and Bengali for every setting) and what a result
// does is the screen's. No other tier joins the two: a result that lists and leads nowhere reads as working.
//
// THE MUTATION, built, run and put back: each press on a result taken out in turn, and the control it leads to is
// never on the screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const desk = openApp()

it('at a desk, a word that is nowhere on the screen finds the setting, in English and in Bengali', async () => {
  await desk.goto('/settings')
  await desk.see('Missing details')

  await desk.type('Search settings', 'wallpaper')
  await desk.press('Colours')
  await desk.see('Light or dark')
  await desk.see('Material')

  // The interface is in English and the word is Bengali: the password, on another section.
  await desk.type('Search settings', 'পাসওয়ার্ড')
  await desk.press('Change password')
  await desk.see('Current password')
  await desk.gone('Material')

  await desk.type('Search settings', 'zzqx')
  await desk.see('Nothing matches')
  expect(desk.pageErrors(), 'the page threw on the way').toEqual([])
})

const phone = openApp({ viewport: PHONE })

it('on a phone, a problem picked from the list leads to the setting that answers it', async () => {
  await phone.goto('/settings')
  await phone.see('Library tools')

  await phone.type('Search settings', '')
  await phone.press('Not syncing')
  await phone.press('Grimmory')
  await phone.see('Books, file types, covers and notes from your Grimmory.')
  expect(phone.pageErrors(), 'the page threw on the way').toEqual([])
})

it('an address Settings used to have still opens the screen that replaced it', async () => {
  await phone.goto('/settings/server')
  await phone.see('Grimmory')
  await phone.goto('/profile')
  await phone.see('Change password')
  await phone.goto('/metadata/sources')
  await phone.see('All sources')
  expect(phone.pageErrors(), 'the page threw on the way').toEqual([])
})
