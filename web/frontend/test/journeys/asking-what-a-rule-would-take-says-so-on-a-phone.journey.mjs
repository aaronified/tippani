// A reader on a phone changes what goes in an anthology and looks for the way to ask what that would take. The button
// says so in words, and pressing it answers.
//
// WHY THIS EXISTS (W-313). At 390 the button was a magnifier alone.
//
// DECLARED EXCEPTIONS, and what each knows:
//   - SETUP uses the API: POST /anthologies {title}, answering `id`, opened at /anthologies/{id}.
//   - `app.page` MEASURES, because whether a button's words are painted or clipped away to its glyph is paint, which
//     no word of the vocabulary reads: a clipped label is still in the page's text and in the button's name.
//
// THE MUTATION, run red and put back: `keepLabel` off the button: its words are not painted.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp({ viewport: PHONE })

const ASK = 'What would this take?'

// The words of the button as painted: a clipped label sits in a 1px box.
const painted = () => app.page.evaluate((name) => {
  const b = [...document.querySelectorAll('button')].find((x) => x.innerText.trim().toLowerCase() === name.toLowerCase() && x.getBoundingClientRect().width > 0)
  if (!b) return false
  const walker = document.createTreeWalker(b, NodeFilter.SHOW_TEXT)
  let node
  while ((node = walker.nextNode())) if (node.textContent.trim()) return node.parentElement.getBoundingClientRect().width > 8
  return false
}, ASK)

it('on a phone the button that asks what the rule would take says so', async () => {
  const made = await app.setup('POST', '/anthologies', { title: 'Short one' })
  await app.goto(`/anthologies/${made.id}`)
  await app.press('Everything this screen can do')
  await app.press('What goes in it')
  await app.press('Everything in the library')
  await app.see(ASK)
  expect(await painted(), 'down to a magnifier alone').toBe(true)
  await app.press(ASK)
  await app.see('would be added')
  expect(await app.sideways(), 'the page slides sideways').toBe(0)
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
