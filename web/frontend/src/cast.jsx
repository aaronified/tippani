// A work's people: the characters, who plays them, and both of their pictures.
//
// WHAT WAS MISSING. 0048 built `work_cast` and six routes to edit it, and said so
// in its own header: "THERE IS NO SCREEN FOR ANY OF THIS YET, deliberately". Then
// 0049 and 0050 added the character image and somewhere to keep it, and
// POST /cast/{id}/image was written to fetch one on demand — "so a client may call
// this for every chip it is about to draw". No client ever did. So a library could
// hold a full cast with a TheTVDB art URL on every row, and the reader saw no cast
// list and no character faces, because nothing had ever asked for the bytes.
//
// This is that screen, and the thing that asks.
//
// TWO PICTURES OF TWO DIFFERENT THINGS, which is the distinction the schema went
// out of its way to keep and the one this panel exists to make editable. The
// CHARACTER's picture is the role in costume and belongs to the cast row
// (work_cast.character_image_path); the ACTOR's is a headshot and belongs to the
// PERSON (people.image_path), shared by every work they are in. Editing them in one
// place would be convenient and wrong: change Viola Davis's headshot here and it
// changes on every film she is in, which is correct and has to be visible as such.
// So the row shows both and sends you to the person's own panel for theirs.
//
// THE FALLBACK IS UPSTREAM'S. Most roles have no art of their own even on TheTVDB,
// and every TMDB-sourced row has none by definition, so a row with no character
// picture shows the actor's — which is what TheTVDB's own site does, and what the
// quote cards already do.

import { useContext, useEffect, useMemo, useRef, useState } from 'react'
import { coverImgURL, errText, inReadersWords, json, upload } from './api.js'
import { registerSessionCache } from './sessionCaches.js'
import { t } from './i18n.js'
import { Face } from './characterRows.jsx'
import { useFraming } from './FrameEditor.jsx'
import { usePersonOpener } from './personOpen.jsx'
import { personImgURL, usePeople } from './people.jsx'
import {
  ErrorText,
  Field,
  FieldIconButton,
  FieldSourceTag,
  GhostButton,
  IconCheck,
  IconClose,
  IconDelete,
  IconEdit,
  IconLink,
  IconPicture,
  IconPlus,
  IconFetch,
  IconSearch,
  IconUpload,
  useFilePick,
  IconUsers,
  InfoDot,
  MonoLabel,
  UnsavedFieldsContext,
  useEdgeScroll,
  PanelHost,
  usePanelStack,
  sourceName,
  sourceFailText,
  unansweredText,
} from './ui.jsx'

// The second column's name, from the machine value the server sends. `actor_role`
// has been on the wire since 0048 with a comment saying the words belong to the
// screen that renders it — this is that screen, so this is where the words are.
const roleLabel = (role) =>
  role === 'voice' ? t('cast.role.voice.label') : t('common.field.actor.label')

// THE PICTURES A WORK PAGE IS ABOUT TO DRAW ARE ONE REQUEST (3.1.0), and the
// server fetches them. A role's character art and an actor's headshot were each
// fetched from here, one request per picture — twenty roles, twenty requests —
// by three loops: this panel's, the film board's and the headshot hook both used.
// `POST /{books|movies}/{id}/cast/art` does the lot on the server, serially and
// under the same caps (twenty roles, twenty names), within a time budget, and
// answers how many of each arrived; the page then re-reads what changed.
//
// TWENTY NAMES, for the reason twenty of anything is: metadata.maxCast, the
// largest cast a provider seed can produce. The server holds the same cap.
const PORTRAIT_ASK_CAP = 20

// ONE REQUEST IN FLIGHT PER WORK, shared by every surface on the page. The film
// board and the Details panel's cast list draw the same faces, and a parent's
// refetch re-runs a surface's effect while its request is still out; either
// would otherwise send the same request twice. A surface whose names the request
// in flight already carries joins it and hears the same answer; one with names
// it does not carry asks for those, after it.
//
// ENROLLED AS A SESSION CACHE, though it holds a request rather than an answer:
// the next reader on this browser opening the same work would otherwise join the
// last reader's request. Signing out forgets every request in the air, and a
// request that lands after that removes only its own entry.
const castArtInFlight = new Map()
registerSessionCache(() => castArtInFlight.clear())
function askCastArt(kind, id, names) {
  const key = `${kind}:${id}`
  const running = castArtInFlight.get(key)
  if (running) {
    const rest = names.filter((n) => !running.names.has(n))
    return rest.length ? running.promise.then(() => askCastArt(kind, id, rest)) : running.promise
  }
  const path = kind === 'book' ? 'books' : 'movies'
  const entry = { names: new Set(names), promise: null }
  entry.promise = json('POST', `/${path}/${id}/cast/art`, { names }).finally(() => {
    if (castArtInFlight.get(key) === entry) castArtInFlight.delete(key)
  })
  castArtInFlight.set(key, entry)
  return entry.promise
}

// useCastArt — the faces a work page is about to draw, fetched because it is
// about to draw them.
//
// THE COMPLAINTS IT ANSWERS, both still true of the page without it: a film's
// board showed the actor fallback for ever unless somebody opened the People
// panel, because nothing else asked for the character art a TheTVDB cast
// carries; and "people images are not auto fetched still and needs to be
// manually fetched", because nothing but an opened person asked for a headshot.
//
// IT COSTS NOTHING WHEN THERE IS NOTHING TO DO, and that is the whole design. The
// page already holds the cast (each row says whether it has a provider picture
// and no file) and the map of who has a stored headshot, so it can tell with no
// request at all whether anything is missing — and a work whose faces are local
// sends nothing.
//
// A NAME IS ASKED ONCE PER MOUNT, resolved or not. "Ask for everyone the map has
// no picture for" re-asks on every render for the people who have no findable
// headshot, which is most minor credits, for ever; re-opening the page is how you
// retry. The character art is asked for once per work per mount, for the same
// reason.
//
// `onFilled({characters, portraits})` fires only when something arrived, so the
// page re-reads the one list that changed — a refetch that changes nothing is a
// request and a re-render for free.
//
// `kind` is the WORK's: a book has characters and no actors, so it sends no
// names and asks only when a role has art to fetch.
export function useCastArt(kind, workID, { cast = [], names = [], people = {}, onFilled = null } = {}) {
  const asked = useRef(null)
  if (asked.current === null) asked.current = new Set()
  const artAsked = useRef('')
  const filled = useRef(onFilled)
  filled.current = onFilled
  const mounted = useRef(true)
  useEffect(() => {
    mounted.current = true
    return () => { mounted.current = false }
  }, [])
  // WHICH ANSWERS THIS SURFACE HAS HEARD. The effect re-runs whenever the page
  // redraws its cast or its headshot map, and a re-run while the request is out
  // joins it — so two runs can be waiting on one answer, and it is reported once.
  // A redraw is not a reason to drop the answer either: the run that asked
  // reports what arrived even if a later run found nothing left to ask. (A Set of
  // a mount's requests stays tiny: a request per work, plus one per late name.)
  const heard = useRef(new Set())
  const current = useRef('')
  useEffect(() => {
    if (!workID) return
    const key = `${kind}:${workID}`
    current.current = key
    const art = artAsked.current !== key && (cast || []).some((c) => c?.character_image_url && !c?.character_image_path)
    const want = []
    if (kind !== 'book') {
      for (const raw of names || []) {
        const name = String(raw || '').trim()
        if (!name || asked.current.has(name) || people?.[name]?.image_path) continue
        want.push(name)
        if (want.length >= PORTRAIT_ASK_CAP) break
      }
    }
    if (!art && want.length === 0) return
    // MARKED BEFORE THE AWAIT: a re-render while the request is out would
    // otherwise ask for the same names again.
    for (const n of want) asked.current.add(n)
    const asking = askCastArt(kind, workID, want)
    asking.then((r) => {
      if (!mounted.current || heard.current.has(asking)) return
      heard.current.add(asking)
      // The art of THIS work has been asked for — unless the page moved on to
      // another work while the answer was out, whose art is still to ask.
      if (current.current === key) artAsked.current = key
      if (!r.ok) return
      const characters = r.data?.character_images || 0
      const portraits = r.data?.portraits || 0
      if (characters || portraits) filled.current?.({ characters, portraits })
    })
  }, [kind, workID, cast, names, people])
}

// `onCastChanged` IS NAMED FOR WHAT IT MEANS, and it hands over THE NEW CAST.
//
// Both halves were learned the hard way. It used to be called `onChanged` and was
// wired straight to the host's record SETTER — `onChanged={setMovie}` in
// Movies.jsx, `setBook` in Library.jsx — and called with no argument, so a save
// ran `setMovie(undefined)` and both pages, which render behind `{movie && …}`,
// unmounted. Correcting a character's name took the film page and the dialog on
// top of it off the screen.
//
// The repair for that renamed the prop and passed the host its OWN record back —
// which never blanks anything and also never does anything, because setting state
// to the same reference is a bail-out in React. The panel's edits reached nobody:
// the character combobox, the film board's cast list and the line form's
// suggestions all kept the old cast until the page was reloaded by hand.
//
// So it passes the rows it has just reloaded. The host builds a new record around
// them (WorkDetails.jsx), which re-renders and is what the boards read. A prop
// whose name says "the record changed" must never be called by something that
// means "the cast changed" — and a callback that cannot say WHAT changed is a
// callback the host cannot act on.
// `onOpenCharacter` takes a cast row and opens that character's own page — the
// door the character NAME is now, rather than the picture editor it used to open.
//
// A FUNCTION FROM ABOVE RATHER THAN THE PANEL ITSELF. identity.jsx imports the
// picture hook out of this file, so building the panel here would close the cycle
// — and the caller is the one holding the stack to push onto anyway.
//
// OPTIONAL, and stated as fact rather than justified by a caller that does not
// exist: the one production caller always passes it, and what the guard actually
// buys is that this section still renders standalone — which is how the source
// test drives it, and what stops an omission becoming a crash instead of the
// pre-2.3.x behaviour.
export function CastSection({ kind, item, onCastChanged, onOpenCharacter }) {
  const path = kind === 'book' ? 'books' : 'movies'
  const [rows, setRows] = useState(null) // null while loading
  const [role, setRole] = useState('none')
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState('')
  // OPEN, NOT COLLAPSED. This started behind a "People" button because a film's
  // twenty rows would have dominated the Details panel — and the cost of that was
  // the owner's report: "i cannot see any cast character". A list you have to know
  // to ask for is a list nobody knows about. It still closes, and the close is now
  // the only thing the header's ✕ does.
  const [open, setOpen] = useState(true)
  const [adding, setAdding] = useState(false)
  // THE PERSON'S OWN SCREEN, REACHABLE FROM HERE AT LAST. The performer behind a cast row
  // was handed `setPerson` straight, so it opened the older panel whatever the
  // person's record held — this screen had no panel host at all, which is why the
  // pack's person screen looked absent rather than unreachable. See
  // personOpen.jsx: the id decides which of the two surfaces answers.
  const personStack = usePanelStack()
  const openPerson = usePersonOpener(personStack)
  // ONLY WHERE THERE IS AN ACTOR TO LOOK UP. This map exists to put a headshot
  // beside a cast row's second column, and a book has no second column — the API
  // refuses one — so asking for a book's people was a request per opening whose
  // answer nothing could read.
  const { map: actorMap, reload: reloadActors } = usePeople(kind === 'book' ? '' : 'actor')
  // THE HEADSHOTS THIS PANEL IS ABOUT TO DRAW. A row with no character picture of
  // its own falls back to the actor's — upstream's own fallback, see the header —
  // so a panel whose actors have no stored portrait shows a column of blank boxes
  // and gives the reader no clue that anything could fill them. Nothing had ever
  // asked outside PersonModal, one person at a time, by hand.
  const actorNames = useMemo(
    () => [...new Set((rows || []).map((c) => (c.actor || '').trim()).filter(Boolean))],
    [rows],
  )
  const load = async () => {
    const r = await json('GET', `/${path}/${item.id}/cast`)
    if (!r.ok) return setErr(errText(r, t('error.load.cast')))
    setErr('')
    setRole(r.data.actor_role || 'none')
    setRows(r.data.cast || [])
    return r.data.cast || []
  }

  // THE MISSING HALF OF 0050, AND THE HEADSHOTS BESIDE IT. A row carries the
  // provider's art URL from the moment the cast is fetched and an empty path until
  // somebody asks for the bytes, and a row with no art of its own falls back to
  // the actor's headshot — so a panel whose actors have no stored portrait is a
  // column of blank boxes. This asks for both, in the page's one request (see
  // useCastArt), while the panel is open, and re-reads the list that changed.
  //
  // A failure is silent by design: the request is idempotent and cheap to make
  // again, the row falls back meanwhile, and a red line over a cast list because
  // one of twenty pictures did not download would be worse than the picture.
  useCastArt(kind, open ? item.id : null, {
    cast: rows,
    names: actorNames,
    people: actorMap,
    onFilled: ({ characters, portraits }) => {
      if (characters) load()
      if (portraits) reloadActors()
    },
  })

  useEffect(() => {
    if (open) load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, item.id])

  async function save(id, fields) {
    setBusy('row')
    const r = await json('PUT', `/cast/${id}`, fields)
    setBusy('')
    if (!r.ok) { setErr(errText(r, t('error.save.generic'))); return false }
    setErr('')
    onCastChanged?.(await load())
    return true
  }

  async function add(fields) {
    setBusy('add')
    const r = await json('POST', `/${path}/${item.id}/cast`, fields)
    setBusy('')
    if (!r.ok) { setErr(errText(r, t('error.save.generic'))); return false }
    setErr('')
    onCastChanged?.(await load())
    return true
  }

  async function remove(id) {
    setBusy('row')
    // WHAT WAS THERE BEFORE, so the reload can be compared with it. See below.
    const gone = (rows || []).find((x) => x.id === id)
    const r = await json('DELETE', `/cast/${id}`)
    setBusy('')
    if (!r.ok) return setErr(errText(r, t('error.delete.generic')))
    const after = await load()
    // A DELETE THAT DOES NOT STICK SAYS SO, at the moment it does not stick. A
    // character this work's own quotes name is put back on the list by the read
    // that follows — the reader's own line is a claim they made by hand, and
    // honouring it is deliberate — but pressing ✕, watching the row go and
    // finding it there again is indistinguishable from a delete that is broken,
    // which is the report this area has already produced four times.
    //
    // READ OFF THE RELOAD RATHER THAN ASKED OF THE SERVER. The reload happens
    // either way, and the server already answers 204 on every deletion: a second
    // shape of answer would be a protocol change to carry a fact the client can
    // see for itself, and three existing tests would have had to learn it.
    const back = !!gone && (after || []).some((x) => x.character === gone.character)
    setErr(back ? t('cast.delete.returns.note') : '')
    onCastChanged?.(after)
  }

  // A picture the reader chose, through the same route the provider's goes
  // through — so nothing downstream can tell one from the other, and a later
  // refetch leaves it alone (the path is not a provider fact).
  // `source` is the strip's supplier for a picture taken from it, and nothing for
  // a pasted address, which the server records as the reader's.
  async function setImage(id, url, source) {
    setBusy('image')
    const r = await json('POST', `/cast/${id}/image`, { image_url: url, ...(source ? { image_source: source } : {}) })
    setBusy('')
    if (!r.ok) return setErr(errText(r, t('error.load.cast-picture')))
    setErr('')
    setRows((cur) => (cur || []).map((x) => (x.id === id ? { ...x, ...r.data } : x)))
  }

  // THE UPLOAD HALF, for a row's picture to be KEPT once it has been framed: the same route the
  // identity sheet uses for this row (POST /cast/{id}/image/upload). The row used to have none
  // here, so a picture chosen on a cast list went by its address, unframed.
  async function uploadImage(id, file) {
    setBusy('image')
    const r = await upload(`/cast/${id}/image/upload`, file)
    setBusy('')
    if (!r.ok) return setErr(errText(r, t('error.upload.generic')))
    setErr('')
    setRows((cur) => (cur || []).map((x) => (x.id === id
      ? { ...x, character_image_path: r.data?.character_image_path || r.data?.path || x.character_image_path, character_image_source: 'manual' }
      : x)))
  }

  if (!open) {
    return (
      <div className="flex flex-wrap items-center gap-2">
        <GhostButton type="button" onClick={() => setOpen(true)}>
          <IconUsers />
          <span>{t('cast.open.label')}</span>
        </GhostButton>
        <InfoDot title={t('cast.info.title')} text={t('cast.info.body')} />
      </div>
    )
  }

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        <MonoLabel>{t('cast.heading.label')}</MonoLabel>
        <InfoDot title={t('cast.info.title')} text={t('cast.info.body')} />
        <span className="flex-1" />
        <FieldIconButton
          icon={<IconPlus />}
          ariaLabel={t('cast.add.aria')}
          onClick={() => setAdding(true)}
          disabled={!!busy}
        />
        <FieldIconButton
          icon={<IconClose plain />}
          ariaLabel={t('common.action.close.label')}
          onClick={() => setOpen(false)}
        />
      </div>

      <ErrorText>{err}</ErrorText>

      {rows === null ? (
        <p className="microcopy">{t('common.state.loading')}</p>
      ) : rows.length === 0 ? (
        <p className="microcopy">{t('cast.empty.prose')}</p>
      ) : (
        <ul className="cast-list">
          {rows.map((c) => (
            <CastRow
              key={c.id}
              row={c}
              role={role}
              busy={!!busy}
              actor={actorMap[c.actor]}
              workTitle={item.title}
              mediaType={kind === 'book' ? 'book' : item.media_type || 'movie'}
              onSave={(f) => save(c.id, f)}
              onRemove={() => remove(c.id)}
              onImage={(u, source) => setImage(c.id, u, source)}
              onUpload={(file) => uploadImage(c.id, file)}
              onOpenPerson={c.actor ? () => openPerson({ kind: 'actor', name: c.actor, person: actorMap[c.actor] }) : null}
              // BOTH HALVES REQUIRED. `character_id` is nullable — 0056 links the
              // pair on demand and a library that has not been through the
              // characters console has rows with none — so a row with no record
              // has no page to open and keeps the picture editor instead.
              onOpenCharacter={onOpenCharacter && c.character_id ? () => onOpenCharacter(c) : null}
            />
          ))}
        </ul>
      )}

      {adding && (
        <CastAdd
          role={role}
          busy={!!busy}
          onCancel={() => setAdding(false)}
          onAdd={async (f) => { if (await add(f)) setAdding(false) }}
        />
      )}

      <PanelHost stack={personStack} />
    </div>
  )
}

// usePicturePicker — a face you press, and the editor it opens.
//
// TWO NODES AND NOT A COMPONENT, because its callers put them in different places:
// a cast row leads with the face and drops the editor below the whole row, while
// the character page puts the face on a card and the editor under it. A component
// returning both would have to be rendered twice or wrapped, and a wrapper is a
// box neither layout has room for.
//
// WHY IT IS SHARED. The app has exactly one thing that knows how to look for a
// picture of somebody — `POST /images/search`, plus the browser tab it opens where
// no supplier is configured — and three screens want it: a work's cast row, a
// character's page, a person's record. The parts that differ are the search body
// and the fallback query, so those are parameters and everything else is here. A
// second implementation would be a second place the ladder, the two fallbacks and
// the no-supplier tab have to agree, and they would agree until one was edited.
//
// PersonForm (people.jsx) still carries its own, deliberately: its picker does not
// write, it fills a field a form submit later sends with eight others. Same
// controls, a different lifecycle, and folding them together would mean this hook
// growing a "do not save yet" mode.
// `faceName` is whose face this is — the character on a cast row, the person on a
// portrait — and it exists only to pick one of the six silhouettes (§1.8). It is
// NOT `label`: that is a sentence for a screen reader, and hashing a sentence
// would give one character two faces the day its aria-label was reworded.
export function usePicturePicker({
  face, faceName = '', label, urlLabel, busy, search, fallbackQuery, onPicked,
  // ---- the pack's NAMED verb row, and why it is an option rather than the
  // only shape ----------------------------------------------------------------
  //
  // Two callers want two different affordances over the same three mechanisms. A
  // CAST ROW is a table: it leads with the face, the face is the control, and a
  // row of three labelled buttons per cast member would be sixty buttons on a
  // film. An IDENTITY SHEET has one picture and a whole block for it, and the
  // pack draws that block with `Fetch · Upload · Paste URL` spelled out
  // (`character-popup.dc.html:1257-1260`) — because a picture verb that goes
  // wrong is expensive to undo and an unlabelled glyph is a guess.
  //
  // So `named` turns the row on, and it also takes the inline "find a picture"
  // link OUT of the editor: with the verbs drawn, that link is Fetch a second
  // time, in a different shape, three pixels lower. Two controls for one
  // mechanism is the thing the credit row was just fixed for.
  named = false,
  // onUpload is the caller's, because the route differs per table — a cast row's
  // picture, a character record's, a person's. Absent means the screen has no
  // upload path and the verb is not drawn, which is the honest answer and not a
  // disabled button: a control greyed out with no way to un-grey it tells the
  // reader they have done something wrong.
  onUpload = null,
  // Whether `face` is this slot's OWN picture, which is what Reframe re-saves. A
  // character's work-local slot can be drawing the record's or the performer's
  // instead, and saving that through this slot's upload would copy somebody else's
  // picture into it — so that caller turns the verb off.
  reframeable = true,
}) {
  // ---- FRAMING: SHOW THE FRAME BEFORE THE PICTURE IS KEPT ------------------------
  //
  // A face is a circle, so a wide logo or a half-length photograph arrives with its
  // subject off-centre or outside it, and `object-fit: cover` cut it silently. The
  // flow is the one every picture in the app takes (`useFraming`, FrameEditor.jsx),
  // the same as a cover's: framed BEFORE anything is stored, so cancelling keeps
  // nothing, and keeping stores what was framed through the upload route.
  //
  // A picture that already fits, or one the server could not fetch for the preview,
  // goes the way it always did — by its address, so its supplier is still credited and
  // a real fetch failure is reported by the route that knows it. A framed one is the
  // reader's own picture and is credited so.
  const framer = useFraming({ frame: 'face', name: faceName, onKeep: (blob) => onUpload?.(blob) })
  const frameFile = async (file) => {
    if ((await framer.frameFile(file)) === 'fits') onUpload?.(file)
  }
  const picturePick = useFilePick({
    accept: 'image/*',
    ariaLabel: t('identity.picture.upload.aria', { name: faceName }),
    onFiles: frameFile,
  })
  const picked = async (...args) => {
    // No upload route means nowhere to keep a framed picture, so it goes by its address.
    if (!onUpload) return onPicked(...args)
    // 'framed': the editor keeps it. 'superseded': a newer choice has taken over. Anything else
    // goes by its address as always.
    const how = await framer.frameAddress(args[0])
    if (how === 'fits' || how === 'failed') return onPicked(...args)
  }
  const [urlOpen, setUrlOpen] = useState(false)
  const [url, setUrl] = useState('')
  const [pics, setPics] = useState(null) // null = never asked; [] = asked, nothing found
  // WHAT EACH SUPPLIER DID, which is the half an empty strip could never say. The
  // owner: "character pages silently fail the fetch images. it does not even show
  // whether it is trying correctly in fandom, which has almost all images." The
  // route reports it per rung now — how many it found, and for Fandom which wiki
  // it decided the work lives on — so a miss names itself instead of being silence.
  const [tried, setTried] = useState(null)
  const [picsBusy, setPicsBusy] = useState(false)
  const applyURL = async () => {
    await picked(url.trim())
    setUrl('')
    setUrlOpen(false)
  }

  // A PICTURE OF A ROLE IS SOMETHING ALMOST NOTHING HAS. TheTVDB carries an image
  // per character and is the only supplier that does, so every TMDB-sourced row,
  // every game's typed voice cast and every character in a book has never had one
  // available at all — and the answer used to be sending the reader to a browser
  // tab with two words in the search box.
  //
  // With no supplier configured it still opens that tab, unchanged, for the same
  // reason the people console does: one control, whatever the install can do.
  async function findPicture() {
    setPicsBusy(true)
    const r = await json('POST', '/images/search', search()).catch(() => ({ ok: false }))
    setPicsBusy(false)
    setTried(r.ok ? (r.data?.tried || []) : [])
    // ANY RUNG. See people.jsx: the ladder has more suppliers than the two this
    // test used to name, and a character strip is commonly configured with no
    // Google key at all.
    const configured = r.ok && Object.values(r.data?.sources || {}).some(Boolean)
    if (!configured) {
      window.open(
        `https://www.google.com/search?tbm=isch&q=${encodeURIComponent(fallbackQuery)}`,
        '_blank', 'noopener',
      )
      return
    }
    setPics(r.data?.images || [])
    // AND THE BLOCK THAT DRAWS THEM HAS TO BE OPEN, which is the whole of a
    // defect that shipped on three surfaces.
    //
    // The strip lives inside `pictureEditor`, and `pictureEditor` is gated on
    // `urlOpen`. That was right while the only way to reach `findPicture` was the
    // INLINE link — which is drawn inside that same block, so pressing it means
    // the block is already open. The pack's NAMED verb row put a second way in:
    // `Fetch` sits beside the portrait, outside the block, so pressing it set
    // `pics` into a container nothing was rendering. The request went out, the
    // candidates came back, and the screen did not move.
    //
    // Reported as "character pages silently fail the fetch images", and the same
    // press is on the person panel and both character sheets. A control reached
    // from two places cannot have its result drawn in only one of them — so the
    // find opens what shows the finding, and the inline path, where it is already
    // open, is unchanged.
    setUrlOpen(true)
  }

  const faceButton = (
    <button
      type="button"
      // NO `is-empty` FROM THE STORED PATH. What reads it is keyed on the box
      // `Face` draws, because a picture that failed to arrive is a row with no
      // picture and a class set from the path cannot know that.
      className="cast-face-btn"
      aria-label={label}
      aria-expanded={urlOpen}
      disabled={busy}
      onClick={() => setUrlOpen((v) => !v)}
    >
      {/* NOT A BLANK PLATE. An empty face used to be a grey rectangle under a
          full-size picture icon, which said "press me" and said nothing about
          what the row is; §1.8's silhouette says "a person, unphotographed" and
          the verb moves to the strip the filled rows already use — so the
          affordance is still permanent for an empty row without owning the box.

          AND `Face` DECIDES WHEN THAT PLATE IS DRAWN, which this line used to do
          from the stored path: a portrait whose file has gone is a row with no
          picture, and it was drawing the browser's torn page instead. */}
      <Face src={face} name={faceName} url={(x) => x} className="cast-face" />
      <span className="cast-face-mark" aria-hidden="true"><IconPicture size={16} /></span>
    </button>
  )

  const pictureEditor = urlOpen && (
    <span className="cast-row-url">
      {/* THE SAME OFFER THE PERSON EDITOR MAKES, and for the same reason: asking
          somebody to go and find a picture without helping them look is the
          difference between a field and a chore. Not drawn where the named verb
          row is: there it is Fetch a second time, in a second shape. */}
      {named ? null : (
        <button
          type="button"
          className="tp-link tp-link-icon"
          style={{ fontSize: 'var(--type-ui-11)' }}
          disabled={picsBusy}
          onClick={findPicture}
        >
          <IconSearch />
          <span>{picsBusy ? t('common.state.loading') : t('people.form.image-search')}</span>
        </button>
      )}
      <input
        className="tp-input"
        placeholder={t('cast.picture.placeholder')}
        aria-label={urlLabel}
        value={url}
        onChange={(e) => setUrl(e.target.value)}
        onKeyDown={(e) => {
          if (e.key !== 'Enter' || busy || !url.trim()) return
          e.preventDefault()
          applyURL()
        }}
      />
      <GhostButton type="button" disabled={busy || !url.trim()} onClick={applyURL}>
        {t('common.action.apply.label')}
      </GhostButton>
      {pics && (
        <span className="cast-row-pics">
          <span className="microcopy">
            {/* "Try another name" is the wrong advice where nobody was reached. */}
            {pics.length ? t('cast.picture.pick.prose') : unansweredText(tried) || t('cast.picture.pick.none')}
          </span>
          {/* THE ATTEMPTS, SHOWN WHERE THE PICTURES ARE NOT. Drawn whenever the
              strip came back empty — that is the moment a reader needs to know
              which suppliers were reached and what each said — and also under a
              short strip, because "one picture from Google" and "one picture from
              Fandom" are different answers to the same press.

              A ROW PER RUNG, in the order the ladder ran them, so the reader sees
              that the supplier with the pictures was asked FIRST and still had
              nothing. `note` is the rung's own sentence and is the only part that
              varies: for Fandom it names the wiki, or the slugs that answered
              nothing, which is the sentence that tells them to paste the address. */}
          {tried && tried.length ? (
            <span className="cast-row-tried">
              {tried.map((a) => a.failed ? (
                // NOT "0 pictures": this one was never able to say how many it has.
                <span key={a.source} className="microcopy" style={{ display: 'block', color: 'var(--error)' }}>
                  {sourceFailText(a.failed, sourceName(a.supplier))}
                </span>
              ) : (
                <span key={a.source} className="microcopy" style={{ display: 'block', color: 'var(--faint)' }}>
                  {t('cast.picture.tried.row', {
                    source: sourceName(a.supplier), n: a.hits, count: a.hits,
                  })}
                  {/* THE NOTE IS THE SERVER'S OWN SENTENCE, treated as an error
                      message is: TheTVDB's two are said in the reader's words, and
                      any other comes as it is, since what it names (a wiki slug, a
                      page) does not translate. Keeping it out of the locale string
                      is also what keeps that string a simple plural instead of an
                      ICU select this file has no other use for. */}
                  {a.note ? ` — ${inReadersWords(a.note)}` : ''}
                </span>
              ))}
            </span>
          ) : null}
          <span className="flex flex-wrap gap-2">
            {/* NAMED AS THE COVER STRIP NAMES THEM: a web search's "google" is Google
                Images, not Google Books, and the picture is credited to that slug. */}
            {pics.map((im) => ({ ...im, slug: im.source === 'google' ? 'google-images' : im.source })).map((im) => (
              <button
                key={im.url}
                type="button"
                className="cover-pick"
                aria-label={t('cast.picture.pick.use', { source: sourceName(im.slug) })}
                disabled={busy || framer.previewing}
                onClick={async () => {
                  // The full-size original is stored; the thumbnail was only ever
                  // what the page was allowed to draw.
                  setPics(null)
                  setUrlOpen(false)
                  await picked(im.url, im.slug)
                }}
              >
                <img src={im.thumb || im.url} alt="" loading="lazy" />
                <span className="microcopy">{sourceName(im.slug)}</span>
              </button>
            ))}
          </span>
        </span>
      )}
    </span>
  )

  // THE PACK'S VERB ROW. Three buttons, in the pack's order, each with its icon,
  // its word and the sentence the pack gives it as a title.
  //
  // 44px AND NOT THE PROTOTYPE'S 38, WHICH IS THE ONE MEASUREMENT HERE THAT
  // DEPARTS FROM IT. `character-popup.dc.html` styles these inline at
  // `min-height:38px; font-size:calc(12.5px*var(--u,1))`; the pack's OWN design
  // system says a button is `.tp-btn` — "min-height 44px, radius 9px, 1.4px
  // border" (`handoff/design-system.md:11`, restated at :134) and "44px touch
  // targets" is a hard line at :180. The prototype is a drawing at desktop width
  // and the design system is what binds; `make controls` fails a control under
  // that floor at 390px, so 38 could not ship. `GhostButton` IS that shape
  // already, which is why these are GhostButtons and not a new class: the pack's
  // raised ground, its `--line` border and its 9px radius are what `.tp-btn-ghost`
  // draws. Only the danger variant needs a class, because nothing else in the app
  // is dashed.
  //
  // NO keepLabel, AND THAT WAS THE OWNER'S CORRECTION. It was argued here as the
  // opt-out working as designed — the pack draws these named, so keep the words —
  // and the argument ignored where they are drawn: a column beside a 96px face on
  // a 390px phone. Four labelled buttons at ~176px each stack four rows deep,
  // squeeze the face, push the sheet's first real row below the fold, and the
  // widest of them overflows the panel outright. `auto` already means exactly
  // what is wanted — words where they fit, glyphs where they do not — and
  // keepLabel was overriding the reader's own setting to keep a desktop drawing
  // intact on a screen it was never drawn for. The tooltip carries the word.
  const verbs = !named ? null : (
    <>
      <GhostButton
        type="button"
        className="cs-verb"
        disabled={busy || picsBusy}
        title={t('identity.picture.fetch.tip')}
        icon={<IconFetch />}
        onClick={findPicture}
      >
        {picsBusy ? t('common.state.loading') : t('identity.picture.fetch.label')}
      </GhostButton>
      {onUpload ? (
        <>
          <GhostButton
            type="button"
            className="cs-verb"
            disabled={busy}
            title={t('identity.picture.upload.tip')}
            icon={<IconUpload />}
            onClick={picturePick.open}
          >
            {t('identity.picture.upload.label')}
          </GhostButton>
          {/* THE FILE INPUT IS THE CONTROL AND THE BUTTON IS ITS FACE. A bare
              `<input type=file>` cannot be styled to the pack's button and cannot
              carry the icon, so the app does what every other upload here does:
              hide the input and press it from a real button. That pairing is
              `useFilePick` now — including the clear this site was the first to
              write down: without it a failed upload cannot be retried with the
              same picture, because the input still holds it, `change` never fires
              again, and the reader presses a live button that does nothing. */}
          {picturePick.input}
        </>
      ) : null}
      <GhostButton
        type="button"
        className="cs-verb"
        disabled={busy}
        aria-expanded={urlOpen}
        title={t('identity.picture.paste.tip')}
        icon={<IconLink />}
        onClick={() => setUrlOpen((v) => !v)}
      >
        {t('identity.picture.paste.label')}
      </GhostButton>
      {/* REFRAME — the picture already kept, moved or resized inside its circle. The
          same editor the three verbs above open when a new picture's shape needs it,
          so a picture saved before the editor existed (or one that did not need it
          and now does) can be fixed without finding it again. Only where there is a
          picture of this slot's own to re-save. */}
      {onUpload && reframeable && face ? (
        <GhostButton
          type="button"
          className="cs-verb"
          disabled={busy}
          title={t('frame.reframe.tip')}
          icon={<IconEdit />}
          onClick={() => framer.reframe(face)}
        >
          {t('frame.reframe.label')}
        </GhostButton>
      ) : null}
      {framer.dialog}
    </>
  )

  // A NAMED caller draws the dialog inside `verbs`, which outlives the strip; an unnamed one (a
  // cast-list row) has no verbs, and its pictureEditor closes the moment a picture is chosen,
  // so it is handed the dialog to draw where it will not unmount under it.
  return { faceButton, pictureEditor, verbs, frameDialog: named ? null : framer.dialog, open: urlOpen, setOpen: setUrlOpen }
}

// useCharacterPicture — the picker, wearing what a CHARACTER needs.
//
// The role in costume if we have it, the actor's headshot if not: upstream's own
// fallback, and the reason the face is computed here rather than in the generic
// hook — only this caller has two places to look.
//
// The sentence the server builds is "ACTOR as CHARACTER in TITLE", which is how a
// still is captioned wherever pictures of one are published. THE ROW ID IS WHAT
// REACHES TheTVDB: the server reads the row back scoped to the reader, follows it
// to the work's TheTVDB id and asks for the character's own art — the picture of
// the role, which no search engine has.
export function useCharacterPicture({ row, actor, workTitle, mediaType, busy, onImage, named = false, onUpload = null, actorFace = true }) {
  // THREE RUNGS, AND THE MIDDLE ONE IS NEW. What this work stores for the role,
  // then what the RECORD says the character looks like, then the performer's
  // headshot.
  //
  // THE MERGE IS WHY THE MIDDLE RUNG EXISTS. Fold two same-named characters
  // together and only the appearance that had the still keeps one — so the work
  // you merged from drew a face and the work you merged into drew nothing. The
  // record's default is a picture of the CHARACTER, promoted by the reader from
  // one of their appearances, so it outranks the actor's headshot: the headshot
  // answers "who plays them", which is a different question and the one a book
  // cannot ask at all.
  // AND THE THIRD RUNG IS FOR A PILL, NOT FOR A PORTRAIT — the owner's ruling,
  // and it is about what a screen can be asked. On a chip 22px across, the
  // performer's face is a better guess than a silhouette and nothing is claimed
  // by it. On a sheet whose whole subject is this character's picture, it is a
  // lie the reader cannot see through: the page shows a photograph, so the
  // reader concludes the character has one, and the fact they actually needed —
  // that nobody has set a picture for the role — is the one the substitution
  // hides. `actorFace: false` is how the sheets ask for the honest answer.
  const face = row.character_image_path
    ? coverImgURL(row.character_image_path)
    : row.character_record_image
      ? coverImgURL(row.character_record_image)
      : actorFace && actor?.image_path
        ? personImgURL(actor.image_path)
        : ''
  // WHICH RUNG ANSWERED, because a screen that shows the identity's picture where
  // the work has none has to be able to SAY so. store.CastOf's own comment is
  // emphatic about it — it refuses to substitute the fallback server-side for
  // exactly this reason, "a value already substituted here cannot be told apart
  // from one the work actually holds" — and then the one screen that draws a big
  // portrait went and substituted it silently anyway. A caller that does not care
  // ignores this; a caller drawing a portrait block prints it.
  const from = row.character_image_path
    ? 'work'
    : row.character_record_image
      ? 'identity'
      : actorFace && actor?.image_path ? 'actor' : 'none'
  const picker = usePicturePicker({
    face,
    faceName: row.character || '',
    label: t('cast.picture.aria', { name: row.character || '' }),
    urlLabel: t('cast.picture.url.aria', { name: row.character || '' }),
    busy,
    onPicked: onImage,
    fallbackQuery: [row.character, workTitle].filter(Boolean).join(' '),
    search: () => ({
      kind: 'character',
      name: row.character || '',
      actor: row.actor || actor?.name || '',
      title: workTitle || '',
      media_type: mediaType || '',
      cast_id: row.id || 0,
    }),
    named,
    onUpload,
    // Only this work's own picture can be re-saved through this slot's upload; the
    // record's and the performer's are somebody else's to frame.
    reframeable: from === 'work',
  })
  return { ...picker, face, from }
}

// A row's provenance, from `work_cast.origin` and `work_cast.source`.
//
// `origin` is NOT NULL DEFAULT 'provider', so there is always an answer. A row
// carrying no `source` is one whose supplier slug was never stored, and what to do
// about that depends on which origin it is:
//
//   provider   draw nothing. Naming a supplier that was never recorded is worse
//              than silence — the reader would go looking for it.
//   corrected  draw it as YOURS. The row was seeded by somebody and then edited by
//              you, and with no slug to show, "you edited this" is the only true
//              half left. Silence would drop it, and the correction is the half
//              that matters: it is what a refetch is forbidden to overwrite.
const rowSource = (row) => (
  row.origin === 'reader' ? 'manual'
    : row.source ? row.source
      : row.origin === 'corrected' ? 'manual'
        : ''
)
const rowNote = (row) => (row.origin === 'corrected' ? t('cast.source.corrected.note') : '')

// CastRow — one credit. Resting it is two names and a face; editing it is two
// boxes; and the picture controls are always the row's own, never the panel's.

function CastRow({ row, role, busy, actor, workTitle, mediaType, onSave, onRemove, onImage, onUpload, onOpenPerson, onOpenCharacter }) {
  // A CHARACTER NAME IS NEVER CUT. It used to end in an ellipsis, which is the one
  // failure a reader cannot see: a shortened name and a short name look identical,
  // so the row destroyed the only thing it was there to show. Now the name scrolls
  // under a fade — and press-and-drag means a mouse can reach the end of it, which
  // `overflow` alone would not have given.
  const characterRef = useRef(null)
  useEdgeScroll(characterRef, { axis: 'x' })

  const [editing, setEditing] = useState(false)
  const [character, setCharacter] = useState(row.character || '')
  const [who, setWho] = useState(row.actor || '')
  const [confirming, setConfirming] = useState(false)
  // THE PICTURE EDITOR IS A HOOK, because two screens need exactly this control
  // and neither can host the other's DOM. See useCharacterPicture.
  const { faceButton, pictureEditor, frameDialog, open: urlOpen, setOpen: setUrlOpen } = useCharacterPicture({
    row, actor, workTitle, mediaType, busy, onImage, onUpload,
  })

  // REPORTS WHETHER IT LANDED, because the panel's ✓ awaits it before closing and
  // a refused write must stop the close — the same contract a field row keeps.
  const commit = async () => {
    if (!character.trim()) return false
    const body = { character: character.trim() }
    if (role !== 'none') body.actor = who.trim()
    if (!(await onSave(body))) return false
    setEditing(false)
    return true
  }
  const onRowKey = (e) => {
    if (e.key !== 'Enter' || busy) return
    e.preventDefault()
    commit()
  }

  // THE PANEL'S ✓ SAVES THIS ROW TOO. It commits every open field row and closes,
  // and a row typed into here is open work by any reading of that — but a cast row
  // writes through its own endpoint and has no place in the merged patch, so it
  // registers a `save` instead of a field. The registry skips an entry whose key
  // matches no spec, so this contributes nothing to the patch and everything to
  // the promise.
  const host = useContext(UnsavedFieldsContext)
  const dirty = editing && (character !== (row.character || '') || who !== (row.actor || ''))
  const commitRef = useRef(commit)
  commitRef.current = commit
  useEffect(() => {
    if (!host?.register || !dirty) return
    const id = `cast-${row.id}`
    host.register(id, { save: () => commitRef.current(), close: () => setEditing(false) })
    return () => host.register(id, null)
  }, [host, dirty, row.id])


  if (editing) {
    return (
      <li className="cast-row is-editing">
        {/* The row keeps its face while it is being edited — see faceButton. */}
        {faceButton}
        <div className="cast-row-fields">
          {/* ENTER SAVES THE ROW. It is the obvious keystroke after typing a name,
              and the panel sits inside the Details form — so without a handler here
              Enter reaches the form and closes the whole panel (see the guard in
              WorkDetails.jsx). Local behaviour beats a swallowed key. */}
          <Field
            label={t('common.field.character.label')}
            nameCase
            value={character}
            autoFocus
            onChange={(e) => setCharacter(e.target.value)}
            onKeyDown={onRowKey}
          />
          {/* A BOOK IS REFUSED AN ACTOR rather than quietly cleared (0047's line,
              which the API follows), so the box is absent for one — not disabled. */}
          {role !== 'none' && (
            <Field label={roleLabel(role)} nameCase value={who} onChange={(e) => setWho(e.target.value)} onKeyDown={onRowKey} />
          )}
        </div>
        <div className="cast-row-acts">
          {/* NAMED FOR THE ROW. There is a Save in the dialog's header as well, and
              two controls called "Save" on one screen is ambiguous to a screen
              reader before it is ambiguous to a test. */}
          <FieldIconButton
            icon={<IconCheck />}
            ariaLabel={t('common.action.save.field.aria', { field: row.character || '' })}
            disabled={busy || !character.trim()}
            ok
            onClick={commit}
          />
          <FieldIconButton
            icon={<IconClose />}
            ariaLabel={t('common.action.cancel.label')}
            disabled={busy}
            onClick={() => {
              setCharacter(row.character || '')
              setWho(row.actor || '')
              setEditing(false)
            }}
          />
        </div>
        {pictureEditor}
        {frameDialog}
      </li>
    )
  }

  return (
    <li className="cast-row">
      {/* THE PICTURE IS THE BUTTON. See index.css for the report this answers.
          `aria-expanded` because what it opens is the row's own picture editor,
          which renders below the names rather than in a popup. */}
      {faceButton}
      <span className="cast-names">
        {/* THE TWO NAMES LEAD TO THE TWO RECORDS, each the one its noun implies.

            Hugo Weaving is a person and V is a part he played, and the app has
            stored those as two records since 0056 — `people` is his and
            `characters` is V's. The actor name has always opened the person. The
            character name opened this row's PICTURE EDITOR, which was the right
            answer while a character was flat text with a still attached and is
            the wrong one now that it is a record with a page: the reader who
            presses a character's name is asking who the character is, and got a
            box for pasting an image address.

            So it opens the character, scoped to this work — see characterPanel's
            `work`, which lifts this appearance to the top of that page so the
            reader lands on the row they pressed rather than on one of eight.

            THE PICTURE EDITOR HAS NOT MOVED. It is what the face to the left
            opens, which is where it always was and the more obvious of the two
            doors anyway. On a row with no character record — nothing has linked
            it yet — the name keeps opening the editor, because a link to a page
            that does not exist is worse than the affordance it replaces. */}
        <span className="cast-character" ref={characterRef}>
          <button
            type="button"
            className="tp-link"
            aria-expanded={onOpenCharacter ? undefined : urlOpen}
            disabled={busy}
            onClick={onOpenCharacter || (() => setUrlOpen((v) => !v))}
          >
            {row.character || t('cast.unnamed.label')}
          </button>
        </span>
        {row.actor && (
          <span className="cast-actor">
            {onOpenPerson ? (
              <button type="button" className="tp-link" onClick={onOpenPerson}>{row.actor}</button>
            ) : (
              row.actor
            )}
          </span>
        )}
      </span>
      <span className="cast-row-acts">
        {/* WHERE THIS ROW CAME FROM, on the row itself.
            The credit fields above this list have worn their supplier since 0054
            — author from Google Books, director from TMDB, the ones you typed in
            the accent — and the cast list underneath them wore nothing, while
            `work_cast.origin` has kept the answer in four states since 0048 and no
            screen had ever read it. So the panel said "line by line" for eleven
            fields and then showed twenty lines with no line.

            THE FOUR STATES ARE NOT THREE. `provider` is the supplier's, untouched.
            `corrected` is the supplier's, edited by the reader — the mark stays the
            supplier's, because that is where the row came from, and the note says
            what happened since. `reader` is yours, drawn in the accent like a
            field you typed. `removed` is a tombstone and is never in this list. */}
        <FieldSourceTag source={rowSource(row)} note={rowNote(row)} />
        {/* The character's picture is reached by pressing the picture — see the
            face button above. What is left here is the row's text and its life. */}
        <FieldIconButton
          icon={<IconEdit />}
          ariaLabel={t('common.action.edit.field.aria', { field: row.character || '' })}
          disabled={busy}
          onClick={() => setEditing(true)}
        />
        <FieldIconButton
          icon={<IconDelete />}
          ariaLabel={t('cast.remove.aria', { name: row.character || '' })}
          disabled={busy}
          danger
          onClick={() => setConfirming(true)}
        />
      </span>
      {confirming && (
        // AN INLINE CONFIRM, and not a dialog. A deleted provider row leaves a
        // tombstone so a later refetch declines to bring it back — that is the
        // point of the table — which makes this less recoverable than it looks and
        // worth one press to confirm. A modal for one row of twenty would be worse.
        <span className="cast-row-confirm">
          <span className="microcopy">{t('cast.remove.confirm.prose', { name: row.character || '' })}</span>
          <GhostButton type="button" disabled={busy} onClick={onRemove}>{t('common.action.remove.label')}</GhostButton>
          <GhostButton type="button" onClick={() => setConfirming(false)}>{t('common.action.cancel.label')}</GhostButton>
        </span>
      )}
      {pictureEditor}
      {frameDialog}
    </li>
  )
}

// CastAdd — a character the provider never listed, or never could. This is the
// endpoint 0048 was built for: every game whose Wikidata lookup came back empty
// had no way to name a voice actor at all.
function CastAdd({ role, busy, onAdd, onCancel }) {
  const [character, setCharacter] = useState('')
  const [who, setWho] = useState('')
  const add = () => {
    if (!character.trim()) return
    const body = { character: character.trim() }
    if (role !== 'none') body.actor = who.trim()
    onAdd(body)
  }
  const onAddKey = (e) => {
    if (e.key !== 'Enter' || busy) return
    e.preventDefault()
    add()
  }
  return (
    <div className="cast-add">
      <div className="cast-row-fields">
        {/* Enter adds, for the reason the edit row's Enter saves. */}
        <Field
          label={t('common.field.character.label')}
          nameCase
          value={character}
          autoFocus
          onChange={(e) => setCharacter(e.target.value)}
          onKeyDown={onAddKey}
        />
        {role !== 'none' && (
          <Field label={roleLabel(role)} nameCase value={who} onChange={(e) => setWho(e.target.value)} onKeyDown={onAddKey} />
        )}
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <GhostButton type="button" disabled={busy || !character.trim()} onClick={add}>
          {t('common.action.add.label')}
        </GhostButton>
        <GhostButton type="button" onClick={onCancel}>{t('common.action.cancel.label')}</GhostButton>
      </div>
    </div>
  )
}

// CastFills — the two on-demand cast sources, in one row.
//
// THEY LIVE ON THE FETCH SCREEN NOW, not in the People panel, and that is the
// owner's own placement: "there are two cast entries from IMDB and TVDB, which
// could probably be fit into the fetch / refetch metadata screens." It is the
// right one. Both of these ARE metadata fetches — one asks TheTVDB for this
// title's cast, the other asks IMDb — and the screen next to them already holds
// "look this title up" and "re-pull everything". Three buttons that all mean
// "go and ask a provider" belong on one screen; two of them hiding inside an
// editor for the rows they overwrite is where a reader looks last.
//
// What stayed behind is editing: naming a character, correcting a spelling,
// attaching a picture. That is the panel's job and none of it is a fetch.
//
// TheTVDB takes no input: the id is on the record, and a search here is where the
// wrong cast gets attached to the right work. IMDb takes the page you are looking
// at, for the same reason from the other end — it has no id on the record to use.
//
// `onFilled` is handed THE CAST THAT CAME BACK, because the caller is now a screen
// away from the panel that would otherwise reload it. Both endpoints already reply
// with the merged list, so this costs nothing and saves the caller a round trip.
export function CastFills({ item, onFilled }) {
  const [busy, setBusy] = useState('')
  const [said, setSaid] = useState('')
  const [err, setErr] = useState('')
  const [link, setLink] = useState('')
  const [imdb, setImdb] = useState(false)
  const [matches, setMatches] = useState(null) // null = not asked; [] = asked, nothing found

  // A TITLE WITH NO TheTVDB ID IS THE COMMON CASE, NOT THE EDGE ONE. TheTVDB is
  // the only supplier that carries a picture per role, and every library matched
  // on TMDB — which is every library upgraded from before 2.2.0 — has no id here
  // at all. The button's answer to that was a sentence telling the reader to go
  // and use Look up, where they would have to notice that a second supplier is
  // offered, pick the same title again, and take one row out of a merge. Three
  // screens to reach the art, and the report was that the art does not exist.
  //
  // So the refusal now comes with the search it was telling you to go and run.
  // The handler still will not choose — a cast attached to the wrong work reads
  // as a correct one, and the capture form autofills "played by" out of it — but
  // the READER choosing is the same act as typing the id into Details, and this
  // is the shorter road to it.
  async function fromTVDB(tvdbID) {
    setBusy('tvdb'); setErr(''); setSaid('')
    const r = await json('POST', `/movies/${item.id}/cast/tvdb`, tvdbID ? { tvdb_id: tvdbID } : undefined)
    if (!r.ok) {
      // 409 is "the row is not ready", and it is the one refusal with something
      // to offer. Any other failure is reported as it always was.
      if (r.status === 409 && !tvdbID) {
        const l = await json('POST', '/movies/lookup', {
          title: item.title || '',
          year: item.release_year || 0,
          media_type: item.media_type || 'movie',
        })
        setBusy('')
        // Only TheTVDB's hits are kept below, so a lookup TheTVDB was no part of has to be said, or it reads as no
        // match. A refused key is the lookup's one warning (W-329), or its error when TMDB found nothing either; any
        // other silence from TheTVDB comes as tvdb_failed, with the reason (W-330).
        const down = l.data?.tvdb_failed
        if (!l.ok || l.data?.warning || down != null) {
          setMatches(null)
          if (down != null) return setErr(sourceFailText(down, sourceName('tvdb')))
          return setErr(l.ok ? t('error.lookup.tvdb-rejected.stop') : errText(l, t('error.load.tvdb-cast')))
        }
        setMatches((l.data?.candidates || []).filter((c) => c.source === 'tvdb'))
        return
      }
      setBusy('')
      return setErr(errText(r, t('error.load.tvdb-cast')))
    }
    setBusy('')
    setMatches(null)
    const n = (r.data?.cast || []).length
    setSaid(t('cast.fill.done.prose', { title: r.data?.title || '', n }))
    onFilled?.(r.data?.cast || [])
  }

  async function fromIMDb() {
    setBusy('imdb'); setErr(''); setSaid('')
    const r = await json('POST', `/movies/${item.id}/cast/imdb`, { imdb: link.trim() })
    setBusy('')
    if (!r.ok) return setErr(errText(r, t('error.load.imdb-cast')))
    const n = (r.data?.cast || []).length
    setSaid(t('film.imdb.done.prose', { title: r.data?.title?.title || link.trim(), n }))
    setLink('')
    setImdb(false)
    onFilled?.(r.data?.cast || [])
  }

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        {/* Games have no TheTVDB record at all, so the control that cannot work for
            them is absent rather than shown and refused. */}
        {item.media_type !== 'game' && (
          <GhostButton type="button" onClick={() => fromTVDB()} disabled={!!busy}>
            <IconUsers />
            <span>{busy === 'tvdb' ? t('film.imdb.busy.label') : t('cast.fill.tvdb.label')}</span>
          </GhostButton>
        )}
        <GhostButton type="button" onClick={() => setImdb((v) => !v)} disabled={!!busy}>
          <IconUsers />
          <span>{t('film.imdb.open.label')}</span>
        </GhostButton>
        <InfoDot title={t('cast.fill.info.title')} text={t('cast.fill.info.body')} />
      </div>
      {imdb && (
        <div className="space-y-2">
          {/* THE HANDLER THIS CONTROL USED TO HAVE. It had an explicit Enter-to-fetch
              in WorkDetails.jsx and lost it on the way into this file; without one,
              Enter here reaches the Details form and closes the panel. */}
          <Field
            label={t('film.imdb.link.label')}
            placeholder={t('film.imdb.link.placeholder')}
            value={link}
            autoFocus
            onChange={(e) => setLink(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== 'Enter' || busy || !link.trim()) return
              e.preventDefault()
              fromIMDb()
            }}
          />
          <GhostButton type="button" onClick={fromIMDb} disabled={!!busy || !link.trim()}>
            {busy === 'imdb' ? t('film.imdb.busy.label') : t('film.imdb.go.label')}
          </GhostButton>
        </div>
      )}
      {matches && (
        <div className="space-y-2">
          <p className="microcopy">
            {matches.length ? t('cast.fill.match.prose') : t('cast.fill.match.none')}
          </p>
          {matches.map((c) => (
            <GhostButton
              key={c.source_id}
              type="button"
              disabled={!!busy}
              onClick={() => fromTVDB(Number(c.source_id))}
            >
              {[c.title, c.release_year || ''].filter(Boolean).join(' · ')}
            </GhostButton>
          ))}
        </div>
      )}
      <ErrorText>{err}</ErrorText>
      {said && <p className="microcopy">{said}</p>}
    </div>
  )
}
