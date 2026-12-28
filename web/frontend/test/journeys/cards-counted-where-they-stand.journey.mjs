// A section's cards are numbered by where they stand, on Settings and Metadata
// alike, and a card alone on its screen carries no number.
//
// THE ASK: "equalise. metadata and settings cards shall be similar." Settings
// numbered some cards and not others with hand-typed ordinals ("4 ·" on a screen
// of three), and Metadata's cards wore a different heading altogether. The owner
// chose one head for both: the mono label, numbered by position when a section
// holds two or more cards.
//
// WHY BOTH SCREENS AND A LONE CARD. The number is the section's to give — it is
// counted from the screen, not typed by the card — so what has to be shown is that
// it counts on Settings, that Metadata's Sources are not counted, and that it
// stays silent where there is nothing to count.
//
// THE MUTATIONS: make the counter write nothing and the first test fails on
// "1 · Updates"; drop the one-card rule (number whenever there is a card) and the
// third fails on "1 · Speaker & character remap"; put the number back on "All sources" and
// the second fails.
//
// The Theme section draws a single card (its rows are ruled, not boxed), so it
// is no longer a place a count can be seen. Metadata › Sources is left out of the
// count on purpose (#162): one long list and a footnote to it.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('Settings counts its cards in order', async () => {
  await app.goto('/settings/updates')
  await app.see('1 · Updates')
  await app.see('2 · Server log')
  await app.goto('/settings/connections')
  await app.see('3 · KOReader')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('Metadata’s sources are one list, and nothing numbers it', async () => {
  await app.goto('/metadata/sources')
  await app.see('All sources')
  await app.see('Multi-author credits')
  await app.gone('· All sources')
  await app.gone('· Multi-author credits')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a card alone on its screen has no number', async () => {
  await app.goto('/metadata/characters')
  await app.see('Speaker & character remap')
  await app.gone('1 · Speaker & character remap')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
