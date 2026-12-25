// A Bengali reader reads how to pair a KOReader. The entries to press on the
// device are named as the device shows them.
//
// WHY THIS EXISTS (W-311). The steps named the plugin's menu entries in Bengali.
// The plugin has no Bengali of its own and KOReader has none for these words, so a
// reader looking for them on the device found none.
//
// SETUP KNOWS: `PUT /auth/me/preferences` with `locale`.
//
// THE MUTATION, made red and put back: the two Bengali steps naming the entries in
// Bengali again.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('the Bengali steps name the KOReader menu entries in the words on the device', async () => {
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })
  await app.goto('/settings')
  await app.press('সার্ভার')
  await app.see('তারপর Tippani, তারপর Pair with Tippani')
  await app.see('তারপর Tippani, তারপর Test connection')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
