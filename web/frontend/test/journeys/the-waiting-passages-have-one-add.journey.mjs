// A reader takes the passages waiting for an anthology, and the sheet has one control that adds them: the tick in its
// head. It is lit from the start, and it says how many it will add.
//
// WHAT WAS WRONG (issue 199, W-234). The sheet had an "Add 3" button under the list as well as the tick, and the tick
// was plain until something was unticked, although pressing it added every ticked passage.
//
// DECLARED EXCEPTION: HOW THE TICK IS DRAWN, AND ONE BOX TICKED BY PLACE. "Lit" is a filled button and the number is a
// badge beside it, neither of which the vocabulary reads; `tick` reads both off the control of the given name on the
// dialog in front, against the theme's accent (`--accent-ui`, the one thing here this file knows about the styling).
// Each box is named by its passage, and one is still unticked by its place in the list, whichever that is.
//
// SETUP KNOWS: POST /books {title,authors}, POST /annotations {book_id,quote,tags}, POST /anthologies {title},
// POST /anthologies/{id}/fill {rule,auto}. The two writes after the fill are what is left waiting.
//
// THE MUTATIONS, built, run and put back, each reddening the case: the button put back under the list (two controls
// named "Add 3"); the tick named "Save" and counting what is unticked, as it was.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

// What the control of this name on the front dialog looks like: filled or not, and the figure beside it.
const tick = (name) => app.page.evaluate((name) => {
  const probe = document.createElement('i')
  probe.style.color = 'var(--accent-ui)'
  document.body.appendChild(probe)
  const accent = getComputedStyle(probe).color
  probe.remove()
  const front = [...document.querySelectorAll('[role="dialog"][aria-modal="true"]')].pop()
  const button = front && [...front.querySelectorAll('button')].find((b) => b.getAttribute('aria-label') === name)
  if (!button) return null
  let slot = button
  while (slot.parentElement !== front && slot.parentElement.querySelectorAll('button').length === 1) slot = slot.parentElement
  return { lit: getComputedStyle(button).backgroundColor === accent, count: slot.innerText.trim() }
}, name)

// Waited for, not read once: the list is drawn first and its form registers the tick a moment after.
const tickIs = (name, look) => expect.poll(() => tick(name), { timeout: 10000 }).toEqual(look)

const boxes = () => app.page.$$('[role="dialog"] input[type="checkbox"]')

it('the tick adds the ticked passages, and says how many', async () => {
  const book = await app.setup('POST', '/books', { title: 'A Book Of Tides', authors: ['A Writer'] })
  const write = (quote) => app.setup('POST', '/annotations', { book_id: book.id, quote, tags: ['harbour'] })
  await write('The first line, taken at once.')
  const made = await app.setup('POST', '/anthologies', { title: 'Harbour lines' })
  await app.setup('POST', `/anthologies/${made.id}/fill`, { rule: 'tag=harbour', auto: true })
  await write('Nobody argues with fog.')
  await write('A rope remembers every knot.')
  await write('The tide keeps its own hours.')

  await app.goto('/anthologies')
  await app.press('Harbour lines')
  await app.press('Add 3 waiting')
  await app.see('The tide keeps its own hours.')
  await tickIs('Add 3', { lit: true, count: '3' })

  // With none ticked a press would still record all three as removed, so the tick stays lit, with no number.
  const pressEach = async () => {
    for (const line of ['Nobody argues with fog.', 'A rope remembers every knot.', 'The tide keeps its own hours.']) {
      await app.press(`Add this passage: ${line}`)
    }
  }
  await pressEach()
  await tickIs('Save', { lit: true, count: '' })
  await pressEach()
  await tickIs('Add 3', { lit: true, count: '3' })

  const [first] = await boxes()
  await first.click()
  await tickIs('Add 2', { lit: true, count: '2' })

  // Pressing by that name refuses if a second control wears it.
  await app.press('Add 2')
  await app.gone('Untick any you do not want')
  await app.see('Removed (1)')
  await app.gone('Add 3 waiting')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
