import { useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useBodyScrollLock, ANNOTATION_HEX, CloseButton, ChipSwitches, FieldIconButton, GhostButton, IconCopy, IconDownload, IconShareImage, IconShareMarkdown, IconSharePlain, IconShareReddit, IconShareWhatsApp, InfoDot, MonoLabel, Scroller, Select, Toggle, toast, usePersistedState, useIsMobileScreen, useEscape, useBackToClose, SCRIM, backdropClose } from "./ui.jsx";
import { buildModel, drawQuoteCard, ensureFonts, loadFaceImages, loadTileImage, readTheme, tileImage } from "./quoteImage.js";
import { t } from "./i18n.js";
import { DEFAULT_CREDIT_SEPS, splitCredits } from "./people.jsx";
import { categoryHex, MAT_SET_DEFAULT, MAT_SET_LABELS, MAT_SETS, paletteTheme, tileFor } from "./theme.js";
import { DEMO, apiURL, copyText, coverImgURL, json } from "./api.js";
import { attributionParts } from "./attribution.js";

// resolveFaces turns a credit string + a name→metadata map into the portrait
// chips drawn on the quote-card image: one per credited name that has a saved
// photo, first credited first (the image draws them overlapping, first on top).
// The url is the same-origin cover route, so the canvas stays untainted.
function resolveFaces(credit, people, seps) {
  if (!credit || !people) return [];
  return splitCredits(credit, seps || DEFAULT_CREDIT_SEPS)
    .map((n) => people[n])
    .filter((p) => p && p.image_path)
    .map((p) => ({ name: p.name, url: coverImgURL(p.image_path) }));
}

// resolveSignature is the first credited PERSON who has a saved signature, as
// {name, url}, or null. One signature on a card, not one per person: it sits in the
// footer's corner, which has room for exactly one. A character is never asked: a
// character signed nothing, and the characters' pictures go the other way (below).
function resolveSignature(credit, people, seps) {
  if (!credit || !people) return null;
  const hit = splitCredits(credit, seps || DEFAULT_CREDIT_SEPS)
    .map((n) => people[n])
    .find((p) => p && p.signature_path);
  return hit ? { name: hit.name, url: coverImgURL(hit.signature_path) } : null;
}

// resolveCharacterFaces is the same job for the picture of a ROLE, and it is a
// different function rather than a parameter because the two are shaped
// differently at source and neither shape is convertible into the other.
//
// An actor face is looked up: a credit string is split into names and each name
// finds a row in a name→person map, because a person is global and one row serves
// every quote they are on. A character face is already a LIST — the server
// resolved it per work when it built the row (`character_images`), because a
// character belongs to one work and the fold that matches them lives in Go.
//
// Un-pictured characters are already absent from that list, deliberately, so the
// server can report "no picture" apart from "no character". Nothing is dropped
// here; the filtering happened upstream.
function resolveCharacterFaces(images) {
  return (images || [])
    .filter((c) => c && c.path)
    .map((c) => ({ name: c.name, url: coverImgURL(c.path) }));
}

// The picture is chosen along the same two axes the app is: a mode and a material.
// Both are export choices, persisted per device and independent of the live app
// theme, so sharing a dark Bindery card out of a light Manuscript app is one pick.
//
// TWO CONTROLS RATHER THAN ONE LIST OF FOURTEEN. There used to be four skins —
// paper and film in light and dark — as a single list, which worked at four and does
// not at 7 x 2. The two axes were always independent; the old list only got away
// with enumerating them.
// Functions rather than tables: the names are copy, read at render time.
const imageThemes = () => [
  ["light", t("share.image.theme.light.label")],
  ["dark", t("share.image.theme.dark.label")],
];
const imageMaterials = () =>
  Object.keys(MAT_SETS).map((name) => [name, t(MAT_SET_LABELS[name])]);

// defaultImageTheme seeds the picker from whatever the app is showing now, so
// the first share matches the live skin until the user picks otherwise.
function defaultImageTheme() {
  return readTheme().dark ? "dark" : "light";
}

function defaultImageMaterial() {
  const s = readTheme().materialSet;
  return MAT_SETS[s] ? s : MAT_SET_DEFAULT;
}

// drawTheme resolves the two picker values to the canvas theme object, keeping the
// app's current accent (the picker swaps the mode and the material, not the accent).
//
// A DEVICE THAT REMEMBERS "film-dark" STILL GETS DARK. The stored mode is per-device
// and predates the split, so it can be any of the four old keys; anything ending in
// "dark" reads as dark and everything else falls to light. Same shape as every other
// retired preference here — unknown means default, and nobody migrates a
// localStorage key.
//
// The tile rides on the theme object because that is what drawQuoteCard is handed.
// Its image may be null on the first draw; the effect below loads it and redraws,
// exactly as it already does for fonts and for portrait faces.
function drawTheme(key, material) {
  const k = String(key || "");
  const dark = k === "dark" || k.endsWith("-dark");
  const tile = tileFor(material, "card");
  return {
    ...paletteTheme(dark, readTheme().accent),
    materialSet: MAT_SETS[material] ? material : MAT_SET_DEFAULT,
    tile: { ...tile, img: tileImage(tile.url) },
  };
}

const PRIMARY = "tp-btn tp-btn-primary";

// ---- supported formats -------------------------------------------------
// Each format's `logic` line says exactly which syntax will be produced and
// `hint` is a compact mono sample of that format's key tokens. Both live behind
// the format row's InfoDot: they are reference material — you read them once,
// when you are deciding, and then you know — and four lines of syntax reference
// standing permanently above the thing they describe pushes the quote itself
// below the fold on a phone. Rules verified against the WhatsApp (2023
// formatting update) and Reddit markdown conventions.
// GETTERS, because this table is built at module scope — before a locale has
// been applied — and the dialog reads `active.name` / `.logic` / `.hint` while it
// renders. The four names are product names and stay as they are in every
// language; the `hint` lines are literal markup samples.
export const SHARE_FORMATS = [
  {
    id: "whatsapp",
    get name() { return t("share.format.whatsapp.name"); },
    get logic() { return t("share.format.whatsapp.what"); },
    get hint() { return t("share.format.whatsapp.hint"); },
  },
  {
    id: "plaintext",
    get name() { return t("share.format.plaintext.name"); },
    get logic() { return t("share.format.plaintext.what"); },
    get hint() { return t("share.format.plaintext.hint"); },
  },
  {
    id: "markdown",
    get name() { return t("share.format.markdown.name"); },
    get logic() { return t("share.format.markdown.what"); },
    get hint() { return t("share.format.markdown.hint"); },
  },
  {
    id: "reddit",
    get name() { return t("share.format.reddit.name"); },
    get logic() { return t("share.format.reddit.what"); },
    get hint() { return t("share.format.reddit.hint"); },
  },
];

// The Image "format" has no syntax to describe, so its help says what the thing
// IS instead. It sits here beside the `logic` lines because it answers the same
// question in the same place — what am I about to produce — and the dialog
// picks between them on one condition rather than laying out two different
// explanations in two different shapes.
const IMAGE_LOGIC = () => t("share.format.image.what");

// ---- normalised share payload builders ---------------------------------
// Callers pass already-resolved strings (dates pre-formatted); these shape the
// uniform payload the dialog assembles + renders. Empty values are dropped by
// the dialog, so passing '' is fine.
export function bookShare({
  quote,
  note,
  translation,
  // THE QUOTE'S OWN LANGUAGE, and it reaches the payload for one reason: the
  // image sets the quote in the face the reader chose for that language, exactly
  // as every card in the app does. It is not a field the dialog offers — nothing
  // is drawn FROM it — so it takes no toggle and no label.
  language,
  author,
  title,
  published,
  chapter,
  location,
  // WHO SAID IT (0047). A highlight from a novel is very often a line somebody
  // speaks, and the box that records that shipped four releases before this
  // payload learned about it — so the character was on the card in the app and
  // absent from every copy and every picture made of it. Between the locator and
  // the save-date, which is where a film line's character sits on its own meta
  // line: it is not the attribution (a book's attribution is its author) and it
  // is not a page number.
  character,
  date,
  tags,
  color,
  people,
  seps,
  characterImages,
}) {
  return {
    quote: quote || "",
    // Carried for the IMAGE's typeface and nothing else — see bookShare's note.
    language: language || "",
    // WHAT THE LINE SAYS (0051). The same slot, and the same argument, that
    // quoteShare has carried since 0035: a share of a Bengali highlight that
    // carried only the original is half the quote to anybody who cannot read it.
    // The dialog offers it as a toggle like any other part, so a share of an
    // untranslated highlight is byte-for-byte what it was.
    translation: translation || "",
    // The annotation colour (yellow|blue|pink|orange), for the quote-card
    // image's coloured edge. Ignored by the text formats.
    color: color || "",
    // Author face(s) for the image, gated by the "Author" toggle (facesFor).
    faces: resolveFaces(author, people, seps),
    signature: resolveSignature(author, people, seps),
    facesFor: "author",
    // A BOOK HAS CHARACTERS TOO, and this is the half of the feature nobody
    // could see: the server has been sending `character_images` on an annotation
    // since 0049 and the book pages never read it, so a book's character had a
    // picture stored and no surface drawing it.
    characterFaces: resolveCharacterFaces(characterImages),
    // Author-first (bold), work italic, then the publication year — the classic
    // epigraph order ("— **Author**, *Title*, 1965").
    attribution: [
      { id: "author", label: t("share.field.author.label"), value: author || "", emphasis: "bold" },
      { id: "work", label: t("share.field.work.book.label"), value: title || "", emphasis: "italic" },
      {
        id: "published",
        label: t("share.field.published.label"),
        value: published ? String(published) : "",
      },
    ],
    // "Noted" is the date you saved/highlighted it (noted_at, else added_at) —
    // distinct from the publication year above.
    meta: [
      { id: "character", label: t("share.field.character.label"), value: character || "" },
      {
        id: "chapter",
        label: t("share.field.chapter.label"),
        value: chapter ? t("share.credit.chapter.phrase", { n: chapter }) : "",
      },
      {
        id: "location",
        label: t("share.field.location.label"),
        value: location ? t("share.credit.location.phrase", { n: location }) : "",
      },
      { id: "noted", label: t("share.field.noted.label"), value: date || "" },
    ],
    tags: tags || [],
    note: note || "",
  };
}

export function movieShare({
  quote,
  note,
  translation,
  language, // see bookShare: the face the image sets the quote in

  title,
  year,
  character,
  actor,
  timestamp,
  episode,
  tags,
  color,
  tmdbId,
  tvdbId,
  people,
  seps,
  characterImages,
}) {
  return {
    quote: quote || "",
    // Carried for the IMAGE's typeface and nothing else — see bookShare's note.
    language: language || "",
    translation: translation || "", // 0051; see bookShare
    // BOTH SETS TRAVEL, and the panel picks one. `faces` stays the actor's so
    // that every existing caller, and the drawing code, keep the meaning they
    // had; `characterFaces` is additional and is empty for a quote whose work has
    // no character art, which is what hides the control rather than greying it.
    faces: resolveFaces(actor, people, seps),
    signature: resolveSignature(actor, people, seps),
    facesFor: "actor",
    characterFaces: resolveCharacterFaces(characterImages),
    attribution: [
      { id: "work", label: t("share.field.work.film.label"), value: title || "", emphasis: "italic" },
      { id: "year", label: t("share.field.released.label"), value: year ? String(year) : "" },
      { id: "tmdb", label: t("share.field.tmdb.label"), value: tmdbId ? t("share.credit.tmdb.phrase", { code: tmdbId }) : "" },
      { id: "tvdb", label: t("share.field.tvdb.label"), value: tvdbId ? t("share.credit.tvdb.phrase", { code: tvdbId }) : "" },
    ],
    // Actor name bold inside the "played by …" credit; character stays plain.
    meta: [
      { id: "character", label: t("share.field.character.label"), value: character || "" },
      {
        id: "actor",
        label: t("share.field.actor.label"),
        value: actor || "",
        emphasis: "bold",
        // A PHRASE RATHER THAN A PREFIX. "played by " glued to the front of a
        // name is a sentence assembled by concatenation, and the credit does not
        // run left-to-right in every language. The key holds the whole clause.
        phrase: "share.credit.actor.phrase",
      },
      // A show's line says which episode; a film passes nothing and the part is
      // absent from the dialog altogether (fieldsOf skips empty values).
      { id: "episode", label: t("share.field.episode.label"), value: episode || "" },
      { id: "timestamp", label: t("share.field.time.label"), value: timestamp || "" },
    ],
    tags: tags || [],
    note: note || "",
    // Dialogues carry a colour like annotations do (0021), so the shareable
    // image tints the same way for both kinds.
    color: color || "",
  };
}

// quoteShare is the standalone-quote payload (ROADMAP §24). Unlike the other
// two it has no work to name, so the SPEAKER is the attribution — the position a
// book's author holds and a film's title holds. That is also why its faces hang
// on the attribution line rather than the meta line (see ATTRIBUTION_FACES).
//
// `when` is the occasion's date, already run through formatPartialDate by the
// caller: a year alone is a complete answer here, and Date parsing would invent
// a January morning nobody recorded. `noted` is the day you saved it, and stays
// off by default like every other save-date.
export function quoteShare({
  quote,
  translation,
  note,
  kind,
  language,
  speaker,
  occasion,
  when,
  place,
  medium,
  date,
  tags,
  color,
  people,
  seps,
  // THE ROW ITSELF, because three of its fields reached no part of the share.
  // `recipient`, `work_title` and `locator` were captured by 0047 and 0053 and
  // appeared nowhere — not in the picture, not in the text — so a letter shared as
  // "— Albert Einstein, 1952" with Carl Seelig missing entirely. That is the same
  // "captured and never shown" fault attribution.js's own header says taught
  // readers to type the whole attribution into Occasion in the first place.
  row,
}) {
  // ONE RULE FOR THE CARD AND THE PICTURE, which is what attribution.js exists
  // for. The obvious fix — three more flat entries — is the one the plan file
  // warns against by name: it reinstates "Letter · Carl Seelig" where the
  // attribution work put "Letter to Carl Seelig", and "if that discipline is not
  // held, B2 and B3 will drift and the share image will keep drawing a proverb as
  // a speech".
  //
  // NO `date` PASSED, and the reason is narrower than it first looks. A phrase
  // never speaks for a date — `phrase()` does not take one — so the option only
  // ever changes what lands in `rest`, and the share reads `rest` for MEMBERSHIP
  // rather than rendering it: `when` has had its own toggle since this function
  // was written. Handing it the date would put a value in a set nothing asks
  // about. (An earlier note here said this stopped the picture printing the year
  // twice. It did not — nothing renders `rest` wholesale — and a mutation run is
  // what showed the claim was unfalsifiable.)
  const { line, rest } = attributionParts(row || {});
  // Whether the phrase already spoke for a field. `rest` is the ordered list of
  // values it did NOT speak for, so a field in it still needs its own row; one
  // that is absent has been said already. This is how the share keeps per-field
  // TOGGLES — which the card has no need of — without keeping a second opinion
  // about which fields a kind's phrase covers.
  //
  // THE `line &&` IS NOT BELT AND BRACES, and the suite is what said so. With no
  // row — or a row captured before 0053, which has no `kind` — there is no phrase
  // and `rest` is empty, so asking "is this value in rest" answers NO for every
  // field and the share silently dropped a place it had been handed directly.
  // Nothing spoke for anything, so everything stands.
  const unspoken = (v) => (!v || (line && !rest.includes(v)) ? "" : v);
  return {
    quote: quote || "",
    // Carried for the IMAGE's typeface and nothing else — see bookShare's note.
    language: language || "",
    // WHAT THE LINE SAYS, not a thought about it — 0035 drew that line between a
    // translation and a note, and the share keeps it: the translation sits with
    // the quote, above the credit, where the card puts it. A proverb IS its own
    // language plus this, so a share of one that carried only the original is
    // half the quote to anybody who cannot read it.
    translation: translation || "",
    color: color || "",
    faces: resolveFaces(speaker, people, seps),
    signature: resolveSignature(speaker, people, seps),
    facesFor: "speaker",
    // "— **Bose**, *Burma Radio broadcast*, 1944" — speaker-first, occasion
    // italic, then when: the same epigraph order a book keeps.
    attribution: [
      { id: "speaker", label: t("share.field.speaker.label"), value: speaker || "", emphasis: "bold" },
      // THE KIND'S COMPOSED PHRASE, AND THEN WHAT IT DID NOT SPEAK FOR — which is
      // exactly what the card prints, `[kindLine, ...unspoken].join(' · ')`.
      //
      // THE PHRASE ALONE WAS A SILENT LOSS. This read `line || occasion` for one
      // commit: a letter's phrase names its recipient and does NOT consume the
      // occasion, so a reader who had typed one watched it vanish from the share
      // while the card went on showing it. A rater found it; no case here gave a
      // row both a recipient and an occasion.
      //
      // AND JOINING THEM IS NOT THE CONCATENATION THE PLAN WARNS ABOUT. That
      // warning is against gluing the kind's WORD to the recipient — "Letter ·
      // Carl Seelig" where the phrase says "Letter to Carl Seelig". Joining a
      // finished phrase to the facts it left unsaid is what band 3 has always
      // been, on the card and now here.
      //
      // Under the `occasion` id it has always had: for a speech the phrase IS the
      // occasion and the label reads right; for a letter the toggle says
      // "Occasion" over "Letter to Carl Seelig · after the prize", which the owner
      // chose over renaming the id, because a rename resets the stored preference
      // of every reader who had switched this off.
      {
        id: "occasion",
        label: t("share.field.occasion.label"),
        value: [line, unspoken(occasion)].filter(Boolean).join(" · "),
        emphasis: "italic",
      },
      { id: "when", label: t("share.field.when.label"), value: when || "" },
    ],
    meta: [
      // WHAT THIS IS, for the one kind of quote that otherwise says nothing about
      // itself. A proverb has no speaker, no occasion, no date and no place — so
      // every other field on this line is empty and a shared proverb arrives as
      // words from nowhere. The legend is the language plus the noun: "a Bengali
      // proverb".
      //
      // A PHRASE TOKEN, not a noun with the language glued in front of it. Word
      // order and the article are a translator's business — Bengali puts the noun
      // last and has no "a" — so the whole clause is one key with the hole in it,
      // the way the "played by …" credit stopped being a prefix. The hole is
      // {value}, which is what buildModel hands every phrase on this line.
      //
      // THE KIND, NOT THE CATEGORY, and this line asked the wrong column for a
      // release. `category` is 0035's filing shelf — utterance_handlers.go says
      // so in its own words, "where you FILED it, not what it is", and defaults
      // an absent one to 'other'. The add surface never sets it (grep
      // AddSurface.jsx and addFields.js: neither mentions the word), so every
      // proverb captured since that rebuild had category='other' and shared with
      // no legend at all — the exact "words from nowhere" this block exists to
      // prevent. The legend fired only on starter proverbs that happened to
      // arrive pre-categorised.
      //
      // `kind` (0053) IS THE COLUMN, and it is the one attribution.js already
      // reads for the same legend on the card. No category fallback: the
      // one-time pass (onetime_2_2_3_quote_kind.go) folds category='proverb'
      // into kind='proverb' on every row that had no kind, so kind is a superset
      // of what the old test caught and a fallback would only keep the wrong
      // column alive.
      {
        id: "proverb",
        label: t("share.field.proverb.label"),
        // AND THE LEGEND STANDS DOWN ONCE THE PHRASE SAYS IT. This entry exists
        // because a shared proverb used to arrive as words from nowhere — no
        // speaker, no occasion, no date, no place — so it supplied the one fact
        // that answers "what is this". attribution.js now composes exactly that
        // clause ("Bengali proverb") and puts it on the credit line, where a
        // credit belongs. Drawing both gave a rater "occasion=Bengali proverb,
        // proverb=Bengali, medium=Proverb" — one fact, three times.
        //
        // NOT DELETED, because the phrase is not guaranteed: a row with no `kind`
        // has no phrase, and this is what such a proverb still shares with.
        value: !line && kind === "proverb" && language ? language : "",
        phrase: "share.field.proverb.legend",
      },
      // A SPEECH'S PHRASE ALREADY NAMES ITS PLACE, so drawing this as well is the
      // duplicate — "Letter" twice — that the attribution work was written to end.
      { id: "place", label: t("share.field.place.label"), value: unspoken(place) },
      // WHERE IN THE SOURCE, and it reached nothing at all before this. An essay's
      // phrase names its page, so the entry is empty there and carries it for
      // every other kind. The book share's own word for the same fact.
      { id: "locator", label: t("share.field.location.label"), value: unspoken(row?.locator) },
      // THE KIND IS ALREADY IN THE PHRASE, and printing it again is the original
      // duplicate — "Letter" twice — on the surface this whole change was about.
      // Every branch of attribution.js's `phrase()` falls back to the kind's own
      // WORD when its shape has nothing to say, and its `default` arm returns
      // quoteKindMeta — which is the very value this entry carries. So a phrase
      // implies the kind by construction, which is why the card draws no separate
      // medium at all. A rater caught this: a letter shared as "Letter to Carl
      // Seelig … Letter", a proverb as "Bengali proverb … Bengali … Proverb".
      { id: "medium", label: t("share.field.medium.label"), value: line ? "" : medium || "" },
      { id: "noted", label: t("share.field.noted.label"), value: date || "" },
    ],
    tags: tags || [],
    note: note || "",
  };
}

// Parts that start unchecked in the share dialog. See shareDefaults, which is
// where both the dialog and the cards' one-tap copy read it.
//
// THE WORK'S OWN YEAR JOINED THEM, on the owner's ask: "except for the quote
// annotations, others do not need year of writing/shooting/recording etc. as
// those are already there in the work level details." A book's publication year
// and a film's release year are facts about the WORK, and the work is named on
// the same credit line — so the year is a third clause in a credit that already
// reads "— Author, Title". A standalone quote is the stated exception and
// keeps `when`: the occasion's date is the quote's own, there is no work behind
// it to carry the date instead, and an undated broadcast line is a quote from
// nowhere.
//
// A DEFAULT AND NOT A REMOVAL, which is the owner's other ruling on this dialog:
// "the user anyway chooses what to put on the share image." Both parts are still
// listed and still one tap away — a reader making an epigraph wants the year
// in it. What changes is what they get without asking.
//
// `locator` IS HERE FOR THE SAME REASON `location` IS, and a rater is what
// noticed it was not: they are one fact under two ids — where in the source a
// quote came from — labelled with the same word (`share.field.location.label`)
// on a book highlight and on a standalone quote. A page that is off by default on
// one and on by default on the other is the divergence this repo's own rule
// against two things that look the same behaving differently is written to stop.
const SHARE_OFF_BY_DEFAULT = new Set(["location", "locator", "noted", "published", "year"]);

// fieldsOf lists the toggleable parts present in a payload, in output order.
function fieldsOf(share) {
  const f = [];
  if (share.quote) f.push({ id: "quote", label: t("share.field.quote.label") });
  if (share.translation) f.push({ id: "translation", label: t("share.field.translation.label") });
  for (const a of share.attribution || [])
    if (a.value) f.push({ id: a.id, label: a.label });
  for (const m of share.meta || [])
    if (m.value) f.push({ id: m.id, label: m.label });
  if (share.tags && share.tags.length) f.push({ id: "tags", label: t("share.field.tags.label") });
  if (share.note) f.push({ id: "note", label: t("share.field.note.label") });
  return f;
}

// shareDefaults is the tick state a freshly-opened share dialog starts in:
// everything the payload carries, minus the two parts that are factual noise to
// a reader (see SHARE_OFF_BY_DEFAULT). Exported because the card's one-tap copy
// has to produce the same quote the dialog would — a copy button that silently
// drops the author, or keeps a page number the dialog hides, is a second
// definition of "this quote, written out".
export function shareDefaults(share) {
  return Object.fromEntries(fieldsOf(share).map((f) => [f.id, !SHARE_OFF_BY_DEFAULT.has(f.id)]));
}

// copyQuote puts one quote on the clipboard, plain — the quote, the credit, the
// note and the tags, with no markdown or WhatsApp syntax wrapped round any of
// it. The dialog opens on WhatsApp because somebody who went there is choosing
// where it is going; somebody who tapped a copy glyph on a card is not, and
// asterisks land as asterisks everywhere except the one app that eats them.
//
// Toasts rather than a silent result: copyText falls back to execCommand on the
// insecure origins where navigator.clipboard does not exist, and if even that
// fails the only honest thing is to say so rather than leave somebody pasting an
// old clipboard into a message.
export async function copyQuote(share) {
  const ok = await copyText(buildShareText(share, shareDefaults(share), "plaintext"));
  toast(t(ok ? "common.toast.copied" : "error.copy.generic"));
  return ok;
}

// ---- text generation (source per format) -------------------------------
function italic(text, fmt) {
  if (fmt === "markdown" || fmt === "reddit") return `*${text}*`;
  if (fmt === "whatsapp") return `_${text}_`;
  return text; // plaintext: no styling
}
function bold(text, fmt) {
  if (fmt === "markdown" || fmt === "reddit") return `**${text}**`;
  if (fmt === "whatsapp") return `*${text}*`;
  return text; // plaintext: no styling
}
// emph applies a part's emphasis (bold for people — author/actor; italic for
// works — book/film title) in the syntax of the chosen format.
function emph(text, style, fmt) {
  if (style === "bold") return bold(text, fmt);
  if (style === "italic") return italic(text, fmt);
  return text;
}

function quoteBlock(quote, fmt) {
  if (fmt === "plaintext") return t("share.text.quote.phrase", { value: quote });
  // markdown / reddit / whatsapp all support the "> " blockquote prefix.
  return quote
    .split("\n")
    .map((l) => `> ${l}`)
    .join("\n");
}

function hashtag(tag) {
  const clean = String(tag).trim().replace(/\s+/g, "");
  return clean ? "#" + clean : "";
}

export function buildShareText(share, selected, fmt) {
  const blocks = [];
  if (selected.quote && share.quote) blocks.push(quoteBlock(share.quote, fmt));
  // Its own block, straight after the quote: it is the same words in another
  // language, so it belongs above the credit rather than down with the note.
  if (selected.translation && share.translation) blocks.push(quoteBlock(share.translation, fmt));

  const attr = [];
  for (const a of share.attribution || [])
    if (selected[a.id] && a.value) attr.push(emph(a.value, a.emphasis, fmt));
  if (attr.length) blocks.push(t("share.text.attribution.phrase", { value: attr.join(", ") }));

  const meta = [];
  for (const m of share.meta || [])
    if (selected[m.id] && m.value) {
      const piece = emph(m.value, m.emphasis, fmt);
      meta.push(m.phrase ? t(m.phrase, { value: piece }) : piece);
    }
  if (meta.length) blocks.push(meta.join(" · "));

  if (selected.note && share.note) blocks.push(share.note);

  if (selected.tags && share.tags && share.tags.length) {
    const tags = share.tags.map(hashtag).filter(Boolean).join(" ");
    if (tags) blocks.push(tags);
  }
  return blocks.join("\n\n");
}

// ---- HTML-simulation renderer ------------------------------------------
// Not a markdown library: a small per-format tokenizer that mirrors how each
// target app *displays* the source, so the live preview reflects the real
// result. Inline patterns are tried at each position; the earliest match wins
// (ties broken by array order, so ** beats *), and inner text recurses so
// bold-inside-italic etc. nest. `code` does not recurse (renders literally).

const mdInline = [
  {
    re: /`([^`]+)`/,
    el: (m, k) => (
      <code key={k} className="share-code">
        {m[1]}
      </code>
    ),
  },
  {
    re: /\*\*([^*]+)\*\*/,
    el: (m, k, P) => <strong key={k}>{inlineNodes(m[1], P)}</strong>,
  },
  {
    re: /__([^_]+)__/,
    el: (m, k, P) => <strong key={k}>{inlineNodes(m[1], P)}</strong>,
  },
  { re: /~~([^~]+)~~/, el: (m, k, P) => <s key={k}>{inlineNodes(m[1], P)}</s> },
  {
    re: /\*([^*\n]+)\*/,
    el: (m, k, P) => <em key={k}>{inlineNodes(m[1], P)}</em>,
  },
  {
    // Markdown italic, but not inside snake_case words. Avoid a leading
    // lookbehind — older Android WebViews / Safari lack ES2018 lookbehind and
    // Vite lowers the literal to a runtime `new RegExp(...)` that then throws
    // there, blanking the app. Instead consume the boundary char as group 1
    // (re-emitted as text by inlineNodes' `lead`), with the content in group 2.
    re: /(^|[^A-Za-z0-9])_([^_\n]+)_(?![A-Za-z0-9])/,
    lead: 1,
    el: (m, k, P) => <em key={k}>{inlineNodes(m[2], P)}</em>,
  },
  {
    re: /\[([^\]]+)\]\(([^)\s]+)\)/,
    el: (m, k) => (
      <a key={k} className="share-link">
        {m[1]}
      </a>
    ),
  },
];

const waInline = [
  {
    re: /```([^`]+)```/,
    el: (m, k) => (
      <code key={k} className="share-code">
        {m[1]}
      </code>
    ),
  },
  {
    re: /`([^`]+)`/,
    el: (m, k) => (
      <code key={k} className="share-code">
        {m[1]}
      </code>
    ),
  },
  {
    re: /\*([^*\n]+)\*/,
    el: (m, k, P) => <strong key={k}>{inlineNodes(m[1], P)}</strong>,
  },
  {
    re: /_([^_\n]+)_/,
    el: (m, k, P) => <em key={k}>{inlineNodes(m[1], P)}</em>,
  },
  { re: /~([^~\n]+)~/, el: (m, k, P) => <s key={k}>{inlineNodes(m[1], P)}</s> },
];

function patternsFor(fmt) {
  if (fmt === "whatsapp") return waInline;
  if (fmt === "markdown" || fmt === "reddit") return mdInline;
  return null; // plaintext: no inline markup
}

// inlineNodes tokenizes one line of text into React nodes using `patterns`.
function inlineNodes(text, patterns) {
  if (!patterns) return [text];
  const out = [];
  let rest = text;
  let k = 0;
  let guard = 0;
  while (rest.length && guard++ < 2000) {
    let best = null;
    for (const p of patterns) {
      const m = p.re.exec(rest); // non-global: always scans from index 0
      if (m && (!best || m.index < best.m.index)) best = { p, m };
    }
    if (!best) {
      out.push(rest);
      break;
    }
    // A `lead` group is a boundary char the pattern had to consume (no
    // lookbehind on old engines) but that isn't part of the markup — keep it
    // as plain text so the preceding character survives.
    const lead = best.p.lead ? best.m[best.p.lead] || "" : "";
    const start = best.m.index + lead.length;
    if (start > 0) out.push(rest.slice(0, start));
    out.push(best.p.el(best.m, "i" + k++, patterns));
    rest = rest.slice(best.m.index + best.m[0].length);
  }
  return out;
}

// multiline renders text with intra-block newlines as <br>.
function multiline(text, patterns, keyBase) {
  const lines = text.split("\n");
  return lines.map((line, j) => (
    <span key={`${keyBase}-${j}`}>
      {inlineNodes(line, patterns)}
      {j < lines.length - 1 && <br />}
    </span>
  ));
}

function renderBlock(blk, fmt, patterns, i) {
  const lines = blk.split("\n");
  const nonEmpty = lines.filter((l) => l.trim() !== "");
  // blockquote — supported by markdown / reddit / whatsapp
  if (
    fmt !== "plaintext" &&
    nonEmpty.length &&
    nonEmpty.every((l) => /^>\s?/.test(l))
  ) {
    const inner = lines.map((l) => l.replace(/^>\s?/, "")).join("\n");
    return (
      <blockquote key={i} className="share-quote" dir="auto">
        {multiline(inner, patterns, `q${i}`)}
      </blockquote>
    );
  }
  // heading — markdown / reddit only (whatsapp shows '#' literally)
  if ((fmt === "markdown" || fmt === "reddit") && lines.length === 1) {
    const h = blk.match(/^(#{1,6})\s+(.*)$/);
    if (h) {
      const lvl = Math.min(h[1].length + 2, 6); // keep previews modest (h3–h6)
      const Tag = `h${lvl}`;
      return (
        <Tag key={i} className="share-h" dir="auto">
          {inlineNodes(h[2], patterns)}
        </Tag>
      );
    }
  }
  // bulleted list
  if (
    fmt !== "plaintext" &&
    nonEmpty.length &&
    nonEmpty.every((l) => /^[-*+]\s+/.test(l))
  ) {
    return (
      <ul key={i} className="share-ul">
        {nonEmpty.map((l, j) => (
          <li key={j} dir="auto">{inlineNodes(l.replace(/^[-*+]\s+/, ""), patterns)}</li>
        ))}
      </ul>
    );
  }
  // numbered list
  if (
    fmt !== "plaintext" &&
    nonEmpty.length &&
    nonEmpty.every((l) => /^\d+[.)]\s+/.test(l))
  ) {
    return (
      <ol key={i} className="share-ol">
        {nonEmpty.map((l, j) => (
          <li key={j} dir="auto">{inlineNodes(l.replace(/^\d+[.)]\s+/, ""), patterns)}</li>
        ))}
      </ol>
    );
  }
  return (
    <p key={i} className="share-p" dir="auto">
      {multiline(blk, patterns, `p${i}`)}
    </p>
  );
}

export function renderShareHTML(text, fmt) {
  const patterns = patternsFor(fmt);
  const blocks = text.split(/\n{2,}/);
  return blocks.map((blk, i) => renderBlock(blk, fmt, patterns, i));
}

// ---- quote-card image (ROADMAP §10) ------------------------------------
// The "Image" format: the same field-picking, rendered to a shareable PNG in
// the current paper/film skin (drawn locally on a <canvas>, see quoteImage.js).
// QuoteImagePanel draws the card and owns everything about producing the PNG. The
// one thing it does NOT own any more is the button that hands it over: `actionRef`
// is how the dialog's header reaches `download`, because that action now lives up
// beside the close glyph rather than at the bottom of this panel.
//
// A ref rather than lifting the canvas or the blob-making into the dialog: the
// whole render pipeline — theme, portrait, colour, fonts, redraw-on-event — belongs
// to this component, and moving any of it up to satisfy a button's position would
// be the tail wagging the dog.
// Whether this browser can put a picture on the clipboard. The header shows its copy
// glyph only where it can.
function canCopyPicture() {
  return (
    typeof window !== "undefined" &&
    typeof window.ClipboardItem !== "undefined" &&
    !!navigator.clipboard?.write
  );
}

function QuoteImagePanel({ share, selected, onShared, actionRef }) {
  const canvasRef = useRef(null);
  const mobile = useIsMobileScreen();
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  // The image skin is chosen independently of the app theme and persisted per
  // device (an export preference, not an identity one — like the view toggles).
  const [imageTheme, setImageTheme] = usePersistedState("tippani:shareImageTheme", defaultImageTheme());
  const [imageMaterial, setImageMaterial] = usePersistedState("tippani:shareImageMaterial", defaultImageMaterial());
  // How the credited person appears: as a small CHIP beside their name, or as a
  // BACKDROP bled in from the card's edge. Persisted per device beside the skin
  // — both are export preferences rather than identity ones.
  //
  // ONE CONTROL, TWO ANSWERS, because there were never three. The backdrop has
  // always replaced the chip rather than joining it — a 34px crop of the same
  // photograph beside a full-height version of it reads as a mistake — so an
  // Off/Backdrop switch was really a Chip/Backdrop switch with one of its
  // answers unnamed, and "off" was a lie: turning it off did not remove the
  // person from the card, it changed how they appeared.
  //
  // It offers nothing when nobody credited has a saved photo, so the control is
  // hidden rather than shown greyed: a toggle that cannot change the picture is
  // a question with one answer.
  const [portrait, setPortrait] = usePersistedState("tippani:sharePortrait", false);
  const canPortrait = (share.faces || []).length > 0 || (share.characterFaces || []).length > 0;
  // WHOSE PICTURE: the person, or the part they played.
  //
  // These have been two stored pictures since 0049 — an actor is global and a
  // character belongs to one work — and the card could only ever draw the first.
  // For a line whose whole point is WHO SAID IT, that is often the wrong one:
  // "V" delivers the speech and Hugo Weaving is a man in a photograph who is not
  // wearing the mask.
  //
  // HIDDEN, NOT GREYED, when the work has no character art — the same rule the
  // portrait control follows, because a toggle that cannot change the picture is
  // a question with one answer. Persisted per device beside the other export
  // preferences.
  const [faceKind, setFaceKind] = usePersistedState("tippani:shareFaceKind", "actor");
  const characterFaces = share.characterFaces || [];
  const canFaceKind = characterFaces.length > 0 && (share.faces || []).length > 0;
  // THE SIGNATURE: an option, remembered per device beside the others and hidden
  // where it has nothing to offer — nobody credited has one, or the card is showing a
  // CHARACTER, who signed nothing. Off by default: a card that has always had no
  // signature is byte-for-byte what it was.
  const [signatureOn, setSignatureOn] = usePersistedState("tippani:shareSignature", false);
  const canSignature = !!share.signature && !(faceKind === "character" && characterFaces.length > 0);
  const drawnSignature = signatureOn && canSignature ? share.signature : null;
  // The array actually drawn. `faces` keeps its meaning everywhere else — the
  // swap happens here, once, so nothing downstream has to learn a second field.
  const drawnFaces = faceKind === "character" && characterFaces.length > 0 ? characterFaces : share.faces || [];
  // WHICH WAY ROUND THE PEOPLE GO. Only the backdrop has sides — a chip row is
  // one cluster beside one name — so this appears with the backdrop and not
  // beside it, and it is meaningless with nobody to arrange.
  //
  // Persisted like the other two, and for the same reason: it is an export
  // preference. A reader who wants the speaker on the right generally wants that
  // in every picture they make, not in one.
  const [swap, setSwap] = usePersistedState("tippani:shareSwapSides", false);
  // Whether the quote's highlight colour appears at all. One switch for both
  // card kinds, because it is one decision: on a plain card the colour is the
  // edge stripe beside the words, on a backdrop card it is the hue of the
  // portrait, and "do I want this quote's colour in the picture" is the same
  // question either way. Persisted per device beside the skin and the backdrop.
  //
  // OFF by default, and that is a change of mind. A colour category is a private
  // filing decision — what KIND of note this is to me — and the picture goes to
  // someone who has no idea the scheme exists: to them a blue stripe or a blue
  // face is a design choice the card is making, and a fairly loud one. The
  // colour is worth offering and worth remembering; it is not worth assuming.
  //
  // THE KEY HAD TO MOVE WITH THE DEFAULT. usePersistedState writes on mount, so
  // the old default was stamped into local storage by the first render of this
  // panel on every device that has ever opened it — flipping the literal alone
  // would have changed the default for nobody. Retiring the key discards a value
  // almost nobody chose, and the switch is one click away for anyone who did.
  const [useColor, setUseColor] = usePersistedState("tippani:shareImageTint", false);
  const canColor = !!share.color;

  useEffect(() => {
    let cancelled = false;
    const redraw = () => {
      const canvas = canvasRef.current;
      if (!canvas || cancelled) return;
      try {
        // categoryHex, not the default map: a canvas cannot resolve var(), so
        // this is the one consumer that needs a real value — and the one whose
        // output leaves the app, which makes it the worst place to be stale.
        const colorHex = useColor && share.color ? categoryHex(share.color) : null;
        drawQuoteCard(canvas, buildModel({ ...share, faces: drawnFaces, signature: drawnSignature, portrait: portrait && canPortrait, swap }, selected, colorHex), drawTheme(imageTheme, imageMaterial));
        setErr("");
      } catch {
        setErr(t("error.render.image"));
      }
    };
    // THE IMMEDIATE DRAW IS SKIPPED WHEN A BACKDROP IS ON, because that draw cannot
    // show one. A backdrop card is haloed — the halo is switched on by the
    // photograph and by nothing else — so this draw pays for the most expensive
    // card the panel can make, and then paints it WITHOUT the picture, because the
    // faces are still loading and the portrait falls back to nothing. The reader is
    // shown a wrong card at the highest price, and it is replaced a moment later.
    //
    // Skipping it costs nothing visible. Once the faces are cached — every toggle
    // after the first — the promise below settles in a microtask, which is sooner
    // than a frame. Before they are, the canvas holds the card it was already
    // showing, which is a better thing to look at than a haloed card with a hole
    // where the person should be.
    if (!(portrait && canPortrait)) redraw();
    // ONE REDRAW FOR THE THREE OF THEM, not three. Each of these used to end in
    // its own `.then(redraw)`, which is four full draws for one toggle — and
    // once they are all cached, which is every toggle after the first, the three
    // extra ones land in the same microtask queue and redraw an identical card
    // three times over.
    //
    // Still one redraw per resolution stage in the sense that matters: the first
    // draw is immediate and flat (the fonts may fall back, the faces and the
    // grain are not in yet), and the finished one arrives when the slowest of
    // the three is ready. Nobody was watching for the middle two.
    Promise.all([
      // The bundled fonts (first paint may fall back) — asked for by SCRIPT, so
      // an English quote does not pull the Bengali and Devanagari faces. See
      // ensureFonts: this panel is the only caller that can say what will be set.
      ensureFonts({
        text: [share.quote, share.translation, share.note, ...(share.attribution || []).map((a) => a?.text || '')]
          .filter(Boolean)
          .join(' '),
        hand: !!share.note,
        // The quote's own language, so a face the reader chose for it is LOADED
        // before the finished draw — and so buildFonts sets the quote in it. A
        // language nobody has chosen a face for costs nothing: languageFamily
        // answers '' and the card draws exactly what it drew before.
        language: share.language,
      }),
      // Author / actor portraits, which load lazily.
      loadFaceImages([...drawnFaces.map((f) => f.url), ...(drawnSignature ? [drawnSignature.url] : [])]),
      // The material's tile.
      loadTileImage(tileFor(imageMaterial, "card").url),
    ]).then(redraw);
    window.addEventListener("tippani:theme", redraw);
    return () => {
      cancelled = true;
      window.removeEventListener("tippani:theme", redraw);
    };
    // faceKind and NOT drawnFaces: the latter is a fresh array on every render,
    // so listing it would re-run this effect forever. `share` already covers the
    // two arrays themselves; faceKind is the only new thing that can change which
    // of them is drawn.
  }, [share, selected, imageTheme, imageMaterial, portrait, canPortrait, swap, useColor, faceKind, signatureOn, canSignature]);

  async function download() {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const blob = await new Promise((res) => canvas.toBlob(res, "image/png"));
    if (!blob) return setErr(t("error.render.image"));
    // Phones get the native share sheet (save to Photos/Files, or share
    // straight on) via a named File. The anchor-download path is broken on
    // mobile two ways: iOS Safari — and installed PWAs especially — ignore
    // a.download on blob: URLs (the file saves under the blob's UUID, the
    // "hash" filename), and the async save races URL.revokeObjectURL (a
    // truncated, corrupt PNG). Desktop keeps the plain download it had.
    if (mobile && navigator.canShare && navigator.share) {
      const file = new window.File([blob], "tippani-quote.png", { type: "image/png" });
      if (navigator.canShare({ files: [file] })) {
        try {
          await navigator.share({ files: [file] });
          onShared?.();
          return;
        } catch (e) {
          if (e?.name === "AbortError") return; // user closed the sheet — not an error
          // anything else falls through to the server round-trip below
        }
      }
    }
    // Phones without a usable Web Share API — Android WebView wrappers
    // (Native Alpha) never implement it, and plain-HTTP origins strip it —
    // round-trip through the server instead: stage the PNG, then download the
    // returned one-shot URL. A real URL + Content-Disposition survives the
    // WebView DownloadManager boundary that garbles blob: names and bytes.
    if (mobile) {
      try {
        const form = new FormData();
        form.append("file", blob, "tippani-quote.png");
        const r = await globalThis.fetch(apiURL("/share/image"), { method: "POST", body: form });
        if (r.ok) {
          const { url } = await r.json();
          const a = document.createElement("a");
          a.href = apiURL(url);
          a.download = "tippani-quote.png";
          document.body.appendChild(a);
          a.click();
          a.remove();
          onShared?.();
          return;
        }
      } catch {
        // server unreachable — the blob anchor below is the last resort
      }
    }
    const href = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = href;
    a.download = "tippani-quote.png";
    document.body.appendChild(a);
    a.click();
    a.remove();
    // Revoke LATER: browsers save blob URLs asynchronously (mobile especially);
    // an immediate revoke truncates the download into a corrupt file.
    setTimeout(() => URL.revokeObjectURL(href), 60_000);
    onShared?.();
  }

  // Published for the header's share glyph. Assigned on every render so the
  // closure the header calls is always the current one (it captures `share`,
  // `selected`, the chosen skin and the live canvas).
  // Published for the header's two glyphs — copy and download. Assigned on every
  // render so the closures the header calls are always the current ones (they
  // capture `share`, `selected`, the chosen skin and the live canvas).
  if (actionRef) actionRef.current = { download, copy: copyImage, busy };

  async function copyImage() {
    const canvas = canvasRef.current;
    if (!canvas || !canCopyPicture()) return;
    setBusy(true);
    try {
      const blob = await new Promise((res) => canvas.toBlob(res, "image/png"));
      await navigator.clipboard.write([new window.ClipboardItem({ "image/png": blob })]);
      toast(t("common.action.copy.done.label"));
      onShared?.();
    } catch {
      setErr(t("share.image.copy.unsupported.error"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div>
      {/* THE ON/OFF CHOICES ARE ONE ROW OF CHIPS, not a labelled two-state switch each.
          Backdrop, Swap, Signature and Colour are independent yes/no answers, and a
          segmented Off/On spent a whole line and a 60px switch on every one (the owner:
          "they take too large a space"). A lit chip is the same bit in a fraction of the
          room, and the set reads at a glance. Theme and Material choose among many, so
          they stay dropdowns; Actor/Character is either-or, so it stays a pair. */}
      <div className="mb-2 flex flex-wrap items-center gap-x-5 gap-y-2">
        <div className="flex flex-wrap items-center gap-2">
          <MonoLabel>{t("share.image.theme.label")}</MonoLabel>
          <Select
            ariaLabel={t("share.image.theme.aria")}
            value={imageTheme}
            onChange={setImageTheme}
            options={imageThemes()}
          />
          <InfoDot title={t("share.image.theme.info.title")} text={t("share.image.theme.info.body")} />
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <MonoLabel>{t("share.image.material.label")}</MonoLabel>
          <Select
            ariaLabel={t("share.image.material.aria")}
            value={imageMaterial}
            onChange={setImageMaterial}
            options={imageMaterials()}
          />
        </div>
      {canFaceKind && (
        <div className="flex flex-wrap items-center gap-2">
          <MonoLabel>{t("share.image.facekind.label")}</MonoLabel>
          <Toggle
            ariaLabel={t("share.image.facekind.aria")}
            value={faceKind}
            onChange={setFaceKind}
            options={[
              ["actor", t("share.image.facekind.actor.label")],
              ["character", t("share.image.facekind.character.label")],
            ]}
          />
          <InfoDot title={t("share.image.facekind.info.title")} text={t("share.image.facekind.info.body")} />
        </div>
      )}
      </div>
      {(canPortrait || canSignature || canColor) && (
        <ChipSwitches
          className="mb-2"
          ariaLabel={t("share.image.options.aria")}
          onToggle={(key, on) => {
            if (key === "backdrop") setPortrait(on);
            else if (key === "swap") setSwap(on);
            else if (key === "signature") setSignatureOn(on);
            else if (key === "colour") setUseColor(on);
          }}
          options={[
            canPortrait && { key: "backdrop", on: portrait, label: t("share.image.portrait.backdrop.label"), hint: t("share.image.portrait.info.body") },
            // WHENEVER THERE IS SOMEBODY TO SWAP, and not only on a backdrop: gated on
            // `portrait` it was never seen on the default settings. Both layouts
            // honour it (drawQuoteCard).
            canPortrait && { key: "swap", on: swap, label: t("share.image.sides.swap.label"), hint: t("share.image.sides.info.body") },
            canSignature && { key: "signature", on: signatureOn, label: t("share.image.signature.info.title"), hint: t("share.image.signature.info.body") },
            canColor && { key: "colour", on: useColor, label: t("share.image.colour.info.title"), hint: t("share.image.colour.info.body") },
          ].filter(Boolean)}
        />
      )}
      <MonoLabel className="mb-1.5 block">{t("share.preview.label")}</MonoLabel>
      <div className="share-image-preview">
        <canvas ref={canvasRef} className="share-image-canvas" aria-label={t("share.image.preview.aria")} />
      </div>
      {err && (
        <p className="microcopy mt-2" style={{ color: "var(--error)" }}>
          {err}
        </p>
      )}
    </div>
  );
}

// ---- the dialog --------------------------------------------------------
export function ShareDialog({ share, seen, onClose }) {
  // ITS OWN BACK ENTRY — see PersonModal. Mounted only while open, and the one
  // scrim in this file, so it registers unconditionally.
  useBackToClose(true, onClose)
   // The page behind an overlay does not move. Without this a wheel or a swipe
  // running past the end of the dialog scrolls the page you cannot see, which is
  // still scrolled when you close this. Ref-counted, so a dialog opened from
  // inside a sheet does not unlock the sheet on its way out.
  useBodyScrollLock(true)
 // IMAGE OPENS THE DIALOG. It was WhatsApp, on the reasoning that the text
  // formats are the cheap ones — but a text format is a thing you paste, and
  // pasting is what the copy glyph on the card is for now. What the sheet is FOR
  // is the picture: the one output that needs choosing a skin, a portrait and a
  // colour before it is worth anything, and the one nobody can produce any other
  // way. So it is first in the row and it is what you land on.
  const [format, setFormat] = useState("image");
  const fields = useMemo(() => fieldsOf(share), [share]);
  // Everything on, except the parts shareDefaults holds back — the page number,
  // the save-date, and the work's own year, which the credit line beside it has
  // already named. The user can flip any of them per share. Shared with the
  // cards' copy glyph so the two cannot drift.
  const [selected, setSelected] = useState(() => shareDefaults(share));
  const [text, setText] = useState("");
  const [copied, setCopied] = useState(false);
  const mobile = useIsMobileScreen()
  // A tab pressed where the row runs under its fade is brought whole into view,
  // which shows the one after it: the way along the row for a mouse that cannot
  // scroll sideways and does not think to drag.
  const formatRow = useRef(null);
  useEffect(() => {
    formatRow.current?.querySelector('[aria-selected="true"]')?.scrollIntoView?.({ block: "nearest", inline: "nearest" });
  }, [format]);
  // Sharing a quote counts as "seeing" it (spaced-repetition reinforcement).
  // Fire once per dialog, on the first successful copy/download, for the item
  // being shared. Fire-and-forget: it's a marginal bump, off unless srSeen > 1.
  // The picture panel's share action, so the header glyph above can fire it.
  const shareImage = useRef(null);
  const seenFired = useRef(false);
  const markSeen = () => {
    if (seenFired.current || DEMO || !seen?.id) return;
    seenFired.current = true;
    json("POST", "/review/seen", { kind: seen.kind, id: seen.id });
  };

  const active = SHARE_FORMATS.find((f) => f.id === format) || SHARE_FORMATS[0];
  // "Image" is a format alongside the text ones — same field-picking, rendered
  // to a PNG instead of copyable text (ROADMAP §10).
  const isImage = format === "image";
  // EACH FORMAT WEARS ITS OWN MARK, and the row is five equals rather than five
  // words. The owner drew them and sent them in: two service marks and three file
  // shapes, in one frame so no one of the five reads as a different kind of choice.
  //
  // THE LABEL IS A NODE AND THE THIRD ELEMENT IS THE WORD. Select matches typing
  // against that third element, because a label that is an element would otherwise
  // be String()'d into "[object Object]" and match nothing — the same reason the
  // typeface picker carries one. Toggle takes the same triples and reads [1].
  //
  // AND THE NOUN IS STILL SAID. The mark is aria-hidden and the format's name is
  // real text beside it, so this is a picture ADDED to a word rather than one
  // standing in for it — a share sheet is not a place to make somebody guess.
  const formatMark = {
    image: <IconShareImage size={17} />,
    whatsapp: <IconShareWhatsApp size={17} />,
    plaintext: <IconSharePlain size={17} />,
    markdown: <IconShareMarkdown size={17} />,
    reddit: <IconShareReddit size={17} />,
  };
  const formatOption = (id, name) => [
    id,
    <span key={id} className="share-format-option">{formatMark[id]}{name}</span>,
    name,
  ];
  const formatOptions = [
    formatOption("image", t("share.format.image.name")),
    ...SHARE_FORMATS.map((f) => formatOption(f.id, f.name)),
  ];

  // Regenerate the source whenever the format or the chosen fields change.
  // Manual edits to the textarea persist until the next such change.
  useEffect(() => {
    setText(buildShareText(share, selected, format));
    setCopied(false);
  }, [share, selected, format]);

  // ONE OWNER FOR ESCAPE — see useEscape in ui.jsx.
  useEscape(true, onClose);

  async function copy() {
    // copyText falls back to execCommand on insecure origins (self-hosted over
    // HTTP), where navigator.clipboard is undefined and the old path silently
    // no-opped — that was the "copy does nothing" bug.
    const ok = await copyText(text);
    if (ok) {
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
      markSeen();
    }
  }

  const preview = useMemo(() => renderShareHTML(text, format), [text, format]);

  // PORTALLED TO <body>, as ConfirmDialog and FormModal are. Drawn in place, this
  // window sat inside whatever opened it: a book page's quote column is masked by
  // its own edge fade, which clips a fixed child to the column and lets the header
  // and the title column paint over it (W-084).
  return createPortal(
    <div
      className={SCRIM}
      onMouseDown={backdropClose(onClose)}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={t("share.dialog.aria")}
        className="hand-card hc-r2 mx-auto w-full max-w-3xl px-6 py-6"
      >
        {/* Title, then the two glyphs: share, then close. The worded Close that
            used to sit in the footer is gone — a window that already has a × in its
            corner does not need a second way out written in words, and the footer
            row it left behind is one less thing between the picture and the reader.
            The share action came UP here from the picture panel so the two live
            together: they are the only two things you do to this window. */}
        <div className="mb-4 flex items-start justify-between gap-3">
          <h2 className="display-title text-xl">{t("share.dialog.title")}</h2>
          <span className="flex items-center gap-1">
            {isImage && canCopyPicture() && (
              <FieldIconButton
                icon={<IconCopy />}
                ariaLabel={t("share.image.copy.label")}
                onClick={() => shareImage.current?.copy()}
                tooltip={t("share.image.copy.label")}
              />
            )}
            {isImage && (
              <FieldIconButton
                icon={<IconDownload />}
                ariaLabel={t("share.image.download.label")}
                onClick={() => shareImage.current?.download()}
                tooltip={t("share.image.download.tip")}
              />
            )}
            <CloseButton onClick={onClose} />
          </span>
        </div>

        {/* format toggle; what each one produces lives behind the dot */}
        <div className="mb-4 flex flex-wrap items-center gap-3">
          <MonoLabel>{t("share.format.label")}</MonoLabel>
          {/* THE CONTROL AND ITS DOT WRAP AS ONE, so the dot is never left on a
              line of its own under the label. */}
          <div className="flex min-w-0 max-w-full items-center gap-3">
            {mobile ? (
              <Select
                ariaLabel={t("share.format.aria")}
                value={format}
                onChange={setFormat}
                options={formatOptions}
              />
            ) : (
              // Five named tabs are wider than the window once the type is turned
              // up, so the row scrolls under a fade there.
              <Scroller className="share-format-toggle" innerRef={formatRow}>
                <Toggle
                  ariaLabel={t("share.format.aria")}
                  value={format}
                  onChange={setFormat}
                  options={formatOptions}
                />
              </Scroller>
            )}
            {/* The dot is TITLED with the format, so it announces as "More
                information: WhatsApp" and re-reads as the selection changes,
                rather than sitting there as an anonymous i beside a control whose
                meaning it depends on. */}
            <InfoDot
              title={isImage ? t("share.format.image.name") : active.name}
              text={
                isImage ? (
                  IMAGE_LOGIC()
                ) : (
                  <>
                    {active.logic}
                    <code className="share-hint mt-2">{active.hint}</code>
                  </>
                )
              }
            />
          </div>
        </div>

        {/* choose what to include */}
        {fields.length > 0 && (
          <div className="mb-4">
            <MonoLabel className="mb-2 block">{t("share.include.label")}</MonoLabel>
            <div className="flex flex-wrap gap-x-4 gap-y-2">
              {fields.map((f) => (
                <label
                  key={f.id}
                  className="flex items-center gap-2"
                  style={{ cursor: "pointer" }}
                >
                  <input
                    type="checkbox"
                    checked={!!selected[f.id]}
                    onChange={(e) =>
                      setSelected((s) => ({ ...s, [f.id]: e.target.checked }))
                    }
                  />
                  <span className="microcopy">{f.label}</span>
                </label>
              ))}
            </div>
          </div>
        )}

        {/* Image: rendered card + download/copy. Text: editable source ↔ live
            rendered preview. */}
        {isImage ? (
          <QuoteImagePanel share={share} selected={selected} onShared={markSeen} actionRef={shareImage} />
        ) : (
          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <MonoLabel className="mb-1.5 block">{t("share.text.label")}</MonoLabel>
              <textarea
                dir="auto"
                className="tp-input share-source"
                rows="11"
                value={text}
                onChange={(e) => setText(e.target.value)}
                aria-label={t("share.text.aria")}
              />
            </div>
            <div>
              <MonoLabel className="mb-1.5 block">{t("share.preview.label")}</MonoLabel>
              <div className="share-preview" aria-live="polite">
                {text.trim() ? (
                  preview
                ) : (
                  <p className="microcopy">{t("share.preview.empty")}</p>
                )}
              </div>
            </div>
          </div>
        )}

        {!isImage && (
          <div className="mt-5 flex items-center justify-end gap-2">
            <button className={PRIMARY} onClick={copy}>
              {t(copied ? "common.action.copy.done.label" : "common.action.copy.label")}
            </button>
          </div>
        )}
      </div>
    </div>,
    document.body,
  );
}
