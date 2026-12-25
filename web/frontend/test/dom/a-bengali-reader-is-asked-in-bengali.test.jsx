// A reader who reads the app in Bengali is asked in Bengali whether a title they already have should
// be filled in or added again, and is told in Bengali what resting on a name shows (#208).
//
// Rendered rather than driven: the question only follows a lookup that reaches an outside supplier,
// and the hover words are the browser's own, which no screen text holds.

import { afterAll, beforeAll, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'

import { applyLocale, ensureBuiltins } from '../../src/i18n.js'
import { DuplicateConfirm } from '../../src/Movies.jsx'
import { PersonChip, PersonName } from '../../src/people.jsx'

beforeAll(async () => {
  await ensureBuiltins()
  applyLocale('bn')
})
afterAll(() => applyLocale('en'))

it('the question about a title already in the library is in Bengali, and names it', () => {
  const { container } = render(
    <DuplicateConfirm confirm={{ cand: { title: 'Lantern Street' }, existing: [] }} onEnrich={() => {}} onAddSeparate={() => {}} onCancel={() => {}} />,
  )
  const asked = container.querySelector('p').textContent
  expect(asked).toContain('“Lantern Street” নামে একটা টাইটেল আপনার আছে।')
  expect(asked).not.toMatch(/You already have/)
})

it('a name and a chip say in Bengali what they open', () => {
  render(
    <>
      <PersonName kind="author" name="Ada Marsh" onOpen={() => {}} />
      <PersonChip kind="actor" name="Orla Quince" sub="Ines Brightwater" onOpen={() => {}} />
    </>,
  )
  expect(screen.getByTitle('Ada Marsh — খুঁটিনাটি')).toBeTruthy()
  expect(screen.getByTitle('Orla Quince — Ines Brightwater — খুঁটিনাটি')).toBeTruthy()
})
