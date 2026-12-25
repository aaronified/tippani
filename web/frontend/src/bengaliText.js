// Bengali and Devanagari words on a page in another language are marked with a
// `lang`, so the rules keyed on :lang() reach them: no letter spacing pulling a
// word off its headline (W-247, W-295). The words are a reader's own titles,
// chapters and names, drawn in many places, so one watcher marks them rather
// than each call site.
//
// Bengali is `bn`. Devanagari is Hindi, Marathi, Nepali and more, and the letters
// do not say which, so it is `und-Deva`: the script, with no language claimed.
// The danda (U+0964, U+0965) is left out of it: Bengali ends its sentences with
// the same two.
//
// An element that already says what language it is in is left alone.

const SCRIPTS = [
  ['bn', /[\u0980-\u09ff]/],
  ['und-Deva', /[\u0900-\u0963\u0966-\u097f\ua8e0-\ua8ff]/],
]
const ANY = new RegExp(SCRIPTS.map(([, re]) => re.source).join('|'))
const MARK = 'data-script-marked'

function langOf(el) {
  const words = [...el.childNodes].filter((n) => n.nodeType === 3).map((n) => n.nodeValue).join(' ')
  return SCRIPTS.find(([, re]) => re.test(words))?.[0]
}

function mark(el) {
  if (!el || (el.hasAttribute('lang') && !el.hasAttribute(MARK))) return
  const lang = langOf(el)
  if (lang) {
    el.setAttribute('lang', lang)
    el.setAttribute(MARK, '')
  } else if (el.hasAttribute(MARK)) {
    el.removeAttribute('lang')
    el.removeAttribute(MARK)
  }
}

function markTree(node) {
  if (node.nodeType === 3) return mark(node.parentElement)
  if (node.nodeType !== 1) return
  const walker = node.ownerDocument.createTreeWalker(node, 4 /* text nodes */)
  for (let text = walker.nextNode(); text; text = walker.nextNode()) {
    if (ANY.test(text.nodeValue)) mark(text.parentElement)
  }
}

// markBengaliText marks what is under `root` now and whatever is drawn there
// later. Returns the function that stops watching.
export function markBengaliText(root = document.body) {
  markTree(root)
  const observer = new MutationObserver((changes) => {
    for (const change of changes) {
      if (change.type === 'characterData') mark(change.target.parentElement)
      else {
        mark(change.target)
        change.addedNodes.forEach(markTree)
      }
    }
  })
  observer.observe(root, { childList: true, characterData: true, subtree: true })
  return () => observer.disconnect()
}
