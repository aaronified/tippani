// The Filters panel heads each group with a word in the reader's language, and an anthology's switch
// for a screen work's maker says a game's studio is what it shows too.
//
// WHY THIS EXISTS (#210, W-258 and W-259; #212, W-262). The panel printed the field's own name,
// "director" and "studio", in Bengali too, with "filter director" over a long list. The anthology
// switch said "Director" while a game's entry printed its studio under it. And the Bengali anthology
// form called every passage উক্তি, the word for a quote with no book or film behind it.
//
// SETUP KNOWS: `POST /movies` with `title`, `media_type` and `director`, `POST /dialogues` with
// `movie_id` and `quote`, `POST /anthologies` with `title`, `POST /anthologies/{id}/entries` with
// `items` of `kind` and `item_id`, and `PUT /auth/me/preferences` with `locale`.
//
// THE MUTATIONS, each built, run red and put back: the group's heading back to the field's own name
// (the first case); the switch back to the shared "Director" (the second); and the Bengali
// group label back to উক্তি (the third).

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()
const speak = (locale) => app.setup('PUT', '/auth/me/preferences', { locale })
const nothingThrew = () => expect(app.pageErrors(), 'the page threw on the way').toEqual([])

let made = null
const arranged = () => {
  made ??= (async () => {
    // Thirteen directors, one past what a group shows before it gets a box of its own.
    for (let i = 1; i <= 13; i++) {
      const film = await app.setup('POST', '/movies', { title: `Sluice ${i}`, director: `Wendeline Ashgrove ${i}` })
      await app.setup('POST', '/dialogues', { movie_id: film.id, quote: `Sluicegate line ${i}` })
    }
    const game = await app.setup('POST', '/movies', { title: 'Sluice Quest', media_type: 'game', director: 'Ostrander Forge' })
    const line = await app.setup('POST', '/dialogues', { movie_id: game.id, quote: 'Sluicegate line for the game' })
    const anthology = await app.setup('POST', '/anthologies', { title: 'Sluice Songs' })
    await app.setup('POST', `/anthologies/${anthology.id}/entries`, { items: [{ kind: 'screen', item_id: line.id }] })
    return anthology
  })()
  return made
}

it('the Filters panel heads its groups in Bengali for a Bengali reader', async () => {
  await arranged()
  await speak('bn')
  await app.goto('/search')
  await app.type('খোঁজ', 'Sluicegate')
  await app.press('ফিল্টার')
  await app.see('পরিচালক')
  await app.see('স্টুডিও')
  await app.type('পরিচালক ফিল্টার করুন', 'Ashgrove 13')
  await app.see('Wendeline Ashgrove 13')
  nothingThrew()
})

it('an anthology’s switch names the studio beside the director', async () => {
  const anthology = await arranged()
  await speak('en')
  await app.goto(`/anthologies/${anthology.id}`)
  await app.press('Everything this screen can do')
  await app.press('Edit')
  await app.press('Also show about the book or film')
  await app.see('Director or studio')
  nothingThrew()
})

it('the Bengali anthology form calls a passage উদ্ধৃতি', async () => {
  const anthology = await arranged()
  await speak('bn')
  await app.goto(`/anthologies/${anthology.id}`)
  await app.press('এই স্ক্রিনে যা যা করা যায়')
  await app.press('এডিট')
  await app.see('উদ্ধৃতি সম্পর্কে আরও দেখান')
  await app.gone('উক্তি সম্পর্কে')
  nothingThrew()
})
