const e=`# tippani — Bengali. The format is documented at the top of en.txt beside this
# file, and the short version for a translator is in README.md.
#
# THE STYLE SHEET IS THE LAW: docs/plans/bengali-style.md — the register (চলিত
# ভাষা, আপনি with the pronoun dropped wherever Bengali would drop it), the
# orthography (Kolkata standard) and the term table, including the decision that
# matters more than the rest: a book highlight is উদ্ধৃতি like any quote, a film line is সংলাপ, a
# standalone quote is উক্তি, all three together are উদ্ধৃতি, and টিপ্পনী is the
# brand and the practice, never a countable object. Read §2 and §3 before
# changing a word in here. The v3 pass added its own decisions at the foot of
# that file, under "v3 decisions".
#
# THIS IS NOT A TRANSLATION OF en.txt. Every line was written from what the key
# DOES — the context comment above it and the code that renders it — and many
# lines say a different sentence from the English, because that is the sentence
# a Bengali speaker would use for the same job. Where the English is a bare label
# the Bengali may say what the thing is for; where the English explains, the
# Bengali explains in Bengali order, verb last. Key order, section banners and
# the context comments above each key are en.txt's, so the two files read side
# by side.
#
# NOTHING HERE DECLARES _fallback, on purpose. Bengali is not English's
# translation and English is not Bengali's fallback of last resort; both simply
# ship in the box. A key missing from here reaches a built-in because the chain
# always ends at one, not because en has been named its parent.
#
# TWO MARKERS may live in this file, both as comments ABOVE a key, never inside a
# value — the parser ships everything after the first = to the screen:
#
#   # ?? …   the writer is not sure of this line
#   # !! …   this line is too long for its cap or for the control it sits in
#
#   grep -n '^# [?!][?!]' internal/i18n/bn.txt
#
# Both are temporary. Delete the comment when the doubt is settled or the line is
# cut; a marker left behind is a false alarm somebody has to re-check.
#
# A FEW COMMENTS START WITH "bn:". They record a decision the English side has no
# reason to make — why a type specimen stays Latin, why one Bengali word serves
# two English ones — and are the only comments in here that are not en.txt's.

# How this language is labelled in the picker, in its own words.
_name = বাংলা

# ===========================================================================
# THE LANGUAGE PICKER'S OWN WORDS.
#
# First in the file because they are the first strings a translator needs: the
# row that changes the language, and the label the picker gives their own
# file. Everything after this point is the interface itself, in the order you
# meet it — the frame, then the screens, then the help panel.
# ===========================================================================


settings.language.title = অ্যাপের ভাষা
settings.changed.count = {n}টি বদলানো
settings.rail.count.word = বদলানো
settings.changed.mark.aria = {name}: বদলানো
settings.section.reset.label = বিভাগ রিসেট
settings.section.reset.tip = {section}-এর প্রতিটি পছন্দ ডিফল্টে ফেরান
settings.section.reset.confirm.title = {section} রিসেট করবেন?
settings.section.reset.confirm.body = এই অংশের সব সেটিং আগের মতো হয়ে যাবে। অন্য অংশে কিছু বদলাবে না।
settings.section.reset.confirm.verb = রিসেট করুন
settings.reset.all.label = সেটিংস রিসেট
settings.reset.all.confirm.title = প্রতিটি বিভাগ রিসেট করবেন?
settings.reset.all.confirm.body.one = একটি পছন্দ ডিফল্টে ফিরে যাবে। আপনার সংগ্রহের কিছু বদলাবে না।
settings.reset.all.confirm.body.other = সেটিংসের সব জায়গা মিলিয়ে {count}টা সেটিং আগের মতো হয়ে যাবে। আপনার সংগ্রহে কিছু বদলাবে না।
settings.reset.all.confirm.verb = সবই রিসেট করুন

settings.section.aria = কোন সেটিংস বদলাবেন
settings.section.library.info.body = যা নেই বা দুবার আছে তা ঠিক করুন, আর মানুষ ও উৎস ফাইল গুছিয়ে রাখুন।
settings.section.reading.info.body = পড়তে পড়তে যে শব্দগুলো রেখেছেন।
settings.section.look.info.body = অ্যাপের ভাষা, হালকা না গাঢ়, উপাদান ও রং, আর ফন্ট।
settings.section.connections.info.body = Audiobookshelf, Grimmory, KOReader, আর বই ও সিনেমার তথ্য কার কাছে চাওয়া হয়।
settings.section.account.info.body = আপনার নাম, পাসওয়ার্ড, আর লগ ইন ও লগ আউট।
settings.section.updates.info.body = সার্ভারে কোন সংস্করণ চলছে, আপডেট আর লগ। শুধু অ্যাডমিন।
settings.section.admin.info.body = স্পিচ মডেল আর খোঁজের সূচি, সার্ভারের সবার জন্য। শুধু অ্যাডমিন।
settings.section.library.label = লাইব্রেরির কাজ
settings.section.reading.label = পড়া
settings.section.look.label = চেহারা ও ভাষা
settings.section.connections.label = সংযোগ
settings.section.account.label = অ্যাকাউন্ট
settings.section.updates.label = আপডেট ও লগ
settings.section.admin.label = সার্ভার অ্যাডমিন
settings.group.fix.title = ঠিক করা
settings.group.organise.title = গোছানো
settings.group.language.title = ভাষা
settings.group.colours.title = রং ও উপাদান
settings.group.lookups.title = বই ও সিনেমার খোঁজ
settings.row.missing.label = অসম্পূর্ণ তথ্য
settings.row.missing.sub = প্রচ্ছদ, তারিখ, অভিনয়শিল্পী
settings.row.duplicates.label = প্রতিলিপি
settings.row.duplicates.sub = যে রচনা দুবার রাখা হয়েছে
settings.row.checks.sub = আলগা চিহ্ন, সংশোধন, সময়, সিরিজ
settings.row.people.label = মানুষ ও চরিত্র
settings.row.files.sub = উদ্ধৃতির পেছনের ইবই আর সাবটাইটেল
settings.row.savedwords.sub = পড়ার সময় সংরক্ষণ করা শব্দ
settings.find.start = অথবা সমস্যা থেকে শুরু করুন:
settings.find.results.aria = যে সেটিংস পাওয়া গেল
settings.find.failed = খোঁজা গেল না।
settings.concern.sync.label = সিঙ্ক হচ্ছে না
settings.concern.password.label = পাসওয়ার্ড
settings.concern.fetch.label = তথ্য আসছে না
settings.concern.dark.label = ডার্ক মোড
account.reindex.sub = কোনো উদ্ধৃতি খোঁজে না পাওয়া গেলে
settings.speech.downloading = মডেলটা এখন নামছে। শেষ হওয়া পর্যন্ত অপেক্ষা করুন।
# The information dot beside that row.
settings.language.info.title = ভাষা
settings.language.info.body = ইংরেজি আর বাংলা অ্যাপেই আছে। অন্য ভাষা চাইলে data/Locales/_TEMPLATE.txt ফাইলটা fr.txt-এর মতো নামে কপি করে অনুবাদ করুন — নতুন করে বিল্ড না করেই এখানে দেখা যাবে।
# Shown under the picker when the stored language names a file that is no longer
# on disk. {code} is what was stored, {name} is the language showing instead.
settings.language.missing = {code} ভাষার ফাইলটা আর নেই — তাই {name} দেখানো হচ্ছে।
# The language chooser above the account form on the first-run screen, and under it on the sign-in screen.
onboarding.language.title = ভাষা
# One row of the picker: the language's own name, then how complete it is.
# {name} is the language's _name, {percent} is a whole number.
locale.picker.coverage = {name} · {percent}%
# The accessible name of the picker itself, on both screens.
locale.picker.aria = ভাষা বাছুন
# Two languages whose files claim the same _name: the code tells them apart.
# Never a refusal — see localeCatalogue.
locale.picker.disambiguate = {name} ({code})
# The pseudo-locale's row in the picker. It is not a translation: it transforms
# every string that came from a locale file, so any English still hardcoded in
# the source stands out on screen untransformed.
locale.pseudo.name = সিউডো


# ===========================================================================
# THE FRAME — the shell, Settings, and the shared primitive layer every screen
# borrows from.
#
# Sources: App.jsx routes.js keys.js ui.jsx works.jsx Settings.jsx theme.js
# fonts.js secret.js languages.jsx gestures.jsx api.js undo.jsx flow.jsx.
#
# EVERYTHING IS IN HERE NOW. This paragraph used to name the eight files that
# were still English at their call sites — Account, ImportPage, StagingPage,
# BinPage, MetadataPage, ReverifyReview, CoverPicker, people — plus nine cards
# inside Settings.jsx. All of them landed, and the screens they render are in
# whichever language the reader chose.
#
# WHAT KEEPS IT THAT WAY is test/dom/screens-i18n.test.jsx rather than this
# comment. It mounts every screen App can route to under the pseudo-locale, where
# a string that came through the resolver comes back bracketed and accented, and
# fails on any readable plain-ASCII text — in a rendered attribute as well as in
# the page. A new screen is gated the day it joins test/screens.js, and a literal
# left in the JSX is a red test rather than a paragraph somebody has to remember
# to update.
#
# FOUR THINGS ARE KEYED HERE THAT NO TRANSLATOR SHOULD TOUCH, each carrying the
# same value in every language: shell.wordmark.label (a logotype),
# settings.type.size.format ({n}px, a unit beside a Western digit),
# settings.credits.sep.*.symbol (the characters the credit splitter matches) and
# settings.updates.version.dev. They go through the resolver so the gate above
# can see them; the alternative was a list of exemptions inside the gate, which
# is where the next untokenised screen would have hidden.
#
# THE common.*, nav.*, unit.* AND vocab.* NAMESPACES ARE SHARED. A screen that
# names a column, a countable noun or a shared verb points here rather than
# keying its own copy of the word, which is what keeps the add form, the bulk
# editor, the table head and the export heading spelling it the same way.
# ===========================================================================

# ---------------------------------------------------------------------------
# nav.* — routes.js. The tab names, the phone bar's screen-reader names, and the
# four Settings → Features rows.
#
# One tab has ONE name: four hand-maintained lists in routes.js, help.jsx's
# section titles, the Settings Features card and the bin's back link all point
# here rather than each holding their own copy of the word.
# ---------------------------------------------------------------------------

nav.tab.home.label = হোম
nav.tab.library.label = গ্রন্থাগার
# The films / shows / games section. Its URL is /catalogue.
nav.tab.movies.label = ক্যাটালগ
nav.tab.quotes.label = উক্তি
nav.tab.anthologies.label = সংকলন
nav.tab.tags.label = ট্যাগ
nav.tab.metadata.label = মেটাডেটা
nav.tab.settings.label = সেটিংস
nav.tab.search.label = খোঁজ

# The floating phone nav is icon-only, so each row's name is read aloud rather
# than shown.
nav.bottom.home.aria = হোমে যান, আজকের অনুশীলনে

# The info-dot body under each switch in Settings → Features, saying what the
# section you are about to hide actually holds.
nav.section.library.what = বই, আর বই থেকে তুলে রাখা উদ্ধৃতিগুলো।
nav.section.movies.what = সিনেমা, শো আর গেম — আর সেখান থেকে তুলে রাখা সংলাপ।
nav.section.quotes.what = ভাষণ, চিঠি, প্রবাদ — যে কথার পিছনে কোনও বই বা সিনেমা নেই।
nav.section.anthologies.what = পড়ার ক্রমে সাজানো উদ্ধৃতি, ফাঁকে ফাঁকে নিজের কথা।

# ---------------------------------------------------------------------------
# vocab.* — the word lists that are not sentences. theme.js, fonts.js,
# languages.jsx, credits.jsx, gestures.jsx, ui.jsx's source badges.
# ---------------------------------------------------------------------------

# --- vocab.category.* — what a highlight colour slot is CALLED when the reader
# has not renamed it (Settings → Colours, the colour filters, the Stats
# breakdown). NOT stored: an untouched account holds no name at all, so these are
# presentation and translating them files nothing differently.
# Slot 1, where a quote lands when nobody picked a colour.
# bn: সাধারণ rather than ডিফল্ট — beside five Bengali category names, the loan
# read as the odd one out, and "the ordinary slot" is what this one is.
vocab.category.unset.label = সাধারণ
vocab.category.blue.label = তথ্য
vocab.category.pink.label = দ্বিমত
vocab.category.orange.label = প্রেরণা
vocab.category.green.label = মজার
vocab.category.purple.label = মেটা

# --- vocab.swatch.* — the sixteen colours the category picker offers, as a
# tooltip and an accessible name on each swatch. Colour words, nothing else.
vocab.swatch.sun.label = রোদ
vocab.swatch.amber.label = কমলা
vocab.swatch.rose.label = গোলাপি
vocab.swatch.blush.label = পেঁয়াজি
vocab.swatch.crimson.label = লাল
vocab.swatch.mauve.label = ফিকে বেগুনি
vocab.swatch.violet.label = বেগুনি
vocab.swatch.periwinkle.label = অপরাজিতা
vocab.swatch.sky.label = আকাশি
vocab.swatch.teal.label = ময়ূরকণ্ঠী
vocab.swatch.mint.label = পুদিনা
vocab.swatch.jade.label = পান্না
vocab.swatch.leaf.label = কচি পাতা
vocab.swatch.moss.label = শ্যাওলা
vocab.swatch.clay.label = মেটে
vocab.swatch.stone.label = পাথর

# --- vocab.accent.* — the four app accent colours, named inside a sentence in
# Settings → Theme, capitalised in English as the ground names beside them are.
vocab.accent.terracotta.label = পোড়ামাটি
vocab.accent.ochre.label = গেরুয়া
vocab.accent.olive.label = জলপাই
vocab.accent.slate.label = স্লেট

# --- vocab.font-role.* — the six jobs type does in this app, in Settings → Type.
# \`.sample\` is the specimen line, set in the face being offered, so it must be
# text this role would actually carry — not a translation of the English one.
# bn: The display, ui and hand faces are Latin-only; Bengali text in those roles
# falls through to the Bengali face (fonts.js, "the Indic faces sit inside the
# Latin stacks"). So each .what says which script the role governs, and the
# specimens for those three stay Latin — a Bengali specimen would render in the
# Bengali face and show the reader nothing about the face they are choosing.
vocab.font-role.display.label = সব ভাষা
vocab.font-role.display.aria = সব ভাষার উদ্ধৃতি
vocab.font-role.display.what = ভাষা নিজে আলাদা কিছু না বললে উদ্ধৃতি এই হরফেই লেখা হয়।
vocab.font-role.display.sample = It is a truth universally acknowledged
vocab.font-role.ui.label = ইন্টারফেস
vocab.font-role.ui.what = বোতাম, ঘর, যা যা ট্যাপ করেন — তার রোমান হরফ, আর সংখ্যা, ISBN, TMDB id-এর মতো অংশগুলো।
vocab.font-role.ui.sample = Add to quiz · Move to board · Fill gaps
vocab.font-role.mono.label = লেবেল
vocab.font-role.mono.what = ছোট হরফের লাইনগুলো — অধ্যায়-পৃষ্ঠার ঠিকানা, তারিখ, গোনাগুনতি।
# Small caps and figures, which is what this role is for. Keep it that shape.
# bn: Mixed on purpose: this is exactly what the role draws in a Bengali
# interface, and the digits are the part that changes with the face.
vocab.font-role.mono.sample = অধ্যা. 12 · পৃ. 288 · 3 উদ্ধৃতি
vocab.font-role.hand.label = নোট
vocab.font-role.hand.what = মার্জিনে লেখা আপনার নোট, আর রাউন্ড শেষের স্কোর — রোমান হরফে যেটুকু।
vocab.font-role.hand.sample = the bit about the garden
vocab.font-role.bengali.label = বাংলা
vocab.font-role.bengali.what = ইন্টারফেস যেখানেই বাংলা হরফ আঁকে — শিরোনাম, লেবেল, নাম।
# Already Bengali on the English side, and it has to stay Bengali: it is the
# specimen for the Bengali face.
vocab.font-role.bengali.sample = যে জীবন ফড়িঙের দোয়েলের
vocab.font-role.devanagari.label = দেবনাগরী
vocab.font-role.devanagari.what = ইন্টারফেস যেখানেই দেবনাগরী হরফ আঁকে — হিন্দি, মরাঠি, সংস্কৃত।
# Already Devanagari on the English side, for the same reason.
vocab.font-role.devanagari.sample = जो बीत गई सो बात गई

vocab.face.system-serif.name = System serif
vocab.face.system-sans.name = System sans
vocab.face.system-mono.name = System mono
vocab.face.system-hand.name = System hand
vocab.face.system-script.name = System script
vocab.face.system.note = সঙ্গে যেটা আসে
vocab.face.noto-serif-bengali.name = Noto Serif Bengali
vocab.face.noto-serif-bengali.note = সঙ্গে যেটা আসে
# A face the reader uploaded themselves, in the same slot as a bundled one's note.
vocab.face.upload.note = নিজের আপলোড

# --- vocab.font-style.* — the modifiers offered per role in Settings → Type.
vocab.font-style.bold.label = বোল্ড
vocab.font-style.italic.label = ইটালিক
vocab.font-style.smallcaps.label = স্মল ক্যাপস
vocab.font-style.allcaps.label = অল ক্যাপস
# \`font-variant-numeric: tabular-nums\` — figures that line up in a column.
vocab.font-style.figures.label = সারিবদ্ধ সংখ্যা


# ---------------------------------------------------------------------------
# common.action.* — THE SHARED VERBS. One key per act, however many objects it
# is performed on: 24 copies of "could not save" is 24 chances for a translator
# to phrase one failure three ways, and the same is true of every verb here.
# \`.busy\` is the transient state of the same button.
# ---------------------------------------------------------------------------

common.action.save.label = সেভ
common.action.save.busy = সেভ হচ্ছে…
# The pencil on a row whose name is already on screen. {field} is that name,
# lower-cased by the caller.
common.action.save.field.aria = {field} সেভ করুন
common.action.cancel.label = বাতিল
common.action.confirm.label = নিশ্চিত করুন
common.confirm.undoable.tag = ফেরানো যাবে
common.confirm.final.tag = ফেরানো যাবে না
common.confirm.undoable.note = পরের বার্তায় “আনডু” চাপুন।
common.confirm.final.note = এটার কোনও আনডু নেই।
common.action.delete.label = মুছুন
common.action.close.label = বন্ধ করুন
# The × on a window that sits over the screen. {name} is the word above — Close,
# or whatever the caller renamed it to.
common.action.close.window.tip = এই উইন্ডো {name}
common.action.done.label = হয়ে গেছে
common.action.add.label = যোগ করুন
common.action.edit.label = এডিট
common.action.edit.field.aria = {field} এডিট করুন
common.action.copy.label = কপি
common.action.share.label = শেয়ার
common.action.export.label = এক্সপোর্ট
common.action.print.label = প্রিন্ট
common.action.restore.label = ফিরিয়ে আনুন
common.action.apply.label = বসান
common.action.apply.busy = বসানো হচ্ছে…
common.action.undo.label = আনডু
common.action.remove.label = সরান
# The × on a tag pill, a cover candidate, a device row, a search chip. {name} is
# whatever is being taken out, so the sentence is the same in all four places.
common.action.remove.aria = {name} সরান
common.action.reload.label = রিলোড করুন
common.action.upload.busy = আপলোড হচ্ছে…
common.action.load.busy = লোড হচ্ছে…
common.action.show.label = দেখান
common.action.hide.label = লুকান
common.action.show-less.label = কম দেখান
common.action.got-it.label = বুঝেছি
# The favourite toggle says what PRESSING it will do, not what the state is.
common.action.favourite.on.label = প্রিয়তে রাখুন
common.action.favourite.off.label = প্রিয় থেকে সরান

# Tooltips on a table row's action cell. {noun} is what the row holds.
common.action.copy.row.tip = এই {noun} কপি করুন
common.action.share.row.tip = এই {noun} শেয়ার করুন
common.action.edit.row.tip = এই {noun} এডিট করুন
common.action.delete.row.tip = এই {noun} মুছুন

# ---------------------------------------------------------------------------
# common.* — the shared component chrome from ui.jsx and works.jsx.
# ---------------------------------------------------------------------------

# The accent strip above a selectable list. {n} is how many are ticked.
common.selection.count.one = {n}টা বাছা হয়েছে
common.selection.count.other = {n}টা বাছা হয়েছে
common.selection.clear.aria = বাছাই তুলে দিন

# --- the calendar. Three-letter month abbreviations, because they sit in a
# 3-column grid and in a one-line date; a language with no short form should use
# whatever fits that grid.
common.month.jan.label = জানু
common.month.feb.label = ফেব
common.month.mar.label = মার্চ
common.month.apr.label = এপ্রি
common.month.may.label = মে
common.month.jun.label = জুন
common.month.jul.label = জুলা
common.month.aug.label = আগ
common.month.sep.label = সেপ
common.month.oct.label = অক্টো
common.month.nov.label = নভে
common.month.dec.label = ডিসে
common.month.jan.long = জানুয়ারি
common.month.feb.long = ফেব্রুয়ারি
common.month.mar.long = মার্চ
common.month.apr.long = এপ্রিল
common.month.may.long = মে
common.month.jun.long = জুন
common.month.jul.long = জুলাই
common.month.aug.long = আগস্ট
common.month.sep.long = সেপ্টেম্বর
common.month.oct.long = অক্টোবর
common.month.nov.long = নভেম্বর
common.month.dec.long = ডিসেম্বর
# A stored partial date, read back at the precision it was kept at.
common.date.month-year.label = {month} {year}
common.date.full.label = {day} {month} {year}
common.date.picker.aria = তারিখ বাছুন
common.date.picker.day.label = দিন
common.date.picker.month.label = মাস
common.date.picker.century.label = শতক
common.date.picker.decade.label = দশক
common.date.picker.year.label = বছর
common.date.picker.no-day.label = দিন নেই
common.date.picker.no-month.label = মাস নেই
common.date.picker.use.label = {date} বসান
# The heading of the year / month grid is also the way back up a level.
# The button that STOPS at a coarser precision — the whole point of a partial date.
common.date.pick.tip = তারিখ বাছুন
# {field} is the name of the field being filled in.
common.date.pick.aria = {field} বাছুন
common.date.pick.field.fallback = তারিখ
# The three shapes a date may be typed in. The letters are a format, not words:
# use whichever letters stand for year, month and day in the reader's language,
# and keep the punctuation and the count of them.
common.field.date.placeholder = YYYY, MM/YYYY, DD/MM/YYYY
common.field.date.full.placeholder = DD/MM/YYYY
common.field.year.info.title = সাল কীভাবে লিখবেন
common.field.date.info.title = তারিখ কীভাবে লিখবেন
common.field.date.help.year = সালটা লিখুন, যেমন 1890।
common.field.date.help.date = সাল (1890), মাস-সাল (03/1890), বা পুরো তারিখ লিখুন, দিন আগে (04/03/1890)।
common.field.date.help.full = পুরো তারিখ লিখুন, দিন আগে: 04/03/1890।
common.field.date.help.bce = খ্রিস্টপূর্ব হলে “খ্রি.পূ.” চাপুন।
common.field.date.help.circa = আনুমানিক হলে “আনুমানিক” চাপুন।
common.field.date.help.picker = অথবা চাকা ঘুরিয়ে বেছে নিন।
common.field.date.era.aria = অব্দ
common.field.date.ce.label = খ্রিস্টাব্দ
common.field.date.bce.label = খ্রি.পূ.
common.field.date.circa.label = আনুমানিক
common.field.date.kept = যেমন লেখা ছিল তেমনই আছে: {value}
common.field.date.kept.clear = মুছুন
common.field.year.placeholder = যেমন 1920

# --- shelf states. ONE CONCEPT, TWO WORDS: a book is read and a film is
# watched, so every state carries both. A game adds a third and is spelled out
# on both sides because a game only ever lives on the catalogue side.
common.shelf.wishlist.book.label = উইশলিস্ট
common.shelf.wishlist.film.label = উইশলিস্ট
common.shelf.reading.book.label = পড়া চলছে
common.shelf.reading.film.label = দেখা চলছে
common.shelf.playing.book.label = খেলা চলছে
common.shelf.playing.film.label = খেলা চলছে
common.shelf.paused.book.label = থেমে আছে
common.shelf.paused.film.label = থেমে আছে
common.shelf.abandoned.book.label = ছেড়ে দেওয়া
common.shelf.abandoned.film.label = ছেড়ে দেওয়া
common.shelf.completed.book.label = শেষ
common.shelf.completed.film.label = শেষ
# The colour bar under a cover, read aloud. {name} is the shelf state above.
common.shelf.progress.label = {name} — {percent}%
# The badge on the artwork of something you are in the middle of. A game is
# played, and only ever lives on the catalogue side.
common.reading-badge.book.aria = এখন পড়ছেন
common.reading-badge.film.aria = এখন দেখছেন
common.reading-badge.game.aria = এখন খেলছেন
# The ♥ in the corner of a favourited cover. Not a button — the card is.
common.favourite.badge.aria = প্রিয়

# --- the fold on a long description or a long quote.
common.clamp.description.more.tip = গোটা বিবরণ দেখান
common.clamp.text.more.tip = পুরো লেখাটা দেখান

# --- shared field chrome.
common.field.token.placeholder = যোগ করুন…
common.field.select.placeholder = বাছুন…
# One line at the foot of every screen the web strip cut something from.
shell.fullfeatures.note = অ্যান্ড্রয়েড অ্যাপ ও ডেস্কটপ অ্যাপে সব সুবিধাই আছে।
# A typeable Select: the box at the top of the panel, and the line it shows
# when the typing matches nothing.
common.field.filter.placeholder = লিখে খুঁজুন
common.field.filter.none = কিছু মিলল না
# What a row with nothing in it says, in the inline editors on a work's page.
common.field.inline.placeholder = দেওয়া নেই
common.field.colour.label = রং
# The provenance mark on a field's row, when it can be pressed: it opens what
# each source has for that one field. See fieldOffers.jsx.
common.field.source.open.tip = এই ফিল্ড নিয়ে কে কী বলছে দেখুন

# --- the pop-up form frame.
common.form.close.tip = সেভ না করেই বন্ধ করুন
common.panel.back.aria = {title}-এ ফিরে যান

# --- the information dot.
common.info.default.title = এটা কী
# Announced by the dot itself; the popover carries the payload.
common.info.dot.aria = আরও জানুন: {name}

# --- key caps. The joining word between two keys of a chord ("G then L").
common.kbd.then.label = তারপর

# --- help, from any screen.
common.help.sheet.title = সাহায্য
common.help.rail.aria = সাহায্যের বিভাগ
# The fold on a help row, over the .more half of every entry that has one. One
# word, lower case, because it sits under the sentence it continues.
common.help.more.label = আরও
# {name} is the screen you are standing on.
common.help.button.tip = এই স্ক্রিনে কী কী আছে — {name}
common.help.button.aria = সাহায্য: {name}

# --- the memory status dot on every quote. The dot names the state and the ONE
# number that matters: how long it keeps, or that it is already owed a look.
common.status.remembered.label = মনে আছে
common.status.forgetting.label = ভুলছেন
common.status.probably-forgotten.label = সম্ভবত ভুলে গেছেন
common.status.unseen.label = এখনও অনুশীলনে ওঠেনি
# {name} is the state above, {detail} the clause after it.
common.status.tip = {name} · {detail}
common.status.new.detail = এই সপ্তাহে যোগ হয়েছে
common.status.due.detail = এখনই দেখে নেওয়ার পালা
# {span} is a compact duration from common.half-life.* below.
common.status.half-life.detail = অর্ধায়ু {span}
# A memory half-life, written as compactly as a locator: these sit in a tooltip
# and in the Stats memory card, and the unit is a single letter on purpose.
common.half-life.hours.label = {n}h
common.half-life.days.label = {n}d
common.half-life.weeks.label = {n}w
common.half-life.months.label = {n}mo

# --- the recall panel behind that dot. THE OWNER'S: "when i click on the spaced
# repetition icon in the quote cards, it should show a popup for the halflife
# status, and recall history". NOT an infodot, on the same instruction — "this is
# not an infodot, btw, so will not be restricted by the budget" — so none of this
# answers to help-budget's caps.
common.recall.title = স্মৃতি
common.recall.half-life.label = অর্ধায়ু
common.recall.due.label = পরের বার
# A quote kept out of the quiz has no next review to name, and "in 12 days" would
# be a promise nothing is going to keep.
common.recall.due.excluded = অনুশীলনীর বাইরে
common.recall.reviews.label = দেখা হয়েছে
common.recall.lapses.label = ভুল হয়েছে
common.recall.history.label = আগের উত্তরগুলো
# When the log is longer than the panel shows. {n} of {total} answers.
common.recall.history.window = মোট {total}টির শেষ {n}টি
common.recall.history.none = এখনও জিজ্ঞেস করা হয়নি
# The three answers in the past tense, because this column is a record rather
# than a button — the quiz's own words for them are quiz.grade.*.
common.recall.result.got.label = পেরেছি
common.recall.result.forgot.label = ভুলে গেছি
common.recall.result.skip.label = বাদ দিয়েছি
# Which deck the answer came from, short enough for a column.
common.recall.mode.daily.label = অনুশীলনী
common.recall.mode.practice.label = ঝালাই
# STANDS WHERE THE HALF-LIFE WOULD, on an answer that moved nothing: practice
# with counting off, or a skip. Printing the number that still stood would say
# the answer produced it.
common.recall.uncounted.label = বদলায়নি
# Once, under a history that holds one of those.
common.recall.uncounted.note = এগুলো রাখা থাকে, তবে এই উত্তরগুলোয় অর্ধায়ু বদলায় না।

# --- the struck flash card on a row the quiz will not draw. {kind} is the word
# for the work it hangs off — book, film, show.
# bn: সমেত attaches to a bare hole; {kind}-এর সঙ্গে would need a marker the frame cannot see.
common.quiz-skip.with-work.label = {kind} সমেত অনুশীলনীতে নেই
common.quiz-skip.alone.label = অনুশীলনীতে নেই

# --- covers and posters.
common.cover.alt = কভার: {title}
common.cover.lightbox.untitled.aria = কভার
common.cover.zoom.tip = কভারটা পুরো স্ক্রিনে দেখুন
common.cover.zoom.aria = পুরো স্ক্রিনে কভার দেখুন: {title}
common.cover.zoom.untitled.aria = পুরো স্ক্রিনে কভার দেখুন
# The word printed across a striped placeholder where artwork would be. It sits
# in a narrow fixed slot in small caps, so shorter is better than accurate.
common.badge.cover = কভার
common.badge.poster = পোস্টার
common.badge.none = নেই
# The perforated edge of the film-strip decoration. BRANDING — DO NOT TRANSLATE.
common.filmstrip.edge.label = TIPPANI · SAFETY FILM

# The wordmark — the logotype, drawn three times in the shell (the login screen,
# the drawer header and the top bar). BRANDING, LIKE THE FILM-STRIP EDGE ABOVE:
# the same value in every language.
#
# THE APP'S NAME AND THE APP'S LOGOTYPE ARE TWO THINGS, and this key is only the
# second. Bengali calls the app টিপ্পনী and says so in its own prose — see
# shell.onboarding.title and shell.drawer.tagline.label — but a logotype is a
# drawn mark set in one face at one size, and changing its script is a branding
# decision rather than a translation. It goes through the resolver anyway so that
# the pseudo-locale can see it, and so a language that DOES want its own mark has
# somewhere to say so.
# bn: The wordmark is a drawn mark, not copy. Bengali calls the app টিপ্পনী in its
# own prose (shell.onboarding.title, shell.drawer.tagline.label); the logotype
# keeps its script because changing that is a branding decision, not a translation.
shell.wordmark.label = tippani

# The four credit separators, as the chip DRAWS them. These are the characters the
# splitter actually matches, so translating one would name a separator nothing
# splits on: an author line reads "Gaiman & Pratchett" or "Gaiman and Pratchett"
# in English whatever language the interface is in. The screen-reader names beside
# them (settings.credits.sep.*.aria) ARE copy and are translated.
settings.credits.sep.comma.symbol = ,
settings.credits.sep.semicolon.symbol = ;
settings.credits.sep.amp.symbol = &
settings.credits.sep.and.symbol = “and”
# What the Updates card shows for a build with no version stamped on it. A version
# identifier, per §8 — never translated, and not a word about anything.
settings.updates.version.dev = dev
settings.updates.version.now = আপনি {v}-এ আছেন

# --- the tiles / list / table switch.
common.view.toggle.aria = ভিউ
common.view.tiles.label = টাইল
common.view.table.label = টেবিল

# --- tables and filter rows.
common.table.sort.tip = এই কলাম ধরে সাজান
common.filters.label = ফিল্টার
common.filters.reset.label = ফিল্টার তুলে দিন
common.sheet.close.tip = এই প্যানেল বন্ধ করুন
common.more.aria = আরও অপশন
common.progress.aria = কতদূর

# --- how a year is written. FOUR MESSAGES rather than a prefix and a suffix,
# because "c." and "BCE" may need to sit on the other side of the number.
common.year.ce.label = {year}
common.year.bce.label = খ্রি.পূ. {year}
common.year.circa.ce.label = আনু. {year}
common.year.circa.bce.label = আনু. খ্রি.পূ. {year}

# --- the colour a quote is filed under.
common.colour.pick.tip = {name} বাছুন
common.colour.current.tip = রং: {name}
common.colour.pick.empty.tip = একটা রং বাছুন

# --- where a metadata row came from.
common.source.detail.tip = {name} · {detail}
common.source.aria = সূত্র: {name}
common.source.state.tip = {name} — {state}

# The mark a proverb board wears in place of a face. {name} is the language.
common.language-mark.aria = {name} ভাষায়

# ---------------------------------------------------------------------------
# vocab.source.* — the metadata suppliers. PROPER NOUNS: DO NOT TRANSLATE.
# Transliterating into the reader's script is fine; renaming is not.
# ---------------------------------------------------------------------------
# TWO PRODUCTS OF ONE COMPANY — see en.txt. Both are Latin brand names and stay so.
vocab.source.google.label = Google Books
vocab.source.google-images.label = Google Images
vocab.source.openlibrary.label = Open Library
vocab.source.wikipedia.label = Wikipedia
vocab.source.wikimedia.label = Wikimedia
vocab.source.fandom.label = Fandom
vocab.source.letterboxd.label = Letterboxd

# The floor under IGDB for games rather than a second opinion, so it is named.
vocab.source.wikidata.label = Wikidata

vocab.source.amazon.label = Amazon
vocab.source.tmdb.label = TMDB
vocab.source.tvdb.label = TheTVDB
# What a row whose supplier the app does not recognise is called.
vocab.source.manual.label = আপনি
vocab.source.import.label = ইমপোর্ট করা
# The book's own EPUB, when one is attached: what the file says about its edition.
vocab.source.epub.label = বইয়ের ফাইল
# What a row whose supplier the app does not recognise is called.
vocab.source.unknown.label = অজানা সূত্র

# ---------------------------------------------------------------------------
# shell.* — the frame rather than a screen: App.jsx's login box, first run,
# the drawer, both top bars, the update banner, the profile panel.
# ---------------------------------------------------------------------------

# The panel a crashed screen is replaced by. The rest of the app keeps working.
shell.error.boundary.title = এই স্ক্রিনে কিছু একটা গোলমাল হয়েছে
shell.error.boundary.body = বাকি অ্যাপটা ঠিকই চলছে।
# The same line when the crashed area has a name. {name} is that name.
shell.error.boundary.named.body = {name} — বাকি অ্যাপটা ঠিকই চলছে।


# ---------------------------------------------------------------------------
# unit.* — EVERY COUNTABLE NOUN'S FORMS, and nothing else. The only namespace
# whose values are word-forms rather than sentences.
#
# A value here goes AFTER A NUMERAL, which is the whole reason the namespace
# exists: in Bengali a noun after a numeral usually takes no plural marker at all
# ("৩ বই"), while a bare heading wants the plural or a classifier — so a
# heading uses <screen>.section.<noun>.title and never one of these.
#
# The sentence that holds one is common.count.phrase ({n} {noun}); resolve the
# noun first with t('unit.book', {count: n}), then the sentence.
# ---------------------------------------------------------------------------

unit.book.one = বই
unit.book.other = বই
# A film, show or game as a row of the catalogue — "title" is what the three have
# in common, and it is what the bulk bar and the wishlist folder count in.
unit.title.one = টাইটেল
unit.title.other = টাইটেল
unit.film.one = সিনেমা
unit.film.other = সিনেমা
unit.show.one = শো
unit.show.other = শো
unit.quote.one = উদ্ধৃতি
unit.quote.other = উদ্ধৃতি
# A quote saved against a film or show. The stored kind is 'dialogue' and the
# WORD is "film line" — this pair composes the bulk toasts, and the typed delete
# phrase the Go server checks is built from the English of it, not from here.
# bn: One word serves both "film line" and "dialogue" — সংলাপ is what a Bengali
# calls a line from a film, and it fits every slot the two English words split.
unit.dialogue.one = সংলাপ
unit.dialogue.other = সংলাপ
unit.entry.one = এন্ট্রি
unit.entry.other = এন্ট্রি
unit.anthology.one = সংকলন
unit.anthology.other = সংকলন
unit.board.one = বোর্ড
unit.board.other = বোর্ড
unit.sticker.one = স্টিকার
unit.sticker.other = স্টিকার
unit.item.one = জিনিস
unit.item.other = জিনিস
unit.work.one = উৎস
unit.work.other = উৎস
unit.character.one = চরিত্র
unit.character.other = চরিত্র
work.people.more.one = আরও {n} জন
work.people.more.other = আরও {n} জন
unit.issue.one = সমস্যা
unit.issue.other = সমস্যা
unit.actor.one = অভিনেতা
unit.actor.other = অভিনেতা
# A row of a table, which is what a table's action cell calls the thing it acts on
# when its caller did not name it.
unit.row.one = সারি
unit.row.other = সারি

# The sentence that puts a number in front of one of the words above. ALSO
# EMITTED BY GROUP C (bulkOps.jsx composes it) — same key, same value.
common.count.phrase = {n} {noun}
# A count a filter has narrowed: "7 of 29 books".
common.count.of = {total}-এর মধ্যে {shown}

# ---------------------------------------------------------------------------
# common.* continued — works.jsx: the shelf, the read log, the shared filter
# toolbar, the work tile and its delete confirm.
# ---------------------------------------------------------------------------

# --- the primary credit, whose column is one but whose word depends on the
# medium: a film has a director, a show a creator, a game a studio.
common.field.director.label = পরিচালক
common.field.creator.label = নির্মাতা
common.field.studio.label = স্টুডিও
# The same three as a small-caps badge on a card, in a narrow fixed slot.
common.badge.director = পরি.
common.badge.created-by = নির্মাতা
common.badge.studio = স্টুডিও

# --- the bucket a "group by" view puts the rows with nothing to group on.
common.group.no-series.label = সিরিজ নেই
common.group.no-genre.label = ঘরানা নেই
common.group.unknown-year.label = সাল জানা নেই
common.group.unknown-credit.label = জানা নেই
common.group.none.label = নেই
# A decade heading: 1920 becomes "1920s".
common.group.decade.label = {year}-র দশক
# The tooltip on a group heading that names a person.
common.person.open.tip = এঁর খুঁটিনাটি দেখুন
common.person.details.tip = {name} — খুঁটিনাটি

# --- the in-progress cap. Starting one more than the shelf holds asks first.
# {verb} is the in-progress word for the medium — reading, watching, playing.
# bn: {verb} arrives as the shelf chip's own words (পড়া চলছে / দেখা চলছে), so the
# frame reads "ইতিমধ্যেই 3টা পড়া চলছে" — a full Bengali sentence.
common.work.cap.confirm.title = ইতিমধ্যেই {n}টা {verb}
common.work.cap.confirm.action.label = তবু শুরু করুন
common.work.cap.confirm.body = তাকে একসঙ্গে {n}টা {noun} থাকে। নিচের একটা শেষ করুন — আজকের তারিখে শেষ বলে চিহ্নিত হবে, তারিখটা পরে তার পাতায় ঠিক করে নিতে পারেন — নয়তো এটাও শুরু করে দিন, তাক একটু বেশি ভরুক।
# The date prompt a shelf transition opens.
common.work.shelf-date.hint = যতটা ঠিকঠাক জানেন ততটাই — শুধু সাল দিলেও চলে।

# --- where you are in a work, in the units it is actually counted in. These sit
# in a narrow mono slot: E for episode, S for season, p. for page.
common.position.episode.label = E{a}
common.position.episode-season.label = {a} · S{b}
common.position.page.label = পৃ. {a}/{b}


common.field.started.label = শুরু
common.field.finished.label = শেষ
common.field.outcome.label = কী হল
# --- the shelf chip on a work's page.
# What the chip says when the work has no shelf state yet.
# THE QUESTION A DISMISSAL ASKS when there is something to lose. Every way out
# of a panel used to be unconditional — the ✕, the scrim, Escape, the back
# gesture — so three rows opened and typed into went to one click outside it.
# Counted, because "three fields" is a different decision from "one".
common.unsaved.title = না সেভ করেই বেরোবেন?
common.unsaved.prose.one = একটা ঘরে এমন বদল আছে যা সেভ করা হয়নি। এখন বেরোলে সেটা মুছে যাবে।
common.unsaved.prose.other = {n}টা ঘরে এমন বদল আছে যা সেভ করা হয়নি। এখন বেরোলে সেগুলো মুছে যাবে।
common.unsaved.discard.label = বাদ দিন

# --- the shelf chip on a work's page.
# What the chip says when the work has no shelf state yet.
common.shelf.shelve.label = তাকে তুলুন
common.shelf.wishlist.tip = উইশলিস্টে কেন
common.shelf.wishlist.explainer.prose = এখান থেকে এখনো কোনো উদ্ধৃতি নেই, তাই ইচ্ছে-তালিকায় আছে। উদ্ধৃতি যোগ করলেই নিজে থেকে সরে যাবে। নিচে কোনো তাকে রাখা আলাদা ব্যাপার।
common.shelf.change.tip = তাকের অবস্থা বদলান

# --- the shelf transitions, named by what pressing one will DO. The word follows
# the medium: a book is read, a film watched, a game played.
common.shelf.move.playing.again.label = আবার খেলুন
common.shelf.move.playing.resume.label = খেলা চালিয়ে যান
common.shelf.move.playing.start.label = খেলা শুরু
common.shelf.move.reading.again.book.label = আবার পড়ুন
common.shelf.move.reading.again.film.label = আবার দেখুন
common.shelf.move.reading.resume.book.label = আবার হাতে নিন
common.shelf.move.reading.resume.film.label = দেখা চালিয়ে যান
common.shelf.move.reading.start.book.label = পড়া শুরু
common.shelf.move.reading.start.film.label = দেখা শুরু
common.shelf.move.paused.label = থামিয়ে রাখুন
common.shelf.move.abandoned.label = ছেড়ে দিন
common.shelf.move.completed.played.label = খেলা শেষ
common.shelf.move.completed.book.label = পড়া শেষ
common.shelf.move.completed.film.label = দেখা শেষ
common.shelf.move.clear.label = তাক থেকে নামিয়ে দিন

# --- the work tile.
common.poster.alt = পোস্টার: {title}
# The count under a tile. A film's rows are called "dialogues" HERE and "film
# lines" in the bulk vocabulary (unit.dialogue) — two words for one row, and the
# tile's is the one in the narrow slot.
common.work-card.count.quote.one = {n} উদ্ধৃতি
common.work-card.count.quote.other = {n} উদ্ধৃতি
common.work-card.count.dialogue.one = {n} সংলাপ
common.work-card.count.dialogue.other = {n} সংলাপ

# --- deleting one work, from its own card. ONE TAP, not a typed phrase: the
# subject is the cover you just pressed and the bin holds it for thirty days.
common.work.delete.confirm.title = {title} মুছবেন?
common.work.delete.confirm.phrase = নিশ্চিত করতে {phrase} লিখে দিন।
common.work.delete.confirm.body.one = এর {n}টা উদ্ধৃতিও সঙ্গে যাবে। দুটোই ফেরাতে পরের বার্তায় “আনডু” চাপুন।
common.work.delete.confirm.body.other = এর {n}টা উদ্ধৃতিও সঙ্গে যাবে। সব ফেরাতে পরের বার্তায় “আনডু” চাপুন।
# The same confirm for a work nothing is quoted from.
common.work.delete.confirm.body.empty = ফেরাতে পরের বার্তায় “আনডু” চাপুন।


# --- the four numbers in a work's hero. {noun} is already the plural.
common.hero.counts.empty.label = এখনও কোনও {noun} নেই
common.hero.counts.favourites.one = {n}টা প্রিয়
common.hero.counts.favourites.other = {n}টা প্রিয়
common.hero.counts.noted.label = {n}টায় নোট
common.hero.counts.tagged.label = {n}টায় ট্যাগ

common.action.back.label = ফিরে যান

# --- the shared filter toolbar. The chip carries the short word and the tooltip
# the sentence, so a chip row can lose its words on a phone and still be readable.
common.filters.favourites.label = ♥ প্রিয়
common.filters.favourites.tip = শুধু প্রিয়গুলো দেখান
common.filters.only.label = শুধু দেখান
common.filters.sort.label = সাজান
common.filters.sort.aria = সাজান
# The live count in a filter sheet's footer.
common.filters.shown.label = {n}টা দেখা যাচ্ছে
common.action.export.shown.tip = যা দেখা যাচ্ছে, এক্সপোর্ট করুন

# ---------------------------------------------------------------------------
# error.* — keyed by WHAT FAILED, never by where. "could not save" had 24 copies
# before this; one key collapses them and makes every remaining distinction a
# deliberate one.
# ---------------------------------------------------------------------------
error.save.generic = সেভ করা গেল না

# ---------------------------------------------------------------------------
# vocab.key.* — the words on a key cap. keys.js draws these; a keyboard's own
# legend is what the reader is looking at, so translate only where the platform
# does.
# ---------------------------------------------------------------------------
# The Mac modifier, and the word everywhere else. DO NOT TRANSLATE the glyph.
vocab.key.mod.mac.label = ⌘
vocab.key.mod.label = Ctrl
vocab.key.space.label = Space
vocab.key.esc.label = Esc
vocab.key.shift.label = Shift
vocab.key.alt.mac.label = ⌥
vocab.key.alt.label = Alt

# ---------------------------------------------------------------------------
# shell.shortcut.* — the keyboard registry. Nothing is listed here that does not
# work, so every one of these is a promise printed on a button and in the legend.
# ---------------------------------------------------------------------------
shell.shortcut.group.anywhere.label = সব জায়গায়
shell.shortcut.group.go-to.label = যাতায়াত
shell.shortcut.group.offer.label = পাশে যা দেওয়া হচ্ছে
shell.shortcut.search.label = খোঁজ
shell.shortcut.capture.label = উদ্ধৃতি তুলে রাখুন
shell.shortcut.go-home.label = হোমে যান
shell.shortcut.go-library.label = গ্রন্থাগারে যান
shell.shortcut.go-catalogue.label = ক্যাটালগে যান
shell.shortcut.go-quotes.label = উক্তিতে যান
shell.shortcut.go-anthologies.label = সংকলনে যান
shell.shortcut.go-metadata.label = মেটাডেটায় যান
shell.shortcut.go-profile.label = প্রোফাইল খুলুন
shell.shortcut.go-settings.label = সেটিংসে যান
shell.shortcut.offer-accept.label = যা দেওয়া হচ্ছে সেটাই নিন

# A control's tooltip with its key appended. {name} is the tooltip, {key} the cap.
common.shortcut.suffix.label = {name} · {key}

# ---------------------------------------------------------------------------
# undo, and the last-resort failure.
# ---------------------------------------------------------------------------
# The toast every delete answers with. Five words or fewer: it is one glance.
common.toast.deleted.label = মোছা হয়েছে
# And the one undo answers with, from both places that can undo — the toast's own
# button and the selection bar. ONE KEY, because it is one word about one act: the
# migration briefly had two (this and common.toast.restored) and a translator would
# have had to write it twice and been free to disagree with themselves.
common.toast.restored.label = ফিরিয়ে আনা হয়েছে
# The failure of an undo is error.undo.generic, with the other three verbs of the
# selection bar, further down. Kept as one family rather than split between here and
# there for the same reason.
# What errText says when the server sent no message and the caller named no
# failure. The last resort, and it should read as one.
error.generic = কিছু একটা গোলমাল হয়েছে
error.busy = টিপ্পনী অন্য পরিবর্তন সেভ করতে ব্যস্ত, তাই এটা শেষ করা গেল না। এক মিনিট পরে আবার চেষ্টা করুন।

# The one-word wait every screen shows while a fetch is in flight.
common.state.loading = লোড হচ্ছে…

# The round sticker a quote flows around, on a board that lets you move it.
common.sticker.move.aria = সিল সরান — টেনে নিন, বা তিরচিহ্ন কী ব্যবহার করুন
common.sticker.drag.tip = টেনে সরান

# ---------------------------------------------------------------------------
# error.validate.* for the two typed secrets. ONE MESSAGE PER SECRET rather than
# one sentence with the noun dropped into the front of it: the marker on
# "password" depends on what follows it in Bengali, which a shared sentence
# cannot express.
# ---------------------------------------------------------------------------
error.validate.password.min = পাসওয়ার্ড অন্তত {n} অক্ষরের হতে হবে
error.validate.password.max = পাসওয়ার্ড বড়জোর {n} অক্ষরের হতে পারে
error.validate.password.charset = পাসওয়ার্ডে শুধু অক্ষর, সংখ্যা আর যতিচিহ্ন চলে — অ্যাকসেন্ট-দেওয়া অক্ষর নয়
error.validate.passphrase.min = পাসফ্রেজ অন্তত {n} অক্ষরের হতে হবে
error.validate.passphrase.max = পাসফ্রেজ বড়জোর {n} অক্ষরের হতে পারে
error.validate.passphrase.charset = পাসফ্রেজে শুধু অক্ষর, সংখ্যা আর যতিচিহ্ন চলে — অ্যাকসেন্ট-দেওয়া অক্ষর নয়

# ---------------------------------------------------------------------------
# shell.* continued — App.jsx. The login box, first run, restore-before-login,
# the drawer, both top bars, the update link and the profile panel frame.
# ---------------------------------------------------------------------------

# --- the demo ribbon, on the read-only GitHub Pages build only.
# {link} is a link to the repository, whose words are the key below it.
shell.demo.ribbon.prose = ডেমো · সাজানো ডেটা, শুধু দেখার · আসলটার মতো ঝকঝকে নয় — {link}
shell.demo.ribbon.link.label = নিজের সার্ভারে চালানো অ্যাপটা আরও ঝকঝকে →
shell.demo.roadmap.link.label = রোডম্যাপ →

# --- the login form, shared by first run and every visit after it.
common.field.username.label = ইউজারনেম
common.field.username.placeholder = ইউজারনেম
common.field.password.label = পাসওয়ার্ড
common.field.password.placeholder = পাসওয়ার্ড
common.field.passphrase.label = পাসফ্রেজ
# The signup form's password box, which states the rule up front. {a} is the
# shortest allowed and {b} the longest.
shell.login.password.range.placeholder = পাসওয়ার্ড ({a}–{b} অক্ষর)
shell.login.cta.label = লগ ইন
shell.login.microcopy.prose = ঢুকতে পারছেন না? অ্যাডমিন পাসওয়ার্ড বদলে দিতে পারেন।
# Why a sign-in, or making the first account, was refused. The server answers in its own English for programs; the page
# prints these.
error.signin.wrong = ইউজারনেম বা পাসওয়ার্ড ভুল।
error.signin.too-many = অনেকবার চেষ্টা হয়ে গেছে। এক মিনিট পরে আবার চেষ্টা করুন।
error.signin.closed = একটা অ্যাকাউন্ট আগেই তৈরি হয়ে গেছে। অ্যাডমিনকে আপনার অ্যাকাউন্ট যোগ করতে বলুন।
error.signin.restoring = একটা ব্যাকআপ ফিরিয়ে আনা হচ্ছে। একটু পরে আবার চেষ্টা করুন।
error.signin.username = ইউজারনেমে ফাঁকা জায়গা থাকতে পারে না, আর সেটা বড়জোর 64 অক্ষরের হতে পারে।
error.signin.sso.link-first = আগে লগ ইন করুন, তারপর অ্যাকাউন্টটা জুড়ুন।
error.signin.sso.unreachable = সাইন-অন সার্ভিসের কাছে পৌঁছনো গেল না।
error.signin.sso.elsewhere = লগ ইন-এর সময় পেরিয়ে গেছে, অথবা সেটা অন্য ব্রাউজারে শুরু হয়েছিল। আবার চেষ্টা করুন।
error.signin.sso.expired = লগ ইন-এর সময় পেরিয়ে গেছে। আবার চেষ্টা করুন।
error.signin.sso.unverified = সাইন-অন সার্ভিসের উত্তর যাচাই করা গেল না।
error.signin.sso.refused = সাইন-অন সার্ভিস ফিরিয়ে দিয়েছে: {code}
error.signin.sso.taken = এই সাইন-অন পরিচয় আগে থেকেই অন্য একটা অ্যাকাউন্টের সঙ্গে জোড়া।
error.signin.sso.no-account = এই সাইন-অন পরিচয়ের সঙ্গে কোনও অ্যাকাউন্ট জোড়া নেই। নিজেরটা জুড়তে পাসওয়ার্ড দিয়ে লগ ইন করুন, তারপর এই ব্রাউজারেই এই সার্ভারের ঠিকানার পরে /api/auth/oidc/login?link=1 লিখে খুলুন।
error.signin.sso.failed = সিঙ্গল সাইন-অন হল না। আবার চেষ্টা করুন।
error.signin.sso.server = সার্ভারের সমস্যার জন্য সিঙ্গল সাইন-অন হল না। আবার চেষ্টা করুন।
shell.password.temporary.title = নিজের পাসওয়ার্ড বেছে নিন
shell.password.temporary.prose = যে পাসওয়ার্ডে ঢুকলেন সেটা অ্যাডমিনের দেওয়া। লাইব্রেরি খুলতে এমন একটা পাসওয়ার্ড দিন যা শুধু আপনি জানেন।
# The toast on a successful login. {name} is the account's username.
shell.login.toast.welcome = ফিরে এলেন, {name}
# What the toast calls somebody whose account has no username to read.
shell.login.reader.fallback = পাঠক
shell.login.sso.cta = {name} দিয়ে লগ ইন
shell.login.proxy.unknown = আপনার সাইন-ইন প্রক্সি আপনাকে {name} হিসেবে লগ ইন করেছে, কিন্তু Tippani-তে ওই নামের কোনো অ্যাকাউন্ট নেই। একজন অ্যাডমিনকে অ্যাকাউন্ট যোগ করতে বলুন, অথবা এখানে পাসওয়ার্ড দিয়ে লগ ইন করুন।
# The busy screen: the database door refused a request (TIP-HTTP-002, issue #40).
shell.busy.title = ব্যস্ত আছি
shell.busy.body = ডেটাবেসে কানেক্ট করার চেষ্টা চলছে
shell.busy.detail = TIP-HTTP-002
shell.busy.detail.session = TIP-AUTH-003
# A blocked button prints its reason as a sentence underneath. {reason} is one of
# the error.validate.* messages, and this key is what puts the full stop on it.
common.form.reason.sentence = {reason}।

# --- the first-run screen. The first account becomes the admin.
shell.onboarding.title = টিপ্পনীতে স্বাগত
shell.onboarding.subtitle.prose = এই প্রথম অ্যাকাউন্টটাই হবে অ্যাডমিন।
shell.onboarding.cta.label = অ্যাডমিন অ্যাকাউন্ট তৈরি করুন
shell.onboarding.microcopy.prose = প্রথম অ্যাকাউন্টটা তৈরি হয়ে গেলে এই পাতা আর দেখা যাবে না।

# --- restoring a backup INSTEAD of creating an account: the moving-to-a-new-box
# path, offered on the first-run screen.
shell.restore.title = অথবা ব্যাকআপ থেকে ফিরিয়ে আনুন
shell.restore.what.prose = ভিতরের সবকিছু ফিরে আসে — অ্যাকাউন্ট, গ্রন্থাগার, সেটিংস — তারপর সেই ব্যাকআপের ইউজারনেম-পাসওয়ার্ড দিয়েই লগ ইন করবেন।
shell.restore.source.aria = কোথা থেকে ফেরাবেন
shell.restore.source.server.label = এই সার্ভার
shell.restore.source.file.label = একটা ফাইল
# {date} is when the archive this server keeps was made, in bold.
shell.restore.server.dated.prose = {date} তারিখের আর্কাইভ।
shell.restore.server.empty.prose = এই সার্ভারের ব্যাকআপ ফোল্ডারে কিছু নেই।
shell.restore.file.aria = ফেরানোর জন্য ব্যাকআপ ফাইল বাছুন
shell.restore.file.choose.label = ব্যাকআপ ফাইল বাছুন…
shell.restore.passphrase.placeholder = আর্কাইভের পাসফ্রেজ
# The archive was sealed with one account's password. {name} is that account.
shell.restore.password.named.label = ‘{name}’ অ্যাকাউন্টের পাসওয়ার্ড
# bn: "sealed" is encryption, and এনক্রিপ্ট is the word in everyday use for it.
shell.restore.password.placeholder = যে পাসওয়ার্ডে এনক্রিপ্ট করা হয়েছিল
shell.restore.password.recoverable.prose = আর্কাইভটা এই সার্ভারেই তৈরি হয়ে থাকলে সার্ভারের নিজের রিকভারি চাবিতেই খুলবে — তখন ওই অ্যাকাউন্টের যে কোনও পাসওয়ার্ড দিলেই চলে।
shell.restore.password.era.prose = আর্কাইভ যখন তৈরি হয়, তখন ওই অ্যাকাউন্টের যে পাসওয়ার্ড ছিল, সেটা।
shell.restore.unkeyed.prose = এই আর্কাইভ 1.4.1-এর আগের, এতে কোনও চাবি নেই।
shell.restore.uploading.busy = আপলোড হচ্ছে… {percent}%
shell.restore.toast.done = ফিরিয়ে আনা হয়েছে · আবার লগ ইন করুন

# --- the two nav landmarks. The drawer already claims "Primary", so the phone's
# floating bar needs a different name or a screen reader lists two of one thing.
shell.nav.primary.aria = মূল
shell.nav.dock.aria = এই স্ক্রিনের কাজগুলো

# --- what the dock's Back key offers when it is HELD rather than pressed: the
# screens behind this one. "Go back to" rather than "Recent", because the list is
# not a history of where you have been — it is a set of destinations, and every
# row is strictly behind you.
shell.nav.back.trail.title = পেছনের স্ক্রিন

# --- the avatar chip, in both top bars and in the drawer's footer.
shell.account.chip.tip = নিজের প্রোফাইল
shell.account.chip.aria = প্রোফাইল — {name}
# The profile screen's own name. It is a route rather than a nav tab, so it has
# no strip entry — the avatar is its door.

# --- the ☰ drawer.
shell.drawer.open.tip = মেনু খুলুন
shell.drawer.open.aria = মেনু
shell.drawer.close.aria = মেনু বন্ধ করুন
# The app's name in Bengali, and what the word means. ALREADY BENGALI on the
# English side, and it stays: it is the app naming itself.
shell.drawer.tagline.label = টিপ্পনী · মার্জিনে লেখা কথা
# The Metadata row's badge when the console has nothing to fix.
shell.drawer.metadata.clear.label = সব ঠিক আছে
shell.drawer.settings.version.label = v{version}
shell.drawer.role.admin.label = অ্যাডমিন · নিজের সার্ভারে
shell.drawer.role.user.label = নিজের সার্ভারে

# --- the ＋ in both top bars, which reads the route it is standing on.
shell.add.work.label = যোগ করুন বা তুলে রাখুন
shell.add.film.label = সিনেমা বা শো যোগ করুন
shell.add.quote.label = উদ্ধৃতি তুলে রাখুন
shell.dock.sections.label = বিভাগ
shell.dock.tools.label = সরঞ্জাম
shell.sheet.grip.aria = এই শিটের মাপ বদলান
shell.totop.aria = উপরে ফিরুন
# --- Search, and its global mode (right-click on a desktop).
shell.crumbs.aria = আপনি কোথায় আছেন
shell.search.scope.thisbook = এই বই
shell.search.scope.thisfilm = এই চলচ্চিত্র
shell.search.scope.thisshow = এই শো
shell.search.scope.thisgame = এই গেম
shell.search.scope.all = সবকিছু
shell.search.scope.key = এর মধ্যে
shell.search.scope.drop.tip = বরং সবকিছুতে খুঁজুন
shell.search.hint.within = {where} খুঁজুন…
shell.search.hint.all = সবকিছু খুঁজুন…
shell.search.hint.short = খুঁজুন…
shell.search.context.leave.tip = বদলে গোটা লাইব্রেরিতে খুঁজুন
shell.search.context.leave.aria = এখন {where} খোঁজা হচ্ছে; গোটা লাইব্রেরিতে খুঁজতে চাপুন
# What each screen calls its own search, named here rather than in the screen so
# the bar and the screen cannot come to disagree about what a place is called.
shell.search.where.settings = সেটিংস
shell.search.where.works = বই আর ছবি
shell.search.where.marks = বাড়তি চিহ্ন
shell.search.where.characters = এই লাইব্রেরির চরিত্র
shell.search.where.characters.short = চরিত্র
shell.search.where.people = এই লাইব্রেরির মানুষ
shell.search.where.people.short = মানুষ
# The system logs card in Settings › Jobs takes the bar while that section is open.
# bn: "log" → লগ, the word a programmer says; খাতা stays the read log's ledger
shell.search.aria.screen = {where} খুঁজুন
shell.search.aria.all = সবকিছুতে খুঁজুন

shell.search.global.aria = সব জায়গায় খুঁজুন

# The crashed-screen panel names the screen by its route key, which is not a
# translated word — keep {name} where it lands and translate the frame.
shell.error.boundary.screen.label = {name} স্ক্রিন

# ---------------------------------------------------------------------------
# error.validate.* — what a blocked button says instead of refusing after the
# click. Each is printed as a sentence by common.form.reason.sentence.
# ---------------------------------------------------------------------------
error.validate.username-required = ইউজারনেম লিখুন
error.validate.password-required = পাসওয়ার্ড লিখুন
error.validate.backup-file-required = একটা ব্যাকআপ ফাইল বাছুন
error.validate.backup-absent = এই সার্ভারে কোনও ব্যাকআপ নেই
error.validate.archive-passphrase-required = আর্কাইভের পাসফ্রেজ লিখুন
error.validate.archive-password-required = যে পাসওয়ার্ডে এনক্রিপ্ট করা হয়েছিল, সেটা লিখুন
error.restore.failed = ফিরিয়ে আনা গেল না।
error.restore.wrong-key = এই পাসওয়ার্ড বা পাসফ্রেজে ব্যাকআপটা খুলল না।
error.restore.running = একটা ব্যাকআপ বা ফিরিয়ে আনার কাজ এখন চলছে। একটু পরে আবার চেষ্টা করুন।
error.restore.stalled = আপলোড মাঝপথে থেমে গেছে, কিছুই বদলায়নি। আবার চেষ্টা করুন।
error.restore.too-large = ব্যাকআপ ফাইলটা আপলোড করার পক্ষে খুব বড়।
error.restore.newer = এই ব্যাকআপ Tippani-র আরও নতুন সংস্করণে তৈরি। এই সার্ভার আপডেট করে তারপর ফিরিয়ে আনুন।
error.restore.damaged = ফাইলটা Tippani-র ব্যাকআপ হিসেবে পড়া গেল না। হয়তো ফাইলটা নষ্ট বা অসম্পূর্ণ।

# ---------------------------------------------------------------------------
# settings.* — Settings.jsx. The cards migrated in this pass: multi-author
# credits, colour categories, review scope, the Type panel, language marks, the
# quiz panel, Features, button labels and Appearance.
# ---------------------------------------------------------------------------

# --- multi-author credits.
settings.credits.title = একাধিক লেখকের নাম
settings.credits.split.label = যেখানে নাম ভাগ হবে
settings.credits.info.body = “Gaiman & Pratchett”-এর মতো একসঙ্গে লেখা নাম আপনার বাছা চিহ্ন ধরে আলাদা মানুষে ভাগ হয়। বইয়ে লেখা নাম যেমন আছে তেমনই থাকে। নাম “পদবি, নাম” ধাঁচে লিখলে কমা বন্ধ রাখুন।
settings.credits.chip.tip = এই চিহ্ন দেখলে নাম ভাগ হবে
settings.credits.off.prose = ভাগ করা বন্ধ — নামের লাইন যেমন আছে, এক জন মানুষ বলেই ধরা হবে




vocab.textorder.trans-only.label = শুধু অনুবাদ
vocab.textorder.trans-first.label = আগে অনুবাদ
vocab.textorder.quote-first.label = আগে উদ্ধৃতি
vocab.textorder.quote-only.label = শুধু উদ্ধৃতি







# --- Appearance.
settings.search.none = “{q}”-এর সঙ্গে কিছু মিলছে না। একটা সহজ শব্দ দিয়ে দেখুন।
settings.appearance.group.material.title = উপাদান

settings.appearance.theme.title = হালকা না গাঢ়
settings.appearance.theme.light.label = হালকা
settings.appearance.theme.dark.label = গাঢ়
settings.appearance.match.label = সিস্টেম যেমন
settings.appearance.match.aria = সিস্টেমের থিম মেনে চলুন
settings.appearance.colours.title = রং
settings.appearance.colours.light.label = দিন
settings.appearance.colours.dark.label = রাত
settings.appearance.colours.accent.label = বাঁধাই
settings.appearance.colours.light.aria = দিনের জমি — {name}
settings.appearance.colours.dark.aria = রাতের জমি — {name}
settings.appearance.colours.accent.aria = বাঁধাইয়ের রং — {name}
settings.appearance.colours.light.title = দিনের জমি
settings.appearance.colours.dark.title = রাতের জমি
settings.appearance.colours.accent.title = বাঁধাইয়ের রং
settings.appearance.colours.hide.aria = বিকল্পগুলো লুকোন

vocab.ground.cream.label = ক্রিম
vocab.ground.white.label = সাদা
vocab.ground.sepia.label = সেপিয়া
vocab.ground.grey.label = হালকা ধূসর
vocab.ground.night.label = রাত
vocab.ground.ink.label = কালি
vocab.ground.soot.label = কাজল
vocab.ground.tobacco.label = তামাক
# --- Appearance -> Material. Seven sets, each naming what four surfaces are
# made of: the desk under everything, the furniture, the page you read, the
# binding on a cover. Independent of light/dark -- every set works in both -- so
# these are PLACES, not moods. Translate each as the room it is, not word for
# word: the English is already the room's name rather than a description.
settings.material.manuscript.label = পাণ্ডুলিপি
settings.material.film-assembly.label = চলচ্চিত্রের রিল
settings.material.office.label = অফিস
settings.material.school.label = ইস্কুল
settings.material.atelier.label = তাঁতঘর
settings.material.bindery.label = বাঁধাইয়ের দোকান
settings.material.quarry.label = খাদান
settings.material.atrium.label = অলিন্দ


# --- yes / no, the two words every switch in the quiz panel uses.
vocab.yes.label = হ্যাঁ
vocab.no.label = না

# A language may keep only so many marks of its own. {name} is the language,
# {n} the allowance.


# ===========================================================================
# THE SCREENS — Home, Library, the Catalogue, Quotes, Anthologies, boards,
# Search, Stats, Tags, a work page, the quiz, sharing, the tour, and the two
# prose pools (the login epigraph and the greeting).
#
# Key scheme: <place>.<surface>.<element>[.<qualifier>].<role>.
# ===========================================================================

# ---------------------------------------------------------------------------
# THE LOGIN EPIGRAPH (epigraphs.js)
#
# One line above the sign-in box, a different one each visit. The rule for this
# pool: the app's OWN voice, unattributed, nobody named and nothing quoted —
# a bundled list of famous quotes is a bundled list of attributions written
# from memory. One sentence each, ending in a full stop, under 90 characters.
# A language may hold a different number of lines than English.
# ---------------------------------------------------------------------------

# bn: The ten epigraphs are the app's thesis, written as Bengali aphorisms in the
# same clipped shape rather than translated.
greeting.epigraph.1 = মার্জিন একটা কথা দিয়ে রাখে: জবাব দেওয়ার জায়গা সবসময় থাকবে।
greeting.epigraph.2 = বই লেখকের। মার্জিন আপনার।
greeting.epigraph.3 = পাশে কিছু না লিখলে কোনও পড়াই আসলে পড়া হয় না।
greeting.epigraph.4 = যে উদ্ধৃতি আর খুঁজে পাবেন না, সেটা আসলে রাখাই হয়নি।
greeting.epigraph.5 = দুবার পড়া মানে একই কাজ দুবার নয়। একবার পড়ার বাকি অর্ধেকটা।
greeting.epigraph.6 = বাক্যটা ধরে রাখুন — বইও আপনাকে ধরে রাখবে।
greeting.epigraph.7 = তুলে রাখা বাক্যটা একটা প্রশ্ন। নোট তার উত্তর।
greeting.epigraph.8 = নিজের হাতে যা টুকে রেখেছেন, আসলে ঠিক সেটুকুই পড়েছেন।
greeting.epigraph.9 = টুকে রাখার খাতা এমন স্মৃতি, যা ধার দেওয়াও যায়।
greeting.epigraph.10 = বইয়ের একটাই অংশ আপনাকে নিয়ে — মার্জিন।

# ---------------------------------------------------------------------------
# THE QUIZ (quiz.js) — the deck rules, as the Settings panel lists them.
#
# quiz.* is a MODE rather than a screen: the same runner opens over Home, a
# book, a person and a tag, so its words belong to the mode.
# ---------------------------------------------------------------------------

# ---------------------------------------------------------------------------
# THE FACET GRAMMAR (facets.js)
#
# NOTE FOR THE TRANSLATOR: the FIELD names in the search box — tag:, author:,
# colour: — are deliberately NOT here. They are grammar the box parses, not
# copy, and translating one would stop the box understanding what was typed.
# Only the two values below are words.
# ---------------------------------------------------------------------------

# The only two facet values the app supplies itself: the dropdown offered for
# favourite:, note: and wishlist:. The wire still carries yes/no; this is what
# the reader picks from and types over.
vocab.yesno.yes.label = হ্যাঁ
vocab.yesno.no.label = না

# ---------------------------------------------------------------------------
# ACTING ON A SELECTION (bulkOps.jsx) — shared by the selection bar and by one
# work card's own menu, so common.* rather than any one screen.
# ---------------------------------------------------------------------------

# The nouns a selection is counted in are unit.* above, and the sentence that puts
# a number in front of one is common.count.phrase — both shared, so a bulk toast and
# a board heading cannot disagree about what a row is called.

# The toast after acting on a selection. {n} is how many rows were touched — which
# is what makes it a different string from common.toast.deleted.label above and not
# a second copy of it. Undoing says common.toast.restored.label, up there, because
# undoing one row and undoing forty say the same word.
common.toast.deleted = {n}টা মোছা হয়েছে


error.delete.generic = মোছা গেল না
error.undo.generic = আনডু করা গেল না
error.undo.work-first = আগে বিন থেকে «{title}» ফিরিয়ে আনুন: উদ্ধৃতিটি সেটিরই
error.undo.book-gone = উদ্ধৃতিটি যে বইয়ের, সেটি চিরতরে মোছা হয়ে গেছে, তাই এটি আর ফিরিয়ে আনা যাবে না
error.undo.screen-gone = উদ্ধৃতিটি যে সিনেমা বা সিরিজের, সেটি চিরতরে মোছা হয়ে গেছে, তাই এটি আর ফিরিয়ে আনা যাবে না

# ---------------------------------------------------------------------------
# THE CARD AND SELECTION ACTIONS (actions.jsx, selection.jsx, SelectionBar.jsx)
#
# One registry drives a card's ⋯ menu AND the bar a selection puts up, so all
# of this is common.*. Every label is FIVE WORDS OR FEWER — the house rule —
# and every one of them names what pressing it will DO, never where the row
# currently stands.
# ---------------------------------------------------------------------------

# What a card menu calls its own subject, dropped into the tooltips below. A
# film or show is "this title" because that is the word the delete confirmation
# uses too. In Bengali the case marker belongs on the noun, so it is carried
# here rather than in the sentences that quote it.
common.subject.book.label = এই বই
common.subject.movie.label = এই টাইটেল
common.subject.quote.label = এই উদ্ধৃতি

common.action.share.tip = {subject} শেয়ার করুন
common.action.edit.tip = {subject} এডিট করুন
common.action.delete.tip = {subject} মুছুন
# The other flipping pair: .on when the row is NOT a favourite yet, .off when
# it already is. Bengali negation is a different construction, so both are keys.
common.action.favourite.menu.on.label = প্রিয়তে রাখুন
common.action.favourite.menu.off.label = প্রিয় থেকে সরান
common.action.favourite.tip = {subject} প্রিয়তে রাখুন
common.action.anthology.label = সংকলনে দিন
common.action.anthology.tip = {subject} সংকলনে জড়ো করুন
common.action.attach.label = উৎসে যুক্ত করুন
common.action.attach.tip = এই উদ্ধৃতিটি কোনও বই, সিনেমা, শো বা গেমে সরান
quote.attach.title = উৎসে যুক্ত করুন
quote.attach.save = যুক্ত করুন
quote.attach.blocked = আগে একটি উৎস বেছে নিন
quote.attach.note = যা অন্য কোথাও ধরে না, তা নোটে যোগ হয়।
quote.attach.done = {title}-এ যুক্ত হয়েছে
quote.attach.open = খুলুন
quote.attach.duplicate = {title}-এ এই উদ্ধৃতিটি আগে থেকেই আছে। কিছু বদলায়নি।


common.selection.count.aria = সব বাছাই তুলুন — {n} {noun} বাছা হয়েছে
common.selection.count.tip = {n} {noun} বাছা হয়েছে

# Gathering into an anthology. A quote already there is SKIPPED, not an error,
# so the second form reports both numbers rather than claiming they all landed.
common.selection.toast.gathered = {n}টা জড়ো হল
common.selection.toast.gathered-some = {n}টা জড়ো হল, {skipped}টা আগেই ছিল

common.selection.delete.confirm.phrase.aria = নিশ্চিত করার কথাটা লিখুন



error.add.generic = ওগুলো যোগ করা গেল না

# ---------------------------------------------------------------------------
# THE TAGS SCREEN (TagsPage.jsx) and THE STICKER LIBRARY (stickers.jsx)
#
# One screen holds both: the tag vocabulary at the top, the uploaded stickers
# below the rule. A "sticker" is an image; the SEAL is that image pinned into a
# quote, which the text then flows around.
# ---------------------------------------------------------------------------

common.link.delete.label = মুছুন

tags.table.hide.label = টেবিল লুকান
# How many quotes wear this tag / this sticker. A derived count, not a column.
tags.table.uses.label = ব্যবহার

tags.sticker.board.empty = এখনও কোনও স্টিকার নেই — উপরে একটা স্বচ্ছ PNG বা SVG আপলোড করুন
tags.sticker.new.title = ＋ নতুন স্টিকার
tags.sticker.new.body = স্বচ্ছ PNG বা SVG ছবি — যোগ বা এডিটের ফর্ম থেকে যে কোনও উদ্ধৃতিতে একটা লাগিয়ে দিন
tags.sticker.new.upload.label = স্টিকার আপলোড করুন
# The same button while the file is going up. Lower case, unlike the tooltip on
# the picker's ＋, which is common.action.upload.busy.
tags.sticker.new.upload.busy = আপলোড হচ্ছে…
tags.sticker.table.more.label = আরও স্টিকার ({n})…
# Deleting a sticker. A quote that loses its seal still works; saying so is the
# difference between a safe yes and a guess.
tags.sticker.delete.confirm.body = এই স্টিকারটা মুছবেন?
tags.sticker.delete.confirm.body-used = এই স্টিকারটা মুছবেন? {n} {noun} থেকে খুলে যাবে — সেগুলো যেমন আছে থাকবে, শুধু স্টিকারটা থাকবে না।

# THE STICKER PICKER, which appears in every add and edit form and in the
# selection bar's seal sheet — not only on the Tags screen.
# The alt text on a sticker image that has no name of its own.
common.sticker.image.alt = স্টিকার
# The first option in the strip: no seal on this quote.
common.sticker.none.label = কিছু না
common.sticker.none.tip = কোনও স্টিকার নয়
common.sticker.use.tip = “{name}” বসান
# The same tooltip for a sticker nobody has named yet.
common.sticker.use-any.tip = এই স্টিকারটা বসান
common.sticker.upload.tip = নতুন স্টিকার আপলোড করুন


# Failures.
error.upload.sticker = স্টিকার আপলোড করা গেল না
error.delete.sticker = স্টিকার মোছা গেল না
error.rename.generic = নাম বদলানো গেল না
error.validate.name-required = একটা নাম দিতে হবে

# ---------------------------------------------------------------------------
# THE GUIDED TOUR (tour.jsx)
#
# Thirteen steps that open once on a first launch and can be replayed from
# Settings → Onboarding. This is ONE EDITORIAL VOICE and wants a writer rather
# than a translator: it is the only place in the app that speaks in paragraphs.
#
#   .name   the row in the Settings feature list (welcome and done have none)
#   .blurb  the one-line summary beside that row
#   .title  the step's own heading, and the dialog's accessible name
#   .prose  the sentence or two the step is actually about
#   .more   the detail behind the info dot next to the title
#
# {em1} {em2} … ARE THE BOLD RUNS inside a .prose value, and each one is its own
# key below it — <step>.em1.label and so on. The sentence may move them wherever
# it needs to; the words inside them are translated like any others.
# ---------------------------------------------------------------------------
































# ---------------------------------------------------------------------------
# THE QUOTES SCREEN AND ITS BOARDS (boards.jsx)
#
# A board is a shelf standalone quotes are filed on. Every quote is on exactly
# one, which is why deleting a board asks where its quotes go rather than
# refusing or orphaning them.
# ---------------------------------------------------------------------------

# ⚠ SEEDED USER DATA. Pressing a starter WRITES this name into the reader's own
# database as a board they then own and can rename. Translating these changes
# what a NEW install gets and leaves boards made before the change in English.
# That is accepted — but nobody should ever "fix" the mismatch by migrating a
# reader's own board names.
quotes.starter.proverbs.name = প্রবাদ
quotes.starter.proverbs.description = মুখে মুখে চলে আসা, কারও নামে নয়।
quotes.starter.speeches.name = ভাষণ
quotes.starter.speeches.description = ভরা ঘরে, গলা তুলে বলা।
quotes.starter.others.name = অন্যান্য
quotes.starter.others.description = রেখে দেওয়ার মতো বাকি সব।

# The board list itself.
quotes.board.new.label = নতুন বোর্ড
quotes.board.all.label = সব উক্তি
# The toggle that folds hidden boards back in. "In use" is the default view.
quotes.board.hidden.aria = লুকোনো বোর্ড
quotes.board.hidden.inuse.label = চালু
quotes.board.hidden.all.label = সব {n}
# What a reader with no standalone quotes lands on. {em1} is the New board
# button, named again in bold so the sentence points at a real control.
quotes.board.list.loading = আপনার বোর্ডগুলো পড়া হচ্ছে…
quotes.board.list.empty = এখনো কোনো বোর্ড নেই। {em1}-এ তিনটে দিয়ে শুরু করা যায় — প্রবাদ, ভাষণ আর অন্যান্য — বা নিজের পছন্দের যেকোনো নামে। ওপরের বারের ＋ দিয়ে একটা উক্তি রাখলেও প্রথম বোর্ডটা তৈরি হয়ে যায়।

# The board form, new and editing.
quotes.board.form.new.title = নতুন বোর্ড
quotes.board.form.edit.title = বোর্ড এডিট করুন
# The example name in the empty Name box.
quotes.board.form.name.placeholder = প্রবাদ
quotes.board.form.clash.error = এই নামে একটা বোর্ড আগে থেকেই আছে।
# WHAT the board holds, which is not the same question as what it is called: a
# proverb board puts the language and the translation first on the quote form.
quotes.board.form.kind.label = কী থাকবে
quotes.board.form.kind.aria = কী থাকবে
quotes.board.kind.plain.label = উক্তি
quotes.board.kind.proverb.label = প্রবাদ
# Under the three starter chips. Pressing one fills the form in; it does not
# create anything.
quotes.board.form.starters.hint = ফর্মটা ভরে দেয়। তৈরি করার আগে যা খুশি বদলে নিন।
# On a starter whose board the reader already has.
quotes.board.form.starters.made.tip = এই বোর্ডটা আপনার আগে থেকেই আছে
quotes.board.form.languages.label = ভাষা
quotes.board.form.languages.hint = উদ্ধৃতির ফর্মে বাছার জন্য থাকে, আর ভাষার ভাগগুলো এই ধরেই সাজানো হয়।
quotes.board.form.language.label = আরেকটা ভাষা
quotes.board.form.language.placeholder = তামিল, ইওরুবা…
quotes.board.form.colour.label = রং
quotes.board.form.description.label = কীসের জন্য
quotes.board.form.description.placeholder = মুখে মুখে চলে আসা, কারও নামে নয়।
# The upload control for the board's own picture.
quotes.board.form.picture.label = ছবি

quotes.board.toast.picture-saved = ছবি সেভ হয়েছে
quotes.board.toast.deleted = বোর্ড মোছা হয়েছে

# Deleting a board. {name} is the board's own name.
quotes.board.delete.confirm.title = {name} মুছবেন?
# The refusal: nowhere to put the quotes. Said plainly rather than shown as a
# disabled button with no reason. {noun} arrives from unit.quote.
quotes.board.delete.only.body = এটাই আপনার একমাত্র বোর্ড, আর এতে {n}টা {noun} আছে। আগে আরেকটা বোর্ড বানান, যাতে এগুলো কোথাও রাখা যায়।
# English inflects the VERB with the count here, not just the noun, so the two
# forms carry the whole sentence rather than substituting a noun into one.
quotes.board.delete.holds.body.one = এখানে {n}টা উক্তি রাখা আছে। সেগুলো মুছবে না, অন্য বোর্ডে চলে যাবে।
quotes.board.delete.holds.body.other = এখানে {n}টা উক্তি রাখা আছে। সেগুলো মুছবে না, অন্য বোর্ডে চলে যাবে।
quotes.board.delete.move.aria = উক্তিগুলো কোন বোর্ডে যাবে
quotes.board.delete.empty.body = এখানে কিছুই রাখা নেই।


# Two more shared verbs, and the pair on a board's own menu. The words say what
# pressing them DOES, so Hide is on a board that is currently visible.
common.action.create.label = তৈরি করুন


error.upload.generic = ওটা আপলোড করা গেল না
error.save.board = বোর্ডটা সেভ করা গেল না
error.delete.board = বোর্ডটা মোছা গেল না
error.validate.board-name-required = বোর্ডটার একটা নাম দিন

# ---------------------------------------------------------------------------
# ANTHOLOGIES (anthologies.jsx)
#
# Quotes gathered into a chosen READING ORDER, with the reader's own prose
# between them. Not a board (which says where a quote is filed) and not a tag
# (which says what it is about): an anthology is a piece of writing, so the
# words here are an editor's words rather than a filing system's.
# ---------------------------------------------------------------------------

anthologies.list.new.label = নতুন সংকলন
# The empty state names the way IN rather than reporting that the list is empty:
# nothing on this screen can add an entry, by design. {em1} is the New anthology
# button, {em2} the selection bar's Add to anthology.
# bn: selection bar → বাছাই-বার, the strip that appears under a ticked selection.
anthologies.list.empty = এখনো কোনো সংকলন নেই। {em1} চাপলে একটা তৈরি হয়, কিংবা খোঁজার ফলে বা কোনো বই বা সিনেমার নিজের মেনুতে {em2} বাছুন, সংকলনটা নিজেই তৈরি হয়ে যাবে।

# The form. A duplicate title is fine here, unlike a board, so there is no clash
# warning to write.
anthologies.form.new.title = নতুন সংকলন
anthologies.form.edit.title = সংকলন এডিট করুন
anthologies.form.title.placeholder = শোক নিয়ে
anthologies.form.intro.label = ভূমিকা
anthologies.form.intro.placeholder = এই বাক্যগুলোই কেন, আর এই ক্রমেই কেন।

# The anthology as it reads. {title} falls back to this while it is loading.
anthologies.read.title.fallback = সংকলন
anthologies.read.back.label = সব সংকলন
anthologies.read.empty = এখানে এখনো কিছু নেই। কিছু খুঁজে ফলের উপরের {em1} চাপুন, বা কোনো বই বা সিনেমার নিজের মেনু থেকে বেছে নিন।

# One entry. The reader's note reads ABOVE the quote, which is the shape of every
# anthology ever printed: the editor introduces the piece, then the piece speaks.
anthologies.entry.more.aria = এই এন্ট্রির জন্য আরও
anthologies.entry.note.title = আপনার নোট
anthologies.entry.note.body = এই অংশটা এখানে কেন — সেটা। উদ্ধৃতির উপরে ছাপা হয়।
anthologies.entry.note.placeholder = এই বাক্যটা যে মোড় নেয়।
anthologies.entry.note.add.label = নোট যোগ করুন
anthologies.entry.note.edit.label = নোট এডিট করুন
# The attribution line under a quote with no credit recorded.
# bn: সংগৃহীত is what Bengali print puts under a line nobody is credited for.
anthologies.entry.unattributed.label = সংগৃহীত
# The attribution line itself. The second form is used where the quote has a
# parent work; {source} is then a link into it. The separator is part of the
# value so another language can choose its own.
anthologies.entry.credit.label = {credit}
anthologies.entry.credit-source.label = {credit} · {source}
# The same line with the credit switched off (0045). Its own key rather than the
# one above with an empty hole, so the separator never appears with nothing beside it.
anthologies.entry.source.label = {source}

# --- What an anthology shows, and therefore what it exports. Six switches on the
# anthology itself: a collection of film lines wants its actors named and a book of
# proverbs wants nothing but the words. Each label names the THING, because the
# control beside it is what says on or off.
anthologies.form.fields.label = প্রতিটা উদ্ধৃতির সঙ্গে দেখান
anthologies.form.fields.hint = যা চালু করবেন, প্রতিটা অংশের নিচে ছাপা হবে — পড়ার সময়েও, এক্সপোর্টেও।
anthologies.form.fields.count = {total}-এর মধ্যে {shown}টি দেখানো হচ্ছে

anthologies.fill.title = এতে কী কী থাকবে
anthologies.fill.body = অংশগুলো কোথা থেকে আসবে বেছে নিন। এখনই যোগ হবে, আর পরে নতুন কিছু এলে সেটাও যোগ হতে পারে।
anthologies.fill.none = এখনও কিছু নয়। পরে খোঁজার ফল থেকে, বা কোনো বই বা সিনেমার নিজের মেনু থেকে যোগ করুন।
anthologies.fill.set = {what}। তৈরি করার সময়েই যোগ হবে।
anthologies.fill.set.auto = {what}। তৈরি করার সময়ে যোগ হবে, আর পরেও আসতে থাকবে।
anthologies.fill.of = {what}: {value}
anthologies.fill.blocked = কোনটা, সেটা বাছুন।
anthologies.fill.pick.placeholder = লিখতে শুরু করুন
anthologies.fill.all.label = লাইব্রেরির সবকিছু
anthologies.fill.book.label = একটি বই
anthologies.fill.movie.label = একটি ছবি, শো বা গেম
anthologies.fill.tag.label = একটি ট্যাগ
anthologies.fill.author.label = একজন লেখক
anthologies.fill.colour.label = একটি রং
anthologies.fill.shelf.label = একটি তাকের অবস্থা
anthologies.fill.favourite.label = আমার পছন্দের
anthologies.fill.dates.label = যে সময়ের মধ্যে রাখা
anthologies.fill.from.label = থেকে
anthologies.fill.to.label = পর্যন্ত
anthologies.fill.dates.both = {from} থেকে {to}-র মধ্যে রাখা
anthologies.fill.dates.from = {date} থেকে রাখা
anthologies.fill.dates.to = {date} পর্যন্ত রাখা

anthologies.eg.hide-credit = সেনেকা · লেখক
anthologies.eg.hide-source = অন দ্য শর্টনেস অফ লাইফ
anthologies.eg.show-locator = অধ্যায় 4 · পৃ. 112
anthologies.eg.show-date = 3 মার্চ 2026-এ রাখা
anthologies.eg.hide-commentary = “এই লাইনটা যেখানে ঘোরে” — আপনার নোট
anthologies.eg.hide-colour = বাঁ দিকের হলুদ দাগ
anthologies.eg.author = সেনেকা
anthologies.eg.director = হৃষীকেশ মুখোপাধ্যায়
anthologies.eg.translator = সি. ডি. এন. কস্টা
anthologies.eg.editor = বেটি র‍্যাডিস
anthologies.eg.publisher = পেঙ্গুইন
anthologies.eg.year = 1969
anthologies.eg.series = গ্রেট আইডিয়াজ
anthologies.eg.subtitle = ও অন্যান্য রচনা
anthologies.eg.isbn = 978-0-14-303795-9
anthologies.eg.pages = 112 পৃষ্ঠা
anthologies.eg.media-type = পেপারব্যাক
anthologies.eg.bio = রোমান স্টোয়িক, নিরোর শিক্ষক
anthologies.eg.born = জন্ম খ্রি.পূ. 4
anthologies.eg.died = মৃত্যু 65 খ্রি.
anthologies.eg.links = উইকিপিডিয়া
anthologies.eg.portrait = লাইনের পাশে তাঁর ছবি
anthologies.eg.signature = লাইনের নিচে তাঁর সই
anthologies.eg.character-portrait = লাইনের পাশে চরিত্রের মুখ
anthologies.form.fields.credit.label = কে বলেছেন
anthologies.form.fields.source.label = কোথা থেকে নেওয়া
anthologies.form.fields.locator.label = অধ্যায়, পৃষ্ঠা বা সময়
anthologies.form.fields.date.label = যেদিন তুলে রেখেছিলেন
anthologies.form.fields.commentary.label = আপনার নিজের কথা
anthologies.form.fields.colour.label = রঙের পটি
anthologies.form.fields.director.label = পরিচালক বা স্টুডিও
anthologies.form.fields.work.label = বই বা ছবি সম্পর্কেও দেখান
anthologies.form.fields.work.hint = প্রতিটা অংশ যে বই বা সিনেমা থেকে, তার তথ্য। শুরুতে বন্ধ; যার যেটুকু তথ্য আছে সেটুকুই দেখায়।
anthologies.form.fields.person.label = মানুষটি সম্পর্কেও দেখান
anthologies.form.fields.person.hint = লেখক, অভিনেতা বা বক্তার তথ্য। তাঁর রেকর্ড থাকলে তবেই দেখায়।
anthologies.form.fields.quote.label = উদ্ধৃতি সম্পর্কে আরও দেখান
anthologies.form.fields.quote.hint = উদ্ধৃতিটা নিজে যা বহন করে। প্রতিটি অংশ নিজের মেনু থেকে এগুলোর যেকোনোটি দেখাতে বা লুকোতে পারে, আর অন্যভাবে বলতেও পারে।
anthologies.form.fields.note.label = উদ্ধৃতিতে আপনার নোট
anthologies.form.fields.translation.label = অনুবাদ
anthologies.form.fields.language.label = ভাষা
anthologies.form.fields.tags.label = ট্যাগ
anthologies.form.fields.context.label = উৎস থেকে প্রসঙ্গ
anthologies.eg.note = লাইনটি রাখার সময় আপনার লেখা নোট
anthologies.eg.translation = লাইনটি ইংরেজিতে যা বলে
anthologies.eg.language = বাংলা
anthologies.eg.tags = আশা · কবিতা
anthologies.eg.context = বইয়ে এর আগের ও পরের বাক্য
anthologies.entry.display.label = কী দেখায় ও কী বলে
error.save.display = এই অংশ কী দেখায় ও কী বলে তা সংরক্ষণ করা গেল না। আবার চেষ্টা করুন।
anthologies.display.title = এই অংশটি এখানে
anthologies.display.body = শুধু এই সংকলনে এই অংশ কী দেখায় ও কী বলে। আপনার সংগ্রহের উদ্ধৃতি কখনো বদলায় না, আর একই উদ্ধৃতি থাকা অন্য সংকলনও বদলায় না।
anthologies.display.shows.label = কী দেখায়
anthologies.display.says.label = কী বলে
anthologies.display.inherit.shown = সংকলনের মতো: দেখানো হয়
anthologies.display.inherit.hidden = সংকলনের মতো: লুকানো
anthologies.display.show.label = দেখান
anthologies.display.hide.label = লুকান
anthologies.display.put-back.label = উদ্ধৃতির নিজের কথা ফিরিয়ে দিন
anthologies.display.text.quote = উদ্ধৃতি
anthologies.display.text.note = উদ্ধৃতিতে আপনার নোট
anthologies.display.text.translation = অনুবাদ
anthologies.display.text.context-before = আগের প্রসঙ্গ
anthologies.display.text.context-after = পরের প্রসঙ্গ
anthologies.action.epub.label = EPUB
anthologies.rule.now.label = এখন যা নিচ্ছে
anthologies.rule.now.hint = কোনো বাছাই বা খোঁজ থেকে তৈরি। নিচে একটা উৎস বাছলে এটা বদলে যাবে।
anthologies.rule.credits.note = লেখক, অভিনেতা, চরিত্র আর বক্তা মেলানো হয় উদ্ধৃতি বা তার বই-সিনেমায় লেখা নাম ধরে। যে লাইনে কারও নাম নেই, সিনেমার তালিকায় অভিনেতা থাকলেও তাঁর নামে সেটা মিলবে না।
anthologies.rule.auto.label = চালু রাখুন
anthologies.rule.auto.hint = খুললে নতুন যা মিলেছে তা গুনে দেখায় আর যোগ করতে বলে। আপনি না বললে কিছু যোগ হয় না।
anthologies.rule.preview.action = কী কী আসবে?
anthologies.rule.preview = {matched}টা মিলেছে। {added}টা যোগ হবে, {skipped}টা আগে থেকেই আছে।
anthologies.rule.capped = একবারে দুশো; বাকিটার জন্য আবার চাপুন।
anthologies.rule.filled = {added}টা যোগ হল, {skipped}টা আগে থেকেই ছিল
anthologies.rule.filled-removed = {added}টা যোগ হল, {skipped}টা আগে থেকেই ছিল, {removed}টা আপনি সরিয়েছিলেন বলে বাদ থাকল
anthologies.removed.heading = সরানো ({n})
anthologies.section.add.label = অংশ যোগ করুন
anthologies.section.form.add.title = নতুন অংশ
anthologies.section.form.edit.title = অংশ এডিট করুন
anthologies.section.heading.label = শিরোনাম
anthologies.section.heading.required = অংশটির একটা শিরোনাম দিন
anthologies.section.text.label = তার নিচের লেখা (ঐচ্ছিক)
anthologies.section.more.aria = অংশের কাজ
anthologies.section.delete.title = "{title}" শিরোনামটা মুছবেন?
anthologies.section.delete.body = এর নিচের অংশগুলো যেখানে আছে সেখানেই থাকবে। শিরোনামের নিচের লেখাটা শিরোনামের সঙ্গে যাবে।
anthologies.group.label = যেভাবে ভাগ করবেন
anthologies.waiting.title = বাকি অংশগুলো যোগ করুন
anthologies.waiting.body = যেগুলো চান না সেগুলোর টিক তুলে দিন। সেগুলো সরানোর তালিকায় থাকবে, কোনো নিয়ম আর যোগ করবে না।
anthologies.waiting.loading = কী কী বাকি আছে দেখা হচ্ছে…
anthologies.waiting.add.label = {n}টা যোগ করুন
anthologies.waiting.pick.aria = এই অংশটি যোগ করুন: {quote}
anthologies.reader.label = পড়ুন
anthologies.reader.aria = {title} পড়া হচ্ছে
anthologies.reader.empty = এই সংকলনে এখনো কিছু নেই।
anthologies.action.save-pdf.label = PDF সেভ করুন
anthologies.front.label = প্রারম্ভিক পাতা
anthologies.front.title = প্রারম্ভিক পাতা
anthologies.front.cover.label = প্রচ্ছদ
anthologies.front.cover.none = এখনো প্রচ্ছদ নেই। EPUB হিসেবে এক্সপোর্ট করলে এটাই বইয়ের প্রচ্ছদ।
anthologies.front.cover.alt = এই সংকলনের প্রচ্ছদ
anthologies.front.cover.choose = ছবি বেছে নিন
anthologies.front.cover.remove = ছবিটা সরান
anthologies.front.epigraph.label = উদ্ধৃতি-ভূমিকা
anthologies.front.dedication.label = উৎসর্গ
anthologies.front.poster.label = পোস্টার
anthologies.front.poster.none = এখনো পোস্টার নেই। পাতার ওপরে একটি আড়াআড়ি ছবি।
anthologies.front.poster.alt = এই সংকলনের পোস্টার
anthologies.front.poster.choose = পোস্টারের ছবি বেছে নিন
anthologies.front.poster.remove = পোস্টার সরান
anthologies.front.description.label = বিবরণ
anthologies.drag.aria = টেনে সরান। তীরচিহ্নের কী দিয়ে এক ঘর করে সরানো যায়।
anthologies.move-to.label = অন্য জায়গায় নিন…
anthologies.move-to.title = অন্য জায়গায় নিন
anthologies.move-to.field = অংশের নম্বর (1 থেকে {max})
anthologies.move-to.body = এটা সেই নম্বরের অংশ হবে; শিরোনাম গোনা হয় না।
anthologies.group.none = কিছুই না
anthologies.group.work = রচনা
anthologies.group.person = ব্যক্তি
anthologies.group.character = চরিত্র
anthologies.group.unknown = অজানা
anthologies.removed.note = এই সংকলন থেকে সরানো। কোনো নিয়ম এগুলো আর ফিরিয়ে আনবে না।
anthologies.removed.restore.label = ফিরিয়ে আনুন
anthologies.removed.restore.aria = এই অংশটি সংকলনে ফিরিয়ে আনুন
anthologies.toast.entry-restored = ফিরিয়ে আনা হয়েছে
anthologies.rule.waiting = বাকি {n}টা যোগ করুন
anthologies.fed.by = {what} থেকে নিজে থেকেই ভরে ওঠে
anthologies.fed.rule = নিজের নিয়মে নিজে থেকেই ভরে ওঠে
anthologies.chips.aria = প্রতিটি অংশে যা দেখাবে
anthologies.rule.empty = রুলে মেলানোর মতো কিছু দিন।

anthologies.toast.deleted = সংকলন মোছা হয়েছে
anthologies.toast.entry-removed = এন্ট্রি সরানো হয়েছে

# Deleting one. UNUSUAL TWICE OVER: it does not go to the bin, and what is lost
# is the reader's own writing while the quotes themselves are untouched. Saying
# both halves is what makes it a question somebody can answer.
anthologies.delete.confirm.title = {title} মুছবেন?
anthologies.delete.confirm.body = ভূমিকা আর এর {n}টা {noun}-এর নোট মুছে যাবে। উদ্ধৃতিগুলো নিজেদের জায়গাতেই থাকবে।
anthologies.delete.confirm.note = এটা আর ফেরানো যাবে না।

# THE ADD-TO-ANTHOLOGY SHEET, opened from a work's menu and from search results,
# so common.* rather than anthologies.*.
# Reachable with the Anthologies section switched OFF, which is why it names the
# switch as well as the screen — a dead end otherwise.
common.anthology.add.combo.placeholder = খুঁজুন, বা নতুন নাম লিখুন
common.anthology.add.blocked = আগে একটা সংকলনের নাম দিন।
common.anthology.add.existing = এই নামে আপনার যেটা আছে, তাতেই যাবে।
common.anthology.add.creating = “{title}” নামে নতুন একটা সংকলন তৈরি হবে।

common.anthology.gather.title = সংকলনে জড়ো করুন
common.anthology.gather.body = এই খোঁজে যা মিলবে তা সংকলনের শেষে যোগ হবে। কিছু সরে না, ক্রমও বদলায় না, আর আপনার লেখা নোটগুলো যেমন আছে থাকে।

# Reordering an entry. No drag: a drag has no keyboard equivalent, and a menu row
# is reachable by tab, by arrow key and by a thumb.
common.action.move-up.label = উপরে তুলুন
common.action.move-down.label = নিচে নামান


error.load.anthologies = সংকলনগুলো আনা গেল না
error.open.anthology = সংকলনটা খোলা গেল না
error.save.anthology = সংকলনটা সেভ করা গেল না
error.delete.anthology = সংকলনটা মোছা গেল না
error.save.note = নোটটা সেভ করা গেল না
error.remove.entry = এন্ট্রিটা সরানো গেল না
error.restore.entry = এন্ট্রিটা ফিরিয়ে আনা গেল না
error.save.section = অংশটা সেভ করা গেল না
error.save.front = প্রারম্ভিক পাতা সেভ করা গেল না
error.remove.cover = ছবিটা সরানো গেল না
error.delete.section = অংশটা মোছা গেল না
error.save.grouping = ভাগ করার ধরন বদলানো গেল না
error.move.entry = এন্ট্রিটার জায়গা বদলানো গেল না
error.validate.anthology-title-required = সংকলনটার একটা নাম দিন

# ---------------------------------------------------------------------------
# THE QUOTES SCREEN — one board of standalone quotes (Quotes.jsx)
#
# A standalone quote has no parent work: a proverb, a speech, a letter. So the
# four things that stand in for a title here are who said it, through what
# medium, where, and when.
# ---------------------------------------------------------------------------

# THE STARTER PROVERBS, offered only on an EMPTY board. Nothing arrives unasked:
# a proverb is content, and seeding content nobody chose is the app writing in
# somebody's collection.
quotes.starter.title = বাছাই করা একটা সেট দিয়ে শুরু করুন
quotes.starter.body = প্রতিটায় দশটা, কারও নাম ছাড়া; যা ইংরেজিতে নয় তার সঙ্গে ইংরেজি অনুবাদ।
# {n} is how many will land, {name} the language they are in.
# bn: {name} is the language as the server names it, so it sits in brackets rather
# than inside the Bengali sentence.
quotes.starter.take.label = {n}টা যোগ করুন ({name})
quotes.starter.take.busy = যোগ হচ্ছে…
# Asking twice adds nothing, and says so rather than implying a second copy.
quotes.starter.added.label = {n}টা যোগ হয়েছে
quotes.starter.already.label = আগে থেকেই আছে

# The capture / edit form for a standalone quote.
# "When" rather than "Date": a year alone is a complete answer here.
quotes.form.when.label = কবে
# What sort of line it is — speech, letter, essay, proverb or other. Not WHERE it is filed:
# that is the board, chosen on the board itself.
quotes.form.kind.label = ধরন

# The board being read.
quotes.board.back.label = সব বোর্ড
quotes.board.empty = এই বোর্ডে এখনও কিছু নেই — উপরের বারের ＋ দিয়ে যেখান থেকে খুশি একটা বাক্য তুলে রাখুন
quotes.board.nomatch = এই ফিল্টারে কোনও উক্তি মিলল না



# Sort.
quotes.sort.recent.label = নতুন আগে
quotes.sort.speaker.label = বক্তা

quotes.delete.confirm = এই উক্তিটা মুছবেন?
quotes.export.confirm.title = উক্তি এক্সপোর্ট
quotes.export.confirm.body.one = স্ক্রিনে থাকা {n}টা উক্তি একটা Markdown ফাইলে এক্সপোর্ট হবে, যা Tippani-তে আবার ইমপোর্ট করা যায়।
quotes.export.confirm.body.other = স্ক্রিনে থাকা {n}টা উক্তি একটা Markdown ফাইলে এক্সপোর্ট হবে, যা Tippani-তে আবার ইমপোর্ট করা যায়।
# The lower-case small-caps labels above a control in a filter sheet or a form.
# Their Title Case twins are common.field.*.label and are different strings.
common.mono.actions.label = কাজ

# The lower-case small-caps labels above a control in a filter sheet or a form.
# Their Title Case twins are common.field.*.label and are different strings.
common.mono.colour.label = রং
common.mono.group.label = ভাগ

common.filters.tag.all.label = সব ট্যাগ
common.filters.group.aria = কী ধরে ভাগ

error.add.starters = ওগুলো যোগ করা গেল না
error.validate.quote-required = উক্তিটা লিখুন
error.validate.date = তারিখটা দেখে নিন
error.validate.date.shape = সাল, MM/YYYY বা DD/MM/YYYY লিখুন।
error.validate.date.year-only = শুধু সাল লিখুন, চার অঙ্কের মধ্যে।
error.validate.date.no-day = সাল বা MM/YYYY লিখুন।
error.validate.date.full = পুরো তারিখ লিখুন: DD/MM/YYYY।
error.validate.date.year-first = ড্যাশ দিলে সাল আগে লিখুন: {example}।
error.validate.date.no-era = এই তারিখ খ্রিস্টপূর্ব হতে পারে না।
error.validate.date.year-zero = 0 সাল বলে কিছু নেই।
error.validate.date.range = সাল {a} থেকে {b}-এর মধ্যে হতে হবে।
error.validate.date.month = {n} নম্বর মাস নেই।
error.validate.date.day = {month} {year}-এ {n} দিন।

# ---------------------------------------------------------------------------
# SHARING A QUOTE (share.jsx, quoteImage.js)
#
# THIS NAMESPACE HAS A DIFFERENT AUDIENCE FROM THE REST OF THE APP. Some of
# these words are written INTO the text the reader sends to somebody else — a
# stranger who has never opened tippani — rather than drawn in the interface.
# Those are the share.credit.* and share.text.* keys, and they should read as
# an epigraph rather than as a form label.
# ---------------------------------------------------------------------------

# The dialog itself.
share.dialog.aria = উদ্ধৃতি শেয়ার
share.dialog.title = শেয়ার
share.format.label = ফরম্যাট
share.format.aria = শেয়ারের ফরম্যাট
share.include.label = কী কী যাবে
share.text.label = লেখা
share.text.aria = শেয়ার করার লেখা
share.preview.label = যেমন দেখাবে
share.preview.empty = কিছুই বাছা হয়নি

# THE FOUR TEXT FORMATS AND THE PICTURE. .name is the row in the format toggle
# — all four are PROPER NOUNS and must not be translated. .what says exactly
# which syntax will be produced, and .hint is a mono sample of that syntax:
# ⚠ THE .hint VALUES ARE LITERAL MARKUP. Translate the words inside them (bold,
# italic, quote, code, text, url) only if you are sure; never the punctuation.
share.format.whatsapp.name = WhatsApp
share.format.whatsapp.what = WhatsApp-এর নিজস্ব ফরম্যাট: মোটা আর বাঁকা লেখার চিহ্ন, হেডিং নেই। লিংক খালি ঠিকানা হয়েই থাকে।
# bn: The three markup hints stay Latin: they are the literal characters a reader
# types, and only the Plain hint describes a shape rather than showing syntax.
share.format.whatsapp.hint = *bold*  _italic_  ~strike~  > quote  \`\`\`code\`\`\`
share.format.plaintext.name = সাধারণ লেখা
share.format.plaintext.what = X, SMS বা যেখানে ফরম্যাট চলে না তার জন্য সাধারণ লেখা: উদ্ধৃতিচিহ্নের ভিতরে উদ্ধৃতি, নিচে — দিয়ে নামের লাইন।
share.format.plaintext.hint = মার্কআপ নেই · “…” · — লেখক, নাম · #ট্যাগ
share.format.markdown.name = Markdown
share.format.markdown.what = পুরোদস্তুর Markdown — GitHub, Obsidian, Notion আর বেশির ভাগ এডিটরে সেজে ওঠে।
share.format.markdown.hint = **bold**  *italic*  ~~strike~~  > quote  \`code\`  [text](url)
share.format.reddit.name = Reddit
share.format.reddit.what = Reddit-এর markdown (পুরনো আর নতুন দুটোতেই) — Markdown-এর মতোই, \`> \` দিয়ে উদ্ধৃতি আর [text](url) দিয়ে লিংক।
share.format.reddit.hint = **bold**  *italic*  ~~strike~~  > quote  [text](url)
# The picture has no syntax to describe, so its help says what the thing IS.
share.format.image.name = ছবি
share.format.image.what = উদ্ধৃতির একটা ছবি, আপনার বাছা সাজে এই যন্ত্রেই আঁকা — কিছুই আপলোড হয় না। যা যা চান টিক দিন, তারপর ডাউনলোড বা কপি করুন।

# THE TICK LABELS under "include" — one per part of the quote the reader can
# keep or drop. They name the same columns the forms do, but they are the
# share sheet's own words: a reader deciding what to send is asking a different
# question from a reader filling a form in.
share.field.quote.label = উদ্ধৃতি
share.field.author.label = লেখক
# The work, named the way its side names it: a book, a film or show.
share.field.work.book.label = বই
share.field.work.film.label = টাইটেল
share.field.published.label = প্রকাশের সাল
share.field.released.label = মুক্তির সাল
share.field.chapter.label = অধ্যায়
share.field.location.label = লোকেশন
# The day YOU saved the line, as against the year the work came out.
share.field.noted.label = তোলার দিন
# ⚠ Proper nouns. Do not translate.
share.field.tmdb.label = TMDB
share.field.tvdb.label = TVDB
share.field.character.label = চরিত্র
share.field.actor.label = অভিনেতা
share.field.episode.label = এপিসোড
share.field.time.label = সময়
share.field.speaker.label = বক্তা
share.field.occasion.label = উপলক্ষ
share.field.when.label = কবে
share.field.place.label = জায়গা
share.field.medium.label = ধরন
share.field.tags.label = ট্যাগ
share.field.note.label = নোট
# A proverb's English translation. Ticked by default, unlike the note: a proverb
# IS its own language plus what it says, so a share carrying only the original is
# half the quote to anybody who cannot read it.
share.field.translation.label = অনুবাদ
# A PROVERB SAYS WHAT IT IS, because nothing else on its line can. A proverb has
# no speaker, no occasion, no date and no place, so every other field on the meta
# line is empty and a shared proverb arrives as words from nowhere.
#
# \`legend\` is the WHOLE CLAUSE with a {value} hole, not a noun with the language
# glued in front of it: the article and the word order belong to the translator,
# and Bengali puts the noun last and has no "a". The hole is spelled {value}
# because that is what every phrase token on the meta line is handed — the same
# mechanism as the "played by {value}" credit — and a token written {language}
# renders the braces to the reader. \`label\` is the tick in the share dialog,
# which names the thing rather than the sentence.
share.field.proverb.label = ধরন
share.field.proverb.legend = {value} প্রবাদ

# THE CREDIT PHRASES THEMSELVES — these go into the text somebody else reads.
share.credit.chapter.phrase = অধ্যায় {n}
# The page number. "p." is the abbreviation a printed citation uses.
share.credit.location.phrase = পৃ. {n}
share.credit.actor.phrase = অভিনয়ে {value}
share.credit.tmdb.phrase = TMDB #{code}
share.credit.tvdb.phrase = TVDB #{code}
# The attribution line under the quote: an em-dash, then the credits. {value} is
# already assembled — author, title, year — in the order the fields were ticked.
share.text.attribution.phrase = — {value}
# How the plain-text format wraps the quote, since nothing renders there. Use
# whichever quotation marks your language actually uses.
share.text.quote.phrase = “{value}”

# THE PICTURE PANEL. The skin is chosen per device and is independent of the
# app's own theme.
share.image.theme.label = থিম
share.image.theme.aria = ছবির থিম
share.image.theme.info.title = ছবির থিম
share.image.theme.info.body = ছবিটা হালকা হবে না গাঢ় — শুধু ছবির জন্য, অ্যাপের থিম বদলায় না। শুরুতে আপনার এখনকার থিমই থাকে।
# The two skins. One palette per mode means the mode is the only thing that
# differs in the drawing.
share.image.theme.light.label = হালকা
share.image.theme.dark.label = গাঢ়
share.image.material.label = নকশা
share.image.material.aria = ছবির নকশা
# How a credited person appears. Offered only when somebody credited has a photo.
share.image.facekind.label = মুখ
share.image.facekind.aria = কার ছবি কার্ডে আঁকা হবে
share.image.facekind.actor.label = অভিনেতা
share.image.facekind.character.label = চরিত্র
share.image.facekind.info.title = মুখ
share.image.facekind.info.body = কার্ডে কার ছবি যাবে: অভিনেতার, না চরিত্রের। দুজনের ছবিই সংরক্ষিত থাকলে তবেই এই বিকল্প আসে।
# How a credited person appears. Offered only when somebody credited has a photo.
share.image.portrait.backdrop.label = পটভূমি
share.image.portrait.info.body = চিপ: নামের পাশে ছোট গোল ছবি। পটভূমি: সেই ছবিই কিনারা থেকে আবছা হয়ে ঢোকে। যাঁর নাম আছে তাঁর ছবি থাকলে তবেই দেখা যায়।
share.image.sides.swap.label = উল্টে দিন
share.image.sides.info.body = যাঁদের নাম আছে, তাঁদের কে আগে থাকবেন। চিপে কার মুখ সামনে থাকবে তা বদলায়; পটভূমিতে দুই পাশ অদলবদল হয়।
# Whether the quote's own filing colour shows in the picture. Off by default.
share.image.signature.info.title = সই
share.image.signature.info.body = যাঁর নাম দেওয়া আছে তাঁর সই ছবির নিচের ডান কোণে বসে, টিপ্পনীর চিহ্নের পাশে। শুরুতে বন্ধ থাকে।
share.image.colour.info.title = উদ্ধৃতির রং
share.image.colour.info.body = উদ্ধৃতির রংটা ছবিতে যোগ হয় — একটা ডোরা, বা পটভূমিতে হালকা আভা। শুরুতে বন্ধ থাকে।
share.image.options.aria = ছবির বিকল্প
share.image.preview.aria = উদ্ধৃতির কার্ড যেমন দেখাবে
share.image.copy.label = ছবি কপি
share.image.download.label = ছবি ডাউনলোড
share.image.download.tip = এই ছবিটা ডাউনলোড বা শেয়ার করুন
share.image.copy.unsupported.error = এখানে ছবি কপি করা যায় না — ডাউনলোড করুন
# Drawn in the bottom-left of the picture, before the wordmark. It is what makes
# the line a CREDIT rather than a claim on the words above it.
# bn: "made with" cannot carry over: the wordmark follows this label, and a Bengali
# credit line reads forward as সৌজন্যে টিপ্পনী.
share.image.footer.credit.label = সৌজন্যে

# The two-state toggles this screen uses, and the copy button's done state.
common.toggle.on.label = চালু
common.toggle.off.label = বন্ধ
common.action.copy.done.label = কপি হয়েছে ✓
common.toast.copied = কপি হয়েছে

error.copy.generic = কপি করা গেল না
error.render.image = এই যন্ত্রপাতিতে ছবিটা আঁকা গেল না

# ---------------------------------------------------------------------------
# THE QUIZ CARD (review.jsx)
#
# One runner behind the Daily Quiz, Practice, and a themed round started from a
# work tile, a tag, a person or a colour. quiz.* is a MODE rather than a screen.
# ---------------------------------------------------------------------------

# The page locator on a book card. Small caps in a narrow slot.
common.locator.page.label = পৃ. {n}
common.toast.saved = সেভ হয়েছে

error.load.quiz-card = এই উদ্ধৃতিটা আনা গেল না

# ---------------------------------------------------------------------------
# HOME (Home.jsx) — the daily ritual, and the two ways back into your own
# library that are neither the quiz nor a search.
# ---------------------------------------------------------------------------

common.badge.book = বই
common.badge.film = সিনেমা
common.badge.show = শো
common.badge.game = গেম
home.favourites.delete.annotation.confirm = এই উদ্ধৃতিটা মুছবেন?
home.favourites.delete.dialogue.confirm = এই সংলাপটা মুছবেন?
home.favourites.delete.quote.confirm = এই উক্তিটা মুছবেন?

# The colour swatch row on a card.
common.colour.category.aria = রঙের ঘর

# ---------------------------------------------------------------------------
# A WORK'S OWN DETAILS PANEL (WorkDetails.jsx)
#
# One panel serves a book and a Catalogue title, and it has three views: the
# fields, a lookup, and the field-by-field comparison a match is adopted
# through. The .info values are the dots beside each field.
# ---------------------------------------------------------------------------

# The three views.
common.work.details.title = খুঁটিনাটি
# On the header ✓ while nothing has been edited. Five words.
common.work.details.done.tip = সেভ করে বন্ধ করুন
common.work.people.done.tip = হয়ে গেছে
common.work.fetch.label = মেটাডেটা আনুন
common.work.lookup.back.aria = ঘরগুলোয় ফিরুন
common.work.lookup.pick.label = মিলটা বাছুন
common.work.lookup.info.title = মেটাডেটা আনুন
common.work.lookup.info.body = এখনো কিছু বদলায়নি। একটা মিল বাছলে আপনার তথ্যের পাশে সেটা দেখাবে, তারপর যে ঘরগুলো নিতে চান সেগুলোয় টিক দিন।
# {noun} is a book or a title, from unit.*.
common.work.delete.aria = এই {noun} মুছুন

# A supplier id field: it edits like any other and reads as a link.
common.work.id.placeholder = id লিখুন, বা মেটাডেটা আনুন
# bn: {source} is a supplier's name; the marker it would take differs by name, so
# the frame stays bare and adds সাইটে.
common.work.id.open.tip = {source} সাইটে খুলুন
# The id as it reads when it is not being edited. The arrow means "opens away".
common.work.id.display.label = #{n} ↗

work.ids.edit.label = বদলান
work.ids.edit.tip = সব আইডি বদলান
work.ids.no-page.tip = {source} — খোলার মতো কোনও পাতা নেই
work.ids.save.tip = আইডি আর লিংক একসঙ্গে সেভ করুন
work.ids.form.hint = এই ধরনের বই বা সিনেমা যেসব আইডি দিয়ে খোঁজা যায়। ফাঁকা থাকলে সেটা বাদ যায়।
work.grimmory.limited.title = গ্রিমরিতে {field}
work.grimmory.limited.range = গ্রিমরি এই মান রাখতে পারে না, তাই সবচেয়ে কাছেরটি রাখে। টিপ্পনী আসল মানটি রাখে, সিঙ্ক তা বদলাবে না।
work.grimmory.limited.length = গ্রিমরিতে এর চেয়ে কম জায়গা, তাই শুরুর অংশটুকু রাখে। টিপ্পনী পুরোটাই রাখে, সিঙ্ক তা কাটবে না।
work.grimmory.limited.circa = গ্রিমরিতে সালের জন্য "আনুমানিক" নেই, তাই সাধারণ সাল রাখে। টিপ্পনী "আনুমানিক" রাখে, সিঙ্ক তা মুছবে না।
work.grimmory.limited.precision = গ্রিমরি এই সংখ্যার কম অঙ্ক রাখে। টিপ্পনী ঠিক সংখ্যাটি রাখে, সিঙ্ক তা গোল করবে না।
work.grimmory.limited.server = টিপ্পনী যা পাঠিয়েছিল গ্রিমরি তার চেয়ে অন্য কিছু রেখেছে। টিপ্পনী নিজের মান রাখে, সিঙ্ক তা বদলাবে না।
work.ids.saved.field = আইডি
work.ids.both.saved.field = আইডি আর লিংক

# Saving. {field} is a field name, already lower-cased by the caller.
common.work.field-saved.toast = {field} সেভ হয়েছে
common.work.fields-saved.toast.one = 1টা ঘর সেভ হয়েছে
common.work.fields-saved.toast.other = {n}টা ঘর সেভ হয়েছে

# THE COMPARISON VIEW. Fields you have nothing in are pre-ticked; anything
# already filled starts unticked, so a match can never quietly overwrite you.
common.work.merge.back.aria = মিলগুলোয় ফিরুন
common.work.merge.info.title = কী কী রাখবেন
common.work.merge.info.body = ফাঁকা ঘরগুলোয় আগে থেকেই টিক থাকে; ভরা ঘরে টিক থাকে না — তাই আপনি টিক না দিলে আপনার লেখা কিছু বদলাবে না।
common.work.merge.all.aria = সব ঘর নিন
common.work.merge.all.tip = সবটাই নিন
common.work.merge.none.aria = কোনও ঘর নয়
common.work.merge.none.tip = কিছুই নয়
common.work.merge.empty = আপনার কাছে যা আছে, এই মিলটাও ঠিক তাই বলছে — বদলানোর কিছু নেই।
common.work.merge.row.tip = এই ঘরটা নিন
# The two columns of a comparison row: what you have, and what the match offers.
common.work.merge.yours.label = আপনার
common.work.merge.theirs.label = সূত্রের
# In the "yours" column when you have nothing there. Not "0", which is what an
# unset year actually stores.
common.work.merge.blank.label = এখনও কিছু নেই
common.work.merge.take.one = {n}টা ঘর নিন
common.work.merge.take.other = {n}টা ঘর নিন
common.work.merge.toast.one = {n}টা ঘর বদলাল
common.work.merge.toast.other = {n}টা ঘর বদলাল
# The all-in option on the Catalogue side: the CAST is the reason to reach for
# it, because a search result never carries one.
common.work.resync.label = আবার সব আনুন
common.work.resync.busy = সব আনা হচ্ছে…
common.work.resync.info.title = আবার সব আনুন
common.work.resync.info.body = এই উৎস থেকে পুরো তথ্য নতুন করে বসে — পোস্টার, অভিনেতা, ধরন, পরিচালক, বিবরণ। অভিনেতাদের তালিকা পেতে এটাই কাজের, কারণ খোঁজার ফলে সেটা আসে না।
common.work.resync.toast = সূত্র থেকে সব আবার আনা হল

# THE INFO DOT ON EACH BOOK FIELD.
book.field.author.info = এক লাইনে একাধিক লেখক লেখা যায়; সেটিংস › সংযোগ-এর বিভাজক চিহ্ন ঠিক করে কোথায় ভেঙে আলাদা মানুষ হবে।
book.field.translator.info = কে অনুবাদ করেছেন। লেখকের মতোই তাঁর নিজের পাতা হয়, এই বইয়ের পাতায় নাম থাকে — কিন্তু গ্রন্থাগারে বা উদ্ধৃতিতে নয়।
book.field.editor.info = কে সংকলন বা সম্পাদনা করেছেন — সংকলনে প্রায়ই এটাই আসল নাম। লেখকের লাইনের মতোই বিভাজক চিহ্ন খাটে।
book.field.series.info = বইটা কোন সিরিজের। গ্রন্থাগারে এই ধরে সাজানো যায়, আর পাশের নম্বর ধরে ক্রম ঠিক হয়।
book.field.isbn.info = 10 বা 13 অঙ্ক, হাইফেন থাকলেও চলে; 10 অঙ্কের ISBN 13 অঙ্কে রাখা হয়। বই খুঁজতে আর ভালো কভার বা বিবরণ পেতে লাগে।
book.field.subtitle.info = মলাটে শিরোনামের নিচের লাইন, যেমন "একটি উপন্যাস"। এটা এই সংস্করণের, তাই শিরোনাম থেকে আলাদা রাখা হয়।
book.field.publisher.info = আপনার কপি কারা ছেপেছে। Google Books আপনার সংস্করণ ধরে উত্তর দেয়, তাই সেটাই আগে; Open Library বইটার সব প্রকাশকের নাম দেয়।
book.field.pages.info = প্রকাশকের হিসেবে বইয়ের পাতার সংখ্যা। আপনি এখন কোন পাতায়, সেটা আলাদা — পড়ার অগ্রগতির সঙ্গে রাখা থাকে।
book.field.asin.info = Amazon-এর পণ্য-পরিচয়, যেকোনো কিন্ডল বইয়ের পাতায় থাকে। এটা থাকলে কোনো কী ছাড়াই কভার আনা যায়।
book.field.openlibrary-id.label = Open Library id
book.field.openlibrary-id.info = Open Library-র চাবি — ওদের URL-এর /works/OL…W বা /books/OL…M অংশ। এটা দিয়েই কভার আর প্রথম প্রকাশের সাল আসে। মুছতে ঘরটা ফাঁকা করুন।
book.field.google-id.label = Google Books id
book.field.google-id.info = Google Books-এর ভলিউম আইডি — URL-এ ?id=-এর পরের অংশ। এটা একটা নির্দিষ্ট সংস্করণ বোঝায়, তাই তথ্য আপনার কপির সঙ্গে মেলে। মুছতে ঘরটা ফাঁকা করুন।
book.fetch.info.body = Google Books, Open Library আর Amazon-এ খোঁজে, তারপর প্রতিটা ঘর মিলিয়ে দেখে যা চান শুধু সেটুকু নিতে দেয়।

# THE INFO DOT ON EACH CATALOGUE FIELD. A Catalogue row is a film, a show or a
# game, and the words change with the MEDIUM rather than with the screen.
film.field.media-type.info = শো-এর সংলাপে সিজন আর পর্ব থাকে; সিনেমা বা গেমে থাকে না। এটা বদলালে আগে রাখা লাইন সরে না।
film.field.publisher.info = যে সংস্থা গেমটা বাজারে এনেছে — যে স্টুডিও বানিয়েছে তারা নয়। পুরনো কোনো গেমে দুটো একই দেখালে আবার আনুন, আলাদা হয়ে যাবে।
film.field.series.info = এই সিনেমা বা শো কোন ফ্র্যাঞ্চাইজির।
film.field.tmdb-id.label = TMDB id
film.field.tmdb-id.info = TMDB-র URL-এ এই সিনেমার নম্বর। “মেটাডেটা আনুন”-এ মিল বাছলে নিজে থেকেই বসে, নয়তো লিখে দিন — একই নামের দুটো সিনেমা আইডিতেই আলাদা হয়। মুছতে ঘরটা ফাঁকা করুন।
film.field.tvdb-id.label = TheTVDB id
film.field.tvdb-id.info = TheTVDB-র আইডি, একইভাবে বসে। না দিলেও চলে, তবে লম্বা চলা শো-এর জন্য প্রায়ই এটাই ভালো।
film.field.imdb-id.label = IMDb id
film.field.imdb-id.info = IMDb-র URL-এ tt দিয়ে শুরু নম্বরটা। শুধু রেখে দেওয়ার জন্য — IMDb-র খোলা API নেই, তাই এটা দিয়ে কিছু আনা হয় না।
film.field.igdb-id.label = IGDB id
film.field.igdb-id.info = IGDB-তে এই গেমের আইডি। “মেটাডেটা আনুন”-এ মিল বাছলে নিজে থেকেই বসে, নয়তো লিখে দিন — একই নামের গেম এতেই আলাদা হয়। মুছতে ঘরটা ফাঁকা করুন।
film.fetch.info.body = TMDB আর TheTVDB-তে খোঁজে, প্রতিটা ঘর আপনার তথ্যের পাশে দেখায়। আলাদা ঘর নিতে পারেন, বা উৎস থেকে সব নতুন করে আনতে পারেন।

# THE THREE THINGS A CATALOGUE ROW CAN BE. One list, so the display and the
# picker cannot offer different sets. "movie" is the stored token; the WORD is
# Film, because that is what a reader calls it.
vocab.kind.movie.label = সিনেমা
vocab.quote-kind.unset.label = (দেওয়া নেই)
vocab.quote-kind.speech.label = ভাষণ
vocab.quote-kind.letter.label = চিঠি
vocab.quote-kind.essay.label = প্রবন্ধ
vocab.quote-kind.poem.label = কবিতা
vocab.quote-kind.song.label = গান
vocab.quote-kind.proverb.label = প্রবাদ
vocab.quote-kind.other.label = অন্যান্য
quote.attribution.letter-to = {name}-কে লেখা চিঠি
quote.attribution.essay-at = “{title}”, {locator}
quote.attribution.titled = “{title}”
quote.attribution.piece-from = {work} থেকে {name}
quote.attribution.from = {work} থেকে
quote.attribution.language-proverb = {language} প্রবাদ
vocab.kind.show.label = শো
vocab.kind.game.label = গেম

# The suppliers a work can be looked up on. ⚠ PROPER NOUNS — do not translate.
vocab.source.imdb.label = IMDb
vocab.source.igdb.label = IGDB

# Field labels this panel needs that no other screen names. A show has a
# CREATOR where a film has a director; a game has a STUDIO, and its franchise is
# a series where a film's is a collection.
common.field.publisher.label = প্রকাশক
common.field.collection.label = সিরিজ
common.field.collection-no.label = সিরিজে নম্বর
common.field.cover.label = কভার
common.field.poster.label = পোস্টার

error.sync.source = সূত্র থেকে আনা গেল না
error.validate.title-required = একটা নাম দিতে হবে

# ---------------------------------------------------------------------------
# THE ＋ SURFACE (AddSurface.jsx) — the one way into the library.
#
# Three tabs: look one up, capture a quote, import a file. capture.* is the
# screen key the route already uses for it.
# ---------------------------------------------------------------------------

# The ＋ surface's own title, per tab.
capture.dialog.aria = গ্রন্থাগারে যোগ করুন
# The three tabs. The SHORT set is what fits a phone's three-segment slider —
# keep those to one word.
# ---- the add surface (the chooser and its doors) ---------------------------
# দরজার নামগুলো এখানে নেই — সেগুলো \`vocab.kind.*\` আর \`vocab.quote-kind.*\` থেকে আসে,
# যাতে প্যানেল আর কার্ড আলাদা কথা না বলে।
add.chooser.title = কী যোগ করছেন?
add.chooser.prose = একটা বেছে নিন, প্যানেলটা তারই ফর্ম হয়ে যাবে। যে ঘরগুলো ওই জিনিসটার দরকার, শুধু সেগুলোই থাকবে।
add.mode.work.label = একটা উৎস
add.mode.board.label = একটা বোর্ড
add.mode.anthology.label = একটা সংকলন
add.mode.quote.label = একটা উদ্ধৃতি
add.mode.import.label = ফাইল
add.mode.work.title = একটা উৎস
add.mode.board.title = একটা বোর্ড
add.mode.anthology.title = একটা সংকলন
add.mode.quote.title = একটা উদ্ধৃতি
add.mode.import.title = ফাইল
add.mode.work.which.label = কোন উৎস
add.mode.work.last.label = শেষবার
add.mode.board.which.label = কোন বোর্ড
add.mode.board.new.label = নতুন বোর্ড
add.mode.board.none.prose = এখনও কোনও বোর্ড নেই — একটা বানান, উদ্ধৃতিগুলো সেখানেই জমা হবে।
add.mode.anthology.held.prose = এখান থেকে সংকলনে যোগ করা এখনও চালু হয়নি। সংকলনের নিজের পাতা থেকে যোগ করুন।
add.door.which.label = কী ধরনের উদ্ধৃতি
add.back.label = তালিকায় ফিরুন
add.back.tip = অন্য কিছু যোগ করুন
add.door.board.label = বোর্ড
add.door.annotation.label = বই থেকে
add.door.dialogue.label = পর্দা থেকে
add.door.import.label = ফাইল ফেলে দিন
add.form.show-all.label = সব ঘর দেখান
add.form.show-all.hide.label = কম দরকারি ঘরগুলো লুকান
add.field.speaker.said.label = যিনি বলেছেন
add.field.speaker.wrote.label = যিনি লিখেছেন
add.field.recipient.label = যাঁকে পাঠানো
add.field.locator.page.label = পাতা
add.field.locator.stanza.label = স্তবক বা লাইন
add.field.work-title.source.label = যেখান থেকে নেওয়া
add.field.work-title.title.label = নাম
add.field.work-title.collection.label = সংকলন
add.field.work-title.album.label = বই / ছবি / অ্যালবাম
add.form.timestamp-end.placeholder = যেমন 01:13:02
add.form.dlc.placeholder = যেমন Blood and Wine
add.form.source-author.placeholder = যিনি মূল লেখাটা লিখেছেন বা সম্পাদনা করেছেন
common.field.timestamp-end.label = শেষ হয়
common.field.dlc.label = ডিএলসি
common.field.source-author.label = মূল লেখক

# On the ✓ when a must-fill field is empty and nothing more specific applies.
capture.save.blocked.tip = দরকারি ঘরগুলো ভরুন
capture.close.tip = সেভ না করে বন্ধ করুন

# THE FOUR KINDS the ＋ can add. A book goes to the Library; a film, a show and
# a game all go to the Catalogue.
vocab.kind.book.label = বই
capture.lookup.kind.aria = কী যোগ করবেন
# The search box, worded for whichever kind is chosen.
capture.lookup.book.placeholder = ISBN বা বইয়ের নাম
capture.lookup.film.placeholder = সিনেমার নাম
capture.lookup.show.placeholder = শো-র নাম
capture.lookup.game.placeholder = গেমের নাম
capture.lookup.year.placeholder = সাল
capture.lookup.year.aria = সাল (ঐচ্ছিক)
capture.lookup.search.label = খুঁজুন
capture.lookup.search.busy = খোঁজা হচ্ছে…
capture.lookup.empty = কিছু মিলল না
# Where a group of printings disagree on everything but the title.
capture.lookup.edition.none.label = সংস্করণের খবর নেই
# ⚠ NAMES A SUPPLIER AND A SETTING. A game still searches WITHOUT a key — this
# says what you are getting rather than that the lookup is off.
capture.lookup.nokey.game = IGDB-র চাবি নেই — তাই Wikidata-য় খোঁজা হচ্ছে, সেখানে কভার প্রায় থাকে না। পুরো তথ্য পেতে সেটিংস › সংযোগ-এ Twitch-এর client id আর secret দিন; “নিজে হাতে যোগ করুন” সবসময় চলে।
capture.lookup.nokey.film = সিনেমা খোঁজার চাবি বসানো নেই — নিচের “নিজে হাতে যোগ করুন” সবসময়ই চলে।
# The two doors to hand entry: a real button once the lookup has let you down,
# and a link that is always there.
capture.lookup.manual.button.label = ＋ বরং নিজে হাতে যোগ করুন
capture.lookup.manual.link.label = ＋ খোঁজা থাক — নিজে হাতে যোগ করুন
# The hand-entry popup, per kind.
capture.manual.book.title = বই নিজে হাতে যোগ করুন
capture.manual.film.title = সিনেমা নিজে হাতে যোগ করুন
capture.manual.show.title = শো নিজে হাতে যোগ করুন
capture.manual.game.title = গেম নিজে হাতে যোগ করুন

# THE WORK PICKER — type to filter every book and title in the library. The
# last row quick-creates the work from whatever you typed.
capture.picker.placeholder = বই, সিনেমা, শো আর গেমের মধ্যে খুঁজুন…
capture.picker.change.label = বদলান
# {title} is what you typed, in quotes. The second form is for an empty box.
capture.picker.create.label = ＋ {title} যোগ করুন — বই, সিনেমা, শো বা গেম
capture.picker.create.blank.label = ＋ নতুন বই, সিনেমা, শো বা গেম যোগ করুন

# THE CAPTURE FORM.
# The label above the work picker, and the chip that turns the picker off.
capture.form.quote.placeholder = রেখে দেওয়ার মতো বাক্যটা…
capture.form.note.placeholder = মার্জিনে আপনার নোট (হাতের লেখায় দেখাবে)
capture.form.timestamp.placeholder = যেমন 01:12:40
capture.form.season.placeholder = যেমন 2
capture.form.episode.placeholder = যেমন 5
capture.form.chapter-no.placeholder = যেমন 7
capture.form.chapter-name.placeholder = ঐচ্ছিক
capture.form.location.placeholder = যেমন 142
# This field takes NAMES SEPARATED BY COMMAS rather than one tag at a time.
# Under the fields when Save is greyed: {reason} is one of the must-fill
# messages below, and this sentence completes it.
capture.form.missing.hint = {reason} — তবেই সেভ হবে।

# One toast per kind of capture, because which one landed is worth knowing.
capture.toast.annotation = উদ্ধৃতি তুলে রাখা হল
capture.toast.dialogue = সংলাপ তুলে রাখা হল
capture.toast.quote = উক্তি তুলে রাখা হল

# What must be filled before a capture can save. Each doubles as the tooltip on
# the greyed ✓, so each has to make sense on its own.
# bn: Each of these is both the greyed ✓'s tooltip and the front half of
# capture.form.missing.hint ("… — তবেই সেভ হবে।"), so each is an imperative.
error.validate.quote-words = উদ্ধৃতির কথাগুলো লিখুন
error.validate.quote-or-note = একটা উদ্ধৃতি বা একটা নোট লিখুন
error.validate.target-required = একটা বই, সিনেমা, শো বা গেম বাছুন
error.validate.season-required = এপিসোড দিলে সিজনটাও দিন

error.lookup.failed = খুঁজে পাওয়া গেল না
# The server's sentences for a lookup that failed, said again here so they follow the language.
error.lookup.retry = খোঁজা গেল না — একটু পরে আবার চেষ্টা করুন
error.lookup.book = বই খোঁজা গেল না
error.lookup.movie = সিনেমা খোঁজা গেল না
error.lookup.game = গেম খোঁজা গেল না
error.lookup.quota = Google Books-এর ভাগ করা কোটা ফুরিয়ে গেছে — সেটিংস › সংযোগ-এ একটা বিনামূল্যের চাবি যোগ করুন
error.lookup.books-quota = Google Books-এর বিনামূল্যের ভাগ করা কোটা আজকের মতো ফুরিয়ে গেছে, আর Open Library-তেও কিছু মেলেনি। সেটিংস › সংযোগ-এ নিজের বিনামূল্যের Google Books API চাবি যোগ করুন — সঙ্গে সঙ্গেই হয়ে যায়, আর কোটা হবে আপনার নিজের।
error.lookup.books-key = আপনার Google Books API চাবিটা নেওয়া হয়নি বা তার কোটা ফুরিয়েছে, আর Open Library-তেও কিছু মেলেনি। সেটিংস › সংযোগ-এ চাবিটা দেখে নিন।
error.lookup.show = শো খোঁজা গেল না
error.lookup.tmdb = TMDB-তে খোঁজা গেল না
error.lookup.tvdb = TheTVDB-তে খোঁজা গেল না
error.lookup.igdb = IGDB-তে খোঁজা গেল না
error.lookup.wikidata-record = Wikidata-র ওই রেকর্ডটা পড়া গেল না
error.lookup.igdb-id = ওই IGDB id দিয়ে কোনও গেম মিলল না
error.lookup.tmdb-rejected.token = TMDB চাবিটা নেয়নি। v4 টোকেন 'ey' দিয়ে শুরু হয় — সেটিংস › সংযোগ-এ v3 API চাবিটা বসান (অ্যাকাউন্টের ইউজারনেম নয়), নয়তো টোকেনটা আবার দেখে নিন।
error.lookup.tmdb-rejected = TMDB চাবিটা নেয়নি — সেটিংস › সংযোগ-এ আবার দেখে নিন
error.lookup.tmdb-rejected.stop = TMDB চাবিটা নেয়নি — সেটিংস › সংযোগ-এ আবার দেখে নিন।
error.lookup.tvdb-rejected = TheTVDB চাবিটা নেয়নি — সেটিংস › সংযোগ-এ আবার দেখে নিন
error.lookup.tvdb-rejected.stop = TheTVDB চাবিটা নেয়নি — সেটিংস › সংযোগ-এ আবার দেখে নিন।
error.lookup.tvdb-warning = TheTVDB চাবিটা নেয়নি, তাই এই ফলগুলো TMDB-র। বিনামূল্যের (user-supported) TheTVDB চাবিতে আপনার Subscriber PIN-ও লাগে — সেটিংস › সংযোগ-এ দিন।
error.lookup.igdb-rejected.twitch = IGDB client id আর secret নেয়নি। client id ভুল হোক বা secret, Twitch একই উত্তর দেয় — তাই সেটিংস › সংযোগ-এ দুটোই আবার দেখে নিন।
error.lookup.igdb-rejected = IGDB client id আর secret নেয়নি — সেটিংস › সংযোগ-এ দুটোই আবার দেখে নিন
error.lookup.no-movie-source = সিনেমা বা শো-র কোনও উৎস বসানো নেই — সেটিংস › সংযোগ-এ একটা TheTVDB চাবি (এটাই ডিফল্ট) বা TMDB চাবি যোগ করুন
error.lookup.no-tmdb-key = TMDB API চাবি বসানো নেই (সেটিংস › সংযোগ-এ একটা যোগ করুন)
error.lookup.no-tvdb-key = TheTVDB API চাবি বসানো নেই (সেটিংস › সংযোগ-এ একটা চাবি সেভ করুন)
error.lookup.no-tvdb-key.cast = কোনও TheTVDB চাবি বসানো নেই
error.lookup.no-tvdb-id = এই শিরোনামে TheTVDB id নেই — একটা বসান, নয়তো আগে খুঁজে মিলিয়ে নিন
error.lookup.no-igdb-key = IGDB-র জন্য Twitch-এর client id আর secret দুটোই লাগে (সেটিংস › সংযোগ-এ দুটোই যোগ করুন)
error.lookup.company-links = কোম্পানির লিংক আসে IGDB থেকে — আগে সেটিংস › সংযোগ-এ IGDB client id আর secret যোগ করুন
error.lookup.people-links = এই লিংকগুলো আসে TMDB থেকে — আগে সেটিংস › সংযোগ-এ একটা TMDB চাবি যোগ করুন
error.add.book = বই যোগ করা গেল না
error.add.title = টাইটেল যোগ করা গেল না
error.enrich.title = টাইটেলটার মেটাডেটা আনা গেল না

# Placeholders shared with the Quotes screen's own form.
common.field.speaker.placeholder = কে বলেছেন
common.field.character.placeholder = কে বলছে

# ---------------------------------------------------------------------------
# STATS (StatsPage.jsx)
#
# EVERYTHING NAMED ON THIS SCREEN IS A DOORWAY, not a read-out: a calendar dot,
# a breakdown row, a superlative tile and a top tag all click through to Search.
# ---------------------------------------------------------------------------












# The box itself.
search.clear.label = খোঁজা মুছে দিন

# ---------------------------------------------------------------------------
# SEARCH (SearchPage.jsx)
#
# Results come back FACETED BY WHAT MATCHED and render as one section per
# facet. Every section heading is "<name> · <count>", which is one key with two
# holes so another language can punctuate it its own way.
# ---------------------------------------------------------------------------

search.box.placeholder = আপনার সংগ্রহে খুঁজুন
search.box.aria = খোঁজ
# What the box's list of fields calls each one. The thing to type beside it
# (tag:love) is grammar and is not in this file.
search.field.tag.label = ট্যাগ
search.field.colour.label = রং
search.field.author.label = লেখক
search.field.speaker.label = বক্তা
search.field.language.label = ভাষা
search.field.actor.label = অভিনেতা
search.field.character.label = চরিত্র
search.field.director.label = পরিচালক
# A game's studio, filtered as director: is. A studio is not a director.
search.field.studio.label = স্টুডিও
search.field.genre.label = ঘরানা
search.field.series.label = সিরিজ
search.field.shelf.label = তাক
search.field.year.label = সাল
search.field.favourite.label = প্রিয়
search.field.note.label = নোট আছে
search.field.wishlist.label = উইশলিস্টে আছে
search.field.book.label = বই
search.field.movie.label = সিনেমা, শো বা গেম
# The dropdown's "show me another five" row.
search.box.more.label = আরও ({n})
# A facet already applied, as a removable pill.
search.chip.remove.tip = {field} সরান
search.chip.remove.aria = {name} সরান

# WHAT to search. "All" is everything; the rest narrow to one kind.
search.scope.all.label = সব
search.scope.all.tip = সব জায়গায় খুঁজুন
search.scope.books.label = বই
search.scope.annotations.label = উদ্ধৃতি
search.scope.movies.label = সিনেমা
search.scope.dialogues.label = সংলাপ
search.scope.quotes.label = উক্তি
# {name} is the scope, already lower-cased.
search.scope.only.tip = শুধু {name} খুঁজুন

# The filter sheet.
search.filters.label = ফিল্টার
search.filters.count.label = ফিল্টার · {n}
search.filters.tip = ট্যাগ, লেখক, চরিত্র ধরে কমিয়ে আনুন
search.filters.title = খোঁজ কমিয়ে আনুন
# Above the facet groups. tag: author: character: are the typed grammar.
search.filters.type.hint = বা বাক্সেই লিখে দিন: {em1} {em2} {em3}।
# HOW TWO VALUES OF ONE FIELD COMBINE, written down rather than discovered: two
# tags narrow, two authors widen, and a yes/no field can only be one or the other.
search.filters.combine.and = সবগুলো মিলতে হবে
search.filters.combine.or = যে কোনও একটা মিললেই চলে
search.filters.combine.exclusive = হয় এটা, নয় ওটা
search.filters.narrow.placeholder = {field} ফিল্টার করুন…
search.filters.narrow.aria = {field} ফিল্টার করুন
# Said in place of the values when none of them would find anything.
search.filters.none.hint = এই খোঁজে মেলার মতো এখানে কিছু নেই।
search.filters.clear.label = সব তুলে দিন

# The two empty states, which are different questions. The first is "you have
# not typed anything"; the second is "there is nothing there".
search.results.empty.prompt = লিখতে শুরু করুন — বই, উদ্ধৃতি, সিনেমা আর সংলাপে খোঁজ চলবে
# {query} names the WHOLE question — the words AND the chips — because with
# filters up, "no results for “”" would be reporting an empty search.
search.results.none = “{query}” — কিছু মিলল না
search.results.none.scope = {name} বিভাগে “{query}” মিলল না
search.results.clear.label = খোঁজ মুছুন
search.results.drop-filters.label = ফিল্টার তুলে দিন
search.results.everything.label = সব জায়গায় খুঁজুন
# The server ran a fuzzy pass because the exact query had no hits at all.
search.results.corrected = হুবহু কিছু মিলল না — “{query}” ধরে যা মিলল, তাই দেখানো হচ্ছে

# THE SECTION HEADINGS. {name} is the section, {n} its hit count.
search.section.heading = {name} · {n}
search.section.books.title = বই
search.section.movies.title = সিনেমা
search.section.annotations.title = উদ্ধৃতি
search.section.dialogues.title = সংলাপ
search.section.quotes.title = উক্তি
search.section.authors.title = লেখক
search.section.directors.title = পরিচালক
# Game studios the words matched, beside Directors.
search.section.studios.title = স্টুডিও
search.section.actors.title = অভিনেতা
search.section.characters.title = চরিত্র
search.section.speakers.title = বক্তা
search.section.notes.title = নোট
search.section.tags.title = ট্যাগ
search.section.genres.title = ঘরানা
# A decade section names the decade as well as the count.
search.section.decade.title = দশক · {name} · {n}
# Everything added on one day — the Stats calendar's dot target. {date} is
# already formatted by the device.
search.section.date.title = {date} তারিখে যোগ করা · {n}
# A character chip: pressing it narrows the search to everything they say.
search.character.all.tip = {name} যা যা বলে

# Group the results, the same five dimensions the Library offers.
search.group.none.label = ভাগ নেই
search.group.series.label = সিরিজ
search.group.author.label = লেখক
search.group.decade.label = দশক
search.group.genre.label = ঘরানা
# The catch-all group heading where the credit is missing.
search.group.residual.author.label = লেখক অজানা
search.group.residual.director.label = পরিচালক অজানা
# The same catch-all for games, and for a group holding films and games both.
search.group.residual.studio.label = স্টুডিও অজানা
search.group.residual.director-or-studio.label = পরিচালক বা স্টুডিও অজানা



# One search hit opened in place.
search.hit.title.fallback = উদ্ধৃতি
search.hit.open.book.label = বই খুলুন
search.hit.open.film.label = সিনেমা খুলুন
search.hit.open.show.label = শো খুলুন
search.hit.open.game.label = গেম খুলুন
search.hit.gone = এই উদ্ধৃতিটা আর নেই
search.hit.work.tip = উৎসটা খুলুন
search.hit.work.aria = {title} খুলুন


error.search.failed = খুঁজে পাওয়া গেল না
error.bulk.failed = একসঙ্গে কাজটা করা গেল না

# ---------------------------------------------------------------------------
# THE LIBRARY (Library.jsx) — books, and every highlight kept from them.
#
# book.* is the book's own page; library.* is the board of them.
# ---------------------------------------------------------------------------

# The board.
library.board.empty = এখনও কোনও বই নেই — উপরের বারের ＋ দিয়ে একটা যোগ করুন
library.board.nomatch = এই ফিল্টারে কোনও বই মিলল না

# Sort, and group.
library.sort.recent.label = নতুন আগে
library.sort.title.label = নাম

# Exporting the board.
library.export.confirm.title = গ্রন্থাগার এক্সপোর্ট
library.export.confirm.body = চোখের সামনের {a} · {b} একটাই Markdown ফাইলে এক্সপোর্ট হবে। টিপ্পনীতে আবার ইমপোর্ট করা যায়।

# A BOOK'S OWN PAGE.
book.title.fallback = নামহীন
book.export.label = .md এক্সপোর্ট
book.practise.aria = এই বইটা ঝালিয়ে নিন
book.practise.menu.label = এই বইটা ঝালিয়ে নিন
book.practise.tip = এই বই নিয়ে অনুশীলনী হোক
book.details.tip = খুঁটিনাটি আর মেটাডেটা
book.toast.deleted = বই মোছা হয়েছে
# The role labels beside a second or third credit on a book's page. An
# UNLABELLED name reads as the author, so these two are always labelled.
book.credit.translator.label = অনু.
book.credit.editor.label = সম্পা.
# The kind row above a work's title, when the edition you hold is a translation:
# the language it was WRITTEN in, beside the language it is printed in. Marked,
# because two bare language names side by side say nothing about which is which.
book.hero.language.original = মূল {name}
common.hero.year.tip = {year} সালের সবকিছু
common.hero.series.tip = {name}-এর সবকিছু
# The date-confirm dialog's own word for what just happened to the shelf.
book.shelf.started.label = পড়া শুরু
book.shelf.abandoned.label = ছেড়ে দেওয়া
book.shelf.finished.label = পড়া শেষ
book.shelf.cap.past.label = পড়া শেষ

# The hand-entry and edit forms for a book.
book.form.edit.title = বই এডিট করুন
# Under the form when the ✓ in the header is greyed. A disabled icon cannot say
# why, so this line does. Its twin on the film form is film.form.missing.hint: one
# sentence per form, because the word for "title" is not the same in both.
book.form.missing.hint = সেভ করতে বইয়ের নাম লাগবে।
book.form.translator.placeholder = অনুবাদটা কার
book.form.editor.placeholder = কে সম্পাদনা করেছেন
book.form.series.placeholder = যেমন Discworld
book.form.series-no.placeholder = যেমন 5

# ONE HIGHLIGHT, as a card. This card is drawn on four screens, so common.*.
common.quote.speaker.tip = {name} বলেছেন — চরিত্রটা খুলুন
# The other chips on a line: named on it, but not the one the app has stored as
# having spoken it, so there is no record to open behind them.
common.quote.named.tip = এই লাইনে {name}-এর নাম আছে
common.quote.edit.title = উদ্ধৃতি এডিট করুন
# The chapter and page locator under a highlight. ⚠ "CH." here is spelled the
# same way the Markdown export writes a chapter heading and the importer reads
# it back — see text.js. Changing it breaks the round trip.
common.locator.chapter.label = অধ্যা. {name}


# The highlights board on a book's page.
book.quotes.counts.shown = {a} · {n}টা দেখাচ্ছে
book.quotes.filter.title = উদ্ধৃতি ফিল্টার করুন
book.quotes.capture.label = ＋ একটা উদ্ধৃতি তুলে রাখুন
book.quotes.empty = এখনও কোনও উদ্ধৃতি নেই। “একটা উদ্ধৃতি তুলে রাখুন” চাপুন।
book.quotes.nomatch = এই ফিল্টারে কোনও উদ্ধৃতি মিলল না
book.quotes.delete.confirm = এই উদ্ধৃতিটা মুছবেন?

# The highlight form.
book.quote.form.character.placeholder = কে বলছে — যদি কেউ বলে থাকে
book.quote.form.chapter-no.placeholder = যেমন 7
book.quote.form.location.placeholder = যেমন 1042

error.validate.title-required.lower = নাম লাগবে
error.save.annotation = উদ্ধৃতিটা সেভ করা গেল না

# ---------------------------------------------------------------------------
# THE CATALOGUE (Movies.jsx) — films, shows and games, and their dialogue.
#
# All three are one kind of row split by media_type, so most words here have to
# work for all three. film.* is a title's own page; movies.* is the board.
# ---------------------------------------------------------------------------

# The board. ⚠ The page title says "Movies & Shows" and predates games.
movies.header.title = সিনেমা আর শো
movies.board.empty = এখনও কোনও টাইটেল নেই — TMDB/TVDB-তে খুঁজে নিন, বা নিজে হাতে যোগ করুন।
movies.board.nomatch = এই ফিল্টারে কোনও টাইটেল মিলল না


# Sort, and group. "Titles" means UNGROUPED; a film's franchise is a COLLECTION
# where a book's is a series.
movies.sort.recent.label = নতুন আগে
movies.sort.title.label = নাম

# Exporting the board. Counted PER MEDIUM, because a game tallied as a movie is
# a dialog that lies about what it is going to write.
movies.export.confirm.title = ক্যাটালগ এক্সপোর্ট
movies.export.confirm.body = চোখের সামনের {a} একটাই Markdown ফাইলে এক্সপোর্ট হবে।
movies.export.count.none = 0টা টাইটেল
movies.export.count.movies.one = {n}টা সিনেমা
movies.export.count.movies.other = {n}টা সিনেমা
movies.export.count.shows.one = {n}টা শো
movies.export.count.shows.other = {n}টা শো
movies.export.count.games.one = {n}টা গেম
movies.export.count.games.other = {n}টা গেম

# A LOOKUP THAT FOUND SOMETHING YOU ALREADY HAVE. The two ways out are named
# rather than implied: fill the gaps in what you have, or keep them apart.
movies.duplicate.lead = “{name}” নামে একটা টাইটেল আপনার আছে। এই মেটাডেটা দিয়ে সেটারই শূন্যস্থান পূরণ করুন (সংলাপগুলো থেকে যাবে), নয়তো “{title}” আলাদা টাইটেল হিসেবে যোগ করুন।
movies.duplicate.poster.yes = পোস্টার আছে
movies.duplicate.poster.no = পোস্টার নেই
movies.duplicate.enrich.label = এটারই শূন্যস্থান পূরণ করুন
movies.duplicate.separate.label = আলাদা টাইটেল হিসেবে যোগ করুন
books.duplicate.lead = “{title}” নামে একটা বই আপনার আছে। তবু এটাকে আলাদা বই হিসেবে যোগ করবেন?
books.duplicate.separate.label = তবু যোগ করুন

# The hand-entry and edit forms for a Catalogue title.
film.form.edit.title = টাইটেল এডিট করুন
film.form.title.placeholder = নাম (দিতেই হবে)
film.form.publisher.placeholder = প্রকাশক
film.form.year.placeholder = সাল
film.form.series.placeholder = সিরিজ
film.form.series-no.placeholder = সিরিজে নম্বর
film.form.description.placeholder = বিবরণ
film.form.tmdb-id.placeholder = TMDB id
film.form.tvdb-id.placeholder = TheTVDB id
# Under the form when the ✓ in the header is greyed. A disabled icon cannot say
# why, so this line does.
film.form.missing.hint = সেভ করতে নাম লাগবে।
# Above the picker the re-sync opens, saying what picking a row will overwrite.
film.resync.pick.label = ঠিক টাইটেলটা বাছুন — খুঁটিনাটি, কাস্ট আর পোস্টার বদলে যাবে
# The Movie | Show | Game switch. ⚠ "Movie" here, not "Film" — it is the word
# this one control has always used.
film.form.media.aria = ধরন
film.form.media.movie.label = সিনেমা

# A TITLE'S OWN PAGE.
film.title.fallback = নামহীন
film.export.label = .md এক্সপোর্ট
film.practise.aria = এই টাইটেলটা ঝালিয়ে নিন
film.practise.menu.label = এই টাইটেলটা ঝালিয়ে নিন
film.practise.tip = এই টাইটেল নিয়ে অনুশীলনী হোক
film.details.tip = খুঁটিনাটি আর মেটাডেটা
film.toast.deleted = টাইটেল মোছা হয়েছে
# The mono credit line under a title. ⚠ SMALL CAPS IN A NARROW SLOT.
film.credit.publisher.label = প্রকা.
film.credit.actor.label = অভিনয়ে
# The date-confirm dialog's word for what just happened to the shelf.
film.shelf.started.label = দেখা শুরু
film.shelf.abandoned.label = ছেড়ে দেওয়া
film.shelf.finished.label = দেখা শেষ
film.shelf.cap.past.label = দেখা শেষ

# The dialogue board on a title's page.
film.lines.filter.title = সংলাপ ফিল্টার করুন
film.lines.filter.tag.all.label = সব ট্যাগ
film.lines.capture.label = ＋ একটা সংলাপ তুলে রাখুন
film.lines.empty = এখনও কোনও সংলাপ নেই। “একটা সংলাপ তুলে রাখুন” চাপুন।
film.lines.nomatch = এই ফিল্টারে কোনও সংলাপ মিলল না।
film.lines.delete.confirm = এই সংলাপটা মুছবেন?


# ONE FILM LINE, as a card. Drawn on four screens, so common.*.
common.dialogue.edit.title = সংলাপ এডিট করুন

# The dialogue form.
film.line.form.quote.placeholder = সংলাপ (দিতেই হবে)
film.line.form.characters.placeholder = চরিত্র যোগ করুন… (কাস্ট থেকে বাছা যায়)
film.line.form.characters.aria = চরিত্র
film.line.form.season.placeholder = সিজন
film.line.form.season.tip = সিজন (না জানলে ফাঁকা রাখুন)
film.line.form.episode.placeholder = এপিসোড
film.line.form.episode.tip = এপিসোড (সিজন লাগবে)
# HH:MM:SS is a time format rather than words — keep the shape.
film.line.form.timestamp.placeholder = HH:MM:SS
film.line.form.timestamp.tip = সময়

error.validate.line-required = সংলাপটা তো লিখতেই হবে
error.save.dialogue = সংলাপ সেভ করা গেল না

# The countable nouns the Catalogue counts in.
unit.line.one = সংলাপ
unit.line.other = সংলাপ



# One more countable noun, for the studio whose credits are games.
unit.game.one = গেম
unit.game.other = গেম

bin.title = ডাস্টবিন
bin.kind.annotation.label = উদ্ধৃতি
bin.kind.dialogue.label = সংলাপ
bin.kind.quote.label = উক্তি
# ---------------------------------------------------------------------------
# STRAY MARKS — CleanupPage.jsx. What a quote picked up on its way in. The page
# spans all three kinds, so §2.5's umbrella উদ্ধৃতি is the word throughout —
# never দাগ, সংলাপ or উক্তি, which belong to one screen each.
#
# NOTHING HERE IS AN INSTRUCTION. The page reports and never edits, so every
# label names what was FOUND rather than what to do about it.
# ---------------------------------------------------------------------------
checks.title = যাচাইকরণ
checks.tab.aria = যাচাইকরণের ভাগ
checks.tab.marks.label = বাড়তি চিহ্ন
checks.tab.files.label = ফাইল
checks.tab.people.label = মানুষ
checks.files.empty = এখানে কিছু অপেক্ষায় নেই। খোঁজায় আপনার কাজের জন্য পাওয়া ফাইল, আর ফাইলের প্রস্তাব করা সময়, জায়গা ও সংশোধন এই ট্যাবে আসবে।
checks.people.intro = এই নামগুলোয় একাধিক মানুষ আছেন, আর আপনার লাইব্রেরি থেকে বোঝা যাচ্ছে না কোনজন। আপনি বেছে না দিলে কিছু ভরা হবে না।
checks.people.empty = কিছু অপেক্ষায় নেই।
checks.people.possible = {n} জন হতে পারেন
checks.people.count.word = অপেক্ষায়

cleanup.title = বাড়তি চিহ্ন
# Beside the title: how many quotes were read, so “nothing found” is
# distinguishable from “nothing looked at”.
cleanup.counts.open = {m}টা {noun}র মধ্যে {n}টা দেখার
cleanup.counts.ignored = {m}টা {noun}র মধ্যে {n}টায় বাতিল করা দাগ
cleanup.counts.truncated = {n}টা দেখানো হচ্ছে, {m}টা {noun} পড়া হয়েছে
cleanup.info.title = বাড়তি চিহ্ন
cleanup.info.body = উদ্ধৃতি যে পাতা থেকে এসেছে, সেখানকার বাড়তি চিহ্ন খুঁজে দেয় — ফাঁকা জায়গা, পাতার নম্বর, পাদটীকার চিহ্ন। আপনি মেনে না নেওয়া পর্যন্ত কিছু বদলায় না; কিছু ধরা পড়া জিনিস আসলে লেখারই অংশ, তাই প্রতিটা দেখে নিন।
cleanup.state.loading = সব উদ্ধৃতি পড়া হচ্ছে…
cleanup.state.clean = দেখার কিছু নেই — প্রতিটা উদ্ধৃতি যেমন লেখা, তেমনই আছে
cleanup.state.clean-rule = এই নিয়মে কিছু পাওয়া যায়নি
# When the cap was reached. A silently shortened list is indistinguishable from a
# clean library, so the page says it out loud.
cleanup.state.truncated = প্রথম {count} — কয়েকটা সামলে নিয়ে বাকিগুলোর জন্য আবার দেখুন
# THE RULES, one label and one line each. The label names what was found, never
# what to do about it: nothing here fixes anything.
cleanup.rule.invisible.label = অদৃশ্য অক্ষর
cleanup.rule.invisible.body = চোখে পড়ে না এমন ফাঁকা জায়গা বা হাইফেন — HTML থেকে, দুপাশ সমান করা PDF থেকে, বা দুই লাইনে ভাঙা শব্দ থেকে।
cleanup.rule.edge-space.label = দুপ্রান্তে স্পেস
cleanup.rule.edge-space.body = উদ্ধৃতির শুরুতে বা শেষে একটা স্পেস — কার্ড সেটা লুকিয়ে রাখে, খোঁজ রাখে না।
cleanup.rule.double-space.label = জোড়া স্পেস
cleanup.rule.double-space.body = পরপর দুই বা তার বেশি ফাঁকা জায়গা — দুপাশ সমান করা লেখা থেকে, বা দাঁড়ির পরে ইচ্ছে করেই দেওয়া।
cleanup.rule.space-before-punctuation.label = যতিচিহ্নের আগে স্পেস
cleanup.rule.space-before-punctuation.body = কমা, দাঁড়ি বা বন্ধনীর ঠিক আগে একটা স্পেস। ফরাসি ভাষায় এটা ইচ্ছে করেই দেওয়া হয়।
cleanup.rule.reference-mark.label = পাদটীকার নম্বর
cleanup.rule.reference-mark.body = থেকে যাওয়া কোনো সূত্রচিহ্ন — ওপরে-তোলা সংখ্যা, বন্ধনীর মধ্যে সংখ্যা, বা শেষ শব্দের গায়ে লেগে থাকা কোনো অঙ্ক।
cleanup.rule.pronunciation.label = উচ্চারণের নির্দেশ
cleanup.rule.pronunciation.body = অভিধানের উচ্চারণের নির্দেশ, শব্দটার সঙ্গেই চলে এসেছে।
cleanup.rule.hyphen-break.label = লাইন ভাঙার হাইফেন
cleanup.rule.hyphen-break.body = দুলাইনে ভাঙা শব্দ আবার জোড়া লেগেছে, কিন্তু হাইফেনটা ভিতরে রয়ে গেছে।
cleanup.rule.repeated-punctuation.label = দুবার যতিচিহ্ন
cleanup.rule.repeated-punctuation.body = পরপর দুটো কমা, দাঁড়ি বা চিহ্ন। তিনটে ডট (…) আর জোড়া ড্যাশ বাদ থাকে।
# WHICH TEXT it was found in. Names are never scanned — see cleanup.go — so these
# three are the whole list.
cleanup.field.quote.label = উদ্ধৃতিতে
cleanup.field.note.label = নোটে
cleanup.field.translation.label = অনুবাদে
# A row. {count} is how many times the rule fired in that one field; the snippet
# beside it marks the find with guillemets, because half these rules find
# something that has no appearance at all.
cleanup.row.times = ×{n}
cleanup.row.open.tip = কাজটি খুলুন
cleanup.row.open.aria = {label} খুলুন
cleanup.row.no-work.label = আলাদা উক্তি
cleanup.state.no-match = “{q}” মেলে এমন বাড়তি চিহ্ন নেই
cleanup.group.fold.aria = {label}-এর উদ্ধৃতি লুকান
cleanup.group.unfold.aria = {label}-এর উদ্ধৃতি দেখান
cleanup.filter.all.label = সব
error.cleanup.generic = গ্রন্থাগার পড়া গেল না

# ---------------------------------------------------------------------------
# RE-VERIFY — ReverifyReview.jsx. The review-before-apply flow: every pinned
# work re-checked against its live source, every changed field shown as
# stored-versus-fresh with a tick, and nothing written until the tick is there.
#
# THE PLURALS ARE REAL ONES NOW. The English read “item(s)”, “change(s)” and
# “image(s)” — the parenthesised -s that stands in for a plural nobody wanted to
# write twice. A locale file has a plural category per language, so the hedge is
# no longer needed in English and would not have worked in any language that has
# more than two forms.
# ---------------------------------------------------------------------------
reverify.title = মেটাডেটা আবার মিলিয়ে দেখুন
reverify.title.fills = ফাঁকা ঘরগুলো আনুন
reverify.checking.prose = প্রতিটা বই-সিনেমা তার যুক্ত উৎসের সঙ্গে মিলিয়ে দেখা হচ্ছে — আপনি মেনে না নেওয়া পর্যন্ত কিছুই বদলাবে না।
reverify.checking.progress = দেখা হচ্ছে · {done}/{total}
# Under the checking bar. The check is a job on the server since 3.1.0, so
# closing the dialog does not stop it — Cancel does, and asks first.
reverify.checking.away = বন্ধ করলেও মিলিয়ে দেখা থামবে না। ফিরতে চাইলে শেষ হওয়ার আগে একই জিনিসগুলোয় একই বোতাম টিপুন।
# Above the check when the selection was bigger than one check holds (500).
# {kept} is that cap, {total} the selection's size; the rest are not checked.
# bn: এবারে for "this one", the check in hand; তালিকা ছোট করে নিন for "narrow the list"
reverify.capped = একবারে সর্বোচ্চ {kept}টা মিলিয়ে দেখা যায়, তাই এবারে {total}টার প্রথম {kept}টাই আছে। বাকিগুলোর জন্য তালিকা ছোট করে নিন।
# The tally across the top once the checking is done.
reverify.summary = {checked}টা দেখা হল · {changed}টায় বদল · {clean}টা আগের মতোই ঠিক
reverify.clean = যা যা দেখা হল, সব আগে থেকেই ঠিক ✓
reverify.skipped.person.one = {name}-এর কিছু সেভ করা ছিল না, তাই মিলিয়ে দেখা হয়নি।
reverify.skipped.person.other = {n} জনের কিছু সেভ করা ছিল না, তাই মিলিয়ে দেখা হয়নি।
reverify.unmatched.person.one = {name}-এর জন্য নিশ্চিত কোনো মিল পাওয়া যায়নি, তাই মিলিয়ে দেখা হয়নি।
reverify.unmatched.person.other = {n} জনের জন্য নিশ্চিত কোনো মিল পাওয়া যায়নি, তাই মিলিয়ে দেখা হয়নি।
reverify.choose.person.one = {name}-এর বেলায় কোনজন, তা আপনার বলার অপেক্ষায়।
reverify.choose.person.other = {n}টা নামের বেলায় কোনজন, তা আপনার বলার অপেক্ষায়।
reverify.choose.company.one = {name}-এর বেলায় কোন কোম্পানি, তা আপনার বলার অপেক্ষায়।
reverify.choose.company.other = {n}টা নামের বেলায় কোন কোম্পানি, তা আপনার বলার অপেক্ষায়।
reverify.choose-none.person.one = {name} খোঁজা হয়নি: আপনি বলেছেন এঁদের কেউ নন।
reverify.choose-none.person.other = {n}টা নাম খোঁজা হয়নি: আপনি বলেছেন এঁদের কেউ নন।
reverify.no-source.person.one = {name}-কে মিলিয়ে দেখা হয়নি: এই ধরনের জন্য কোনও সূত্র সেট করা নেই। সেটিংস › সংযোগ-এ {source}-এর চাবি দিতে হবে।
reverify.no-source.person.other = {n} জনকে মিলিয়ে দেখা হয়নি: তাঁদের ধরনের জন্য কোনও সূত্র সেট করা নেই। সেটিংস › সংযোগ-এ {source}-এর চাবি দিতে হবে।
reverify.skipped.reason.one = {name} মিলিয়ে দেখা হয়নি: {reason}
reverify.skipped.reason.other = {n}টা মিলিয়ে দেখা হয়নি: {reason}
reverify.failed.reason.one = {name} মিলিয়ে দেখা গেল না: {reason}
reverify.failed.reason.other = {n}টা মিলিয়ে দেখা গেল না: {reason}
reverify.skipped.fetch = {n}টা আনুন
reverify.skipped.names.show = নামগুলো দেখান
reverify.skipped.names.hide = নামগুলো লুকান
# One item's card.
reverify.item.open.tip = কী কী বদল হবে, দেখান
reverify.item.approved = {n}/{total} মেনে নেওয়া
reverify.item.approve-all = সব মেনে নিন
reverify.item.approve-none = কিছুই না
# One field's row inside it. The two column heads are drawn in small caps.
reverify.field.approve.tip = এই বদল মেনে নিন
# bn: Bengali has no letter case, so the two small-caps column heads are ordinary words.
reverify.column.stored = যা আছে
reverify.column.fresh = যা এল
reverify.column.changed = মিলিয়ে দেখার পরে বদলেছে
# A cast list is clamped to six; this is the tail.
reverify.value.more = আরও {n}টা
# Why an item had nothing checked, or could not be.
reverify.status.unpinned = বাঁধা id নেই
reverify.status.fetch-failed = সূত্র পর্যন্ত পৌঁছানো গেল না
reverify.status.not-found = পাওয়া গেল না
# The button, and what it says while it works.
reverify.apply.label.one = মেনে নেওয়া {n}টা বদল বসান
reverify.apply.label.other = মেনে নেওয়া {n}টা বদল বসান
reverify.apply.busy = বসানো হচ্ছে…
# One line per applied item, afterwards. {note} is the server's own reason for
# leaving an image alone.
reverify.result.applied = বসেছে
reverify.result.applied-note = বসেছে ({note})
# The toast at the end.
reverify.flash.one = আবার মিলিয়ে দেখা: {n}টা বদলেছে
reverify.flash.other = আবার মিলিয়ে দেখা: {n}টা বদলেছে
reverify.flash.failed = {n} পারা গেল না
reverify.flash.skipped.one = {n}টা ছবি বাদ
reverify.flash.skipped.other = {n}টা ছবি বাদ
reverify.why.game-key = গেম খোঁজা হয় IGDB-তে, তার client id আর secret লাগে — সেটিংস › সংযোগ-এ দিন
reverify.why.game-none = IGDB-তে ঠিক এই নামে কোনও গেম নেই — খুঁজে নিয়ে বেঁধে ফেলুন
reverify.why.game-several = IGDB-তে ঠিক এই নামে একাধিক গেম আছে — খুঁজে নিয়ে একটা বেছে নিন
reverify.why.game-id = IGDB এমন একটা id দিল যা এই অ্যাপ পড়তে পারে না — খুঁজে নিয়ে বেঁধে ফেলুন
reverify.why.game-taken = এই নামের IGDB-র গেমটা আপনার সংগ্রহে আগেই «{title}» নামে আছে — খুঁজে নিয়ে অন্যটা বেছে নিন
reverify.why.pinned-key = বাঁধা সূত্রটার চাবি লাগে — সেটিংস › সংযোগ-এ দিন
reverify.why.unpinned = কোনও বাঁধা id নেই (TMDB/TheTVDB) — আগে খুঁজে নিয়ে বেঁধে ফেলুন
reverify.why.unread.book = বইটা পড়া গেল না — আবার চেষ্টা করুন
reverify.why.unread.title = টাইটেলটা পড়া গেল না — আবার চেষ্টা করুন
reverify.why.book-unpinned = বইটা মিলিয়ে দেখার মতো কোনও id নেই (isbn, asin বা google id) — আগে খুঁজে নিয়ে বেঁধে ফেলুন
reverify.why.asin-cookie = বইটা ASIN দিয়ে বাঁধা — Amazon-এ খুঁজতে কুকি লাগে, সেটিংস › সংযোগ-এ দিন
reverify.why.gone = সূত্রে এই id-তে আর কিছু নেই
reverify.why.unsaved = এই নামে এখনও কিছু রাখা নেই — আগে মেটাডেটা › মানুষ থেকে আনুন
reverify.why.no-match = নিশ্চিত কোনও মিল পাওয়া যায়নি
reverify.why.unread.stored = এখন যা রাখা আছে তা পড়া গেল না — আবার চেষ্টা করুন
reverify.note.cover = কভার আনা গেল না — বাকি ফিল্ডগুলো বসেছে
reverify.note.poster = পোস্টার আনা গেল না — বাকি ফিল্ডগুলো বসেছে
reverify.note.portrait = মুখের ছবি আনা গেল না — বাকি ফিল্ডগুলো বসেছে
reverify.note.month-day = মাস ও দিন বসানো হয়নি: রাখা বছরটা আলাদা, বা তারিখ আগে থেকেই আছে
reverify.why.choose = এই নামে একাধিক মানুষ আছেন: যাচাইকরণে বেছে নিন
reverify.why.none-of-these = এই নামের জন্য আপনি বলেছেন এঁদের কেউ নন
reverify.note.changed = মিলিয়ে দেখার পরে বদলে গেছে, তাই যেমন ছিল রাখা হল: {fields}
# Closing the dialog keeps the job running; these toasts say what became of it.
# Five words or fewer, the house rule for a toast.
reverify.kept.running = এখনও চলছে
# bn: যা পাওয়া গেছে for "findings", what a check turned up; ফলাফল would be its result
reverify.kept.review = বন্ধ হল। কিছুই বদলায়নি।
# Cancel while the check runs STOPS it, which is why it asks.
reverify.stop.confirm.title = মিলিয়ে দেখা থামাবেন?
# bn: the Stop all confirm's own words (settings.jobs.current.stop-all.confirm.running)
reverify.stop.confirm.body = সঙ্গে সঙ্গে থামবে, হাতেরটুকু যেমন ছিল তেমনই থাকবে।
# The same confirm over a check still in the queue: it has no item in hand, so
# the server ends it before it starts.
# bn: শুরুই হবে না, the Stop all confirm's words for a job stopped before it starts
reverify.stop.confirm.body.waiting = শুরুই হবে না, তাই কিছুই মিলিয়ে দেখা হবে না।
reverify.stop.confirm.verb = থামান
# Said in the dialog from the moment Stop it is pressed until the check reads stopped, which is a moment.
reverify.stop.stopping = থামছে…
error.reverify.preview = আগে থেকে দেখানো গেল না
error.reverify.apply = বসানো গেল না

# ---------------------------------------------------------------------------
# ফিল্ডের প্রার্থীরা — fieldOffers.jsx. একটা ফিল্ড, আর প্রত্যেক জোগানদারের বয়ান।
# ডিটেলসের সারিতে নামের ছাপে চাপ দিলে খোলে।
offers.prose = {field} নিয়ে কে কী বলছে
# রেকর্ডে এখন যা আছে, সেই সারি। যে লিখেছিল তার ছাপ থাকে, নামের বদলে এই কথাটা।
offers.column.stored = যা আছে
offers.take.tip = এই ফিল্ডে {source}-এর বয়ান নিন
offers.taken.toast = {field} এখন {source} থেকে আসছে
offers.none.prose = এই ফিল্ড নিয়ে আর কোনও জোগানদারের আলাদা বয়ান নেই।
offers.unpinned.prose = এই রেকর্ড কোনও জোগানদারের সঙ্গে বাঁধা নেই। আগে খুঁজে নিয়ে বেঁধে ফেলুন।

# The eight how-tos moved to the "?" (import.help.sources).










account.name.label = যে নাম দেখা যাবে
account.name.save = নাম সেভ করুন
account.name.done = নাম বদলে গেছে।

account.password.label = পাসওয়ার্ড বদলান
account.password.info.title = পাসওয়ার্ড বদলান
account.password.info.body = {min}–{max} অক্ষর: বর্ণ, অঙ্ক আর যতিচিহ্ন, অ্যাকসেন্ট-দেওয়া অক্ষর নয়। এটা দিয়েই ব্যাকআপ খোলে, তাই যেকোনো কম্পিউটারে টাইপ করা যায় এমন হওয়া চাই। বদলালে অন্য ব্রাউজার থেকে বেরিয়ে যাবে।
account.password.current.label = এখনকার পাসওয়ার্ড
account.password.new.label = নতুন পাসওয়ার্ড
account.password.repeat.label = নতুন পাসওয়ার্ড আবার
account.password.rule = {min} থেকে {max} অক্ষর
account.password.done = পাসওয়ার্ড বদলে গেছে।
account.password.submit = পাসওয়ার্ড বদলান

# Switching accounts is a real re-authentication, not an impersonation.
account.switch.title = অন্য অ্যাকাউন্টে লগ ইন
account.switch.info.title = অন্য অ্যাকাউন্টে লগ ইন
account.switch.info.body = এই সার্ভারের অন্য কোনো ব্যবহারকারী হিসেবে ঢুকুন। প্রতিটা অ্যাকাউন্টের সংগ্রহ আলাদা, আর প্রতিবারই সেই অ্যাকাউন্টের পাসওয়ার্ড লাগে। এই ব্রাউজার এখনকার অ্যাকাউন্ট থেকে লগ আউট হয়ে যাবে।
account.switch.action = বদলান
# WHO YOU ARE LEAVING — the one fact the form is about. {name} is bold.
account.switch.current = এখন {name} হিসেবে আছেন।
# Real labels, not placeholders: a placeholder is gone the moment you type.
account.switch.name.label = অ্যাকাউন্টের নাম
account.switch.password.label = পাসওয়ার্ড
account.switch.submit = লগ ইন
account.switch.busy = বদলানো হচ্ছে…

account.sso.linked = {name}-এর সঙ্গে যুক্ত। যেকোনোটা দিয়ে লগ ইন করা যায়।
account.logout.title = লগ আউট
account.logout.info.title = লগ আউট
account.logout.info.body = শুধু এই ব্রাউজার থেকে বেরোয়। অন্য ব্রাউজারে লগ ইন থেকে যায়।
account.logout.action = লগ আউট
account.logout.proxy = আপনি আপনার সাইন-ইন প্রক্সির মাধ্যমে লগ ইন করা আছেন, তাই Tippani আপনাকে লগ আউট করতে পারে না: সে আপনাকে সঙ্গে সঙ্গে আবার লগ ইন করিয়ে দেবে। এর বদলে প্রক্সি (Authelia, Authentik বা যেটিই হোক) থেকে লগ আউট করুন।




account.reindex.title = খোঁজের সূচি
account.reindex.info.body = খোঁজার সূচি নতুন করে তৈরি করে। খুঁজতে গিয়ে ভেতরের কোনো গোলমালের বার্তা এলে এটা চালান। বই, উদ্ধৃতি, সেটিংস কিছুতে হাত পড়ে না।
account.reindex.action = আবার বানান
account.reindex.busy = বানানো হচ্ছে…
account.reindex.done = খোঁজের ইনডেক্স আবার তৈরি হল — খোঁজ এখন কাজ করা উচিত।
account.reindex.partial = কিছু ইনডেক্স এত নষ্ট যে আবার বানানো গেল না ({failed})। তারপরও খোঁজ না চললে পুরো রিসেটই শেষ উপায়।


account.users.admin.chip = অ্যাডমিন

# What went wrong, keyed by what failed.
error.validate.name-cannot-be-blank = নাম ফাঁকা রাখা যায় না
error.validate.password-current-required = এখনকার পাসওয়ার্ড দিন
error.validate.password-mismatch = নতুন দুটো পাসওয়ার্ড মিলছে না
error.validate.switch-name-required = অ্যাকাউন্টের নাম দিন
error.validate.switch-same = এই অ্যাকাউন্টেই তো আপনি আছেন
error.validate.switch-password-required = ওই অ্যাকাউন্টের পাসওয়ার্ড দিন
error.upload.failed = আপলোড করা গেল না
error.save.name = নাম বদলানো গেল না
error.save.password = পাসওয়ার্ড বদলানো গেল না
error.switch.account = অ্যাকাউন্ট বদলানো গেল না
error.reindex.failed = খোঁজের ইনডেক্স আবার বানানো গেল না
# A rebuild or an update pressed while a job runs. The server's own sentence names Settings → Jobs, which the web app
# does not have.
error.job.running = একটা কাজ চলছে। শেষ হলে আবার চেষ্টা করুন।
error.open.person = এই ব্যক্তিকে খোলা গেল না
person.opening = খুলছে…

# ---------------------------------------------------------------------------
# PEOPLE — people.jsx. The panel behind every credited name: bio, portrait,
# lifespan, reference-page chips, and the library-wide rename.
#
# THE PROVIDER NAMES ARE NOT KEYED HERE. IMDb, TMDB, TheTVDB, Open Library and
# Wikipedia are vocab.source.*, which the metadata screens already point at — a
# provider has one name in this app wherever it is drawn.
#
# A STUDIO IS NOT A PERSON, which is why the date fields fork: it is founded and
# it closes rather than born and died, and its picture is a logo.
# ---------------------------------------------------------------------------
# The lifespan line shows only YEARS even when the record holds a full day: a
# person's years are what the line is for, and “4 Mar 1920 – 12 Nov 2001” reads
# as a gravestone next to a title. Born-only renders the bare year and needs no
# key.
people.lifespan.range = {born} – {died}
people.lifespan.died = মৃ. {died}


# The edit form. Bio and Links reuse common.field.*; these are the ones this
# form words for itself.
people.form.founded.label = প্রতিষ্ঠা
people.form.closed.label = বন্ধ
people.form.image-search = ছবি খুঁজুন
people.choice.title = কোন {name}?
people.choice.born = জন্ম {year}
people.choice.died = মৃত্যু {year}
people.choice.founded = প্রতিষ্ঠা {year}
people.choice.in-library = আপনার লাইব্রেরিতে · {role}
people.choice.work.loose = রচনা ছাড়া উদ্ধৃতি
people.choice.works.all = সব {n}টা দেখান
people.choice.works.books = বই
people.choice.works.known = পরিচিত কাজ
people.choice.works.games = গেম
people.choice.works.some = {list} · {total}টার মধ্যে {n}টা
people.choice.none = এঁদের কেউ নন
people.choice.nobody = এই নামে কাউকে পাওয়া যায়নি।
people.choice.nobody-company = এই নামে কোনও কোম্পানি পাওয়া যায়নি।
people.choice.replaces = বেছে নিলে এই পাতার জীবনী আর সালগুলো বদলে যাবে।
people.choice.link.label = অথবা তাঁর লিংক দিন
people.choice.link-company.label = অথবা কোম্পানির লিংক দিন
people.choice.link.hint = {sources}-এর লিংক চলবে।
people.choice.blocked = আগে একজন বেছে নিন
people.choice.use.aria = এঁকেই রাখুন
people.choice.use-company.aria = এই কোম্পানিটিই রাখুন
people.choice.saved = সেভ হল।
people.choice.saved-link = আপনার লিংক সেভ হল
people.choice.left-blank = ফাঁকা থাকল, আর জিজ্ঞেস নয়
people.choice.kept = যেমন ছিল রইল, আর জিজ্ঞেস নয়
people.choice.gone = প্রশ্নটা আর নেই
people.choice.answered-none = আপনি বলেছেন, এঁদের কেউ নন
people.choice.reopen = বিকল্পগুলো দেখান
people.choice.not-this.label = ইনি নন?
people.choice.not-this-company.label = এই কোম্পানি নয়?
people.choice.asking = খোঁজা হচ্ছে…
people.choice.panel.waiting = এই নামে একাধিক মানুষ আছেন। আপনি বেছে না দিলে কিছু ভরা হবে না।
people.choice.panel.waiting-company = এই নামে একাধিক কোম্পানি আছে। আপনি বেছে না দিলে কিছু ভরা হবে না।
people.choice.panel.none = আপনি বলেছেন এঁদের কেউ নন, তাই এই নাম আর খোঁজা হয় না।
people.choice.panel.choose = কে, বেছে নিন
people.choice.panel.choose-company = কোনটি, বেছে নিন
people.choice.go = যাচাইকরণে বেছে নিন
people.choice.error.one-answer = বিকল্প, কেউ নন বা লিংক — ঠিক একটা দিন
people.choice.error.link-kind = Wikipedia, Wikidata, Open Library বা TMDB-এর লিংক দিন
people.choice.error.link-kind-company = Wikipedia বা Wikidata-এর লিংক দিন
people.choice.error.not-a-person = ওই লিংকে কোনও মানুষ নেই
people.choice.error.not-a-company = ওই লিংকে কোনও কোম্পানি নেই
# The strip of candidates the search comes back with, when this install has a
# picture source configured. Without one the button opens a web search in a tab
# instead, exactly as it always did, and none of these three are shown.
# The same strip on a cast row, where the picture is of a ROLE — an actor in
# costume — rather than of a person. Only shown when a picture source is
# configured; without one the button opens a web search in a tab as before.
cast.picture.pick.prose = একটা বেছে নিন, বা ঠিকানা বসান
cast.picture.pick.none = কিছুই এল না — অভিনেতার নাম দিয়ে দেখুন, বা ঠিকানা বসান
# কোন সরবরাহকারী কী পেল, ছবি না এলে নিচে দেখানো হয়। পাশের নোটটা সার্ভারের নিজের
# বাক্য আর সেটা যেমন আছে তেমনই দেখানো হয় — ওতে উইকির নাম আর রেকর্ডের আইডি থাকে।
cast.picture.tried.row.one = {source}: {n}টি ছবি
cast.picture.tried.row.other = {source}: {n}টি ছবি
cast.picture.tried.tvdb-refused = TheTVDB-তে খোঁজা গেল না: {why}
cast.picture.tried.tvdb-no-role = TheTVDB-র {kind} {id}-এ {role} নামে কোনও চরিত্র মেলেনি
cast.picture.pick.use = {source} থেকে এই ছবিটা নিন
# Two lines of example, joined by the code — the file format is one value per
# line, so a two-line placeholder is two keys. URLs, so unchanged in any
# language.

# The library-wide rename: the fix for two transliterations of one person.
# {noun} is the plural this person is counted in, {entity} the singular row that
# carries the credit — both from unit.*.
# bn: {noun} and {entity} arrive from unit.* and could be any of six nouns, so the holes stay bare (§5.4).
# Two keys rather than one with an it/them switch in the code: English grammar
# living in a ternary is exactly what a locale file is for.



# ---------------------------------------------------------------------------
# COVERS AND POSTERS — CoverPicker.jsx. The picker under every work's image
# field, the candidate strip a search fills it with, and the two look-up pickers
# that replace a record's fields from a source.
#
# ONE NOUN, TWO WORDS, AND THE CODE USED TO LOWER-CASE IT. The component knew it
# was handling a “COVER” or a “POSTER” and built every sentence around
# \`label.toLowerCase()\` — English casing as grammar, in a language that has no
# case where Bengali is concerned. The noun is now a key and the sentences take
# it as {noun}, with {nouns} for the plural.
#
# THE SOURCE BADGES ARE vocab.source.*, not spellings of their own. This one file
# held GOOGLE, OPEN LIBRARY, AMAZON, TMDB, TVDB — three of them a third spelling
# of a provider the app already names.
# ---------------------------------------------------------------------------
cover.noun.cover = কভার
cover.noun.cover.plural = কভার
cover.noun.poster = পোস্টার
cover.noun.poster.plural = পোস্টার
# The field's own heading, drawn in small caps.
cover.heading.cover = কভার
cover.heading.poster = পোস্টার
# A remote host outside the CSP allowlist cannot paint the preview; the file is
# fetched server-side on save regardless.
cover.preview.blocked = এখানে দেখানো গেল না — সেভ করলে সার্ভার এনে নেবে

cover.upload.tip = {noun} হিসেবে ছবি আপলোড করুন
cover.upload.aria = {noun} হিসেবে ছবি আপলোড করুন
cover.fetch-meta.aria = সংস্করণ ধরে মেটাডেটা আনুন
cover.fetch-meta.tip = সংস্করণ ধরে মেটাডেটা আনুন
cover.url.aria = ছবির URL বসান
cover.url.tip = ছবির একটা URL বসান
cover.url.placeholder = https://… ছবির সরাসরি লিংক
cover.url.use.aria = এই URL-টা নিন
cover.url.use.tip = এই ছবিটা নিন
cover.search.aria = {nouns} খুঁজুন
# NAMED BY WHAT ACTUALLY ANSWERS. A game's lookup goes to IGDB, and this said
# “Search TMDB & TheTVDB” — a promise about a supplier that is never asked.
cover.search.books.tip = Google Books, Open Library আর Amazon-এ খুঁজুন
cover.search.screen.tip = TMDB আর TheTVDB-তে খুঁজুন
cover.search.game.tip = IGDB আর Wikidata-য় খুঁজুন
cover.remove.aria = {noun} সরান
cover.verb.edition.label = সংস্করণ
cover.verb.fetch.label = আনুন
cover.verb.upload.label = আপলোড
cover.verb.url.label = লিংক বসান
cover.verb.clear.label = মুছুন
cover.pick.prose = একটা {noun} বাছুন — মাপ দেখানো আছে; বড় হলে ছবি বেশি স্পষ্ট
cover.pick.none = কোনও {nouns} পাওয়া গেল না
# One candidate in the strip. {res} is its measured pixel size, or the wait.
cover.pick.use = এই {noun} নিন — {source} · {res}
cover.pending = নতুন {noun} — সেভ করলে বসবে
cover.clearing = সেভ করলে {noun} সরে যাবে
# ---------------------------------------------------------------------------
# MediaBlock — a picture, its true size, and the verbs that change it. See en.txt
# for why the floor is the server's refetch threshold and not a second opinion.
# ---------------------------------------------------------------------------
media.dims = {w}×{h} px
media.low = কম রেজোলিউশন
media.dims.low.tip = {w}×{h} px, {floor} px-এর চেয়ে সরু — ফেচ করলে বড় ছবি বসবে
media.dims.low.side.tip = {w}×{h} px, ছোট দিকটা {floor} px-এর কম — গোল করে কাটার মতো যথেষ্ট নয়

# One compact look-up match, shared by the Add surface and the edition picker.
cover.candidate.editions = {n}টা সংস্করণ
cover.candidate.show-editions = সংস্করণগুলো দেখান
cover.candidate.add.tip = এই মিলটা যোগ করুন
cover.candidate.add.label = যোগ করুন
cover.candidate.choose-edition.aria = {title} — কোন সংস্করণ, বাছুন
cover.candidate.add.aria = {action} {title}

# The book edition picker.
cover.editions.busy = সংস্করণ খোঁজা হচ্ছে…
cover.editions.close.aria = এই তালিকা বন্ধ করুন
cover.editions.browse = অন্য মিলগুলো দেখুন…
cover.editions.looking = খোঁজা হচ্ছে…
cover.editions.none = কিছু মিলল না — নাম বা ISBN বদলে দেখুন
cover.editions.use.aria = {title} নিন
cover.editions.use.exact = নিন: {title}

# The film / show / game picker.
cover.movie.search.aria = খুঁজুন
lookup.matches.label = মিল · {n}
lookup.again.label = আবার খুঁজুন
lookup.again.by-title.label = নাম ধরে
lookup.again.by-id.label = id ধরে
lookup.again.by-id.pinned = {ids}-এর সঙ্গে জোড়া। বদলাতে বিবরণ প্যানেলের আইডি অংশে যান।
lookup.again.by-id.none = এখনো কোনো উৎসের আইডি নেই। বিবরণ প্যানেলের আইডি অংশে একটা দিলে ঠিক রেকর্ডটাই খুঁজে পাওয়া যাবে।
lookup.again.run.label = খুঁজুন
lookup.again.run.tip = {by} দিয়ে আবার খুঁজুন
lookup.searched-by = খোঁজা হয়েছে {by} দিয়ে
lookup.searched-by.nothing = এখনও খোঁজার কিছু নেই
common.work.merge.differ = {n}টা ঘরে অমিল
common.work.merge.take.none = কিছুই টিক করা নেই
cover.movie.none = কিছু মিলল না

error.validate.lookup-fields = আগে নাম, ISBN বা ASIN দিন

# ---------------------------------------------------------------------------
# PENDING IMPORT — StagingPage.jsx. The queue an import lands in and stays in
# until it is okayed: one list for everything staged from every file, grouped by
# the work each quote will attach to, with a batch filter, checkbox multi-select
# over the rows, a bulk editor, a location-formula box, a retargeter, and the two
# buttons that end it.
#
# staging.title lives beside import.* — ONE KEY for the queue's name, because
# ImportPage.jsx prints it in bold in its standing note and the two screens must
# not disagree about what the place is called.
#
# FOUR PLURAL FAMILIES REPLACED FOUR JAVASCRIPT TERNARIES. The English built its
# own -s ("quote\${n === 1 ? '' : 's'}"), and the Home-screen card built three at
# once — quote/quotes, is/are, it/them. A locale file has a plural category per
# language, so the count picks the form and no language is stuck with English's
# two.
#
# WHAT THIS SCREEN DOES NOT NAME AGAIN. The eight locator fields are the shared
# common.field.* labels, the three kind badges are the shared common.badge.*, the
# group count is common.count.phrase over unit.quote, and the row's edit button is
# common.action.edit.*. A staged chapter is the same chapter it will be after
# approval, so it is spelt the same way.
# ---------------------------------------------------------------------------

# ---------------------------------------------------------------------------
# METADATA — MetadataPage.jsx. The management console: coverage tiles, the
# catalogue with its bulk bar, duplicate books, the per-title speaker remap and
# the people table. It was the biggest screen in the app with no keys at all —
# every word of it rendered English in every language.
#
# metadata.help.* IS A DIFFERENT SURFACE and already exists above: the "?" panel's
# entries for this screen. These are the screen's own words. Where the two say the
# same thing they are kept in step by hand rather than shared, because a help
# entry is prose under a length cap and a heading is a heading.
#
# THE PLURALS ARE REAL ONES NOW. The English hedged five times — "item(s)",
# "book(s)", "actor(s)", "title(s)", "cover(s)" — and one count picked between
# "group" and "groups" with a JavaScript ternary. A locale file carries a plural
# category per language, so each of those is a .one/.other family here and the
# ternary is gone.
#
# THE GAP WORDS ARE ONE SET, drawn by the coverage tiles, by both filter
# dropdowns and by the chips on a row. "no cover" is NOT a field name — it is a
# phrase about a missing field — so it lives here rather than in common.field.*,
# and the field labels this screen does draw (author, series, name, links,
# character, actor) come from there untouched.
# ---------------------------------------------------------------------------

# --- the page header. The title is nav.tab.metadata.label, the tab's own name;
# these are the two subtitles, one per form factor.
metadata.counts.mobile = দেখভাল

# --- the phone. A dot rather than an apology: the big filterable lists are
# desktop-only, so the screen says so.

# --- FETCH COVERS & METADATA, the admin-only run over the whole library. The
# endpoint is chunked, so the bar is a real fraction — except before the first
# chunk has reported a total, which is what the second label is for.
metadata.fetch.label = আনুন
metadata.fetch.aria = যে কভার আর মেটাডেটা নেই, আনুন
metadata.fetch.tip = ফাঁকা কভার আর মেটাডেটা ভরান
metadata.fetch.progress = কভার আর মেটাডেটা আসছে · {done}/{total}
metadata.fetch.progress.start = কভার আর মেটাডেটা আসছে…
# The tally afterwards, joined with " · ". Skipped and failed are spelled out so
# a partial run reads as intentional rather than as nothing having happened.
metadata.fetch.flash.covers.one = {n}টা কভার এসেছে বা ভালো হয়েছে
metadata.fetch.flash.covers.other = {n}টা কভার এসেছে বা ভালো হয়েছে
metadata.fetch.flash.details.one = {n}টা ঘর ভরেছে
metadata.fetch.flash.details.other = {n}টা ঘর ভরেছে
metadata.fetch.flash.skipped = {n}টা যেমন ছিল
metadata.fetch.flash.nothing.one = {n}টা কাজের নতুন কিছু পাওয়া গেল না
metadata.fetch.flash.nothing.other = {n}টা কাজের নতুন কিছু পাওয়া গেল না
metadata.fetch.flash.failed = {n}টা পারা গেল না
metadata.fetch.flash.uptodate = সব আগে থেকেই ঠিক আছে

# --- the two action cards on the phone: a title, one line of what-it-does, and a
# single button. .desc AND NOT .info.body ON PURPOSE — the fetch card's sentence
# is 259 characters and the info-dot budget is 240, and cutting a true caveat to
# fit a role name is the wrong way round. Nothing measures .desc, which is the
# point; both are held to the same voice by hand.

# --- COVERAGE. Tiles on a desktop, the same numbers as plain lines on a phone.
# {group} is one of the three group names and {gaps} the run of non-zero gaps;
# the bold half is a node the code supplies, which is why the line has a hole in
# it rather than markup.
# A tile is also a filter button; {label} is the gap it would filter to.

# --- THE GAP WORDS, one set for the tiles, the two filter dropdowns and the row
# chips. The two long ones are what a ROW says, where a bare "low-res" would not
# say low-res what.
metadata.gap.flagged.label = সমস্যা আছে
metadata.gap.all.label = সব
metadata.gap.no-cover.label = কভার নেই
metadata.gap.no-poster.label = পোস্টার নেই
metadata.gap.low-res.label = ঝাপসা
metadata.gap.low-res-cover.label = ঝাপসা কভার
metadata.gap.low-res-poster.label = ঝাপসা পোস্টার
metadata.gap.no-author.label = লেখক নেই
metadata.gap.no-series.label = সিরিজ নেই
metadata.gap.no-year.label = সাল নেই
metadata.gap.no-genre.label = ঘরানা নেই
metadata.gap.no-source.label = সূত্র নেই
metadata.gap.no-people.label = কেউ নেই
metadata.gap.no-synopsis.label = সারাংশ নেই
metadata.gap.ok.label = সম্পূর্ণ
metadata.gap.no-cast.label = কাস্ট নেই
metadata.gap.no-director.label = পরিচালক নেই
# The same gap on a game, and on a mix of games and films.
metadata.gap.no-studio.label = স্টুডিও নেই
metadata.gap.no-director-or-studio.label = পরিচালক বা স্টুডিও নেই
metadata.gap.no-actor.label = অভিনেতা নেই
metadata.issues.title = যা কিছু বাকি আছে
metadata.issues.none = কিছুই বাকি নেই।
metadata.issue.aria = কোন সমস্যা
metadata.issue.all.label = সব
metadata.issue.no-links.label = লিংক নেই
metadata.issue.no-photo.label = ছবি নেই
metadata.issue.no-works.label = কোনও কাজে নেই
metadata.issue.no-quotes.label = উদ্ধৃতি নেই
metadata.issue.no-face.label = মুখের ছবি নেই
metadata.row.works.label = কাজ
metadata.row.quotes.label = উদ্ধৃতি
metadata.issue.people-dup.label = একই ব্যক্তি হতে পারে এমন নাম
metadata.issue.chars-dup.label = একই চরিত্র হতে পারে এমন নাম
# And a row with nothing missing at all.
metadata.row.complete = পুরো
metadata.row.nocover.aria = প্রচ্ছদ নেই
metadata.row.noposter.aria = পোস্টার নেই

# --- THE CATALOGUE, books and films and shows in one list. The type dropdown's
# other three rows are unit.book / unit.film / unit.show — the app's own nouns,
# not a second set for one screen.
metadata.catalogue.type.all.label = সব ধরন
metadata.catalogue.filter.aria = কোন সমস্যা
# The trailing word on a console's filter row: "3 works shown".
metadata.shown.word = দেখানো হচ্ছে
# THE SECTIONS. This screen was one long scroll of six consoles stacked on top
# of each other — a catalogue, duplicates, people, characters, a speaker remap —
# so finding one meant scrolling past the other five, and nothing said how many
# there were. Each kind of metadata is its own place now.
metadata.section.works.info.body = সব বই, সিনেমা, শো আর গেম — কোনটাতে কী নেই সেই হিসেবে। একটা সমস্যা বাছলে শুধু সেগুলো তালিকায় থাকে, তারপর একসঙ্গে সবার কাজ সেরে ফেলুন।
metadata.section.people.info.body = লেখক, অভিনেতা, পরিচালক, স্টুডিও আর প্রকাশকের ছবি ও তথ্যসূত্রের লিংক। “আনুন” চাপলে যা নেই তা ভরে, যা আছে তা হালনাগাদ হয়।
metadata.section.characters.info.body = প্রতিটা চরিত্র — বই আর তার রূপান্তরে একই চরিত্র একটা রেকর্ডে। একই নামের দুজন নিজে থেকে মেলানো হয় না, এখানে দেখে নিন।
metadata.section.languages.info.body = আপনার উদ্ধৃতিগুলো কোন কোন ভাষায়, আর প্রতিটা কীভাবে চিহ্নিত। উদ্ধৃতির ভাষাই ঠিক করে লেখা কোন দিক থেকে পড়া হবে।
metadata.section.categories.info.body = রং বলে উদ্ধৃতিটা কী ধরনের নোট, ট্যাগ বলে সেটা কী নিয়ে, আর স্টিকার হলো উদ্ধৃতিতে লাগানোর চিহ্ন। রঙের নাম বদলালে শুধু দেখানো নামটাই বদলায়; এক্সপোর্টে আসল মান যেমন ছিল থাকে।
metadata.section.works.label = বই ও ছবি
metadata.section.people.label = মানুষ
metadata.section.characters.label = চরিত্র
metadata.section.languages.label = ভাষা
metadata.section.categories.label = শ্রেণি
metadata.section.aria = কোন মেটাডেটা নিয়ে কাজ
metadata.rail.count.word = মনোযোগ দরকার
metadata.search.placeholder = খুঁজুন…
metadata.catalogue.nomatch = কিছুই মিলল না।
metadata.select-all.label = যা দেখাচ্ছে, সব বাছুন

# --- the bulk bar over a selection. Bulk edit is books-only, so its button says
# so; the actors one greys out when nothing selected has a cast to fill from.
metadata.bulk.open.label = বই এডিট…
metadata.bulk.close.label = একসঙ্গে এডিট বন্ধ করুন
metadata.actors.fill.label = অভিনেতা ভরান
metadata.actors.fill.disabled.tip = বাছা টাইটেলগুলোর কোনওটায়ই কাস্ট নেই — ভরানোর কিছু নেই
metadata.reverify.open.label = আবার মিলিয়ে দেখুন…
metadata.fills.open.label = ফাঁকা ঘরগুলো আনুন…
# What each bulk action asks and reports. The failed tail hangs off whichever ran.
metadata.delete.confirm.one = {n}টা জিনিস আর তার সব উদ্ধৃতি ও সংলাপ মুছবেন?
metadata.delete.confirm.other = {n}টা জিনিস আর তার সব উদ্ধৃতি ও সংলাপ মুছবেন?
metadata.delete.flash.one = {n}টা মোছা হয়েছে
metadata.delete.flash.other = {n}টা মোছা হয়েছে
metadata.bulk.failed.suffix = , {n}টা পারা গেল না
metadata.bulk.flash.one = {n}টা বই বদলেছে
metadata.bulk.flash.other = {n}টা বই বদলেছে
# {actors} and {titles} arrive already counted, which is the only way one
# sentence can carry two counts without a plural rule per pair.
metadata.actors.flash = {titles} জুড়ে {actors} ভরেছে

# --- one row of either list: the tick, the three buttons, the counts. The edit
# and look-up buttons are TOGGLES, so each carries a second word for the state it
# is already in — a latched glyph says which, and the tooltip says what. {noun} is
# the app's own word for the row, book or title.
metadata.row.select.tip = এই {noun} বাছুন
metadata.row.edit.close.label = এডিটর বন্ধ করুন
metadata.row.lookup.close.label = খোঁজা বন্ধ করুন
metadata.row.lookup.tip = সূত্রে খুঁজে দেখুন
metadata.row.open.tip = এই {noun} খুলুন
metadata.row.select.aria = {name} বাছুন
metadata.row.edit.aria = {name} সম্পাদনা করুন
metadata.row.edit.close.aria = {name}-এর সম্পাদক বন্ধ করুন
metadata.row.lookup.aria = {name} খুঁজে দেখুন
metadata.row.lookup.close.aria = {name}-এর খোঁজা বন্ধ করুন
metadata.row.open.aria = {name} খুলুন
metadata.speakers.missing.one = {n}টা লাইনে এখনো অভিনেতা নেই: তার টাইটেলটা বেছে বক্তাকে একজন দিন।
metadata.speakers.missing.other = {n}টা লাইনে এখনো অভিনেতা নেই: একটা একটা টাইটেল বেছে প্রতিটা বক্তাকে একজন দিন।
# A film's own count. NOT unit.dialogue, which now reads "film line": this row has
# always counted "dialogues", and migrating keys is not the place to rename a
# thing.
metadata.count.dialogues.one = {n}টা সংলাপ
metadata.count.dialogues.other = {n}টা সংলাপ

# --- BULK EDIT, books only. The three row labels are common.field.author,
# common.field.series and the genres line below; these are the placeholders that
# say what filling one will do. "#" is a symbol rather than a word (§8) and is the
# same in every language.
metadata.bulk.title = বাছা {n}টা একসঙ্গে এডিট করুন
metadata.bulk.author.placeholder = লেখক বসান (ফাঁকা = মুছে যাবে)
metadata.bulk.series.placeholder = সিরিজ বসান (ফাঁকা = মুছে যাবে)
metadata.bulk.series-no.placeholder = #
metadata.bulk.genres.label = ঘরানা যোগ করুন
metadata.bulk.genres.placeholder = কমা দিয়ে আলাদা — যোগ হবে, আগেরগুলো থাকবে
metadata.bulk.apply.label = {n}টায় বসান

# --- Metadata › Works-এ তারিখ খোঁজা (ADR-0993)
dates.title = অসম্পূর্ণ তারিখ
dates.info.body = প্রতিটি রচনার ই-বুক, Grimmory, Audiobookshelf, Google Books, ISBN, TheTVDB, TMDB বা IGDB জোড়া থেকে মাস-দিন চায়। Open Library, Amazon, IMDb আর PDF থেকে মেলে না। নাম দিয়ে খোঁজে না; আপনার বসানো তারিখ থাকে।
dates.start.label = তারিখ খুঁজুন
dates.list.aria = শেষ খোঁজে যা পাওয়া গেছে
dates.progress = তারিখ খোঁজা হচ্ছে: {total}টার মধ্যে {done}টা
dates.progress.start = তারিখ খোঁজা হচ্ছে
dates.summary = {when}: {counts}
dates.nothing = কোনো রচনার তারিখ খোঁজার দরকার নেই।
dates.more = {n}টাই দেখান
dates.group.filled = বসানো হয়েছে
dates.group.disagree = সাল মেলে না
dates.group.failed = আনা যায়নি
dates.group.none = তারিখ পাওয়া যায়নি
dates.group.unlinked = কোনো জোড়া উৎস নেই
dates.word.work.one = রচনা
dates.word.work.other = রচনা
dates.row.filled = {date}, {source} থেকে
dates.row.disagree = আপনার সাল {year}; {source} বলছে {other}। কিছু বদলানো হয়নি।
dates.row.problem = {source}: {why}
dates.row.cannot = শুধু {sources}-এর সঙ্গে জোড়া, সেখানে দিন মেলে না
dates.row.unlinked = তারিখ দিতে পারে এমন কিছুর সঙ্গে জোড়া নেই
dates.row.none = {sources}-কে জিজ্ঞেস করা হয়েছে: মাস বা দিন নেই
dates.row.changed = খোঁজার মধ্যে বদলানো হয়েছে
dates.source.epub = সঙ্গে রাখা EPUB
dates.source.mobi = সঙ্গে রাখা MOBI
dates.source.txt = টেক্সট ফাইল
dates.source.grimmory = Grimmory
dates.source.abs = Audiobookshelf
dates.source.google = Google Books
dates.source.isbn = Google Books (ISBN)
dates.source.tvdb = TheTVDB
dates.source.tmdb = TMDB
dates.source.igdb = IGDB
dates.source.openlibrary = Open Library
dates.source.amazon = Amazon
dates.source.imdb = IMDb
dates.source.pdf = PDF
error.dates.failed = তারিখ খোঁজা যায়নি

# --- DUPLICATE WORKS. One copy imported and one added by hand is the case this
# finds, and it is as common for a film as for a book; merging moves the quotes
# onto the copy you keep. Each kind is compared only against its own.
metadata.duplicates.title = একই রচনা দুবার
metadata.duplicates.info.body = যে বই-সিনেমার নাম আর স্রষ্টা প্রায় মিলে যায়, সেগুলো খুঁজে দেয়। বই শুধু বইয়ের সঙ্গে, সিনেমা শুধু সিনেমার সঙ্গে মেলানো হয়। একত্র করলে সব উদ্ধৃতি যেটা রাখবেন তাতে চলে যায়, বাকিগুলো মুছে যায়।
metadata.duplicates.groups.one = {n}টা গ্রুপ
metadata.duplicates.groups.other = {n}টা গ্রুপ
metadata.duplicates.scan.label = একই রচনা খুঁজুন
metadata.duplicates.rescan.aria = ডুপ্লিকেট আবার খুঁজুন
metadata.duplicates.rescan.tip = আবার খুঁজুন
metadata.duplicates.none = কোনও ডুপ্লিকেট পাওয়া গেল না
# The keeper, and the confirm before the others go. BOTH HALVES of that sentence
# have to agree with the count, so each form is written whole rather than as a
# shared head and a tail.
metadata.duplicates.keep.label = এটা থাকবে
metadata.duplicates.merge.label = যেটা থাকবে, তাতে এক করুন
metadata.duplicates.merge.confirm.one = {n}টা কপি যেটা রাখছেন তার সঙ্গে এক করবেন? এর উদ্ধৃতিগুলো সেখানে চলে যাবে, অন্য কপিটা মুছে যাবে।
metadata.duplicates.merge.confirm.other = {n}টা কপি যেটা রাখছেন তার সঙ্গে এক করবেন? এগুলোর উদ্ধৃতি সেখানে চলে যাবে, বাকি কপিগুলো মুছে যাবে।
metadata.duplicates.merge.flash.one = {n}টা কপি এক হয়েছে
metadata.duplicates.merge.flash.other = {n}টা কপি এক হয়েছে

# --- SPEAKER & CHARACTER REMAP, one title at a time. RICK, Rick Blaine and
# Bogart are one man; this maps each label onto a real cast member and fills the
# actor in on every line. The three names in the dot are a PERSON and a ROLE, so
# they stay as themselves in every language (§8).
metadata.speakers.title = বক্তা আর চরিত্রের নাম মেলানো
# bn: RICK, Rick Blaine, Bogart — a role and a person, so they stay Latin (§8).
metadata.speakers.info.body = ইমপোর্ট করা সংলাপে বক্তার নাম উৎস যেমন লিখেছে তেমনই থাকে — RICK, Rick Blaine, Bogart। প্রতিটা নাম একজন অভিনেতার সঙ্গে জুড়ে দিলে সব লাইনে অভিনেতার নাম বসে যায়। আগে সিনেমাটার অভিনেতাদের তালিকা আনুন।
metadata.speakers.pick.placeholder = — একটা টাইটেল বাছুন —
# The year beside a title in the picker. A wrapper, so the digits stay Western
# and the brackets stay brackets.
metadata.speakers.option.year = ({year})
metadata.speakers.nocast = ⚠ এই টাইটেলে এখনও কাস্ট নেই — আগে উপরে খুঁজে দেখুন, তারপর ফিরে এসে মেলান।
metadata.speakers.loading = এই টাইটেলের কাস্ট ও বক্তারা পড়া হচ্ছে…
metadata.speakers.nolabels = এই টাইটেলের সংলাপে বক্তার কোনও লেবেল নেই।
metadata.speakers.map.label = বক্তার লেবেল → কাস্ট
metadata.speakers.apply.label = নামগুলো বদলে দিন
metadata.speakers.apply.disabled.tip = অন্তত একটা জোড়া বাছুন
metadata.speakers.remapped.flash = {n}টা মেলানো হল
metadata.speakers.refilled.flash.one = , {n}টায় অভিনেতা বসেছে
metadata.speakers.refilled.flash.other = , {n}টায় অভিনেতা বসেছে
# One label's row: what it maps onto, or nothing, or a name you type yourself.
metadata.remap.row.aria = {name} পুনঃনির্ধারণ
metadata.remap.keep.label = যেমন আছে তেমনই
metadata.remap.nocharacter.label = (চরিত্র নেই)
metadata.remap.cast.option = {character} — {actor}
metadata.remap.custom.label = নিজে লিখুন…
metadata.characters.action.merge.aria = {name}-কে আরেকটা চরিত্রের সঙ্গে মেলান
metadata.characters.action.delete.aria = {name}-কে মুছুন
metadata.characters.delete.confirm.title = {name}-কে মুছবেন?
metadata.characters.delete.confirm.body = শুধু এর পাতাটা সরে, সঙ্গে ছবি, বিবরণ, নোট আর লিংক; কাস্টে নামটা থেকে যাবে ({works})।
metadata.characters.delete.confirm.body.none = কোনো বই-সিনেমায় এ নেই, তাই শুধু এর পাতাটা সরে, সঙ্গে ছবি, বিবরণ, নোট আর লিংক।
metadata.characters.delete.done = {name} মোছা হয়েছে
metadata.characters.empty = এখনও কোনও চরিত্র নেই। চলচ্চিত্রের কাস্টের সঙ্গে আসে, নয়তো কোনও কাজে যোগ করুন।
metadata.characters.empty.no-works = প্রতিটি চরিত্রই কোনও না কোনও কাজে আছে।
metadata.characters.nomatch = এই ফিল্টারে কোনও চরিত্র মিলল না।
metadata.characters.work.aria = কোন সৃষ্টি
metadata.characters.work.all.label = সব সৃষ্টি
metadata.characters.work.filter.placeholder = সৃষ্টি খুঁজুন

# --- PEOPLE. Every author, actor, director, studio and speaker the library
# mentions, with a portrait and reference links.
# The five toggles. Studios are their own row rather than folded in with
# directors: the two share one stored column and are told apart only by media
# type, so listing them together would offer a studio for renaming as a director.
metadata.people.kind.author.label = লেখক
metadata.people.kind.all.label = সব ভূমিকা
metadata.people.kind.actor.label = অভিনেতা
metadata.people.kind.director.label = পরিচালক
metadata.people.kind.studio.label = স্টুডিও
metadata.people.kind.publisher.label = প্রকাশক
metadata.people.kind.speaker.label = বক্তা
metadata.people.fetch.label = যা নেই, আনুন
metadata.people.fetch.count.label = যা নেই, আনুন ({n})
metadata.people.fetch.progress = ছবি আর লিংক আসছে · {done}/{total}
metadata.people.fetch.flash.got.one = {n} জনের নতুন তথ্য মিলল
metadata.people.fetch.flash.got.other = {n} জনের নতুন তথ্য মিলল
metadata.people.fetch.flash.none.one = {n} জনের নতুন কিছু নেই
metadata.people.fetch.flash.none.other = {n} জনের নতুন কিছু নেই
metadata.people.fetch.flash.choose.one = {n} জনকে আপনার বেছে দিতে হবে
metadata.people.fetch.flash.choose.other = {n} জনকে আপনার বেছে দিতে হবে
metadata.people.fetch.flash.failed.one = {n} জনকে খোঁজা গেল না
metadata.people.fetch.flash.failed.other = {n} জনকে খোঁজা গেল না
# The first thing that went wrong, bracketed after the tally. The joining space
# is in the code, because the parser trims a value's ends.
metadata.people.fetch.flash.reason = ({error})
metadata.people.reverify.label = সেভ করাগুলো আবার মিলিয়ে দেখুন
metadata.people.reverify.tip = সব রাখা মানুষকে উৎসের সঙ্গে আবার মিলিয়ে দেখুন। কিছু সেভ হওয়ার আগে বদলগুলো আপনি দেখে নেবেন।
# The hole is bare and the dash carries the sense, so no marker lands on {noun}
# (§5.4). Both forms alike: Bengali has no verb agreement to change here.
# What an empty list says. FIVE, one per toggle: the studio line is new, because
# the table this replaces had four rows and a studio list with nothing in it drew
# an empty state with nothing in it.
metadata.people.empty.author = গ্রন্থাগারে এখনও কোনও লেখক নেই
metadata.people.empty.actor = কোনও সংলাপে এখনও অভিনেতার নাম নেই
metadata.people.empty.director = কোনও সিনেমায় এখনও পরিচালকের নাম নেই
metadata.people.empty.studio = কোনও গেমে এখনও স্টুডিওর নাম নেই
metadata.people.empty.publisher = লাইব্রেরির কোথাও এখনও প্রকাশকের নাম নেই
metadata.people.empty.speaker = এখনও কেউ কিছু বলেননি
metadata.people.empty.all = গ্রন্থাগারে এখনও কেউ নেই
metadata.people.nomatch = এই ফিল্টারে কেউ মিলল না।
metadata.people.column.roles = ভূমিকা
metadata.people.also = আরও {names}
metadata.people.portrait.aria = {name}-এর ছবি
metadata.people.search.tip = গ্রন্থাগারে “{name}” খুঁজুন
# ONE GLYPH, two words: fetch and refetch are the same act — go and get this
# person's photo and links — and the word flips only because the row already has
# some of it.
metadata.people.row.fetch.label = আনুন
metadata.people.row.refetch.label = আবার আনুন
metadata.people.row.fetch.busy = আনা হচ্ছে…
metadata.people.row.fetch.aria = {name}-এর ছবি ও লিংক আনুন
metadata.people.action.delete.aria = {name}-কে মুছুন
metadata.people.delete.confirm.title = {name}-কে মুছবেন?
metadata.people.delete.confirm.body = কোনো বই-সিনেমায় এঁর নাম নেই, তাই শুধু এঁর পাতাটা সরে, সঙ্গে ছবি, জীবনকাল, নোট আর লিংক।
metadata.people.delete.confirm.body.both = শুধু এঁর পাতাটা সরে, সঙ্গে ছবি, জীবনকাল, নোট আর লিংক; কাস্টে ({works}) আর উদ্ধৃতিতে ({quotes}) এঁর নাম থেকে যাবে।
metadata.people.delete.confirm.body.quoted = শুধু এঁর পাতাটা সরে, সঙ্গে ছবি, জীবনকাল, নোট আর লিংক; উদ্ধৃতিতে এঁর নাম থেকে যাবে ({quotes})।
metadata.people.delete.confirm.body.cast = শুধু এঁর পাতাটা সরে, সঙ্গে ছবি, জীবনকাল, নোট আর লিংক; কাস্টে এঁর নাম থেকে যাবে ({works})।
metadata.people.delete.done = {name} মোছা হয়েছে
metadata.people.row.fetch.busy.aria = {name}-এর ছবি ও লিংক আনা হচ্ছে
metadata.people.row.refetch.aria = {name}-এর ছবি ও লিংক আবার আনুন
# Near-duplicate spellings of one person, offered as a one-click merge. Same
# glyph and same act as the book merge above, and it rewrites names across the
# library either way.
metadata.people.dups.count = সম্ভবত ডুপ্লিকেট ({n}): কোন বানানটা রাখবেন?
# bn: রেখে rather than a marker on the hole: “{name}”-এ would be wrong for half the names that land there (§5.4).
metadata.people.merge.label = “{name}” রেখে এক করুন
metadata.people.merge.busy = এক করা হচ্ছে…

# ---------------------------------------------------------------------------
# settings.* (part two) — the nine cards Settings.jsx still held in English:
# Updates, the release log, Onboarding, Devices, the bin tile, Backup, the
# restore prompt, the metadata-key fields and the Metadata card itself. The
# cards migrated earlier — credits, colours, review scope, Type, language marks,
# the quiz panel, Features, button labels and Appearance — are above.
#
# WHAT WAS TAKEN OUT OF THE CODE, rather than merely moved:
#
#   The KEY FIELD LABELS were seven hardcoded strings ("Google Books key",
#   "IGDB client id"), and their aria-labels were assembled from them with a
#   .toLowerCase() and an article picked by hand — "Add a google books key",
#   which is neither translatable nor even right ("a IGDB client id"). The
#   supplier is a proper noun that vocab.source.* already spells, so a label is
#   now {source} + a noun, and the frames take the name whole.
#
#   The BIN TILE's count line was two JavaScript ternaries picking entry/entries
#   and quote/quotes. Both go through unit.* and common.count.phrase now.
#
#   The THEME PRESETS held their four names at module scope, which freezes the
#   language at import time. They hold keys — and the keys are the share sheet's
#   own four skins (share.image.theme.*), because there is one set of four skins
#   in this app and it should not be spelled twice.
#
#   The RESTORE and BACK UP prompts borrow the onboarding twin's words wherever
#   the control is literally the same one (shell.restore.source.*, its file
#   picker's aria, its upload label, and the three validate reasons). The two
#   screens are one operation seen from either end and are not to read as two
#   features.
# ---------------------------------------------------------------------------

# The fallback title for a card's info dot when the heading is not plain text.
settings.card.info.title = এটা কী

# --- the quiz card's own heading, which was the last literal left on it.

# --- Features: the heading beside the dot that was already keyed.

# --- the four credit separators. The CHIP draws the bare symbol — the character
# the splitter matches — and this is the name a screen reader reads instead. It
# used to read the stored token out raw.
# bn: The chip draws the bare symbol; these are what a screen reader says instead.
settings.credits.sep.comma.aria = কমা
settings.credits.sep.semicolon.aria = সেমিকোলন
settings.credits.sep.amp.aria = অ্যান্ড চিহ্ন
settings.credits.sep.and.aria = “and” শব্দটা

# --- Language marks: the standing paragraph above the rows. The rest of this
# panel was migrated earlier; this line was missed.


# ---------------------------------------------------------------------------
# UPDATES (admin only). Checked on demand, never in the background.
# ---------------------------------------------------------------------------
settings.updates.title = আপডেট
settings.updates.version.label = ভার্সন
settings.updates.releases.tip = GitHub-এ রিলিজ নোট
settings.updates.released.label = প্রকাশিত
settings.updates.released.unknown.label = প্রকাশের তারিখ নেই
# The roadmap line. {roadmap} is the link — markup never goes in a value.
# bn: {roadmap} is a link node; it sits after a colon rather than taking a case marker (§5.4).
settings.updates.roadmap.prose = সামনে কী আসছে আর কোন কোন বাগ আগে থেকেই জানা, সব {roadmap}-এ আছে — বাগ জানানোর আগে একবার দেখে নিন। অনুরোধ বা বাগ জানানোও ওখান থেকেই।
settings.updates.roadmap.link.label = রোডম্যাপ ↗
settings.updates.restarting.prose = হালনাগাদ হচ্ছে, আবার চালু হচ্ছে — Tippani ফিরলেই পাতাটা নিজে থেকে রিলোড হবে…
settings.updates.check.label = আপডেট আছে কি না দেখুন
settings.updates.check.busy = দেখা হচ্ছে…
settings.updates.channel.title = রিলিজের ধারা
settings.updates.channel.aria = কোন ধারার রিলিজ অনুসরণ করা হবে
settings.updates.channel.info.body = স্থিতিশীল: শুধু তৈরি হওয়া রিলিজ। প্রি-রিলিজ: পরীক্ষামূলক বিল্ডও — নতুন, কিন্তু বিগড়ানোর সম্ভাবনা বেশি। কোনোটাই নিজে থেকে ইনস্টল হয় না।
settings.updates.channel.stable.label = স্থিতিশীল
settings.updates.channel.prerelease.label = প্রি-রিলিজ
settings.updates.channel.implied.prerelease.prose = আপনি প্রি-রিলিজ চালাচ্ছেন, তাই আপনাআপনি প্রি-রিলিজই আসবে। শুধু তৈরি রিলিজ পেতে স্থিতিশীল বাছুন।
settings.updates.channel.implied.stable.prose = রিলিজ-করা বিল্ডের স্বাভাবিক ধারা — রিলিজ ক্যান্ডিডেটও দেখতে চাইলে বদলান
# A mono label: one short word or symbol pair, whatever the language.
settings.updates.current.label = ✓ আপ টু ডেট
settings.updates.unreachable.prose = GitHub-এ পৌঁছানো গেল না ({error}) — কানেকশন দেখে আবার চেষ্টা করুন
# {version} is the release that is available and arrives as a bold node;
# {current} is the build you are on.
settings.updates.available.prose = {version} এসে গেছে (আপনি চালাচ্ছেন {current})।
settings.updates.notes.label = রিলিজ নোট ↗
# {word} is the literal UPDATE the server compares byte for byte. It arrives as
# a bold node and is never translated.
settings.updates.confirm.prose = {version} নামিয়ে কন্টেনার রিস্টার্ট করতে {word} লিখুন:
settings.updates.apply.label = এখনই আপডেট করে রিস্টার্ট করুন
settings.updates.now.label = এখনই আপডেট
settings.updates.apply.busy = নতুন ইমেজ নামানো হচ্ছে — কয়েক মিনিট লাগতে পারে…
settings.updates.failed.prose = আপডেট শুরুই হল না — কন্টেনারের লগ দেখুন, বা নিচের মতো নিজে হাতে করুন
settings.updates.manual.prose = এক ক্লিকে হালনাগাদের জন্য Docker socket মাউন্ট করা, বা একটা socket proxy লাগে (README দেখুন)। নিজে হালনাগাদ করতে হোস্টে চালান:
settings.updates.copy.label = কপি
settings.updates.toast.reload = একটু পরে পাতাটা রিলোড করুন
settings.updates.toast.same = Tippani আবার চালু হলো, কিন্তু পুরনো বিল্ডেই — নতুন ইমেজ এখনো প্রকাশ হয়নি। কয়েক মিনিট পরে আবার চেষ্টা করুন।
settings.updates.toast.copied = কমান্ড কপি হয়েছে


# ---------------------------------------------------------------------------
# ONBOARDING — the guided tour's home.
# ---------------------------------------------------------------------------
# The Resume button carries its own step count, which is why it keeps its words.


settings.abs.title = অডিওবুকশেল্ফ
settings.abs.intro = আপনার বই ও শোনার অগ্রগতি এখানে এবং অডিওবুকশেল্ফে একই থাকে। শুনতে অডিওবুকশেল্ফের নিজস্ব ওয়েব প্লেয়ার বা অ্যাপ, অথবা টিপ্পনী অ্যান্ড্রয়েড অ্যাপ ব্যবহার করুন।
settings.abs.pill.connected = সংযুক্ত
settings.abs.pill.needs-login = আবার সাইন ইন করতে হবে
settings.abs.pill.off = সংযুক্ত নয়
settings.abs.offline = সার্ভার অফলাইন মোডে আছে, তাই এটি বন্ধ না করা পর্যন্ত অডিওবুকশেল্ফের সঙ্গে যোগাযোগ করবে না।
settings.abs.needs-login = অডিওবুকশেল্ফ আর সংরক্ষিত সাইন-ইন মানছে না। আবার সাইন ইন করতে পাসওয়ার্ড দিন।
settings.abs.address.label = সার্ভারের ঠিকানা
settings.abs.address.placeholder = https://audiobookshelf.example.com
settings.abs.username.label = ব্যবহারকারীর নাম
settings.abs.password.label = পাসওয়ার্ড
settings.abs.password.placeholder = শুধু সংযোগ করতে বা আবার সাইন ইন করতে লাগে
settings.abs.connect.action = সংযোগ করুন
settings.abs.signin.action = সাইন ইন
settings.abs.connected-as = {username} নামে {address}-এ সংযুক্ত।
settings.abs.libraries.label = যে লাইব্রেরি একই রাখা হবে
settings.abs.libraries.loading = অডিওবুকশেল্ফের লাইব্রেরি জানতে চাওয়া হচ্ছে…
settings.abs.libraries.none = অডিওবুকশেল্ফে বইয়ের কোনও লাইব্রেরি নেই।
settings.abs.libraries.not-books = বই নয়
settings.abs.libraries.save.action = সংরক্ষণ
settings.abs.libraries.saved = লাইব্রেরি সংরক্ষিত হল।
settings.abs.sync.action = এখনই সিঙ্ক করুন
settings.abs.sync.started = সিঙ্ক শুরু হয়েছে
settings.abs.disconnect.action = সংযোগ বিচ্ছিন্ন করুন
settings.abs.disconnected = সংযোগ বিচ্ছিন্ন হল। আপনার বই থেকে যাবে।
settings.abs.last = শেষ সিঙ্ক {when}: {linked}, {missing}টি পাওয়া যাচ্ছে না। প্রতি 15 মিনিটে চলে।
settings.abs.never = এখনও সিঙ্ক হয়নি। প্রতি 15 মিনিটে চলে।
settings.abs.linked.one = 1টি বই যুক্ত
settings.abs.linked.other = {n}টি বই যুক্ত
settings.abs.syncing = এখন সিঙ্ক হচ্ছে।
settings.abs.last.failed = শেষ সিঙ্ক শেষ হয়নি: {message}
settings.abs.ago.now = এইমাত্র
settings.abs.ago.minutes = {n} মিনিট আগে
settings.abs.ago.hours = {n} ঘণ্টা আগে
settings.abs.ago.days = {n} দিন আগে

settings.grimmory.title = গ্রিমরি
settings.grimmory.intro = আপনার গ্রিমরির বই, ফাইলের ধরন, কভার, উদ্ধৃতি ও পড়ার অবস্থা টিপ্পনীর সঙ্গে মিলিয়ে রাখা হয়। টিপ্পনী একবারই সাইন ইন করে, আপনার পাসওয়ার্ড রাখে না। পড়তে গ্রিমরি বা আপনার পড়ার অ্যাপ ব্যবহার করুন।
settings.grimmory.pill.connected = সংযুক্ত
settings.grimmory.pill.needs-login = আবার সাইন ইন করতে হবে
settings.grimmory.pill.off = সংযুক্ত নয়
settings.grimmory.offline = সার্ভার অফলাইন মোডে আছে, তাই সেটি বন্ধ না করা পর্যন্ত গ্রিমরির সঙ্গে যোগাযোগ করবে না।
settings.grimmory.needs-login = গ্রিমরি আর সংরক্ষিত সাইন ইন মানছে না। আবার সাইন ইন করতে পাসওয়ার্ড দিন।
settings.grimmory.address.label = সার্ভারের ঠিকানা
settings.grimmory.address.placeholder = https://grimmory.example.com
settings.grimmory.username.label = ব্যবহারকারীর নাম
settings.grimmory.password.label = পাসওয়ার্ড
settings.grimmory.password.placeholder = শুধু সংযোগ বা আবার সাইন ইনের জন্য লাগে
settings.grimmory.connect.action = সংযুক্ত করুন
settings.grimmory.signin.action = সাইন ইন
settings.grimmory.connected-as = {address}-এ {username} হিসেবে সংযুক্ত।
settings.grimmory.libraries.label = যেসব লাইব্রেরি আনা হবে
settings.grimmory.libraries.loading = গ্রিমরির কাছে লাইব্রেরির তালিকা চাওয়া হচ্ছে…
settings.grimmory.libraries.none = গ্রিমরিতে কোনো লাইব্রেরি নেই।
settings.grimmory.libraries.save.action = সংরক্ষণ
settings.grimmory.libraries.saved = লাইব্রেরি সংরক্ষিত।
settings.grimmory.sync.action = এখনই সিঙ্ক
settings.grimmory.sync.started = সিঙ্ক শুরু হয়েছে
settings.grimmory.disconnect.action = বিচ্ছিন্ন করুন
settings.grimmory.disconnected = বিচ্ছিন্ন করা হয়েছে। আপনার বই, উদ্ধৃতি ও রেটিং থেকে যাবে।
settings.grimmory.last = শেষ সিঙ্ক {when}: {linked}, {missing}টি পাওয়া যাচ্ছে না।
settings.grimmory.never = এখনও সিঙ্ক হয়নি। এখনই সিঙ্ক চাপুন।
settings.grimmory.linked.one = 1টি বই যুক্ত
settings.grimmory.linked.other = {n}টি বই যুক্ত
settings.grimmory.syncing = এখন সিঙ্ক হচ্ছে।
settings.grimmory.last.failed = শেষ সিঙ্ক শেষ হয়নি: {message}
settings.grimmory.ratings.label = রেটিং
settings.grimmory.push.label = গ্রিমরিতে পাঠান
settings.grimmory.push.off.label = বন্ধ
settings.grimmory.push.on.label = চালু
settings.grimmory.push.on = পাঠানো চালু।
settings.grimmory.push.off = পাঠানো বন্ধ।
settings.grimmory.audio-note = অডিওবুকের রেটিং টিপ্পনীতেই থাকে। অডিওবুকশেল্ফে তা রাখার জায়গা নেই।
settings.grimmory.details.label = বইয়ের বিবরণ
settings.grimmory.details.send.label = গ্রিমরিতে বিবরণ পাঠান
settings.grimmory.details.on = বিবরণ পাঠানো চালু।
settings.grimmory.details.off = বিবরণ পাঠানো বন্ধ।
settings.grimmory.details.words.off = বইয়ের নাম, ধারাবাহিক, সাল বা বর্ণনার কিছুই গ্রিমরিতে পাঠানো হয় না।
settings.grimmory.details.words.on = বইয়ের নাম, উপনাম, প্রকাশক, বর্ণনা, ধারাবাহিক, সাল, আইএসবিএন, পৃষ্ঠা ও ধরনে আপনার করা বদল প্রতিবার সিঙ্কে পাঠানো হয়, আর গ্রিমরিতে করা বদল ফিরে আসে। গ্রিমরি যা রাখতে পারে না তা এখানে থাকে এবং তথ্য-বিন্দু দিয়ে চিহ্নিত হয়।
settings.koreader.title = কোরিডার
settings.koreader.intro = একটি কোরিডার ই-রিডার যুক্ত করুন, বেছে নেওয়া বই পাঠান এবং পড়ার অবস্থা ও নোট মিলিয়ে রাখুন। খুললে এবং আবার দেখুন চাপলে সার্ভার থেকে এখানকার সবকিছু পড়া হয়।
settings.koreader.pill.off = কিছু যুক্ত নেই
settings.koreader.pill.paired = যুক্ত
settings.koreader.pill.connected = সংযুক্ত
settings.koreader.address.label = সার্ভারের ঠিকানা
settings.koreader.address.note = কোরিডার সার্ভার চাইলে এটি লিখুন।
settings.koreader.copy.label = কপি
settings.koreader.code.make = যুক্ত করার কোড বানান
settings.koreader.code.label = যুক্ত করার কোড
settings.koreader.code.note.one = একবারই চলে। আর 1 মিনিট আছে।
settings.koreader.code.note.other = একবারই চলে। আর {count} মিনিট আছে।
settings.koreader.code.failed = যুক্ত করার কোড বানানো গেল না।
settings.koreader.steps.label = ধাপ
settings.koreader.steps.refresh = আবার দেখুন
settings.koreader.step.done = শোনা গেছে
settings.koreader.step.waiting = অপেক্ষায়
settings.koreader.step.paired = কোরিডারে টুলস, তারপর Tippani, তারপর Pair with Tippani খুলুন। সার্ভারের ঠিকানা, তারপর কোডটি লিখুন।
settings.koreader.step.connected = কোরিডারে টুলস, তারপর Tippani, তারপর Test connection খুলুন।
settings.koreader.step.progress = ডিভাইসে একটি বই খুলে কয়েক পাতা পড়ে বন্ধ করুন। আপনার অবস্থা টিপ্পনীতে যাবে।
settings.koreader.step.notes = ডিভাইসে বইয়ের একটি অংশ উদ্ধৃতি হিসেবে তুলে রাখুন। নোটটি আপনার অপেক্ষায় থাকবে; টিপ্পনী অ্যাপে গিয়ে মেনে নিন।
settings.koreader.install = প্রথমে tippani.koplugin ফোল্ডারটি কোরিডারের plugins ফোল্ডারে কপি করে কোরিডার আবার চালু করুন।
settings.koreader.devices.label = আপনার কোরিডার
settings.koreader.devices.none = এখনও কিছু যুক্ত হয়নি।
settings.koreader.device.seen = শেষ দেখা {when}
settings.koreader.device.unseen = এখনও কোনো সাড়া পাওয়া যায়নি
settings.koreader.device.books = তাকে থাকা বই
settings.koreader.opds.label = ক্যাটালগের ঠিকানা
settings.koreader.opds.note = কোরিডার থেকে লাইব্রেরি ঘুরে দেখতে সার্চ, তারপর OPDS catalog খুলে + চাপুন এবং এই ঠিকানা বসান। ব্যবহারকারীর নাম যেকোনো কিছু হতে পারে; পাসওয়ার্ড হলো একটি কোরিডার ক্রেডেনশিয়াল।
settings.koreader.shelf.note = কোন বই কোন ডিভাইসে যাবে তা বইয়ের নিজের পাতায়, তার কোরিডার বোতাম থেকে বেছে নিন।
settings.koreader.failed = কোরিডারের সেটআপ পড়া গেল না।
common.work.koreader.label = কোরিডার
common.work.koreader.tip = এই বইটি একটি কোরিডারের তাকে রাখুন
common.work.koreader.title = কোরিডারের তাক
common.work.koreader.intro = ডিভাইসের তাকে থাকা বই আপনার লাইব্রেরি ফোল্ডার থেকে নামানোর জন্য সেই কোরিডারকে দেওয়া হয়।
common.work.koreader.none = এখনও কোনো কোরিডার যুক্ত নেই। সেটিংসে, সংযোগের অধীনে একটি যুক্ত করুন।
common.work.koreader.device.aria = {name} এর তাকে
common.work.koreader.device.sub = শেষ দেখা {when}
common.work.koreader.device.unseen = এখনও কোনো সাড়া পাওয়া যায়নি
common.work.koreader.nofile = এই বইয়ের কোনো ইবুক লাইব্রেরি ফোল্ডারে নেই, তাই কোরিডারে পাঠানোর কিছু নেই।
common.work.koreader.failed = কোরিডারের তাক পড়া গেল না।
common.work.koreader.added = {name} এর তাকে যোগ হয়েছে।
common.work.koreader.removed = {name} এর তাক থেকে সরানো হয়েছে।
settings.speech.title = স্পিচ মডেল
settings.speech.count = {total}টির মধ্যে {ready}টি প্রস্তুত
settings.speech.intro = ফোনের টিপ্পনী অ্যাপ নিজের স্পিচ মডেল এই সার্ভার থেকে নামায়। প্রতিটি মডেল এখানে একবার আনুন; সার্ভার তার চেকসাম মিলিয়ে দেখে এবং রেখে দেয়। প্রতিটি মডেলের সঙ্গে বক্তা আলাদা করার দুটি ফাইলও আসে। সার্ভারে কিছু ট্রান্সক্রাইব হয় না। শুধু অ্যাডমিনের জন্য।
settings.speech.model.tiny = ইংরেজি, ছোট (tiny.en)
settings.speech.model.base = ইংরেজি, বড় (base.en)
settings.speech.model.tiny-timed = ছোট, শব্দের সময়সহ (tiny, বহুভাষিক)
settings.speech.model.base-timed = বড়, শব্দের সময়সহ (base, বহুভাষিক)
settings.speech.size = প্রায় {n} এমবি
settings.speech.licence.title = লাইসেন্স: {name}
settings.speech.licence.body = হাগিং ফেস থেকে। {licence}
settings.speech.state.absent = সার্ভারে নেই
settings.speech.state.fetching = আনা হচ্ছে
settings.speech.state.ready = প্রস্তুত
settings.speech.state.failed = ব্যর্থ
settings.speech.fetch.action = সার্ভারে আনুন
settings.speech.remove.action = সার্ভার থেকে সরান
settings.speech.removed = সার্ভার থেকে সরানো হল। যে ফোন আগেই নামিয়েছে তাতে থেকে যায়।
settings.speech.disk = ডিস্কে লাগছে: {n} এমবি। মডেল ব্যাকআপে ধরা হয় না।
settings.fonts.title = ফন্ট
settings.fonts.sub = আপনার যোগ করা ফন্ট সার্ভারে থাকে এবং প্রতিটি ডিভাইসে দেখা যায়।
settings.fonts.builtin.title = অ্যাপের সঙ্গে আসা
settings.fonts.builtin.note = অ্যাপের সঙ্গে আসা। সাধারণ, ইটালিক, বোল্ড ও বোল্ড ইটালিক।
settings.fonts.yours.title = আপনার
settings.fonts.yours.empty = আপনি এখনও কোনো ফন্ট যোগ করেননি।
settings.fonts.detail = {style} · {weight} · {format} · {size}
settings.fonts.style.normal = সোজা
settings.fonts.style.italic = ইটালিক
settings.fonts.delete.label = ফন্ট মুছুন
settings.fonts.delete.confirm = {name} মুছবেন?
settings.fonts.delete.note = ফোনগুলো পরের সিঙ্কে এটি হারাবে।
settings.fonts.upload.label = ফন্ট আপলোড
settings.fonts.upload.tip = TTF, OTF বা WOFF2 ফাইল বেছে নিন
settings.fonts.dialog.title = {name} যোগ করুন
settings.fonts.family.label = পরিবারের নাম
settings.fonts.family.blocked = পরিবারের একটি নাম দিন
settings.fonts.style.label = ধরন
settings.fonts.weight.label = ওজন
settings.fonts.weight.thin = অতি পাতলা
settings.fonts.weight.extralight = অতিহালকা
settings.fonts.weight.light = হালকা
settings.fonts.weight.regular = সাধারণ
settings.fonts.weight.medium = মাঝারি
settings.fonts.weight.semibold = আধা-মোটা
settings.fonts.weight.bold = মোটা
settings.fonts.weight.extrabold = অতিমোটা
settings.fonts.weight.black = কালো
settings.fonts.save.tip = এই ফন্ট আপলোড করুন
settings.savedwords.title = সংরক্ষিত শব্দ
settings.savedwords.sub = অ্যাপে পড়ার সময় আপনার সংরক্ষণ করা শব্দ, ভাষা অনুযায়ী। এখানে লেখা নোট ফোনের পরের সিঙ্কের পরে সেখানে দেখা যাবে।
settings.savedwords.empty = আপনি এখনও কোনো শব্দ সংরক্ষণ করেননি।
settings.savedwords.edit.label = নোট সম্পাদনা
settings.savedwords.edit.aria = {word}-এর নোট সম্পাদনা
settings.savedwords.delete.aria = {word} শব্দ মুছুন
settings.savedwords.delete.label = শব্দ মুছুন
settings.savedwords.delete.confirm = {word} মুছবেন?
settings.savedwords.delete.note = ফোন পরের সিঙ্কে এটি হারাবে।
settings.savedwords.dialog.title = {word}-এর নোট
settings.savedwords.note.label = নোট
settings.savedwords.save.tip = এই নোট সংরক্ষণ করুন




# The close on both prompts: backing out of a form is not the same as closing a
# window you were only reading.
settings.prompt.close.tip = বাতিল করে বন্ধ করুন

# ---------------------------------------------------------------------------
# THE METADATA CARD — All sources: its rows, and the key fields under them.
# ---------------------------------------------------------------------------
settings.metadata.area.books.label = বইয়ে
settings.metadata.area.films.label = সিনেমায়
settings.metadata.area.games.label = গেমে
settings.metadata.area.pictures.label = ছবিতে
settings.metadata.area.people.label = মানুষের খোঁজে
# Half an IGDB pair fails at the Twitch token exchange, which arrives as a
# lookup failure — so the missing half is named. {half} is one of the nouns
# below, not a sentence.
settings.metadata.igdb.half.prose = IGDB-র দুটো অংশই লাগে — {half} এখনো ফাঁকা, তাই গেম খোঁজা কাজ করবে না।

# --- a key field's NAME: the supplier, then the noun beside it. The supplier is
# a proper noun and comes from vocab.source.*; only the noun is copy. Seven
# hardcoded labels became this plus five words.
settings.keys.field.label = {source} {noun}
settings.keys.noun.key = চাবি
# "client id" and "secret" are the field names on Twitch's own console — field
# identifiers, so they appear as themselves (see metadata.help.igdb).
# bn: The field names on Twitch's own console appear as themselves (§8).
settings.keys.noun.client-id = client id
settings.keys.noun.secret = secret
settings.keys.noun.cookie = কুকি
settings.keys.noun.domain = ডোমেন
# The subscriber number a free TheTVDB key logs in with. Their own site calls it
# a PIN, so it appears as itself.
settings.keys.noun.pin = PIN

settings.keys.google.hint = ঐচ্ছিক; দিনে মোটামুটি 1,000-এর বেশি খোঁজ হলে তবেই লাগে। console.cloud.google.com → Books API চালু করুন → একটা চাবি তৈরি করুন।
settings.keys.google.placeholder = ঐচ্ছিক
settings.keys.tmdb.hint = সিনেমা আর শো-এর জন্য, TheTVDB-র পরে চেষ্টা হয়। themoviedb.org → Settings → API → বিনামূল্যের v3 চাবি (v4 টোকেনেও চলে)। অ্যাপের ভেতরের ভাগ করা চাবির বদলে এটা খাটে।
settings.keys.tmdb.placeholder = ভেতরের চাবির বদলে — v3 চাবি বা v4 টোকেন
settings.keys.tvdb.hint = সিনেমা আর শো-এর জন্য প্রথমেই এটা চেষ্টা হয়; চরিত্রের ছবি শুধু এখানেই মেলে। thetvdb.com → Dashboard → API keys। বিনামূল্যের চাবি হলে নিচের পিনও লাগবে।
settings.keys.tvdb-pin.hint = শুধু বিনামূল্যের TheTVDB চাবির জন্য — পিন ছাড়া ওটা কাজ করে না। thetvdb.com → আপনার অ্যাকাউন্ট → Subscriber PIN।
settings.keys.tvdb-pin.placeholder = শুধু বিনামূল্যের চাবিতে
settings.keys.tvdb.placeholder = v4 চাবি — ঐচ্ছিক
settings.keys.igdb-id.hint = শুধু গেমের জন্য; IGDB-তে ঢুকতে হয় Twitch দিয়ে। dev.twitch.tv/console → Register Your Application → client ID কপি করুন। নিচের সিক্রেটও লাগবে।
settings.keys.igdb-id.placeholder = গেমের জন্য (Twitch)
settings.keys.igdb-secret.hint = একই Twitch অ্যাপ্লিকেশন থেকে: “New Secret” চাপুন। একবারই দেখায়।
settings.keys.igdb-secret.placeholder = গেমের জন্য (Twitch)
# ⚠ .caveat AND NOT .hint, DELIBERATELY. This one runs to 440 characters and the
# 240-character dot budget measures .hint in both languages. It is a security
# warning with a procedure in it — fragile, against Amazon's terms, grants
# account access, and here is where the header is — and no clause in it can be
# dropped to fit a cap, so it is named for what it is instead. Keep it that way.
# bn: .caveat and not .hint — 440 characters of security warning with a procedure in it; nothing can be cut to reach the dot budget.
settings.keys.amazon-cookie.caveat = ঐচ্ছিক — ASIN থাকলেই কভার আসে। কুকি দিলে বিবরণ আর ধরনও আসে, তবে এটা সহজে বিগড়ায়, Amazon-এর নিয়মের বাইরে, আর এতে আপনার অ্যাকাউন্টে ঢোকা যায়; ওয়েব পাতায় এটা দেখানো হয় না, তবে অ্যাডমিনের সাইন-ইন করা অ্যাপ এটা পড়তে পারে। পেতে হলে Amazon-এ লগ-ইন করে DevTools (F12) → Network খুলুন, যেকোনো amazon অনুরোধ বেছে পুরো "cookie:" হেডারটা কপি করুন।
settings.keys.amazon-cookie.placeholder = ঐচ্ছিক
# THE SUFFIX, NOT THE HOST — see en.txt for why. The field takes a whole URL
# all the same and keeps only this part.
settings.keys.amazon-domain.hint = আপনার বই কোন Amazon দোকানের — amazon-এর পরের অংশটা, যেমন com, de বা com.au।
# A domain to type, not a word to read.
settings.keys.amazon-domain.placeholder = com
# THE HEADING IS SHORT AND THE ARIA IS WHOLE — see en.txt.
settings.keys.google-scrape.title = গুগল ছবির ফল
settings.keys.google-scrape.aria = গুগল ছবির ফল সরাসরি পড়া হবে
settings.keys.google-scrape.info.body = অন্য কোনো সূত্রে ছবি না মিললে তবেই এটা কাজে লাগে। চাবি লাগে না, কিন্তু অনুরোধ যায় এই সার্ভার থেকে — Google আটকালে বা সীমা বসালে এখানকার সবার অসুবিধা হবে। শুরুতে বন্ধ থাকে।

# --- the row's own controls. A secret is write-only, so "stored" is the whole of
# what can be reported about one; a non-secret shows its value instead.
settings.keys.unset.label = দেওয়া নেই
settings.keys.need.bundled.label = সঙ্গেই আছে
settings.keys.need.required.label = লাগবে
settings.keys.need.optional.label = ইচ্ছেমতো
settings.keys.legend.label = চিহ্ন:
metadata.work.goto.label = রচনাটিতে যান
metadata.work.goto.aria = {title}-এ যান
settings.keys.card.info = বই, ফিল্ম, গেম আর ছবির জন্য অ্যাপ যাদের জিজ্ঞেস করে, তাদের সবাই। চাবিগুলো সার্ভারে রাখা থাকে আর সব অ্যাকাউন্ট ভাগ করে ব্যবহার করে, তাই শুধু একজন অ্যাডমিন সেগুলো দেখতে বা বদলাতে পারেন।
settings.keys.saved.tip = সেভ আছে

settings.sources.group.title = সব সূত্র
settings.sources.need-key.prose.one = {count}টির জন্য আগে একটা চাবি লাগবে, তবেই জিজ্ঞেস করা যাবে
settings.sources.need-key.prose.other = {count}টির জন্য আগে চাবি লাগবে, তবেই জিজ্ঞেস করা যাবে
settings.sources.records.tip.one = আপনার লাইব্রেরির {count}টি ঘর {source} থেকে এসেছে
settings.sources.records.tip.other = আপনার লাইব্রেরির {count}টি ঘর {source} থেকে এসেছে
settings.sources.records.people.tip.one = কোনো ঘর নয়, তবে আপনার লাইব্রেরির {count} জনের লিংক বা তথ্য {source} থেকে এসেছে
settings.sources.records.people.tip.other = কোনো ঘর নয়, তবে আপনার লাইব্রেরির {count} জনের লিংক বা তথ্য {source} থেকে এসেছে
settings.sources.fields.one = {n}টা ঘর
settings.sources.fields.other = {n}টা ঘর
settings.sources.test.aria = {source}-কে একটা পরীক্ষামূলক প্রশ্ন করুন
settings.sources.test.tip = {source}-এর কাছে নিশ্চিত থাকা একটা জিনিস চেয়ে দেখা হবে, আর যা আসবে তা জানানো হবে
settings.sources.test.off.tip = {source}-কে জিজ্ঞেস করতে এই সারির সেটআপে "গুগল ছবির ফল" চালু করুন
settings.sources.setup.aria = {source} সেটআপ করুন
settings.sources.test-all.label = সব পরীক্ষা করুন
settings.sources.test-all.tip = এই সার্ভারে যে সূত্রগুলোকে জিজ্ঞেস করা যায়, প্রত্যেককে জিজ্ঞেস করা হবে
settings.sources.testing.label = জিজ্ঞেস করা হচ্ছে…
settings.sources.answered.label = উত্তর এসেছে · {n}টি পাওয়া গেছে
settings.sources.empty.label = উত্তর এসেছে · কিছু পাওয়া যায়নি
settings.sources.dry.label = উত্তর এসেছে · পরপর {n} বার কিছু পাওয়া যায়নি
settings.sources.fail.offline.prose = {source}-এর কাছে পৌঁছানো যায়নি: সার্ভার অফলাইনে রাখা আছে
settings.sources.fail.timeout.prose = {source}-এর কাছে পৌঁছানো যায়নি: সময়মতো উত্তর আসেনি
settings.sources.fail.unreachable.prose = {source}-এর কাছে পৌঁছানো যায়নি: সংযোগ হয়নি
settings.sources.fail.other.prose = {source} একটা ভুলের খবর দিয়েছে
settings.sources.offline-count.prose.one = সার্ভার অফলাইনে থাকায় {count}টি সূত্রের উত্তর আসেনি
settings.sources.offline-count.prose.other = সার্ভার অফলাইনে থাকায় {count}টি সূত্রের উত্তর আসেনি
settings.sources.failed-count.prose.one = {count}টি সূত্রের উত্তর আসেনি
settings.sources.failed-count.prose.other = {count}টি সূত্রের উত্তর আসেনি
settings.sources.details.label = বিস্তারিত
settings.sources.details.aria = বিস্তারিত: {source}
settings.sources.details.line.prose = {area}: {error}
# {name} is a whole field name — "Google Books key" — and goes in unaltered.
# These two replaced "Add a google books key", lower-cased in code.
settings.keys.add.aria = {name} দিন
settings.keys.replace.aria = {name} বদলান
settings.keys.save.blank.tip = ফাঁকা রেখে সেভ করলে চাবিটা মুছে যাবে
settings.keys.toast.cleared = মুছে গেল

# ===========================================================================
# SETTINGS › JOBS — what the server is doing for you, and what it has done.
#
# A JOB is one run of something a reader started: a fill, a cover fetch, a
# backup, a single lookup. One runs at a time across the whole server; the rest
# wait their turn in the order they were started. Finished jobs are kept, with
# their logs, for 30 days. The server sends a job as data — a kind, a subject,
# some counts — and every sentence about it is composed here.
# ===========================================================================

# --- what a job is called, by its kind. \`lookup-book\` is the kind \`lookup.book\`:
# a key cannot hold a dot inside one segment. A kind this screen does not know
# yet is simply "Job".
# bn: a job's name is a noun phrase — কভার আনা, not the button's কভার আনুন —
# because it names a run that happened, not a press still to make.
settings.jobs.kind.fill = শূন্যস্থান পূরণ
settings.jobs.kind.covers = কভার আনা
settings.jobs.kind.people = মানুষের তথ্য আনা
settings.jobs.kind.reverify = আবার মিলিয়ে দেখা
settings.jobs.kind.reverify-apply = মিলিয়ে দেখা বদল বসানো
settings.jobs.kind.backup = ব্যাকআপ
# bn: the step's button (আগে একটা ব্যাকআপ ডাউনলোড করুন) as a noun phrase, so Current jobs says what was pressed; আগাম কপি, which names the "safety", was the other
settings.jobs.kind.backup-safety = ব্যাকআপ ডাউনলোড
settings.jobs.kind.lookup-book = বই খুঁজে দেখা
settings.jobs.kind.lookup-movie = টাইটেল খুঁজে দেখা
settings.jobs.kind.lookup-images = ছবি খোঁজা
settings.jobs.kind.lookup-portrait = মুখের ছবি খোঁজা
settings.jobs.kind.lookup-links = তথ্যসূত্রের পাতা খোঁজা
# bn: names what the row's Fetch does (a photo and links) rather than "person lookup"; the row's subject is the person's name
settings.jobs.kind.lookup-person = ছবি ও লিংক আনা
settings.jobs.kind.lookup-signature = সই আনা
settings.jobs.kind.lookup-reverify = একটা আবার মিলিয়ে দেখা
settings.jobs.kind.lookup-cast-image = কাস্টের একটা ছবি
settings.jobs.kind.lookup-cast-imdb = IMDb থেকে কাস্ট
settings.jobs.kind.lookup-cast-tvdb = TheTVDB থেকে কাস্ট
settings.jobs.kind.lookup-cast-art = কাস্টের ছবি
settings.jobs.kind.update-check = আপডেট আছে কি না দেখা
settings.jobs.kind.update-apply = আপডেট
settings.jobs.kind.metadata-test = সূত্র পরীক্ষা
# bn: বিজ্ঞপ্তির পরীক্ষা, not পরীক্ষার বিজ্ঞপ্তি, which reads as an exam notice
settings.jobs.kind.notify-test = বিজ্ঞপ্তির পরীক্ষা
settings.jobs.kind.signin-oidc = সিঙ্গল সাইন-অন
settings.jobs.kind.work-save = উৎস সেভ
# bn: মানুষের তথ্য, the words the bulk people fetch already uses (মানুষের তথ্য আনা); মানুষ সেভ alone reads as saving a human
settings.jobs.kind.person-save = মানুষের তথ্য সেভ
settings.jobs.kind.character-save = চরিত্রের ছবি
settings.jobs.kind.import = ইমপোর্ট
# bn: মেনে নেওয়া, the staging screen's verb (সব মেনে নিন) as a noun phrase; ইমপোর্ট করা উদ্ধৃতি মেনে নেওয়া was the other, a word longer
settings.jobs.kind.import-approve = ইমপোর্টের উদ্ধৃতি মেনে নেওয়া
settings.jobs.kind.library-scan = লাইব্রেরি খোঁজা
settings.jobs.kind.abs-sync = অডিওবুকশেল্ফ সিঙ্ক
settings.jobs.kind.grimmory-sync = গ্রিমরি সিঙ্ক
settings.jobs.kind.models-fetch = স্পিচ মডেল ডাউনলোড
settings.jobs.kind.restore = ফিরিয়ে আনা
settings.jobs.kind.reset = সব ডেটা মুছে ফেলা
settings.jobs.kind.notify-daily = দৈনিক অনুশীলনী
# bn: an HTTP request → রিকোয়েস্ট; অনুরোধ is a favour asked of a person
settings.jobs.kind.request = রিকোয়েস্ট
settings.jobs.kind.dates = তারিখ খোঁজা
settings.jobs.kind.other = কাজ

# --- the six states, as a chip and as a row's word. Queued and running are a job
# still in the queue; the other four are how it ended. INTERRUPTED is the server
# stopping under it — a restart, a shutdown, a restore — where STOPPED is somebody
# pressing Stop.
# bn: queued is অপেক্ষার তালিকায়, the queue's own word from the sheet — the job
# is IN the list, so nothing inanimate is said to wait (v3.7).
settings.jobs.state.queued = অপেক্ষার তালিকায়
settings.jobs.state.running = চলছে
settings.jobs.state.succeeded = সফল
# bn: ব্যর্থ for the chip; a count of failures elsewhere says পারা গেল না, which is a sentence and too long for a chip
settings.jobs.state.failed = ব্যর্থ
settings.jobs.state.stopped = থামানো হয়েছে
settings.jobs.state.interrupted = মাঝপথে থেমেছে

# --- what a finished job did, one phrase per count. The screen joins them with
# " · " in code, so each phrase carries its own word order.
# bn: বাকি, as import.row.staged counts what an import staged
settings.jobs.count.staged.one = {n}টা উদ্ধৃতি জমা হয়েছে
settings.jobs.count.staged.other = {n}টা উদ্ধৃতি জমা হয়েছে
settings.jobs.count.added.one = {n}টা যোগ হয়েছে
settings.jobs.count.added.other = {n}টা যোগ হয়েছে
settings.jobs.count.fields.one = {n}টা ঘর ভরেছে
settings.jobs.count.fields.other = {n}টা ঘর ভরেছে
settings.jobs.count.fetched.one = {n}টা এসেছে
settings.jobs.count.fetched.other = {n}টা এসেছে
# A cover fetch that also filled in a work's details on the way.
settings.jobs.count.enriched.one = {n}টা মেটাডেটা পেয়েছে
settings.jobs.count.enriched.other = {n}টা মেটাডেটা পেয়েছে
settings.jobs.count.ok.one = {n}টা হয়েছে
settings.jobs.count.ok.other = {n}টা হয়েছে
settings.jobs.count.items.one = {n}টা দেখা হল
settings.jobs.count.items.other = {n}টা দেখা হল
settings.jobs.count.changes.one = {n}টায় বদল
settings.jobs.count.changes.other = {n}টায় বদল
settings.jobs.count.applied.one = {n}টা বসেছে
settings.jobs.count.applied.other = {n}টা বসেছে
# A work with no provider id pinned, which a fill or a re-verify cannot look up.
settings.jobs.count.unpinned.one = {n}টার বাঁধা id নেই
settings.jobs.count.unpinned.other = {n}টার বাঁধা id নেই
settings.jobs.count.choose.one = {n}টা বেছে দিতে হবে
settings.jobs.count.choose.other = {n}টা বেছে দিতে হবে
settings.jobs.count.scanned.one = {n}টি ফাইল দেখা হয়েছে
settings.jobs.count.scanned.other = {n}টি ফাইল দেখা হয়েছে
settings.jobs.count.found.one = {n}টি মিলেছে
settings.jobs.count.found.other = {n}টি মিলেছে
settings.jobs.count.skipped.one = {n}টা বাদ
settings.jobs.count.skipped.other = {n}টা বাদ
settings.jobs.count.filled.one = {n}টা তারিখ বসেছে
settings.jobs.count.filled.other = {n}টা তারিখ বসেছে
settings.jobs.count.disagree.one = {n}টার সাল মেলে না
settings.jobs.count.disagree.other = {n}টার সাল মেলে না
settings.jobs.count.none.one = {n}টার তারিখ পাওয়া যায়নি
settings.jobs.count.none.other = {n}টার তারিখ পাওয়া যায়নি
settings.jobs.count.unlinked.one = {n}টার জিজ্ঞেস করার জায়গা নেই
settings.jobs.count.unlinked.other = {n}টার জিজ্ঞেস করার জায়গা নেই
settings.jobs.count.kept.one = {n}টা আপনার মতোই রাখা হয়েছে
settings.jobs.count.kept.other = {n}টা আপনার মতোই রাখা হয়েছে
settings.jobs.count.failed.one = {n}টা পারা গেল না
settings.jobs.count.failed.other = {n}টা পারা গেল না
# A running job's progress, under its title.
settings.jobs.progress = {total}-এর মধ্যে {done}
# How long a job took. Symbols beside digits, like the half-life's {n}h.
# bn: unchanged, for the half-life's reason (§6.3) — a letter beside a Western
# digit is a symbol, and a column of durations reads down the digits.
settings.jobs.took.s = {s}s
settings.jobs.took.m = {m}m {s}s
settings.jobs.took.h = {h}h {m}m


# A waiting job's one line. "Ahead" counts every job before it in the queue,
# whoever started it, the running one included.
settings.jobs.current.ahead.one = অপেক্ষার তালিকায় — আগে একটা কাজ
settings.jobs.current.ahead.other = অপেক্ষার তালিকায় — আগে {n}টা কাজ
settings.jobs.current.next = অপেক্ষার তালিকায় — এরপরেই

# bn: উৎস for "work" (unit.work); the job's name in Current and Past jobs too
settings.jobs.common.fill-all.label = সব উৎসের শূন্যস্থান পূরণ
# bn: "missing people" are people whose details are missing: না-থাকা তথ্য. মানুষের যা নেই, আনা was the other
settings.jobs.common.people-missing.label = মানুষের না-থাকা তথ্য আনা


# --- System logs: the app's own log, for an admin.
settings.logs.title = সার্ভারের লগ
# bn: a log "level" → স্তর; the chips below name the levels themselves
settings.logs.level.aria = কোন স্তরের লাইন দেখাবে
settings.logs.level.error.label = গোলমাল
settings.logs.level.warn.label = সতর্কতা
settings.logs.level.info.label = তথ্য
# A request the server answered: a read, a save, a sign-in.
settings.logs.level.request.label = রিকোয়েস্ট
# A file the server handed out — a cover, a font, the app itself. Off by default.
settings.logs.level.asset.label = ফাইল
settings.logs.level.trace.label = ট্রেস
settings.logs.level.last = অন্তত একটা স্তর চালু রাখতে হয়।
settings.logs.range.aria = কত আগে পর্যন্ত
settings.logs.range.hour.label = গত এক ঘণ্টা
settings.logs.range.day.label = গত 24 ঘণ্টা
settings.logs.range.week.label = গত 7 দিন
settings.logs.range.month.label = গত 30 দিন
settings.logs.search.placeholder = শব্দ
settings.logs.search.aria = সার্ভারের লগে খুঁজুন
settings.logs.lines.aria = সিস্টেম লগের লাইন
settings.logs.copy.aria = লাইনগুলো কপি করুন
settings.logs.empty = কোনও লাইন মেলেনি।
settings.logs.more.label = আরও পুরোনো দেখান
settings.logs.export.shown.label = যা দেখা যাচ্ছে
settings.logs.export.all.label = সব
settings.logs.export.all.aria = রাখা সব লগ এক্সপোর্ট করুন (30 দিন)

# ===========================================================================
# SHARED VOCABULARY THE LAST THREE SCREENS ASKED FOR.
#
# error.* keyed by WHAT FAILED, a handful of countable people-nouns beside the
# unit.actor that already existed, one field label and one shared verb. They
# sit here rather than up in the frame section for the reason the section below
# gives about its own contents: a screen asked for them first, and nothing is
# defined twice, so a translator can search the namespace and find all of it.
# ===========================================================================

error.load.recall = এই উদ্ধৃতির উত্তরগুলো পড়া গেল না
common.field.favourite.label = প্রিয়

# --- from metadata ---
# Re-fetching covers and metadata across the whole library (POST /covers/refetch).
error.refetch.covers = কভার আবার আনা গেল না
# The duplicate-title scan (GET /metadata/duplicates).
error.scan.duplicates = ডুপ্লিকেট খুঁজে পাওয়া গেল না
# Merging, both kinds: two books into one, and two spellings of one person into
# one name. One act, one error.
error.merge.failed = এক করা গেল না
# The speaker remap will not run with nothing mapped. {action} is the name of the
# button that DOES work with nothing mapped, so the button is named once.
error.validate.mapping-required = অন্তত একটা জোড়া বাছুন, নয়তো “{action}” ব্যবহার করুন।

# The four countable people-nouns beside the existing unit.actor. The Metadata
# screen counts all five ("3 authors still need photos or links"); the studio row
# is the one that was silently missing before.
unit.author.one = লেখক
unit.author.other = লেখক
unit.director.one = পরিচালক
unit.director.other = পরিচালক
unit.studio.one = স্টুডিও
unit.studio.other = স্টুডিও
unit.publisher.one = প্রকাশক
unit.publisher.other = প্রকাশক
unit.speaker.one = বক্তা
unit.speaker.other = বক্তা
unit.person.one = জন
unit.person.other = জন


# Updates.
error.check.updates = আপডেট আছে কি না দেখা গেল না
error.update.start = আপডেট শুরুই হল না
# A clipboard write the browser refused — the command is still on screen.
error.copy.manual = কপি করা গেল না — নিজে সিলেক্ট করে কপি করুন





# ===========================================================================
# THE REST OF THE SHARED VOCABULARY — common.field.* and one shell key.
#
# These sit in namespaces the frame section above also writes into, and they are
# down here rather than up there because a screen asked for them first. The rest
# of common.field.* is in the frame section under "shared field chrome"; nothing
# is defined twice, so a translator can search the namespace and find all of it.
# ===========================================================================

# The stored-column labels. THE POINT OF ONE KEY PER COLUMN is that the add
# form, the bulk editor, the table head, the share credit and the export
# heading agree — which they do in English today, by accident, and which is the
# first property a per-screen key would lose.
common.field.title.label = নাম
common.field.subtitle.label = উপশিরোনাম
common.field.people.label = মানুষ
common.field.author.label = লেখক
common.field.translator.label = অনুবাদক
common.field.editor.label = সম্পাদক
common.field.month-day.label = মাস ও দিন
common.field.year.label = সাল
common.field.text-order.label = কোন লেখাটি আগে
common.field.text-order.inherit.action = আমার সেটিংস অনুসরণ করো
common.field.text-order.inherit.note = এই ভাষার জন্য তোমার সেটিংস অনুসরণ করা হচ্ছে।
common.field.pages.label = পৃষ্ঠা
common.field.series.label = সিরিজ
common.field.series-no.label = সিরিজে নম্বর
common.field.isbn.label = ISBN
common.field.asin.label = ASIN
common.field.genres.label = ঘরানা
common.field.genres.placeholder = ঘরানা যোগ করুন…
common.field.description.label = বিবরণ
common.field.note.label = নোট
common.field.tags.label = ট্যাগ
common.field.tags.placeholder = ট্যাগ যোগ করুন…
common.field.quote.label = উদ্ধৃতি
common.field.chapter-no.label = অধ্যায় নম্বর
common.field.chapter-name.label = অধ্যায়ের নাম
common.field.chapter-no.offer = অধ্যায় {no}?
common.field.chapter-name.offer = “{name}”?
common.field.location.label = লোকেশন
common.field.character.label = চরিত্র
common.field.actor.label = অভিনেতা
common.field.timestamp.label = সময়
common.field.season.label = সিজন
common.field.episode.label = এপিসোড
common.field.episode-name.label = এপিসোডের নাম
common.field.act.label = অঙ্ক
common.field.quest.label = কোয়েস্ট
common.field.speaker.label = বক্তা
common.field.occasion.label = উপলক্ষ
common.field.occasion.placeholder = একটা ভাষণ, একটা চিঠি…
common.field.place.label = জায়গা
common.field.place.placeholder = কোথায়
common.field.region.label = অঞ্চল
common.field.recipient.label = প্রাপক
common.field.work-title.label = উৎসের নাম
common.field.locator.label = পৃষ্ঠা
common.field.language.label = ভাষা
common.field.language.placeholder = বাংলা, হিন্দি…
common.field.orig-language.label = মূল ভাষা
common.field.translation.label = অনুবাদ
common.field.translation.placeholder = ইংরেজিতে এর মানে
common.field.media-type.label = ধরন
common.field.name.label = নাম
common.field.name.placeholder = নাম…
common.field.tag.label = ট্যাগ
common.field.style.label = স্টাইল
# --- the fields a re-verify diff can name that nothing else in the app has a
# word for. The other fifteen it reports — title, author, description, year,
# series, isbn, genres, cover, poster, director — already have their label
# above; these are the six a person carries and the three identifiers.
common.field.cast.label = কাস্ট
common.field.portrait.label = মুখের ছবি
common.field.signature.label = সই
common.field.bio.label = জীবনী
common.field.born.label = জন্ম
common.field.died.label = মৃত্যু
common.field.links.label = লিংক
common.field.identity.label = পরিচয়
# Identifiers, which appear as themselves in every language.
common.field.tmdb-id.label = TMDB id
common.field.tvdb-id.label = TheTVDB id
common.field.igdb-id.label = IGDB id

common.field.board.label = বোর্ড
capture.board.default.label = আপনার ডিফল্ট বোর্ড
common.field.anthology.label = সংকলন
common.field.sticker.label = স্টিকার

# The shell's ? — reached from a work page's own ⋯ menu as well as the top bar.
shell.help.menu.label = এই স্ক্রিনে কী আছে
shell.screen.menu.aria = এই স্ক্রিনে যা যা করা যায়
shell.screen.menu.tip = এই স্ক্রিনের কাজগুলো

# ---------------------------------------------------------------------------
# THE LAST FEW, found by sweeping the twenty-five files for a literal still
# sitting in a label, a title or a placeholder prop.
# ---------------------------------------------------------------------------
# The ♥ filter chip, on the Library board and the Catalogue board.
common.favourite.filter.tip = শুধু প্রিয়

# ===========================================================================
# THE HELP PANEL — the "?" every screen carries, in 16 sections plus the shell.
#
# Every row has the same shape:
#
#   .term    the row's heading — the control's own name, as the screen spells it
#   .what    ONE front-loaded sentence, always visible. Max 160 characters.
#   .how.N   up to three verb-first lines, always visible, in order. Max 120
#            characters each. The numbering IS the reading order.
#   .more    the folded body behind "more". Max 420 characters. A note, not an
#            essay — the fold is a second chance to be long and the budget says no.
#
# THE BUDGETS ARE ENFORCED AGAINST THIS FILE, not against the source: a
# translation that runs 30% longer than the English has to be cut rather than
# allowed to overflow. See test/rules/help-budget.test.js. Nothing here
# interpolates — there is not one placeholder in the whole section.
#
# A HEADING IS OFTEN AN ALIAS. Nine of the sixteen sections are named by a tab,
# so the panel points at nav.tab.<screen>.label above rather than holding a
# second copy of the screen’s name. The seven that are not aliased are the ones
# whose heading differs from any tab: they carry their own <place>.help.title.
# ===========================================================================

# ---------------------------------------------------------------------------
# home.help.* — the "?" panel’s section for Home.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.home.label, so the screen has ONE name. Nothing to add here.

home.help.start.term = যোগ করুন আর খোঁজ
home.help.start.what = যে দুটো কাজে এখানে আসা: ＋ যোগ করুন দিয়ে নতুন বই, সিনেমা বা উদ্ধৃতি রাখুন, আর খোঁজ দিয়ে রাখা সবকিছু খুঁজে পান।

# ---------------------------------------------------------------------------
# library.help.* — the "?" panel’s section for Library.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.library.label, so the screen has ONE name. Nothing to add here.

library.help.favourites.term = প্রিয়
library.help.favourites.what = শুধু ♥ দেওয়া বইগুলো দেখায়। ফোনে এটা ফিল্টারের ভেতরে থাকে।

library.help.shelf-state.term = তাকের অবস্থা
library.help.shelf-state.what = পড়া চলছে, থেমে আছে, ছেড়ে দেওয়া, শেষ — প্রতিটা কভারের নিচের রঙিন পটিটাই। বইয়ের পাতার চিপ থেকে বসান।

library.help.sort.term = সাজান
library.help.sort.what = নতুন আগে বা নাম ধরে। ফোনে এটা ফিল্টারের ভেতরে থাকে।

library.help.export.term = এক্সপোর্ট
library.help.export.what = চোখের সামনে যা আছে, Markdown হয়ে এক্সপোর্ট হয় — আবার ইমপোর্ট করলে ঠিকঠাক ফেরে। শুধু প্রিয়গুলো চাইলে আগে প্রিয় চালু করে নিন।
library.help.export.more = লেখার আগে জিজ্ঞেস করে, আর যে সংখ্যাটা বলে, ঠিক ততগুলোই পাবেন।

# ---------------------------------------------------------------------------
# movies.help.* — the "?" panel’s section for Catalogue.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.movies.label, so the screen has ONE name. Nothing to add here.

movies.help.media-types.term = সিনেমা / শো / গেম
movies.help.media-types.what = সিনেমা, শো আর গেম সবই এখানে। শো-র সংলাপে সিজন আর এপিসোড থাকে; গেমের নামের পাশে থাকে স্টুডিও।

movies.help.favourites.term = প্রিয়
movies.help.favourites.what = শুধু ♥ দেওয়া টাইটেলগুলো দেখায়। ফোনে এটা ফিল্টারের ভেতরে থাকে।

movies.help.shelf-state.term = তাকের অবস্থা
movies.help.shelf-state.what = দেখা চলছে, থেমে আছে, ছেড়ে দেওয়া, দেখা শেষ — প্রতিটা পোস্টারের নিচের রঙিন পটিটাই।
movies.help.shelf-state.more = গেমের বেলায় লেখা থাকে খেলা চলছে আর খেলা শেষ; একটা গেম যোগ করলেই দুটো দেখা যায়।

movies.help.sort.term = সাজান
movies.help.sort.what = নতুন আগে বা নাম ধরে। ফোনে এটা ফিল্টারের ভেতরে থাকে।

movies.help.export.term = এক্সপোর্ট
movies.help.export.what = চোখের সামনের টাইটেল আর তাদের সংলাপ Markdown হয়ে এক্সপোর্ট হয় — আগে সংখ্যাটা জানিয়ে জিজ্ঞেস করে।

# ---------------------------------------------------------------------------
# book.help.* — the "?" panel’s section for Book.
# ---------------------------------------------------------------------------

# The help panel’s heading on a book’s own page. Not the media-type word — the name of the screen.
book.help.title = বই

book.help.details.term = খুঁটিনাটি
book.help.details.what = রাখা সব তথ্য — নাম, লেখক, সাল, সিরিজ, ISBN, ASIN, ধরন, বিবরণ, কভার।
book.help.details.more = পেনসিল চেপে যেকোনো ঘর বদলান, বা নতুন করে মেটাডেটা এনে বেছে নিন কী নেবেন। কয়েকটা ঘর একসঙ্গে খুলে ওপরের ✓ চাপলে সব একবারে সেভ হয় — একটা একটা করে সেভ করার চেয়ে এটাই নিরাপদ।

# The quote tallies under the author.
book.help.counts.term = সংখ্যা
book.help.counts.what = লেখকের নিচে: বইটায় কটা উদ্ধৃতি, আর তার কটা প্রিয়, কটায় নোট আছে, কটায় ট্যাগ।
book.help.counts.more = ভাগগুলো শূন্যের বেশি হলে তবেই দেখায়। পুরো বই ধরেই গোনা হয়, ছাঁকনিতে কী দেখাচ্ছে তা ধরে নয়।

book.help.hearts.term = হার্ট
book.help.hearts.what = বইটাকে প্রিয় করে রাখুন। প্রত্যেক ইউজারের নিজের আলাদা।

# The reading-state control: start, pause, abandon, finish.
book.help.state-chip.term = অবস্থার চিপ
book.help.state-chip.what = তাক: শুরু, বিরতি, ছেড়ে দেওয়া বা শেষ। পড়ার সময় কতদূর এগোলেন দেখায়।

book.help.add-annotation.term = উদ্ধৃতি যোগ করুন
book.help.add-annotation.what = একটা উদ্ধৃতি রাখুন: লেখাটা, চাইলে একটা নোট, অধ্যায় আর অবস্থান, রং আর ট্যাগ।

book.help.colour-category.term = রঙের ঘর
book.help.colour-category.what = প্রতিটা উদ্ধৃতি-কার্ডের বাঁদিকের দাগ। ট্যাগ বলে উদ্ধৃতিটা কী নিয়ে; রং বলে সেটা কী ধরনের নোট।
book.help.colour-category.more = কোনো রঙের নাম থাকলে সব জায়গায় সেই নামই দেখায়। কোনো রং না বাছলে উদ্ধৃতি প্রথম রংটা পায়, তাই সেটার কোনো নাম নেই।


book.help.share.term = শেয়ার
book.help.share.what = লাইনটার ছবি দিয়ে খোলে; চাইলে কথাগুলো Markdown, WhatsApp, সাধারণ লেখা বা Reddit-এর ধাঁচে শেয়ার করুন।
book.help.share.more = ছবিটা আপনার যন্ত্রেই তৈরি হয়, কোথাও আপলোড হয় না। কিনারা থেকে আবছা হয়ে ঢোকা লেখকের ছবি থাকতে পারে, উদ্ধৃতির রঙে রাঙানো; লেখকের নাম বন্ধ করলে ছবিটাও সরে যায়।

book.help.export.term = .md এক্সপোর্ট
book.help.export.what = এই বই আর তার সব উদ্ধৃতি, Markdown হয়ে।

# The ⋯ that carries the phone-only actions.
book.help.more-menu.term = আরও (⋯)
book.help.more-menu.what = ফোনে তাকের কাজ, এক্সপোর্ট, খুঁটিনাটি আর মুছে ফেলা — সব এখানে থাকে।

# ---------------------------------------------------------------------------
# film.help.* — the "?" panel’s section for Film, show or game.
# ---------------------------------------------------------------------------

# The help panel’s heading on a film, show or game page — one screen serves all three.
film.help.title = সিনেমা, শো বা গেম

# The credit slot a game uses where a film credits its director.
film.help.studio.term = স্টুডিও
film.help.studio.what = গেমে পরিচালকের জায়গায় থাকে স্টুডিও, মুখের বদলে তার লোগো।
film.help.studio.more = গেম আনলে IGDB থেকে নির্মাতার নাম নেওয়া হয়। না থাকলে জায়গাটা ফাঁকা থাকে।

film.help.publisher.term = প্রকাশক
film.help.publisher.what = যে সংস্থা গেমটা বাজারে এনেছে — প্রায়ই যারা বানিয়েছে তারা নয়। Mass Effect এনেছে EA, বানিয়েছে BioWare।
film.help.publisher.more = স্টুডিওর পরে PUB. হিসেবে সাধারণ নাম হয়ে থাকে। পুরনো কোনো গেমে প্রকাশককে স্টুডিও দেখালে “মেটাডেটা আনুন” থেকে আবার আনুন। সিনেমা আর শো-তে দেখায় না।

film.help.voice-cast.term = কণ্ঠশিল্পী
film.help.voice-cast.what = Wikidata থেকে আনা, তবে প্রায়ই অসম্পূর্ণ।
film.help.voice-cast.more = যে গেমের কোনো নাম পাওয়া যায় না তাতে জায়গাটা ফাঁকা থাকে, নিজেই লিখে নিতে পারেন। অভিনেতাদের ছবির জন্য কোনো কী লাগে না।

film.help.details.term = খুঁটিনাটি
film.help.details.what = রাখা সব তথ্য — নাম, পরিচালক বা নির্মাতা, সাল, সংগ্রহ, আইডি, ধরন, বিবরণ, পোস্টার।
film.help.details.more = একটা একটা করে ঘর বদলান, বা কয়েকটা খুলে ✓ চেপে একসঙ্গে সেভ করুন। উৎস থেকে নতুন করে এনে বেছে নিন কী নেবেন। TMDB আর TheTVDB-র আইডি নিজে লিখেও দেওয়া যায়, পরের খোঁজে সেটাই খাটে; IMDb আইডি শুধু রেখে দেওয়ার জন্য।

# The dialogue tallies under the credit.
film.help.counts.term = সংখ্যা
film.help.counts.what = নামের নিচে: কটা লাইন, আর তার কটা প্রিয়, কটায় নোট আছে, কটায় ট্যাগ।
film.help.counts.more = ভাগগুলো শূন্যের বেশি হলে তবেই দেখায়, আর পুরো সিনেমা ধরেই গোনা হয় — ছাঁকনিতে কী দেখাচ্ছে তা ধরে নয়।

# The watching-state control: start, pause, abandon, finish.
film.help.state-chip.term = অবস্থার চিপ
film.help.state-chip.what = তাক: দেখা শুরু, থামান, ছেড়ে দিন বা শেষ করুন।
film.help.state-chip.more = গেমে দেখার বদলে খেলার কথা বলে, আর দুটোর বদলে তিনটে একসঙ্গে চলতে পারে।

film.help.add-dialogue.term = সংলাপ যোগ করুন
film.help.add-dialogue.what = সময় আর চরিত্রসহ একটা লাইন; অভিনেতার নাম তালিকা থেকে নিজেই বসে। শো-তে সিজন আর পর্বও দিতে হয়।
film.help.add-dialogue.more = গেমের সংলাপ সময় দিয়ে নয়, তার অঙ্ক আর কোয়েস্ট দিয়ে চিহ্নিত হয়।

film.help.cast.term = কাস্ট
film.help.cast.what = মেটাডেটা আনলে ভরে যায়, আর নতুন লাইনে অভিনেতার নাম এখান থেকেই বসে।


film.help.share.term = শেয়ার
film.help.share.what = লাইনটার ছবি দিয়ে খোলে; চাইলে কথাগুলো Markdown, WhatsApp, সাধারণ লেখা বা Reddit-এর ধাঁচে শেয়ার করুন।
film.help.share.more = ছবিতে কিনারা থেকে আবছা হয়ে ঢোকা অভিনেতার ছবি থাকতে পারে, উদ্ধৃতির রঙে রাঙানো। দুজন অভিনেতা থাকলে দুজন দুই পাশে।

# ---------------------------------------------------------------------------
# search.help.* — the "?" panel’s section for Search.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.search.label, so the screen has ONE name. Nothing to add here.

search.help.exact-phrase.term = হুবহু এই কথাগুলো
search.help.exact-phrase.what = কথাগুলো উদ্ধৃতিচিহ্নের মধ্যে রাখুন — “to be or not to be” — তাহলে ঠিক ওই বাক্যাংশটাই খুঁজবে।
search.help.exact-phrase.more = উদ্ধৃতিচিহ্নের বাইরের কথাগুলো আলগাভাবেই মেলে। চিহ্ন বন্ধ না করলেও অসুবিধা নেই; সেই কথাগুলোও তখন আলগাভাবে মেলে।

# The search input itself.
search.help.box.term = খোঁজার ঘর
search.help.box.what = বানান একটু ভুল হলেও চলে, আর ফল আসে সঙ্গে সঙ্গে। শেষ খোঁজটা মনে রাখে।

search.help.filters.term = ফিল্টার
search.help.filters.what = আপনার সংগ্রহে যত ঘর আর মান আছে, টাইপ না করেই বাছা যায় — আর দ্বিতীয়টা বাছলে ফল কমবে না বাড়বে, তাও দেখায়।
search.help.filters.more = কোনো মান বাছলে টাইপ করলে যে চিপ হতো সেটাই হয়। প্রতিটা মানের পাশে লেখা থাকে এখন বাছলে কটা ফল মিলবে; যে মানে কিছুই মিলবে না, সেটা তালিকায় থাকে না।

# The field:value grammar and its dropdown.
search.help.colon.term = কোলন কী করে
search.help.colon.what = একটা ঘরের নাম আর কোলন লিখুন, আপনার সংগ্রহে যা যা মান আছে তার একটা তালিকা আসবে।
search.help.colon.how.1 = tag: author: colour: speaker: actor: character: director: studio: genre: series: shelf:
search.help.colon.how.2 = year: favourite: note: wishlist: book: movie: — তালিকা খোলে বেশি-ব্যবহৃত ঘরগুলো নিয়ে, বাকিগুলো “আরও”-তে।
search.help.colon.how.3 = একটা বাছলে সেটা নিচে চিপ হয়ে যায়, বাক্স আবার ফাঁকা লেখার জন্য।
search.help.colon.more = টাইপ করতে করতে তালিকা ছোট হয়, বানান ভুলও ধরে না। শুধু চিপ দিয়েও খোঁজা যায়। বাক্স ফাঁকা থাকলে Backspace চাপলে শেষ চিপটা সরে যায়।

# Escaping a colon with a backslash so the word stays plain text.
search.help.escaped-colon.term = শব্দটাই যখন বোঝাতে চান
search.help.escaped-colon.what = কোলনের আগে ব্যাকস্ল্যাশ দিন — note\\: to self — তাহলে সাধারণ লেখা হিসেবে খোঁজা হবে। শুধু ওই কোলনটাই এর আওতায়।

# Whether a second chip of one field narrows or widens.
search.help.two-chips.term = এক ঘরের দুটো চিপ
search.help.two-chips.what = দুটো ট্যাগে খোঁজ ছোট হয়: tag:stoicism tag:death দুটোই যার গায়ে, সেই উদ্ধৃতিগুলোই আনে।
search.help.two-chips.more = একটা উদ্ধৃতির একটাই রং, তাই দুটো রং মানে দুটোর যেকোনো একটা। তাক, সিরিজ, সাল বা নামের বেলাতেও তাই — দ্বিতীয়টা বাছা মানে “অথবা”।

# A colour chip carries the reader’s own name for the slot.
search.help.colour-names.term = রং, তার নিজের নামে
search.help.colour-names.what = রঙের চিপে আপনার দেওয়া নামটাই চলে — colour:doubt, colour:blue নয়।

# Searching from an already-filtered board.
search.help.arriving-narrowed.term = ছাঁকা অবস্থায় এসে পড়া
search.help.arriving-narrowed.what = ছাঁকা কোনো তাক থেকে খুঁজলে সেই তাকেই খোঁজে; তার ছাঁকনিগুলো চিপ হয়ে সঙ্গে আসে।
search.help.arriving-narrowed.more = প্রতিটা চিপ সরানো যায়, তাই ফল বাড়াতে এক ক্লিকই যথেষ্ট। ছাঁকনির প্যানেল আর এই চিপগুলো সবসময় মিলে থাকে।

# The row of chips that says where to look.
search.help.scope-chips.term = কোথায় খুঁজবে
search.help.scope-chips.what = কোথায় খুঁজবেন: সবকিছুতে, না শুধু বই, উদ্ধৃতি, সিনেমা, সংলাপ বা উক্তিতে।

# The headings results are grouped under.
search.help.sections.term = বিভাগ
search.help.sections.what = কী মিলেছে সেই ধরে ফল সাজানো: বই, সিনেমা, মানুষ, চরিত্র, উদ্ধৃতি, সংলাপ, নোট, ট্যাগ, ধরন।

# The results section that gathers one character’s lines.
search.help.characters.term = চরিত্র
search.help.characters.what = কোনো চরিত্রের লাইনগুলো তার নামের নিচে একসঙ্গে থাকে, সিনেমা ধরে ছড়িয়ে থাকে না।
search.help.characters.how.1 = নামে ট্যাপ করুন; খোঁজ ওই চরিত্রে নেমে আসে।
search.help.characters.more = সিনেমা, শো, গেম — সবেতেই চলে।

# Searching a decade or a capture date.
search.help.dates.term = তারিখ আর দশক
search.help.dates.what = একটা দশক ("1990s", "90s", "380s BCE") লিখলে সেই সময়ের বই-সিনেমা পাবেন; একটা তারিখ ("2026-07-14") লিখলে সেদিন যা রেখেছিলেন তা।


# ---------------------------------------------------------------------------
# quotes.help.* — the "?" panel’s section for Quotes.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.quotes.label, so the screen has ONE name. Nothing to add here.

# What the Quotes screen is for.
quotes.help.what-lives-here.term = এখানে কী থাকে
quotes.help.what-lives-here.what = যে কথা কোনো বই বা সিনেমার নয়: ভাষণ, চিঠি, সাক্ষাৎকার, গান, প্রবাদ, বন্ধুর বলা কোনো কথা।

quotes.help.boards.term = বোর্ড
quotes.help.boards.what = গ্রন্থাগার যেমন বইয়ের তালিকা দেখায়, এই স্ক্রিন তেমনি বোর্ডের তালিকা দেখায় — পড়তে একটা খুলুন।
quotes.help.boards.more = যত খুশি বোর্ড বানান — নাম, রং, বিবরণ, ছবি সব নিজের মতো। শুরুর তিনটেও সাধারণ বোর্ড, নাম বদলানো বা মোছা যায়।

# The three boards New board offers to fill the form in from.
quotes.help.starters.term = তিনটের একটা থেকে শুরু
quotes.help.starters.what = “নতুন বোর্ড” প্রবাদ, ভাষণ আর অন্যান্য — এই তিনটে সামনে রাখে।
quotes.help.starters.more = একটা চাপলে ফর্ম ভরে যায় — নাম, রং আর ধরন — তৈরি করার আগে বদলে নিতে পারেন। একই নাম দুবার দেওয়া যায় না।

# The ordinary-or-proverbs setting on a board.
quotes.help.board-kind.term = কী থাকবে
quotes.help.board-kind.what = বোর্ডে থাকে সাধারণ উক্তি, নয়তো প্রবাদ।
quotes.help.board-kind.more = প্রবাদের বোর্ডে আগে থাকে ভাষা আর অনুবাদ।

# The language short-list a proverb board offers its quote form.
quotes.help.languages.term = প্রবাদের বোর্ডে ভাষা
quotes.help.languages.what = এই বোর্ডের উক্তির ফর্মে যে ভাষাগুলো বাছার জন্য থাকে, যাতে বারবার লিখতে না হয়। পরে বদলানো যায়।
quotes.help.languages.more = যেকোনো ভাষা চলে।

# The pinned row above the boards.
quotes.help.all-quotes.term = সব উক্তি
quotes.help.all-quotes.what = বোর্ডগুলোর ওপরে আটকানো: আপনার সব উক্তি, যে বোর্ডেই থাকুক।
quotes.help.all-quotes.more = এর নাম বদলানো, লুকানো বা মুছে ফেলা যায় না।

quotes.help.hide-board.term = বোর্ড লুকানো
quotes.help.hide-board.what = উক্তিগুলোয় হাত না দিয়েই বোর্ডটা তালিকা থেকে লুকোয় — সেগুলো “সব উক্তি”, খোঁজ আর অনুশীলনীতে থেকে যায়।
quotes.help.hide-board.more = আপনি না লুকোলে বোর্ড লুকোয় না; ফাঁকা বোর্ডও দেখা যায়।

quotes.help.delete-board.term = বোর্ড মুছে ফেলা
quotes.help.delete-board.what = জিজ্ঞেস করে উক্তিগুলো কোথায় যাবে, আর আপনি না বলা পর্যন্ত এগোয় না।
quotes.help.delete-board.more = বোর্ড মুছলে তার উক্তি কখনো মোছে না; সেগুলো কোথায় যাবে আপনিই বাছেন। ফাঁকা বোর্ড জিজ্ঞেস না করেই মোছে। একমাত্র বোর্ডে উক্তি থাকলে সেটা মোছা যায় না।

quotes.help.occasion.term = উপলক্ষ
quotes.help.occasion.what = কথাগুলো কোথায় বলা হয়েছিল। একই কথা দুটো আলাদা উপলক্ষে বলা হলে সেগুলো দুটো আলাদা উক্তি।

quotes.help.speaker.term = বক্তা
quotes.help.speaker.what = কে বলেছেন। বইয়ের লেখকের জায়গায় থাকে, অনুশীলনীতে এই নিয়েই প্রশ্ন আসে, আর ছবি ও পরিচিতিও রাখা যায়।
quotes.help.speaker.more = নাম-বিভাজক চিহ্ন দিয়ে আলাদা করা দুটো নাম মানে দুজন বক্তা।

# The partial-date field on a standalone quote.
quotes.help.when.term = কবে
quotes.help.when.what = আংশিক তারিখ — শুধু সাল দিলেই চলে।

# Saving a quote with nobody to credit.
quotes.help.no-attribution.term = নাম ছাড়া উক্তি
quotes.help.no-attribution.what = রাখতে কোনো অসুবিধা নেই; শুধু অনুশীলনীতে আসে না, কারণ মনে করার মতো কিছু থাকে না।

# The name under a line, which opens the person.
quotes.help.speaker-credit.term = বক্তার নাম
quotes.help.speaker-credit.what = লাইনের নিচের নামে চাপলে সেই মানুষটার পাতা খোলে, পাশে তাঁর ছবি।
quotes.help.speaker-credit.more = দুজনের নামে থাকা বাক্যে দুটো মুখ আর দুটো দরজা।


quotes.help.share.term = শেয়ার
quotes.help.share.what = উক্তির ছবি দিয়ে খোলে; চাইলে কথাগুলো Markdown, WhatsApp, সাধারণ লেখা বা Reddit-এর ধাঁচে শেয়ার করুন।
quotes.help.share.more = ছবিতে কিনারা থেকে আবছা হয়ে ঢোকা বক্তার ছবি থাকতে পারে, উক্তির রঙে রাঙানো। দুজন বক্তা থাকলে দুজন দুই পাশে।

quotes.help.filters.term = ফিল্টার
quotes.help.filters.what = প্রিয়, আর সাম্প্রতিক বা বক্তা ধরে সাজানো। ফোনে এগুলো ফিল্টারের ভেতরে।
quotes.help.filters.more = ফোনে এগুলো একটা প্যানেলে খোলে, সঙ্গে কটা দেখা যাচ্ছে তার সংখ্যা।


quotes.help.export.term = এক্সপোর্ট
quotes.help.export.what = স্ক্রিনে থাকা উক্তিগুলো Markdown-এ এক্সপোর্ট হয়, আবার ঠিকঠাক ইমপোর্টও করা যায়। আগে কটা যাবে তা জানিয়ে নিশ্চিত করে।

# ---------------------------------------------------------------------------
# anthologies.help.* — the "?" panel’s section for Anthologies.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.anthologies.label, so the screen has ONE name. Nothing to add here.

# What an anthology is for.
anthologies.help.what-lives-here.term = এখানে কী থাকে
anthologies.help.what-lives-here.what = আপনার পছন্দের ক্রমে সাজানো উদ্ধৃতি, মাঝে মাঝে আপনার নিজের কথা — একটা লেখা, কোনো তাক নয়।
anthologies.help.what-lives-here.more = বইয়ের উদ্ধৃতি, সিনেমার সংলাপ আর একলা উক্তি পাশাপাশি থাকে। একটা লাইন যত খুশি সংকলনে থাকতে পারে।

# How an anthology differs from a board and from a tag.
anthologies.help.not-a-board.term = বোর্ডও নয়, ট্যাগও নয়
anthologies.help.not-a-board.what = বোর্ড হলো উদ্ধৃতি কোথায় রাখা, ট্যাগ হলো সেটা কী নিয়ে। সংকলন হলো আপনার বাছা একটা ক্রম, আর একটা উদ্ধৃতি অনেক সংকলনে থাকতে পারে।

anthologies.help.new.term = নতুন সংকলন
anthologies.help.new.what = একটা নাম আর একটা ভূমিকা। দুটো সংকলনের নাম একই হতে পারে।
anthologies.help.new.more = ভূমিকায় লিখুন কেন এই লাইনগুলো, আর কেন এই ক্রমে। অনুচ্ছেদের মাঝের ফাঁকা লাইন থেকে যায়।

# How quotes get in — from search results, a work’s menu or a source.
anthologies.help.adding.term = উদ্ধৃতি যোগ করা
anthologies.help.adding.what = খোঁজার ফলে, বা কোনো বই বা সিনেমার নিজের মেনুতে “সংকলনে দিন” চাপুন, অথবা সংকলনকে একটা উৎস দিন। বই বা সিনেমা দিলে তার উদ্ধৃতি যোগ হয়।
anthologies.help.adding.more = শেষে, একই ক্রমে যোগ হয়। আগে থেকে থাকা উদ্ধৃতি বাদ যায়, আর বার্তায় জানায় কটা যোগ হলো।

# The paragraph the reader writes above one gathered quote.
anthologies.help.entry-note.term = এন্ট্রিতে আপনার নোট
anthologies.help.entry-note.what = একটা অংশের আগে তার ভূমিকার অনুচ্ছেদ, উদ্ধৃতির ওপরে দেখায়।
anthologies.help.entry-note.more = প্রতিটা নোট আলাদা করে সেভ হয়; সরাতে বাক্সটা ফাঁকা করুন। উদ্ধৃতির নিজের নোট থেকে এটা আলাদা।

# The Move up / Move down pair in an entry’s ⋯ menu.
anthologies.help.reorder.term = উপরে তুলুন / নিচে নামান
anthologies.help.reorder.what = কোনো অংশের ⋯ মেনু থেকে সেটা ওপরে বা নিচে সরান।
anthologies.help.reorder.more = কিবোর্ডেও চলে, ফোনেও। শেষ অংশে “নিচে নামান” থাকে না।

# Taking one passage out of this anthology.
anthologies.help.remove.term = সরান
anthologies.help.remove.what = অংশটা আর তার ওপর আপনার নোট এই সংকলন থেকে সরে যায়। উদ্ধৃতিটা যেমন ছিল থাকে।

anthologies.help.delete.term = সংকলন মুছে ফেলা
anthologies.help.delete.what = ভূমিকা আর সব অংশের নোট মুছে যায়। উদ্ধৃতিগুলো নিজেদের জায়গাতেই থাকে।
anthologies.help.delete.more = এর কোনো “আনডু” নেই, তাই আগে জিজ্ঞেস করে। হারায় শুধু আপনার লেখা, উদ্ধৃতি কখনো নয়।

anthologies.help.export.term = এক্সপোর্ট
anthologies.help.export.what = পুরো সংকলন Markdown বা EPUB হিসেবে: আগে ভূমিকা, তারপর প্রতিটা অংশ — ওপরে আপনার নোট, নিচে উৎসের নাম।

# The Anthologies tab: off by default, and no web control switches it.
anthologies.help.feature-switch.term = সংকলনের ট্যাব
anthologies.help.feature-switch.what = শুরুতে বন্ধ থাকে, আর এই ওয়েব অ্যাপে সেটা চালু করার কোনো সুইচ নেই।
anthologies.help.feature-switch.more = সংকলনগুলো থাকে, লিংক দিয়ে খোলাও যায়, আর “সংকলনে যোগ করুন” দুই অবস্থাতেই কাজ করে।

# ---------------------------------------------------------------------------
# tags.help.* — the "?" panel’s section for Tags & stickers.
# ---------------------------------------------------------------------------

# ---------------------------------------------------------------------------
# metadata.help.* — the "?" panel’s section for Metadata.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.metadata.label, so the screen has ONE name. Nothing to add here.

# The tiles counting what each field is missing.

metadata.help.fetch.term = কভার আর মেটাডেটা আনুন
metadata.help.fetch.what = পুরো সংগ্রহে যা নেই তা ভরে — কভার, পোস্টার, লেখক, বিবরণ, সাল, ধরন। যা আছে তা কখনো বদলায় না।

metadata.help.reverify.term = আবার মিলিয়ে দেখুন
metadata.help.reverify.what = উৎসের সঙ্গে জোড়া বই-সিনেমা আবার মিলিয়ে দেখে, আর প্রতিটা প্রস্তাবিত বদল বসানোর আগে দেখায়।

metadata.help.duplicates.term = ডুপ্লিকেট
metadata.help.duplicates.what = প্রায় একই রকম বই-সিনেমা খুঁজে এক করে, উদ্ধৃতিগুলো যেটা রাখছেন তাতে সরিয়ে দেয়।

# The tool that remaps a character label across a title’s dialogue.
metadata.help.speakers.term = বক্তা
metadata.help.speakers.what = একটা সিনেমার সব সংলাপে বক্তার নামকে অভিনেতাদের তালিকার কারও সঙ্গে জোড়ে, আর অভিনেতার নামও বসিয়ে দিতে পারে।

metadata.help.people.term = মানুষ
metadata.help.people.what = লেখক, অভিনেতা, পরিচালক, স্টুডিও আর প্রকাশক — উৎস থেকে আনা ছবি আর তথ্যসূত্রের লিংকসহ।

metadata.help.bulk-edit.term = একসঙ্গে এডিট
metadata.help.bulk-edit.what = বাছা প্রতিটা সারিতে একসঙ্গে একটা লেখক, সিরিজ বা কয়েকটা ঘরানা বসিয়ে দেয়।

# ---------------------------------------------------------------------------
# stats.help.* — the "?" panel’s section for Stats.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.stats.label, so the screen has ONE name. Nothing to add here.







# ---------------------------------------------------------------------------
# staging.help.* — the "?" panel’s section for Pending import.
# ---------------------------------------------------------------------------

# ---------------------------------------------------------------------------
# bin.help.* — the "?" panel’s section for The bin.
# ---------------------------------------------------------------------------



# How the bin is reached — the Settings tile, and nothing else.







# ---------------------------------------------------------------------------
# cleanup.help.* — the "?" panel’s section for Stray marks.
# ---------------------------------------------------------------------------

# The help panel’s heading on the stray-marks screen.
cleanup.help.title = বাড়তি চিহ্ন
# What the page is for.
checks.help.what-is-here.term = এখানে কী আছে
checks.help.what-is-here.what = আপনার দেখা বাকি যা, এক স্ক্রিনে: যেসব উদ্ধৃতিতে কিছু একটা খটকা লাগছে, ফাইল স্ক্যান আপনার রচনাগুলোর জন্য যা প্রস্তাব করে, আর যেসব নামে একাধিক মানুষ আছেন।
checks.help.what-is-here.more = সাইডবার আর ☰ মেনুর সংখ্যা জানিয়ে দেয় কিছু বাকি আছে কি না; সেগুলো সামলানো হয় এই স্ক্রিনে।
checks.help.marks.term = চিহ্ন দেখে নিন
checks.help.marks.what = যে উদ্ধৃতিতে লেখকের নয়, পাতার নিজের কিছু রয়ে গেছে — পাদটীকার নম্বর, সফট হাইফেন, জোড়া স্পেস।
checks.help.marks.more = কার্ডে এগুলো দেখা যায় না, কিন্তু খোঁজের ইনডেক্সে থেকে যায় — তাই চোখের সামনের কথাও খুঁজে না পাওয়া যেতে পারে। “সম্পাদনা” চাপলে উদ্ধৃতি এখানেই খোলে।
checks.help.people.term = কোনজন
checks.help.people.what = যেসব নামে একাধিক মানুষ আছেন, কোনজন তা আপনার বলার অপেক্ষায়। প্রতিটায় সেই নামের কৃতিত্ব থাকা আপনার রচনা আর সম্ভাব্য মানুষেরা দেখানো হয়।
checks.help.people.more = আপনি বেছে না দিলে কিছু ভরা হয় না। “এঁদের কেউ নন” বললে আর জিজ্ঞেস করা হয় না; মানুষটির নিজের পাতা থেকে আবার খোলা যায়, আর সেখানে “ইনি নন?” চাপলে নতুন করে খোঁজা হয়।

# What the page is for.
cleanup.help.what-is-here.term = এখানে কী আছে
cleanup.help.what-is-here.what = প্রতিটা উদ্ধৃতি একবার পড়ে দেখা, কোনটা লেখকের নয় বরং পাতা থেকে এসে পড়েছে বলে মনে হয়।
cleanup.help.what-is-here.more = ই-বুক, PDF বা ওয়েব পাতা থেকে কপি করা লেখায় পাদটীকার চিহ্ন, উচ্চারণের নির্দেশ, দুবার ফাঁকা বা লুকোনো হাইফেন চলে আসতে পারে। কার্ডে এগুলো দেখা যায় না, কিন্তু খোঁজে প্রভাব ফেলে — তাই চোখের সামনে থাকা বাক্যাংশও কখনো খুঁজে পাওয়া যায় না।

# The one thing it deliberately does not do.

# How the page is reached.

# A row, and the marked snippet in it.
cleanup.help.row.term = একটা সারি
cleanup.help.row.what = কী পাওয়া গেছে, কোথায়, কতবার, আর আশেপাশের কথাসহ ধরা পড়া অংশটা চিহ্নিত করে।
cleanup.help.row.more = ধরা পড়া অংশটা রঙে দাগানো থাকে, অদৃশ্য অক্ষর হলেও। উদ্ধৃতি বদলাতে ‘এডিট’ টিপুন।

# The rule filter.
cleanup.help.filter.term = ফিল্টার
cleanup.help.filter.what = যে নিয়মে কিছু ধরা পড়েছে তার জন্য একটা করে চিপ, যাতে এক এক ধরন ধরে এগোতে পারেন।

# Names, and why they are left out.
cleanup.help.names.term = যা পড়া হয় না
cleanup.help.names.what = নাম নয়, গদ্যই — উদ্ধৃতি, নোট, একলা উক্তির অনুবাদ।
cleanup.help.names.more = চরিত্র, অভিনেতা আর বক্তার নাম বাদ থাকে: “R2-D2” নিয়মের চোখে পাদটীকার মতো দেখায়, কিন্তু ভুল নয়।

# The cap.
cleanup.help.cap.term = লম্বা তালিকা
cleanup.help.cap.what = একসঙ্গে সর্বোচ্চ পাঁচশোটা উদ্ধৃতি দেখায়; আগেভাগে থামলে পাতায় সেটা জানিয়ে দেয়।
cleanup.help.cap.more = কয়েকটা ঠিক করে বাকিগুলোর জন্য আবার দেখুন।

# ---------------------------------------------------------------------------
# settings.help.* — the "?" panel’s section for Settings.
# ---------------------------------------------------------------------------

# Heading: aliases nav.tab.settings.label, so the screen has ONE name. Nothing to add here.


settings.help.find.term = সেটিং খুঁজুন
settings.help.find.what = সেটিংসে নাম বা সমস্যা লিখে খুঁজুন, ইংরেজিতে বা বাংলায়।
settings.help.appearance.term = চেহারা
settings.help.appearance.what = হালকা না গাঢ়, উপাদান-সেট, রং আর অ্যাকসেন্ট। প্রত্যেক ব্যবহারকারীর নিজের নিজের।
settings.help.appearance.more = আপনার সিস্টেমে বেশি কনট্রাস্ট বা কম স্বচ্ছতা চাওয়া থাকলে Tippani সব জমিন সরিয়ে দেয়, রং আর বিন্যাস যেমন ছিল রাখে।

# Whether a control with a glyph also shows its words.

# Which sections of the app are switched on.

# The guided tour card.


metadata.help.metadata-sources.term = মেটাডেটার সূত্র
metadata.help.metadata-sources.what = খোঁজ যে API চাবিগুলোর উপর চলে।
metadata.help.metadata-sources.more = প্রতিটা কী আলাদা করে সেভ হয়। রাখা কী ওয়েব পাতায় দেখানো হয় না; অ্যাডমিনের সাইন-ইন করা অ্যাপ সেগুলো পড়তে পারে। মুছতে ঘরটা ফাঁকা রেখে সেভ করুন।

# The two IGDB fields, which only work as a pair.
metadata.help.igdb.term = IGDB client id আর secret
metadata.help.igdb.what = গেমের জন্য দুটো চাবি। IGDB-তে Twitch দিয়ে ঢুকতে হয়, তাই দুটোই লাগে।
metadata.help.igdb.more = dev.twitch.tv/console-এ একটা অ্যাপ রেজিস্টার করে client ID নিন, তারপর “New Secret” চেপে অন্য অংশটা। গেমের জন্য অ্যাপের ভেতরে কোনো কী নেই।

# The typography section — the faces the app draws with, not a media type.
settings.help.type.term = ফন্ট
settings.help.type.what = অ্যাপের নিজের ফন্ট আর আপনি যেগুলো যোগ করেছেন।

# The mark a proverb card leads with in place of a face.

settings.help.upload-font.term = ফন্ট আপলোড
settings.help.upload-font.what = অ্যাপের ফন্টগুলোর পাশে নিজের ফন্ট যোগ করুন। এটা আপনার সার্ভারে থাকে, আর সব যন্ত্রে দেখা যায়।

# Which characters split one author line into two people.
metadata.help.credit-separators.term = একাধিক লেখকের নাম
metadata.help.credit-separators.what = কোন চিহ্ন দেখে “Gaiman & Pratchett” দুজন আলাদা মানুষ হবে।
metadata.help.credit-separators.more = বইয়ে লেখা নাম কখনো বদলায় না, তাই যখন খুশি এটা বদলানো যায়।


# The Settings tile that opens the bin.





settings.help.updates.term = আপডেট
settings.help.updates.what = শুধু অ্যাডমিনের জন্য, চাইলে তখনই দেখে নেয় — পিছনে চুপিচুপি কখনও নয়।

# ---------------------------------------------------------------------------
# profile.help.* — the "?" panel’s section for Profile.
# ---------------------------------------------------------------------------

# The help panel’s heading on the profile panel.
profile.help.title = অ্যাকাউন্ট


profile.help.display-name.term = যে নাম দেখা যাবে
profile.help.display-name.what = আপনার ইউজারনেম: যে নামে আপনি সাইন ইন করেন।

profile.help.switch-account.term = অন্য অ্যাকাউন্টে লগ ইন
profile.help.switch-account.what = এই সার্ভারের অন্য কোনও ইউজার হয়ে লগ ইন করুন।
profile.help.switch-account.more = অ্যাডমিন হলেও প্রতিবার ওই অ্যাকাউন্টের পাসওয়ার্ড চায়, আর প্রতিটা অ্যাকাউন্টের গ্রন্থাগার আলাদা। ফর্মে লেখা থাকে এখন কোন অ্যাকাউন্টে আছেন।

profile.help.log-out.term = লগ আউট
profile.help.log-out.what = শুধু এই ব্রাউজার থেকে লগ আউট হয়। অন্য ব্রাউজারে লগ ইন থেকে যায়।

profile.help.password.term = পাসওয়ার্ড
profile.help.password.what = 8–20টা অক্ষর — ইংরেজি বর্ণ, অঙ্ক আর যতিচিহ্ন; é-র মতো চিহ্নওয়ালা অক্ষর নয়।
profile.help.password.more = পাসওয়ার্ড দিয়েই ব্যাকআপ খোলে, তাই যেকোনো মেশিনে টাইপ করা যাওয়া চাই। বদলালে অন্য ব্রাউজার থেকে লগ আউট হয়, আর এই সার্ভারের বানানো সব আর্কাইভ এখনকার পাসওয়ার্ডেই খোলে।



# ---------------------------------------------------------------------------
# capture.help.* — the "?" panel’s section for Add & capture.
# ---------------------------------------------------------------------------

# The help panel’s heading on the ＋ surface.
capture.help.title = যোগ আর তুলে রাখা

# The ＋’s option for a line that belongs to no book and no film. Its term is the chip’s own lower-case wording.
capture.help.no-work.term = বই বা সিনেমা নয়
capture.help.no-work.what = বাক্যটা একাই সেভ হয় — অধ্যায়-পৃষ্ঠার বদলে কে বলেছেন আর কোন উপলক্ষে, তা নিয়ে। দেখা যাবে উক্তির স্ক্রিনে।

# The ＋’s book tab.
capture.help.book.term = বই
capture.help.book.what = নাম, লেখক বা ISBN দিয়ে খুঁজে নিন — কভার আর খুঁটিনাটি সঙ্গেই আসে। API চাবি থাক বা না থাক, হাতে যোগ করা সবসময় চলে।

# The ＋’s film-or-show tab.
capture.help.film.term = সিনেমা বা শো
capture.help.film.what = নাম আর সাল দিয়ে TMDB আর TheTVDB-তে খোঁজা হয় — বা খুঁটিনাটিতে লেখা নির্দিষ্ট TMDB/TheTVDB id দিয়ে।
capture.help.film.more = একটা মিল বাছলেই পোস্টার, কাস্ট আর খুঁটিনাটি চলে আসে।

# The ＋’s capture-a-quote tab.
capture.help.quote.term = উদ্ধৃতি তুলে রাখুন
capture.help.quote.what = যে স্ক্রিনে ছিলেন সেটা না ছেড়েই, আপনার কাছে থাকা যে কোনও উৎসের নামে একটা বাক্য।
capture.help.quote.more = বই বা সিনেমার পাতা থেকে খুললে উৎসটা আগেই বসানো থাকে।

# The ✓ in the form’s title bar.
capture.help.save.term = সেভ (✓)
capture.help.save.what = এটা উপরের বারে থাকে, তাই ফোনে নিচে না নেমেই হাত পাবেন।
capture.help.save.more = দরকারি ঘরগুলো ভরা না হওয়া পর্যন্ত ধূসর হয়ে থাকে, আর কোনটা বাকি সেটাও বলে দেয়।


# ---------------------------------------------------------------------------
# import.help.* — the "?" panel’s section for Import, which is a MODE of the ＋
# surface rather than a screen of its own. It was one row inside capture.help
# until the eight formats and their step-lists needed somewhere to live.
# ---------------------------------------------------------------------------

# ---------------------------------------------------------------------------
# common.help.* — the shell’s own rows, appended to EVERY screen’s panel, and
# its heading in the whole-guide rail.
# ---------------------------------------------------------------------------

# The last section of the guide: the controls that are on every screen.
common.help.title = সবখানে

# --- On every screen, both shells ---

# The ＋ in the top bar.
common.help.topbar.add.term = যোগ করুন (＋)
common.help.topbar.add.what = আপনি যেখানে আছেন সেই বুঝে যোগ করে: গ্রন্থাগারে বই, ক্যাটালগে সিনেমা, শো বা গেম, কোনো বই-সিনেমা খোলা থাকলে উদ্ধৃতি।
common.help.topbar.add.more = পরেরটা রাখার সময় আগের রং আর ট্যাগ থেকে যায়, আধ ঘণ্টা পর্যন্ত একই বই-সিনেমাও; লেখাটা কখনো থেকে যায় না।

# The magnifier in the top bar.
common.help.topbar.search.term = খোঁজ
common.help.topbar.search.what = নাম, মানুষ, উদ্ধৃতি, নোট, ট্যাগ আর ধরন — সবেতে খোঁজে, বানান ভুল হলেও চলে। গ্রন্থাগার বা ক্যাটালগ থেকে খুঁজলে শুধু সেই দিকেই।

# The ? in the top bar — the button that opens this panel.
common.help.topbar.help.term = সাহায্য (?)
common.help.topbar.help.what = এই তালিকা: এখনকার স্ক্রিনের নিয়ন্ত্রণগুলো, সঙ্গে ওপরের বারেরগুলো।

# The avatar chip at the end of the top bar.
# bn: “Avatar” লোকে মুখে বলে না; চিপটা যা খোলে সেই নামেই — profile.help.photo.what-এর “উপরের বারে আপনার ছবিটা”-র সঙ্গে মিলিয়ে।
common.help.topbar.avatar.term = প্রোফাইল চিপ
common.help.topbar.avatar.what = সেটিংসে আপনার অ্যাকাউন্ট খোলে: নাম, পাসওয়ার্ড, অন্য অ্যাকাউন্টে যাওয়া আর লগ আউট।

# Favouriting one quote from its own menu.
common.help.favourite.term = একটাকে প্রিয় করা
common.help.favourite.what = উদ্ধৃতিতে ডান-ক্লিক করুন (ফোনে চেপে ধরুন), “এডিট” আর “মুছুন”-এর পাশেই “প্রিয়” পাবেন।
common.help.favourite.more = কার্ডের ♥ একই কাজ করে, তবে মাউস রাখলে তবেই দেখায় — তাই ফোনে মেনু থেকেই করুন। আগে থেকে প্রিয় হলে লেখা থাকে “প্রিয় থেকে সরান”।

# The right-click menu on a book, film or show cover.
common.help.cover-menu.term = কভারের নিজের মেনু
common.help.cover-menu.what = কোনো বই, সিনেমা বা শো-তে ডান-ক্লিক করুন (ফোনে চেপে ধরুন): সূত্র ফাইল যোগ করুন, এডিট, সংকলনে দিন আর মুছুন পাবেন।
common.help.cover-menu.more = মোছার আগে জিজ্ঞেস করে, কটা উদ্ধৃতি সঙ্গে যাবে বলে দেয়, আর ফেরানোর সুযোগ থাকে।

# Fetching only the EMPTY fields, from the Metadata list’s bulk bar.
common.help.fill-gaps.term = ফাঁকা ঘরগুলো আনা
common.help.fill-gaps.what = মেটাডেটার তালিকায় কাজগুলোতে টিক দিয়ে “ফাঁকা ঘরগুলো আনুন…” চাপুন: শুধু তাদের ফাঁকা ঘরগুলো ভরে।
common.help.fill-gaps.more = আপনার ভরা কিছুতে হাত পড়ে না, আর আপনি মেনে না নেওয়া পর্যন্ত কিছু সেভ হয় না। পাশের “আবার মিলিয়ে দেখুন” সব তফাত দেখায়।

# The circled i beside a control.
common.help.info-dots.term = ইনফো ডট
common.help.info-dots.what = কোনো নিয়ন্ত্রণের পাশের ছোট গোল “i” সেটার মানে বুঝিয়ে দেয়।
common.help.info-dots.more = ডেস্কটপে মাউস রাখলে খোলে, ক্লিক করলে খোলা থাকে। ফোনে ছুঁয়ে দিন।

# --- Phone only — the drawer, the bottom bar, the hold ---

# Tippani added to a phone’s home screen.
common.help.installed-app.term = ফোনে বসানো অ্যাপ
common.help.installed-app.what = Tippani হোম স্ক্রিনে যোগ করুন, তারপর আইকন চেপে ধরলে পাবেন উদ্ধৃতি রাখা।

# The ☰ drawer button, phone only.
common.help.topbar.menu.term = মেনু (☰)
common.help.topbar.menu.what = ড্রয়ার: সব স্ক্রিন, আর নিজের প্রোফাইল।
common.help.topbar.menu.more = এখানকার “খোঁজ” সবসময় ফাঁকা থেকে শুরু হয়, আপনি যে পাতা থেকেই আসুন। বন্ধ করতে বাঁদিকে সরান বা বাইরে ছুঁয়ে দিন।

# The floating phone nav.
common.help.bottom-bar.term = নিচের বার
common.help.bottom-bar.what = ফিরে যাওয়া, খোঁজ আর যোগ করা বুড়ো আঙুলের নাগালে, পাশে এই স্ক্রিনের নিজের বোতাম।
common.help.bottom-bar.more = নিচে স্ক্রল করলে বারটা লুকোয়, ওপরে স্ক্রল করলে ফিরে আসে।

# What holding a finger down does.
common.help.long-press.term = চেপে ধরা
common.help.long-press.what = কী হবে, তা নির্ভর করে আঙুলের নিচে কী আছে তার উপর।
common.help.long-press.more = কার্ডে চেপে ধরলে কার্ডের মেনু খোলে। কোনো বোতামে চেপে ধরলে না চেপেই তার নাম দেখায়। উদ্ধৃতির লেখায় চেপে ধরলে ফোনে লেখা বাছা যায়।

# --- Pointer devices only — the tab strip, hover, the keyboard ---

# The shortcuts, and the sheet ? opens.
common.help.keyboard.term = কীবোর্ড
common.help.keyboard.what = / চাপলে খোঁজ, N চাপলে উদ্ধৃতি রাখা, আর G-এর পর H, L, C বা Q চাপলে যথাক্রমে হোম, গ্রন্থাগার, ক্যাটালগ বা উক্তি।
common.help.keyboard.more = G-এর পর A, M, P বা কমা চাপলে যথাক্রমে সংকলন, মেটাডেটা, আপনার অ্যাকাউন্ট বা সেটিংস।

# The always-visible desktop tab strip that stands in for the drawer.
common.help.tab-strip.term = সাইডবার
common.help.tab-strip.what = সব স্ক্রিন, বাঁদিকের ধারে: আগে যেগুলো ব্যবহার করেন, তারপর সরঞ্জামগুলো।
common.help.tab-strip.more = সরু জানালায় শুধু আইকন দেখায়, মাউস রাখলে প্রতিটা নিজের নাম বলে।

# The bubble a glyph-only control shows on hover.
common.help.hover-labels.term = হোভার লেবেল
common.help.hover-labels.what = শুধু আইকনওয়ালা প্রতিটা নিয়ন্ত্রণে মাউস রাখলে বা Tab দিয়ে পৌঁছলে ছোট একটা বুদবুদে নাম দেখায়।

# The right-click menu on a quote card.
common.help.card-menu.term = কার্ডে ডান-ক্লিক
common.help.card-menu.what = উদ্ধৃতির কার্ডে ডান-ক্লিক করলে যেখানে চাপলেন সেখানেই মেনু খোলে: শেয়ার, সম্পাদনা, প্রিয়, মোছা।
common.help.card-menu.more = কিবোর্ডে Shift+F10 বা Menu চাবি দিয়েও খোলে; Escape দিয়ে বন্ধ। কার্ডের লেখা বাছা থাকলে তখন ব্রাউজারের নিজের মেনু খোলে।

# ---------------------------------------------------------------------------
# The capture surface's per-kind locator boxes (1.17.0). A game is placed by its
# act and its quest and has no timestamp at all — the server clears one on a game's
# line — so the form asks for the pair the medium actually has. The episode's name
# is the same locator as its number, said in words.
capture.form.act.placeholder = যেমন দ্বিতীয় অঙ্ক
capture.form.quest.placeholder = যেমন কায়ের মোরেনের যুদ্ধ
capture.form.episode-name.placeholder = যেমন দ্য রেইনস অফ ক্যাসটামিয়ার
# The actor the chosen character implies, from the work's own cast. Read-only: the
# server derives the stored actor, so this says the character matched a real row.
capture.form.played-by.prose = অভিনয়ে {name}

# The one on-demand IMDb pass (1.17.0) — a cast for the works whose structured
# source has none, which is most games. It asks for a LINK rather than searching,
# because a title search is how a cast lands on the wrong work, and it reports the
# title it attached because that is the only check against exactly that.
film.imdb.open.label = IMDb থেকে কাস্ট
film.imdb.link.label = IMDb লিংক বা id
film.imdb.link.placeholder = imdb.com/title/tt1073668/
film.imdb.go.label = কাস্ট আনুন
film.imdb.busy.label = আনা হচ্ছে…
film.imdb.done.prose = {title} — এখন কাস্টে {n} জন।
cast.open.label = মানুষ
cast.heading.label = মানুষ
cast.strip.heading.label = অভিনয়ে · {n}
cast.strip.heading.none.label = অভিনয়ে · কেউ নেই
cast.strip.edit.label = বদলান
cast.strip.edit.tip = এই তালিকায় যোগ করুন, আনুন বা ঠিক করুন
cast.delete.returns.note = এই বই বা সিনেমার আপনার উদ্ধৃতিতে এখনো এঁদের নাম আছে, তাই তালিকায় ফিরে এসেছেন। সরাতে হলে সেই লাইনগুলো বদলান।
cast.role.voice.label = কণ্ঠশিল্পী
cast.add.aria = একটা চরিত্র যোগ করুন
cast.empty.prose = এখনও কোনও কাস্ট জমা নেই। সূত্র থেকে আনুন, বা একটা চরিত্র নিজে যোগ করুন।
cast.unnamed.label = (নাম নেই)
cast.source.corrected.note = আপনার সংশোধন করা
cast.picture.aria = {name}-এর ছবি
cast.picture.url.aria = {name}-এর ছবির URL
cast.picture.placeholder = https://… ছবির URL
cast.remove.aria = {name}-কে সরান
cast.remove.confirm.prose = {name}-কে সরাবেন?
cast.fill.heading.label = শুধু কাস্ট
cast.fill.tvdb.label = TheTVDB থেকে কাস্ট
cast.fill.done.prose = {title} — এখন কাস্টে {n} জন।
cast.fill.match.prose = এই শিরোনামটা TheTVDB-তে এখনো মেলানো হয়নি। ঠিক রেকর্ডটা বাছলে অভিনেতাদের তালিকা আর চরিত্রের ছবিও সঙ্গে আসবে:
cast.fill.match.none = TheTVDB-তে এই নামে কিছু মেলেনি। আইডি জানা থাকলে বিবরণে লিখে দিন।
cast.fill.info.title = কাস্ট আনা
cast.fill.info.body = TheTVDB-তে চরিত্রের ছবি থাকে, তবে আগে শিরোনামটা ওখানে মেলাতে হয়। IMDb-তে গেমও পাওয়া যায়, আর আপনি যে পাতা দেবেন সেটা পড়ে। আপনার লেখা নাম কখনো বদলায় না।
cast.info.title = মানুষদের কথা
cast.info.body = এই বই বা সিনেমার চরিত্ররা আর কে কোন চরিত্রে। চরিত্রের ছবি এখানেই বসে; অভিনেতার ছবি তাঁর সব কাজে এক, তাই সেটা তাঁর নিজের পাতায় বদলাতে হয়।
error.load.imdb-cast = ওই IMDb টাইটেলটা পড়া গেল না।
error.load.cast = কাস্ট লোড করা গেল না
error.load.cast-picture = ছবিটা আনা গেল না
error.load.tvdb-cast = TheTVDB থেকে কাস্ট পড়া গেল না।
# ---- প্রস্তাবের উত্তর (2.2.1) ----------------------------------------------
# See the English block. মূল কথা: কী বদলাবে তা আগে দেখা যায়, আর বাতিল করলে লেখায়
# হাত পড়ে না।
cleanup.bucket.heading = দেখান

# ---- answering a finding (2.2.1) -------------------------------------------
# The page reported and fixed nothing; it now offers the rewrite and remembers a
# refusal. The copy's job is to make accepting safe: the reader must know what will
# change before they press, and know that ignoring changes nothing at all.
cleanup.bucket.open.label = উত্তর বাকি
cleanup.bucket.ignored.label = বাতিল ({n})
cleanup.rescan.label = আবার দেখুন
cleanup.accept.label = মেনে নিন
cleanup.ignore.label = বাতিল করুন
cleanup.ignore.tip = এটা আর দেখানো হবে না। উদ্ধৃতিতে হাত পড়ে না।
cleanup.restore.label = আবার দেখান
cleanup.select-all.label = {n}টাই বাছুন
cleanup.row.pick.aria = এই {rule} খোঁজটি বাছুন
cleanup.bulk.accept.label = {n}টি মানুন
cleanup.bulk.ignore.label = এগুলি বাদ দিন
cleanup.bulk.unfixable = {n}টা নিজে থেকে শোধরানো যায় না
cleanup.bulk.restore.label = এগুলি আবার দেখান
cleanup.state.none-ignored = এখনও কিছু বাতিল করা হয়নি। বাতিল করা প্রস্তাব এখানে জমা থাকে, আর নতুন করে দেখানো হয় না।
cleanup.toast.applied = {n}টা শুধরে দেওয়া হল
cleanup.toast.stale = {n}টা আগেই বদলে গিয়েছিল, তাই ওগুলোয় কিছু করা হয়নি
cleanup.toast.duplicate = {n}টা শুধরালে আপনার রাখা অন্য একটা উদ্ধৃতির সঙ্গে হুবহু মিলে যেত, তাই ওগুলো যেমন ছিল তেমনই রাখা হল
cleanup.toast.ignored = {n}টা বাতিল
cleanup.toast.restored = {n}টা আবার তালিকায়

# A game's line, in the form it is corrected in (2.2.1). A game has no runtime, so
# where a film's line has a timestamp a game's has an act and a quest — the two the
# dedupe hash is keyed by, since a bark reused in two quests is two quotes.
film.line.form.act.placeholder = অঙ্ক
film.line.form.act.tip = সংলাপটা কোন অঙ্ক বা অধ্যায়ে — যা খুশি লেখা যায়, তাই “প্রস্তাবনা”-ও একটা উত্তর।
film.line.form.quest.placeholder = কোয়েস্ট
film.line.form.quest.tip = লাইনটা কোন কোয়েস্ট বা মিশনের। একই লাইন দুটো কোয়েস্টে আলাদা করে রাখা যায়।

# What a kind of standalone quote carries (0047's five, on screen at last in 2.2.1).
# Grouped under one heading because the kind lives on the board and not on the quote,
# so the form cannot know which of them applies — and because the alternative,
# boxes appearing and disappearing under a Select, hides a field somebody has filled.
quotes.form.region.placeholder = সিলেট, কলকাতা…
quotes.form.recipient.placeholder = কাকে লেখা
quotes.form.work-title.placeholder = কোন প্রবন্ধ বা নিবন্ধ থেকে
quotes.form.locator.placeholder = পৃষ্ঠা, অনুচ্ছেদ, লাইন
identity.person.title = ব্যক্তি
identity.character.title = চরিত্র
identity.person.saved = রেকর্ডে সেভ হল
identity.character.saved = রেকর্ডে সেভ হল
identity.credit.saved = {title}-এ সেভ হল
identity.scope.work.title = এই কাজে
identity.credit.as.on = {as} নামে
identity.scope.library.body = এই ব্যক্তি যা যা কাজে আছেন, আর যে যে বানানে তাঁকে পাওয়া যায়।
identity.scope.library.character = এই চরিত্র যে যে কাজে আছে, আর যে যে বানানে তাকে পাওয়া যায়।
identity.person.portrait.none = এখনও কোনও ছবি নেই। খুঁজে নিন, নয়তো একটা ঠিকানা বসান।
identity.person.portrait.aria = {name}-এর ছবি
identity.person.portrait.url.aria = {name}-এর ছবির ঠিকানা
identity.person.portrait.clear.label = ছবিটা সরান
identity.signature.label = সই
identity.signature.none = এখনও কোনও সই নেই
identity.signature.aria = {name}-এর সই
identity.signature.upload.label = সই আপলোড
identity.signature.upload.tip = সইয়ের ছবি বা স্ক্যান
identity.signature.upload.aria = {name}-এর সইয়ের ছবি বেছে নিন
identity.signature.fetch.label = উইকিডেটা থেকে আনুন
identity.signature.fetch.tip = উইকিডেটায় তাঁর সই খুঁজুন
identity.signature.fetch.none = উইকিডেটায় এই মানুষটির কোনও সই নেই
identity.signature.clear.label = সই সরান
identity.signature.dialog.title = সই — {name}
identity.signature.save.tip = এই সইটা রাখুন
identity.signature.save.blocked.bad = এই ছবিটা ব্যবহার করা যাবে না
identity.signature.ink.label = কালির জোর
identity.signature.preview.failed = ছবিটা পরিষ্কার করা গেল না
frame.dialog.title.cover = কভার ঠিক করুন
frame.dialog.title.poster = পোস্টার ঠিক করুন
frame.dialog.title.portrait = প্রতিকৃতি ঠিক করুন
frame.dialog.title.picture = ছবি ঠিক করুন
frame.save.tip = এই ফ্রেমিং ব্যবহার করুন
frame.stage.aria = {name}-এর ছবির ফ্রেম। ছবি টেনে বা তীর চিহ্নের কী দিয়ে সরান।
frame.hint.face = টেনে সরান, স্লাইডারে ছোট-বড় করুন — ঝাপসা অংশ কেটে যাবে
frame.hint.move = টেনে সরান, স্লাইডারে ছোট-বড় করুন
frame.preparing = ছবিটা ফ্রেম করার জন্য খোলা হচ্ছে…
frame.zoom.label = জুম
frame.fill.label = ফ্রেম ভরুন
frame.fill.tip = ছবি ফ্রেম ঢাকা না পড়া পর্যন্ত জুম করুন
frame.fit.label = পুরোটা দেখান
frame.fit.tip = পুরো ছবি দেখান, ফ্রেমের বাকি অংশ ছবির কিনারার রঙে ভরা
frame.reframe.label = ফ্রেম ঠিক করুন
frame.reframe.tip = ছবিটা ফ্রেমের ভেতরে সরান বা ছোট-বড় করুন
frame.problem.load = ছবিটা ফ্রেম করার জন্য খোলা গেল না
frame.problem.save = ছবিটা ফ্রেম করা গেল না
identity.character.appearances.title.one = {n}টা কাজে আছে
identity.character.appearances.title.other = {n}টা কাজে আছে
identity.works.add.label = কাজ যোগ করুন
# The five character/people screens (task 16). Register: চলিত, per
# docs/plans/bengali-style.md. Batch-1 rulings applied — আসল নাম (canonical),
# তালিকার নাম (sort name), কাজ (work), পরিচয় (identity). A Bengali classifier
# does not inflect for number, so .one and .other carry the same string; that is
# the same shape identity.character.appearances.title.* already has.
identity.crumb.book.one = {n}টা বই
identity.crumb.book.other = {n}টা বই
identity.crumb.film.one = {n}টা ছবি
identity.crumb.film.other = {n}টা ছবি
identity.crumb.show.one = {n}টা সিরিজ
identity.crumb.show.other = {n}টা সিরিজ
identity.crumb.game.one = {n}টা গেম
identity.crumb.game.other = {n}টা গেম
identity.crumb.works.one = {n}টা কাজ
identity.crumb.works.other = {n}টা কাজ
identity.crumb.badge.book = বই
identity.crumb.badge.film = ছবি
identity.crumb.badge.show = সিরিজ
identity.crumb.badge.game = গেম
identity.portrait.px = {w}×{h}px
identity.portrait.zoom.aria = {name}-এর ছবি পুরো স্ক্রিনে দেখুন
identity.portrait.small = {n}px-এর কম
identity.portrait.soft = কম কনট্রাস্ট
identity.portrait.ratio = {a}:{b}, ছেঁটে বসানো

identity.picture.fetch.label = খুঁজে আনুন
identity.picture.fetch.tip = সোর্সগুলোতে আরও ভালো ছবি আছে কিনা দেখুন
identity.picture.upload.label = আপলোড
identity.picture.upload.tip = এই মেশিনের একটা ফাইল
identity.picture.upload.aria = {name}-এর জন্য ছবির ফাইল বাছুন
identity.picture.paste.label = URL বসান
identity.picture.paste.tip = ওয়েব থেকে, ঠিকানা দিয়ে
identity.picture.promote.label = চরিত্রের ছবি করে দিন
identity.picture.promote.tip = সব জায়গায় এইটাই চলুক
identity.picture.promote.ask.title = এই ছবিটাই চরিত্রের ছবি করে দেব?
identity.picture.promote.ask.body = যে কাজগুলো নিজের ছবি বসায়নি, সবখানে এটাই চরিত্রটার ছবি হবে। এই কাজের নিজের ছবি যেমন আছে তেমনই থাকবে।
identity.picture.promote.ask.verb = হ্যাঁ, সব জায়গায় বসান
identity.portrait.from.identity = চরিত্রের নিজের ছবি
identity.portrait.from.actor = {name}-এর ছবি
identity.portrait.from.none = এই চরিত্রের ছবি নেই
# ---- প্যাকের স্থানীয় চরিত্র-পর্দা (char-book, char-film, char-game) ----
# একটা কাজের ভিতর থেকে দেখা একটা চরিত্র। এখানে যা আছে তা এই কাজেরই সত্য, অন্য
# কোনো কাজের নয়; পরিচয়ের নিজের সত্য থাকে বিশ্বজনীন পর্দায়, এক ধাপ দূরে।

identity.crumb.in = {title}-এ
identity.portrait.local = এই কাজের নিজের ছবি

identity.row.called.label = এখানে ডাকা হয়
identity.row.credited.label = কৃতিত্ব দেওয়া হয়েছে

identity.facts.part = ভূমিকা
identity.facts.first = প্রথম আসে
identity.facts.age = এখানে বয়স
identity.facts.none = দেওয়া নেই

identity.row.note.for = {name}-এর ক্রেডিটের নোট

# আর পরিধি প্রতি পর্দায় আলাদা, ক্যাপশন নয়। চারটে পর্দাতেই একই দুটো শব্দ —
# উদ্ধৃতি, প্রিয় — তাতেই সংখ্যাগুলো মেলানো যায়; কোন পরিধিতে গোনা হয়েছে সেটা
# টুলটিপ বলে।
identity.count.favourites.tip.character = সব কাজ মিলিয়ে এই চরিত্রের প্রিয় লাইনগুলো খুঁজুন
identity.count.favourites.tip.person = এই মানুষটার বলা সব প্রিয় লাইন
identity.count.favourites.tip.work = এই কাজের প্রিয় লাইনগুলো খুঁজুন
identity.count.quotes.tip.character = সব কাজ মিলিয়ে এই চরিত্রের বলা লাইন খুঁজুন
identity.count.quotes.tip.person = এই মানুষটার বলা সব লাইন
identity.count.quotes.tip.work = এই কাজের লাইনগুলো খুঁজুন
identity.count.quotes.one = উদ্ধৃতি
identity.count.quotes.other = উদ্ধৃতি
identity.count.favourites.one = প্রিয়
identity.count.favourites.other = প্রিয়
identity.count.favourites.tip = এই কাজে এই চরিত্রের প্রিয় লাইনগুলো খুঁজুন
identity.count.quotes.tip = এই কাজে এই চরিত্রের বলা লাইন খুঁজুন

identity.row.global.label = চরিত্রের পাতা খুলুন
identity.row.global.sub = সব কাজ জুড়ে

# --- giving a work-level character a SECOND work (the owner's item 3). The label
# names the door; the sub names the consequence, which is the half the owner
# asked about — "that will get added to the global-character (which should in
# turn enable global character for the character as well)". It is one credit
# either way: the global screen is a consequence of the count, not a flag.
identity.row.add-work.label = আরও একটা কাজেও আছেন
identity.row.add-work.sub = দুটোতেই একই চরিত্র, আর নিজের আলাদা পাতাও পাবে
identity.badge.global = বিশ্বজনীন

identity.section.remove.label = সরান
identity.row.unlink.label.book = এই বই থেকে সরান
identity.row.unlink.label.film = এই ছবি থেকে সরান
identity.row.unlink.label.show = এই ধারাবাহিক থেকে সরান
identity.row.unlink.label.game = এই খেলা থেকে সরান
identity.row.unlink.sub.book = অন্য কাজে চরিত্রটা থাকে
identity.row.unlink.sub.cast = অন্য কাজে চরিত্রটা থাকে
identity.picker.blocked = আগে কিছু লিখুন
identity.picker.save.tip = শুধু এই একটা ঘর লেখে
identity.picker.person.label = কে
identity.picker.person.placeholder = নাম খুঁজুন বা লিখুন
identity.picker.person.new = “{name}” নতুন — সেভ করলে যোগ হয়ে যাবেন
identity.picker.lang.other = বা একটা ভাষা লিখুন
identity.picker.lang.suggestions = English · हिन्दी · বাংলা · 日本語 · Français
identity.local.names.hint = এক লাইনে একটা নাম। প্রথমটা উদ্ধৃতি আর নামের তালিকায় দেখায়; বাকিগুলো অন্য বানান, খুঁজলে পাওয়া যাবে।
identity.local.names.placeholder = যে নামটা ছাপা হবে\\nআরেকটা বানান
identity.row.local-desc.label = এই কাজে ইনি কে
identity.row.local-desc.sub = শুধু এই কাজে
identity.row.local-desc.none = দেওয়া নেই
identity.local.names.saved = নাম সেভ হয়েছে — প্রথম লাইনটা ছাপা হবে
identity.credit.add.blocked = আগে অভিনেতার নাম দিন
# ---- অভিনেতার ব্লক, char-film আর char-game-এ -----------------------
identity.section.actorby = অভিনয়ে
identity.section.voiceby = কণ্ঠে
identity.seg.played = অভিনয়ে
identity.seg.voiced = কণ্ঠে
identity.section.dubbedby = ডাবিংয়ে
identity.credit.unnamed = দেওয়া নেই
identity.credit.no-performer = কেউ অভিনয় করেননি
identity.credit.add.dub.lang.label = কোন ভাষায় ডাব
identity.credit.add.save.label = ক্রেডিট যোগ করুন
identity.credit.add.save.tip = এই কাজে এই চরিত্রের আরও একজন অভিনেতা যোগ করে। ভাষা দিলে সেটা ডাবিং ক্রেডিট হয়ে যায়।
identity.credit.add.performer = আরও একজন অভিনেতা যোগ করুন
identity.credit.add.voice = আরও একটা কণ্ঠ যোগ করুন
identity.credit.add.dub = ডাবিংয়ের কৃতিত্ব যোগ করুন
identity.credit.pick.tip = কে সেটা বদলান
identity.credit.open.tip = তাঁর রেকর্ড খুলুন
identity.credit.unnamed.tip = এই কৃতিত্বে এখনও কারও নাম নেই
identity.credit.note.tip = এই কাস্টিংয়ে বিশেষ কী আছে
identity.credit.remove.tip = এই কৃতিত্ব সরিয়ে দিন
# ---- people-work, প্যাকে যে পর্দা আঁকা নেই -------------------------



identity.section.identity.label = চরিত্রটি
identity.section.identity.note = এখানে বদলালে সব কাজেই বদলাবে।
identity.section.person.label = মানুষটি
identity.section.company.label = সংস্থাটি
identity.section.studio.label = স্টুডিওটি
identity.section.links.label = লিংক
identity.section.works.label.one = কাজ · {n}
identity.section.works.label.other = কাজ · {n}
identity.section.itself.label.character = এই চরিত্রটি
identity.section.itself.label.person = এই মানুষটি
identity.section.itself.label.company = এই সংস্থাটি
identity.section.itself.label.studio = এই স্টুডিওটি
# রেকর্ডের নামগুলো একটাই ঘরে — সার্ভার বরাবর গোটা সেটই নেয়, আর প্রথম খালি-নয় লাইনটাই
# ছাপা নাম হয়।
identity.row.canonical.hint = এক লাইনে একটা নাম। প্রথমটা সব জায়গায় দেখায়; বাকিগুলো অন্য বানান, খুঁজলে পাওয়া যাবে। বদলালে সব বই-সিনেমাতেই বদলাবে।
identity.row.canonical.saved = নাম সেভ হয়েছে — প্রথম লাইনটা ছাপা হবে
identity.row.canonical.alone = অন্য কোনও বানান নেই
identity.row.name.label = নাম
identity.row.sort.label = তালিকার নাম
identity.row.sort.none = নামের মতোই
identity.row.sort.sub.character = তালিকায় এটা কোথায় বসবে
identity.row.sort.sub.person = তালিকায় এঁর নাম কোথায় বসবে
identity.row.sort.sub.company = তালিকায় এর নাম কোথায় বসবে
identity.row.sort.sub.studio = তালিকায় এর নাম কোথায় বসবে
identity.row.born.none = দেওয়া নেই
identity.row.born.sub.character = গল্পের ভিতরের, যদি কোনও কাজ বলে থাকে
identity.row.link.add.label = লিংক যোগ
identity.row.link.add.tip = এই রেকর্ডের একটা ঠিকানা পেস্ট করুন
identity.link.source.auto.label = অ্যাপ
identity.link.source.you.label = আপনি
identity.link.source.auto.tip = অ্যাপ খুঁজে পেয়েছে, {source} থেকে
identity.link.source.you.tip = এই লিংকটা আপনি যোগ করেছেন
# ---- প্রদানকারীর আইডি থেকে লিঙ্ক যোগ করা ----------------------------------
identity.link.id.title = লিঙ্ক যোগ করুন
identity.link.id.provider.label = কোন সাইট
identity.link.id.field.label = আইডি
identity.link.id.field.label.url = ঠিকানা
identity.link.id.provider.custom = যেকোনো ঠিকানা
identity.link.id.save.tip = এই লিঙ্কটা যোগ করুন
identity.link.id.save.blocked = আগে আইডি লিখুন
identity.link.id.save.blocked.url = আগে ঠিকানাটা পেস্ট করুন
identity.link.id.save.wrong = এটা {site}-এর আইডি নয়
identity.link.id.example.label = যেমন
identity.link.id.hint.custom = ওয়েবের যেকোনো পাতা। নিচের কোনো সাইটের ঠিকানা পেস্ট করলে সেটা নিজেই সেখানে বসে যাবে।
identity.link.id.hint.imdb = nm, তারপর সাত বা আটটা সংখ্যা
identity.link.id.hint.tmdb = শুধু সংখ্যা
identity.link.id.hint.tvdb = সংখ্যা, বা ঠিকানায় নামটা যেভাবে লেখা
identity.link.id.hint.amazon = দশটা অক্ষর-সংখ্যা — লেখক-স্টোরের ASIN
identity.link.id.hint.igdb = ঠিকানায় নামটা যেভাবে লেখা
identity.link.id.example.custom = en.wikipedia.org/wiki/Rajesh_Khanna
identity.link.id.example.imdb = imdb.com/name/nm0000123/ → nm0000123
identity.link.id.example.tmdb = themoviedb.org/person/10859-ryan-reynolds → 10859
identity.link.id.example.tvdb = thetvdb.com/people/rajesh-khanna → rajesh-khanna
identity.link.id.example.amazon = amazon.com/stores/author/B001H6TVXK → B001H6TVXK
identity.link.id.example.igdb = igdb.com/companies/electronic-arts → electronic-arts

identity.section.performers.title = অভিনয়ে · {n}
identity.performers.unlinked.tip = এই অভিনেতার কোনো রেকর্ড এখনও নেই
identity.strip.order.hint = মুক্তির ক্রমে সাজানো।
identity.tile.face.played = {name} — {actor}-এর অভিনয়ে
identity.row.merge.label.character = আরেকটা চরিত্রের সঙ্গে জুড়ে দিন
identity.row.merge.sub.character = এর কাজগুলো এখানে চলে আসে, দুটো মিলে এক হয়ে যায়
identity.row.merge.label.person = আরেকজনের সঙ্গে জুড়ে দিন
identity.row.merge.label.company = আরেকটা সংস্থার সঙ্গে জুড়ে দিন
identity.row.merge.label.studio = আরেকটা স্টুডিওর সঙ্গে জুড়ে দিন
identity.row.merge.sub.person = তাঁর নাম আর বানানগুলো এখানে চলে আসে, দুটো মিলে এক হয়ে যায়
identity.row.merge.sub.company = এর নাম আর বানানগুলো এখানে চলে আসে, দুটো মিলে এক হয়ে যায়
identity.row.merge.sub.studio = এর নাম আর বানানগুলো এখানে চলে আসে, দুটো মিলে এক হয়ে যায়
identity.row.remove-all.label = কাজ থেকে সরান
identity.row.remove-all.sub = কোন কাজ থেকে চরিত্রটা সরাবেন, বেছে নিন

identity.choose.work.hint = এখানে একাধিক জিনিস আছে। কোনটা চান?
identity.choose.work.sub = কাজটার নিজের পাতা
identity.choose.work.unreachable = এই স্ক্রিন থেকে কাজটায় ফেরার কোনো পথ নেই
identity.choose.local.sub = এই চরিত্র, এই কাজটা যেভাবে তাকে দেখায়
identity.choose.actor.sub = অভিনেতার নিজের রেকর্ড
identity.choose.global.sub = সব কাজ মিলিয়ে চরিত্রটা
identity.choose.roles.hint = এতে এঁর একাধিক চরিত্র আছে। কোনটা চান?
identity.choose.role.sub = চরিত্রটা, এই কাজটা যেভাবে তাকে দেখায়
identity.remove-all.ask.title = কাজ থেকে সরান
identity.remove-all.ask.body = প্রতিটা সারি চরিত্রটাকে একটা কাজ থেকে সরায়। কাজটির তথ্য, উদ্ধৃতি আর ছবি থেকেই যাবে।
identity.remove-all.unlink.sub = এই কাজ থেকে সরান
identity.row.delete.label.person = এই মানুষটিকে মুছুন
identity.row.delete.label.company = এই সংস্থাটিকে মুছুন
identity.row.delete.label.studio = এই স্টুডিওটিকে মুছুন
identity.row.delete.sub.person = নামগুলো যায়; কাজ আর চরিত্র থাকে
identity.row.delete.sub.company = নামগুলো যায়; কাজগুলো থাকে
identity.row.delete.sub.studio = নামগুলো যায়; কাজগুলো থাকে
identity.works.add.character.tip = এই চরিত্র আছে এমন একটা কাজ যোগ করুন
identity.works.add.person.tip = এঁর নাম আছে এমন একটা কাজ যোগ করুন
identity.works.add.company.tip = এর নাম আছে এমন একটা কাজ যোগ করুন
identity.works.add.studio.tip = এর নাম আছে এমন একটা কাজ যোগ করুন
identity.alias.title = অন্য বানান
identity.alias.body = এর যে কোনও বানানে নাম এলে নতুন রেকর্ড না হয়ে এখানেই আসে। এই বানানগুলো কোথাও দেখানো হয় না।
identity.alias.none = অন্য কোনও বানান নেই।
identity.alias.add.label = যোগ করুন
identity.alias.add.placeholder = আরেকটা বানান…
identity.alias.remove.aria = {alias} বানানটা সরান
identity.alias.split.label = আলাদা করুন
identity.alias.split.tip = এই বানানটাকে আলাদা রেকর্ড দিন। কাজগুলো এখানেই থাকবে।
identity.alias.split.done = {alias} এখন নিজের রেকর্ড পেল। এর কাজগুলো যেখানে ছিল সেখানেই আছে।
identity.merge.title = আরেকটা রেকর্ড এতে মেলান
identity.merge.body = একই মানুষের দুটো রেকর্ড এক হয়ে যাবে; থাকবে {name}।
identity.merge.body.company = একই সংস্থার দুটো রেকর্ড এক হয়ে যাবে; থাকবে {name}।
identity.merge.body.studio = একই স্টুডিওর দুটো রেকর্ড এক হয়ে যাবে; থাকবে {name}।
identity.merge.search.placeholder = অন্য রেকর্ডটা খুঁজুন…
identity.merge.search.into = {name}-এর সঙ্গে যে রেকর্ড মেলাবেন…
identity.merge.confirm.title = {name}-কে {into}-এ মেলাবেন?
identity.merge.confirm.body = {name} মিশে যাবে {into}-এ। এর নামে যা আছে সব ওখানে চলে যাবে, আর নামটা বানান হিসেবে থেকে যাবে, যাতে পরের ইমপোর্টে আবার নতুন রেকর্ড না হয়।
identity.merge.confirm.covers = কোনও প্রচ্ছদ বদলাবে না। প্রতিটা কাজ আজ যে নাম ছাপে, তা-ই ছাপবে।
identity.merge.confirm.action = মিলিয়ে দিন
identity.merge.done = {name} এখন {into}-এর অংশ
identity.merge.done.many = {n}টা রেকর্ড এখন {into}-এর অংশ
identity.field.sort = যেভাবে সাজে
identity.field.born = জন্ম
identity.field.died = মৃত্যু
identity.field.note = আপনার নোট
identity.field.description = বিবরণ
identity.merge.body.character = একই চরিত্রের দুটো রেকর্ড এক হয়ে যাবে; থাকবে {name}।
identity.character.promote.clear.label = ছবিটা সরিয়ে দিন
identity.character.promote.done = এখন থেকে {title}-এর ছবিটাই এই চরিত্রের চেহারা
identity.character.promote.cleared = চরিত্রটার নিজের কোনও ছবি আর নেই
identity.character.works.add.label = কোনও কাজে যোগ করুন
identity.character.works.add.placeholder = বই বা ছবি খুঁজুন…
identity.character.works.add.none = কিছু মিলল না, নয়তো যা মেলে তার সবগুলোতেই এরা আছে।
identity.character.works.add.actor.label = অভিনয়ে (শুধু ছবি ও সিরিজে)
identity.character.works.add.actor.placeholder = জানা না থাকলে খালি রাখুন
identity.character.works.add.done = {title}-এ যোগ হল
identity.character.works.remove.done = {title} থেকে সরানো হল
identity.character.drop.title.one = {title}-এর {n}টা উদ্ধৃতিতে এখনও {name}-এর নাম আছে
identity.character.drop.title.other = {title}-এর {n}টা উদ্ধৃতিতে এখনও {name}-এর নাম আছে
identity.character.drop.body.one = এই কাজের একটা উদ্ধৃতিতে চরিত্রটার নাম আছে, তাই কাজটা খুললেই সে কাস্টে ফিরে আসে। আগে উদ্ধৃতির বক্তা বদলান।
identity.character.drop.body.other = এই কাজের কয়েকটা উদ্ধৃতিতে চরিত্রটার নাম আছে, তাই কাজটা খুললেই সে কাস্টে ফিরে আসে। আগে ওই উদ্ধৃতিগুলোর বক্তা বদলান।
identity.character.drop.replace.label = বদলে এইটা লেখা হোক
identity.character.drop.replace.placeholder = অন্য চরিত্র…
identity.character.drop.replace.action = নাম বদলে সরিয়ে দিন
identity.character.drop.clear.action.one = নয়তো উদ্ধৃতিটা বক্তা ছাড়াই থাক
identity.character.drop.clear.action.other = নয়তো উদ্ধৃতিগুলো বক্তা ছাড়াই থাক
unit.role.author = লেখক
unit.role.translator = অনুবাদক
unit.role.editor = সম্পাদক
unit.role.director = পরিচালক
unit.role.actor = অভিনেতা
unit.role.studio = স্টুডিও
unit.role.publisher = প্রকাশক
unit.role.speaker = বক্তা
# A work's links out (0062). See workLinks.jsx.
links.web.label = একটা ওয়েবপেজ
links.paste.label = লিংক যোগ করুন
links.name.label = কী নামে ডাকবেন (ঐচ্ছিক)
links.name.placeholder = ওঁর প্রবন্ধ
# The derived list at the top of the add panel: the pages this record's own
# pinned ids can already address. Absent when there are none left to add.
links.suggest.heading = এই রেকর্ডের যে পাতাগুলো আছে
links.suggest.or = নয়তো একটা বসান
links.suggest.tip = এই রেকর্ডের {name} পাতাটা যোগ করুন
links.paste.placeholder = imdb.com/title/tt0084787
links.paste.hint = যেকোনো ঠিকানা বসান। যোগ করার আগেই দেখাবে সেটা কী হিসেবে পড়া হচ্ছে।
links.reading = {name} হিসেবে পড়া হচ্ছে — {host}
links.reading.none = এটা এখনও কোনও ঠিকানা নয়।
links.already = এটা ইতিমধ্যেই এই রেকর্ডে আছে।
links.save.nothing = এখনো সেভ করার কিছু নেই
links.remove.aria = {name} লিংকটা সরান
board.sort.default.label = সাম্প্রতিক
board.sort.date.label = যোগ করার তারিখ
board.sort.dir.asc.label = ছোট থেকে বড়
board.sort.dir.desc.label = বড় থেকে ছোট
board.strip.shown.label = {total}টার মধ্যে {n}টা দেখানো হচ্ছে

# ---- PRUNE: the saved records nothing points at ---------------------------
# bn: "orphan" has no good Bengali for a record — অনাথ is for a child. পড়ে থাকা
# is the owner's own word for a thing left lying (v3.7), so the button says what
# it clears rather than naming a category.
metadata.prune.count.label = {n}টা সরান
metadata.prune.tip = কোনও কাজ যাদের দিকে তাকায় না, সেই মানুষ আর চরিত্রদের মুছে দেয়
metadata.prune.confirm.title.one = {n}টা রেকর্ড সরাবেন?
metadata.prune.confirm.title.other = {n}টা রেকর্ড সরাবেন?
metadata.prune.confirm.body = আপনার সংগ্রহে কোথাও এঁদের উল্লেখ নেই।
metadata.prune.confirm.people.one = {n} জন মানুষ
metadata.prune.confirm.people.other = {n} জন মানুষ
metadata.prune.confirm.characters.one = {n}টা চরিত্র
metadata.prune.confirm.characters.other = {n}টা চরিত্র
metadata.prune.confirm.cta = সরান
metadata.prune.toast.one = {n}টা রেকর্ড সরানো হল
metadata.prune.toast.other = {n}টা রেকর্ড সরানো হল
error.prune = সরানো গেল না

# ---- a bin entry's works, and the face an identity entry took ------------

# The file a work's quotes came from: a subtitle for a title, an ebook for a book.
common.action.source.add.label = সূত্র ফাইল যোগ করুন
common.action.source.add.tip = এই {subject} যে ফাইল থেকে এসেছে সেটি জুড়ুন
common.source.added = {name} যোগ হয়েছে
common.source.removed = সূত্র ফাইল সরানো হয়েছে
common.source.remove.aria = সূত্র ফাইল {name} সরান
common.source.episode.title = কোন পর্ব?
common.source.episode.label = পর্ব
common.source.episode.choose = ফাইল বাছুন
common.source.pick.aria = সূত্র ফাইল বাছুন
# The quote in its source file: what came before and after, from rows stored when the file was added.
common.action.context.label = প্রসঙ্গসহ
common.action.context.tip = সূত্র ফাইলে এই {subject}-এর আগে-পরের লাইনগুলো দেখান
common.source.placed = {name} যোগ হয়েছে: {total}টির মধ্যে {found}টি উদ্ধৃতির প্রসঙ্গ পাওয়া গেছে
context.title = প্রসঙ্গসহ
context.window = আগে {before}, পরে {after}
context.more = আরও দেখান
context.at = সময় {time}
context.bound.before.paragraph = এখান থেকেই অধ্যায় শুরু।
context.bound.after.paragraph = এখানেই অধ্যায় শেষ।
context.bound.before.cue = এর আগে লম্বা নীরবতা।
context.bound.after.cue = এর পরে লম্বা নীরবতা।
context.window.from.quote = আগে {before}, পরে {after} · এই উদ্ধৃতির জন্য ঠিক করা
context.window.from.work = আগে {before}, পরে {after} · এই কাজ থেকে
context.window.from.board = আগে {before}, পরে {after} · এই বোর্ড থেকে
context.window.from.global = আগে {before}, পরে {after} · আপনার সেটিংস থেকে
context.adjust.open = এই উদ্ধৃতির জন্য বদলান
context.adjust.before.label = এই উদ্ধৃতির আগে যতটা দেখানো হবে
context.adjust.after.label = এই উদ্ধৃতির পরে যতটা দেখানো হবে
context.adjust.reset = উত্তরাধিকারে ফিরুন
context.rule.inherit = উত্তরাধিকার
context.rule.title = প্রসঙ্গের আকার
context.rule.before.label = উদ্ধৃতির আগে যতটা দেখানো হবে
context.rule.after.label = উদ্ধৃতির পরে যতটা দেখানো হবে
context.rule.reset = উত্তরাধিকারে ফিরুন
context.rule.work.info = এই কাজের উদ্ধৃতির চারপাশে ফাইলের কতটা দেখানো হবে। “উত্তরাধিকার” মানে আপনার নিজের ঠিক করা মান। কোনো উদ্ধৃতির নিজস্ব বদল এর ওপরে প্রাধান্য পায়।
context.rule.board.info = এই বোর্ডের উদ্ধৃতির চারপাশে ফাইলের কতটা দেখানো হবে। “উত্তরাধিকার” মানে আপনার নিজের ঠিক করা মান। কোনো উদ্ধৃতির নিজস্ব বদল এর ওপরে প্রাধান্য পায়।
context.rule.ask.title = আগের উদ্ধৃতিগুলোতেও কি এটি প্রয়োগ হবে?
context.rule.ask.body = নতুন উদ্ধৃতি এটি মানবেই। যেগুলো আলাদা করে বদলানো, সেগুলো এই মাপে নামিয়ে আনা যায়; কোনোটিই কখনো বাড়ে না।
context.rule.ask.clamp = বেশি দেখানো উদ্ধৃতিগুলো ছোট করুন
context.rule.ask.leave = আগের উদ্ধৃতিগুলো যেমন আছে তেমনই থাকুক
context.rule.ask.clear.work = এই কাজের প্রতিটি উদ্ধৃতির আলাদা বদল মুছে দিন
context.rule.ask.clear.board = এই বোর্ডের প্রতিটি উদ্ধৃতির আলাদা বদল মুছে দিন
context.rule.ask.cancel = বাতিল
# Checks: times a work's subtitle proposes for its film lines. Nothing is written until you press.
locators.title = ফাইল থেকে সময় ও স্থান
locators.counts = {exact}টি হুবহু · {review}টি দেখার মতো
locators.info.title = ফাইল থেকে সময় ও স্থান
locators.info.body = সাবটাইটেল ফাইল জানে কোন লাইন কখন বলা হয়। বইয়ের EPUB জানে প্রতিটি উদ্ধৃতির অধ্যায় আর বইয়ের কতটা ভেতরে তা, এই ফাইলের লেখার শতাংশ হিসেবে, পৃষ্ঠা নয়। মেনে না নেওয়া পর্যন্ত কিছু বদলায় না, আর বাতিল করা প্রস্তাব বাতিলই থাকে।
locators.exact.title = হুবহু মিল
locators.exact.note = একবারই, কথায় কথায় মিলেছে। একসঙ্গে মেনে নিলে ক্ষতি নেই।
locators.review.title = দেখে নিন
locators.review.note = প্রায় মিল: ফাইলের কথা আপনার কথা থেকে একটু আলাদা।
locators.accept.all = সব {n}টি মানুন
locators.accept.aria = এই লাইনের জন্য {time} সময়টি নিন
locators.accept.tip = এই সময়টি নিন
locators.ignore.aria = এই প্রস্তাব বাদ দিন
locators.ignore.tip = এই প্রস্তাব বাদ দিন
locators.now = এখন
locators.none = সময় নেই
locators.none.place = স্থান নেই
locators.file.says = ফাইল বলছে
locators.accept.aria.place = এই উদ্ধৃতির জন্য {place} স্থানটি নিন
locators.accept.tip.place = এই স্থানটি নিন
locators.applied.one = {n}টি উদ্ধৃতি হালনাগাদ হয়েছে
locators.applied.other = {n}টি উদ্ধৃতি হালনাগাদ হয়েছে
locators.stale.one = {n}টি আপনার দেখার পরে বদলে গিয়েছিল, তাই ছোঁয়া হয়নি
locators.stale.other = {n}টি আপনার দেখার পরে বদলে গিয়েছিল, তাই ছোঁয়া হয়নি
locators.skipped.one = {n}টি অন্য দলের, তাই বাদ গেছে
locators.skipped.other = {n}টি অন্য দলের, তাই বাদ গেছে
# Files found in a mounted library, a section of Checks. Nothing is attached until you accept.
found.title = আপনার লাইব্রেরি ফোল্ডারের ফাইল
found.counts = {files}টি দেখা হয়েছে · {found}টি মিলেছে · {unclaimed}টি মেলেনি
found.scan = খুঁজুন
found.scanning = খোঁজা হচ্ছে…
found.stop = থামান
found.stop.aria = খোঁজা থামান
found.info.title = আপনার লাইব্রেরি ফোল্ডারের ফাইল
found.info.body = লাইব্রেরি ফোল্ডারের শেষ খোঁজে যা পাওয়া গেছে আর যা মেলেনি। ফাইল মেনে নিলে তা কাজের সঙ্গে জোড়া হয়, ফেলে দিলে আর দেখানো হয় না। খোঁজা হয় মেটাডেটা > সূত্র ফাইল থেকে।
found.exact.title = পরিচয়সংখ্যায় মিলেছে
found.exact.note = ফোল্ডার বা বইটি নিজেই এই কাজের নাম বলছে। একসঙ্গে মেনে নিলে ক্ষতি নেই।
found.review.title = নামে মিলেছে
found.review.note = শুধু নাম মিলেছে। ঠিক কাজটি কিনা দেখে নিন।
found.accept.all = সব {n}টি মানুন
found.accept.aria = এই ফাইলটি {title}-এর সঙ্গে জুড়ুন
found.accept.tip = এই ফাইলটি জুড়ুন
found.ignore.aria = {title}-এর জন্য এই ফাইল আর দেখাবেন না
found.ignore.tip = এটি আর দেখাবেন না
found.kind.subtitle = সাবটাইটেল ফাইল
found.kind.epub = ই-বুক
found.kind.mobi = Kindle ই-বুক
found.kind.pdf = PDF
found.how.id = নিজের পরিচয়সংখ্যা দিয়ে মিলেছে।
found.how.title = নাম দিয়ে মিলেছে।
found.attached.one = {n}টি ফাইল জোড়া হয়েছে: {total}টির মধ্যে {found}টি উদ্ধৃতির প্রসঙ্গ পাওয়া গেছে
found.attached.other = {n}টি ফাইল জোড়া হয়েছে: {total}টির মধ্যে {found}টি উদ্ধৃতির প্রসঙ্গ পাওয়া গেছে
found.failed.one = {n}টি জোড়া যায়নি
found.failed.other = {n}টি জোড়া যায়নি
found.skipped.one = {n}টি অন্য দলের, তাই বাদ গেছে
found.skipped.other = {n}টি অন্য দলের, তাই বাদ গেছে
# The files attached to your works, and the prune: keep what was read, throw the file away.
attached.title = জোড়া ফাইল
attached.counts = {n}টি ফাইল · ছাঁটলে প্রায় {frees} খালি হবে
attached.info.title = জোড়া ফাইল
attached.info.body = আপনার জোড়া ফাইলগুলো, বড়গুলো আগে। ছাঁটলে ফাইল থেকে যা পড়া হয়েছে তা থাকে, তাই উদ্ধৃতির প্রসঙ্গ থাকে, আর ফাইলটি মুছে যায়। আবার না জোড়া পর্যন্ত নতুন কিছু পড়া যাবে না।
attached.row = ডিস্কে {size} · {quotes}টি উদ্ধৃতির প্রসঙ্গ থাকবে ({kept})
attached.last = শেষ উদ্ধৃতি যোগ হয়েছে {when}
attached.prune = ছাঁটুন
attached.confirm.title = {title}-এর ফাইল ছাঁটবেন?
attached.confirm.body = {name} ({size}) মুছে যাবে। {kept}টি উদ্ধৃতির প্রসঙ্গ থাকবে; {none}টির রাখার মতো কিছু নেই। পরে যোগ করা উদ্ধৃতির প্রসঙ্গ পাবেন না, যতক্ষণ না ফাইল আবার জোড়েন।
attached.confirm.button = ছাঁটুন
attached.done = {title}-এর ফাইল ছাঁটা হয়েছে
context.origin = সূত্র: {name}
context.missing = {name} ফাইলে এটি পাওয়া যায়নি, অথবা একাধিক জায়গায় পাওয়া গেছে, তাই প্রসঙ্গ রাখা হয়নি।
common.source.section.title = সূত্র ফাইল
common.source.replace = ফাইল বদলান
common.source.rescan = আবার পড়ুন
common.source.rescanned.one = আবার পড়া হলো: {n}টি উদ্ধৃতি মিলেছে
common.source.rescanned.other = আবার পড়া হলো: {n}টি উদ্ধৃতি মিলেছে
common.source.kind.subtitle = সাবটাইটেল ফাইল
common.source.kind.epub = ই-বুক
common.source.kind.mobi = Kindle ই-বুক
common.source.kind.pdf = PDF
common.source.kind.text = টেক্সট ফাইল
common.source.kind.lyrics = গানের কথার ফাইল
common.source.where.file = আপলোড করা
common.source.where.mounted = লাইব্রেরি ফোল্ডারে
common.source.where.pruned = ছাঁটা, প্রসঙ্গ রাখা আছে
common.source.where.missing = লাইব্রেরি ফোল্ডারে আর নেই
common.source.context.one = {total}টির মধ্যে {n}টি উদ্ধৃতির প্রসঙ্গ আছে
common.source.context.other = {total}টির মধ্যে {n}টি উদ্ধৃতির প্রসঙ্গ আছে
common.source.found = {folder} ফোল্ডারে একটি ফাইল পাওয়া গেছে
common.source.found.attach = জুড়ুন
common.source.found.refuse = এটি নয়
common.source.scanning = আপনার লাইব্রেরি ফোল্ডার খোঁজা হচ্ছে।
common.source.why.nofolder = কোনো লাইব্রেরি ফোল্ডার ঠিক করা নেই, তাই এই কাজের ফাইল খোঁজার জায়গা নেই।
common.source.why.notscanned = আপনার লাইব্রেরি ফোল্ডারগুলো এখনও খোঁজা হয়নি।
common.source.why.partial = শেষ খোঁজা সম্পূর্ণ হয়নি, তাই এই কাজের ফাইল হয়তো এখনও খোঁজা হয়নি।
common.source.why.nomatch = শেষ খোঁজায় আপনার লাইব্রেরি ফোল্ডারে এই কাজের কোনো ফাইল পাওয়া যায়নি।
common.source.noanswer = সার্ভার সাড়া দেয়নি। হয়তো ব্যস্ত। এক মিনিট পরে আবার চেষ্টা করুন।
common.source.failed = কিছু একটা গোলমাল হয়েছে: {error}
common.source.failed.generic = সার্ভারে কিছু একটা গোলমাল হয়েছে। আবার চেষ্টা করুন।
common.source.retry = আবার চেষ্টা করুন
common.source.found.error = লাইব্রেরি খুঁজে কী পাওয়া গেছে, তা পড়া গেল না। {error}
common.source.to.metadata = সব কাজ আর তাদের ফাইল মেটাডেটা > সূত্র ফাইলে আছে
common.search.clear.aria = খোঁজার ঘর খালি করুন
context.none = এই উদ্ধৃতির কোনো প্রসঙ্গ রাখা নেই।
context.error.load = প্রসঙ্গ আনা গেল না। {why}
context.rule.error = প্রসঙ্গের আকার আনা গেল না। {why}
found.error.scan = খোঁজার অনুরোধে সার্ভার সাড়া দেয়নি। হয়তো ব্যস্ত। এক মিনিট পরে আবার চেষ্টা করুন।
found.error.load = লাইব্রেরি ফোল্ডার পড়া গেল না। {why}
found.last.failed = {folder} ফোল্ডারের শেষ খোঁজ ব্যর্থ হয়েছে: {error}। আবার চেষ্টা করতে খুঁজুন চাপুন।
found.last.interrupted = {folder} ফোল্ডারের শেষ খোঁজ মাঝপথে থেমে গেছে। বাকিটা খুঁজতে খুঁজুন চাপুন।
found.nofolders = কোনো লাইব্রেরি ফোল্ডার যোগ করা নেই, তাই খোঁজার কিছু নেই।
found.to.metadata = মেটাডেটা > সূত্র ফাইলে ফোল্ডার খুঁজুন
found.waiting.one = {n}টি ফাইলের সিদ্ধান্ত বাকি
found.waiting.other = {n}টি ফাইলের সিদ্ধান্ত বাকি
found.running = খোঁজা চলছে: {files}টি ফাইল পড়া হয়েছে, পাওয়া গেছে {found}টি।
found.unclaimed.one = আপনার ফোল্ডারের {n}টি ফাইল কোনো কাজের সঙ্গে মেলেনি।
found.unclaimed.other = আপনার ফোল্ডারের {n}টি ফাইল কোনো কাজের সঙ্গে মেলেনি।
files.found.label = পাওয়া ফাইল
files.found.word = পাওয়া
attached.error.load = জোড়া ফাইলগুলো পড়া গেল না। {why}
files.error.load = সূত্র ফাইলগুলো পড়া গেল না। {why}
files.folders.title = লাইব্রেরি ফোল্ডার
files.folders.info = এই সার্ভারে অ্যাডমিন যে ফোল্ডারগুলো মাউন্ট করেছেন। খুঁজলে সেখানে আপনার কাজের সাবটাইটেল আর ই-বুক খোঁজা হয়। আপনি মেনে না নেওয়া পর্যন্ত কিছুই জোড়া হয় না।
files.folders.none = কোনো লাইব্রেরি ফোল্ডার যোগ করা নেই।
files.folders.checks = যাচাইকরণে পাওয়া ফাইল দেখুন
files.counts = ফাইল আছে {with} · নেই {without}
files.filter.aria = কোন কাজ দেখানো হবে
files.filter.all = সব
files.filter.none = ফাইল নেই
files.filter.has = ফাইল আছে
files.filter.found = ফোল্ডারে পাওয়া
files.empty = মেলে এমন কোনো কাজ নেই।
files.attach.folder = ফোল্ডার থেকে জুড়ুন
files.pick.title = {title}-এর জন্য ফাইল বেছে নিন
files.pick.up = এক ধাপ উপরে
files.pick.empty = এই ফোল্ডারে কোনো কাজের ব্যবহারযোগ্য কিছু নেই।
files.pick.failed = ফোল্ডারটি পড়া গেল না।
files.pick.truncated = শুধু প্রথম কয়েকটি নাম দেখানো হয়েছে; ছোট করতে একটি উপ-ফোল্ডার খুলুন।
files.pick.need-episode = আগে বলুন কোন পর্ব, যেমন s01e04।
files.kind.book = বই
files.kind.film = ফিল্ম
files.kind.show = শো
files.missing.one = {n}টি উদ্ধৃতির কোনো সূত্র ফাইল নেই
files.missing.other = {n}টি উদ্ধৃতির কোনো সূত্র ফাইল নেই
metadata.section.files.label = সূত্র ফাইল
metadata.section.files.info.body = উদ্ধৃতি আছে এমন প্রতিটি কাজ আর যে ফাইল থেকে সেগুলো এসেছে: সাবটাইটেল, ই-বুক বা টেক্সট ফাইল। লাইব্রেরি ফোল্ডার খুঁজুন, বা নিজে ফাইল যোগ করুন।
metadata.help.source-files.term = সূত্র ফাইল
metadata.help.source-files.what = প্রতিটি কাজের উদ্ধৃতি যে ফাইল থেকে এসেছে, যাতে উদ্ধৃতিটি প্রসঙ্গসহ দেখানো যায়।
metadata.help.source-files.more = নিজে ফাইল যোগ করুন, অথবা অ্যাডমিনের মাউন্ট করা লাইব্রেরি ফোল্ডার খুঁজে যা পাওয়া যায় তা জুড়ুন। ছাঁটা ফাইলের প্রসঙ্গ রাখা থাকে।

# ফাইল থেকে সংশোধন — Checks-এর একটি বিভাগ।
corrections.title = ফাইল থেকে সংশোধন
corrections.counts = {n}টি দেখার মতো
corrections.info.title = ফাইল থেকে সংশোধন
corrections.info.body = ফাইলে ছাপা লাইনের সঙ্গে যেখানে আপনার উদ্ধৃতি মেলে না, প্রতিটি দলে এক ধরনের পার্থক্য। ফাইলের শব্দ নিন বা নিজেরটি রাখুন; দুটি উত্তরই মনে রাখা হয়। চাপ না দেওয়া পর্যন্ত কিছু বদলায় না।
corrections.bucket.spacing.title = লাইন ভাঙা ও ফাঁক
corrections.bucket.spacing.note = একই শব্দ, ভিন্ন ফাঁকে।
corrections.bucket.punctuation.title = যতিচিহ্ন ও উদ্ধৃতি চিহ্ন
corrections.bucket.punctuation.note = একই শব্দ; মাঝের চিহ্ন আলাদা।
corrections.bucket.capitalisation.title = বড় হাতের অক্ষর
corrections.bucket.capitalisation.note = একই শব্দ, অন্য অক্ষরের ধরনে।
corrections.bucket.accents.title = উচ্চারণ চিহ্ন
corrections.bucket.accents.note = একই অক্ষর; উচ্চারণ চিহ্ন আলাদা। কোনো ফাইলে তা একেবারেই নাও থাকতে পারে।
corrections.bucket.marks.title = একসঙ্গে একাধিক চিহ্ন
corrections.bucket.marks.note = উচ্চারণ চিহ্ন, অক্ষরের ধরন ও যতিচিহ্ন একসঙ্গে; শব্দ একই।
corrections.bucket.extend.title = আপনার উদ্ধৃতি আগেই থেমেছে
corrections.bucket.extend.note = আপনার উদ্ধৃতির শেষের পরেও লাইনটি চলেছে।
corrections.bucket.trim.title = আপনার উদ্ধৃতি লাইন ছাড়িয়েছে
corrections.bucket.trim.note = আপনার উদ্ধৃতিতে এমন শব্দ আছে যা ফাইলের লাইনে নেই।
corrections.bucket.one-word.title = একটি শব্দ আলাদা
corrections.bucket.one-word.note = শব্দটি চিহ্নিত। নেওয়ার আগে প্রতিটি পড়ুন।
corrections.bucket.few-words.title = দুই বা তিনটি শব্দ আলাদা
corrections.bucket.few-words.note = শব্দগুলি চিহ্নিত। নেওয়ার আগে প্রতিটি পড়ুন।
corrections.bucket.wording.title = শব্দবিন্যাস আলাদা
corrections.bucket.wording.note = বড় পার্থক্য। প্রতিটি পড়ুন।
corrections.take.all = ফাইলেরটি নিন {n}
corrections.keep.all = আমারটি রাখুন {n}
corrections.take.aria = এই উদ্ধৃতির জন্য ফাইলের শব্দ নিন
corrections.take.tip = ফাইলের শব্দ নিন
corrections.keep.aria = এই উদ্ধৃতির জন্য আমার শব্দ রাখুন
corrections.keep.tip = আমার শব্দ রাখুন। এটি আর দেখানো হবে না।
corrections.yours = আপনার
corrections.file.says = ফাইলে আছে
corrections.edited = এই উদ্ধৃতিটি আপনি নিজে বদলেছেন
corrections.wrong.file = : {total}টির মধ্যে {differing}টি উদ্ধৃতি অনেক আলাদা। এটি অন্য কোনো সংস্করণ হতে পারে।
corrections.applied.one = {n}টি উদ্ধৃতিতে ফাইলের শব্দ নেওয়া হয়েছে
corrections.applied.other = {n}টি উদ্ধৃতিতে ফাইলের শব্দ নেওয়া হয়েছে
corrections.skipped.edited.one = আপনার নিজে বদলানো {n}টি আলাদা করে চাপার জন্য রাখা হয়েছে
corrections.skipped.edited.other = আপনার নিজে বদলানো {n}টি আলাদা করে চাপার জন্য রাখা হয়েছে
corrections.stale.one = {n}টি আপনার দেখার পর বদলেছে, তাই ছোঁয়া হয়নি
corrections.stale.other = {n}টি আপনার দেখার পর বদলেছে, তাই ছোঁয়া হয়নি
corrections.skipped.one = {n}টি অন্য দলের ছিল, তাই বাদ গেছে
corrections.skipped.other = {n}টি অন্য দলের ছিল, তাই বাদ গেছে
corrections.duplicates.one = {n}টি ফাইলের শব্দে আগেই আছে, তাই ছোঁয়া হয়নি
corrections.duplicates.other = {n}টি ফাইলের শব্দে আগেই আছে, তাই ছোঁয়া হয়নি
speech.play.aria = জোরে পড়ুন
speech.stop.aria = পড়া থামান
speech.next.aria = পরের অংশ
speech.run.aria = জোরে পড়া হচ্ছে
speech.run.start = জোরে পড়ুন
speech.voice.label = জোরে পড়ার কণ্ঠ
speech.voice.default = ডিভাইসের নিজের কণ্ঠ
speech.voice.none = এই ডিভাইসে এই ভাষার কোনো কণ্ঠ নেই।
`;export{e as default};
