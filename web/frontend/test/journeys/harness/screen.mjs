// THE WHOLE VOCABULARY A JOURNEY GETS: see, gone, press, hold, type, valueOf,
// chosen, onScreen, and the measurements a person makes by looking (sideways,
// splitWords, linesOf, letterGap, textSize, edgesOf, offTheLine).
//
// IT IS DELIBERATELY SMALL, and what it leaves out is the point. There is no
// `click('.tp-filter-chip')`, no `$('[data-testid=…]')`, no `evaluate(() =>
// store.getState())`. A journey that could reach those would start using them the
// first time a name was awkward to find, and then it would be reading the code
// again with extra steps.
//
// EVERY CONTROL IS FOUND BY ITS ACCESSIBLE NAME, COMPUTED BY CHROME. Not by a
// name this file works out from aria-label-or-innerText-or-placeholder: a first
// draft did exactly that, and a hand-rolled name computation that disagrees with
// the browser's is two answers to one question, which is the defect this repo
// keeps writing about. `page.accessibility.snapshot()` is the browser's own
// answer, and it is the same answer a screen reader gets.
//
// THAT HAS A SECOND EFFECT WORTH HAVING ON PURPOSE: a control with no accessible
// name is unreachable from here, so a journey cannot be written for it until it
// has one. A suite that can only touch what a screen reader can touch is a suite
// that keeps the app reachable.
//
// EXACT, THEN PREFIX, THEN CONTAINS — AND AMBIGUITY IS AN ERROR, NEVER A GUESS.
// This app's navigation is named "Library 22 | 13", counts and all, so a journey
// that had to spell the count would break every time the fixture changed; prefix
// matching is what lets it say `press('Library')`. But "Copy" appears on every
// card on Home, and a matcher that took the first of those would press whichever
// the markup happened to put first — a coin toss that looks like a passing test.
// So more than one match is a failure that lists them and asks the journey to say
// which.
//
// FAILURES PRINT THE SCREEN AND WHAT WAS ON IT. Half the value of this tier is
// that a red journey says what the reader was looking at; "expected to find a
// button named Save" on its own sends somebody to the wrong file.

import { oneTreePerLook } from '../../../../../scripts/screenshots/capture.mjs'

const DEFAULT_TIMEOUT = 15000

// What a person can press. Roles, not tag names, because the role is what the
// app promises and what a reader navigates by.
// Chrome calls a <summary>, the word that opens a fold, a DisclosureTriangle.
const PRESSABLE = ['button', 'link', 'tab', 'menuitem', 'menuitemcheckbox', 'menuitemradio', 'option', 'checkbox', 'radio', 'switch', 'DisclosureTriangle']
// What a person can type in or choose from.
const FILLABLE = ['textbox', 'searchbox', 'combobox', 'spinbutton', 'listbox', 'slider']

const CSS_FOR = {
  // NATIVE CHECKBOXES AND RADIOS BY TAG, not only by an explicit role attribute:
  // <input type=checkbox> has the implicit role and carries no role=, so a list of
  // them was invisible here while the accessibility tree named every one.
  press: 'button, a[href], summary, input[type="submit"], input[type="button"], input[type="checkbox"], input[type="radio"], [role="button"], [role="link"], [role="tab"], [role="menuitem"], [role="menuitemcheckbox"], [role="menuitemradio"], [role="option"], [role="checkbox"], [role="radio"], [role="switch"]',
  fill: 'input, textarea, select, [role="textbox"], [role="searchbox"], [role="combobox"], [role="spinbutton"], [role="listbox"], [role="slider"]',
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

export function screenVerbs(getPage) {
  const page = () => {
    const p = getPage()
    if (!p) throw new Error("there is no page yet — openApp()'s beforeAll has not run")
    return p
  }

  const onScreen = () => page().evaluate(() => document.body.innerText)

  // WAITING, NOT LOOKING ONCE. Everything here is asynchronous — a press starts a
  // fetch, the fetch redraws a list — so this polls until the words arrive or the
  // clock runs out. An assertion that reads the screen once is an assertion about
  // how fast the machine was.
  //
  // CASE IS NOT PART OF WHAT A SCREEN SAYS, for the same reason `pick` folds it
  // and with a second proof. `innerText` reports text as RENDERED, so a CSS
  // `text-transform: uppercase` reaches it: `.mono-label` carries that rule, so
  // the practice card's question — `quiz.question.flip.stem`, written "Where is
  // this from?" — arrives here as "WHERE IS THIS FROM?". A journey asserting the
  // sentence the app's own locale file spells got "it never appeared", printed a
  // screen dump with the words plainly on it, and read as a missing screen.
  //
  // So both verbs fold, and the pair stays honest: `gone` folding too means a
  // word that comes back SHOUTING is still a word that came back.
  const fold = (s) => s.toLowerCase()

  // `uncut` also asks that every place saying the words draws all of them: `innerText`
  // reports a name an ellipsis has cut as though the whole of it were there.
  async function see(text, { timeout = DEFAULT_TIMEOUT, uncut = false } = {}) {
    try {
      await page().waitForFunction((t, uncut) => {
        if (!document.body.innerText.toLowerCase().includes(t)) return false
        if (!uncut) return true
        const holding = [...document.querySelectorAll('body *')].filter((el) => {
          const r = el.getBoundingClientRect()
          return r.width > 0 && r.height > 0 && (el.innerText || '').toLowerCase().includes(t)
        })
        const smallest = holding.filter((el) => !holding.some((o) => o !== el && el.contains(o)))
        // An inline box has no client width and cannot cut what it holds.
        return smallest.every((el) => el.clientWidth === 0 || el.scrollWidth <= el.clientWidth)
      }, { timeout }, fold(text), uncut)
    } catch {
      throw new Error(`waited ${timeout}ms for "${text}"${uncut ? ', drawn whole,' : ''} and it never appeared.\n\nThe screen said:\n\n${await onScreen()}`)
    }
  }

  async function gone(text, { timeout = DEFAULT_TIMEOUT } = {}) {
    try {
      await page().waitForFunction((t) => !document.body.innerText.toLowerCase().includes(t), { timeout }, fold(text))
    } catch {
      throw new Error(`waited ${timeout}ms for "${text}" to go and it is still there.\n\nThe screen said:\n\n${await onScreen()}`)
    }
  }

  // A MODAL TAKES THE SCREEN, so a verb that acts on a control may only see what
  // is inside it. This is ARIA's own rule, not a convenience: `aria-modal="true"`
  // says everything outside the dialog is removed from the accessibility tree,
  // and the app puts it on every dialog it draws. It is also what a reader
  // experiences — a scrim over the rest, and nothing behind it answers a click.
  //
  // WITHOUT THIS, "Export" IS AMBIGUOUS AND A JOURNEY CANNOT SAY WHICH. Pressing
  // Export on a board opens a confirm dialog whose own button is also "Export";
  // both matched, `press` refused as it should, and the only ways out were to
  // name a class or to guess. A reader has no such problem: there is one Export
  // in front of them. The innermost open dialog is the screen.
  //
  // `see` DELIBERATELY DOES NOT SCOPE. A scrim dims what is behind it, it does
  // not delete it — the reader can still read the list the dialog is asking
  // about, and a journey checking they can is asking a fair question.
  //
  // AND THE SURFACE IS THE INNERMOST ONE, NOT SIMPLY THE DIALOG — because a menu
  // the dialog itself opened does not live inside it. THE PORTAL TRAP, which this
  // repo has already paid for once: `TokenInput`'s own blur handler carries a
  // comment about it ("the menu is no longer a descendant of boxRef"). Scoping to
  // the dialog alone made the bulk editor's field chooser unreachable — its
  // listbox is `createPortal`'d to `<body>`, so "Season" sat outside the dialog
  // that had opened it and `press` reported that nothing on the screen was named
  // Season, over a menu with Season plainly in it.
  //
  // So the stack is read top down: an open menu sits ON a dialog, a dialog sits on
  // the page, and whichever is innermost is what the reader is answering.
  //
  // ONE FUNCTION, BOTH CALLERS — the repo's rule about two things that look the
  // same. `upload` asks the same question `candidates` does and must get the same
  // answer, or a file picker inside a dialog would be found by a different set of
  // rules from the button beside it.
  async function surface() {
    // Last in document order, because that is the one drawn on top.
    // An alertdialog is a dialog that interrupts: the app's questions about destroying something are drawn as one.
    for (const sel of ['[role="listbox"], [role="menu"]', '[role="dialog"][aria-modal="true"], [role="alertdialog"][aria-modal="true"]']) {
      const found = await page().$$(sel)
      let top = null
      for (const el of found) {
        if (await el.isVisible().catch(() => false)) {
          if (top) await top.dispose()
          top = el
        } else await el.dispose()
      }
      if (top) return top
    }
    return null
  }

  async function within(selector) {
    const root = await surface()
    const handles = root ? await root.$$(selector) : await page().$$(selector)
    if (root) await root.dispose()
    return handles
  }

  // candidates — every visible thing of this kind, each paired with the name
  // Chrome computes for it, from one accessibility tree per look
  // (oneTreePerLook in capture.mjs says why that matters and how it is done).
  async function candidates(kind) {
    const handles = await within(CSS_FOR[kind])
    const roles = kind === 'press' ? PRESSABLE : FILLABLE
    const out = []
    await oneTreePerLook(page(), async (snapshot) => {
      for (const h of handles) {
        if (!(await h.isVisible().catch(() => false))) { await h.dispose(); continue }
        const snap = await snapshot(h).catch(() => null)
        if (!snap || !snap.name || !roles.includes(snap.role)) { await h.dispose(); continue }
        out.push({ handle: h, name: snap.name, role: snap.role })
      }
    })
    return out
  }

  // CASE IS NOT PART OF A NAME, and finding that out cost a journey. This app
  // styles its field labels in capitals, and the capitals reach the accessible
  // name: the quote box is named "QUOTE", the note box "NOTE" — while the one
  // beside them is "Chapter name" and another is "Tags". A journey that typed into
  // 'Quote' got "nothing a person could type in is named Quote", which reads like
  // a missing control and is a missing shift key. Worse, it read like an
  // ACCESSIBILITY DEFECT: I recorded in a commit that the field appeared to carry
  // no accessible name at all, and that was false.
  //
  // A person looking for the Quote box and a screen shouting QUOTE mean the same
  // thing, and ambiguity is still an error rather than a guess — so folding case
  // costs nothing and removes a whole class of unreadable failure.
  function pick(found, want, kind) {
    const w = fold(want)
    const tiers = [
      ['named exactly', found.filter((c) => fold(c.name) === w)],
      ['whose name starts with', found.filter((c) => fold(c.name).startsWith(w))],
      ['whose name contains', found.filter((c) => fold(c.name).includes(w))],
    ]
    for (const [how, hits] of tiers) {
      if (hits.length === 1) return { hit: hits[0] }
      if (hits.length > 1) {
        return {
          error: `${hits.length} things a person could ${kind === 'press' ? 'press' : 'type in'} are ${how} "${want}", ` +
            `so this journey would be pressing whichever one the markup happened to put first.\n` +
            `They are: ${hits.map((c) => JSON.stringify(c.name)).join(', ')}\n` +
            'Say which one by giving more of its name.',
        }
      }
    }
    return {
      error: `nothing a person could ${kind === 'press' ? 'press' : 'type in'} is named "${want}".\n` +
        `What is there: ${found.length ? found.map((c) => `${c.role} ${JSON.stringify(c.name)}`).join(', ') : '(nothing)'}`,
    }
  }

  // find — polls, because a control that is about to render is not a control that
  // is missing, and the difference is a few hundred milliseconds.
  async function find(kind, want, { timeout = DEFAULT_TIMEOUT } = {}) {
    const deadline = Date.now() + timeout
    let last = 'nothing was looked at'
    for (;;) {
      const found = await candidates(kind)
      const { hit, error } = pick(found, want, kind)
      if (hit) {
        await Promise.all(found.filter((c) => c !== hit).map((c) => c.handle.dispose()))
        return hit.handle
      }
      last = error
      await Promise.all(found.map((c) => c.handle.dispose()))
      if (Date.now() > deadline) break
      await sleep(150)
    }
    throw new Error(`${last}\n\nThe screen said:\n\n${await onScreen()}`)
  }

  // pressAll — TICK EVERY ONE OF THEM. A list of rows gives every row's checkbox
  // the SAME accessible name ("Select this line", six times), and `press` refuses
  // that on purpose: for two buttons sharing a name, picking one is a coin toss.
  //
  // BUT "TICK EVERY LINE" IS A REAL THING A PERSON DOES, and it is unambiguous in
  // a way "press the Copy button" is not — the intent names the whole set rather
  // than one of it. So it gets its own verb instead of an escape hatch into
  // page.$$, and a journey that means one row still cannot express it, which is
  // right: that journey should say which row by naming more of it.
  //
  // Returns how many it pressed, so a journey can assert it found what it expected
  // rather than silently pressing nothing — an empty list is a passing no-op, and
  // that is the vacuous shape this whole tier exists to end.
  async function pressAll(name, { timeout = DEFAULT_TIMEOUT } = {}) {
    const deadline = Date.now() + timeout
    for (;;) {
      const found = await candidates('press')
      const hits = found.filter((c) => fold(c.name) === fold(name))
      if (hits.length) {
        for (const h of hits) {
          await reach(h.handle)
          await h.handle.click()
        }
        await Promise.all(found.map((c) => c.handle.dispose()))
        return hits.length
      }
      await Promise.all(found.map((c) => c.handle.dispose()))
      if (Date.now() > deadline) {
        throw new Error(`nothing a person could press is named "${name}", so there was nothing to tick.` +
          `\n\nThe screen said:\n\n${await onScreen()}`)
      }
      await sleep(150)
    }
  }

  // upload — HAND THE APP A FILE, the way a reader hands it one through the
  // picker their platform draws. A file chooser is the operating system's window,
  // not the page's, so the choosing itself is never pressed: where a file input
  // carries the name, Puppeteer's `uploadFile` hands it the file; where a button
  // carries it (`useFilePick`, below), the button is pressed and the chooser it
  // opens is answered. Asking for a name neither carries fails on the second
  // branch, with `press`'s "nothing a person could press" message.
  //
  // IT LOOKS PAST `candidates`, AND THAT IS DELIBERATE. The app's own picker
  // (`FilePick` in ui.jsx) keeps its `input[type=file]` `sr-only` — in the tree,
  // focusable, off screen — precisely so a keyboard can reach it, and the
  // visibility filter every other verb uses would throw it away. So this asks
  // for file inputs by tag and matches on the `aria-label` the primitive puts on
  // every one of them, which is the same name a screen reader announces.
  async function upload(name, filePath, { timeout = DEFAULT_TIMEOUT } = {}) {
    const inputs = await within('input[type="file"]')
    const named = []
    for (const h of inputs) {
      // CHROME'S NAME, NOT THE `aria-label` ATTRIBUTE — the same computation every
      // other verb here uses, and the reason is the app's own picker. `FilePick`
      // draws a <label> that IS the button with the input inside it, so most of
      // its inputs carry NO aria-label at all: the name comes from the label's
      // own text, exactly as a screen reader would read it. Asking for the
      // attribute found nothing on the import picker and would have read as a
      // missing control, or worse as an accessibility defect in the app.
      const snap = await page().accessibility.snapshot({ root: h }).catch(() => null)
      if (snap?.name) named.push({ handle: h, name: snap.name })
      else await h.dispose()
    }
    // A BUTTON THAT OPENS THE CHOOSER, where no input carries the name. `useFilePick`
    // (ui.jsx) keeps its input `hidden` and out of the accessibility tree, because the
    // caller's own button is the control, so the name to ask for is the button's —
    // and pressing it and answering the chooser is what the reader does.
    if (!named.some((c) => fold(c.name).includes(fold(name)))) {
      await Promise.all(named.map((c) => c.handle.dispose()))
      // The waiter is armed before the press, because the chooser opens during it;
      // the press is awaited first, so a name nothing carries fails with press's own
      // words rather than with the chooser's timeout, which says nothing about why.
      const chooser = page().waitForFileChooser({ timeout })
      chooser.catch(() => {})
      await press(name, { timeout })
      await (await chooser).accept([filePath])
      return
    }
    const { hit, error } = pick(named, name, 'hand a file to')
    if (error) {
      await Promise.all(named.map((c) => c.handle.dispose()))
      throw new Error(`${error}\n\nThe screen said:\n\n${await onScreen()}`)
    }
    await hit.handle.uploadFile(filePath)
    await Promise.all(named.map((c) => c.handle.dispose()))
  }

  // reach — SCROLL A CONTROL CLEAR OF WHATEVER IS DRAWN OVER IT, then press.
  // Puppeteer's own scroll only asks whether the box is inside the viewport, and
  // the phone's dock is inside the viewport too: a door at y=744 of 844 counted as
  // "in view" while the dock's accent key sat over its middle, so the click went
  // to the dock and the journey reported the wrong screen. A thumb scrolls the
  // thing it wants into the open first, so this centres it, and if something is
  // STILL on top of it — a screen that cannot scroll its last row out from under
  // a fixed bar — that is the app's defect and it is named rather than pressed.
  async function reach(el) {
    const cover = await el.evaluate((node) => {
      node.scrollIntoView({ block: 'center', inline: 'nearest' })
      const r = node.getBoundingClientRect()
      const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
      if (!top || node === top || node.contains(top) || top.contains(node)) return null
      // A <label> wrapping an input, or a control inside a styled box, reaches the
      // same control when pressed — only something unrelated counts as a cover.
      if (top.closest('label')?.contains(node)) return null
      return (top.getAttribute('aria-label') || top.innerText || top.tagName).trim().slice(0, 60)
    }).catch(() => null)
    if (cover) throw new Error(`something else is drawn over it — "${cover}" — and a person could not press it.`)
  }

  async function press(name, opts) {
    const el = await find('press', name, opts)
    try {
      await reach(el)
      await el.click()
    } finally {
      await el.dispose()
    }
  }

  // TYPED, NOT ASSIGNED. Setting .value from script fires no events, so a React
  // box keeps its old state and the screen disagrees with the DOM — exactly the
  // vacuous pass this tier exists to end. Select-all then keystrokes is what a
  // person does to replace what is in a box.
  async function type(label, value, opts) {
    const el = await find('fill', label, opts)
    try {
      await el.scrollIntoView().catch(() => {})
      await el.click({ count: 3 })
      await page().keyboard.press('Backspace')
      if (String(value) !== '') await el.type(String(value))
    } finally {
      await el.dispose()
    }
  }

  // choose — PICK ONE OF THE THINGS A LIST OFFERS.
  //
  // IT IS IN THE VOCABULARY BECAUSE IT IS SOMETHING A PERSON DOES, which is the
  // only test for admission here, and because without it a whole control was
  // unreachable from this tier: the works console's filter, which is the control
  // that console is FOR, could be looked at from a journey and never operated.
  //
  // IT OPENS THE LIST AND PRESSES A ROW, WHICH IS WHAT A READER DOES — and this is
  // the second thing it has done. It used to reach into a native <select>, set
  // `value` and fire `input` and `change`, because that is the only way to drive
  // one: a select's list is the operating system's window and there is nothing on
  // the page to click. THE APP HAS NO NATIVE SELECTS LEFT. Every dropdown is the
  // app's own now — the owner's "app dropdowns shall all be app themed. Always." —
  // which is a trigger you press and a panel of rows you press one of. The old
  // body found no `.options` on any control in the app and said so, which read
  // like the control was gone.
  //
  // THE NEW BODY IS ALSO MORE HONEST ABOUT WHAT A PERSON DOES. Setting `value` and
  // dispatching two events is three things no reader can do; pressing twice is
  // what the screen asks for, and it fails when either press stops working.
  //
  // IT NAMES THE OPTION BY ITS WORDS, never by its value. A journey that passed
  // 'no_synopsis' would be naming a token the app stores rather than the words the
  // reader reads, which is the line this whole vocabulary is drawn on. Case is
  // folded for the reason `press` folds it.
  //
  // AND IT REFUSES AN OPTION THAT IS NOT THERE rather than leaving the list on
  // whatever it was showing — a silent no-op is a journey that goes on asserting
  // against the unfiltered screen and passes. It closes the panel on the way out
  // of that refusal, so the next step meets the screen it expects rather than one
  // with a list hanging open over it.
  async function choose(label, option, opts) {
    // A CHOOSER IS PRESSABLE AND A TEXT BOX IS NOT, and the difference has to
    // survive as its own message. "Choose from the search box" is a request the
    // harness cannot honour, and the useful answer names the kind of control it
    // found rather than reporting that nothing pressable has that name — which is
    // what a bare `find('press')` says, and which reads like the chooser is gone.
    let trigger
    try {
      trigger = await find('press', label, opts)
    } catch (pressErr) {
      const fillable = await find('fill', label, opts).catch(() => null)
      if (fillable) {
        await fillable.dispose()
        throw new Error(`"${label}" is not a list of options to choose from.`)
      }
      throw pressErr
    }
    // WHAT THE CLICK LANDED ON, kept for the refusal below. A trigger that is found
    // but covered (a sticky bar, a toast) takes the click on whatever is on top, the
    // list never opens, and "not a list of options" alone cannot say why.
    let landed = ''
    try {
      await trigger.scrollIntoView().catch(() => {})
      landed = await trigger.evaluate((el) => {
        const r = el.getBoundingClientRect()
        const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
        const say = (n) => (n ? `<${n.tagName.toLowerCase()}${n.className && typeof n.className === 'string' ? ` class="${n.className}"` : ''}> "${(n.getAttribute('aria-label') || n.innerText || '').trim().slice(0, 60)}"` : 'nothing')
        return top === el || el.contains(top) ? '' : `the click point is covered by ${say(top)}; the trigger is ${say(el)}`
      }).catch(() => '')
      await trigger.click()
    } finally {
      await trigger.dispose()
    }
    const want = String(option).trim().toLowerCase()
    // THE PANEL IS WAITED FOR, NOT ASSUMED. The first body read the page the
    // instant the click returned, and on a loaded run the panel had not painted
    // yet — so a list that was about to open was reported as "not a list of
    // options", once in a full journey run and once under a mutation that should
    // have said "offers no option named". A panel that never comes still ends in
    // that refusal, after the timeout.
    await page().waitForSelector('[role="listbox"]', { timeout: opts?.timeout ?? DEFAULT_TIMEOUT }).catch(() => {})
    const result = await page().evaluate((w) => {
      const panel = document.querySelector('[role="listbox"]')
      if (!panel) return { ok: false, offers: null }
      const rows = [...panel.querySelectorAll('[role="option"]')]
      const hit = rows.find((o) => (o.innerText || o.textContent || '').trim().toLowerCase() === w)
      if (!hit) return { ok: false, offers: rows.map((o) => (o.innerText || o.textContent || '').trim()) }
      hit.click()
      return { ok: true }
    }, want)
    if (result.ok) return
    // Leave nothing hanging open over the next step.
    await page().keyboard.press('Escape').catch(() => {})
    if (result.offers === null) {
      throw new Error(`"${label}" is not a list of options to choose from.${landed ? `\n${landed}` : ''}\n\nThe screen said:\n\n${await onScreen()}`)
    }
    throw new Error(
      `"${label}" offers no option named "${option}".\nWhat it offers: ${result.offers.join(', ')}`,
    )
  }

  // hold — A THUMB THAT STAYS DOWN. A second verb on a control that already has
  // one: the dock's Back key goes back when pressed and offers the screens behind
  // you when held.
  //
  // A REAL TOUCH, not a mouse press held open, and the app can tell the difference
  // on purpose — every long press in this app guards on `pointerType === "touch"`,
  // because a mouse has hover to say the same things with. A journey holding with
  // the mouse would find nothing happens and report a dead gesture. So this goes
  // through the touchscreen, and the world has to be a touch device for it: see
  // PHONE in world.mjs.
  //
  // 700ms, where the app's threshold is 500. Long enough to clear it on a loaded
  // machine, short enough that a journey which stops asserting still finishes.
  async function hold(name, { timeout = DEFAULT_TIMEOUT, ms = 700 } = {}) {
    const el = await find('press', name, { timeout })
    try {
      await el.scrollIntoView().catch(() => {})
      await el.touchStart()
      await sleep(ms)
      await el.touchEnd()
    } finally {
      await el.dispose()
    }
  }

  // A KEY A READER PRESSES: Enter to submit, Escape to dismiss, Tab and the
  // arrows to move. It goes to whatever has focus, which after `type` is the box
  // just typed in.
  //
  // IT IS IN THE VOCABULARY BECAUSE IT IS SOMETHING A PERSON DOES, not because
  // the harness needs it. The app's search is submit-on-Enter — typing alone
  // changes nothing — so without this verb a journey could fill the box and never
  // search, which is what the first draft of the vocabulary's own test did.
  const pressKey = (key) => page().keyboard.press(key)

  async function valueOf(label, opts) {
    const el = await find('fill', label, opts)
    try {
      return await el.evaluate((e) => ('value' in e ? e.value : e.textContent))
    } finally {
      await el.dispose()
    }
  }

  // IS THIS CONTROL THE CHOSEN ONE? A latch, a chosen swatch, a selected tab — the
  // state a control announces about itself.
  //
  // IT IS IN THE VOCABULARY BECAUSE A PERSON CAN PERCEIVE IT, which is this
  // harness's whole test for admission. `aria-pressed`, `aria-selected` and
  // `aria-checked` are the
  // accessibility tree, and the tree is what every other verb here already works
  // from — a screen reader says "pressed" out loud, and a sighted reader sees the
  // ring the same attribute drives.
  //
  // WITHOUT IT A WHOLE CLASS OF CHANGE IS UNREACHABLE FROM THIS TIER. A control
  // whose entire effect is a colour — picking the ground the app sits on — has no
  // words to assert, so a journey could press it and check nothing. The choice was
  // between adding this verb and having no browser-tier coverage of any toggle at
  // all; a vocabulary that cannot ask "did that take effect" is too small.
  //
  // IT RETURNS null RATHER THAN false WHEN THE CONTROL SAYS NOTHING, because "this
  // is not a toggle" and "this toggle is off" are different facts, and collapsing
  // them lets a journey assert `false` against a control that never had a state to
  // report — which passes while proving nothing.
  async function chosen(name, opts) {
    const el = await find('press', name, opts)
    try {
      return await el.evaluate((e) => {
        // aria-checked TOO, which a radio announces ("checked") and the first
        // cut of this verb did not read: a radio group's chosen option reported
        // null — "not a toggle" — and a journey could not ask which of four
        // radios was the one in force.
        const v = e.getAttribute('aria-pressed') ?? e.getAttribute('aria-selected') ?? e.getAttribute('aria-checked')
        // aria-current is how a navigation row says it is the one you are on ("current page" to a
        // screen reader, the filled row to an eye). Absent stays null, as above.
        const here = v ?? e.getAttribute('aria-current')
        return here === null ? null : here !== 'false'
      })
    } finally {
      await el.dispose()
    }
  }

  // sideways — HOW FAR THE WHOLE SCREEN SLIDES LEFT AND RIGHT, in pixels, and 0
  // where it does not. The one thing here that is not a word, because there is no
  // word for it: a page laid out three times wider than the phone it is on still
  // LOOKS like a phone screen in a picture, and the reader is the only one who
  // finds out — every card, the top bar and the dock slide together under their
  // thumb with nothing on screen saying why. This app's answer to a row that is
  // too wide is a measured fade and a scroller inside it, so the page itself
  // sliding is always a defect rather than a layout.
  const sideways = () => page().evaluate(() => {
    const de = document.scrollingElement
    return Math.max(0, de.scrollWidth - de.clientWidth)
  })

  // splitWords — THE WORDS ON THE SCREEN THAT A LINE BREAK CUTS IN TWO, as the
  // words they are, and none where every word sits whole on its line. A number of
  // sorts, like `sideways`, and for the same reason: `innerText` reports the word
  // whole, so `see('Annotations')` passes over a tile that prints "ANNOTATION" over
  // a lone "S". Only where the word's pieces are drawn says it broke. A break at a
  // hyphen is one the word offers, so a word is taken as the run between spaces and
  // hyphens, and a piece counts as another line when it sits more than half a line
  // away, which a fallback face's taller glyphs do not.
  const splitWords = () => page().evaluate(() => {
    const found = new Set()
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
    for (let n = walk.nextNode(); n; n = walk.nextNode()) {
      const re = /[^\s\-\u2010\u2011]+/g
      let m
      while ((m = re.exec(n.data))) {
        const r = document.createRange()
        r.setStart(n, m.index)
        r.setEnd(n, m.index + m[0].length)
        const rects = [...r.getClientRects()].filter((x) => x.width > 0 && x.height > 0)
        if (rects.length < 2) continue
        const tops = rects.map((x) => x.top)
        if (Math.max(...tops) - Math.min(...tops) > Math.max(...rects.map((x) => x.height)) / 2) found.add(m[0])
      }
    }
    return [...found]
  })

  // linesOf — ON HOW MANY LINES THESE WORDS ARE DRAWN. A number of sorts, like
  // `sideways` and `splitWords`: a caption folded between two of its words reads
  // exactly the same as one on a single line, and only where the words are drawn
  // says which it is. The words name the smallest element on the screen whose
  // text holds them, and a line is counted where the text sits more than half a
  // line below the one before.
  const linesOf = (words) => page().evaluate((want) => {
    const fold = (s) => s.replace(/\s+/g, ' ').trim().toLowerCase()
    const w = fold(want)
    const holding = [...document.querySelectorAll('body *')].filter((el) => {
      const r = el.getBoundingClientRect()
      return r.width > 0 && r.height > 0 && fold(el.innerText || '').includes(w)
    })
    const smallest = holding.filter((el) => !holding.some((o) => o !== el && el.contains(o)))
    if (smallest.length === 0) throw new Error(`nothing on this screen says ${JSON.stringify(want)}`)
    return Math.max(...smallest.map((el) => {
      const range = document.createRange()
      range.selectNodeContents(el)
      const rects = [...range.getClientRects()].filter((x) => x.width > 0 && x.height > 0).sort((a, b) => a.top - b.top)
      let lines = 0
      let last = null
      for (const x of rects) {
        if (!last || x.top - last.top > last.height / 2) { lines += 1; last = x }
      }
      return lines
    }))
  }, words)

  // letterGap — HOW FAR APART THE LETTERS OF THESE WORDS ARE PUSHED, in pixels, 0
  // where they sit as the face draws them. Bengali is joined along its headstroke,
  // so any push at all shows as a word in loose pieces, and `innerText` reports it
  // whole either way. The words are found as `linesOf` finds them; where several
  // places say them, the widest push answers.
  const letterGap = (words) => page().evaluate((want) => {
    const fold = (s) => s.replace(/\s+/g, ' ').trim().toLowerCase()
    const w = fold(want)
    const holding = [...document.querySelectorAll('body *')].filter((el) => {
      const r = el.getBoundingClientRect()
      return r.width > 0 && r.height > 0 && fold(el.innerText || '').includes(w)
    })
    const smallest = holding.filter((el) => !holding.some((o) => o !== el && el.contains(o)))
    if (smallest.length === 0) throw new Error(`nothing on this screen says ${JSON.stringify(want)}`)
    return Math.max(...smallest.map((el) => parseFloat(getComputedStyle(el).letterSpacing) || 0))
  }, words)

  // textSize — HOW BIG THESE WORDS ARE DRAWN, in pixels. A screenshot shows one
  // size and cannot say it is the size the same words wear somewhere else. The
  // words are found as `linesOf` finds them; where several places say them, the
  // largest answers.
  const textSize = (words) => page().evaluate((want) => {
    const fold = (s) => s.replace(/\s+/g, ' ').trim().toLowerCase()
    const w = fold(want)
    const holding = [...document.querySelectorAll('body *')].filter((el) => {
      const r = el.getBoundingClientRect()
      return r.width > 0 && r.height > 0 && fold(el.innerText || '').includes(w)
    })
    const smallest = holding.filter((el) => !holding.some((o) => o !== el && el.contains(o)))
    if (smallest.length === 0) throw new Error(`nothing on this screen says ${JSON.stringify(want)}`)
    return Math.max(...smallest.map((el) => parseFloat(getComputedStyle(el).fontSize)))
  }, words)

  // edgesOf — WHERE A CONTROL BEGINS AND ENDS ACROSS THE SCREEN, in pixels from
  // the left. A control wider than the card it sits in still answers to its name
  // and can still be pressed, so only its sides against its neighbours' say that
  // it has spilled. `fill` asks about a box a person types in instead, which may
  // be squeezed to a sliver and still take what is typed.
  async function edgesOf(name, { fill = false, ...opts } = {}) {
    const el = await find(fill ? 'fill' : 'press', name, opts)
    try {
      return await el.evaluate((node) => {
        const r = node.getBoundingClientRect()
        return { left: Math.round(r.left), right: Math.round(r.right) }
      })
    } finally {
      await el.dispose()
    }
  }

  // offTheLine — THE GLYPHS BESIDE THESE WORDS THAT ARE NOT ON A LINE OF THEM, one
  // short description each, and none where every drawing sits on a line of its
  // words. A number of sorts, like `sideways` and `splitWords`, and for the same
  // reason: a drawing has no text, so `innerText` reads a glyph on a line of its
  // own above its words, or centred between the two lines of a wrapped label,
  // exactly as it reads one on the line. CLAUDE.md's rule, "a glyph sits on the
  // line of the text beside it", measured as `make glyph-align` measures it: the
  // INK (getBBox through the viewBox, which Phosphor's off-centre crops make
  // different from the box), not the element. ON A LINE IS GENEROUS ON PURPOSE —
  // the ink's middle within a quarter of a line's height of that line's middle —
  // because whether it is centred to the pixel is glyph-align's question, and this
  // one is only whether the drawing is on the line at all.
  //
  // `slack`, in pixels, tightens that where a journey's question IS the pixel: a
  // quarter of a 17px line is 4.3px, and a chevron riding 3.6px above a one-line
  // label at 75% type passed it (#51).
  //
  // The words name the smallest element on the screen whose text holds them, and
  // the glyphs asked about are the ones drawn inside it — or, when that element is
  // part of a button or a link, inside the whole control. The app's own buttons
  // draw the glyph and the words as two sibling spans, so the smallest holder of
  // the words holds no glyph, and a question scoped to it answered "none off the
  // line" about every such button without measuring one (#51).
  const offTheLine = (words, { slack } = {}) => page().evaluate(([want, slack]) => {
    const fold = (s) => s.replace(/\s+/g, ' ').trim().toLowerCase()
    const w = fold(want)
    const holding = [...document.querySelectorAll('body *')].filter((el) => {
      const r = el.getBoundingClientRect()
      return r.width > 0 && r.height > 0 && fold(el.innerText || '').includes(w)
    })
    const smallest = holding.filter((el) => !holding.some((o) => o !== el && el.contains(o)))
    if (smallest.length === 0) throw new Error(`nothing on this screen says ${JSON.stringify(want)}`)
    const scopes = [...new Set(smallest.map((el) => el.closest('button, a, [role="button"]') || el))]
    const off = []
    for (const el of scopes) {
      const lines = []
      const texts = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
      for (let n = texts.nextNode(); n; n = texts.nextNode()) {
        if (!n.data.trim()) continue
        const range = document.createRange()
        range.selectNodeContents(n)
        for (const x of range.getClientRects()) if (x.width > 0 && x.height > 0) lines.push(x)
      }
      for (const svg of el.querySelectorAll('svg')) {
        const box = svg.getBoundingClientRect()
        if (!box.width || !box.height) continue
        let top = box.top
        let height = box.height
        const vb = svg.viewBox?.baseVal
        if (vb && vb.width && vb.height) {
          // preserveAspectRatio's default, xMidYMid meet: the drawing is scaled to
          // fit the box whole and centred in it.
          const s = Math.min(box.width / vb.width, box.height / vb.height)
          const ink = svg.getBBox()
          top = box.top + (box.height - vb.height * s) / 2 + (ink.y - vb.y) * s
          height = ink.height * s
        }
        const mid = top + height / 2
        const near = lines.reduce((b, x) => (!b || Math.abs(mid - (x.top + x.bottom) / 2) < Math.abs(mid - (b.top + b.bottom) / 2) ? x : b), null)
        const gap = near ? mid - (near.top + near.bottom) / 2 : null
        if (near && Math.abs(gap) <= (slack ?? near.height / 4)) continue
        off.push(near
          ? `a glyph ${Math.round(Math.abs(gap))}px ${gap < 0 ? 'above' : 'below'} the middle of the line nearest it, in "${(el.innerText || '').trim().slice(0, 60)}"`
          : `a glyph with no words beside it, in "${(el.innerText || '').trim().slice(0, 60)}"`)
      }
    }
    return off
  }, [words, slack])

  // inReach — CAN A THUMB PRESS THIS WITHOUT SCROLLING? True when the control a
  // person would press by that name is inside the window and nothing is drawn over
  // its middle. `press` cannot answer it, on purpose: `press` scrolls its target
  // clear first, as a person does, so "press it after scrolling away" passes
  // whether or not the control followed the reader down. A toolbar that sticks and
  // a list that fills the screen are both facts about WHERE something is, and this
  // is the one question about where that a person asks without a ruler.
  // `whole` also asks about the control's top and bottom edges, for a button a bar
  // slices: its middle is clear and the reader still sees half a button.
  // `every` — for two controls that share a name and both matter, a window's ✕ and its Close button: asks all the
  // controls named exactly this, and is true only if each one is in reach.
  // `sides` asks about its left and right edges, for a control a box cuts off (2px in, clear of a neighbour that
  // abuts it). What is drawn there must be the control itself: where an edge is clipped away, the box that clipped
  // it answers instead.
  async function inReach(name, { whole = false, every = false, sides = false, ...opts } = {}) {
    const els = []
    if (every) {
      const found = await candidates('press')
      for (const c of found) {
        if (fold(c.name) === fold(name)) els.push(c.handle)
        else await c.handle.dispose()
      }
      if (!els.length) throw new Error(`nothing a person could press is named exactly "${name}".\n\nThe screen said:\n\n${await onScreen()}`)
    } else els.push(await find('press', name, opts))
    const ask = async (el) => {
      return el.evaluate((node, whole, sides) => {
        const r = node.getBoundingClientRect()
        const x = r.left + r.width / 2
        const ys = [r.top + r.height / 2, ...(whole ? [r.top + 0.5, r.bottom - 0.5] : [])]
        const cut = sides && [r.left + 2, r.right - 2].some((sx) => {
          const at = document.elementFromPoint(sx, r.top + r.height / 2)
          return !at || !node.contains(at)
        })
        return !cut && ys.every((y) => {
          if (r.width === 0 || y < 0 || y > innerHeight || x < 0 || x > innerWidth) return false
          const top = document.elementFromPoint(x, y)
          return !!top && (node === top || node.contains(top) || top.contains(node))
        })
      }, whole, sides)
    }
    try {
      let all = true
      for (const el of els) all = (await ask(el)) && all
      return all
    } finally {
      await Promise.all(els.map((el) => el.dispose()))
    }
  }

  // said — WHAT THE SCREEN SAYS TO SOMEBODY WHO CANNOT SEE IT.
  //
  // `see` reads `innerText`, which is the right instrument for nearly everything
  // and is blind to exactly one thing: a glyph. This app now prints counts as a
  // figure and a drawing — "27 ⏭ / 28 ❝" — where the row is too tight for the
  // noun, and the noun lives in the control's accessible NAME instead. A journey
  // with no way to read that could only assert the digits, which is the half that
  // was never in doubt.
  //
  // IT IS NOT A LICENCE TO READ MARKUP. What comes back is Chrome's own name
  // computation, the same thing `press` matches on and the same thing a screen
  // reader announces — a fact about the rendered screen, not about the source. A
  // journey may still not ask for a class, a component or a field.
  //
  // REFUSES AN AMBIGUOUS MATCH, for `press`'s reason: two things called the same
  // thing means the assertion is about whichever one the markup happened to put
  // first.
  async function said(want, { timeout = DEFAULT_TIMEOUT } = {}) {
    // A STRING IS MATCHED WHOLE, unlike `see`. `see` reads a screen's text and a
    // substring of it is a fair question; a NAME is one string the browser
    // computed for one thing, and half of it is not that thing's name. Case still
    // folds, for `press`'s reason.
    const test = want instanceof RegExp ? (n) => want.test(n) : (n) => fold(n) === fold(want)
    const deadline = Date.now() + timeout
    for (;;) {
      const tree = await page().accessibility.snapshot({ interestingOnly: false })
      const names = []
      const walk = (node) => {
        if (!node) return
        if (node.name) names.push(node.name.trim())
        for (const c of node.children || []) walk(c)
      }
      walk(tree)
      const hits = [...new Set(names.filter(test))]
      if (hits.length === 1) return hits[0]
      if (hits.length > 1) {
        throw new Error(
          `${hits.length} things on this screen are named like ${want}, so this journey would be ` +
          `reading whichever one the markup happened to put first.\nThey are: ${hits.map((h) => JSON.stringify(h)).join(', ')}`,
        )
      }
      if (Date.now() > deadline) {
        throw new Error(
          `nothing on this screen is named like ${want}.\n\nWhat is named:\n\n` +
          [...new Set(names)].slice(0, 60).map((n) => `  ${JSON.stringify(n)}`).join('\n'),
        )
      }
      await sleep(150)
    }
  }

  return { onScreen, see, gone, press, pressAll, pressKey, hold, type, choose, upload, valueOf, chosen, sideways, splitWords, linesOf, letterGap, textSize, edgesOf, offTheLine, inReach, said }
}
