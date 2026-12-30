package httpapi

import (
	"net/http"

	"tippani/internal/buildinfo"
)

// A version handshake for independently-updated clients.
//
// The SPA ships inside the binary, so it is always exactly as new as the server
// and never needed one. An installed Android APK does not: it and the server on
// a NAS update on entirely separate schedules, so sooner or later one is older
// than the other. Without somewhere to ask, the app discovers that as an
// unexplained 404 halfway through saving a capture.
//
// Unauthenticated and cheap, because the app needs it before it holds a token
// — during pairing, and on resume to decide whether to prompt for an update.

// apiRevision increments whenever the API gains something a client can depend
// on, or changes in a way an older client would notice. It is deliberately a
// single integer rather than a version of each route: a client only ever needs
// "is this server new enough for me".
//
// 1 — device tokens, pairing, list paging, capture noted_at/source, duplicate
//
//	409s carrying the existing row, and the shared quote shape (dialogues
//	gained colour, so both kinds serialise the same fields).
//
// 2 — the bin: every content delete answers with a `trash_id`, and /trash lists,
//
//	reads, restores and empties. Plus the fifth bulk endpoint (/quotes/bulk) and
//	colour on all three quote bulk bodies.
//
// 3 — what a selection can do. Quotes gained `sticker_id` and `review` on their
//
//	bulk bodies; works gained `review`, bulk delete (one bin entry for the whole
//	selection, quotes and all), bulk shelf state, and POST /metadata/fill, which
//	writes only the fields that were empty. Every list response carries
//	`review_excluded`.
//
// 4 — a book has three credits. `translator` and `editor` on the single-book
//
//	shape (create, read, update) and in the Markdown frontmatter, and both are
//	`people` kinds, so they take portraits, bios, links, renames and the orphan
//	sweep exactly as an author does. Absent from the LIST row on purpose: the
//	Library tile shows one credit and always has.
//
// 5 — a standalone quote knows what kind it is. `category` (proverb · speech ·
//
//	other), `language` and `translation` on the quote shape and on its LIST
//	row, `?category=` and `?language=` filters, and both carried through the
//	Markdown round trip. Present on the list row, unlike the book credits
//	above: the category IS the board, so a client cannot draw the board
//	without it. Plus `GET`/`POST /quotes/starters` — ten curated proverbs per
//	language, written only when asked, because a proverb is content and
//	seeding content nobody chose is the app writing in their collection.
//
// 6 — the review loop asks more than one kind of question. A card's `direction`
//
//	is drawn from a per-kind table rather than from a two-way toggle, and the
//	first new entry is `flip`: the quote on one side, its source on the other,
//	graded by the reader. A flip card carries NO options, which is how a client
//	recognises it without knowing the name — and is what lets a client that
//	has never heard of a later direction still render it as something a person
//	can answer instead of as an empty multiple choice.
//
//	This also fixes a deck that served nothing: a question that could not be
//	built used to drop its card while the badge went on counting it, so a
//	library with one work in it showed cards due and served none.
//
// 7 — the rest of that table, and three smaller surfaces.
//
//	`cloze` masks a phrase out of the quote and asks for it back. The card
//	carries the masked text and NO answer, because unlike an option index a
//	cloze answer IS the words being recalled — so POST /review/answer takes an
//	`attempt`, grades it on the server, and IGNORES the client's `result`. The
//	reply carries the graded `result` and the `answer` itself.
//
//	`speaker` asks who said a film or show line, and its options are ACTORS
//	drawn from that film's own stored cast.
//
//	GET /review/practice takes `book`, `movie`, `tag`, `color` and `person` —
//	a themed round. GET /review/daily deliberately does not: that deck is the
//	schedule, and filtering it would leave the cards actually due unasked.
//
//	Outside the review loop: `?id=` on /annotations, /dialogues and /quotes
//	returns one row (a client that can edit a quote from a card needs full
//	state before it can PUT full state), and /fonts uploads, lists, serves and
//	deletes a reader's own type.
//
// 8 — every quote can say what it means. `translation` moves from the standalone
//
//	quote, which has had it since revision 5, onto the book highlight and the
//	screen line as well: on all three create/read/update shapes, on all three
//	LIST rows, in all three Markdown round trips, and indexed for search
//	alongside the words it translates.
//
//	THIS ONE MATTERS TO AN OLD CLIENT MORE THAN THE REST OF THE LIST, and the
//	reason is that every PUT here is full-state. A client built against
//	revision 7 that saves a highlight sends no `translation` and therefore
//	CLEARS one somebody typed — the same hazard revision 5 introduced on the
//	third kind, now reachable on the two kinds most libraries are made of. The
//	feature string is how such a client can know to leave those quotes alone
//	rather than probing a response shape for a field it has never heard of.
//
// 9 — a device knows which device it is. `GET /auth/devices`, asked with a device
//
//	token, marks that device's own row `current: true`, so the Android app can show
//	"this phone" and refuse to revoke itself by mistake. A browser session marks
//	none. Nothing an older client reads changed.
//
// 10 — an anthology reads like a book. A landscape `poster_path` (POST/DELETE
//
//	/anthologies/{id}/poster) and a `description` the reader writes, apart from the
//	introduction (the optional `description` of PUT /anthologies/{id}/front, which a
//	request that omits it leaves alone). The LIST rows carry `cover_path`,
//	`poster_path` and `description` too, which they did not before: the list could
//	not draw a picture it was never told about. An older client reads the new names
//	as absent, so nothing it did before changes.
//
// Revision 11: the create routes a queuing client uses (anthologies, their sections
// and entries, annotations, dialogues, quotes) honour an `Idempotency-Key` header, so
// a write sent twice is made once (ADR-0933), and a quote's `source` may be `voice`
// (ADR-0932). An older server ignores the header, so a client may send it always.
//
// Revision 12: what one anthology entry shows and says (ADR-0934). The entries of
// GET /anthologies/{id} carry `translation`, `tags`, `context_before`, `context_after`,
// `fields` (the entry's own show/hide choices), `edits` and `originals`; the anthology's
// `fields` gains `note`, `translation`, `language`, `tags` and `context`; and
// PUT /anthologies/{id}/entries/{kind}/{item}/display sets an entry's `fields` and
// `edits` without touching the quote. An older client reads the new names as absent.
//
// Revision 13: a book's audiobook has its own shelf state (ADR-0936). Book JSON carries
// `audio_status` and `audio_progress` (list rows and detail), every read carries `format`
// (`text` or `audio`), PUT /books/{id}/status takes `format`, and POST /books/{id}/reads
// and PUT /reads/{id} take `format`. Existing data is the text form. An older client reads
// the new names as absent and sends no format, which means text.
//
// Revision 14: the server handles the reader's Audiobookshelf itself (ADR-0937). GET, PUT and DELETE /integrations/abs,
// GET and PUT /integrations/abs/libraries and POST /integrations/abs/sync; a job of kind abs.sync, which also runs every
// fifteen minutes for a connected reader. Nothing an older client reads changed.
//
// Revision 15: the gateway to the reader's Audiobookshelf (ADR-0938). ANY /integrations/abs/api/{path...} passes one allowed
// ABS call (browse, playback sessions, bookmarks, progress) and GET /integrations/abs/token gives a short-lived access token
// for the audio, downloads and covers, which stay direct. Nothing an older client reads changed.
//
// Revision 16: the speech models a phone runs itself are delivered by this server (ADR-0941). GET /models/speech lists them with
// their state (absent, fetching, ready, failed), GET /models/speech/{id}/files/{name} serves a ready file with Range and an ETag
// that is its sha256, and an admin fetches a model once from Hugging Face with POST /admin/models/speech/{id}/fetch (a job of kind
// models.fetch) or removes it with DELETE /admin/models/speech/{id}. The server never transcribes. Nothing an older client reads
// changed.
//
// Revision 17: a book highlight keeps where in the audiobook it was said (ADR-0943). Annotation create, update, list, detail and
// search hits carry an `audio` object (`start`, `end`, `item_id`, `chapter`, `end_chapter`); the Markdown export writes it as
// `audio_*` keys. A request that omits `audio` LEAVES the stored position alone, unlike the other full-state fields (see revisions
// 5, 7 and 8), and `{"clear": true}` removes it. Nothing an older client reads changed.
//
// Revision 18: a staged quote's words can be edited, one row at a time. PATCH
// /import/staged/quotes/{id} takes `quote`, `note` and `translation` (any of them, none
// required), moves the row's dedupe hash with the text, and answers 409 when the new
// words equal another waiting quote's in the same work. The bulk door still never takes
// words. Feature `staged-text-edit`. An older server answers 404 to the route, and a
// client reads that as "not offered".
//
// 19: POST /translate {text, from, to} answers {text, cached}; GET/PUT /admin/translate carries the admin's switch.
// Feature `translate` is advertised only while an engine is installed AND switched on, so it is not in apiFeatures.
//
// 20: GET /sync/changes?since=<cursor>&limit=N answers what changed for the reader since a cursor: the changed rows of
// books, movies, annotations, dialogues, quotes (`utterances`) and boards in their list endpoints' own shapes, the ids
// deleted since, `next`, `more`, and `reset` when the cursor can no longer be honoured (ADR-0950). Advertised twice: the
// feature string `incremental-sync`, as every capability is, and `incremental_sync`, the protocol's own version number
// (1), so a later change to the feed's shape can be told apart without a second feature name. The list endpoints are
// unchanged.
//
// 21: the server handles the reader's Grimmory itself (ADR-0955), built on the Audiobookshelf integration's shape. GET, PUT and
// DELETE /integrations/grimmory, GET and PUT /integrations/grimmory/libraries and POST /integrations/grimmory/sync; a job of
// kind grimmory.sync. Book JSON (the list row, so also GET /sync/changes, and the detail) gains `formats`, an array of
// {format, extension, source} naming the file types the book is held in (empty for a book no source holds a file of), and the
// feed carries a book again when they change. Feature `grimmory-sync`. An older client reads the new name as absent. READ ONLY
// in this revision: nothing is written to Grimmory, and its rating and read status are kept, applied to nothing (revision 22
// changes that).
//
// 22: the reader's own ratings, and Grimmory's reading state and ratings carried both ways (ADR-0956, ADR-0957). Book JSON (the
// list row, so also GET /sync/changes, and the detail) gains `ratings`: {book, audio}, each {own: 0..10 | null, inherited:
// {value: 1..10, source: "grimmory"} | null}, in half stars; an inherited value is shown only where own is null and is never
// copied into it. PUT /books/{id}/ratings {book?, audio?} writes the own ratings (an absent key keeps, null or 0 clears, a
// value outside 0..10 is a 400). PATCH /integrations/grimmory {rating_scale?: 0|5|10, push?: bool} sets how many stars
// Grimmory's own rating counts to and whether Tippani sends to it, and GET /integrations/grimmory gains rating_scale,
// rating_words, push and push_words. A sync takes Grimmory's read status onto the shelf, and sends the shelf's status and the
// own book rating back only while push is on (and, for a rating, rating_scale is set). Feature `ratings`. An older client
// reads the new names as absent.
//
// 23: provider ratings (ADR-0963). Book JSON (the list row, so also GET /sync/changes, and the detail) gains `provider_ratings`,
// an array of {provider, value, scale, count, source}: what the sites a source looks the book up on rate it (goodreads,
// hardcover, amazon, audible, applebooks out of 5; douban, lubimyczytac, ranobedb out of 10), `count` how many ratings the
// value is the mean of (0 when not said), `source` who told Tippani (`grimmory`); empty for a book with none, and the feed
// carries a book again when they change. They are the provider's opinion and are never the reader's own rating or inherited as
// it (this revises revision 22, where Grimmory's public rating was inherited until the scale was said: now nothing is inherited
// until the reader says the scale, and then only their own Grimmory rating). Feature `provider-ratings`. An older client reads
// the new name as absent.
//
// 24: the database login (ADR-0964): Grimmory's own database can be read with a read-only login Tippani makes for itself. GET
// /integrations/grimmory gains db_state (not_set_up, ready or failed), db_words, db_host, db_port, db_name and db_user (never a
// password); PUT /integrations/grimmory/database {host, port?, name?, admin_user, admin_password} makes the user with an
// administrator login given once and not kept; DELETE /integrations/grimmory/database {admin_user?, admin_password?} stops using
// it, dropping the user when the login is given again; a disconnect's answer carries db_words saying what became of the user.
// Feature `grimmory-database`.
//
// 25: a book's file from Grimmory (ADR-0968). GET /books/{id}/grimmory-file?format=EPUB answers {url, access_token, expires_at?,
// format, extension, size_kb}: the phone GETs the url with `Authorization: Bearer <access_token>`, so the bytes go from Grimmory
// to the phone and not through this server. The format must be one the book has (the `formats` of its row, not the audiobook,
// which is Audiobookshelf's way): 404 for a file the book lacks, a book that is not the reader's or is not held in Grimmory,
// 400 with no format, 409 when Grimmory is not connected or needs signing in again. Feature `grimmory-files`.
//
// 26: fonts the reader uploads are synced between the app and the server (ADR-0969). GET /fonts answers {fonts:[{id, family, style,
// weight, format, size, sha256, created_at, name, token}]} ordered by family, weight, style; POST /fonts (multipart `file`, optional
// `family`, `style`, `weight`) stores one and answers 201 with that object, and a second upload of the same family, style and weight
// REPLACES the first and keeps its id; GET /fonts/{id}/file serves the bytes with an ETag (the sha256) and answers If-None-Match with
// 304; DELETE /fonts/{id} answers 204. Another reader's id is 404. Feature `fonts`.
//
// 27: what the app's ebook reader keeps is synced (ADR-0970). GET /saved-words[?language=] answers {saved_words:[{id, language, word,
// note, entry, work_id, created_at, updated_at}]} newest first; POST /saved-words (language, word, optional note, entry as JSON text,
// work_id) is an upsert by language and lower-cased word, 201 new and 200 existing; PATCH /saved-words/{id} sets the note;
// DELETE answers 204. GET /bookmarks[?work_id=] answers {bookmarks:[{id, work_id, location, label, pin, excerpt, chapter, fraction,
// created_at}]}; POST /bookmarks is an upsert by work_id and location (201 or 200); PATCH /bookmarks/{id} sets label and pin; DELETE
// answers 204. GET /reading-progress/{work_id}[?format=] answers {work_id, format, location, fraction, device, updated_at} or 404;
// PUT /reading-progress/{work_id} (format, location, fraction, device, optional updated_at) keeps the row only when newer than the one
// held and answers 200 with the winner. A work in a body that is not the reader's is 400; another reader's row or work is 404.
// Features `saved-words`, `bookmarks`, `reading-progress`.
//
// 28: a wiki lookup for the reader (ADR-0971). GET /lookup/wiki?q=&lang=&work_id= answers 200 {wikipedia: {title, extract, url,
// image} | null, fandom: {wiki, title, extract, url, image} | null}. q is trimmed, empty or over 200 characters is 400; lang
// defaults to en and must be a language code (400); work_id is a movie, show or game of the reader's and selects that work's Fandom
// wiki (another reader's is 404; without one, fandom is null). A wiki that does not answer, or offline mode, is null for that side,
// never a 5xx. Feature `wiki-lookup`.
//
// 29: a KOReader's shelf and setup (ADR-0972). The reader's side: GET /koreader/devices answers {devices:[{id, name, created_at,
// last_seen_at, progress_at, notes_at, shelf_count}]}; GET /koreader/devices/{id}/shelf answers {device:{id, name}, books:[{book_id,
// title, authors, format, filename, size, md5, added_at, available}]}; PUT and DELETE /koreader/devices/{id}/shelf/{book} put a book on
// the shelf (409 when it has no ebook in a library folder) or take it off, both idempotent; GET /koreader/setup answers {server_address,
// api_base, devices, steps:{paired, connected, progress_sent, notes_sent}} and POST /koreader/setup the same with {code, expires_at}
// (201). A device or book that is not the reader's is 404. The device's side, under /koreader/v1/ with its own credential: GET shelf
// answers {books:[{id, title, authors, format, size, md5, filename}]}; GET books/{id}/file streams the file with Range, with the
// partial MD5 in X-Tippani-MD5; GET books/{doc}/annotations?since= answers {book:{id, title, authors}, annotations:[{id, text, note,
// chapter, color, datetime, updated_at}], next_since, more}. GET books/{doc}/progress gains book_id. Features `koreader-shelf`,
// `koreader-setup`.
//
// 30: an OPDS 1.2 catalogue at /opds/, outside /api (ADR-0973): feeds for this device's shelf, all books, authors, series and search
// (?q=, with an OpenSearch description at /opds/opensearch.xml), a book's file at /opds/books/{id}/file (with Range) and its cover at
// /opds/books/{id}/cover. HTTP basic auth, the password a KOReader-scope credential (the username is ignored); the app's credential is
// refused. Read-only and per reader; another reader's book is 404. Feature `opds`.
// 31: the kosync protocol at /kosync/ (users/auth, syncs/progress), ADR-0975. Feature `kosync`.
//
// 32: a book's details sent to Grimmory (ADR-0978). PATCH /integrations/grimmory takes {push_metadata?: bool} beside push, and GET
// /integrations/grimmory answers push_metadata. Book JSON (the list row, so also GET /sync/changes, and the detail) gains
// `grimmory_limited`: an array of {field, why}, empty and never null, naming each field whose copy in Grimmory is only the
// nearest form Grimmory can hold while Tippani keeps the true value. `field` is one of title, subtitle, publisher, description,
// series, series_index, isbn, pages, genres, published_year; `why` is range (outside what Grimmory's column holds: a BCE year is
// held as 1000-01-01), length (cut to the column's size), circa (Grimmory has no "about"), precision (a series number with more
// digits than Grimmory keeps) or server (Grimmory answered with a value other than the one sent). The server draws no conclusion
// from it for the client: it is for an info dot beside the field. Read-only. Feature `grimmory-limits`. An older client reads
// the new name as absent.
//
// 33: `min_app_version` on GET /capabilities itself (ADR-0979): the lowest Tippani Android app version this server still
// serves, as a dotted version string the app can compare with its own and print. No feature string: the field's presence is
// the signal, and an older server's answer simply lacks it, which an app reads as "no minimum".
//
// 34: GET /admin/metadata-keys/values (ADR-0991): an admin's signed-in client reads the supplier keys themselves, to look
// things up on its own. It answers {tmdb_key, tvdb_key, tvdb_pin, google_books_key, amazon_cookie, amazon_domain,
// igdb_client_id, igdb_secret, google_scrape, default:{tmdb_key, tvdb_key, igdb_client_id, igdb_secret}}, every field always
// present and "" where there is nothing: the top fields are what is saved, `default` what the server falls back to. 403 for a
// reader who is not an admin. Writing stays with PUT /admin/metadata-keys. Feature `metadata-key-values`.
//
// 35: which person is meant, where several share a name (ADR-0995). GET /people/choices lists the questions waiting as
// {choices, count}; GET /people/choices/{id} reads one with its options; POST /people/choices/{id}/answer takes exactly one of
// {option}, {none:true} or {link}; POST /people/id/{id}/choices asks the suppliers afresh. A by-name lookup that stops at a
// question says so as `choice: {id, state, options}` on POST /people/portrait, /people/lookup, /people/id/{id}/fetch and
// /people/id/{id}/signature/fetch, on GET /people/id/{id}, and on a re-verify item whose status is `choose`; the people job
// counts them as `choose`. Feature `person-choices`. An older client sees a lookup that found nothing.
//
// 36: a standalone quote is moved onto a work (ADR-0996). POST /quotes/{id}/attach takes exactly one of {book_id} or
// {movie_id} (a film, a show or a game), honours Idempotency-Key, and answers {kind, id, work, annotation|dialogue}; 409
// {error, work, existing} where the work already holds the line, which changes nothing. Feature `quote-attach`. A client
// hides the action on a server without it.
const apiRevision = 36

// syncProtocol is the version of GET /sync/changes's contract (ADR-0950), sent as
// `incremental_sync`. It rises only when the feed changes in a way a client built
// against the previous number would misread; a new field it can ignore does not.
const syncProtocol = 1

// apiFeatures names what this server can do, so a client can light up or hide a
// screen instead of probing for a 404. Names are stable once published: an old
// app will keep looking for the string it was built against.
var apiFeatures = []string{
	"device-tokens",     // Authorization: Bearer <device token>
	"device-pairing",    // POST /auth/devices/pair + /claim
	"list-paging",       // limit/offset on books, movies, annotations, dialogues
	"capture-noted-at",  // noted_at and source accepted on create
	"conflict-existing", // duplicate-create 409s carry the existing row
	"quote-parity",      // annotations and dialogues share one shape; dialogues have colour
	// A client that knows this string can offer its own Undo: every content delete
	// answers with the bin entry it wrote, and POST /trash/{id}/restore puts it back.
	// Without it, a delete is final as far as that client knows.
	"trash-bin", // GET/DELETE /trash, POST /trash/{id}/restore, trash_id on deletes
	// Standalone quotes gained the bulk endpoint the other two kinds already had, and
	// all three accept `color`.
	"bulk-quotes", // POST /quotes/bulk
	"bulk-colour", // `color` on the annotation/dialogue/quote bulk bodies
	// What a selection of works can do. Named separately from the quote bulk
	// features because a client can perfectly well offer one board's selection and
	// not the other's — the Library and the Quotes screen are different screens.
	"bulk-works", // POST /books|movies/bulk/delete and /bulk/status
	// A review card can be a flip card: no options, reveal, self-grade. A client
	// that knows this string can render one; a client that does not will meet a
	// card with an empty `options` array, which is why "no options means flip" is
	// the rule rather than a direction allowlist.
	"review-directions", // `direction` drawn from a per-kind table; `flip` is the first addition
	// Stop the quiz asking about something without deleting it: `review` on all five
	// bulk bodies, and `review_excluded` on every list row.
	//
	// Since 1.14.2 a CHILD row also reports its parent work's flag as the shared
	// `work_review_excluded`, and all five search hit shapes carry
	// `review_excluded`. Additive, and no revision bump: a client
	// that does not know the names reads them as absent, which is false, which is
	// exactly the behaviour it had before. Named here rather than as a second
	// feature string because it is the same capability finally reported in full —
	// the deck has excluded a child of an excluded work since 0033, and the row
	// simply never said so.
	"review-exclusion",
	// Fetch only what is MISSING from a selection's metadata and touch nothing that
	// is already there — the unattended half of re-verify.
	"metadata-fill", // POST /metadata/fill
	// A selection can be sealed or unsealed at once. 0 clears.
	"bulk-sticker", // `sticker_id` on the three quote bulk bodies
	// The release history, served from the binary rather than from GitHub. A client
	// that knows this string can show what changed without a network.
	"changelog", // GET /changelog
	// The other two people a book is by. Named as one feature rather than two
	// because they arrived together and no client would sensibly support one:
	// `translator`/`editor` on the book shape, and both accepted wherever a person
	// kind is (people, portraits, rename, lookup).
	"book-credits",
	// A standalone quote's category, language and translation — and therefore the
	// three boards. One feature name for the three fields because they are one
	// idea and no client would support the category without the language: a
	// Proverbs board with no way to say which language is the board 0035 exists to
	// replace.
	"quote-categories", // category/language/translation + ?category=/?language=
	// Ten curated proverbs per language, written only when asked for. Named
	// separately from quote-categories because it is genuinely optional: a client
	// can show the three boards perfectly well and never offer to fill one.
	"proverb-starters", // GET/POST /quotes/starters
	// Fill in the blank. NAMED SEPARATELY from review-directions, unlike `flip`,
	// and the difference is the reason for the rule: a flip card needs nothing of
	// the client but a reveal button, so an old client meets it as a card with no
	// options and copes. A cloze card needs the client to send an `attempt` and to
	// understand that the server, not it, decides the grade — a client that
	// rendered one without knowing this string would show a masked quote, four
	// missing options and no way to answer.
	"review-cloze", // `cloze` direction; `attempt` on /review/answer, `answer` in the reply
	// Who said this — options are actors, out of the film's own cast.
	"review-speaker", // `speaker` direction on screen cards
	// Quiz me on this book, tag, colour or person. PRACTICE ONLY, and a client
	// should not offer it over the daily deck: that deck is the schedule.
	"review-themes", // book/movie/tag/color/person on GET /review/practice
	// One quote by id, on all three lists. What a client needs before it can edit
	// a quote it only has a review card for, since every one of those PUTs is
	// full-state.
	"quote-by-id", // ?id= on /annotations, /dialogues, /quotes
	// Bring your own type. The server stores the bytes and never parses them.
	"user-fonts", // GET/POST /fonts, GET /fonts/{id}/file, DELETE /fonts/{id}
	// What the line SAYS, on every kind of quote rather than only the standalone
	// one. NAMED SEPARATELY FROM quote-categories, though that string already
	// covers the same column on the third kind, because the names are stable once
	// published and a client that supports one kind's translation has not thereby
	// been taught the other two — and because a full-state PUT from a client that
	// has not heard of this one silently clears the field. See revision 8.
	"quote-translation",       // `translation` on /annotations and /dialogues too
	"device-current",          // GET /auth/devices marks the caller's own device `current`
	"anthology-entry-display", // an anthology entry shows and says its own parts: PUT /anthologies/{id}/entries/{kind}/{item}/display
	"anthology-poster",        // poster_path and description on an anthology; POST/DELETE /anthologies/{id}/poster
	"idempotency-key",         // a repeated Idempotency-Key on a create route answers the first answer and changes nothing
	"voice-source",            // a quote's source may be "voice"
	"audiobook-state",         // a book's audio_status / audio_progress, and a `format` on reads and on PUT /books/{id}/status
	"abs-integration",         // /integrations/abs: connect, libraries, sync now; the server mirrors and syncs Audiobookshelf itself
	"abs-gateway",             // /integrations/abs/api/... passes browse, session, bookmark and progress calls; /integrations/abs/token
	"speech-models",           // GET /models/speech and /models/speech/{id}/files/{name}; admin POST .../fetch and DELETE
	"quote-audio-time",        // an annotation's `audio` object: start/end seconds, chapter, end_chapter, item_id; absent leaves it alone
	"staged-text-edit",        // PATCH /import/staged/quotes/{id} changes one staged quote's quote, note and translation
	"incremental-sync",        // GET /sync/changes: changed rows, deleted ids and a cursor (ADR-0950); see incremental_sync
	"cover-thumbnails",        // GET /covers/{file}?w=N: a picture at most 120, 240 or 480 px wide (N rounded up), else the original (ADR-0951)
	"grimmory-sync",           // /integrations/grimmory: connect, libraries, sync now; the server mirrors Grimmory and records each book's file types (ADR-0955)
	"grimmory-database",       // /integrations/grimmory/database: a read-only database login Tippani makes for itself, so a sync reads Grimmory's own database (ADR-0964)
	"grimmory-files",          // /books/{id}/grimmory-file: where to fetch one of a book's files from, and with what token (ADR-0968)
	"saved-words",             // /saved-words: the words the reader saved from the dictionary, with their notes and entries (ADR-0970)
	"bookmarks",               // /bookmarks: pages the reader marked in a book, by location (ADR-0970)
	"reading-progress",        // /reading-progress/{work_id}: where the reader is in each file of a work, newest stamp wins (ADR-0970)
	"fonts",                   // /fonts: the reader's uploaded typefaces by family, style and weight; the same list on the server and the phone (ADR-0969)
	"wiki-lookup",             // GET /lookup/wiki: what a phrase means on Wikipedia and on a work's own Fandom wiki (ADR-0971)
	"ratings",                 // the reader's own book and audiobook ratings in half stars, with the source's inherited where there is none (ADR-0956)
	"provider-ratings",        // a book's ratings by the sites a source looks it up on, beside and never instead of the reader's own (ADR-0963)
	"koreader-device-api",     // /koreader/v1/: a KOReader's own credential (pairing scope "koreader"), a book's furthest place, its notes into the queue (ADR-0953)
	"koreader-shelf",          // /koreader/devices/{id}/shelf/{book}, and /koreader/v1/shelf, books/{id}/file and books/{doc}/annotations: a device's shelf, its books and its notes down (ADR-0972)
	"koreader-setup",          // /koreader/setup: the pairing code, the address and what Tippani has heard from the device (ADR-0972)
	"kosync",                  // /kosync/: the kosync protocol over a book's one place, basic auth with a KOReader-scope credential, for Readest (ADR-0975)
	"opds",                    // /opds/: an OPDS 1.2 catalogue of the reader's ebooks, basic auth with a KOReader-scope credential (ADR-0973)
	"grimmory-limits",         // grimmory_limited on a book: the fields Grimmory holds only in a nearest form, for an info dot (ADR-0978)
	"metadata-key-values",     // GET /admin/metadata-keys/values: an admin's client reads the supplier keys to look things up itself (ADR-0991)
	"person-choices",          // /people/choices: a name several people share is asked about instead of guessed (ADR-0995)
	"quote-attach",            // POST /quotes/{id}/attach: a standalone quote moves onto a book, film, show or game (ADR-0996)
}

// minClientRevision is the oldest client API revision this server still serves
// correctly. Nothing has been removed yet, so every client is welcome; when a
// breaking change does land, this rises and the app can say so plainly instead
// of failing mid-save.
const minClientRevision = 1

// minAppVersion is the lowest Tippani Android app version this server still
// serves, sent as `min_app_version` (ADR-0979). It says the same thing as
// minClientRevision in the words a reader can act on: the app knows its own
// version and can print "Update the app to 0.2.0 or newer", where a revision
// number means nothing to anyone holding the phone.
//
// 0.2.0 because that is the first app release that asked GET /capabilities at
// all (its changelog: "The app opens, asks your Tippani server what it is") and
// so the first that speaks this API; minClientRevision is still 1, so every app
// since is served. It rises in the same commit as minClientRevision, to the
// first app release built for the new floor, and never on its own.
const minAppVersion = "0.2.0"

func (s *Server) handleCapabilities(w http.ResponseWriter, r *http.Request) {
	features := apiFeatures
	if s.translateOn() {
		features = append(append([]string{}, apiFeatures...), "translate")
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version":             buildinfo.Version,
		"api_revision":        apiRevision,
		"min_client_revision": minClientRevision,
		"min_app_version":     minAppVersion,
		"features":            features,
		"incremental_sync":    syncProtocol,
	})
}
