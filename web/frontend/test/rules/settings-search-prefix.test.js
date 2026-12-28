// EVERY SETTINGS CARD CAN BE FOUND BY SEARCHING SETTINGS.
//
// THE DEFECT THIS EXISTS FOR IS A SILENT DISAPPEARANCE: a card added to Settings
// that no search can lead to, so a reader who searches for it is told there is no
// such thing. The words are matched by the server (settings_search.go) and answered
// as ids; a card is findable when a row of SETTINGS_ENTRIES stands in it, answers
// to an id the server has words for, and names the section the card is drawn in.
//
// This file used to guard a map of i18n prefixes the client searched by. The search
// moved to the server and the map went with it; the promise is the same one.
//
// A SCANNER RATHER THAN A RENDER TEST, because the claim is about every card
// including the ones a given account never draws: updates and the server's own are
// admin-only, so a render as an ordinary reader would pass while they were
// unfindable. It reads source text, which is this directory's declared exception.
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'

const SRC = process.env.TIPPANI_SRC || join(process.cwd(), 'src')
const read = (path) => readFileSync(join(SRC, path), 'utf8')
const screen = read('Settings.jsx')
const words = (list) => [...list.matchAll(/'([^']+)'/g)].map((m) => m[1])

const cards = words((screen.match(/export const SETTINGS_CARDS = \[([^\]]*)\]/) || [, ''])[1])
const sectionBlock = (screen.match(/export const SECTION_CARDS = \{([\s\S]*?)\n\}/) || [, ''])[1]
const sectionOf = Object.fromEntries(
  [...sectionBlock.matchAll(/^\s*(\w+): \[([^\]]*)\]/gm)].flatMap((m) => words(m[2]).map((card) => [card, m[1]])),
)
const entries = [...read('settingsFind.jsx').matchAll(/\{ key: '(\w+)', card: '(\w+)', ids: \[([^\]]*)\], section: '(\w+)'/g)]
  .map((m) => ({ key: m[1], card: m[2], ids: words(m[3]), section: m[4] }))
const known = Object.keys(JSON.parse(read('../../../internal/httpapi/settings_synonyms.json')))

describe('searching Settings', () => {
  it('found both lists at all, so this file cannot pass by finding nothing', () => {
    expect(cards.length, 'SETTINGS_CARDS did not parse; the scan is broken').toBeGreaterThan(1)
    expect(entries.length, 'SETTINGS_ENTRIES did not parse; the scan is broken').toBeGreaterThan(1)
  })

  it('can reach every registered card', () => {
    const unreachable = cards.filter((card) => !entries.some((e) => e.card === card && e.ids.some((id) => known.includes(id))))
    expect(unreachable, 'these cards are registered and no search result leads to them').toEqual([])
  })

  it('has no row for a card that is not registered, or in a section that does not draw it', () => {
    const stray = entries.filter((e) => !cards.includes(e.card) || sectionOf[e.card] !== e.section)
    expect(stray.map((e) => e.key), 'these rows lead somewhere their card is not').toEqual([])
  })

  it('names only ids the server has words for', () => {
    const unknown = entries.flatMap((e) => e.ids).filter((id) => !known.includes(id))
    expect(unknown).toEqual([])
  })
})
