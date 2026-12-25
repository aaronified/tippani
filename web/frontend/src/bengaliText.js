// Bengali words on a page in another language are marked `lang="bn"`, so the
// rules keyed on :lang(bn) reach them: no letter spacing pulling a word off its
// headstroke (W-247). The words are a reader's own titles, chapters and names,
// drawn in many places, so one watcher marks them rather than each call site.
//
// An element that already says what language it is in is left alone.

const BENGALI = /[\u0980-\u09ff]/
const MARK = 'data-bn-marked'

const holdsBengali = (el) => [...el.childNodes].some((n) => n.nodeType === 3 && BENGALI.test(n.nodeValue))

function mark(el) {
  if (!el) return
  if (holdsBengali(el)) {
    if (el.hasAttribute('lang')) return
    el.setAttribute('lang', 'bn')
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
    if (BENGALI.test(text.nodeValue)) mark(text.parentElement)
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
