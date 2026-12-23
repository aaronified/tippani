import { t } from './i18n.js'

// v3 sticker layer: a quote that flows around a round "sticker" the reader can
// drag anywhere inside the block, using @chenglou/pretext for per-line measuring.
//
// pretext isn't shape-aware — it measures/breaks text for a width WE give it. So
// we drive the shape: for each line we compute the free horizontal segment(s) the
// circular seal leaves at that line's height (one segment if the seal hugs an
// edge, two if it sits mid-block), hand pretext each width, and it tells us what
// fits. The result is real, selectable DOM text hugging the seal's curve.
//
// The seal's centre is stored width-normalised (sticker_x/y as a fraction of the
// block width) so the coordinate is stable no matter how the text reflows around
// it. NULL ⇒ top-right corner (the pre-drag default). pretext is a dynamic
// import() (its own chunk); until it loads — and under prefers-reduced-motion, or
// with no seal — we fall back to a plain paragraph with the seal floated.
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { ClampMore, onActivate } from './ui.jsx'

// How far a seal may spill past the quote block into the inter-card gutter —
// roughly half the gap between cards, so it breathes without touching a neighbour.
const OVERFLOW = 10

// clampSealCentre — where a seal is ALLOWED to sit, in one place.
//
// THERE WERE TWO COPIES OF THIS BEFORE THE KEYBOARD EXISTED — one in the relayout
// and one in the drag — and they had already drifted: the drag floors its vertical
// ceiling at `r` and the relayout did not, so on a block shorter than the seal is
// wide the two put it up to OVERFLOW pixels apart. Adding a third copy for the
// arrow keys would have made a reader's keyboard reach somewhere their pointer
// could not, which is the repo's "two things that look the same behave the same"
// read as a rule about arithmetic.
//
// THE DRAG'S VERSION WINS, because it is the one that cannot produce a ceiling
// below its own floor. The relayout's behaviour changes only in that degenerate
// case (a block shorter than one seal), only vertically, and by at most OVERFLOW.
export function clampSealCentre(cx, cy, { r, W, naturalH }) {
  return {
    cx: Math.max(r - OVERFLOW, Math.min(W - r + OVERFLOW, cx)),
    cy: Math.max(r - OVERFLOW, Math.min(Math.max(r, naturalH - r + OVERFLOW), cy)),
  }
}

// sealNudge — where one arrow press puts the seal, or null if the press is not
// one this control answers.
//
// THE STEP IS A SHARE OF THE BLOCK, not a pixel count, for the same reason the
// stored coordinate is normalised: the seal's home is a fraction of the width, so
// a step in pixels would mean a different distance on a phone and on a desk. 2%
// plain and 10% with Shift — about fifty presses corner to corner, or ten.
//
// IT RETURNS THE STORED SHAPE (a fraction of the width, both axes) rather than
// pixels, so the caller has nothing left to convert and cannot convert it
// differently from the drag.
export function sealNudge(st, key, big) {
  if (!st || st.collapsed) return null // the small badge is not draggable either
  const dx = { ArrowLeft: -1, ArrowRight: 1 }[key] || 0
  const dy = { ArrowUp: -1, ArrowDown: 1 }[key] || 0
  if (!dx && !dy) return null
  const step = st.W * (big ? 0.1 : 0.02)
  const { cx, cy } = clampSealCentre(st.cx + dx * step, st.cy + dy * step, st)
  return { x: cx / st.W, y: cy / st.W }
}

// usePrefersReducedMotion — flowed layout is an enhancement; respect the OS
// setting and fall back to plain text (with a floated seal) when it's on.
function usePrefersReducedMotion() {
  const [reduce, setReduce] = useState(
    () => typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches,
  )
  useEffect(() => {
    const m = matchMedia('(prefers-reduced-motion: reduce)')
    const fn = () => setReduce(m.matches)
    m.addEventListener('change', fn)
    return () => m.removeEventListener('change', fn)
  }, [])
  return reduce
}

// fontOf reads the element's rendered font into a canvas font-shorthand string
// (so pretext measures with the exact face the DOM paints) plus its line height.
function fontOf(el) {
  const cs = getComputedStyle(el)
  const size = parseFloat(cs.fontSize) || 16
  let lh = parseFloat(cs.lineHeight)
  if (!lh || Number.isNaN(lh)) lh = size * 1.5
  return { font: `${cs.fontStyle} ${cs.fontWeight} ${cs.fontSize} ${cs.fontFamily}`, lh }
}

// segmentsAt returns the free horizontal segment(s) on the line band [top,top+lh]
// given a circle anywhere in the block. Text runs left→right, so a seal hugging
// the right leaves one left segment, hugging the left leaves one right segment,
// and sitting mid-block leaves two (text wraps down both sides). Bands that clear
// the circle get the full width; bands the circle fully spans get none.
function segmentsAt(top, lh, W, c, gap, minW) {
  const bandTop = top
  const bandBottom = top + lh
  let dy = 0
  if (c.cy < bandTop) dy = bandTop - c.cy
  else if (c.cy > bandBottom) dy = c.cy - bandBottom
  if (dy >= c.r) return [{ x: 0, w: W }] // this line clears the seal entirely
  const half = Math.sqrt(c.r * c.r - dy * dy)
  const cl = c.cx - half - gap // left edge of the blocked zone
  const cr = c.cx + half + gap // right edge of the blocked zone
  const segs = []
  if (cl >= minW) segs.push({ x: 0, w: cl })
  if (W - cr >= minW) segs.push({ x: cr, w: W - cr })
  return segs
}

function computeLines(mod, text, font, lh, W, circle, gap) {
  const minW = 34
  const prepared = mod.prepareWithSegments(text, font)
  let cursor = { segmentIndex: 0, graphemeIndex: 0 }
  const lines = []
  let y = 0
  for (let guard = 0; guard < 800; guard++) {
    const segs = segmentsAt(y, lh, W, circle, gap, minW)
    if (segs.length === 0) {
      // The seal spans the whole width at this band. Emit a blank spacer only if
      // text still remains (probe without consuming the cursor) — otherwise we'd
      // pad endless empty lines beneath a finished quote.
      const probe = mod.layoutNextLine(prepared, cursor, W)
      const more = probe && !(probe.end.segmentIndex === cursor.segmentIndex && probe.end.graphemeIndex === cursor.graphemeIndex)
      if (!more) break
      lines.push({ segs: [] })
      y += lh
      continue
    }
    const lineSegs = []
    let advanced = false
    for (const s of segs) {
      const line = mod.layoutNextLine(prepared, cursor, Math.max(minW, s.w))
      if (!line) break
      // No-progress guard: a too-narrow segment that can't advance the cursor.
      if (line.end.segmentIndex === cursor.segmentIndex && line.end.graphemeIndex === cursor.graphemeIndex) break
      lineSegs.push({ text: line.text, x: s.x, w: s.w })
      cursor = line.end
      advanced = true
    }
    if (!advanced) break
    lines.push({ segs: lineSegs })
    y += lh
  }
  return lines
}

// FlowQuote flows `text` around a round sticker. `sticker` is the node to pin;
// `stickerKey` is a stable identity for the layout effect. `pos` is the seal's
// saved centre { x, y } in width-normalised units (null ⇒ top-right default).
// `onMove(x, y)` — when provided the seal is draggable and this fires on release
// so the caller can persist the new position. radius is the seal radius in px.
export function FlowQuote({ text, sticker, stickerKey = '', quoteStyle, radius = 42, gap = 12, maxLines = 0, pos = null, onMove, open: openProp, onToggle, className = '' }) {
  const ref = useRef(null)
  const [state, setState] = useState(null) // { lines, lh, r, W, cx, cy } | null (=> fallback)
  // show-more expansion (when maxLines set). Uncontrolled by default; pass
  // open + onToggle to run it as part of the tiles board's one-open accordion.
  const [openState, setOpenState] = useState(false)
  const controlled = openProp !== undefined
  const open = controlled ? openProp : openState
  const toggle = () => (controlled ? onToggle?.() : setOpenState((o) => !o))
  const reduce = usePrefersReducedMotion()
  const hasSticker = !!sticker

  // Refs the (stable) drag handlers read, so a mid-drag reflow re-render never
  // swaps the listener identity out from under add/removeEventListener.
  const posRef = useRef(pos)              // seal centre {x,y} width-normalised, or null=default
  const relayoutRef = useRef(null)        // imperative re-flow (set by the layout effect)
  const stateRef = useRef(state)
  const dragRef = useRef(null)
  const onMoveRef = useRef(onMove)
  stateRef.current = state
  onMoveRef.current = onMove

  // A different annotation (new text/seal) collapses the clamp and resets pos.
  // (setOpenState is a no-op when the parent controls `open`.)
  useEffect(() => { setOpenState(false); posRef.current = pos }, [text, stickerKey]) // eslint-disable-line react-hooks/exhaustive-deps
  // A pos change from outside (e.g. after a save round-trips) resyncs when idle.
  useEffect(() => {
    if (!dragRef.current) { posRef.current = pos; relayoutRef.current && relayoutRef.current() }
  }, [pos && pos.x, pos && pos.y]) // eslint-disable-line react-hooks/exhaustive-deps

  useLayoutEffect(() => {
    const el = ref.current
    if (!el || reduce || !hasSticker || !text) {
      setState(null)
      return
    }
    let cancelled = false
    let mod = null
    async function relayout() {
      if (!mod) mod = await import('@chenglou/pretext')
      if (cancelled) return
      const W = el.clientWidth
      if (!W) return
      const full = Math.min(radius, Math.floor(W / 3)) // never eat more than a third
      const { font, lh } = fontOf(el)
      // natLines = height the text takes unobstructed; it bounds how far down the
      // seal may sit and decides whether the quote is long enough to clamp.
      const natLines = computeLines(mod, text, font, lh, W, { cx: 0, cy: 0, r: 0 }, gap).length
      const naturalH = Math.max(natLines * lh, full * 2)
      const clampable = maxLines > 0 && natLines > maxLines
      // Collapsed = clampable and not expanded: the seal shrinks to a small badge
      // in the top-right corner so a cut quote never strands it in dead space.
      // Expanded (or a short quote): the full seal sits at its saved position,
      // draggable, and may spill OVERFLOW px into the gutter.
      const collapsed = clampable && !open
      let r, cx, cy
      if (collapsed) {
        r = Math.max(15, Math.round(full * 0.5))
        cx = W - r + Math.min(OVERFLOW, Math.round(r * 0.5))
        cy = r - Math.min(OVERFLOW, Math.round(r * 0.5))
      } else {
        r = full
        const p = posRef.current
        cx = p && typeof p.x === 'number' ? p.x * W : W - r // default: top-right
        cy = p && typeof p.y === 'number' ? p.y * W : r
        ;({ cx, cy } = clampSealCentre(cx, cy, { r, W, naturalH }))
      }
      const lines = computeLines(mod, text, font, lh, W, { cx, cy, r }, gap)
      if (!cancelled) setState({ lines, lh, r, W, cx, cy, naturalH, collapsed, clampable })
    }
    relayoutRef.current = () => relayout().catch(() => {})
    relayout().catch(() => { if (!cancelled) setState(null) }) // any failure → plain fallback
    const ro = new ResizeObserver(() => relayout().catch(() => {}))
    ro.observe(el)
    // Web fonts change metrics — re-flow once they're ready.
    if (document.fonts && document.fonts.ready) document.fonts.ready.then(() => { if (!cancelled) relayout().catch(() => {}) })
    return () => { cancelled = true; ro.disconnect(); relayoutRef.current = null }
  }, [text, stickerKey, hasSticker, reduce, radius, gap, open, maxLines])

  // ---- drag (stable identities via refs) ----
  const onSealMove = useCallback((e) => {
    const d = dragRef.current
    if (!d) return
    const { cx, cy } = clampSealCentre(e.clientX - d.left - d.grabDx, e.clientY - d.top - d.grabDy, d)
    posRef.current = { x: cx / d.W, y: cy / d.W }
    if (relayoutRef.current) relayoutRef.current()
  }, [])
  const onSealUp = useCallback(() => {
    window.removeEventListener('pointermove', onSealMove)
    window.removeEventListener('pointerup', onSealUp)
    const el = ref.current
    if (el) el.dataset.dragging = '0'
    const wasDragging = !!dragRef.current
    dragRef.current = null
    if (wasDragging && onMoveRef.current && posRef.current) onMoveRef.current(posRef.current.x, posRef.current.y)
  }, [onSealMove])
  const onSealDown = useCallback((e) => {
    const st = stateRef.current
    if (!onMoveRef.current || !st || st.collapsed) return // no drag on the small badge
    e.preventDefault()
    e.stopPropagation() // don't let the card treat this as a click/navigation
    const el = ref.current
    const rect = el.getBoundingClientRect()
    dragRef.current = {
      left: rect.left, top: rect.top, W: st.W, r: st.r, naturalH: st.naturalH,
      grabDx: e.clientX - rect.left - st.cx, // keep the grabbed point under the cursor
      grabDy: e.clientY - rect.top - st.cy,
    }
    el.dataset.dragging = '1'
    window.addEventListener('pointermove', onSealMove)
    window.addEventListener('pointerup', onSealUp)
  }, [onSealMove, onSealUp])
  useEffect(() => () => { // safety: drop listeners if we unmount mid-drag
    window.removeEventListener('pointermove', onSealMove)
    window.removeEventListener('pointerup', onSealUp)
  }, [onSealMove, onSealUp])

  // ---- and the same move from a keyboard (§6 access) --------------------------
  //
  // THE GESTURE THIS EXISTS FOR WAS THE LAST ONE IN THE APP WITH NO EQUIVALENT.
  // An inventory of every gesture tippani ships found seven of eight already
  // reachable another way — the drawer closes from a button, the pickers answer
  // arrow keys, a toggle's options are each a <button role="tab">, the card menu
  // answers Shift+F10 — and exactly one
  // that could only be done by dragging: putting the seal where you want it. The
  // position PERSISTS (sticker_x/sticker_y), so this was not a flourish a reader
  // could skip; it was a stored property of their own quote that some readers
  // could not set at all.
  //
  // THE ARITHMETIC IS `sealNudge`, ABOVE AND PURE, and that split is deliberate
  // rather than tidy. The seal only exists on the FLOWED path, which needs real
  // text metrics and a dynamic import; jsdom reaches neither, so a render test
  // would have exercised the fallback — which carries no drag at all — passed, and
  // proved nothing about the path that has one. Everything that can be got wrong
  // by thinking is in the function and tested against real numbers; what is left
  // here is three side effects and a guard.
  //
  // ONE PRESS IS ONE MOVE AND ONE SAVE, which is the contract a drag already has:
  // it also commits once, on release. Deliberately NOT a debounce or a
  // commit-on-blur — both open a window where what you see and what is stored
  // disagree, which is the window the tick/cross rule exists to close.
  const onSealKey = useCallback((e) => {
    if (!onMoveRef.current) return
    const next = sealNudge(stateRef.current, e.key, e.shiftKey)
    if (!next) return
    e.preventDefault()
    // The block is a `role="button"` when the quote is clampable, and an arrow
    // that bubbled there would scroll the page as well as move the seal.
    e.stopPropagation()
    posRef.current = next
    if (relayoutRef.current) relayoutRef.current()
    onMoveRef.current(next.x, next.y)
  }, [])

  const size = state ? state.r * 2 : radius * 2
  const allLines = state ? state.lines : []
  const collapsed = !!(state && state.collapsed)
  const shown = collapsed ? allLines.slice(0, maxLines) : allLines
  const canToggle = !!state && state.clampable
  const canDrag = !!onMove && !collapsed
  // The element the seal is drawn as — see the note at its call site.
  const Seal = canDrag ? 'button' : 'span'
  return (
    <div
      ref={ref}
      // The quote's own direction, as ExpandableText's: the measured lines inherit it.
      dir="auto"
      // card-text: a stickered quote is still a quote, and a long press over it
      // belongs to the browser's text selection. See ExpandableText in ui.jsx.
      className={`flow card-text ${canToggle ? 'clampable is-clickable' : ''} ${className}`.trim()}
      style={{ position: 'relative', ...quoteStyle }}
      role={canToggle ? 'button' : undefined}
      tabIndex={canToggle ? 0 : undefined}
      aria-expanded={canToggle ? open : undefined}
      onClick={canToggle ? toggle : undefined}
      onKeyDown={canToggle ? onActivate(toggle) : undefined}
    >
      {state ? (
        <>
          {/* A BUTTON WHEN IT CAN BE MOVED, A SPAN WHEN IT CANNOT. The collapsed
              badge and a card with no `onMove` are decoration, and a focus stop
              on something that does nothing is worse than no focus stop.

              KNOWN AND DELIBERATE: when the quote is ALSO clampable this button
              sits inside the block's own `role="button"`, which is nested
              interactive content and a real ARIA fault. It is shipped anyway
              because the alternative is what was here before — a stored property
              of somebody's own quote that a keyboard could not set at all — and a
              warning is a smaller harm than a barrier. The proper fix is to give
              the clamp toggle a control of its own so the block stops being a
              button; `ClampMore` is `aria-hidden` decoration today, which is why
              it cannot take that job yet. Recorded rather than left to be found. */}
          <Seal
            className="flow-sticker"
            {...(canDrag
              ? { type: 'button', onKeyDown: onSealKey, 'aria-label': t('common.sticker.move.aria') }
              : {})}
            onPointerDown={canDrag ? onSealDown : undefined}
            style={{
              position: 'absolute',
              left: state.cx - state.r,
              top: state.cy - state.r,
              width: size,
              height: size,
              zIndex: 2,
              cursor: canDrag ? 'grab' : 'default',
              touchAction: canDrag ? 'none' : undefined,
              transition: 'left .18s ease, top .18s ease, width .18s ease, height .18s ease',
            }}
            title={canDrag ? t('common.sticker.drag.tip') : undefined}
          >
            {sticker}
          </Seal>
          <div style={{ height: shown.length * state.lh }}>
            {shown.map((ln, i) => (
              <div key={i} style={{ position: 'relative', height: state.lh }}>
                {ln.segs.map((s, j) => (
                  <span
                    key={j}
                    className="flow-line"
                    style={{ position: 'absolute', left: Math.max(0, s.x), top: 0, width: Math.max(0, s.w), height: state.lh, lineHeight: `${state.lh}px` }}
                  >
                    {s.text || ' '}
                  </span>
                ))}
              </div>
            ))}
          </div>
          {canToggle && <ClampMore open={open} />}
        </>
      ) : (
        <p className="flow-fallback" style={{ margin: 0 }}>
          {sticker && (
            <span className="flow-sticker" style={{ float: 'right', width: size, height: size, marginLeft: gap, marginBottom: 4 }}>
              {sticker}
            </span>
          )}
          {text}
        </p>
      )}
    </div>
  )
}
