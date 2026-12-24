// THE VOCABULARY'S OWN GUARANTEES, CHECKED.
//
// DECLARED EXCEPTION: this file knows about the HARNESS — that `press` exists and
// what it promises. It knows nothing about the app that any other journey does not.
// It is here because the vocabulary's value is entirely in its guarantees, and a
// guarantee nothing checks is a comment. If `press` quietly started taking the
// first of several matches, every journey in this directory would still be green
// and several would have become coin tosses — which is the failure the whole tier
// exists to end, reappearing one level down.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

const shortWait = { timeout: 2000 }

// EVERY BLOCK ENDS THE SAME WAY, and it did not until the critic said so. These
// four presses and types drive the real app, so a screen that throws on mount
// while still LOOKING right would pass all four — React keeps the last good
// render around the error. The vocabulary's guarantees are worth nothing over a
// page that is on fire.
const nothingThrew = () =>
  expect(app.pageErrors(), 'the page threw while the vocabulary was being checked').toEqual([])


it('refuses to press when several things share the name, rather than guessing', async () => {
  await app.goto('/')

  // The wordmark is drawn twice on every screen (the top bar and the drawer), so
  // which one a journey meant is not knowable, and the only honest answer is to
  // refuse and say so. Home is a bare start page now, with no card to repeat.
  await expect(app.press('tippani', shortWait)).rejects.toThrow(/are named exactly "tippani"/)

  // AND THE ERROR NAMES THEM, because "ambiguous" without the list sends somebody
  // to read the markup, which is the thing a journey is not supposed to do.
  await expect(app.press('tippani', shortWait)).rejects.toThrow(/They are: /)

  nothingThrew()
})

// A CONTROL WITH SOMETHING DRAWN OVER IT IS NOT PRESSED THROUGH. Before this,
// the phone's dock sat over a Settings door at y=744 and the click landed on the
// dock — the journey went red on the wrong screen, and one with a weaker
// assertion after it would have gone green on it. The cover here is laid over the
// page from setup, the one place in this directory that touches the DOM, because
// no screen of the app covers a control on purpose and a guarantee needs a case.
it('refuses to press a control something else is drawn over', async () => {
  await app.goto('/')
  await app.see('Library')
  await app.page.evaluate(() => {
    const cover = document.createElement('div')
    cover.setAttribute('aria-label', 'a sheet laid over everything')
    cover.style.cssText = 'position:fixed;inset:0;z-index:2147483647'
    document.body.append(cover)
  })
  await expect(app.press('Library', shortWait)).rejects.toThrow(/drawn over it — "a sheet laid over everything"/)

  nothingThrew()
})

it('says what IS pressable when the name matches nothing', async () => {
  await app.goto('/')
  const err = await app.press('Absolutely Not A Control', shortWait).catch((e) => e)
  expect(err.message).toMatch(/nothing a person could press is named/)
  // The list is the useful half: it is how somebody finds the name they meant.
  expect(err.message).toMatch(/What is there: .*button/)

  nothingThrew()
})

// A FILE HANDED TO A NAME NOTHING CARRIES SAYS SO. Where no file input carries
// the name, `upload` presses the button of that name and answers the chooser it
// opens, and a name nothing carries has to fail in press's words: the chooser's
// own timeout says only that no chooser opened, which reads like a broken app.
it('says nothing carries a name it was asked to hand a file to', async () => {
  await app.goto('/')
  await app.see('Library')
  await expect(app.upload('A door nothing has', '/dev/null', shortWait))
    .rejects.toThrow(/nothing a person could press is named "A door nothing has"/)

  nothingThrew()
})

it('takes the whole name when a shorter one would be ambiguous', async () => {
  await app.goto('/')
  // "Library 22 | 13" and "Home" are both reachable; the prefix picks the one nav
  // item, and nothing else on the screen starts with "Library".
  await app.press('Library')
  await app.see('The Idiot')

  nothingThrew()
})

it('types the way a person types, so the app notices', async () => {
  await app.goto('/')

  // ASSIGNING .value WOULD PASS A WEAKER TEST AND CHANGE NOTHING. React keeps its
  // own state; a box set from script fires no events, so the DOM and the screen
  // disagree and the app never searches. Reading the value back is not enough to
  // catch that — what catches it is that the app ACTS on what was typed.
  await app.type('Search everything', 'Dostoyevsky')
  expect(await app.valueOf('Search everything')).toBe('Dostoyevsky')

  // AND THE SEARCH IS SUBMIT-ON-ENTER, which this test assumed away in its first
  // draft: it typed and then looked for results that never came, because nothing
  // had been asked yet. Pressing Enter is what a person does, and it is why the
  // vocabulary has a key verb at all.
  await app.pressKey('Enter')
  await app.see('The Idiot')

  // And the box can be emptied again: the search screen's own, the only one there.
  await app.type('Search', '')
  expect(await app.valueOf('Search')).toBe('')

  nothingThrew()
})

// `chosen` REPORTS A STATE, AND ITS THIRD ANSWER IS THE ONE THAT MATTERS. A
// control that announces nothing about itself gets `null`, not `false` — "this is
// not a toggle" and "this toggle is off" are different facts, and collapsing them
// would let a journey assert `false` against a plain button and pass while proving
// nothing about a control that never had a state to report.
it('reports a control that says nothing about itself as null, not as off', async () => {
  await app.goto('/')
  await app.press('Settings')
  await app.press('Theme')
  // A swatch is a real toggle and answers true or false. They sit behind the
  // ground's own door now, which the row's sub-line has always described.
  await app.press('The light ground')
  expect(await app.chosen('Cream')).toBe(true)
  expect(await app.chosen('Sepia')).toBe(false)
  await app.press('Hide the options')
  // The section rail's rows are tabs, and a tab announces itself the same way.
  expect(await app.chosen('Theme')).toBe(true)
  // A one-shot verb is not a toggle and must not pretend to be one. Choosing a
  // language is a verb with nowhere to be on or off, and it lives on the next
  // section along. (The language table it opened was cut from the web app, and
  // the button that replaced it draws the same way; what this asserts about
  // `chosen` is unchanged.)
  await app.press('Language and font')
  expect(await app.chosen('Choose a language')).toBe(null)
})

// `choose` REFUSES AN OPTION THAT IS NOT OFFERED, rather than leaving the list on
// whatever it was showing. A silent no-op here is the worst failure this verb can
// have: the journey goes on asserting against the unfiltered screen, and passes.
//
// AND IT NAMES WHAT IS THERE, for the reason `press` does — "no such option"
// without the list sends somebody to read the markup.
it('refuses an option a list does not offer, and says what it does offer', async () => {
  await app.goto('/')
  await app.press('Metadata')
  await app.press('Works')

  // `Type` RATHER THAN THE GAP FILTER, which was here until the gap filter became
  // a row of pills. What this case is about is the VERB, so it needs any real list
  // of options on a screen the harness can reach — and the one beside where the
  // gap chooser used to be is the closest thing to what it was testing.
  await expect(app.choose('Type', 'no publisher', shortWait))
    .rejects.toThrow(/offers no option named "no publisher"/)
  await expect(app.choose('Type', 'no publisher', shortWait))
    .rejects.toThrow(/What it offers: /)

  // AND IT IS A LIST OF OPTIONS OR IT IS NOTHING. A text box is fillable too, and
  // choosing from one is a request the harness cannot honour — so it says which
  // kind of control it found rather than quietly doing nothing to it.
  await expect(app.choose('Search works and films', 'anything', shortWait))
    .rejects.toThrow(/is not a list of options/)

  nothingThrew()
})

// THE TWO MEASUREMENTS OF HOW WORDS ARE DRAWN. The words are laid on the page
// from setup, as the cover above is: the guarantee needs a fold and a push that
// are certain, whatever the app's screens do today.
it('counts the lines words are folded onto, and the push between their letters', async () => {
  await app.goto('/')
  await app.page.evaluate(() => {
    const narrow = document.createElement('p')
    narrow.style.cssText = 'width:6ch;letter-spacing:4px;position:fixed;top:0;left:0;z-index:9999'
    narrow.textContent = 'kettle drum'
    const wide = document.createElement('p')
    wide.style.cssText = 'white-space:nowrap;letter-spacing:normal;position:fixed;bottom:0;left:0;z-index:9999'
    wide.textContent = 'lantern glass'
    document.body.append(narrow, wide)
  })

  expect(await app.linesOf('kettle drum')).toBe(2)
  expect(await app.linesOf('lantern glass')).toBe(1)
  expect(await app.letterGap('kettle drum')).toBe(4)
  expect(await app.letterGap('lantern glass')).toBe(0)
  await expect(app.linesOf('nowhere on any screen')).rejects.toThrow(/nothing on this screen says/)

  nothingThrew()
})

it('says where a control begins and ends across the screen', async () => {
  await app.goto('/')
  await app.page.evaluate(() => {
    const b = document.createElement('button')
    b.textContent = 'thimble'
    b.style.cssText = 'position:fixed;left:30px;top:0;width:120px;z-index:9999'
    document.body.append(b)
  })

  expect(await app.edgesOf('thimble')).toEqual({ left: 30, right: 150 })

  nothingThrew()
})
