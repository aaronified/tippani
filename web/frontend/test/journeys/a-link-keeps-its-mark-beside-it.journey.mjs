// A reader on a phone opens Settings, Server. The version is a link with the mark that says it opens elsewhere, and the
// mark is on the version's own line.
//
// WHAT A DOM TEST CANNOT SEE: where a drawing lands. The reset draws every svg as a block, so the mark dropped to a line
// of its own under the word (#157); the words and the link were all there, which is all a DOM test can ask.
//
// Mutation, run before the commit: removing the stylesheet's rule for a glyph typed into a link puts the mark on the
// line below, and `offTheLine` reports it.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('the open mark beside the version number sits on the version number line', async () => {
  await app.goto('/settings/updates')
  await app.see('Check for updates')
  expect(await app.offTheLine('dev')).toEqual([])
})
