// A Bengali reader with the text at its largest opens Metadata › People on a
// phone, and the search box is wide enough to read what is typed in it.
//
// WHY THIS EXISTS (W-294). The box shared a line with two choosers that took
// nearly all of it, and was squeezed to a sliver at the edge.
//
// THE MUTATION, made red and put back: the `.console-filters:has(> input)` rules
// removed.
//
// It knows the words on the screen. Its setup knows `PUT /auth/me/preferences`
// with `locale`, `sizeUi`, `sizeDisplay`, `sizeMono` and `sizeHand`.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('the people console’s search box has more than half the phone', async () => {
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn', sizeUi: 175, sizeDisplay: 175, sizeMono: 175, sizeHand: 175 })
  await app.goto('/metadata/people')
  await app.see('সেভ করাগুলো আবার মিলিয়ে দেখুন')
  const box = await app.edgesOf('খুঁজুন…', { fill: true })
  expect(box.right - box.left, 'the search box is a sliver').toBeGreaterThan(PHONE.width / 2)
  expect(box.right, 'the search box runs off the phone').toBeLessThanOrEqual(PHONE.width)
  expect(await app.sideways(), 'the page slides sideways').toBe(0)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
