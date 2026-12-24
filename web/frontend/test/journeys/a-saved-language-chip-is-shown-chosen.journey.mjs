// A reader who narrowed a search to a language before the spellings of a language were gathered
// into one entry opens the Filters panel and finds that language chosen there.
//
// WHY THIS EXISTS (#195, W-228). The chip is kept on the device. One saved as `bn` went on
// filtering the results while the panel's "Bengali" stood unchosen beside it, so there was no
// pressing it off.
//
// DECLARED EXCEPTION: `app.page` plants the chip an older release saved, under the key the search
// screen keeps its chips in. Nothing on the screen can make one today: typing `language:bn` offers
// Bengali and saves that.
//
// SETUP KNOWS: `POST /quotes` with `quote` and `language`.
//
// THE MUTATION, built, run red and put back: the regrouping of saved chips taken out of the search
// screen.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

it('a language saved under its code is chosen, and comes off, under its name', async () => {
  await app.setup('POST', '/quotes', { quote: 'আলো নিভলে নৌকা ফেরে না।', language: 'bn' })
  await app.setup('POST', '/quotes', { quote: 'নদী নিজের পথ জানে।', language: 'Bengali' })
  await app.setup('POST', '/quotes', { quote: 'The ferry waits for nobody.', language: 'English' })

  await app.goto('/')
  await app.page.evaluate(() => localStorage.setItem('tippani:search:chips', JSON.stringify([{ field: 'language', value: 'bn', label: 'bn' }])))
  await app.goto('/search')
  await app.see('আলো নিভলে')
  await app.press('Filters')
  await expect.poll(() => app.chosen('Bengali'), { message: 'the saved language is not chosen in the panel' }).toBe(true)

  // The chip is now the whole language's, so the line saved as "Bengali" is found with it.
  await app.see('নদী নিজের')
  await app.press('Bengali')
  await app.press('Done')
  await app.gone('Narrow the search')
  await app.gone('আলো নিভলে')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
