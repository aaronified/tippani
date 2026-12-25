// A Bengali reader at 175% text opens a board's Filters on a phone. The sheet's Done button is on the screen
// (#220, W-270).
//
// WHAT WAS WRONG. The footer's controls were held on one line, so Done ran off the right side of the phone.
//
// SETUP KNOWS: PUT /auth/me/preferences with `locale`, `sizeDisplay`, `sizeUi`, `sizeMono` and `sizeHand`,
// POST /boards {name} and POST /quotes {quote, board_id}.
//
// THE MUTATION, built, run and put back: the footer kept to one line, and Done ends past the phone's edge.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('Done on the Filters sheet ends inside the phone', async () => {
  const board = await app.setup('POST', '/boards', { name: 'Harbour' })
  await app.setup('POST', '/quotes', { quote: 'The sea keeps no minutes.', board_id: board.id })
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn', sizeDisplay: 175, sizeUi: 175, sizeMono: 175, sizeHand: 175 })
  await app.goto(`/quotes/${board.id}`)
  await app.press('ফিল্টার')

  const done = await app.edgesOf('হয়ে গেছে')
  expect(done.left, 'Done starts off the screen').toBeGreaterThanOrEqual(0)
  expect(done.right, 'Done runs off the right of the phone').toBeLessThanOrEqual(PHONE.width)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
