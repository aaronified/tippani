// A Bengali reader with the text at its largest opens Metadata › People on a
// phone, and the page does not slide sideways.
//
// WHY THIS EXISTS (W-248). "Re-verify saved" in Bengali at 175% is one button
// wider than the phone, and it would not wrap: the whole page slid 43px.
//
// THE MUTATION, made red and put back: the `.console-verbs` wrap rules removed.
//
// It knows the words on the screen. Its setup knows `PUT /auth/me/preferences`
// with `locale`, `sizeUi`, `sizeDisplay`, `sizeMono` and `sizeHand`.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('the people console fits the phone in Bengali at 175%', async () => {
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn', sizeUi: 175, sizeDisplay: 175, sizeMono: 175, sizeHand: 175 })
  await app.goto('/metadata/people')
  await app.see('সেভ করাগুলো আবার মিলিয়ে দেখুন')
  expect(await app.sideways(), 'the page slides sideways').toBe(0)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
