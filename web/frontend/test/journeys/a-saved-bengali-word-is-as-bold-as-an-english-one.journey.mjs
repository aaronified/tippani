// A reader's saved words, Bengali and English, are drawn in the same weight.
//
// WHY THIS EXISTS (W-279). The word is bold, and only the Bengali face's regular
// and semibold weights were shipped, so the Bengali one read as plain beside the
// English one.
//
// DECLARED EXCEPTION: `app.page` asks Chrome which face it drew each word with.
// How heavy the ink is cannot be read from any word on the screen.
//
// SETUP KNOWS: `POST /saved-words` with `language` and `word`.
//
// THE MUTATION, made red and put back: the 700 weight's import removed from main.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

// faceOf — the PostScript name of the face these words are drawn with.
async function faceOf(word) {
  const cdp = await app.page.createCDPSession()
  try {
    await cdp.send('DOM.enable')
    await cdp.send('CSS.enable')
    await cdp.send('DOM.getDocument', { depth: -1 })
    const { searchId, resultCount } = await cdp.send('DOM.performSearch', { query: word })
    const { nodeIds } = await cdp.send('DOM.getSearchResults', { searchId, fromIndex: 0, toIndex: resultCount })
    for (const nodeId of nodeIds) {
      const { node } = await cdp.send('DOM.describeNode', { nodeId })
      if (node.nodeType !== 3) continue
      const { fonts } = await cdp.send('CSS.getPlatformFontsForNode', { nodeId })
      if (fonts.length) return fonts[0].postScriptName
    }
    return ''
  } finally {
    await cdp.detach()
  }
}

it('the Bengali word is drawn bold, as the English one is', async () => {
  await app.setup('POST', '/saved-words', { language: 'bn', word: 'গোধূলি' })
  await app.setup('POST', '/saved-words', { language: 'en', word: 'peregrination' })
  await app.goto('/settings')
  await app.press('Language and font')
  await app.see('গোধূলি')
  await app.page.evaluate(() => document.fonts.ready.then(() => true))
  expect(await faceOf('peregrination'), 'the English word is not bold').toMatch(/Bold$/)
  expect(await faceOf('গোধূলি'), 'the Bengali word is drawn lighter than the English one').toMatch(/-Bold$/)
  expect(app.pageErrors(), 'the page threw while the reader was looking at it').toEqual([])
})
