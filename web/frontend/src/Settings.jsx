import { ScanShortcuts } from './SourceFilesConsole.jsx'
import { useEffect, useState, useSyncExternalStore } from 'react'
import { json, copyText } from './api.js'
import { ACCENTS, GROUND_DEFAULT, GROUNDS, paletteFor, applyTheme, getResolvedTheme, MAT_SET_LABELS, MAT_SETS } from './theme.js'
import PREF_DEFAULTS from './prefDefaults.json'
import { PrefGroup, PrefRow } from './prefRow.jsx'
import { SECTIONS, sectionOrder } from './routes.js'
import { RESTART_FAILED, RESTART_NEW, RESTART_SAME, waitForRestart } from './update.js'
import { LanguagePicker } from './locale.jsx'
import { createPortal } from 'react-dom'
import { DEFAULT_LOCALE, t, tNodes } from './i18n.js'
import { Concerns, LinkRow, SearchResults, useFound, useSettingsSearch } from './settingsFind.jsx'
import { MetadataSources } from './MetadataSources.jsx'
import { Profile, SearchIndexCard } from './Account.jsx'
import { ariaLabelText, backdropClose, Card, CloseButton, formatPartialDate, FormModal, ConfirmDialog, GhostButton, IconChevron, IconOpen, IconBooks, IconChecks, IconLink, IconMerge, IconPalette, IconPerson, IconReading, IconSearchGlobe, IconSourceFile, IconUpdate, IconUsers, IconReset, IconServer, isPartialDate, MobileSheet, MonoLabel, SCRIM_CENTERED, SectionTitle, Select, StickerButton, toast, Toggle, Tooltip, useBackToClose, useIsMobileScreen, useScreenBar, useScreenSearch, usePersistedState, Field, SearchField, ErrorText } from './ui.jsx'
import { SectionRail } from './sectionRail.jsx'
import { SystemLogsCard } from './jobsSection.jsx'
import { AudiobookshelfCard } from './absCard.jsx'
import { GrimmoryCard } from './grimmoryCard.jsx'
import { KOReaderCard } from './koreaderCard.jsx'
import { SpeechModelsCard } from './speechModelsCard.jsx'
import { FontsCard } from './fontsCard.jsx'
import { SavedWordsCard } from './savedWordsCard.jsx'

// Settings: the library's tools, reading, look and language, connections, the
// account, and for an admin updates and the server. Appearance applies instantly
// via applyTheme and persists via PUT /auth/me/preferences.
// Where the roadmap lives. It is a self-contained static page under docs/ and is
// NOT embedded in the binary, so a self-hosted instance cannot serve it from its
// own origin — it links out to the published copy. The demo uses a relative path
// so it works whatever the Pages subpath is, and that path climbs one level:
// the demo is published at /demo/ and the docs sit at the site root beside the
// landing page.
const WIKI_BASE = 'https://github.com/aaronified/tippani/wiki/'

// SETTINGS_CARDS — every card, in the order the sections below draw them. A card
// the reader has no business with (Updates, the logs, the server's own for an
// admin) is registered here and simply not built for them.
export const SETTINGS_CARDS = ['fix', 'organise', 'savedwords', 'language', 'appearance', 'fonts', 'abs', 'grimmory', 'koreader', 'lookups', 'profile', 'updates', 'logs', 'speech', 'search']

// ---- THE SECTIONS -------------------------------------------------------
//
// NAMED FOR WHAT A READER COMES ABOUT, AND THE MOST USED FIRST: mending and
// sorting the library, then the words kept while reading, then how the app looks
// and what it talks to, and last what is set up once. The first screen of a
// desk is the first of these.
//
// THE RAIL IS `sectionRail.jsx`, WHICH METADATA ALSO DRAWS. One control, one
// behaviour, per the repo's directive — tabs across a desk, an index on a phone.
//
// `id` is a route-stable key: it is in the URL and in a bookmark, so renaming one
// breaks somebody's link (routes.js carries the old ones over). The LABEL is a
// locale key and may be renamed freely.
export const SETTINGS_SECTIONS = [
  ['library', 'settings.section.library.label', 'books'],
  ['reading', 'settings.section.reading.label', 'reading'],
  ['look', 'settings.section.look.label', 'palette'],
  ['connections', 'settings.section.connections.label', 'link'],
  ['account', 'settings.section.account.label', 'person'],
  ['updates', 'settings.section.updates.label', 'update'],
  ['admin', 'settings.section.admin.label', 'server'],
]

// An address that opens a row inside a section rather than a section of its own:
// where the lookups used to be a screen (`/metadata/sources`), their address
// still lands on them.
export const SECTION_ROWS = { lookups: 'connections' }

// What each section's info dot says. Derived from the id rather than kept as a
// sixth column, because a column that is `'settings.section.' + id + '.info.body'`
// for every row is a rule, not data — and a rule typed five times is five chances
// to typo one of them into a key that resolves to nothing.
export const sectionInfoKey = (id) => `settings.section.${id}.info.body`

// The rail's glyphs, resolved here rather than held as JSX in SETTINGS_SECTIONS:
// that table is a plain data table a test can read, and an element in it would
// make it a render.
export const SECTION_GLYPH = {
  books: <IconBooks />,
  reading: <IconReading />,
  palette: <IconPalette />,
  link: <IconLink />,
  person: <IconPerson />,
  update: <IconUpdate />,
  server: <IconServer />,
}

// Which cards each section draws, in order. A card named here that the screen has
// not built for this reader simply does not appear, and a section left with none
// is not offered.
export const SECTION_CARDS = {
  library: ['fix', 'organise'],
  reading: ['savedwords'],
  look: ['language', 'appearance', 'fonts'],
  connections: ['abs', 'grimmory', 'koreader', 'lookups'],
  account: ['profile'],
  updates: ['updates', 'logs'],
  admin: ['speech', 'search'],
}

// ── WHICH PREFERENCES EACH SECTION OWNS, and why this table exists at all.
//
// THE PACK PUTS A NUMBER ON EVERY TAB — "3 changed" — and a tab you are not
// standing on draws no rows, so the count cannot be collected from what rendered.
// It has to be computable from the stored preferences alone, which means knowing
// which keys belong to which section.
//
// CHANGED MEANS DIFFERENT FROM WHAT A NEW ACCOUNT WEARS, and `isChanged` below
// is the one answer to it.
//
// EVERY SERVER-STORED KEY IS NAMED HERE OR EXCLUDED BY NAME. `settings-prefs.test.js`
// reads the Go struct and fails when a key is in neither list, so a preference
// added later cannot quietly stop being counted.
// ALL_SECTIONS — the `resetting` state's value for "every section", and a name
// rather than a bare '*' because it travels through three places: the menu row
// that sets it, the confirm that words itself from it, and the reset that reads
// which keys it means. A section id it could collide with would be a section
// called '*'.
export const ALL_SECTIONS = '*'

export const SECTION_PREFS = {
  library: [],
  reading: [],
  look: [
    'theme', 'accent', 'contrast', 'materialSet',
    'groundLight', 'groundDark', 'texTweak', 'trueGlass', 'savedThemes',
    'tileGround', 'tileShell', 'tileCard', 'tileCover',
    'locale', 'localeFallback',
  ],
  connections: [],
  account: [],
  // UPDATES AND ADMIN OWN NONE. What they hold are ACTS (check, install, fetch,
  // rebuild) and one setting the server keeps itself (the release channel, via
  // /admin/update/channel) — none of them a user preference this table is for.
  updates: [],
  admin: [],
}

// NOT A SETTING A READER CHOSE, so not counted anywhere. Each of these is stored
// on the same object and belongs to something other than a settings row:
//
// - `tour`/`tourStep` are where a reader got to in a tour, which is progress.
// - `defaultBoardId` is chosen on the board, not here.
// - `creditSeparators` is how a lookup's credits are read, drawn with the lookups
//   with no dot of its own, so it is not counted and no reset here names it.
// - the `cat*` triples are the colour categories. Their card was cut from the web
//   app (ADR-0945); the server still stores them, and counting them under Theme
//   would put a number on a tab that has nothing to do with the screen.
export const UNCOUNTED_PREFS = [
  // THE LANGUAGE FACES, TYPE SIZES, VOICES, MARKS AND READING FIELDS ARE STORED BUT NOT DRAWN. The web app is
  // cut to the iPhone's jobs (ADR-0945), so no Settings section sets these any more. The server keeps them and
  // the app still applies what is stored; they are excused here rather than counted on a tab that cannot show them.
  'textOrder', 'readLanguages', 'languageMarks', 'fontsByLanguage', 'fontsByLocale', 'voicesByLanguage',
  'fontDisplay', 'fontUi', 'fontMono', 'fontHand', 'fontBengali', 'fontDevanagari',
  'fontDisplayStyle', 'fontUiStyle', 'fontMonoStyle', 'fontHandStyle', 'fontBengaliStyle', 'fontDevanagariStyle',
  'sizeDisplay', 'sizeUi', 'sizeMono', 'sizeHand', 'quoteLeading', 'quoteMeasure',
  // THE REVIEW AND SECTION PREFERENCES are stored by the API, which is not cut, and no Settings section draws them.
  'srDaily', 'srReviewScope', 'srQuestions', 'srTuning', 'srSeen', 'srPracticeCounts', 'srLadder', 'srTier', 'srStart', 'srSubmit',
  'hideLibrary', 'hideCatalogue', 'hideQuotes', 'showAnthologies', 'sectionOrder',
  // `trashDays` IS SET ON THE BIN, NOT IN SETTINGS. It was listed under the Server
  // section, which owns no screen it appears on: the reader changes how long the
  // bin keeps things from the Bin itself. Counting it there put a "1 changed" on a
  // tab for something not on it, and Reset section would have reached across and
  // silently reset the Bin's retention. It is excused here rather than moved,
  // because there is no Settings section it belongs to — the screen that owns it
  // is not one of these five.
  'trashDays',
  'tour', 'tourStep', 'defaultBoardId', 'creditSeparators',
  ...[1, 2, 3, 4, 5, 6].flatMap((n) => [`catName${n}`, `catColor${n}`, `catHidden${n}`]),
]

// STORED, RESET WITH ITS SECTION, AND DRAWN BY NO ROW. The web app is cut to the
// iPhone's jobs (ADR-0945), so these have no control here any more. A count over
// them said "3 changed" over one dot, so they are not counted; Reset section still
// clears them, because it is the only way left to clear one from a browser.
export const UNDRAWN_PREFS = [
  'contrast', 'texTweak', 'trueGlass', 'savedThemes',
  'tileGround', 'tileShell', 'tileCard', 'tileCover', 'localeFallback',
]

// DEFAULTS THE CLIENT APPLIES, where the server leaves the key empty and so has no
// row in prefDefaults.json. Picking any one colour saves all of them, so without
// these an untouched ground read "cream" and counted as changed.
const CLIENT_DEFAULTS = { groundLight: GROUND_DEFAULT.light, groundDark: GROUND_DEFAULT.dark, locale: DEFAULT_LOCALE }

// isChanged — does this preference differ from what a new account wears? The one
// answer behind both the dot on a setting and the count on its section, so the
// number and the marks cannot disagree.
export function isChanged(prefs, k) {
  const v = (prefs || {})[k]
  // A PREFERENCE HAS A DEFAULT WHERE THE SERVER GIVES IT ONE, and for the rest
  // the default is the zero value it marshals.
  //
  // THIS WAS WRONG TWICE AND EACH VERSION LOOKED RIGHT. The first counted any
  // value present; only two of the Go struct's seventy-four fields carry
  // `omitempty`, so every untouched preference arrives as `""`, `0` or `false`
  // and a fresh account read "7 changed". The second stopped counting those, and
  // a fresh account still read "4 changed" per section — because `loadPrefs`
  // FILLS DEFAULTS IN ON READ, so what reaches the browser for a reader who has
  // never opened Settings is `theme: "system"`, `accent: "terracotta"`,
  // `srDaily: 8`. The fact "they never set this" is destroyed on the server, on
  // purpose, because every other consumer wants the effective value.
  //
  // SO THE DEFAULTS COME BACK AS DATA. `prefDefaults.json` holds the ones
  // loadPrefs applies, and `pref_defaults_test.go` in the Go package reads that
  // same file and fails the moment the two disagree — in either direction,
  // including a field that starts being defaulted and has no entry here. Two
  // copies of one fact that cannot be collapsed (Go cannot import a React module
  // and a browser cannot call loadPrefs), so the next best thing is a test that
  // will not let them drift.
  //
  // NEITHER SCREEN NOR SUITE CAUGHT EITHER VERSION. A capture did, both times.
  if (k in PREF_DEFAULTS) return v !== undefined && v !== null && v !== PREF_DEFAULTS[k]
  if (CLIENT_DEFAULTS[k]) return !!v && v !== CLIENT_DEFAULTS[k]
  return !(v === undefined || v === null || v === '' || v === '{}' || v === '[]' || v === false || v === 0)
}

// changedIn — how many of a section's drawn settings differ, which is how many
// dots its rows carry. Pure, so it is checkable without mounting a screen.
export function changedIn(prefs, section) {
  return (SECTION_PREFS[section] || []).filter((k) => !UNDRAWN_PREFS.includes(k) && isChanged(prefs, k)).length
}

// setIn — how many keys a reset of the section would change, drawn or not.
export function setIn(prefs, section) {
  return (SECTION_PREFS[section] || []).filter((k) => isChanged(prefs, k)).length
}

// changedEverywhere — what a whole-screen reset is offering to undo: every key it
// would change, the undrawn ones included, because the confirm says how much the
// press does.
//
// OVER SECTION_PREFS AND NOT OVER `prefs`. A reset can only clear keys some
// section claims, so counting anything else would arm the row for a preference
// the press cannot touch. Sections are disjoint by construction — a key in two of
// them would be counted twice here and cleared twice by the reset, which is the
// same no-op — so this is a sum rather than a union.
export function changedEverywhere(prefs) {
  return Object.keys(SECTION_PREFS).reduce((a, id) => a + setIn(prefs, id), 0)
}

// resetKeysEverywhere — every key a whole-screen reset clears. Deduplicated,
// because the route deletes by name and sending one twice is a longer body saying
// the same thing.
export function resetKeysEverywhere() {
  return [...new Set(Object.values(SECTION_PREFS).flat())]
}

// sectionPill — the number as the reader reads it, AND NOTHING WHERE THERE IS NO
// NUMBER. It used to answer "all default" for a section with nothing set, on the
// reasoning that a zero invites you to look for the nine things that are not zero.
// The owner, looking at it on a screen: *"The difference count 'all default' can be
// absent (it says nothing of worth)."* They are right, and the reasoning was half a
// thought: a pill that reads "all default" on four sections out of five is a pill a
// reader stops reading, which costs the fifth one its meaning. The count is worth a
// place only when there is something to undo.
export function sectionPill(n) {
  return n > 0 ? t('settings.changed.count', { n }) : null
}

// Which section a card lives in, derived rather than kept beside SECTION_CARDS:
// two lists that have to agree is the shape this repo keeps having to pull apart.
export function sectionOfCard(cardKey) {
  for (const [sec, keys] of Object.entries(SECTION_CARDS)) {
    if (keys.includes(cardKey)) return sec
  }
  return null
}

export default function Settings({ user, onPreferences, update, onUpdateInfo, section: routed = null, onSection = null, onGo = null, onUser, logout, signOn = null }) {
  const mobile = useIsMobileScreen()
  // THE SECTION IS THE ADDRESS, AND THE LAST ONE IS REMEMBERED. The route
  // (`/settings/<section>`) is what Back walks out of and what a link names; the
  // remembered one is what a bare address resolves to, so a reader comes back to
  // what they were last looking at.
  const [remembered, remember] = usePersistedState('tippani:settings:section', 'library')
  const known = (id) => SETTINGS_SECTIONS.some(([k]) => k === id)
  const asked = SECTION_ROWS[routed] || routed
  const section = known(asked) ? asked : known(remembered) ? remembered : 'library'
  const setSection = (id) => { remember(id); if (onSection) onSection(id) }
  const [updateNow, setUpdateNow] = useState(false)
  // THE PHONE'S SEAT, the one verb on this screen: install the release now. The
  // key opens the card that does it, because the card is what asks for the word
  // UPDATE; what the key skips is the finding, never the confirmation.
  const askUpdate = () => {
    setSection('updates')
    setUpdateNow(true)
  }

  // ── SEARCHING SETTINGS ─────────────────────────────────────────────────────
  // The shell's field on a desk and this screen's own box on a phone, both over
  // one word, answered by the server. `asks` moves the shell's context key when a
  // result is pressed, which is what empties the field that no longer describes
  // the screen.
  const [q, setQ] = useState('')
  const [asks, setAsks] = useState(0)
  const [boxFocused, setBoxFocused] = useState(false)
  useScreenSearch({ key: `settings-${asks}`, label: t('shell.search.where.settings'), onQuery: setQ })
  const search = useSettingsSearch(q)
  const searching = !!q.trim()
  const markFound = useFound()
  const openFound = (entry) => {
    setQ('')
    setAsks((n) => n + 1)
    setBoxFocused(false)
    markFound(entry.card ? entry.key : null)
    setSection(entry.section)
  }
  // An address that names a row (`/settings/lookups`) scrolls to it.
  useEffect(() => {
    if (SECTION_ROWS[routed]) markFound(routed)
  }, [routed]) // eslint-disable-line react-hooks/exhaustive-deps
  // What the word over the box was searching is not the section's: typing and then
  // going elsewhere through the rail leaves nothing narrowed behind.
  const chooseSection = (id) => {
    if (q) {
      setQ('')
      setAsks((n) => n + 1)
    }
    setSection(id)
  }

  const [logsQ, setLogsQ] = useState('')
  useScreenBar({
    // WHO YOU ARE, UNDER THE WORD "SETTINGS", on the bar that already names the screen.
    sub: mobile ? (user.is_admin ? t('account.users.admin.chip') : user.username) : null,
    keys: mobile && user.is_admin ? [
      { id: 'update', label: t('settings.updates.now.label'), icon: <IconUpdate />, onClick: askUpdate },
    ] : null,
    // RESET EVERY SECTION — the one verb this screen has that no card can carry.
    // ⋯ RATHER THAN A BUTTON ON THE SCREEN: a reader resets everything once, if
    // ever. ABSENT, NOT DISABLED, WHEN NOTHING IS SET — the menu still has Help, so
    // it is never the empty card the shell's note warns about.
    actions: () => {
      const n = changedEverywhere(user.preferences || {})
      return n > 0
        ? [{
            id: 'reset-all',
            icon: <IconReset size={24} />,
            label: t('settings.reset.all.label'),
            danger: true,
            onClick: () => setResetting(ALL_SECTIONS),
          }]
        : []
    },
  })

  // ── THE LIBRARY'S TOOLS ─────────────────────────────────────────────────────
  // Rows that go to where the work is done. Drawn on the section and on a
  // phone's index by one function, so the two cannot offer different doors.
  const go = (tab, id = null) => onGo?.(tab, id)
  const fixRows = () => (
    <>
      <LinkRow name="missing" icon={<IconSearchGlobe />} label={t('settings.row.missing.label')} sub={t('settings.row.missing.sub')} onOpen={() => go('metadata', 'works')} />
      <LinkRow name="duplicates" icon={<IconMerge />} label={t('settings.row.duplicates.label')} sub={t('settings.row.duplicates.sub')} onOpen={() => go('metadata', 'works')} />
      <LinkRow name="checks" icon={<IconChecks />} label={t('checks.title')} sub={t('settings.row.checks.sub')} onOpen={() => go('checks')} />
    </>
  )
  const organiseRows = () => (
    <>
      <LinkRow name="people" icon={<IconUsers />} label={t('settings.row.people.label')} onOpen={() => go('metadata', 'people')} />
      <LinkRow name="files" icon={<IconSourceFile />} label={t('metadata.section.files.label')} sub={t('settings.row.files.sub')} onOpen={() => go('metadata', 'files')} />
      {/* Scan the library folders, and the findings waiting on Checks. */}
      {user.is_admin && <ScanShortcuts />}
    </>
  )

  const cards = {
    fix: <PrefGroup title={t('settings.group.fix.title')}>{fixRows()}</PrefGroup>,
    organise: <PrefGroup title={t('settings.group.organise.title')}>{organiseRows()}</PrefGroup>,
    savedwords: <SavedWordsCard />,
    language: (
      <PrefGroup title={t('settings.group.language.title')}>
        <Appearance prefs={user.preferences} onPreferences={onPreferences} part="lang" />
      </PrefGroup>
    ),
    appearance: (
      <PrefGroup title={t('settings.group.colours.title')}>
        <Appearance prefs={user.preferences} onPreferences={onPreferences} part="theme" />
      </PrefGroup>
    ),
    fonts: <FontsCard />,
    // EVERY READER'S OWN CONNECTIONS (ADR-0937, ADR-0959, ADR-0953).
    abs: <AudiobookshelfCard />,
    grimmory: <GrimmoryCard />,
    koreader: <KOReaderCard />,
    // WHO IS ASKED FOR BOOK AND FILM DETAILS, under its own heading: the cards are
    // the ones Metadata drew as Sources.
    lookups: (
      <div className="settings-lookups">
        <h2 className="settings-group-head" data-setting="lookups">{t('settings.group.lookups.title')}</h2>
        <MetadataSources user={user} onPreferences={onPreferences} />
      </div>
    ),
    profile: <Profile user={user} onUser={onUser} logout={logout} signOn={signOn} className="space-y-5" />,
    ...(user.is_admin
      ? {
          updates: (
            <ServerCard
              user={user}
              update={update}
              onUpdateInfo={onUpdateInfo}
              updateAsking={updateNow}
              onUpdateAsking={setUpdateNow}
            />
          ),
          logs: <SystemLogsCard q={logsQ} onQuery={setLogsQ} />,
          speech: <SpeechModelsCard />,
          search: <SearchIndexCard />,
        }
      : {}),
  }

  const prefs = user.preferences || {}

  // RESETTING A SECTION IS UNSENDING EVERY DECISION IN IT, so it asks first. The
  // repo's rule is that a destructive act wears a confirm.
  //
  // IT SENDS EMPTY, NOT DEFAULTS. Every card reads its value as `p.x || <default>`
  // with the default written at the point of use, so clearing a key is what
  // restores it — and it is the only way to restore it that cannot disagree with
  // the card. Sending a table of defaults would be a second copy of all of them.
  const [resetting, setResetting] = useState(null)
  // AND IT WRITES — TO THE ROUTE THAT CAN CLEAR, WHICH THE ORDINARY PUT CANNOT.
  // The PUT's convention is that an empty value means "leave this alone", which is
  // what lets one card write its own field without clobbering another's, and
  // exactly what makes it unable to clear. The reset route DELETES the keys, and
  // `loadPrefs` supplies each default on read.
  //
  // `'*'` IS EVERY SECTION AT ONCE — the ⋯ menu's row. One function rather than
  // two because the only difference between the two resets is which keys are
  // named.
  const resetSection = (id) => {
    const keys = id === ALL_SECTIONS ? resetKeysEverywhere() : (SECTION_PREFS[id] || [])
    // THE LOCAL PATCH IS THE DEFAULT, NOT AN EMPTY STRING: `changedIn` counts a
    // key that differs from its default, so `''` where the default is "system"
    // would offer the reset just performed until the next load.
    const patch = {}
    for (const k of keys) patch[k] = k in PREF_DEFAULTS ? PREF_DEFAULTS[k] : ''
    onPreferences?.(patch)
    json('POST', '/auth/me/preferences/reset', { keys })
    setResetting(null)
  }

  const liveSections = SETTINGS_SECTIONS.filter(([id]) => (SECTION_CARDS[id] || []).some((k) => cards[k]))
  const current = liveSections.some(([id]) => id === section) ? section : liveSections[0][0]
  const shown = (SECTION_CARDS[current] || []).filter((k) => cards[k])
  const labelOf = (id) => t(SETTINGS_SECTIONS.find(([s]) => s === id)[1])

  // ── WHAT EACH SECTION PUTS ON THE PHONE'S INDEX ─────────────────────────────
  //
  // The standing rule: "use the space available, think like the user, whatever
  // will be used more needs to be up front." The library's tools lead the index
  // as rows, and the two or three controls a reader opens a section FOR sit
  // under its row, so they are not one press further away than the empty space.
  // PHONE ONLY: a desk has the tab row and the section beside it in one view.
  // Each slice is rendered by the component that owns the control, never by a
  // copy of it here.
  const sectionActions = mobile ? {
    library: (
      <div className="settings-links">
        {fixRows()}
        {organiseRows()}
      </div>
    ),
    reading: (
      <div className="settings-links">
        <LinkRow name="savedwords" icon={<IconReading />} label={t('settings.savedwords.title')} sub={t('settings.row.savedwords.sub')} onOpen={() => setSection('reading')} />
      </div>
    ),
    look: (
      <>
        <Appearance prefs={prefs} onPreferences={onPreferences} compact />
        <Appearance prefs={prefs} onPreferences={onPreferences} part="lang" compact />
      </>
    ),
    // THE SAME VERB THE DOCK CARRIES. The version rides with it because it is the
    // fact that press is about: "am I behind?"
    ...(user.is_admin ? {
      updates: (
        <>
          <div className="section-index-verbs">
            <GhostButton icon={<IconUpdate />} keepLabel onClick={askUpdate}>
              {t('settings.updates.now.label')}
            </GhostButton>
          </div>
          <p className="microcopy">
            {t('settings.updates.version.now', { v: user?.version || t('settings.updates.version.dev') })}
          </p>
        </>
      ),
    } : {}),
  } : {}

  const results = searching ? (
    <SearchResults
      search={search}
      q={q}
      admin={!!user.is_admin}
      sectionLabel={labelOf}
      sectionIcon={(id) => SECTION_GLYPH[SETTINGS_SECTIONS.find(([s]) => s === id)[2]]}
      onOpen={openFound}
    />
  ) : null

  return (
    <section className="space-y-6">
      {/* A PHONE DRAWS NO SHELL FIELD, so the search brings its own box, on the index
          and on a section alike, as the desk's field is on both. */}
      {mobile && (
        <SearchField
          className="screen-top"
          aria-label={t('shell.search.aria.screen', { where: t('shell.search.where.settings') })}
          value={q}
          onChange={(e) => setQ(e.target.value)}
          onFocus={() => setBoxFocused(true)}
          onBlur={() => setBoxFocused(false)}
        />
      )}
      {mobile && boxFocused && !searching && <Concerns onPick={setQ} />}
      {/* THE RESULTS STAND WHERE THE SECTION DID. On a desk the tabs stay, and
          choosing one puts the word away; a phone shows the list alone. */}
      {searching && mobile ? results : (
        <SectionRail
          sections={liveSections.map(([id, label, glyph]) => ({
            id,
            label: t(label),
            icon: SECTION_GLYPH[glyph],
            // A COUNT OF PREFERENCES YOU HAVE SET, and it is never a warning.
            count: changedIn(prefs, id) || null,
            countWord: t('settings.rail.count.word'),
            info: t(sectionInfoKey(id)),
            pill: sectionPill(changedIn(prefs, id)),
            actions: sectionActions[id] || null,
          }))}
          value={current}
          // CONTROLLED ONLY WHERE THERE IS AN ADDRESS TO CONTROL IT WITH: `false`
          // is a controlled value and `undefined` is the ask to keep your own.
          open={onSection ? !!routed : undefined}
          onChange={chooseSection}
          ariaLabel={t('settings.section.aria')}
          total={sectionPill(liveSections.reduce((a, [id]) => a + changedIn(prefs, id), 0))}
          // RESET, only when there is something to reset.
          aside={current && !searching && {
            action: setIn(prefs, current) > 0 && (
              <Tooltip label={t('settings.section.reset.tip', { section: labelOf(current) })}>
                <GhostButton icon={<IconReset />} onClick={() => setResetting(current)}>
                  {t('settings.section.reset.label')}
                </GhostButton>
              </Tooltip>
            ),
          }}
        >
          {searching ? results : (
            <div className="space-y-6">
              {shown.map((k) => <div key={k} data-setting={k === 'lookups' ? undefined : k}>{cards[k]}</div>)}
            </div>
          )}
        </SectionRail>
      )}
      {/* REVERSIBLE IS LEFT OUT DELIBERATELY. Nothing is destroyed — the section
          goes back to what a new account sees. */}
      <ConfirmDialog
        open={!!resetting}
        title={resetting === ALL_SECTIONS
          ? t('settings.reset.all.confirm.title')
          : t('settings.section.reset.confirm.title', { section: resetting ? labelOf(resetting) : '' })}
        body={resetting === ALL_SECTIONS
          ? t('settings.reset.all.confirm.body', { count: changedEverywhere(prefs) })
          : t('settings.section.reset.confirm.body')}
        confirmLabel={resetting === ALL_SECTIONS
          ? t('settings.reset.all.confirm.verb')
          : t('settings.section.reset.confirm.verb')}
        onConfirm={() => resetSection(resetting)}
        onCancel={() => setResetting(null)}
      />
    </section>
  )
}


// UpdatesCard (admin only) — the version + update control. "Check for updates"
// queries GitHub on demand (never automatically); if a newer release exists it
// offers a one-click update when the Docker socket is mounted (pull + recreate
// via a one-shot Watchtower), and otherwise shows the manual command to run.
// Exported for `update-released.test.jsx`, which drives the card from the fields
// /auth/me actually sends. Mounting the whole Settings screen to read one row
// would make the case fail for a dozen reasons that are not this row.
// ServerCard — the update control, admin only.
function ServerCard({ user, update, onUpdateInfo, updateAsking, onUpdateAsking }) {
  return (
    <Card>
      <UpdatesCard
        user={user}
        update={update}
        onUpdateInfo={onUpdateInfo}
        asking={updateAsking}
        onAsking={onUpdateAsking}
      />
    </Card>
  )
}

export function UpdatesCard({ user, update, onUpdateInfo, asking = false, onAsking }) {
  const current = user?.version || t('settings.updates.version.dev')
  const [info, setInfo] = useState(update || null) // check result (seeded from the shared session cache)
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState('')
  const [phase, setPhase] = useState('idle') // idle | applying | restarting | failed
  // The step the server said it stopped at, in its own words. Kept on the card
  // rather than only in a toast: a toast is gone in four seconds and this is the
  // one sentence the operator has to act on — and, often enough, to paste
  // somewhere. Empty when the failure had nothing to say.
  const [failure, setFailure] = useState('')

  // WHICH RELEASE LINE THIS BOX FOLLOWS. Not read from a preference the client
  // owns: the server decides the default from the version it is running (a
  // branch or rc build is already on the pre-release line), so the control
  // shows what the last check reported and only sends when it is moved.
  const channel = info?.channel || 'stable'

  async function setChannel(next) {
    setBusy(true)
    const r = await json('POST', '/admin/update/channel', { channel: next })
    if (r.ok) {
      setInfo((prev) => (prev ? { ...prev, ...r.data } : prev))
      // Re-check straight away: changing the line changes the answer, and
      // leaving the old one on screen under the new label is how somebody ends
      // up reading "up to date" about a line they just left.
      const c = await json('GET', '/admin/update/check')
      if (c.ok) {
        setInfo(c.data)
        onUpdateInfo?.(c.data)
      }
    } else toast(t('error.check.updates'))
    setBusy(false)
  }

  async function check() {
    setBusy(true)
    const r = await json('GET', '/admin/update/check')
    setBusy(false)
    if (r.ok) {
      setInfo(r.data)
      onUpdateInfo?.(r.data) // share up so the mobile drawer's badge mirrors this
    } else toast(t('error.check.updates'))
  }

  async function apply() {
    if (confirm !== 'UPDATE') return
    setPhase('applying')
    const r = await json('POST', '/admin/update/apply', { confirm: 'UPDATE' })
    // NO RESPONSE IS NOT A REFUSAL. The apply pulls two images and creates a
    // container before it writes a byte, which on a slow line is minutes — and a
    // request that sends nothing for minutes is exactly the one an intermediary
    // gives up on: a sleeping phone, a Wi-Fi roam, a reverse proxy's own read
    // timeout. The server no longer cares (it detached the work from this
    // connection), so the update is very likely running right now, and telling
    // the reader it failed would be a lie that invites a second apply.
    //
    // status 0 is send()'s "the fetch never came back at all"; a real refusal
    // arrives with a status and a reason and is still reported as one.
    if (!r.ok && r.status !== 0) {
      setPhase('failed')
      // `busy` is a job running: the server's sentence names a jobs page this app does not have.
      toast(r.data?.busy ? t('error.job.running') : r.data?.error || t('error.update.start'))
      return
    }
    // WAIT FOR THE VERSION TO CHANGE, NOT FOR THE SERVER TO ANSWER. This used to
    // reload on the first successful ping — and the first ping is three seconds
    // after the apply, while THIS container is still up and answering, because
    // Watchtower has not stopped it yet. So it reloaded onto the build it was
    // already running, every time: "it says updating, then refreshes, and nothing
    // has changed" is exactly what that looks like from the outside.
    //
    // AND A RESTART IS NOT A SUCCESS. The check can offer an update on a branch
    // build because the BRANCH moved, while the IMAGE that tag points at has not
    // been rebuilt yet — pull, recreate, same version. The reader is told that
    // happened rather than left to compare two version strings themselves.
    setPhase('restarting')
    // THE WAIT IS ITS OWN MODULE, and it had to become one: this is the third fix
    // to it and the first two shipped unproven because twenty lines inside a click
    // handler cannot be tested against a server that has gone away. See update.js
    // for the three bounds and why each is needed; test/pure/update-wait.test.js
    // holds the case that mattered — every poll hangs and the loop still ends.
    // ASKING THE SERVER WHAT IT DID, not just whether it is up. /admin/update/state
    // is the apply's own record of which step it reached (update_progress.go) and
    // the version answering right now, in one reply — so the two cannot disagree
    // about whether this is a different box yet. It is the only thing that can end
    // this wait honestly: the apply's own answer almost never arrives.
    const { outcome, why } = await waitForRestart({
      ping: async () => {
        const r = await json('GET', '/admin/update/state', undefined, { timeoutMs: 8000 })
        return {
          ok: r.ok,
          version: r.data?.current || '',
          phase: r.data?.phase || '',
          error: r.data?.error || '',
        }
      },
      sleep: (ms) => new Promise((res) => setTimeout(res, ms)),
      was: user?.version || '',
    })
    if (outcome === RESTART_NEW) return window.location.reload()
    setPhase('failed')
    // THE SERVER'S OWN WORDS WHERE THERE ARE ANY. "Something went wrong, try
    // reloading" is what this said for every one of four different failures, and
    // three of them are things only the operator can fix — a socket that is not
    // mounted, a container the Engine cannot identify by hostname, an image that
    // 404s. Naming the step is the difference between a bug report and a fix.
    if (outcome === RESTART_FAILED) {
      setFailure(why || '')
      return toast(why || t('settings.updates.toast.reload'))
    }
    setFailure('')
    toast(t(outcome === RESTART_SAME ? 'settings.updates.toast.same' : 'settings.updates.toast.reload'))
  }

  const copyCmd = async () => {
    const ok = await copyText(info?.guided_command || '')
    toast(ok ? t('settings.updates.toast.copied') : t('error.copy.manual'))
  }

  // ── THE DOCK'S "UPDATE NOW", WHICH IS THIS CARD SEEN FROM A THUMB.
  //
  // A phone reaches Settings and then scrolls past six cards to find out whether
  // there is anything to install. The key skips the scroll; it does NOT skip the
  // decision. The confirmation is the same typed word the card asks for, because
  // that word is compared byte for byte by the server and a one-tap update on a
  // phone is exactly the accident it exists to prevent.
  //
  // IT ALWAYS CHECKS, and the `!info` that used to be in this condition is the
  // bug it fixes. "Check first if it has to" meant: only when nothing had been
  // fetched yet — so the FIRST press checked and every press after it opened on
  // whatever the last check had said, however long ago. The card is on screen for
  // as long as a Settings visit lasts and this key is reached from every screen,
  // so the stale case was the common one: press it, read "you are up to date",
  // and be told that about a release that shipped an hour earlier.
  //
  // A key called "Update now" that answers from cache is the key lying about the
  // one thing it is for. The check is a single request against GitHub, which is
  // cheaper than a reader pressing twice to learn the same fact — and cheaper
  // still than trusting the wrong answer.
  //
  // Not while one is already in flight, and not while an apply is running: the
  // phases below drive the prompt's own copy, and re-checking under them would
  // replace "pulling the new image" with a version comparison nobody asked for.
  useEffect(() => {
    if (asking && !busy && phase !== 'applying' && phase !== 'restarting') check()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [asking])

  const canApply = !!(info?.update_available && info?.can_self_update)

  // THE TYPED CONFIRMATION, written once and drawn twice — on the card and in the
  // sheet the dock's key opens. They already shared `confirm` and `apply`; sharing
  // the markup too is what stops one of them growing a fix the other does not get,
  // which is exactly what happened to the busy state below.
  //
  // A RUNNING UPDATE IS NOT A BUTTON. "Pulling the new image — this can take a few
  // minutes…" was the button's LABEL, so a control 140px wide on a phone was
  // asked to hold a sentence and pushed the row off the screen. It is prose now,
  // and the form goes: once the pull has started there is nothing on this row
  // left to decide, so a disabled input and a disabled button are two dead
  // controls under a sentence that has replaced them.
  // RESTARTING COUNTS AS RUNNING. The two phases are one thing to a reader — the
  // update is happening — and only the sentence differs; offering the form back
  // between them would be a second Update button under a page that is already
  // waiting for the box to come back.
  const running = phase === 'applying' || phase === 'restarting'
  const confirmUpdate = (
    <div style={{ display: 'grid', gap: 'calc(var(--row) * 0.6)' }}>
      {/* UPDATE is not copy: it is the word the server compares byte for byte, so
          it stays Latin in every language and is supplied as a node rather than
          living in the value. */}
      <p className="microcopy">
        {tNodes('settings.updates.confirm.prose', { word: <b key="word">UPDATE</b>, version: info?.latest })}
      </p>
      {running ? (
        <p className="microcopy" style={{ color: 'var(--accent-ui)' }}>
          {t(phase === 'restarting' ? 'settings.updates.restarting.prose' : 'settings.updates.apply.busy')}
        </p>
      ) : (
        <form className="flex flex-wrap items-center gap-2" onSubmit={(e) => { e.preventDefault(); apply() }}>
          {/* The placeholder is the typed confirmation itself, not a label. */}
          <Field
            style={{ maxWidth: 140, fontFamily: 'var(--font-mono)', fontWeight: 'var(--font-mono-weight)', fontStyle: 'var(--font-mono-style)', fontVariantCaps: 'var(--font-mono-caps)', textTransform: 'var(--font-mono-case)', fontVariantNumeric: 'var(--font-mono-figures)' }}
            placeholder="UPDATE"
            value={confirm}
            onChange={(e) => setConfirm(e.target.value)}
          />
          <StickerButton disabled={confirm !== 'UPDATE'}>
            {t('settings.updates.apply.label')}
          </StickerButton>
        </form>
      )}
      {phase === 'failed' && (
        <ErrorText>{t('settings.updates.failed.prose')}</ErrorText>
      )}
    </div>
  )
  const updatePrompt = asking && (
    <PromptFrame
      title={t('settings.updates.now.label')}
      closeLabel={t('common.action.cancel.label')}
      closeTip={t('settings.prompt.close.tip')}
      busy={phase === 'applying' || phase === 'restarting'}
      dismissOnScrim={false}
      onClose={() => onAsking?.(false)}
    >
      <div style={{ display: 'grid', gap: 'var(--row)' }}>
        {busy && <p className="microcopy">{t('settings.updates.check.busy')}</p>}
        {!busy && info && !info.update_available && !info.check_error && (
          <p className="microcopy">{t('settings.updates.current.label')}</p>
        )}
        {!busy && info?.check_error && (
          <p className="microcopy">{t('settings.updates.unreachable.prose', { error: info.check_error })}</p>
        )}
        {/* AN UPDATE THIS BOX CANNOT INSTALL ITSELF sends the reader to the card,
            which is where the command to run is printed. Repeating it here would
            be a second copy of a shell line somebody has to get exactly right. */}
        {!busy && info?.update_available && !info.can_self_update && (
          <p className="microcopy">{t('settings.updates.manual.prose')}</p>
        )}
        {canApply && confirmUpdate}
      </div>
    </PromptFrame>
  )

  // A GROUP, NOT A CARD OF ITS OWN. Server used to be the only section drawn as
  // two tiles — Updates and Backup, each with its own border and its own
  // SectionTitle — where the pack draws one panel of three groups and every other
  // section here is already one card. `ServerCard` is that panel; this returns its
  // first group.
  return (
    <>
      {updatePrompt}
      <PrefGroup title={t('settings.updates.title')}>
        {/* THE PACK'S TWO ROWS, IN THE SHAPE EVERY OTHER SECTION USES. It draws
            Updates as a Version row carrying its own state and a Check now
            button, then a Channel row (settings-restructured.dc.html:2749-2753);
            this was a stack of bare divs and MonoLabels inside a group — the last
            block on Settings that had not been given rows. What the pack has no
            place for and this keeps: the release date, the roadmap line, and the
            apply flow, which are this app's and sit under the rows they belong
            to. */}
        <PrefRow
          label={t('settings.updates.version.label')}
          said={
            <div className="space-y-1">
        <div className="flex items-baseline gap-2">
          {user?.releases_url ? (
            <Tooltip label={t('settings.updates.releases.tip')} side="bottom">
              <a
                href={user.releases_url}
                target="_blank"
                rel="noopener noreferrer"
                className="tp-link"
                style={{ fontFamily: 'var(--font-mono)', fontStyle: 'var(--font-mono-style)', fontVariantCaps: 'var(--font-mono-caps)', textTransform: 'var(--font-mono-case)', fontVariantNumeric: 'var(--font-mono-figures)', fontWeight: 600 }}
              >
                {current} <IconOpen size={12} />
              </a>
            </Tooltip>
          ) : (
            <span style={{ fontFamily: 'var(--font-mono)', fontStyle: 'var(--font-mono-style)', fontVariantCaps: 'var(--font-mono-caps)', textTransform: 'var(--font-mono-case)', fontVariantNumeric: 'var(--font-mono-figures)', fontWeight: 600 }}>{current}</span>
          )}
        </div>

        {/* WHEN THAT BUILD CAME OUT. The version number says WHICH build you have
            and nothing about how old it is, which is the question somebody opens
            this card to answer.

            "RELEASED", NOT "UPDATED", and the whole row turns on that word. The
            server cannot know when THIS BOX was last updated — the settings row
            that would record it travels inside a backup archive, so a restore
            would print the date of the machine the archive came from; a local
            build's version is `dev` for ever, so the stamp would never advance;
            a NAS with a dead clock would write 1970 and keep it; and a downgrade
            would be called an update. The release date is a fact about the BUILD,
            so it is right offline, right after a restore, and right after a
            downgrade, and nothing is stored for any of those to corrupt.

            THE ROW IS ALWAYS DRAWN, including on a build with no date — a dev
            build, a branch image, a release candidate. A missing row is
            indistinguishable from a field that failed to arrive, and every render
            a developer or CI ever sees is the dev build, so hiding it would mean
            the shipped shape is the one nobody looks at. The same reasoning the
            server already applies to `current_listed`. */}
        <div className="flex items-baseline gap-2">
          <MonoLabel>{t('settings.updates.released.label')}</MonoLabel>
          <span style={{ fontFamily: 'var(--font-mono)', fontStyle: 'var(--font-mono-style)', fontVariantCaps: 'var(--font-mono-caps)', textTransform: 'var(--font-mono-case)', fontVariantNumeric: 'var(--font-mono-figures)' }}>
            {/* Guarded here as well as on the server: the field's contract is
                `YYYY-MM-DD` or empty, and a client that formats whatever arrives
                is one bad heading away from printing NaN. */}
            {isPartialDate(user?.version_date || '')
              ? formatPartialDate(user.version_date)
              : t('settings.updates.released.unknown.label')}
          </span>
        </div>
            </div>
          }
          control={
            <GhostButton className="wraps-to-fit" onClick={check} disabled={busy || phase === 'applying'}>
              {busy ? t('settings.updates.check.busy') : t('settings.updates.check.label')}
            </GhostButton>
          }
        >
          {/* WHAT THE LAST CHECK SAID, under the row it is about — the pack's
              "Up to date · checked four minutes ago". It was a MonoLabel beside
              the button, which reads as a second control. */}
          {info && !info.update_available && !info.check_error && (
            <p className="microcopy" style={{ flexBasis: '100%', color: 'var(--ok)' }}>
              {t('settings.updates.current.label')}
            </p>
          )}
        </PrefRow>
        <div className="space-y-3">

        {/* What shipped is in the release notes above; what is still ahead — and where to
            ask for something, or say what is broken — is the roadmap. It belongs here
            rather than only under Reference, because "what version am I on" and "what is
            coming" are the same question asked twice. */}
        {/* tNodes, because the sentence carries a link and markup never goes in
            a locale value: the {roadmap} hole takes the anchor. */}
        <p className="microcopy" style={{ fontSize: 'var(--type-ui-13)' }}>
          {tNodes('settings.updates.roadmap.prose', {
            roadmap: (
              <a key="roadmap" className="tp-link" href={`${WIKI_BASE}Roadmap`} target="_blank" rel="noreferrer">
                {t('settings.updates.roadmap.link.label')}
              </a>
            ),
          })}
        </p>

        {/* WHERE IT STOPPED, in the server's own words. Four different failures
            used to arrive as one sentence about reloading, and three of them are
            things only the operator can fix — a socket that was never mounted, a
            container the Engine cannot find by hostname, an image reference that
            404s. It stays on the card after the toast has gone, because this is
            the line that gets pasted into an issue. */}
        {failure && phase === 'failed' && (
          <ErrorText className="whitespace-pre-wrap">
            {failure}
          </ErrorText>
        )}

        {phase === 'restarting' ? (
          <p className="microcopy" style={{ color: 'var(--accent-ui)' }}>
            {t('settings.updates.restarting.prose')}
          </p>
        ) : (
          <>
            {/* THE CHANGELOG BUTTON IS GONE, and the log it opened is a group at
                the foot of this panel. It answered "what is in the version I am
                running" — a question a reader on the Server screen is already
                asking, on a screen with room under it. A door with one thing
                behind it, next to the thing it is about, is a press for nothing. */}
            {/* Only after a check: before one, there is nothing to say which
                line this build is on, and a toggle that guesses would be
                asserting the very thing the check is for. */}
            {info && (
              <PrefRow
                label={t('settings.updates.channel.title')}
                info={t('settings.updates.channel.info.body')}
                sub={!info.channel_explicit
                  ? t(channel === 'prerelease'
                    ? 'settings.updates.channel.implied.prerelease.prose'
                    : 'settings.updates.channel.implied.stable.prose')
                  : null}
                control={
                  <Toggle
                    ariaLabel={t('settings.updates.channel.aria')}
                    disabled={busy || phase === 'applying'}
                    value={channel}
                    onChange={setChannel}
                    options={[
                      ['stable', t('settings.updates.channel.stable.label')],
                      ['prerelease', t('settings.updates.channel.prerelease.label')],
                    ]}
                  />
                }
              />
            )}

            {info?.check_error && (
              <p className="microcopy" style={{ color: 'var(--soft)' }}>
                {t('settings.updates.unreachable.prose', { error: info.check_error })}
              </p>
            )}

            {info?.update_available && (
              <div className="space-y-3">
                <p className="microcopy">
                  {tNodes('settings.updates.available.prose', {
                    version: <strong key="version">{info.latest}</strong>,
                    current,
                  })}{' '}
                  {info.notes_url && (
                    <a href={info.notes_url} target="_blank" rel="noopener noreferrer" className="tp-link">
                      {t('settings.updates.notes.label')}
                    </a>
                  )}
                </p>

                {info.can_self_update ? (
                  confirmUpdate
                ) : (
                  <div className="space-y-2">
                    <p className="microcopy">
                      {t('settings.updates.manual.prose')}
                    </p>
                    {/* WHAT IT ACTUALLY LOOKED FOR. The sentence above is the
                        same one whether the socket was never mounted, was
                        mounted where this user cannot read it, or is being
                        hunted for under a path with a ":ro" left on it — and
                        the operator has no way to tell which from here. The
                        server's own words, in mono, because it is a path. */}
                    {info.socket_error && (
                      <p
                        className="microcopy"
                        style={{ color: 'var(--soft)', fontFamily: 'var(--font-mono)', fontSize: 'var(--type-mono-11)', overflowWrap: 'anywhere' }}
                      >
                        {info.socket_error}
                      </p>
                    )}
                    <div
                      className="flex items-center justify-between gap-2"
                      style={{ background: 'var(--raised)', border: '1px solid var(--line)', borderRadius: 8, padding: '8px 12px' }}
                    >
                      <code style={{ fontFamily: 'var(--font-mono)', fontWeight: 'var(--font-mono-weight)', fontStyle: 'var(--font-mono-style)', fontVariantCaps: 'var(--font-mono-caps)', textTransform: 'var(--font-mono-case)', fontVariantNumeric: 'var(--font-mono-figures)', fontSize: 'var(--type-mono-13)', overflowWrap: 'anywhere' }}>
                        {info.guided_command}
                      </code>
                      <button type="button" className="tp-link" onClick={copyCmd} style={{ whiteSpace: 'nowrap' }}>
                        {t('settings.updates.copy.label')}
                      </button>
                    </div>
                  </div>
                )}
              </div>
            )}
          </>
        )}
        </div>
      </PrefGroup>
    </>
  )
}

// PromptFrame — the shape all four of this page's dialogs already were.
//
// FOUR COPIES OF ONE FRAME. The changelog, the restore prompt, the backup prompt
// and now the update prompt each ended with the same forty lines: a MobileSheet
// on a phone, a scrim with a hand-card and a 640/460 cap on a desk, a display
// title, a CloseButton with a tooltip. They drifted in exactly the way that
// costs nothing until it costs everything — one of them locks body scroll, one
// takes Escape, one refuses a scrim dismiss while busy — so the differences are
// PARAMETERS here rather than four independent decisions.
//
// It lives in this file rather than in ui.jsx on purpose. There are five of these
// frames in the app; the other one is inside ui.jsx's own FormModal, which has a
// registered form and a ✓ in its header and is a different thing wearing the same
// coat. Pulling all five together is a change to every dialog in the app, and this
// is a change to one page.
function PromptFrame({ title, closeLabel, closeTip, busy = false, maxWidth = 460, dismissOnScrim = true, onClose, children }) {
  const mobile = useIsMobileScreen()
  // ITS OWN BACK ENTRY — see PersonModal — and desktop-only, because the mobile
  // branch is a MobileSheet which takes one for itself. Above the early return,
  // or it would be a hook behind a condition. `busy` is honoured the way the
  // sheet honours it one line below: a back press during an apply must not
  // dismiss the thing reporting the apply.
  useBackToClose(!mobile, () => { if (!busy) onClose?.() })
  if (mobile) {
    return createPortal(
      <MobileSheet open onClose={busy ? () => {} : onClose} title={title} dismissOnScrim={dismissOnScrim && !busy}>
        {children}
      </MobileSheet>,
      document.body,
    )
  }
  return createPortal(
    <div
      className={SCRIM_CENTERED}
      role="dialog"
      aria-modal="true"
      aria-label={ariaLabelText(title)}
      onMouseDown={backdropClose(onClose, !busy)}
    >
      <div className="hand-card hc-r2 w-full" style={{ maxWidth, padding: '20px' }}>
        <div className="mb-3 flex items-center gap-2">
          <h2 className="display-title flex-1" style={{ fontSize: 'var(--type-ui-19)' }}>{title}</h2>
          <Tooltip label={closeLabel} side="bottom">
            <CloseButton onClick={onClose} label={closeLabel} tooltip={closeTip} disabled={busy} />
          </Tooltip>
        </div>
        {children}
      </div>
    </div>,
    document.body,
  )
}

// ---- shared bits ----

// ---- 1. Appearance (§4, mockup 26) ----

// What theme.js has on screen, and a redraw each time it applies something. A string, because
// useSyncExternalStore compares snapshots by identity and getResolvedTheme builds a new object each call.
const watchTheme = (redraw) => {
  window.addEventListener('tippani:theme', redraw)
  return () => window.removeEventListener('tippani:theme', redraw)
}
const appliedTheme = () => JSON.stringify(getResolvedTheme())

// Appearance — the theme presets, the accent, the two size sliders, the label
// density, and the door to Type.
//
// TYPE IS A POP-UP OFF THIS CARD (1.15.2), not a card in the column grid beside
// it. It belongs to this subject — the faces the app draws with — and it is not
// a control panel: it is eleven roles deep with a specimen apiece, and the
// settings page is read at a glance. A whole column standing permanently open
// for a choice most readers make once. So it becomes a button: a glyph and its
// words, which is what every other door in this app is.
//
// LANGUAGE MARKS USED TO BE THE SECOND DOOR HERE, on the argument that what a
// proverb WEARS is a matter of appearance. That reading is now overruled by the
// reader whose app it is, and their reading is better: the mark is how a quote
// with nobody to credit says what it IS, which is the same question the rest of
// the Metadata card answers. Where it is drawn is appearance; what it says is a
// fact about the quote. It is a door on Metadata now, unchanged apart from which
// card it hangs off.
// `part` — 'theme', 'lang' or both. The v3 pack splits Settings into named
// sections, and what the interface is WRITTEN IN belongs under its own heading
// rather than beside what it LOOKS like. Both halves read this card's one
// preferences object and go through its one writer, so the screen passes which
// half it wants IN; there is no second component holding a copy of the other.
function Appearance({ prefs, onPreferences, part = 'all', compact = false }) {
  // The controls show the appearance actually applied (getResolvedTheme reads the concrete
  // material set off the DOM + the raw theme preference). They read it on every apply and keep
  // no copy of it: a copy made at mount went on showing the old choice after Reset section,
  // and the next press saved the old choice back.
  //
  // THE THEME PREFERENCE IS THE CONTROL'S OWN VALUE, and that deleted two pieces of state. It
  // used to be split into syncSystem + manualTheme because the four cards chose light or dark
  // and a separate toggle chose whether to obey them — so 'system' had to be reassembled from
  // two booleans on every save, and a card had to know whether clicking it should also turn
  // syncing off. One three-way control maps 1:1 onto what is stored: light, dark, system.
  const { materialSet, theme: themePref, accent, groundLight, groundDark } =
    JSON.parse(useSyncExternalStore(watchTheme, appliedTheme))
  // WHICH OF THE THREE COLOUR DOORS IS OPEN, or null. One panel and not three:
  // they ask the same question about three different things, and three components
  // would be three places for that question to drift.
  const [colourDoor, setColourDoor] = useState(null)

  // persist applies the change to the live DOM immediately (§4), lifts it to App so
  // the session user stays current, and PUTs it. Every field rides along so changing
  // one never resets another — a full-state save means a field left out is a field
  // cleared.
  // THE GROUNDS RIDE IN persist, AND THEY HAVE TO. That function re-sends every
  // theme field on any change and then calls applyTheme with the result — so a
  // ground left out of the object would be read back as unset and fall to the
  // shipped one, which means picking Sepia and then clicking an accent would put
  // you back on Cream with nothing saying why.
  function persist(next) {
    // The slot overrides ride along (read off what is applied), or the full-state applyTheme below would put every
    // slot back on the set's own material.
    const { tileGround, tileShell, tileCard, tileCover } = getResolvedTheme()
    const s = { materialSet, theme: themePref, accent, groundLight, groundDark, tileGround, tileShell, tileCard, tileCover, ...next }
    applyTheme(s)
    onPreferences?.(s)
    json('PUT', '/auth/me/preferences', s)
  }

  // ── THE THREE COLOUR DOORS, LIFTED OUT OF THE ROW ──────────────────────────
  //
  // Out of the Colours row's `control` so the phone index's Theme card can draw
  // the SAME three doors rather than a second set beside them. The repo's rule:
  // a control on two screens lives in one function, and where a screen needs
  // something the other does not it passes that fact IN. Nothing here asks which
  // screen is calling — the doors, the panel they open and the `persist` they
  // write through are one implementation, so the day a fourth door arrives it
  // arrives on both.
  // A ROW'S DOT AND THE NAME IT IS SAID BY, asked of the same function the
  // section's count is.
  const mark = (key, label) => ({
    changed: isChanged(prefs, key),
    changedSaid: t('settings.changed.mark.aria', { name: label }),
  })
  // A DOOR CARRIES ITS OWN DOT: the Colours row holds three settings, and one dot
  // on the row under a count of three is the mismatch a reader cannot resolve.
  const doorName = (key, name) => (isChanged(prefs, key) ? t('settings.changed.mark.aria', { name }) : name)
  const doorDot = (key) => isChanged(prefs, key) && <span className="pref-row-dot" aria-hidden="true" />

  // ── THE TWO SLICES ──────────────────────────────────────────────────────────
  //
  // Declared before `colourDoors` is USED but after it is defined, which is why
  // this branch sits below the helper rather than at the top of the component:
  // an early return above a `const` arrow would reach it in its own dead zone.
  //
  // `part="lang"` is the interface language. Anything else is the theme: the
  // mode, the material set and the colours. The phone index's cards and the
  // sections they open draw these same rows.
  const compactSlice = () => part === 'lang' ? (
    <>
      <PrefRow
        label={t('settings.language.title')}
        {...mark('locale', t('settings.language.title'))}
        control={
          <LanguagePicker
            bare
            onPick={(code) => {
              onPreferences?.({ locale: code })
              json('PUT', '/auth/me/preferences', { locale: code })
            }}
          />
        }
      />
    </>
  ) : (
    <>
      <PrefRow
        label={t('settings.appearance.theme.title')}
        rowProps={compact ? null : { 'data-setting': 'theme' }}
        {...mark('theme', t('settings.appearance.theme.title'))}
        control={
          <Toggle
            ariaLabel={t('settings.appearance.match.aria')}
            value={themePref}
            onChange={(v) => persist({ theme: v })}
            options={[
              ['system', t('settings.appearance.match.label')],
              ['light', t('settings.appearance.theme.light.label')],
              ['dark', t('settings.appearance.theme.dark.label')],
            ]}
          />
        }
      />
      <PrefRow
        label={t('settings.appearance.group.material.title')}
        rowProps={compact ? null : { 'data-setting': 'material' }}
        {...mark('materialSet', t('settings.appearance.group.material.title'))}
        control={
          <Select
            ariaLabel={t('settings.appearance.group.material.title')}
            value={materialSet}
            onChange={(v) => persist({ materialSet: v })}
            options={Object.keys(MAT_SETS).map((name) => [name, t(MAT_SET_LABELS[name])])}
          />
        }
      />
      <PrefRow
        label={t('settings.appearance.colours.title')}
        rowProps={compact ? null : { 'data-setting': 'colours' }}
        control={colourDoors()}
      >
        {/* THE ANSWER, WHICH THE FIRST CUT OF THIS CARD LEFT BEHIND. The doors
            were rendered and the panel they open was not, so pressing one set a
            state nothing drew — "Clicking on those colours in the theme area does
            nothing", and it was exactly that. A control and the thing it opens
            travel together. */}
        {colourPanel()}
      </PrefRow>
    </>
  )

  // ── THE PANEL THE DOORS OPEN, AS A HELPER ─────────────────────────────────
  //
  // OUT OF THE ROW FOR THE SAME REASON `colourDoors` WAS, AND BECAUSE LEAVING IT
  // BEHIND WAS A BUG THE OWNER FOUND: "Clicking on those colours in the theme
  // area does nothing." They were right and the cause was exactly this — the
  // phone card rendered the doors through `colourDoors()` and nothing else, while
  // the panel that answers them was a CHILD of the section's PrefRow, which the
  // card's early return never reaches. So every door set its state and no screen
  // drew the result: three controls that looked live and were inert.
  //
  // A control and the thing it opens are one decision, so they are one pair of
  // helpers now, and a caller that draws the first without the second is the
  // shape of mistake this split exists to make impossible to repeat quietly.
  const colourPanel = () => (
    colourDoor && (
        <div className="colour-panel">
          <div className="colour-panel-head">
            <MonoLabel>{t(`settings.appearance.colours.${colourDoor}.title`)}</MonoLabel>
            {/* ITS OWN NAME, WHICH THE PACK ALSO GIVES IT (aria-label="Hide the
                options", settings-restructured.dc.html:444). "Hide" alone is
                the word on a label-density option three groups down, so the
                section had two controls a reader — or a journey — could not
                tell apart by name. */}
            <GhostButton
              icon={<IconChevron open />}
              aria-label={t('settings.appearance.colours.hide.aria')}
              onClick={() => setColourDoor(null)}
            >
              {t('common.action.hide.label')}
            </GhostButton>
          </div>
          <div className="colour-choices">
            {colourDoor === 'accent'
              ? Object.entries(ACCENTS).map(([name, hex]) => {
                  const on = accent === name
                  return (
                    <button
                      key={name}
                      type="button"
                      className={'colour-choice' + (on ? ' is-on' : '')}
                      aria-pressed={on}
                      onClick={() => persist({ accent: name })}
                    >
                      <span
                        className="accent-swatch"
                        aria-hidden="true"
                        style={{ background: `linear-gradient(180deg, color-mix(in oklab, ${hex}, white 14%), ${hex})` }}
                      />
                      <span className="colour-choice-name">{t(`vocab.accent.${name}.label`)}</span>
                    </button>
                  )
                })
              : Object.entries(GROUNDS[colourDoor === 'dark' ? 'dark' : 'light']).map(([key, g]) => {
                  const dark = colourDoor === 'dark'
                  const on = (dark ? groundDark : groundLight) === key
                  const pal = paletteFor(dark, dark ? { groundDark: key } : { groundLight: key })
                  return (
                    <button
                      key={key}
                      type="button"
                      className={'colour-choice' + (on ? ' is-on' : '')}
                      aria-pressed={on}
                      onClick={() => persist(dark ? { groundDark: key } : { groundLight: key })}
                    >
                      <span
                        className="ground-swatch"
                        aria-hidden="true"
                        style={{ background: pal.bg, boxShadow: `inset 0 0 0 1px ${pal.line}` }}
                      >
                        <span style={{ background: pal.raised }} />
                        <span style={{ background: pal.card }} />
                      </span>
                      <span className="colour-choice-name">{t(g.label)}</span>
                    </button>
                  )
                })}
          </div>
        </div>
    )
  )

  const colourDoors = () => (
        /* THREE DOORS, WHICH IS WHAT THE ROW'S OWN SUB-LINE HAS BEEN PROMISING:
           "Light ground · dark ground · accent. Each one opens its own options."
           It drew the palette inline instead — the four grounds of whichever
           mode was on screen, then every accent beside them — so the sentence
           was describing a control that did not exist, and the row carried
           eight or nine swatches where the pack carries three
           (settings-restructured.dc.html:2590, "Tap a colour for its options").

           AND BOTH GROUNDS ARE REACHABLE NOW. Offering only the mode you are
           standing in was defensible — a swatch is an honest preview only in
           the ground it selects — but it also meant a reader on a dark screen
           could not set their day look without switching the app to daylight
           first. A door is not a preview, so it can offer the pair; the swatch
           on each door is still drawn in the ground it stands for. */
        <div className="colour-doors">
          {[['light', false, groundLight], ['dark', true, groundDark]].map(([id, dark, key]) => {
            // THE SWATCH IS DRAWN FROM THE PALETTE THE GROUND PRODUCES, not from
            // the ground's own override set. A ground is `{ label, tokens }` and
            // two of the eight carry NO tokens at all — Cream and Night are the
            // shipped palettes, which is the whole point of them — so a swatch
            // reading `g.bg` painted every ground transparent and the shipped
            // one hardest of all. `paletteFor` is the same merge `applyTheme`
            // does, so the swatch is the ground rather than an opinion about it.
            const pal = paletteFor(dark, dark ? { groundDark: key } : { groundLight: key })
            return (
              <button
                key={id}
                type="button"
                className={'colour-door' + (colourDoor === id ? ' is-open' : '')}
                // A SECOND PRESS CLOSES IT, which is what the pack does
                // (settings-restructured.dc.html:3127) and what a door that
                // shows no state cannot afford not to do: pressing the open one
                // again was a dead press, and the only way out was Hide.
                onClick={() => setColourDoor(colourDoor === id ? null : id)}
                aria-expanded={colourDoor === id}
                aria-label={doorName(dark ? 'groundDark' : 'groundLight', t(`settings.appearance.colours.${id}.aria`, { name: t(GROUNDS[dark ? 'dark' : 'light'][key].label) }))}
              >
                <span
                  className="ground-swatch"
                  aria-hidden="true"
                  style={{ background: pal.bg, boxShadow: `inset 0 0 0 1px ${pal.line}` }}
                >
                  <span style={{ background: pal.raised }} />
                  <span style={{ background: pal.card }} />
                </span>
                <MonoLabel>{t(`settings.appearance.colours.${id}.label`)}</MonoLabel>
                {doorDot(dark ? 'groundDark' : 'groundLight')}
              </button>
            )
          })}
          <button
            type="button"
            className={'colour-door' + (colourDoor === 'accent' ? ' is-open' : '')}
            onClick={() => setColourDoor(colourDoor === 'accent' ? null : 'accent')}
            aria-expanded={colourDoor === 'accent'}
            aria-label={doorName('accent', t('settings.appearance.colours.accent.aria', { name: t(`vocab.accent.${accent}.label`) }))}
          >
            <span
              className="accent-swatch"
              aria-hidden="true"
              style={{ background: `linear-gradient(180deg, color-mix(in oklab, ${ACCENTS[accent]}, white 14%), ${ACCENTS[accent]})` }}
            />
            <MonoLabel>{t('settings.appearance.colours.accent.label')}</MonoLabel>
            {doorDot('accent')}
          </button>
        </div>
  )

  return compactSlice()
}



// ---- 2. Metadata sources (§2, mockup 27) ----

// KeyField — one metadata secret, edited and saved on its own.
//
// It used to be a "saved" chip with an Edit pill, and a single "Save keys"
// button at the bottom of the card that wrote whichever fields happened to be
// visible. That coupling was the whole problem: the card had to reason about
// which inputs were shown so a revealed field couldn't wipe an unrelated one.
// Now each field owns its write — the API takes pointers, so a PUT carrying one
// key leaves every other untouched — and the icons match the work Details panel:
// pencil to edit, ✓ to save, ✕ to back out.
//
// A stored secret is never echoed by the server, so editing always starts from
// an empty box: saving a blank clears the key, which is how you remove one.

// KeyField — one API key, on ONE LINE until you ask to change it.
//
// It used to carry a permanent second row reading "•••••••••• saved", which is a
// full line of vertical space per key spent restating what it does not say: the
// dots are not the key, they are not even the right NUMBER of characters, and a
// secret is write-only here precisely so that nothing can reveal it. Six keys
// meant six such lines. The badge beside the edit button carries the same one bit
// — stored, or not — in no space at all, and the field for typing a new one
// appears below the row only while you are typing it.
//
// A NON-SECRET KEY IS DIFFERENT and keeps its value visible, inline on the same
// row. The Amazon domain is not a secret, it is a setting whose whole content is
// "www.amazon.de", and hiding that behind a badge saying "saved" would be
// withholding the answer to the only question the field asks.
//
// `label` ARRIVES WHOLE AND IS NEVER RESHAPED HERE. The three aria-labels used
// to be built out of it in code — `Add a ${label.toLowerCase()}` — which is an
// English sentence assembled from two pieces: not translatable, and not even
// right in English once IGDB arrived ("a IGDB client id"). Each frame is its own
// key now and the name goes into it unaltered.

// ---- 4. Users (§8.11, admin only) ----
//
// DELETED, not moved. This file carried a second AdminUsers component with no
// call site: a users list that could add and delete accounts and knew nothing
// about who may take whose rights away. Account.jsx's UserManagement is the
// one that renders, and the one the rules live in. Dead code that duplicates a
// live screen is worse than none — it reads as the implementation, and the
// next person to wire it up gets a page with none of the guards.

