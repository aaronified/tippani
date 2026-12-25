import { cssName, fontChoice, languageFamily } from './fonts.js'
import { t } from './i18n.js'
import { FACE_CROP_Y } from './frames.js'

// Quote-card images (ROADMAP §10). Render a highlight as a shareable PNG,
// styled in the current light/dark palette, entirely in the browser — no server, no
// library. A <canvas> is drawn by hand (the 2D API) so the output is a clean
// raster with no tainted-canvas or CSP concerns (everything is drawn locally;
// no external images are loaded). The same field-picking the text formats use
// drives what appears, so the image is just another "format" in the share sheet.

const DPR = 2 // draw at 2× for crisp text on any display
const W = 640 // logical card width (px); height is computed from the content

// The faces this card draws with, built from the reader's own type settings.
//
// THIS IS THE SECOND CONSUMER OF THE TYPE PREFERENCES, and the easiest one to
// forget: canvas cannot read a CSS custom property, so a font swap that only
// rewrote the stylesheet would leave every share image in the old type — the
// same class of bug as a filter that changes one screen. `fontChoice` is the
// same resolver Settings and the stylesheet use.
//
// WHAT FOLLOWS THE PREFERENCE IS THE FAMILY, not the weights and italics. The
// card is a drawn composition: its quote is italic and its footer is 600 because
// the card is designed that way, not because the display ROLE is. Applying "all
// caps" from Settings to a share image would restyle a picture somebody is about
// to send to somebody else.
//
// The Indic faces sit inside each stack after the Latin one, exactly as they do
// in index.css — canvas resolves a font list the same way CSS does, so a Bengali
// quote draws in the Bengali face rather than in a system fallback.
let FONTS = buildFonts()

// `language` is the QUOTE's own language, and it changes exactly one face.
//
// THE PICTURE AND THE CARD MUST NOT DISAGREE. A reader who sets their German in
// Literata sees it on every card in the app; a share image still setting it in the
// display face would be the same quote in two typefaces, in the one place the
// quote leaves the app. '' for every language nobody has chosen a face for, which
// is the app's own display face and what this drew before.
//
// AND ONLY THE QUOTE. The translation beside it is in whatever the reader
// translated INTO and nothing stores that, so it keeps the display face — the
// same rule the card follows, where `quoteTexts` tags the slot holding `a.quote`
// and leaves the other alone.
function buildFonts(language) {
  const fam = (role) => cssName(fontChoice(role).family)
  const disp = fam('display')
  const mono = fam('mono')
  const hand = fam('hand')
  const bn = fam('bengali')
  const dv = fam('devanagari')
  const serif = `${disp}, ${bn}, ${dv}, Georgia, serif`
  const own = cssName(languageFamily(language))
  const quoteStack = own ? `${own}, ${bn}, ${dv}, Georgia, serif` : serif
  const code = `${mono}, ui-monospace, monospace`
  return {
    quote: `italic 400 27px ${quoteStack}`,
    // The translation: the quote's face, upright and two sizes down. Upright
    // because the italic is what marks the ORIGINAL as the quotation, and two
    // lines of italic in a row stop distinguishing anything. The Bengali and
    // Devanagari families are in `serif` already, so a Bengali proverb and its
    // English translation are set by the same stack in either direction — which
    // is the whole point of a translation pair rendering as one card.
    translation: `400 21px ${serif}`,
    attrBold: `600 15px ${serif}`,
    attrItalic: `italic 400 15px ${serif}`,
    attrPlain: `400 15px ${serif}`,
    meta: `500 11.5px ${code}`,
    note: `400 22px ${hand}, ${bn}, ${dv}, cursive`,
    tag: `600 11px ${code}`,
    foot: `600 14px ${serif}`,
    credit: `500 11px ${code}`,
    bengali: `400 12px ${bn}, serif`,
  }
}

// ensureFonts resolves once the faces used by the card are loaded, so the first
// paint isn't a fallback serif. Best-effort: never rejects (a blocked load just
// falls back visually), and returns immediately where the Font Loading API is
// missing.
// SCRIPT RANGES, so a card asks only for the faces it is going to draw with.
const BENGALI = /[\u0980-\u09FF]/
const DEVANAGARI = /[\u0900-\u097F]/

export function ensureFonts(sample) {
  if (typeof document === 'undefined' || !document.fonts || !document.fonts.load) {
    return Promise.resolve()
  }
  // Rebuilt HERE, on every call, because this is the one thing every draw
  // awaits — so a face changed in Settings is in the next image without the
  // module having to be told about it.
  FONTS = buildFonts(sample?.language)
  const fam = (role) => cssName(fontChoice(role).family)
  // The quote's own face is asked for BESIDE the display one rather than instead
  // of it: the translation, the attribution and the footer are all still set in
  // the display face, so a card whose quote has a face of its own needs both
  // loaded or half of it falls back on the first paint.
  const own = cssName(languageFamily(sample?.language))
  const faces = [
    ...(own ? [`italic 27px ${own}`] : []),
    `italic 27px ${fam('display')}`, `600 15px ${fam('display')}`,
    `italic 15px ${fam('display')}`, `600 14px ${fam('display')}`,
    `500 12px ${fam('mono')}`, `600 11px ${fam('mono')}`, `500 11px ${fam('mono')}`,
  ]
  // THE THREE THAT ARE NOT ALWAYS NEEDED, AND WERE ALWAYS FETCHED.
  //
  // The share card is the only thing in this app that asks the Font Loading API
  // for the handwriting, Bengali and Devanagari faces — nothing else draws with
  // them — so opening the picture panel fetched all three, plus the Latin
  // subsets of the two Indic families, whatever the quote was written in. That
  // is around a third of a megabyte, on a screen the reader opened to look at
  // one English sentence, and it was the first thing between the click and a
  // usable dialog.
  //
  // `sample` is the text the card is about to set. Absent, everything loads —
  // the old behaviour, for a caller that cannot say. Given, the Indic faces are
  // asked for only when their script is actually present, and the hand face
  // only when there is a note to write in it.
  const all = sample === undefined
  if (all || sample.hand) faces.push(`22px ${fam('hand')}`)
  const text = all ? '' : String(sample.text || '')
  if (all || BENGALI.test(text)) faces.push(`12px ${fam('bengali')}`)
  if (all || DEVANAGARI.test(text)) faces.push(`12px ${fam('devanagari')}`)
  // The second argument narrows the request to the characters that will be
  // drawn, so a family with a dozen unicode-range subsets sends the one needed
  // rather than all of them.
  return Promise.all(
    faces.map((f) => (text ? document.fonts.load(f, text) : document.fonts.load(f)).catch(() => {})),
  ).then(() => {})
}

// readTheme snapshots the canvas-safe colours off <html> (theme.js writes them
// as inline custom properties). --accent is the raw hex (unlike --accent-ui,
// which theme.js may set to a color-mix() that canvas can't parse).
export function readTheme() {
  const root = typeof document !== 'undefined' ? document.documentElement : null
  const cs = root ? getComputedStyle(root) : null
  const v = (name, fallback) => {
    const raw = cs ? cs.getPropertyValue(name).trim() : ''
    return raw || fallback
  }
  return {
    dark: root ? root.dataset.theme === 'dark' : false,
    materialSet: root ? root.dataset.matSet || '' : '',
    bg: v('--bg', '#F4EDDE'),
    cardTop: v('--card-top', '#FFFFFC'),
    cardBottom: v('--card-bottom', '#FCF8ED'),
    ink: v('--ink', '#221C16'),
    soft: v('--soft', '#6A5F50'),
    faint: v('--faint', '#8A7C68'),
    line: v('--line', '#E4DAC7'),
    amber: v('--amber', '#BE8A4E'),
    accent: v('--accent', '#B4482D'),
    inkBorder: v('--ink-border', 'rgba(41,38,29,.6)'),
  }
}

// hexToRgba turns an #RRGGBB (or #RGB) hex into an rgba() string canvas accepts.
// Exported for testing (test/pure/quote-image.test.js); nothing outside this
// module uses it.
export function hexToRgba(hex, a) {
  let h = String(hex).trim().replace('#', '')
  if (h.length === 3) h = h.split('').map((c) => c + c).join('')
  const n = parseInt(h, 16)
  if (Number.isNaN(n) || h.length !== 6) return `rgba(180,72,45,${a})`
  return `rgba(${(n >> 16) & 255}, ${(n >> 8) & 255}, ${n & 255}, ${a})`
}

function roundRectPath(ctx, x, y, w, h, r) {
  const rad = Math.max(0, Math.min(r, w / 2, h / 2))
  ctx.beginPath()
  ctx.moveTo(x + rad, y)
  ctx.arcTo(x + w, y, x + w, y + h, rad)
  ctx.arcTo(x + w, y + h, x, y + h, rad)
  ctx.arcTo(x, y + h, x, y, rad)
  ctx.arcTo(x, y, x + w, y, rad)
  ctx.closePath()
}

// ---- the mark ---------------------------------------------------------------
//
// The app's own logo, DRAWN rather than loaded. public/mark.svg is same-origin
// and an <img> would not taint the canvas, but it would make the one part of the
// card that says where the picture came from the one part that needs a network
// round-trip to be correct. The portraits can afford that — they arrive and the
// card redraws — and a wordmark cannot: a PNG exported in the first half-second
// would be the copy that goes out, with the brand missing from it.
//
// So it is geometry, in the SVG's own 256 viewBox coordinates: the speech bubble
// and its tail, the two ৭-shaped quote glyphs, and the punch-card column down
// the right edge. The gradients, the ink hairline and the displacement filter
// that roughens the real file are all left out — none of them is legible at
// 20px, and each would be a second definition of the logo to keep in step.
const MARK_RED = '#B4482D' // mark.svg
const MARK_RED_DARK = '#D8613D' // mark-dark.svg — lifted so it reads on a dark card
const MARK_CREAM = '#F4EDDE'

// drawMark paints the mark with its INK at (x, y) — not the SVG's canvas, which
// carries ~1.7px of padding at this size and would leave the logo hanging off
// the text column it is supposed to line up with. `size` still scales the 256
// box, so the drawn shape is a little under `size` on both axes.
//
// Deliberately built from the same primitives the rest of this file uses
// (roundRectPath, arc, a stroked line) rather than a Path2D or a transform, so
// it draws on any 2D context the card already draws on.
function drawMark(ctx, x, y, size, dark) {
  const k = size / 256
  const px = (v) => x + (v - 21.43) * k
  const py = (v) => y + (v - 23.37) * k
  ctx.save()
  ctx.fillStyle = dark ? MARK_RED_DARK : MARK_RED
  roundRectPath(ctx, px(21.43), py(23.37), 213.14 * k, 178.04 * k, 44.51 * k)
  ctx.fill()
  // The tail, which is what makes it a speech bubble rather than a rounded
  // rectangle. Drawn as its own triangle overlapping the body, so the two never
  // need a seam painted between them.
  ctx.beginPath()
  ctx.moveTo(px(84), py(190))
  ctx.lineTo(px(128), py(190))
  ctx.lineTo(px(78), py(229))
  ctx.closePath()
  ctx.fill()
  // The two quote glyphs: a bowl with a flick off its shoulder.
  ctx.fillStyle = MARK_CREAM
  ctx.strokeStyle = MARK_CREAM
  ctx.lineWidth = 13 * k
  ctx.lineCap = 'round'
  for (const cx of [72, 152]) {
    ctx.beginPath()
    ctx.arc(px(cx), py(128), 31 * k, 0, Math.PI * 2)
    ctx.fill()
    ctx.beginPath()
    ctx.moveTo(px(cx + 13), py(104))
    ctx.lineTo(px(cx + 6), py(74))
    ctx.stroke()
  }
  // The punch-card column down the right edge.
  for (const ry of [45.39, 82.72, 120.05, 157.38]) {
    roundRectPath(ctx, px(197.24), py(ry), 22 * k, 22 * k, 6.8 * k)
    ctx.fill()
  }
  ctx.restore()
}

// flowRuns lays a sequence of {text, font} runs onto lines that fit maxWidth,
// keeping each run's font (so bold author + italic title can share a line and
// still wrap). Returns lines, each an array of {text, font, w} segments. Widths
// are measured off ctx.font — unaffected by the canvas transform — so they stay
// valid after the canvas is resized between the measure and draw phases.
// Exported for testing (test/pure/quote-image.test.js): it only ever touches
// ctx.font/ctx.measureText, so it can be driven by a fake ctx with no canvas.
export function flowRuns(ctx, runs, maxWidth) {
  const tokens = []
  for (const run of runs) {
    // Honour explicit newlines as HARD breaks (a quote's own paragraphs / speaker
    // turns): split on \n first, then whitespace-tokenise each segment. A `br`
    // token flushes the current line, so blank lines survive as paragraph gaps.
    const segments = String(run.text).split('\n')
    segments.forEach((segment, si) => {
      if (si > 0) tokens.push({ br: true })
      for (const piece of segment.split(/(\s+)/)) {
        if (piece === '') continue
        tokens.push({ text: piece, font: run.font, space: /^\s+$/.test(piece) })
      }
    })
  }
  const lines = []
  let line = []
  let lineW = 0
  for (const t of tokens) {
    if (t.br) { lines.push(line); line = []; lineW = 0; continue }
    ctx.font = t.font
    const w = ctx.measureText(t.text).width
    if (t.space) {
      if (lineW === 0) continue // no leading space on a fresh line
      line.push({ text: t.text, font: t.font, w })
      lineW += w
      continue
    }
    // A single token wider than the whole line (a long URL, a run-on) is broken
    // by character so it can never bleed past the card edge.
    if (w > maxWidth) {
      if (line.length) { lines.push(line); line = []; lineW = 0 }
      let s = t.text
      while (s.length) {
        let i = 1
        while (i < s.length && ctx.measureText(s.slice(0, i + 1)).width <= maxWidth) i++
        const chunk = s.slice(0, i)
        lines.push([{ text: chunk, font: t.font, w: ctx.measureText(chunk).width }])
        s = s.slice(i)
      }
      continue
    }
    if (lineW > 0 && lineW + w > maxWidth) {
      // drop a trailing space left on the line before wrapping
      while (line.length && line[line.length - 1].space === undefined && /^\s+$/.test(line[line.length - 1].text)) {
        lineW -= line.pop().w
      }
      lines.push(line)
      line = []
      lineW = 0
    }
    line.push({ text: t.text, font: t.font, w })
    lineW += w
  }
  if (line.length) lines.push(line)
  return lines
}

// ---- credit-face portraits ---------------------------------------------
// The author / actor faces drawn on the card mirror the app's overlapping
// face chips (first credited on top). Images are same-origin cover-route URLs
// (see coverImgURL), so drawing them never taints the canvas. They load lazily
// into a module cache; the share panel awaits loadFaceImages() then redraws, so
// the first paint may lack faces and the redraw fills them in without shifting
// the layout — the row's height is reserved whenever there are faces to show.
const faceCache = new Map() // url -> HTMLImageElement | null (null = failed)

// loadFaceImages resolves once every not-yet-cached url has loaded (or failed);
// best-effort and never rejects, so a blocked portrait just leaves a blank disc.
// One tile at a time, cached by URL, and deliberately a separate cache from the
// faces': a face is per-quote and a tile is per-material, so they turn over at
// completely different rates and sharing one map would evict the tile every time a
// different quote was shared.
const tileCache = new Map()

export function loadTileImage(url) {
  if (!url) return Promise.resolve(null)
  if (tileCache.has(url)) return Promise.resolve(tileCache.get(url))
  return new Promise((res) => {
    const img = new window.Image()
    img.onload = () => {
      tileCache.set(url, img)
      res(img)
    }
    img.onerror = () => {
      // A missing tile draws the card flat rather than not at all. The texture is
      // the least load-bearing thing on a quote card.
      tileCache.set(url, null)
      res(null)
    }
    img.src = url
  })
}

export function tileImage(url) {
  return url ? tileCache.get(url) || null : null
}

export function loadFaceImages(urls) {
  const missing = (urls || []).filter((u) => u && !faceCache.has(u))
  if (!missing.length) return Promise.resolve()
  return Promise.all(
    missing.map(
      (u) =>
        new Promise((res) => {
          const img = new window.Image()
          img.onload = () => {
            faceCache.set(u, img)
            res()
          }
          img.onerror = () => {
            faceCache.set(u, null)
            res()
          }
          img.src = u
        }),
    ),
  ).then(() => {})
}

// drawImageCover paints img into the dx,dy,dw,dh box with object-fit: cover
// (cropped to fill). `top` is the share of a tall picture's cut taken off the top: the middle, unless a face.
function drawImageCover(ctx, img, dx, dy, dw, dh, top = 0.5) {
  const ir = img.width / img.height
  const r = dw / dh
  let sw, sh, sx, sy
  if (ir > r) {
    sh = img.height
    sw = sh * r
    sx = (img.width - sw) / 2
    sy = 0
  } else {
    sw = img.width
    sh = sw / r
    sx = 0
    sy = (img.height - sh) * top
  }
  ctx.drawImage(img, sx, sy, sw, sh, dx, dy, dw, dh)
}

// ---- the portrait backdrop --------------------------------------------------
//
// The person whose words these are, bled in from the card's edge and faded out
// before the text starts. One credited name enters from the LEFT; two, and they
// take a side each with the words between them — which is the shape a
// conversation has, and the reason the second face goes right rather than beside
// the first. THREE OR MORE line up along the bottom instead (LINEUP_MAX below):
// a card has two edges, and the third person was being dropped.
//
// `model.swap` reverses the order, which is the reader's answer to "that is the
// wrong way round" — and there is no way for the card to know which way round is
// right, because it depends on the line.
//
// PORTRAIT_ALPHA is where legibility is decided, so it is a constant with a name
// rather than a number inside the gradient. At the outer edge the image is at
// this alpha; by PORTRAIT_FADE of its own width it is gone. The fade is applied
// as a real alpha mask (destination-out on an offscreen canvas) rather than by
// painting the card colour over the top — the card's face is a vertical
// gradient, so a flat overlay would leave a seam exactly where the fade ends,
// which is the one place a viewer is already looking.
const PORTRAIT_W = 0.46 // share of the card width one portrait may occupy
const PORTRAIT_ALPHA = 0.5 // strength at the outer edge
const PORTRAIT_FADE = 0.88 // fraction of the portrait's width the fade spans
const PORTRAIT_TINT = 0.55 // how far the quote's colour pulls the portrait's hue

// ---- the photograph's tonal range -------------------------------------------
//
// THE HALO WAS NEVER GOING TO BE ENOUGH ON ITS OWN, and the arithmetic says so:
// a dark shoulder under a 0.62-alpha portrait leaves the credit line at 1.35:1
// against its own ink, and the footer at 1.14:1 — a WCAG floor of 4.5:1 puts
// both of them at "not text, texture". A glow around each letter gives the type
// back a few pixels of paper; it cannot give it back the paper's contrast.
//
// So the picture meets the words halfway. The buffer is washed with the card's
// own colour before it is masked, which RAISES THE FLOOR in light mode and
// lowers the ceiling in dark: the photograph stops being a full-range image and
// becomes a band the ink can beat everywhere, rather than in most places and not
// on an eyebrow. It is the scrim that the card comment rules out — and it works
// here for the reason it fails there, because it goes on INSIDE the portrait's
// own buffer, ahead of the alpha mask, so it fades out with the face instead of
// ending in a hard line partway across a gradient.
//
// The face survives it. A portrait at 0.5 over paper is already a suggestion of
// a person rather than a photograph of one, and compressing what is left costs
// far less than the reader loses to a name they cannot read.
const PORTRAIT_WASH = 0.3
// LIGHT MODE GETS LESS OF BOTH. The wash and the alpha were tuned against dark
// photographs on dark paper; on paper, a pale photograph (white clothes, a pale
// studio ground) under a 30% wash at 0.5 alpha is under a fifth of itself and
// disappears. Dark ink beats a mid-tone easily, so the light card can afford
// a much stronger picture.
const PORTRAIT_ALPHA_LIGHT = 0.8
const PORTRAIT_WASH_LIGHT = 0.08

// ---- more than two people ---------------------------------------------------
//
// A card has two edges, so the side-bleed layout has room for exactly two faces
// and silently dropped the third. Three or more is a real case — a scene between
// four characters, a panel, a band — and the answer is not a third edge: it is the
// team photograph. The faces line up along the BOTTOM of the card, one cell each,
// fading upward into the paper, and the words go on sitting where they sat.
//
// It is not an option the reader picks. "Backdrop" is already the answer to "how
// should these people appear"; how many of them there are is a fact about the
// quote, not a second question, and a control offering a two-sided layout for
// five faces would be offering a worse picture on purpose.
// The SAME cap the credit chips use (FACE_MAX below), rather than a number of its
// own. The two draw the same people two ways, so a picture that showed fewer of
// them than the chips would is the third-face bug again one layer up — and any
// number here is arbitrary, so it may as well be the one already chosen.
const LINEUP_MAX = 5
const LINEUP_H = 0.52 // share of the card height the band occupies

// ---- the halo under the words ----------------------------------------------
//
// A photograph is not a background colour. It has its own lights and darks, and
// the same ink that reads cleanly on paper vanishes into a shoulder or an eye —
// not all of it, which would at least be obvious, but a word here and a word
// there, which is worse in the one place the whole app is about reading a line
// exactly as it was written.
//
// So every word on a backdrop card carries a halo of the card's own surface
// colour: the type gets back, locally, the paper it was designed for. It is set
// as a shadow with NO OFFSET, which makes it a glow around each letter rather
// than a drop shadow beneath it — an offset shadow says "this text is floating
// above a picture", and the text is meant to be ON the card, not over it.
//
// The card colour is the right halo in both modes without a branch: in light
// mode dark ink gets a pale surround, in dark mode pale ink gets a dark one.
// Which is also why it is drawn only where there IS an image — on a plain card
// the paper is already exactly this colour, so it would cost a blur pass per
// line to composite something invisible.
//
// A HALO HAS TO HUG THE LETTERFORM, and a letterform is not one size. This was a
// flat 8px for everything, which is two different failures at once: around the
// 27px quote it is a tight outline, and around the 11.5px meta line it is a wash
// wider than the type is tall, spreading the same alpha over four times the area
// and leaving the small print — the exact text that was hardest to read — with
// the weakest surround on the card. So the radius is a share of the type size,
// and each block carries the size it is set in.
const HALO_RATIO = 0.5
const HALO_MIN = 4
const HALO_ALPHA = 0.7
// AND IT IS PAINTED MORE THAN ONCE. One pass of a translucent glow tints what is
// behind the word without ever covering it. Laying the same pass down three times
// compounds towards opacity immediately around the glyph (1 - 0.3³ ≈ 0.97) while the
// outer falloff, where each pass contributes least, stays as soft as it was. That is
// the difference between type that is tinted and type that is on paper.
const HALO_PASSES = 3

// ---- and it is ONE BLUR, not one per word ----------------------------------
//
// THE REPORT: "clicking share shows a 'slowing down' message from the browser,
// the backdrop takes 5-10s to render". It was never the photograph. Measured in
// Firefox, the whole portrait pipeline — cover-crop of a full-resolution scan,
// the `color` blend, the wash, the alpha mask — costs 13ms and does not care how
// large the source is. A card's worth of text costs 17ms to paint bare.
//
// The same text with the halo on cost 1,350ms, and the reason is arithmetic: the
// glow was a canvas SHADOW, set on the context and paid for once per fillText, and
// there are three passes per line and forty-odd lines on a full card. That is ~120
// separate blurs for one picture, and the panel draws the card twice for every
// toggle. It is also why only the backdrop was slow — the halo is switched on by
// the photograph and by nothing else.
//
// A blur does not have to be bought by the word. Every word that wants a halo is
// painted ONCE into an offscreen layer, the layer is recoloured to the card's
// surface in a single operation, blurred ONCE, and then composited under the words
// HALO_PASSES times — which compounds exactly as three shadowed fillTexts did,
// because it is the same three translucent passes over the same shape.
//
// The layer is built at 1× while the card draws at DPR×. A glow carries no detail
// finer than its own radius, so the resolution it is blurred at is not the
// resolution it has to be seen at, and 1× is a quarter of the pixels. Measured, the
// three together — one blur, at 1×, composited rather than re-shadowed — take a
// card of text from 1,603ms to 177ms.
//
// THE RADIUS IS QUANTISED, and that is the last of the cost. A blur is paid for per
// layer, so a card whose type comes in four sizes would buy four layers to keep
// 14px of glow distinct from 11px of it — a difference no reader can see through a
// blur. Rounding to the nearest HALO_STEP collapses this card's sizes to two, and
// the halo still follows the letterform in the way HALO_RATIO exists to make it:
// small print keeps a tight surround and the quote keeps a wide one.
const HALO_STEP = 6

function haloRadius(px) {
  return Math.max(HALO_MIN, Math.round((px * HALO_RATIO) / HALO_STEP) * HALO_STEP)
}

// haloLayer paints `draw` into an offscreen buffer, flattens the whole buffer to
// `surface`, blurs it once, and hands it back to be composited under the words.
//
// source-in is what makes the recolour one operation: it keeps the alpha that was
// drawn and replaces every colour under it, so the layer becomes a silhouette of
// the text in the card's own paper — whatever colours the text was actually set in.
// The halo has to be the SURFACE colour and not the ink; a glow the colour of the
// ink is a fattened, smeared letterform, which reads as a bad font at a glance and
// does nothing for contrast, because contrast is the difference between the text
// and what is behind it.
//
// The blur goes into a SECOND buffer because `filter` applies per drawImage: left
// set during the composite loop it would buy HALO_PASSES blurs instead of one,
// which is the bug this whole mechanism exists to remove, one level down.
function haloLayer(w, h, radius, surface, draw) {
  if (typeof document === 'undefined') return null
  const lay = document.createElement('canvas')
  lay.width = Math.max(1, Math.ceil(w))
  lay.height = Math.max(1, Math.ceil(h))
  const lctx = lay.getContext('2d')
  if (!lctx) return null
  draw(lctx)
  lctx.globalCompositeOperation = 'source-in'
  lctx.fillStyle = surface
  lctx.fillRect(0, 0, lay.width, lay.height)
  lctx.globalCompositeOperation = 'source-over'

  const out = document.createElement('canvas')
  out.width = lay.width
  out.height = lay.height
  const octx = out.getContext('2d')
  if (!octx) return null
  // Read the filter back rather than hoping, the same check the portrait's `color`
  // blend makes: an unsupported value is silently ignored, and the fall-through here
  // is an unblurred silhouette — a hard-edged surround, which is a worse halo but
  // still a legible one, rather than nothing at all.
  const want = `blur(${radius}px)`
  let blurred = false
  try {
    octx.filter = want
    blurred = octx.filter === want
  } catch {
    blurred = false
  }
  octx.drawImage(lay, 0, 0)
  if (blurred) octx.filter = 'none'
  return out
}

// ---- ink on a photograph ----------------------------------------------------
//
// `soft` and `faint` are HIERARCHY colours, and on the card's own paper that is
// exactly what they do: a credit set two steps down from the quote reads as a
// credit before it is read as words. Over a photograph they are not a hierarchy,
// they are a dropout — 1.35:1 for the book's name and 1.14:1 for the footer,
// which is the complaint this whole change answers.
//
// So on a backdrop card the secondary inks step up one: the credit takes the
// quote's ink, the footer takes the credit's. NOTHING IS LOST, because the
// hierarchy here was never carried by colour alone — the quote is 27px italic,
// the credit is 15px, the meta line is 11.5px mono in caps with a point of
// letter-spacing. Those go on saying which is which on a card where colour has
// been spent on being legible instead.
// ONE INK, once there is a photograph. Stepping the credit up and leaving the
// footer one behind still measured 4.41:1 for the footer over a dark portrait,
// because what limits that line is the colour it is set in and not the picture
// behind it — raising the wash by a fifth moved it by nothing at all. Over a
// photograph the card therefore has a single ink, and size and weight carry the
// hierarchy on their own: 27px italic, 15px, 11.5px mono in caps. On paper the
// three tones come back, because there quiet is affordable and a credit that
// recedes is worth having.
function inksFor(theme, backdrop) {
  return backdrop
    ? { ink: theme.ink, soft: theme.ink, faint: theme.ink }
    : { ink: theme.ink, soft: theme.soft, faint: theme.faint }
}

// fadedPortrait renders one image into an offscreen canvas of (w × h), cropped
// to fill, optionally tinted, and erases it towards `dir` ('right' fades out
// rightwards, 'up' fades out upwards for the bottom line-up). Returns null when
// the image has not loaded — a missing portrait
// must draw NOTHING rather than a grey block, because the caller redraws when it
// arrives and a placeholder would flash on every share.
//
// ORDER MATTERS, THREE TIMES now. The tint goes on while the buffer is still
// fully opaque, so it colours the photo rather than the shape the fade will
// leave behind; the wash (`surface`, see PORTRAIT_WASH) goes on after it, so it
// compresses the tinted picture rather than being tinted itself; and the mask
// goes on last, so both of them fade out with the face instead of surviving as
// a coloured rectangle after it.
// THE BUFFER IS BUILT ONCE PER SHAPE, NOT ONCE PER DRAW.
//
// Everything below — the cover-crop of a full-resolution photograph into a
// 590×1000 box, a non-separable `color` blend across all of it, a wash, and an
// alpha mask — is redone from scratch on every call, and the share panel calls
// redraw FOUR times for one toggle: once immediately, then again as the fonts,
// the faces and the material tile each resolve. With a portrait staged at its
// original size (the picture search hands over the full-size URL on purpose,
// because the thumbnail is only what the page is allowed to DRAW), that is four
// resamples of a photograph that may be 4000px on its long edge, and the page
// stops for seconds with nothing on screen to say why.
//
// Keyed by the image itself, in a WeakMap, so a portrait that is never drawn
// again is collected with its buffers instead of pinning a canvas per person
// for the life of the tab. The inner key is every argument that changes a
// pixel; miss it and the cache would serve one person's crop for another's box.
let portraitCache = new WeakMap()
const PORTRAIT_CACHE_MAX = 6 // one card draws at most five faces, plus a spare

// A SEAM, because a cache is state and a test that draws the same card twice is
// otherwise measuring the first draw both times — which is not a hypothetical:
// the portrait tests each assert the OPERATIONS a draw performs, and a hit
// performs none of them. A WeakMap cannot be cleared, so it is replaced.
export function clearPortraitCache() {
  portraitCache = new WeakMap()
  sigCache = new WeakMap()
}

function fadedPortrait(img, w, h, dir, tint, surface, url, wash = PORTRAIT_WASH) {
  if (!img || !w || !h) return null
  // The url is in the key as well as the image, because the image alone is not
  // an identity: faceCache holds one Image per url in the app, but a caller (a
  // test's stub, a future cache that dedupes identical bytes) may hand the same
  // object for two people, and serving one person's crop for another's is the
  // one way this cache could be WRONG rather than merely stale.
  const key = `${url || ''}|${Math.ceil(w)}x${Math.ceil(h)}|${dir}|${tint || ''}|${surface || ''}|${wash}`
  let byShape = portraitCache.get(img)
  if (byShape) {
    const hit = byShape.get(key)
    if (hit) return hit
  } else {
    byShape = new Map()
    portraitCache.set(img, byShape)
  }
  const off = document.createElement('canvas')
  off.width = Math.ceil(w)
  off.height = Math.ceil(h)
  const octx = off.getContext('2d')
  if (!octx) return null

  drawImageCover(octx, img, 0, 0, off.width, off.height)

  // The quote's own colour, carried into the portrait. `color` is the blend
  // that keeps the destination's LUMA and takes the source's hue — a duotone,
  // so the face stays a face — and it is a CSS blend mode rather than a
  // Porter-Duff operator, which not every canvas implements. Setting an
  // unsupported value is silently ignored, so this reads the property back
  // instead of hoping: without the check the fall-through is `source-over`,
  // which paints a flat slab of colour over the person.
  if (tint) {
    octx.globalCompositeOperation = 'color'
    const duotone = octx.globalCompositeOperation === 'color'
    if (!duotone) octx.globalCompositeOperation = 'source-atop'
    octx.globalAlpha = duotone ? PORTRAIT_TINT : PORTRAIT_TINT * 0.6
    octx.fillStyle = tint
    octx.fillRect(0, 0, off.width, off.height)
    octx.globalAlpha = 1
  }

  // The wash. `source-over` and not `source-atop` because the buffer is still
  // fully opaque here (drawImageCover fills it edge to edge), so the two are the
  // same operation — and this one is implemented everywhere.
  if (surface) {
    octx.globalCompositeOperation = 'source-over'
    octx.globalAlpha = wash
    octx.fillStyle = surface
    octx.fillRect(0, 0, off.width, off.height)
    octx.globalAlpha = 1
  }

  // destination-out with a gradient of alphas: an opaque stop erases what is
  // under it, a transparent one keeps it. The gradient runs from the card's
  // OUTER edge inwards, so the stops read in the direction the fade travels
  // whichever side the portrait is on.
  const g = dir === 'up'
    // Vertical, from the card's BOTTOM edge upwards — the same statement one axis
    // over, which is why it is a third value here rather than a second function.
    ? octx.createLinearGradient(0, off.height, 0, 0)
    : dir === 'right'
      ? octx.createLinearGradient(0, 0, off.width, 0)
      : octx.createLinearGradient(off.width, 0, 0, 0)
  // The knee moved EARLY, and the reason is a coordinate. The words start one
  // card-padding in from the edge — about 12% across a portrait this wide — and
  // the old plateau ran to 14%, so the photograph was at its full strength for
  // precisely the span the credit line begins in, and had shed under a tenth of
  // it by the first letter. The fade now starts before the text does and is half
  // gone by the third of the way across, which is where most of a credit sits.
  g.addColorStop(0, 'rgba(0,0,0,0)')
  g.addColorStop(1 - PORTRAIT_FADE, 'rgba(0,0,0,0)')
  g.addColorStop(0.34, 'rgba(0,0,0,0.55)')
  g.addColorStop(0.62, 'rgba(0,0,0,0.86)')
  g.addColorStop(1, 'rgba(0,0,0,1)')
  octx.globalCompositeOperation = 'destination-out'
  octx.fillStyle = g
  octx.fillRect(0, 0, off.width, off.height)

  // Bounded, and oldest-first: the Map preserves insertion order, so the first
  // key it yields is the one least recently ADDED. A card can only be showing a
  // few shapes at once, and the alternative — no bound — keeps a full-size
  // buffer alive for every window width the reader has ever dragged through.
  if (byShape.size >= PORTRAIT_CACHE_MAX) byShape.delete(byShape.keys().next().value)
  byShape.set(key, off)
  return off
}

// buildModel turns the share payload + the chosen fields into the drawable
// blocks — mirroring buildShareText's selection so the image shows exactly what
// the text formats would.
//
// `colorHex` is the quote's highlight colour, and passing null is how the image
// says "no colour" — the caller decides, because the colour is an option on the
// image rather than a property of the quote. It reaches the card two ways and
// only ever one at a time: as the edge stripe beside the words on a plain card,
// or as the hue of the portrait on a backdrop card. See hasBar.
export function buildModel(share, selected, colorHex) {
  const quote = selected.quote && share.quote ? share.quote : ''
  const translation = selected.translation && share.translation ? share.translation : ''
  const attribution = (share.attribution || [])
    .filter((a) => selected[a.id] && a.value)
    .map((a) => ({ text: a.value, emphasis: a.emphasis }))
  const meta = (share.meta || [])
    .filter((m) => selected[m.id] && m.value)
    // `phrase` is the whole clause with a {value} hole — see share.jsx, where the
    // "played by …" credit stopped being a prefix glued onto a name.
    .map((m) => (m.phrase ? t(m.phrase, { value: m.value }) : m.value))
  const tags = selected.tags && share.tags ? share.tags : []
  const note = selected.note && share.note ? share.note : ''
  // Credit faces (author / actor portraits) ride with their credit toggle:
  // `facesFor` names the field ('author' | 'actor') whose checkbox gates them,
  // so unchecking Author/Actor drops the faces too. Each face is {name, url}.
  const showFaces = !share.facesFor || selected[share.facesFor]
  const faces = showFaces ? share.faces || [] : []
  // facesFor names the credit the faces hang inline beside: 'author' → the
  // attribution line (— Author, Title), 'actor' → the meta line (played by …).
  //
  // `portrait` asks for the same people again as a backdrop — see drawPortraits.
  // It rides the same `faces` array rather than a second source, so unchecking
  // the credit drops the backdrop with the discs. There is no portrait without
  // an attribution.
  return {
    quote, translation, attribution, meta, tags, note, faces,
    facesFor: share.facesFor || null,
    // WHICH SIDE THE FIRST PERSON TAKES. The first credited name has always
    // entered from the left, which is right until the picture is of a
    // conversation and the reader knows which way round it should read. One flag
    // rather than a per-face side: two sides and an order is one bit.
    //
    // It rides `faces` like `portrait` does, so it is meaningless — and false —
    // when there is nobody to swap.
    swap: !!share.swap && faces.length > 0,
    colorHex: colorHex || null,
    portrait: !!share.portrait && faces.length > 0,
    // A PERSON'S SIGNATURE, {name, url}, drawn in the footer's bottom right. It is
    // the share dialog's to offer or not (share.jsx), so it arrives here already
    // decided: present means draw it.
    // It rides its credit toggle as the faces do: unchecking the author drops it.
    signature: showFaces && share.signature && share.signature.url ? share.signature : null,
  }
}

// Line heights + tag metrics, shared by the measure and draw phases.
const QLH = 38, ALH = 23, MLH = 19, NLH = 28
// The translation's line height. Between the quote's and the attribution's,
// because it is the quote said again rather than a credit about it.
const TLH = 28
const TAG_H = 24, TAG_PADX = 10, TAG_GAP = 7
const FOOTER_H = 34 // hairline + the mark/credit block
const MARK_SIZE = 20 // the logo's box in the footer
// The share of that box the drawn logo actually occupies vertically: the mark's
// ink runs from y=23.37 to y=229.3 of the SVG's 256 grid, and the rest is the
// file's own padding. Named because the footer LINES THE MARK UP against text and
// cannot do that against a box that is 20% air.
const MARK_INK = (229.3 - 23.37) / 256
// The cap height of FONTS.foot, as a share of its 14px. Newsreader's capitals
// reach about 0.7em, and the credit line is centred on that band rather than on
// the em box — an em box includes the descender space, so centring against it
// pushes anything beside the words visibly high.
const FOOT_CAP = 14 * 0.7
const FACE_SIZE = 34, FACE_MAX = 5 // credit portraits: disc size + how many fit

// THE SIGNATURE, IN THE FOOTER'S BOTTOM RIGHT CORNER — the row the Tippani mark and
// wordmark sit in, which is drawn from the left, so the right end of it is free.
//
// NO TALLER THAN THE ROW UNDER THE HAIRLINE, which is the footer less the ten pixels
// it starts into it, and no wider than the room the wordmark leaves: a signature that
// grew past either would read as a second footer. It is scaled down to fit, never
// up, and drawn nowhere at all where there is less than a glance of room.
//
// IT IS INK ON TRANSPARENCY (the server cleaned it), so it is filled with the card's
// own ink: the same signature reads on every theme and the card still has one colour
// of type.
const SIG_PAD = 2
let sigCache = new WeakMap() // image -> Map(key -> canvas); reset with the portraits

function tintedSignature(img, w, h, ink) {
  const key = Math.ceil(w) + 'x' + Math.ceil(h) + '|' + ink
  let byShape = sigCache.get(img)
  if (byShape) {
    const hit = byShape.get(key)
    if (hit) return hit
  } else {
    byShape = new Map()
    sigCache.set(img, byShape)
  }
  // AT THE CARD'S OWN RESOLUTION, NOT THE LOGICAL ONE. The card is drawn at DPR×, so
  // a w×h canvas is stretched 2× when it lands and every hairline stroke of a
  // signature turns into a stipple of dots. And a signature is a large image going
  // into ~22px, which one drawImage step samples rather than averages — so it is
  // halved down in steps, each of which is a true average.
  const off = document.createElement('canvas')
  off.width = Math.ceil(w * DPR)
  off.height = Math.ceil(h * DPR)
  const octx = off.getContext('2d')
  if (!octx) return null
  octx.imageSmoothingEnabled = true
  octx.imageSmoothingQuality = 'high'
  let src = img
  let sw = img.width, sh = img.height
  while (sw / 2 >= off.width && sh / 2 >= off.height) {
    const step = document.createElement('canvas')
    step.width = Math.max(1, Math.floor(sw / 2))
    step.height = Math.max(1, Math.floor(sh / 2))
    const sctx = step.getContext('2d')
    if (!sctx) break
    sctx.imageSmoothingEnabled = true
    sctx.imageSmoothingQuality = 'high'
    sctx.drawImage(src, 0, 0, step.width, step.height)
    src = step
    sw = step.width
    sh = step.height
  }
  octx.drawImage(src, 0, 0, off.width, off.height)
  // source-in keeps the signature's alpha and replaces its colour: Porter-Duff, so
  // implemented wherever the canvas is, unlike the blend modes the portrait wants.
  octx.globalCompositeOperation = 'source-in'
  octx.fillStyle = ink
  octx.fillRect(0, 0, off.width, off.height)
  byShape.set(key, off)
  return off
}

function drawSignature(ctx, img, theme, rightEdge, footTop, leftLimit) {
  if (!img || !img.width || !img.height) return
  const rowH = FOOTER_H - 10
  let h = rowH - 2 * SIG_PAD
  let w = (img.width / img.height) * h
  const room = rightEdge - leftLimit
  if (w > room) {
    w = room
    h = (img.height / img.width) * w
  }
  if (w < 24 || h < 6) return
  const tinted = tintedSignature(img, w, h, hexToRgba(theme.ink, 0.88))
  if (!tinted) return
  ctx.drawImage(tinted, rightEdge - w, footTop + (rowH - h) / 2, w, h)
}

// fontPx pulls the size out of a CSS font shorthand, so the halo's radius is
// derived from the FONTS table itself rather than from a second copy of the same
// numbers beside it. A duplicate would go stale the first time a face was
// resized, and go stale SILENTLY: a mis-sized halo still draws, still looks like
// a halo, and only fails at the one job it has.
function fontPx(font, fallback = 15) {
  const m = /(\d+(?:\.\d+)?)px/.exec(String(font))
  return m ? Number(m[1]) : fallback
}

// facesOnAttribution says WHICH LINE a credit's portraits hang beside: the
// attribution ("— (o) Bose, Burma Radio broadcast") or the meta line
// ("Rick Blaine · played by (o) Humphrey Bogart").
//
// It is a named function rather than a condition inside the draw call because
// the draw call used to ask `facesFor !== 'actor'`, so any new credit kind
// landed on the attribution line by falling through a negative test. That was
// right for a standalone quote's speaker by luck, and would have been silently
// wrong for the next one. A credit is on the attribution line when it IS the
// attribution: a book's author, a quote's speaker. A film's is its title, so
// the actor hangs off the meta line instead.
const ATTRIBUTION_CREDITS = new Set(['author', 'speaker'])

export function facesOnAttribution(facesFor) {
  return ATTRIBUTION_CREDITS.has(facesFor || 'author')
}

// drawTextBlock paints wrapped `lines` inside a box whose top is `top`, seating
// each baseline within its line-height so text stays inside the block's height.
//
// `rtl` lays the lines from the box's right edge (`x + width`) leftwards.
function drawTextBlock(ctx, lines, x, top, lh, color, letterSpacing, rtl = false, width = 0) {
  if (letterSpacing) ctx.letterSpacing = letterSpacing
  ctx.fillStyle = color
  ctx.textBaseline = 'alphabetic'
  ctx.save()
  if (rtl) {
    ctx.direction = 'rtl'
    ctx.textAlign = 'right'
  }
  lines.forEach((line, i) => {
    let cx = rtl ? x + width : x
    const baseline = top + lh * i + lh * 0.76
    for (const seg of bidiRuns(ctx, line)) {
      ctx.font = seg.font
      ctx.fillText(seg.text, cx, baseline)
      cx += rtl ? -seg.w : seg.w
    }
  })
  ctx.restore()
  if (letterSpacing) ctx.letterSpacing = '0px'
}

// RIGHT-TO-LEFT TEXT CANNOT BE DRAWN A WORD AT A TIME. `flowRuns` cuts a line into
// words so it can wrap them, and placing each one left to right printed an Arabic
// sentence with its words in reverse order. A line holding any such letter is put
// back together, one string per font, so the canvas orders it as the page would.
const RTL_SCRIPTS = '\\p{Script=Arabic}\\p{Script=Hebrew}\\p{Script=Syriac}\\p{Script=Thaana}\\p{Script=Nko}\\p{Script=Adlam}'
const HAS_RTL = new RegExp(`[${RTL_SCRIPTS}]`, 'u')
const RTL_FIRST = new RegExp(`^\\P{L}*(?=\\p{L})[${RTL_SCRIPTS}]`, 'u')

function bidiRuns(ctx, line) {
  if (!line.some((seg) => HAS_RTL.test(seg.text))) return line
  const runs = []
  for (const seg of line) {
    const last = runs[runs.length - 1]
    if (last && last.font === seg.font) last.text += seg.text
    else runs.push({ ...seg })
  }
  for (const run of runs) {
    ctx.font = run.font
    run.w = ctx.measureText(run.text).width
  }
  return runs
}

// drawQuoteCard renders `model` onto `canvas` in the given `theme`. Two phases:
// wrap + measure into an ordered block list to find the height, resize the
// canvas (which clears it), then walk the same list to paint — so the measured
// height and the drawn layout can't drift. Read the result via toBlob/toDataURL.
export function drawQuoteCard(canvas, model, theme) {
  const ctx = canvas.getContext('2d')
  // THERE IS NO FILM VARIANT ANY MORE, and this is the one place that loses drawing
  // rather than gaining tokens. The sprocket rows, the amber border and the tighter
  // corner were film the AESTHETIC — a whole alternative look — and 3.0.0 replaces
  // two aesthetics with seven material sets on one palette per mode. Drawing seven
  // sets on a canvas would mean loading a tile, building a pattern and compositing
  // an overlay pass per export, asynchronously, inside a synchronous draw; that is a
  // feature, not a port. So the picture follows the mode, which is what the picker
  // now offers, and the Film assembly set shows in the app rather than in the export.
  const M = 22 // outer mat around the card
  const CP = 34 // padding inside the card
  const cardX = M
  const cardW = W - M * 2
  // The colour edge and the portrait tint are the SAME statement made two ways,
  // so a card never makes it twice: with a backdrop the quote's colour is the
  // hue of the portrait, and a stripe beside it would be a second, louder copy
  // of a thing already said across half the card.
  const hasBar = !!model.colorHex && !model.portrait
  const innerX = cardX + CP + (hasBar ? 8 : 0)
  const innerW = cardW - CP * 2 - (hasBar ? 8 : 0)

  // ONE condition, read everywhere: it decides that the photograph is painted,
  // that the words get their halo, AND which inks they are set in. Asking the
  // same question three times in three places is how a card ends up with a face
  // behind unhaloed text, or promoted ink on bare paper — neither of which
  // throws, and both of which are only visible to somebody looking for them.
  // It has to be settled here, before the measure phase, because the colour a
  // block is built with is now part of the answer.
  const backdrop = !!model.portrait && !!model.faces?.length
  const inks = inksFor(theme, backdrop)

  // ---- measure phase: build an ordered list of blocks ----
  const blocks = []
  const push = (b) => { if (b.height > 0) blocks.push(b) }

  let quoteH = 0 // the quote block's height — the colour edge spans only this
  if (model.quote) {
    const lines = flowRuns(ctx, [{ text: `“${model.quote}”`, font: FONTS.quote }], innerW)
    quoteH = lines.length * QLH
    push({ kind: 'text', lines, lh: QLH, color: inks.ink, px: fontPx(FONTS.quote), gap: 0, height: quoteH, rtl: RTL_FIRST.test(model.quote) })
  }
  // The translation, in the quote's own voice one size down: the same words in
  // another language are still the quote, so they are set as prose rather than
  // dropped into the mono meta strip. Unquoted, because the quotation marks
  // upstairs already opened and closed — a second pair reads as a second quote.
  //
  // ABOVE THE CREDIT AND BELOW THE QUOTE, which is where the proverb card puts
  // it, so the image and the card cannot disagree about what a proverb is.
  if (model.translation) {
    const lines = flowRuns(ctx, [{ text: model.translation, font: FONTS.translation }], innerW)
    push({ kind: 'text', lines, lh: TLH, color: inks.soft, px: fontPx(FONTS.translation), gap: 12, height: lines.length * TLH, rtl: RTL_FIRST.test(model.translation) })
  }
  // Credit faces hang inline to the LEFT of the name they belong to (the
  // attribution line for an author, the meta line for an actor): the block that
  // carries them indents its text past the overlapping disc cluster and grows to
  // at least the disc height, so the faces sit on the same line as the name.
  // No discs under a backdrop. The disc exists to put a face beside a name when
  // there is no other face on the card; with the portrait behind the words there
  // is one already, and a 34px crop of the same photograph next to a full-height
  // version of it reads as a mistake rather than as identification. The layout
  // reclaims the space too — the attribution line stops indenting past a cluster
  // that is not there.
  // THE CHIPS SWAP TOO, and this is the layout the request actually names. They
  // are an overlapping cluster drawn so the FIRST credited face sits on top, so
  // "swap" here means the same thing it means everywhere else — the other one
  // leads — rather than a side, which a cluster does not have.
  const faces = !model.portrait && model.faces?.length
    ? (model.swap ? [...model.faces].reverse() : model.faces).slice(0, FACE_MAX)
    : []
  const facesW = faces.length ? FACE_SIZE + (faces.length - 1) * (FACE_SIZE - Math.round(FACE_SIZE * 0.34)) : 0
  const onAttribution = facesOnAttribution(model.facesFor)
  const authorFaces = faces.length && onAttribution ? faces : null
  const actorFaces = faces.length && !onAttribution ? faces : null
  const FACE_GAP = 10
  if (model.attribution.length) {
    const runs = []
    model.attribution.forEach((p, i) => {
      runs.push({ text: i === 0 ? '— ' : ', ', font: FONTS.attrPlain })
      const font = p.emphasis === 'bold' ? FONTS.attrBold : p.emphasis === 'italic' ? FONTS.attrItalic : FONTS.attrPlain
      runs.push({ text: p.text, font })
    })
    // With author faces, the credit reads "— (o) Author, Title": the em-dash is
    // drawn first, the faces sit between it and the name, and the name text is
    // indented past both. Without faces the "— " stays part of the flowed runs.
    let pre = null
    let preW = 0
    let lead = 0
    let runsForFlow = runs
    if (authorFaces) {
      pre = '— '
      ctx.font = FONTS.attrPlain
      preW = ctx.measureText(pre).width
      lead = preW + facesW + FACE_GAP
      runsForFlow = runs.slice(1) // the leading "— " is drawn as `pre` instead
    }
    const lines = flowRuns(ctx, runsForFlow, innerW - lead)
    const textH = lines.length * ALH
    push({ kind: 'text', lines, lh: ALH, color: inks.soft, px: fontPx(FONTS.attrPlain), gap: 14, textH, lead, pre, preFont: FONTS.attrPlain, faceX: preW, leadFaces: authorFaces, height: Math.max(textH, authorFaces ? FACE_SIZE : 0) })
  }
  const metaText = model.meta.join('  ·  ').toUpperCase()
  if (metaText) {
    // Spacing is drawn for Latin capitals; it pulls Bengali and Devanagari off their headline.
    const ls = BENGALI.test(metaText) || DEVANAGARI.test(metaText) ? '0px' : '1px'
    const lead = actorFaces ? facesW + FACE_GAP : 0
    ctx.letterSpacing = ls
    const lines = flowRuns(ctx, [{ text: metaText, font: FONTS.meta }], innerW - lead)
    ctx.letterSpacing = '0px'
    const textH = lines.length * MLH
    push({ kind: 'text', lines, lh: MLH, color: inks.soft, px: fontPx(FONTS.meta), ls, gap: 6, textH, lead, leadFaces: actorFaces, height: Math.max(textH, lead ? FACE_SIZE : 0) })
  }
  if (model.note) {
    const lines = flowRuns(ctx, [{ text: model.note, font: FONTS.note }], innerW - 12)
    push({ kind: 'note', lines, lh: NLH, color: inks.ink, px: fontPx(FONTS.note), gap: 20, height: lines.length * NLH, rtl: RTL_FIRST.test(model.note) })
  }
  if (model.tags.length) {
    const rows = []
    let row = []
    let rowW = 0
    for (const tag of model.tags) {
      ctx.font = FONTS.tag
      const w = ctx.measureText(tag).width + TAG_PADX * 2
      if (row.length && rowW + w > innerW) { rows.push(row); row = []; rowW = 0 }
      row.push({ text: tag, w })
      rowW += w + TAG_GAP
    }
    if (row.length) rows.push(row)
    push({ kind: 'tags', rows, px: fontPx(FONTS.tag), gap: 18, height: rows.length * (TAG_H + TAG_GAP) - TAG_GAP })
  }

  let contentH = 0
  blocks.forEach((b, i) => { contentH += (i ? b.gap : 0) + b.height })
  const cardH = CP * 2 + contentH + 20 + FOOTER_H
  const H = Math.ceil(cardH + M * 2)

  // ---- draw phase ----
  // The drawing buffer is DPR×; the display size is left to CSS (width:100% /
  // height:auto), so the buffer's intrinsic W:H ratio scales the preview to fit
  // while toBlob still exports at full resolution.
  canvas.width = W * DPR
  canvas.height = H * DPR
  ctx.scale(DPR, DPR)

  // mat
  ctx.fillStyle = theme.bg
  ctx.fillRect(0, 0, W, H)

  // card + border
  const grad = ctx.createLinearGradient(0, M, 0, cardH + M)
  grad.addColorStop(0, theme.cardTop)
  grad.addColorStop(1, theme.cardBottom)
  const radius = 14
  ctx.save()
  ctx.shadowColor = 'rgba(0,0,0,0.28)'
  ctx.shadowBlur = 26
  ctx.shadowOffsetY = 12
  roundRectPath(ctx, cardX, M, cardW, cardH, radius)
  ctx.fillStyle = grad
  ctx.fill()
  ctx.restore()

  // ---- the material, on the canvas ----------------------------------------
  // THE PICTURE IS MADE OF WHAT THE APP IS MADE OF. This is the CSS operator
  // rebuilt with a pattern: the card colour is already down, then the coarse pass
  // at the material's own strength, then the fine pass composited `overlay` — the
  // same two scales and the same blend index.css uses, because a share that showed
  // a different material from the screen would be the artefact that leaves the app
  // disagreeing with the app.
  //
  // Inside the card's own clip, and BEFORE the border, so the grain stops at the
  // deckle edge and the border stays a crisp line over it rather than under grain.
  //
  // GUARDED ON createPattern, not on a browser check: the test harness stubs a
  // context with only the operations the card actually needs, and a card that
  // silently loses its texture in a headless run is a better failure than one that
  // throws. A tile that has not finished loading is the same case — the picture
  // draws flat and redraws when it arrives.
  const tile = theme.tile && theme.tile.img
  if (tile && typeof ctx.createPattern === 'function') {
    ctx.save()
    roundRectPath(ctx, cardX, M, cardW, cardH, radius)
    ctx.clip()
    for (const [px, blend] of [[theme.tile.coarse, 'source-over'], [theme.tile.fine, 'overlay']]) {
      const pat = ctx.createPattern(tile, 'repeat')
      if (!pat) break
      // The tile is drawn at its CSS background-size, not its pixel size, which is
      // the whole reason the two passes read as one material at two scales.
      const k = px / (tile.width || px)
      if (typeof pat.setTransform === 'function' && typeof DOMMatrix === 'function') {
        pat.setTransform(new DOMMatrix([k, 0, 0, k, 0, 0]))
      }
      ctx.globalAlpha = theme.tile.strength
      ctx.globalCompositeOperation = blend
      ctx.fillStyle = pat
      ctx.fillRect(cardX, M, cardW, cardH)
    }
    ctx.globalAlpha = 1
    ctx.globalCompositeOperation = 'source-over'
    ctx.restore()
  }

  roundRectPath(ctx, cardX, M, cardW, cardH, radius)
  ctx.lineWidth = 1.5
  ctx.strokeStyle = theme.inkBorder
  ctx.stroke()

  // Portrait backdrop — after the card face and its border, before everything
  // else, so it sits behind the colour edge and every word.
  // Clipped to the card's own rounded path: the image bleeds to the card's edge,
  // not to the mat's.
  // `backdrop` was settled before the measure phase — see there for why.
  if (backdrop) {
    // REVERSING THE LIST IS RIGHT FOR THE LINE-UP AND WRONG FOR THE SIDES, which
    // is the correction here. `[A].reverse()` is `[A]`, so with ONE face — the
    // plain reading of "change the people chip from left to right" — the reversal
    // was a no-op and the portrait went on entering from the left while the toggle
    // claimed otherwise. The line-up genuinely wants the order reversed; the sides
    // want the SIDE each face is given, which is a different statement.
    const order = model.faces
    ctx.save()
    roundRectPath(ctx, cardX, M, cardW, cardH, radius)
    ctx.clip()
    ctx.globalAlpha = theme.dark ? PORTRAIT_ALPHA : PORTRAIT_ALPHA_LIGHT
    const wash = theme.dark ? PORTRAIT_WASH : PORTRAIT_WASH_LIGHT
    if (order.length > 2) {
      // THE TEAM SHOT. One cell each along the bottom, every face fading upward
      // into the paper. The band is drawn full-bleed to the card's bottom edge
      // and the cells abut, because a gap between two people in a group
      // photograph reads as a missing person.
      // Here the reversal IS the operation: a row of five read right to left.
      const list = (model.swap ? [...order].reverse() : order).slice(0, LINEUP_MAX)
      const bh = Math.round(cardH * LINEUP_H)
      const by = M + cardH - bh
      // Ceil, and the last cell is stretched to the remainder: rounding each cell
      // independently leaves a hairline of card colour between two of them, and
      // that line lands in a different place at every card width.
      const cw = Math.ceil(cardW / list.length)
      list.forEach((face, i) => {
        const x = cardX + i * cw
        const w = i === list.length - 1 ? cardX + cardW - x : cw
        const painted = fadedPortrait(faceCache.get(face.url), w, bh, 'up', model.colorHex, theme.cardTop, face.url, wash)
        if (painted) ctx.drawImage(painted, x, by, w, bh)
      })
    } else {
      const pw = Math.round(cardW * PORTRAIT_W)
      const ph = cardH
      // SIDES is the cap for the two-face layout. A card has two edges, so it
      // holds two entries, and the zip below stops when it runs out — rather than
      // a slice(0, 2) sitting above code that only ever indexed [0] and [1]
      // anyway, which is a cap that cannot be got wrong because it is not doing
      // anything. Three or more took the branch above.
      const SIDES = [
        { fade: 'right', x: cardX },
        { fade: 'left', x: cardX + cardW - pw },
      ]
      SIDES.forEach((side, i) => {
        // Iterated left-then-right whatever happens, so the draw order on the card
        // is stable; `swap` changes WHICH face each side gets. With one face and a
        // swap that leaves the left side empty and puts the portrait on the right,
        // which is the whole of what the control promises.
        const face = model.swap ? order[SIDES.length - 1 - i] : order[i]
        if (!face) return
        const painted = fadedPortrait(faceCache.get(face.url), pw, ph, side.fade, model.colorHex, theme.cardTop, face.url, wash)
        if (painted) ctx.drawImage(painted, side.x, M, pw, ph)
      })
    }
    ctx.restore()
  }

  // colour edge (book annotation colour) — spans the QUOTE only, not the whole
  // card, so the attribution/meta/footer below it sit clear of the bar.
  if (hasBar && quoteH > 0) {
    ctx.fillStyle = model.colorHex
    roundRectPath(ctx, cardX + CP - 2, M + CP, 6, quoteH, 3)
    ctx.fill()
  }

  // drawFaces paints the overlapping portrait cluster with its top-left at
  // (x0, y0): right-to-left so the FIRST credited face lands on top (matching
  // the app's chips), each disc ringed in the surface colour to cut it out of
  // the one beneath, plus a faint ink hairline for definition.
  const drawFaces = (ctx, list, x0, y0) => {
    const fs = FACE_SIZE
    const overlap = Math.round(fs * 0.34)
    for (let j = list.length - 1; j >= 0; j--) {
      const x = x0 + j * (fs - overlap)
      const cx = x + fs / 2
      const cy = y0 + fs / 2
      const img = faceCache.get(list[j].url)
      ctx.save()
      ctx.beginPath()
      ctx.arc(cx, cy, fs / 2, 0, Math.PI * 2)
      ctx.closePath()
      ctx.clip()
      if (img) drawImageCover(ctx, img, x, y0, fs, fs, FACE_CROP_Y)
      else {
        ctx.fillStyle = hexToRgba(theme.ink, 0.08)
        ctx.fillRect(x, y0, fs, fs)
      }
      ctx.restore()
      ctx.beginPath()
      ctx.arc(cx, cy, fs / 2, 0, Math.PI * 2)
      ctx.lineWidth = 3
      ctx.strokeStyle = theme.cardTop
      ctx.stroke()
      ctx.beginPath()
      ctx.arc(cx, cy, fs / 2 - 0.5, 0, Math.PI * 2)
      ctx.lineWidth = 1
      ctx.strokeStyle = hexToRgba(theme.ink, 0.22)
      ctx.stroke()
    }
  }

  // paintContent walks the blocks — everything from here to the wordmark sits over
  // whatever the backdrop put down, so it all reads through the same halo. The tag
  // pills included: a translucent accent chip over a photograph is exactly as hard
  // to find as a word is.
  //
  // IT TAKES ITS CANVAS, because on a backdrop card it runs more than once: once
  // into each halo layer, and once onto the card itself. `ctx` is the parameter and
  // shadows the outer one deliberately — every line below addresses the canvas it
  // was handed, and a stray reference to the card while filling a layer would paint
  // the glow's silhouette straight onto the picture.
  //
  // `only` is a halo radius, and selects the parts of the card whose halo is that
  // wide — one layer per radius, so the glow still follows the type (see
  // haloRadius). null draws everything, which is the crisp pass. The vertical walk
  // runs whatever is selected: `top` has to advance past a block that is not being
  // painted, or the next one lands in its place.
  const paintContent = (ctx, only) => {
    let top = M + CP
    blocks.forEach((b, i) => {
      if (i) top += b.gap
      if (only !== null && haloRadius(b.px) !== only) { top += b.height; return }
      if (b.kind === 'text') {
        // A block carrying leadFaces hangs the disc cluster inline and centres its
        // (shorter) text against the disc height, so the name sits on the same line
        // as its face. `pre` (the "— " marker) is drawn first, the faces sit at
        // `faceX` after it, and the name text is indented past both.
        const textTop = top + (b.height - (b.textH ?? b.height)) / 2
        if (b.leadFaces) drawFaces(ctx, b.leadFaces, innerX + (b.faceX || 0), top + (b.height - FACE_SIZE) / 2)
        if (b.pre) {
          ctx.font = b.preFont
          ctx.fillStyle = b.color
          ctx.textBaseline = 'alphabetic'
          ctx.fillText(b.pre, innerX, textTop + b.lh * 0.76)
        }
        drawTextBlock(ctx, b.lines, innerX + (b.lead || 0), textTop, b.lh, b.color, b.ls, b.rtl, innerW - (b.lead || 0))
      } else if (b.kind === 'note') {
        // The note's rule stands where the note starts.
        ctx.fillStyle = theme.accent
        ctx.fillRect(b.rtl ? innerX + innerW - 3 : innerX, top + 4, 3, b.lh * 0.62)
        drawTextBlock(ctx, b.lines, b.rtl ? innerX : innerX + 12, top, b.lh, b.color, null, b.rtl, innerW - 12)
      } else if (b.kind === 'tags') {
        ctx.font = FONTS.tag
        ctx.textBaseline = 'middle'
        b.rows.forEach((row, ri) => {
          const rowTop = top + ri * (TAG_H + TAG_GAP)
          let x = innerX
          for (const pill of row) {
            roundRectPath(ctx, x, rowTop, pill.w, TAG_H, 7)
            // THE CHIP IS A FILLED CHIP, and it was the one part of the card that
            // disagreed with the app about what a tag looks like. `.tag-chip` in
            // index.css is a solid coloured pill with INK on it; this drew accent
            // text on a 12% accent wash, which is a tint of whatever is behind it —
            // so on a plain card it measured 4.37:1 and on a dark card over a
            // photograph 2.39:1, against a 4.5:1 floor. The halo could not save it
            // either: a halo surrounds glyphs, and what had gone missing was the
            // chip.
            //
            // So: an opaque coat of the card's surface, the accent at a strength
            // that reads as a colour rather than a hint, and the label in the
            // card's own ink — which is the app's chip, in the card's palette,
            // and is legible in both modes because the ink and the surface under
            // it are the pair the mode already guarantees.
            ctx.fillStyle = theme.cardTop
            ctx.fill()
            ctx.fillStyle = hexToRgba(theme.accent, 0.3)
            ctx.fill()
            ctx.lineWidth = 1
            ctx.strokeStyle = hexToRgba(theme.accent, 0.55)
            ctx.stroke()
            ctx.fillStyle = inks.ink
            ctx.fillText(pill.text, x + TAG_PADX, rowTop + TAG_H / 2 + 1)
            x += pill.w + TAG_GAP
          }
        })
        ctx.textBaseline = 'alphabetic'
      }
      top += b.height
    })

    // The footer: a hairline, then the mark, "made with" and the wordmark, all
    // pinned to the bottom-left of the card.
    //
    // It used to be the word "tippani" and nothing else, which names the app to
    // somebody who already knows it and reads as a signature to everybody else.
    // The mark is what makes it attribution — a picture of a quote is exactly the
    // kind of thing that travels with its source cropped off — and "made with"
    // is what makes it a credit rather than a claim on the words above it, which
    // belong to whoever said them.
    //
    // Bottom-left, one line, in --faint: the same corner and the same volume the
    // wordmark already had. Louder branding on a card somebody is about to post
    // is branding they crop out.
    const footTop = M + cardH - CP - FOOTER_H + 10
    // The footer's own halo radius. It is the smallest type on the card, which is why
    // it is asked for by name rather than taking the walk's last value.
    const footHalo = haloRadius(fontPx(FONTS.credit))
    if (only !== null && only !== footHalo) return
    ctx.strokeStyle = hexToRgba(theme.ink, 0.12)
    ctx.lineWidth = 1
    ctx.beginPath()
    ctx.moveTo(innerX, footTop)
    ctx.lineTo(innerX + innerW, footTop)
    ctx.stroke()
    // ONE BASELINE, AND ONE OPTICAL CENTRE. Every word on this line sits on `base`
    // — no per-run nudges, which is what left the two wordmarks and the mark each
    // a pixel or two off the sentence between them. The three faces are different
    // sizes (11px mono, 14px serif, 12px Bengali) and a shared baseline is exactly
    // how mixed sizes are set on one line; lifting one of them by a pixel is how
    // they stop looking like one line.
    //
    // The mark is the exception that proves it: a logo has no baseline, so it is
    // centred on the CAP-HEIGHT BAND of the words instead — the band from
    // base - FOOT_CAP to base. Centring it on the em box or hanging it off the
    // baseline both read as floating.
    const base = footTop + 21
    const markInk = MARK_SIZE * MARK_INK
    // The footer had the worst of it — 11px in the faintest ink on the card, over
    // the bottom of a portrait that runs the card's full height, which measured
    // 1.14:1. It is only a credit, but a credit nobody can read is the same as one
    // that was cropped off. Sized to the small type it actually sets, not to the
    // 15px default.
    drawMark(ctx, innerX, base - FOOT_CAP / 2 - markInk / 2, MARK_SIZE, theme.dark)
    let fx = innerX + MARK_SIZE + 7
    ctx.fillStyle = inks.faint
    ctx.textBaseline = 'alphabetic'
    ctx.font = FONTS.credit
    // The wordmarks below it are the app's name and stay as they are in every
    // language; this is the only word on the footer line that is copy.
    const madeWith = t('share.image.footer.credit.label')
    ctx.fillText(madeWith, fx, base)
    fx += ctx.measureText(madeWith).width + 6
    ctx.font = FONTS.foot
    ctx.fillText('tippani', fx, base)
    fx += ctx.measureText('tippani').width + 8
    ctx.font = FONTS.bengali
    ctx.fillText('টিপ্পনী', fx, base)
    if (model.signature) {
      drawSignature(ctx, faceCache.get(model.signature.url), theme, innerX + innerW, footTop, fx + ctx.measureText('টিপ্পনী').width + 12)
    }
  }

  // ---- the halo, then the words ----
  //
  // One layer per radius the card actually uses, each blurred once and composited
  // HALO_PASSES times under everything — see haloLayer. Clipped to the card's own
  // rounded path, because a glow is a wide, soft thing and the mat behind the card
  // is not paper the words are sitting on.
  //
  // On a plain card this loop does not run at all: the paper is already exactly the
  // halo's colour, so every one of these passes would be compositing the card colour
  // onto the card colour, at the price of a blur.
  if (backdrop) {
    const radii = [...new Set(blocks.map((b) => haloRadius(b.px)))]
    if (!radii.includes(haloRadius(fontPx(FONTS.credit)))) radii.push(haloRadius(fontPx(FONTS.credit)))
    for (const r of radii) {
      const layer = haloLayer(W, H, r, hexToRgba(theme.cardTop, 1), (lctx) => paintContent(lctx, r))
      if (!layer) continue
      ctx.save()
      roundRectPath(ctx, cardX, M, cardW, cardH, radius)
      ctx.clip()
      // NO OFFSET, at either end: the layer is drawn at the same place the words
      // will be. An offset glow says "this text is floating above a picture", and
      // the text is meant to be ON the card, not over it.
      //
      // The shadow registers are zeroed OUT LOUD rather than left to the save/restore
      // around the card's own drop shadow, which is the last thing to have set them.
      // A halo carrying that shadow's 12px offset is a drop shadow OF a glow, which
      // is the one thing this comment just said it must not be.
      ctx.shadowColor = 'rgba(0,0,0,0)'
      ctx.shadowBlur = 0
      ctx.shadowOffsetX = 0
      ctx.shadowOffsetY = 0
      // Laid over the whole picture at its intrinsic size — the layer is built at 1×
      // and the context is scaled by DPR, so three arguments place it exactly. It is
      // also what tells a halo from a portrait when reading the calls back: a
      // portrait is PLACED, and carries a destination rectangle.
      ctx.globalAlpha = HALO_ALPHA
      for (let i = 0; i < HALO_PASSES; i++) ctx.drawImage(layer, 0, 0)
      ctx.globalAlpha = 1
      ctx.restore()
    }
  }
  paintContent(ctx, null)

  // Left clean for the next card, explicitly rather than by leaning on the
  // save/restore around the card's own drop shadow. The share panel redraws into the
  // SAME canvas on every font load, theme event and toggle, and a shadow or a filter
  // left switched on would be inherited by the next card's portrait composite.
  ctx.shadowColor = 'rgba(0,0,0,0)'
  ctx.shadowBlur = 0
  ctx.shadowOffsetX = 0
  ctx.shadowOffsetY = 0
  ctx.filter = 'none'
}
