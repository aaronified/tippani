// A reader who reads the app in Bengali finds a proverb's language named in
// Bengali: "বাংলা প্রবাদ", "হিন্দি প্রবাদ".
//
// WHY THIS EXISTS. The card printed the language as it was stored, so it read
// "BENGALI প্রবাদ", an English word in the middle of a Bengali line (W-142). The
// stored name is data and stays; what the card prints follows the reader.
//
// THE MUTATION, made red and put back: the attribution printing the stored name
// again (`languageLabel` taken out of the proverb line).
//
// Its setup knows `POST /boards` with `name` and `kind`, `POST /quotes` with
// `quote`, `kind`, `language` and `board_id`, and `PUT /auth/me/preferences`
// with `locale`: the world it asserts over is a board of two proverbs and a
// reader who reads Bengali.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('a proverb card names its language in the language the reader reads', async () => {
  await app.setup('POST', '/boards', { name: 'প্রবাদমালা', kind: 'proverb' })
  const board = (await app.setup('GET', '/boards')).boards.find((b) => b.name === 'প্রবাদমালা')
  await app.setup('POST', '/quotes', { quote: 'অতি সন্ন্যাসীতে গাজন নষ্ট।', kind: 'proverb', language: 'Bengali', board_id: board.id })
  await app.setup('POST', '/quotes', { quote: 'जैसा देश वैसा भेष।', kind: 'proverb', language: 'Hindi', board_id: board.id })
  await app.setup('PUT', '/auth/me/preferences', { locale: 'bn' })

  await app.goto(`/quotes/${board.id}`)
  await app.see('অতি সন্ন্যাসীতে গাজন নষ্ট।')
  await app.see('বাংলা প্রবাদ')
  await app.see('হিন্দি প্রবাদ')
  await app.gone('Bengali')
  await app.gone('Hindi')
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
