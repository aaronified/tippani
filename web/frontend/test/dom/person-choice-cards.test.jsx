// What each person on the chooser shows: their picture, their signature, their works under
// a heading that says what the works are, and, for a studio or a publisher, words for a
// company.
//
// DECLARED EXCEPTION, the one every network-faking test here makes: the two addresses the
// screen reads (the names waiting, and one question) and the fields they answer with. A
// picture cannot come through a journey, whose server may not download one.

import { afterEach, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'

let QUESTION

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path) => {
    const ok = (data) => ({ ok: true, status: 200, data })
    if (path === '/people/choices') {
      return ok({ choices: [{ id: 1, name: QUESTION.name, kind: QUESTION.kind, options: QUESTION.options.length, work: null }] })
    }
    if (path === '/people/choices/1') return ok(QUESTION)
    return ok({})
  }),
}))

const { default: ChecksPage } = await import('../../src/ChecksPage.jsx')

afterEach(() => cleanup())

const option = (over) => ({
  id: 1, name: '', born: '', died: '', founded: '', about: '', image: '', signature: '',
  works: [], works_total: 0, sources: [], ...over,
})

const ask = async (name, kind, options) => {
  QUESTION = {
    id: 1, name, kind, state: 'waiting', options, works: [], link_kinds: ['wikipedia', 'wikidata'],
    filled: false, replaces: false,
  }
  render(<ChecksPage onOpenBook={() => {}} onOpenMovie={() => {}} onOpenQuotes={() => {}} />)
  fireEvent.click(await screen.findByRole('tab', { name: /People/ }))
  fireEvent.click(await screen.findByRole('button', { name: new RegExp(name) }))
  await screen.findByRole('radio', { name: 'None of these' })
}

const pictures = () => [...document.images].map((i) => i.getAttribute('src'))

it('shows a candidate’s picture and signature', async () => {
  await ask('Bhagat Singh', 'author', [option({
    name: 'Bhagat Singh', born: '1907', died: '1931', image: 'face.jpg', signature: 'sig.png', sources: ['openlibrary'],
  })])
  expect(pictures().filter((s) => s.endsWith('/face.jpg'))).toHaveLength(1)
  expect(screen.getByRole('img', { name: 'Signature of Bhagat Singh' }).getAttribute('src')).toMatch(/\/sig\.png$/)
})

it.each([
  ['a publisher IGDB knows', 'publisher', ['igdb'], 'Games'],
  ['a publisher only Wikidata knows', 'publisher', ['wikidata'], 'Known for'],
  ['a speaker only TMDB knows', 'speaker', ['tmdb'], 'Known for'],
  ['an author', 'author', ['openlibrary', 'wikidata'], 'Books'],
])('heads the works of %s by what they are', async (_, kind, sources, heading) => {
  await ask('Asha Devi', kind, [option({ name: 'Asha Devi', works: ['First', 'Second'], works_total: 2, sources })])
  expect(screen.getByText(heading)).toBeTruthy()
  for (const other of ['Games', 'Known for', 'Books'].filter((h) => h !== heading)) {
    expect(screen.queryByText(other)).toBeNull()
  }
})

it.each(['studio', 'publisher'])('speaks of a company about a %s', async (kind) => {
  await ask('Monolith', kind, [])
  expect(screen.getByText('No company found by this name.')).toBeTruthy()
  expect(screen.getByLabelText('Or paste its link')).toBeTruthy()
  // The tick arrives with the form inside the surface, a beat after the words.
  expect(await screen.findByRole('button', { name: 'Use this company' })).toBeTruthy()
})

it('speaks of a person about an author', async () => {
  await ask('Asha Devi', 'author', [])
  expect(screen.getByText('Nobody found by this name.')).toBeTruthy()
  // The tick arrives with the form inside the surface, a beat after the words.
  expect(await screen.findByRole('button', { name: 'Use this person' })).toBeTruthy()
})
