// A reader deletes a performer, a character, a record nothing points at, a film and a quote. Each question says in
// plain words what goes and how to get it back, its button says Delete, and the Undo it promises is there and works.
//
// WHAT THIS GUARDS (issue 161). Questions that spoke of a bin and a "toast" the web page has no screen for; a person
// and a character deleted with no Undo although the question offered one; buttons reading "Confirm"; and a
// "Can be undone" label in pale orange on grey.
//
// SETUP KNOWS POST /movies with its field `title`, POST /movies/{id}/cast with `character` and `actor`, GET of the
// same, POST /people/ensure with `kind` and `name`, POST /boards with `name` and the `id` it answers with (a board opened at
// /quotes/{id}), and POST /quotes with `quote`, `speaker` and `board_id`.
//
// WHAT IT KNOWS OF THE PAGE, the one exception: the colour case reads the computed colour of the words "Can be
// undone" and of the surface behind them. No verb says whether words can be read, and a picture cannot be asserted.
//
// THE MUTATIONS, built and run and put back, each reddening the journey named: a person, a character, the pruned
// records and the films each deleted with no Undo offered (their own journeys); the undo note back to the bin
// sentence (the person); either quote question given no label of its own (the two quote journeys); and the label back to the
// highlight colour (the colour).

import { beforeAll, expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const ACTOR = 'Oriel Thistlewick'
const CHARACTER = 'Ninian Marrowby'
const UNREAD = 'Percival Unread'
const FILM = 'Tallow Harbour Nights'
const LINE = 'The tide keeps its own accounts.'

let board = 0

beforeAll(async () => {
  const film = await app.setup('POST', '/movies', { title: FILM })
  await app.setup('POST', `/movies/${film.id}/cast`, { character: CHARACTER, actor: ACTOR })
  await app.setup('GET', `/movies/${film.id}/cast`)
  await app.setup('POST', '/people/ensure', { kind: 'author', name: UNREAD })
  const { id } = await app.setup('POST', '/boards', { name: 'Harbour sayings' })
  board = id
  await app.setup('POST', '/quotes', { quote: LINE, speaker: 'Halla Thistlewick', board_id: board })
})

async function open(list, search, name) {
  await app.goto('/')
  await app.press('Metadata')
  await app.press(list)
  await app.type(search, name)
  await app.see(name)
}

// The question, as every delete that can be taken back asks it.
async function asksPlainly() {
  await app.see('Can be undone')
  await app.see('Press Undo in the message that follows.')
  await app.gone('the bin')
  await app.gone('toast')
}

it('the label that says a delete can be undone can be read', async () => {
  await open('People', 'Search people in this library', ACTOR)
  await app.press(`Delete ${ACTOR}`)
  await app.see('Can be undone')
  const ratio = await app.page.evaluate(() => {
    const label = [...document.querySelectorAll('body *')].find((el) => !el.children.length && el.textContent.trim().toLowerCase() === 'can be undone')
    const canvas = document.createElement('canvas').getContext('2d', { willReadFrequently: true })
    const rgb = (colour) => {
      canvas.clearRect(0, 0, 1, 1)
      canvas.fillStyle = colour
      canvas.fillRect(0, 0, 1, 1)
      return [...canvas.getImageData(0, 0, 1, 1).data]
    }
    let behind = null
    for (let el = label; el && !behind; el = el.parentElement) {
      const c = rgb(getComputedStyle(el).backgroundColor)
      if (c[3] === 255) behind = c
    }
    const light = (c) => {
      const [r, g, b] = c.slice(0, 3).map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
      return 0.2126 * r + 0.7152 * g + 0.0722 * b
    }
    const [hi, lo] = [light(rgb(getComputedStyle(label).color)), light(behind)].sort((a, b) => b - a)
    return (hi + 0.05) / (lo + 0.05)
  })
  expect(ratio, 'contrast of the label against its card').toBeGreaterThanOrEqual(4.5)
  await app.press('Cancel')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a person deleted comes back with Undo', async () => {
  await open('People', 'Search people in this library', ACTOR)
  await app.press(`Delete ${ACTOR}`)
  await app.see('their name stays in the cast of 1 work')
  await asksPlainly()
  await app.press('Delete')
  await app.see(`${ACTOR} deleted`)
  await app.press('Undo')
  await app.see('Restored')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a character deleted comes back with Undo', async () => {
  await open('Characters', 'Search characters in this library', CHARACTER)
  await app.press(`Delete ${CHARACTER}`)
  await app.see('their name stays in the cast of 1 work')
  await asksPlainly()
  await app.press('Delete')
  await app.see(`${CHARACTER} deleted`)
  await app.press('Undo')
  await app.see('Restored')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a record pruned comes back with Undo', async () => {
  await open('People', 'Search people in this library', UNREAD)
  await app.press('Prune')
  await app.see('Nothing in your library refers to these.')
  await asksPlainly()
  await app.press('Prune')
  await app.gone(UNREAD)
  await app.see('pruned')
  await app.press('Undo')
  await app.see('Restored')
  await app.see(UNREAD)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('films deleted from the console come back with Undo', async () => {
  await app.goto('/')
  await app.press('Metadata')
  await app.press('Works')
  await app.type('Search works and films', FILM)
  await app.press(`Select ${FILM}`)
  await app.press('Delete')
  await app.see('Delete 1 item')
  await app.press('Delete')
  await app.see('deleted 1 item')
  await app.press('Undo')
  await app.see('Restored')
  await app.see(FILM)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a quote deleted from its card comes back with Undo', async () => {
  await app.goto(`/quotes/${board}`)
  await app.see(LINE)
  await app.press('More actions')
  await app.press('Delete')
  await app.see('Delete this quote?')
  await app.gone('Confirm')
  await app.press('Delete')
  await app.gone(LINE)
  await app.press('Undo')
  await app.see(LINE)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})

it('a quote deleted from its search result is asked about the same way', async () => {
  await app.goto('/')
  await app.type('Search everything', 'tide keeps')
  await app.pressKey('Enter')
  await app.press(LINE)
  await app.press('More actions')
  await app.press('Delete')
  await app.see('Can be undone')
  await app.gone('Confirm')
  await app.press('Delete')
  await app.press('Undo')
  await app.see('Restored')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
