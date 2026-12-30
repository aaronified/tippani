// Package httpapi wires routes, sessions, CSRF, and security headers (PLAN §2, §7).
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"

	"tippani/internal/abs"
	"tippani/internal/auth"
	"tippani/internal/grimmory"
	"tippani/internal/grimmory/gdb"
	"tippani/internal/i18n"
	"tippani/internal/jobs"
	"tippani/internal/metadata"
	"tippani/internal/olog"
	"tippani/internal/outbound"
	"tippani/internal/speechmodels"
	"tippani/internal/store"
	"tippani/internal/translate"
	"tippani/internal/updater"
)

type Server struct {
	// mountKey signs the candidates a library scan offers, so a client hands back a token
	// the server issued and never a path it chose (mounts.go). Random per process.
	mountKey     []byte
	mountKeyOnce sync.Once

	// settingsSearch is the in-memory index the settings search reads (settings_search.go).
	settingsSearch settingsSearch

	// contextFill and contextTried are the catch-up of quotes added since a file was
	// attached (source_context_fill.go): one fill at a time, and what each source was
	// last asked to place, so a quote no file holds is not looked for on every load.
	contextFill  sync.Mutex
	contextTried sync.Map // work_sources.id -> fingerprint of the quotes last tried

	Store        *store.Store
	Sessions     auth.Sessions
	CookieSecure bool // set true when your reverse proxy terminates TLS
	TrustedProxy bool // read client IP from X-Forwarded-For (only behind your own proxy)
	SeedNewUsers bool // seed the starter tag/sticker vocabulary on user creation (v3); off in tests
	Static       fs.FS
	DataDir      string         // covers/posters live in <DataDir>/MediaCover (PLAN §6)
	TMDB         *metadata.TMDB // Key = env-provided key; resolveTMDB falls through to settings/built-in
	TMDBBuiltin  string         // built-in app key, the last fallback before 503 (defaultTMDBKey in cmd/tippani)
	TVDBBuiltin  string         // ditto for TheTVDB, the default film/show source (defaultTVDBKey)
	TVDB         *metadata.TVDB // Key = env-provided TheTVDB key; resolveTVDB falls through to settings (no built-in)
	// IGDB is the games supplier (0040). Unlike the others it needs a PAIR of
	// credentials — a Twitch client id and secret — so resolveIGDB treats them
	// as one setting that is either complete or absent.
	IGDB *metadata.IGDB

	// Devices holds the bearer credentials native clients carry (the Android app
	// under mobile/). Separate from Sessions on purpose — see auth.DeviceTokens.
	Devices auth.DeviceTokens

	// syncRetention is how long GET /sync/changes keeps a deletion it has not been
	// asked about (ADR-0950); zero is the 90-day default. A field rather than a
	// constant so a test can age a tombstone without a clock.
	syncRetention time.Duration

	loginLimiter *auth.KeyedLimiter

	// OIDC is the operator's single sign-on provider; nil or unconfigured means
	// the button is not offered. The two flags are what an unknown identity may
	// do — see oidc_handlers.go for why both default off.
	OIDC               *auth.OIDC
	OIDCAutoCreate     bool
	OIDCLinkByUsername bool
	oidc               oidcState

	// FwdAuth is sign-in by the reverse proxy's header (forward_auth.go); nil is off, the default.
	FwdAuth *ForwardAuth

	// PushoverToken is the operator's Pushover application token, used for any
	// reader who has not brought their own. PushoverAPI is the endpoint, a seam
	// for tests. See notify.go.
	PushoverToken string
	PushoverAPI   string

	// pairingLimiter throttles the one unauthenticated route that hands out a
	// credential (POST /auth/devices/claim), on the same reasoning as the login
	// limiter: a short pairing code is only unguessable while guessing is slow.
	pairingLimiter *auth.KeyedLimiter

	// pairingCodes are the outstanding device-pairing codes, code -> owner and
	// expiry. In memory by design (see pairing_handlers.go): they live minutes,
	// so a restart costs one extra tap and the schema stays clean.
	pairingMu    sync.Mutex
	pairingCodes map[string]pairingCode

	// Outbound-call seams: production implementations set in New, stubbed in
	// tests (same idea as metadata's TMDB.BaseURL).
	fetchImage     func(ctx context.Context, rawURL, destDir string) (string, error)
	fetchUserImage func(ctx context.Context, rawURL, destDir string) (string, error) // user-typed URL: no host allowlist
	searchBooks    func(ctx context.Context, isbn, title, author, googleKey string) ([]metadata.BookCandidate, error)
	googleVolume   func(ctx context.Context, id, key string) (*metadata.BookCandidate, error)    // re-verify by pinned google_id
	googleISBN     func(ctx context.Context, isbn, key string) ([]metadata.BookCandidate, error) // the date sweep, by ISBN
	datePause      time.Duration                                                                 // the date sweep's wait between requests
	authorLinks    func(ctx context.Context, name string) (map[string]string, error)
	actorLinks     func(ctx context.Context, t *metadata.TMDB, name string) (map[string]string, error)
	resolveAuthor  func(ctx context.Context, name string, bookTitles []string) (metadata.AuthorResolution, error)
	resolveFigure  func(ctx context.Context, name string) (metadata.AuthorResolution, error) // a speaker, by name
	// findPeople answers everybody a role's suppliers know by a name, and
	// personByRef one of them by id: what a question about a person is made of
	// (ADR-0995).
	findPeople  func(ctx context.Context, kind, name string, src metadata.PersonSources) ([]metadata.PersonOption, error)
	personByRef func(ctx context.Context, kind string, ref metadata.PersonRef, src metadata.PersonSources) (*metadata.PersonOption, error)

	// booksLookup remembers the most recent POST /books/lookup outcome for
	// GET /metadata/status; nil = never tried. In-memory by design (§10).
	//
	// IT IS THE OLDER SPELLING OF THE SAME FACT. `lookups` below records books
	// too, and everything else besides; this field survives because the payload
	// key `books_lookup` has a shape the card and a dozen fixtures already read,
	// and rewriting them buys the reader nothing. Both are written from one call
	// (recordBooksLookup), so there is no second place for the fact to drift.
	booksLookup atomic.Pointer[lookupOutcome]

	// lookups remembers what EVERY metadata source last did — the film and game
	// lookups, and each rung of the picture ladder — so the Metadata sources card
	// can report a fault rather than the two it happened to know about. See
	// metadata_faults.go for why a run of empty answers is a fault and one is not.
	lookups lookupRegistry

	// Update-check seams (Settings → Updates, admin): the GitHub API base and a
	// factory for the Docker-socket client, both stubbed in tests.
	GitHubAPI string
	newDocker func() UpdateDocker

	// One-shot quote-image downloads (share_handlers.go): token → staged PNG,
	// lazily initialized under the lock.
	shareMu     sync.Mutex
	shareImages map[string]shareEntry

	// backupMu serializes backup/restore (backup_handlers.go) — concurrent runs
	// would race on the backups dir and the swap. TryLock → 409 when busy.
	backupMu sync.Mutex
	// running is every request running now, so a hung one is named in the log;
	// healthFailed counts consecutive failed health checks, so the first green
	// after them says so. Both work as zero values (inflight.go, health.go).
	running      flightTable
	healthFailed atomic.Int64
	// safety records the admin who just downloaded a fresh backup on the way to a
	// restore or a reset; both refuse without it (handleSafetyDownload sets it).
	// safetyCopies are the copies sealed and waiting for that download, by token
	// (safety_copy.go).
	safety       safetyNote
	safetyCopies safetyCopies

	// updateMu serializes POST /admin/update/apply (update_handlers.go). Two
	// concurrent applies launch two one-shot recreaters at the same container.
	updateMu sync.Mutex

	// locales caches the parsed contents of <DataDir>/Locales, re-read when a file
	// there changes. Not a sync.Once like internal/changelog's: those bytes are
	// embedded and cannot move, these are edited under a running server and design
	// §4's promise is "drop it in and it appears". See internal/i18n.
	locales i18n.Overrides

	// Jobs is the queue a reader's long routines run on, and Logbook is what keeps
	// the system log and every job's log in the database (internal/jobs). serve()
	// makes both and sets them before the first request. Either may be nil — in
	// every test server that never sets them, and in the daily-deck command's —
	// and then no request is kept in the database and nothing can be queued,
	// which is how the app ran before 3.1.0.
	Jobs    *jobs.Runner
	Logbook *jobs.Logbook

	// startable is every kind registered on Jobs, with what POST /jobs checks
	// before it queues one (jobs_kinds.go). Filled by RegisterJobKinds before
	// the first request; the lock is for the tests that add their own kinds.
	startableMu sync.RWMutex
	startable   map[string]queuedKind

	// castArtFlights is every work page's picture pass in progress, so a second
	// request for the same work joins the first (cast_art_handlers.go).
	castArtFlights castArtFlights

	// itemSeam and backupSeam are test seams and nothing else: the one way to land
	// a Stop between two of a job's items (goOn), or between a backup's steps or
	// inside one of its file copies (backupStep), where nothing is on the wire for
	// a stub of a supplier to hold. nil in every server but a test's.
	itemSeam   func(j *jobs.Job, next int)
	backupSeam func(ctx context.Context, step string)

	// spoolMu is held while an upload is written to the spool and its import
	// queued, and while the spool is swept, so a sweep never finds a file whose
	// job is not in the table yet (import_queue.go).
	spoolMu sync.Mutex

	// scanSlice shortens a scan's slice in a test; 0 is the default (library_scan.go).
	scanSlice time.Duration

	// absHTTP is the one client every Audiobookshelf call goes through (internal/abs), and absRunning is the readers
	// whose sync is running now, so a manual run and the 15-minute run never overlap (abs_sync.go).
	absHTTP    *http.Client
	absMu      sync.Mutex
	absRunning map[int64]bool
	absClients map[int64]*abs.Client

	// The same for Grimmory (grimmory_sync.go, ADR-0955): the one outbound client, the readers whose sync is running now,
	// and the one client per connection that keeps a rotating token pair from being spent twice.
	grimHTTP    *http.Client
	grimMu      sync.Mutex
	grimRunning map[int64]bool
	// Grimmory's own database, read before its API when the reader has set it up (ADR-0964). grimDBFor opens the reader's view
	// of it with the read-only login stored on their connection; grimProvision and grimDropUser are the two administrative acts
	// (make the user, remove it). All three are fields so a test can supply a database.
	grimDBFor     func(ctx context.Context, c *grimConn) (grimDBSource, func(), error)
	grimProvision func(ctx context.Context, a gdb.Admin) (gdb.Provisioned, error)
	grimDropUser  func(ctx context.Context, a gdb.Admin, userHost string) error
	grimClients   map[int64]*grimmory.Client

	// The speech models phones download (speech_models.go, ADR-0941). speechStore is the folder they live in;
	// speechBase, speechCatalog and speechWait are what a test replaces (the address Hugging Face is asked at, the models
	// on offer, the pause between tries), and are zero in the real server.
	// The on-demand translation engine (translate_handlers.go): nil-safe, off until an admin switches it on.
	translator    *translate.Engine
	speechStore   *speechmodels.Store
	speechClient  *http.Client
	speechBase    string
	speechCatalog []speechmodels.Model
	speechWait    time.Duration
	speechMu      sync.Mutex
	speechRunning map[string]bool
	speechFailed  map[string]string
}

func New(st *store.Store, static fs.FS, dataDir string, cookieSecure, trustedProxy bool) *Server {
	return &Server{
		Store:        st,
		Sessions:     auth.Sessions{DB: st.DB},
		Devices:      auth.DeviceTokens{DB: st.DB},
		CookieSecure: cookieSecure,
		TrustedProxy: trustedProxy,
		SeedNewUsers: true,
		Static:       static,
		DataDir:      dataDir,
		// TMDB.Key is a direct/programmatic override (embedders/tests); it is no
		// longer read from the environment — production keys come from Settings
		// or the built-in slot (see resolveTMDB).
		TMDB:         &metadata.TMDB{},
		TVDB:         &metadata.TVDB{},                              // key configured in Settings (resolveTVDB); no env slot
		loginLimiter: auth.NewKeyedLimiter(rate.Limit(5.0/60.0), 5), // 5/min, burst 5
		// Pairing is a deliberate, one-at-a-time act, so it can be tighter than
		// login: a burst of 10 covers a mistyped code or two, then 5/min.
		pairingLimiter: auth.NewKeyedLimiter(rate.Limit(5.0/60.0), 10),
		fetchImage:     metadata.FetchImage,
		fetchUserImage: metadata.FetchUserImage,
		searchBooks:    metadata.SearchBooks,
		googleVolume:   metadata.FetchGoogleVolume,
		googleISBN:     metadata.SearchGoogleISBN,
		datePause:      dateSweepPause,
		authorLinks:    metadata.AuthorLinks,
		actorLinks: func(ctx context.Context, t *metadata.TMDB, name string) (map[string]string, error) {
			return t.PersonLinks(ctx, name)
		},
		resolveAuthor: metadata.ResolveAuthor,
		resolveFigure: metadata.ResolvePublicFigure,
		findPeople:    metadata.SearchPeople,
		personByRef:   metadata.PersonByRef,
		GitHubAPI:     updater.DefaultGitHubAPI,
		absHTTP:       abs.NewHTTPClient(),
		grimHTTP:      abs.NewHTTPClient(),
		grimDBFor:     realGrimDB,
		grimProvision: gdb.Provision,
		grimDropUser:  gdb.DropUser,
		translator:    translate.New(os.Getenv("TIPPANI_TRANSLATE_COMMAND"), filepath.Join(dataDir, "translate"), outbound.Off),
		speechStore:   speechmodels.NewStore(dataDir),
		speechClient:  speechmodels.NewClient(),
		newDocker:     func() UpdateDocker { return updater.NewDocker(updater.DockerEndpoint()) },
	}
}

// Handler builds the full middleware chain:
// security headers -> stdlib CSRF (Go 1.25 CrossOriginProtection) -> mux.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Auth. /auth/status and /auth/login are the only unauthenticated routes;
	// /auth/signup and /auth/restore self-guard (they only work during
	// first-run onboarding, while the users table is empty).
	// Version handshake for independently-updated clients (mobile/), before any
	// credential exists — see capabilities_handler.go.
	mux.HandleFunc("GET /capabilities", s.handleCapabilities)

	// The words the interface is in. PUBLIC, and it has to be: the login screen
	// and the first-run screen render before a session exists, and they are the
	// two screens a reader who does not read English meets first. See
	// locale_handlers.go for the whole argument.
	mux.HandleFunc("GET /locales", s.handleLocales)

	mux.HandleFunc("GET /auth/status", s.handleStatus)
	mux.HandleFunc("POST /auth/signup", s.handleSignup)
	mux.HandleFunc("POST /auth/restore", s.handleOnboardRestore)
	mux.HandleFunc("POST /auth/restore/upload", s.handleOnboardRestoreUpload)
	mux.HandleFunc("POST /auth/login", s.handleLogin)
	mux.Handle("POST /auth/logout", s.requireAuth(s.handleLogout))
	// Single sign-on. Both GETs are browser navigations, not fetches: login
	// redirects to the provider and the provider redirects back to callback.
	// routed, because sign-in looks outward (outbound.Observed) with no session
	// yet, so requireAuth is not there to name the route for the request's job.
	mux.Handle("GET /auth/oidc/login", routed(s.handleOIDCLogin))
	mux.Handle("GET /auth/oidc/callback", routed(s.handleOIDCCallback))
	mux.Handle("DELETE /auth/oidc/link", s.requireAuth(s.handleOIDCUnlink))
	// A dashboard's read key (gethomepage's Custom API widget). The GET is
	// authenticated by the key itself, not a session — see widget_handlers.go.
	mux.HandleFunc("GET /widget", s.handleWidget)
	mux.Handle("GET /auth/widget-key", s.requireAuth(s.handleWidgetKeyStatus))
	mux.Handle("POST /auth/widget-key", s.requireAuth(s.handleWidgetKeyCreate))
	mux.Handle("DELETE /auth/widget-key", s.requireAuth(s.handleWidgetKeyDelete))
	// Pushover (notify.go).
	mux.Handle("GET /auth/notifications", s.requireAuth(s.handleGetNotify))
	mux.Handle("PUT /auth/notifications", s.requireAuth(s.handlePutNotify))
	mux.Handle("POST /auth/notifications/test", s.requireAuth(s.handleTestNotify))
	mux.Handle("GET /auth/me", s.requireAuth(s.handleMe))
	mux.Handle("PUT /auth/me", s.requireAuth(s.handleUpdateMe))
	mux.Handle("PUT /auth/me/preferences", s.requireAuth(s.handleUpdatePreferences))
	mux.Handle("POST /auth/me/preferences/reset", s.requireAuth(s.handleResetPreferences))
	// Which settings answer a reader's words, in either language (settings_search.go).
	mux.Handle("GET /settings/search", s.requireAuth(s.handleSettingsSearch))
	mux.Handle("POST /auth/me/avatar", s.requireAuth(s.handleUploadAvatar))
	mux.Handle("DELETE /auth/me/avatar", s.requireAuth(s.handleDeleteAvatar))
	mux.Handle("POST /auth/password", s.requireAuth(s.handlePassword))

	// Device pairing for native clients (mobile/). /auth/devices/claim is the
	// only unauthenticated one — the phone has no credential yet — and is rate
	// limited in the handler; see pairing_handlers.go.
	mux.Handle("POST /auth/devices/pair", s.requireAuth(s.handleStartPairing))
	mux.HandleFunc("POST /auth/devices/claim", s.handleClaimPairing)
	mux.Handle("GET /auth/devices", s.requireAuth(s.handleListDevices))
	mux.Handle("DELETE /auth/devices/{id}", s.requireAuth(s.handleRevokeDevice))
	mux.Handle("POST /auth/devices/revoke-all", s.requireAuth(s.handleRevokeAllDevices))

	// User management — admin only (PLAN §2). The first user is the admin.
	mux.Handle("GET /admin/users", s.requireAdmin(s.handleListUsers))
	mux.Handle("POST /admin/users", s.requireAdmin(s.handleCreateUser))
	mux.Handle("PATCH /admin/users/{id}", s.requireAdmin(s.handleSetUserAdmin))
	mux.Handle("DELETE /admin/users/{id}", s.requireAdmin(s.handleDeleteUser))

	// Settings-managed metadata keys + admin cover maintenance (§10).
	mux.Handle("GET /admin/metadata-keys", s.requireAdmin(s.handleGetMetadataKeys))
	mux.Handle("PUT /admin/metadata-keys", s.requireAdmin(s.handlePutMetadataKeys))
	// The values themselves, for the app to look things up with (ADR-0991). An admin's session or paired app; no other
	// credential gets through requireAdmin.
	mux.Handle("GET /admin/metadata-keys/values", s.requireAdmin(s.handleGetMetadataKeyValues))
	// Machine translation, on demand (ADR-0950): admin switch, then any signed-in reader may translate.
	mux.Handle("GET /admin/translate", s.requireAdmin(s.handleGetTranslate))
	mux.Handle("PUT /admin/translate", s.requireAdmin(s.handlePutTranslate))
	mux.Handle("POST /translate", s.requireAuth(s.handleTranslate))
	// ASK A SUPPLIER NOW, rather than waiting to find out through a fetch that
	// came back thin. Admin because it spends the instance's quota against
	// somebody else's API on a press. See metadata_sources.go.
	mux.Handle("POST /admin/metadata/test", s.requireAdmin(s.handleMetadataTest))
	mux.Handle("POST /covers/refetch", s.requireAdmin(s.handleCoversRefetch))
	// Maintenance (admin): rebuild the search indexes (non-destructive) and the
	// factory reset (destructive) behind Profile.
	mux.Handle("POST /admin/search/reindex", s.requireAdmin(s.handleReindexFTS))
	mux.Handle("POST /admin/reset", s.requireAdmin(s.handleResetDatabase))
	// Backup & restore (backup_handlers.go): dated tar.gz of the whole data
	// dir, newest kept server-side; restore swaps the data dir in-process, from
	// either that kept archive or one uploaded from another server (…/upload).
	mux.Handle("GET /admin/backup", s.requireAdmin(s.handleBackupStatus))
	mux.Handle("POST /admin/backup", s.requireAdmin(s.handleBackupCreate))
	mux.Handle("GET /admin/backup/download", s.requireAdmin(s.handleBackupDownload))
	mux.Handle("GET /admin/backup/sources", s.requireAdmin(s.handleGetBackupSources))
	mux.Handle("PUT /admin/backup/sources", s.requireAdmin(s.handlePutBackupSources))
	mux.Handle("POST /admin/backup/safety", s.requireAdmin(s.handleSafetyBackup))
	// The copy's one download, admin and owner only; requireAuth rather than
	// requireAdmin so that a reader is answered 404 as everybody but its owner is
	// (safety_copy.go).
	mux.Handle("GET /admin/backup/safety/{token}", s.requireAuth(s.handleSafetyDownload))
	mux.Handle("POST /admin/restore", s.requireAdmin(s.handleRestore))
	mux.Handle("POST /admin/restore/upload", s.requireAdmin(s.handleRestoreUpload))
	// Updates (admin): check GitHub for a newer release, and (Docker socket
	// permitting) pull it and recreate this container in one click.
	// The release history is READ-ONLY and public knowledge, so it is behind
	// requireAuth rather than requireAdmin even though the button that opens it
	// sits on the admin-only Updates card. See handleChangelog.
	// The reader's own Audiobookshelf (abs_handlers.go, ADR-0937).
	mux.Handle("GET /integrations/abs", s.requireAuth(s.handleABSStatus))
	mux.Handle("PUT /integrations/abs", s.requireAuth(s.handleABSConnect))
	mux.Handle("DELETE /integrations/abs", s.requireAuth(s.handleABSDisconnect))
	mux.Handle("GET /integrations/abs/libraries", s.requireAuth(s.handleABSLibraries))
	mux.Handle("PUT /integrations/abs/libraries", s.requireAuth(s.handleABSChooseLibraries))
	mux.Handle("POST /integrations/abs/sync", s.requireAuth(s.handleABSSync))
	// The gateway to it (abs_gateway.go, ADR-0938): the calls the phone makes to browse, play, bookmark, and a token for the rest.
	mux.Handle("GET /integrations/abs/token", s.requireAuth(s.handleABSToken))
	mux.Handle("/integrations/abs/api/{path...}", s.requireAuth(s.handleABSGateway))
	// The reader's own Grimmory (grimmory_handlers.go, ADR-0954 and ADR-0955).
	mux.Handle("GET /integrations/grimmory", s.requireAuth(s.handleGrimmoryStatus))
	mux.Handle("PUT /integrations/grimmory", s.requireAuth(s.handleGrimmoryConnect))
	mux.Handle("DELETE /integrations/grimmory", s.requireAuth(s.handleGrimmoryDisconnect))
	mux.Handle("GET /integrations/grimmory/libraries", s.requireAuth(s.handleGrimmoryLibraries))
	mux.Handle("PUT /integrations/grimmory/libraries", s.requireAuth(s.handleGrimmoryChooseLibraries))
	mux.Handle("POST /integrations/grimmory/sync", s.requireAuth(s.handleGrimmorySync))
	mux.Handle("PATCH /integrations/grimmory", s.requireAuth(s.handleGrimmorySettings))
	// Where the phone fetches one of a book's files from, with a token, so the bytes skip this server (grimmory_files.go, ADR-0968).
	mux.Handle("GET /books/{id}/grimmory-file", s.requireAuth(s.handleGrimmoryFile))
	// Reading its database with a read-only login Tippani makes for itself (grimmory_dbsetup.go, ADR-0964).
	mux.Handle("PUT /integrations/grimmory/database", s.requireAuth(s.handleGrimmoryDBSetup))
	mux.Handle("DELETE /integrations/grimmory/database", s.requireAuth(s.handleGrimmoryDBOff))
	// The speech models a phone downloads once and then runs itself (speech_models.go, ADR-0941).
	mux.Handle("GET /models/speech", s.requireAuth(s.handleSpeechModels))
	mux.Handle("GET /models/speech/{id}/files/{name}", s.requireAuth(s.handleSpeechFile))
	mux.Handle("POST /admin/models/speech/{id}/fetch", s.requireAdmin(s.handleSpeechFetch))
	mux.Handle("DELETE /admin/models/speech/{id}", s.requireAdmin(s.handleSpeechDelete))
	mux.Handle("GET /changelog", s.requireAuth(s.handleChangelog))
	mux.Handle("GET /admin/update/check", s.requireAdmin(s.handleUpdateCheck))
	mux.Handle("POST /admin/update/apply", s.requireAdmin(s.handleUpdateApply))
	mux.Handle("GET /admin/update/state", s.requireAdmin(s.handleUpdateState))
	mux.Handle("POST /admin/update/channel", s.requireAdmin(s.handleUpdateChannel))

	// Jobs (jobs_handlers.go): every signed-in reader's, each scoped to what they
	// may see — their own, or everybody's for an admin. The literal segments
	// (summary, stop-all) beat the {id} wildcard under the mux's precedence.
	mux.Handle("POST /jobs", s.requireAuth(s.handleStartJob))
	mux.Handle("GET /jobs", s.requireAuth(s.handleListJobs))
	mux.Handle("GET /jobs/summary", s.requireAuth(s.handleJobsSummary))
	// The Common jobs card's rows (jobs_common.go); a literal segment too.
	mux.Handle("GET /jobs/common", s.requireAuth(s.handleCommonJobs))
	mux.Handle("POST /jobs/stop-all", s.requireAuth(s.handleStopAllJobs))
	mux.Handle("GET /jobs/{id}", s.requireAuth(s.handleGetJob))
	mux.Handle("GET /jobs/{id}/result", s.requireAuth(s.handleJobResult))
	mux.Handle("GET /jobs/{id}/log.md", s.requireAuth(s.handleJobLogMarkdown))
	mux.Handle("POST /jobs/{id}/stop", s.requireAuth(s.handleStopJob))
	mux.Handle("POST /jobs/{id}/rerun", s.requireAuth(s.handleRerunJob))
	// The system log (logs_handlers.go): the server's own lines and a line per
	// request, which name every reader, so an admin's alone.
	mux.Handle("GET /admin/logs", s.requireAdmin(s.handleSystemLogs))
	mux.Handle("GET /admin/logs.md", s.requireAdmin(s.handleSystemLogsMarkdown))

	// Search (PLAN §4).
	mux.Handle("GET /search", s.requireAuth(s.handleSearch))
	// The reader's own vocabulary, for the facet dropdown: one call on first focus,
	// held for the session, narrowed in the browser. Per user without exception.
	mux.Handle("GET /search/vocabulary", s.requireAuth(s.handleSearchVocabulary))
	// Its own route rather than a flag on /search: the counts are wanted when
	// the Filters panel is open and never while somebody is typing, and folding
	// them in would put thirty GROUP BYs behind every keystroke of a typeahead.
	mux.Handle("GET /search/facets", s.requireAuth(s.handleSearchFacetCounts))

	// Serendipity (roadmap §1). Neither touches item_reviews — see the header of
	// serendipity_handlers.go for why that is a rule rather than an omission.
	// Find and replace across a selection (roadmap §7). TWO ROUTES, NOT ONE WITH
	// A FLAG: the preview writes nothing and the apply writes everything, and a
	// caller cannot reach the second by getting a boolean wrong.
	mux.Handle("POST /replace/preview", s.requireAuth(s.handleReplacePreview))
	mux.Handle("POST /replace/apply", s.requireAuth(s.handleReplaceApply))

	mux.Handle("GET /shuffle", s.requireAuth(s.handleShuffle))
	mux.Handle("GET /on-this-day", s.requireAuth(s.handleOnThisDay))

	// One-shot quote-image downloads (share_handlers.go). The GET is public by
	// design: the single-use crypto-random token is the credential, because
	// WebView wrappers download outside the page's cookie jar.
	mux.Handle("POST /share/image", s.requireAuth(s.handleShareImageUpload))
	mux.HandleFunc("GET /share/image/{token}", s.handleShareImageDownload)

	// People metadata (§ author/actor enrichment): per-name bio/photo/links,
	// keyed by (kind, name) and matched to books/films by exact author/actor.
	mux.Handle("GET /people", s.requireAuth(s.handlePeople))
	mux.Handle("GET /people/names", s.requireAuth(s.handlePeopleNames))
	// The records nothing points at, and the sweep that clears them. Both live
	// under /people because a character is a person-shaped record here and the
	// prune takes both — see identity_prune.go.
	mux.Handle("GET /people/orphans", s.requireAuth(s.handleOrphans))
	mux.Handle("POST /people/prune", s.requireAuth(s.handlePrune))
	mux.Handle("POST /people/lookup", s.requireAuth(s.handlePersonLookup))
	mux.Handle("POST /people/portrait", s.requireAuth(s.handlePersonPortrait))
	mux.Handle("POST /people/rename", s.requireAuth(s.handleRenamePerson))
	// The record for a credit that has never had one — see handleEnsurePerson for
	// why the old panel was still reachable without it.
	mux.Handle("POST /people/ensure", s.requireAuth(s.handleEnsurePerson))
	mux.Handle("PUT /people", s.requireAuth(s.handleUpsertPerson))
	mux.Handle("DELETE /people/{id}", s.requireAuth(s.handleDeletePerson))
	// ---- identity (0056): a person or a character as a RECORD, reached by id ----
	//
	// /people/id/{id} RATHER THAN /people/{id}, because DELETE /people/{id} above
	// already means something and Go's mux would route the pair to siblings that
	// disagree about what the segment is. A segment naming the key is cheaper than
	// renaming a route the client already calls.
	mux.Handle("GET /people/id/{id}", s.requireAuth(s.handlePersonByID))
	mux.Handle("PUT /people/id/{id}", s.requireAuth(s.handleUpdatePersonByID))
	mux.Handle("POST /people/id/{id}/aliases", s.requireAuth(s.handlePersonAlias))
	mux.Handle("PUT /people/id/{id}/names", s.requireAuth(s.handlePersonNames))
	mux.Handle("POST /people/id/{id}/portrait", s.requireAuth(s.handlePersonImageUpload))
	// A signature beside the portrait (signature_handlers.go): a preview that cleans
	// and answers the image and writes nothing, and the save that stores it.
	mux.Handle("POST /people/id/{id}/signature/preview", s.requireAuth(s.handleSignaturePreview))
	mux.Handle("POST /people/id/{id}/signature", s.requireAuth(s.handlePersonSignatureUpload))
	mux.Handle("POST /people/id/{id}/signature/fetch", s.requireAuth(s.handleSignatureFetch))
	// The People row's Fetch: portrait, identity, facts and links, onto this
	// record (person_fetch.go). No body; in its request, never queued.
	mux.Handle("POST /people/id/{id}/fetch", s.requireAuth(s.handlePersonFetch))
	// Which person is meant, where several share a name (person_choice.go).
	mux.Handle("GET /people/choices", s.requireAuth(s.handlePersonChoices))
	mux.Handle("GET /people/choices/{id}", s.requireAuth(s.handlePersonChoice))
	mux.Handle("POST /people/choices/{id}/answer", s.requireAuth(s.idempotent(s.handleAnswerPersonChoice)))
	mux.Handle("POST /people/id/{id}/choices", s.requireAuth(s.handleAskPersonChoice))
	mux.Handle("DELETE /people/id/{id}/aliases", s.requireAuth(s.handlePersonAliasDelete))
	mux.Handle("GET /characters", s.requireAuth(s.handleCharacters))
	mux.Handle("POST /characters", s.requireAuth(s.handleCreateCharacter))
	mux.Handle("GET /characters/{id}", s.requireAuth(s.handleCharacterByID))
	mux.Handle("PUT /characters/{id}", s.requireAuth(s.handleUpdateCharacter))
	mux.Handle("DELETE /characters/{id}", s.requireAuth(s.handleDeleteCharacter))
	// The character page's own three verbs. They carry the character's ID where the
	// cast endpoints carry a NAME, which is the whole difference — see
	// character_works.go's header on why a name would file the row under a record
	// the reader never chose.
	mux.Handle("POST /characters/{id}/works", s.requireAuth(s.handleCharacterAddWork))
	mux.Handle("DELETE /characters/{id}/works/{cast}", s.requireAuth(s.handleCharacterDropWork))
	mux.Handle("PUT /characters/{id}/image", s.requireAuth(s.handleCharacterImage))
	mux.Handle("POST /characters/{id}/image/upload", s.requireAuth(s.handleCharacterImageUpload))
	mux.Handle("POST /characters/{id}/aliases", s.requireAuth(s.handleCharacterAlias))
	// The whole name field at once (0063): line one prints, the rest are the
	// ordered spellings. The per-alias verbs above stay for the console's chips.
	mux.Handle("PUT /characters/{id}/names", s.requireAuth(s.handleCharacterNames))
	mux.Handle("DELETE /characters/{id}/aliases", s.requireAuth(s.handleCharacterAliasDelete))
	// The pairing itself: who a role is, and who played it. Never automatic.
	mux.Handle("PUT /cast/{id}/link", s.requireAuth(s.handleCastLink))
	// TAKE THE PERFORMER OFF A CREDIT, which is what the ✕ on a credit row says
	// it does. It called DELETE /cast/{id} — the whole casting — so the
	// character left the work and every quote chip of that work went dead.
	mux.Handle("DELETE /cast/{id}/actor", s.requireAuth(s.handleDeleteCastActor))
	// "On this work only" — the narrowest write in the identity model, and its own
	// endpoint so it can never be confused with renaming the record.
	mux.Handle("PUT /credits", s.requireAuth(s.handleCreditAs))
	// Merge and its two neighbours: the picker that feeds it, and the way back out
	// of one. Merge is the only destructive act in the identity model and the only
	// one that parks an undo in the bin.
	// One row per RECORD, where /people/names above answers one row per printed
	// spelling. Two questions, and the review list was asking the wrong one — see
	// handlePeopleRecords.
	mux.Handle("GET /people/records", s.requireAuth(s.handlePeopleRecords))
	mux.Handle("GET /people/search", s.requireAuth(s.handleSearchPeople))
	mux.Handle("POST /people/merge", s.requireAuth(s.handleMergePeople))
	mux.Handle("POST /people/id/{id}/split", s.requireAuth(s.handleSplitAlias))
	// The same three for the other table. `/characters/search` and
	// `/characters/merge` sit beside the wildcard `/characters/{id}` registered
	// above, which is well defined and not an accident: Go's mux picks the most
	// specific pattern, and a literal segment beats a wildcard — so neither ever
	// arrives at handleCharacterByID as an id of "search" or "merge".
	mux.Handle("GET /characters/search", s.requireAuth(s.handleSearchCharacters))
	mux.Handle("POST /characters/merge", s.requireAuth(s.handleMergeCharacters))
	mux.Handle("POST /characters/{id}/split", s.requireAuth(s.handleSplitCharacterAlias))

	// Books + annotations (PLAN §3, §5a, §6).
	// One route for three pickers — a book's cover, a film's poster, a person's
	// portrait. Not admin-only: it reads no secret back, it only spends one.
	mux.Handle("POST /images/search", s.requireAuth(s.handleImageSearch))
	// The picture a reader chose from that strip, as bytes the page can frame (nothing kept).
	mux.Handle("POST /images/preview", s.requireAuth(s.handleImagePreview))
	mux.Handle("POST /books/lookup", s.requireAuth(s.handleBookLookup))
	mux.Handle("GET /lookup/wiki", s.requireAuth(s.handleWikiLookup))
	mux.Handle("POST /books", s.requireAuth(s.handleCreateBook))
	mux.Handle("GET /books", s.requireAuth(s.handleListBooks))
	mux.Handle("GET /books/{id}", s.requireAuth(s.handleGetBook))
	mux.Handle("PUT /books/{id}", s.requireAuth(s.handleUpdateBook))
	// Shelf status is its own endpoint, not part of the full-state PUT: the
	// transition and the read log have to move together (PLAN §3f).
	mux.Handle("PUT /books/{id}/status", s.requireAuth(s.handleSetBookStatus))
	// The reader's own ratings of a book and of its audiobook, half stars (ratings.go, ADR-0956).
	mux.Handle("PUT /books/{id}/ratings", s.requireAuth(s.handleSetBookRatings))
	// Editing the read log itself. The open read stays the status
	// endpoint's to own; these three edit history. See read_history_handlers.go.
	mux.Handle("POST /books/{id}/reads", s.requireAuth(s.handleAddRead("book")))
	mux.Handle("POST /movies/{id}/reads", s.requireAuth(s.handleAddRead("movie")))
	mux.Handle("PUT /reads/{id}", s.requireAuth(s.handleUpdateRead))
	mux.Handle("DELETE /reads/{id}", s.requireAuth(s.handleDeleteRead))
	// A work's cast (0048) — one row per character, with the actor beside it on a
	// film or a show, the voice actor on a game, and nothing on a book. Seeded by
	// a metadata fetch and editable by hand, which is the whole point: the blob it
	// replaces had no edit surface and was empty for nearly every game. Shaped
	// like the read log above — nested to add, flat by row id to correct or
	// remove. See cast_handlers.go.
	mux.Handle("GET /books/{id}/cast", s.requireAuth(s.handleListCast("book")))
	// The chapters this book's own highlights already name (2.2.1) — what the capture
	// surface and the highlight editor offer while you type a locator. See
	// chapters_handler.go for why it is per book rather than part of the search
	// vocabulary.
	mux.Handle("GET /books/{id}/chapters", s.requireAuth(s.handleBookChapters))
	// The same question one medium over (0071) — see chapters_handler.go.
	mux.Handle("GET /movies/{id}/packs", s.requireAuth(s.handleMoviePacks))
	mux.Handle("POST /books/{id}/cast", s.requireAuth(s.handleAddCast("book")))
	mux.Handle("GET /movies/{id}/cast", s.requireAuth(s.handleListCast("movie")))
	// Everyone attached to one work — its credits by role, its cast with each
	// performer beside their character, and the people its own quotes point at.
	// The ⋯ menu's People entry opens this; see handleWorkPeople.
	mux.Handle("GET /books/{id}/people", s.requireAuth(s.handleWorkPeople("book")))
	mux.Handle("GET /movies/{id}/people", s.requireAuth(s.handleWorkPeople("movie")))
	// Everything behind one carousel tile: the work's own page, every character
	// linked to it, and everybody it credits — plus the two counts a character
	// screen prints. One request, because a chooser opens on a press.
	mux.Handle("GET /books/{id}/whos-in-it", s.requireAuth(s.handleWhosInIt("book")))
	mux.Handle("GET /movies/{id}/whos-in-it", s.requireAuth(s.handleWhosInIt("movie")))
	mux.Handle("POST /movies/{id}/cast", s.requireAuth(s.handleAddCast("movie")))
	mux.Handle("PUT /cast/{id}", s.requireAuth(s.handleUpdateCast))
	mux.Handle("DELETE /cast/{id}", s.requireAuth(s.handleDeleteCast))
	// One on-demand pass at IMDb for a work whose structured sources have no cast —
	// which is most games (see igdb_cast.go's measurement). One request per press, no
	// search, no crawl; see imdb_handlers.go.
	mux.Handle("POST /movies/{id}/cast/imdb", s.requireAuth(s.handleCastFromIMDb))
	// And the same for TheTVDB, which is the only source with an image PER ROLE —
	// the character in costume. Separate from the resync (PUT /movies/{id}) because
	// that one re-pulls the poster, the genres and the year with it, and a reader
	// who has corrected those by hand will not press it. See tvdb_cast_handlers.go.
	mux.Handle("POST /movies/{id}/cast/tvdb", s.requireAuth(s.handleCastFromTVDB))
	// The pictures a work page is about to draw — its roles' and its actors' — in
	// one request rather than one each. See cast_art_handlers.go.
	mux.Handle("POST /books/{id}/cast/art", s.requireAuth(s.handleCastArt("book")))
	mux.Handle("POST /movies/{id}/cast/art", s.requireAuth(s.handleCastArt("movie")))
	// The character's own picture, fetched once and served from here afterwards
	// (0050). A POST because it may write — idempotent, so a client may call it for
	// every chip it is about to draw. See cast_image_handlers.go.
	mux.Handle("POST /cast/{id}/image", s.requireAuth(s.handleCastImage))
	// The pack's third picture verb — a file from this machine. See picture_upload.go.
	mux.Handle("POST /cast/{id}/image/upload", s.requireAuth(s.handleCastImageUpload))
	// The cleanup sweep (Settings): read every quote, report what a page left
	// behind in it, change nothing. See cleanup.go for the rules and why there is
	// no companion write.
	mux.Handle("GET /cleanup", s.requireAuth(s.handleCleanup))
	// The three that make the list a worklist (2.2.1): the rewrite a finding would
	// make, accepted one at a time; and a refusal that is remembered (0052) so the
	// finding that was somebody's real writing is dismissed once rather than every
	// visit. See cleanup_apply_handlers.go.
	mux.Handle("POST /cleanup/accept", s.requireAuth(s.handleCleanupAccept))
	mux.Handle("POST /cleanup/ignore", s.requireAuth(s.handleCleanupIgnore))
	mux.Handle("POST /cleanup/unignore", s.requireAuth(s.handleCleanupUnignore))
	mux.Handle("POST /books/{id}/cover", s.requireAuth(s.handleUploadBookCover))
	mux.Handle("DELETE /books/{id}", s.requireAuth(s.handleDeleteBook))

	// The bin (0031). Every route is scoped to the caller's own entries — an
	// admin's bin is not a superset of anybody else's — and a foreign id is 404.
	mux.Handle("GET /trash", s.requireAuth(s.handleListTrash))
	mux.Handle("GET /trash/{id}", s.requireAuth(s.handleGetTrashEntry))
	mux.Handle("POST /trash/{id}/restore", s.requireAuth(s.handleRestoreTrash))
	mux.Handle("DELETE /trash/{id}", s.requireAuth(s.handleDeleteTrashEntry))
	mux.Handle("DELETE /trash", s.requireAuth(s.handleEmptyTrash))
	mux.Handle("POST /annotations", s.requireAuth(s.idempotent(s.handleCreateAnnotation)))
	mux.Handle("GET /annotations", s.requireAuth(s.handleListAnnotations))
	mux.Handle("PUT /annotations/{id}", s.requireAuth(s.handleUpdateAnnotation))
	mux.Handle("DELETE /annotations/{id}", s.requireAuth(s.handleDeleteAnnotation))
	// Spaced repetition — Daily Quiz & Practice (v0.5.0, ROADMAP №2). One
	// retrieval model over books (annotations) and films/shows (dialogues).
	mux.Handle("GET /review/daily", s.requireAuth(s.handleDailyQuiz))
	mux.Handle("GET /review/practice", s.requireAuth(s.handlePractice))
	mux.Handle("POST /review/answer", s.requireAuth(s.handleReviewAnswer))
	mux.Handle("POST /review/seen", s.requireAuth(s.handleReviewSeen))
	mux.Handle("GET /review/scores", s.requireAuth(s.handleReviewScores))
	mux.Handle("GET /review/excluded", s.requireAuth(s.handleReviewExcluded))
	mux.Handle("GET /review/card", s.requireAuth(s.handleReviewCard))
	mux.Handle("DELETE /review/practice", s.requireAuth(s.handlePracticeReset))

	// Movies + dialogues (PLAN §3b, §6).
	mux.Handle("POST /movies/lookup", s.requireAuth(s.handleMovieLookup))
	mux.Handle("POST /movies", s.requireAuth(s.handleCreateMovie))
	mux.Handle("GET /movies", s.requireAuth(s.handleListMovies))
	mux.Handle("GET /movies/{id}", s.requireAuth(s.handleGetMovie))
	mux.Handle("PUT /movies/{id}", s.requireAuth(s.handleUpdateMovie))
	mux.Handle("PUT /movies/{id}/status", s.requireAuth(s.handleSetMovieStatus))
	mux.Handle("POST /movies/{id}/cover", s.requireAuth(s.handleUploadMoviePoster))
	mux.Handle("DELETE /movies/{id}", s.requireAuth(s.handleDeleteMovie))
	mux.Handle("POST /dialogues", s.requireAuth(s.idempotent(s.handleCreateDialogue)))
	mux.Handle("GET /dialogues", s.requireAuth(s.handleListDialogues))
	mux.Handle("PUT /dialogues/{id}", s.requireAuth(s.handleUpdateDialogue))
	mux.Handle("DELETE /dialogues/{id}", s.requireAuth(s.handleDeleteDialogue))
	// Quotes with no book and no film (ROADMAP §24) — a line from a speech, a
	// letter, an interview, a song. /quotes is the public spelling because that
	// is what they are called everywhere the user can see; `utterances` is the
	// table, since quoteRow already means "the shared shape of all three kinds".
	// The only kind whose ownership is a column rather than a parent join.
	mux.Handle("POST /quotes", s.requireAuth(s.idempotent(s.handleCreateUtterance)))
	mux.Handle("GET /quotes", s.requireAuth(s.handleListUtterances))
	mux.Handle("PUT /quotes/{id}", s.requireAuth(s.handleUpdateUtterance))
	mux.Handle("DELETE /quotes/{id}", s.requireAuth(s.handleDeleteUtterance))
	// Moving a standalone quote onto a book, film, show or game (ADR-0996). Keyed
	// like the creates, because it makes a row and the phone retries it.
	mux.Handle("POST /quotes/{id}/attach", s.requireAuth(s.idempotent(s.handleAttachUtterance)))
	// The starter proverbs (0035), offered on an empty Proverbs board and written
	// only when asked — one language at a time. A literal path beats the {id}
	// wildcard above under Go's pattern precedence, the same way /quotes/bulk
	// already does.
	mux.Handle("GET /quotes/starters", s.requireAuth(s.handleListProverbStarters))

	// Boards (0036) — the shelves /quotes lists, the way the Library lists books.
	// Registered as their own noun rather than under /quotes/{id} because a board
	// is not a quote, and nesting them would put a board id in the same wildcard
	// slot a quote id already occupies.
	mux.Handle("GET /boards", s.requireAuth(s.handleListBoards))
	// What changed since a cursor, for a phone that mirrors the library (ADR-0950).
	mux.Handle("GET /sync/changes", s.requireAuth(s.handleSyncChanges))
	mux.Handle("POST /boards", s.requireAuth(s.handleCreateBoard))
	mux.Handle("PUT /boards/{id}", s.requireAuth(s.handleUpdateBoard))
	mux.Handle("DELETE /boards/{id}", s.requireAuth(s.handleDeleteBoard))
	mux.Handle("POST /boards/{id}/cover", s.requireAuth(s.handleUploadBoardImage))
	mux.Handle("POST /quotes/starters", s.requireAuth(s.handleSeedProverbs))

	// Anthologies (0043) — a made document rather than a container: a title, an
	// introduction, and quotes in an order with the reader's commentary between
	// them. Their own noun for the same reason boards have theirs: an anthology
	// draws from all three kinds of quote at once, so it belongs under none of them.
	//
	// The entry routes spell (kind, item) into the PATH because that IS an entry's
	// identity — there is no entry id — and because a DELETE with a body is a shape
	// half the HTTP stacks in the world treat as optional.
	mux.Handle("GET /anthologies", s.requireAuth(s.handleListAnthologies))
	mux.Handle("POST /anthologies", s.requireAuth(s.idempotent(s.handleCreateAnthology)))
	mux.Handle("GET /anthologies/{id}", s.requireAuth(s.handleGetAnthology))
	mux.Handle("PUT /anthologies/{id}", s.requireAuth(s.handleUpdateAnthology))
	mux.Handle("DELETE /anthologies/{id}", s.requireAuth(s.handleDeleteAnthology))
	mux.Handle("POST /anthologies/{id}/entries", s.requireAuth(s.idempotent(s.handleAddAnthologyEntries)))
	mux.Handle("PUT /anthologies/{id}/entries", s.requireAuth(s.handleAnthologyEntryNote))
	mux.Handle("DELETE /anthologies/{id}/entries/{kind}/{itemID}", s.requireAuth(s.handleRemoveAnthologyEntry))
	mux.Handle("PUT /anthologies/{id}/entries/{kind}/{itemID}/display", s.requireAuth(s.handleAnthologyEntryDisplay))
	mux.Handle("GET /anthologies/{id}/removed", s.requireAuth(s.handleListAnthologyRemoved))
	mux.Handle("POST /anthologies/{id}/sections", s.requireAuth(s.idempotent(s.handleAddAnthologySection)))
	mux.Handle("PUT /anthologies/{id}/sections/{sid}", s.requireAuth(s.handleUpdateAnthologySection))
	mux.Handle("DELETE /anthologies/{id}/sections/{sid}", s.requireAuth(s.handleDeleteAnthologySection))
	mux.Handle("PUT /anthologies/{id}/grouping", s.requireAuth(s.handleAnthologyGrouping))
	mux.Handle("PUT /anthologies/{id}/front", s.requireAuth(s.handleAnthologyFront))
	mux.Handle("POST /anthologies/{id}/cover", s.requireAuth(s.handleUploadAnthologyCover))
	mux.Handle("DELETE /anthologies/{id}/cover", s.requireAuth(s.handleRemoveAnthologyCover))
	mux.Handle("POST /anthologies/{id}/poster", s.requireAuth(s.handleUploadAnthologyPoster))
	mux.Handle("DELETE /anthologies/{id}/poster", s.requireAuth(s.handleRemoveAnthologyPoster))
	mux.Handle("POST /anthologies/{id}/removed/{kind}/{itemID}", s.requireAuth(s.handleRestoreAnthologyEntry))
	mux.Handle("POST /anthologies/{id}/order", s.requireAuth(s.handleReorderAnthology))
	mux.Handle("GET /anthologies/{id}/export", s.requireAuth(s.handleExportAnthology))
	// The second format for the same document. A separate path rather than a
	// `?format=` on the one above, because these are two files with two media types
	// and two extensions — and the browser decides what to do with a download by
	// the response, which a query parameter does not change.
	mux.Handle("GET /anthologies/{id}/export.epub", s.requireAuth(s.handleExportAnthologyEPUB))
	// FILL, and it is a POST because it WRITES. The rule looks like a search and
	// this is not one: it appends rows and stores the rule that produced them.
	mux.Handle("POST /anthologies/{id}/fill", s.requireAuth(s.handleFillAnthology))

	// Taxonomy, imports, local cover store (PLAN §5, §6, §7).
	// Tags are a managed vocabulary with colour + style (§10).
	mux.Handle("GET /genres", s.requireAuth(s.handleListGenres))
	mux.Handle("GET /tags", s.requireAuth(s.handleListTags))
	mux.Handle("POST /tags", s.requireAuth(s.handleCreateTag))
	// BEFORE THE WILDCARD, the same ordering `/characters/merge` needs and for the
	// same reason: Go's mux would otherwise read "merge" as an {id}.
	mux.Handle("POST /tags/merge", s.requireAuth(s.handleMergeTags))
	mux.Handle("PUT /tags/{id}", s.requireAuth(s.handleUpdateTag))
	mux.Handle("DELETE /tags/{id}", s.requireAuth(s.handleDeleteTag))
	// Stickers: uploaded images managed on the Tags page, one attachable per
	// annotation/dialogue (§ sticker feature).
	mux.Handle("GET /stickers", s.requireAuth(s.handleListStickers))
	// Bring your own type (Settings → Type). The bytes are stored and never
	// parsed — see font_handlers.go.
	mux.Handle("GET /fonts", s.requireAuth(s.handleListFonts))
	mux.Handle("POST /fonts", s.requireAuth(s.handleUploadFont))
	mux.Handle("GET /fonts/{id}/file", s.requireAuth(s.handleFontFile))
	mux.Handle("DELETE /fonts/{id}", s.requireAuth(s.handleDeleteFont))
	// What the ebook reader keeps, synced with the app (ADR-0970): reader_sync_handlers.go.
	mux.Handle("GET /saved-words", s.requireAuth(s.handleListSavedWords))
	mux.Handle("POST /saved-words", s.requireAuth(s.handleSaveWord))
	mux.Handle("PATCH /saved-words/{id}", s.requireAuth(s.handlePatchSavedWord))
	mux.Handle("DELETE /saved-words/{id}", s.requireAuth(s.handleDeleteSavedWord))
	mux.Handle("GET /bookmarks", s.requireAuth(s.handleListBookmarks))
	mux.Handle("POST /bookmarks", s.requireAuth(s.handleAddBookmark))
	mux.Handle("PATCH /bookmarks/{id}", s.requireAuth(s.handlePatchBookmark))
	mux.Handle("DELETE /bookmarks/{id}", s.requireAuth(s.handleDeleteBookmark))
	mux.Handle("GET /reading-progress/{work_id}", s.requireAuth(s.handleGetReadingProgress))
	mux.Handle("PUT /reading-progress/{work_id}", s.requireAuth(s.handlePutReadingProgress))
	// The file a work's quotes came from (sources.go). There is deliberately no
	// GET that returns the bytes: a source is extracted from, never served.
	mux.Handle("GET /sources", s.requireAuth(s.handleGetSource))
	mux.Handle("PUT /sources", s.requireAuth(s.handlePutSource))
	mux.Handle("DELETE /sources/{id}", s.requireAuth(s.handleDeleteSource))
	// Proposed times for film lines, from the context stored when a subtitle was added.
	// Proposals only: nothing is written until the reader accepts (locators.go).
	// A mounted library, read-only (mounts.go). Folders are the administrator's; a scan only
	// PROPOSES, and a candidate is a token the server signed, never a path from the client.
	// Stored source files no row names, and rows whose file is gone (sources_sweep.go).
	mux.Handle("GET /admin/maintenance/sources", s.requireAdmin(s.handleSourceOrphans))
	mux.Handle("POST /admin/maintenance/sources/sweep", s.requireAdmin(s.handleSweepSources))
	mux.Handle("GET /admin/mounts", s.requireAdmin(s.handleGetMounts))
	mux.Handle("PUT /admin/mounts", s.requireAdmin(s.handlePutMounts))
	mux.Handle("GET /sources/mounts", s.requireAuth(s.handleListMounts))
	mux.Handle("GET /sources/browse", s.requireAuth(s.handleBrowseMount))
	mux.Handle("POST /sources/attach-mounted", s.requireAuth(s.handleAttachMounted))
	mux.Handle("POST /sources/scan", s.requireAuth(s.handleScanMount))
	mux.Handle("GET /sources/found", s.requireAuth(s.handleFoundFiles))
	mux.Handle("POST /sources/attach-found", s.requireAuth(s.handleAttachFound))
	mux.Handle("POST /sources/ignore-found", s.requireAuth(s.handleIgnoreFound))
	mux.Handle("GET /locators/proposals", s.requireAuth(s.handleLocatorProposals))
	mux.Handle("POST /locators/accept", s.requireAuth(s.handleLocatorAccept))
	mux.Handle("POST /locators/ignore", s.requireAuth(s.handleLocatorIgnore))
	mux.Handle("GET /corrections", s.requireAuth(s.handleCorrections))
	mux.Handle("POST /corrections/accept", s.requireAuth(s.handleCorrectionAccept))
	mux.Handle("POST /corrections/ignore", s.requireAuth(s.handleCorrectionIgnore))
	mux.Handle("GET /sources/context-ids", s.requireAuth(s.handleContextIDs))
	// Keep the context, throw the file away (sources_prune.go): previewed by GET, done by POST.
	mux.Handle("GET /sources/stack", s.requireAuth(s.handleSourceStack))
	// Every attached file at once, for Metadata > Source files (sources_list.go).
	mux.Handle("GET /sources/all", s.requireAuth(s.handleListSources))
	mux.Handle("GET /sources/{id}/prune", s.requireAuth(s.handlePruneSource))
	mux.Handle("POST /sources/{id}/prune", s.requireAuth(s.handlePruneSource))
	mux.Handle("POST /sources/{id}/rescan", s.requireAuth(s.handleRescanSource))
	// One stored row, read: the context of a quote opens no file (source_context.go).
	mux.Handle("GET /quotes/{kind}/{id}/context", s.requireAuth(s.handleGetContext))
	// The middle and global tiers of how much of it shows, and the per-quote adjustment
	// (context_rules.go): a rule on a work or board, the reader's own pair, one or many quotes.
	mux.Handle("GET /context-rules/global", s.requireAuth(s.handleGetContextRule))
	mux.Handle("PUT /context-rules/global", s.requireAuth(s.handlePutContextRule))
	mux.Handle("GET /context-rules/{scope}/{id}", s.requireAuth(s.handleGetContextRule))
	mux.Handle("PUT /context-rules/{scope}/{id}", s.requireAuth(s.handlePutContextRule))
	mux.Handle("POST /quotes/context-span", s.requireAuth(s.handleContextSpan))
	mux.Handle("POST /stickers", s.requireAuth(s.handleUploadSticker))
	mux.Handle("PUT /stickers/{id}", s.requireAuth(s.handleUpdateSticker))
	mux.Handle("DELETE /stickers/{id}", s.requireAuth(s.handleDeleteSticker))
	// ONE TARGET: the drop row posts here and the bytes say what the file is. The
	// per-source routes below stay the API — the "Read this as…" override names one
	// through this endpoint's `as` field, and every import test posts to one.
	mux.Handle("POST /import/auto", s.requireAuth(s.handleImportAuto))
	mux.Handle("POST /import/markdown", s.requireAuth(s.handleImportMarkdown))
	mux.Handle("POST /import/readest-json", s.requireAuth(s.handleImportReadestJSON))
	mux.Handle("POST /import/bookcision", s.requireAuth(s.handleImportBookcision))
	mux.Handle("POST /import/hardcover-html", s.requireAuth(s.handleImportHardcover))
	mux.Handle("POST /import/goodreads-html", s.requireAuth(s.handleImportGoodreads))
	mux.Handle("POST /import/kindle-notebook", s.requireAuth(s.handleImportKindleNotebook))   // read.amazon.com/notebook
	mux.Handle("POST /import/imdb-quotes", s.requireAuth(s.handleImportIMDb))                 // movies/dialogues (PLAN §5)
	mux.Handle("POST /import/kindle-clippings", s.requireAuth(s.handleImportKindleClippings)) // the device's My Clippings.txt
	// Import staging: every import above parses into this queue, and nothing
	// reaches the library until it is approved (ROADMAP 1.2.0).
	mux.Handle("GET /import/staged", s.requireAuth(s.handleListStaged))
	mux.Handle("POST /import/staged/bulk", s.requireAuth(s.handleBulkStaged))
	mux.Handle("PATCH /import/staged/quotes/{id}", s.requireAuth(s.handleEditStagedQuoteText)) // one row's words; the bulk door never takes them
	mux.Handle("POST /import/staged/approve", s.requireAuth(s.handleApproveStaged))
	mux.Handle("DELETE /import/staged", s.requireAuth(s.handleDiscardStaged))
	mux.Handle("GET /covers/{file}", s.requireAuth(s.handleCover))
	// The KOReader plugin's API (ADR-0953): its own credential, scope "koreader", and nothing else opens it.
	mux.Handle("GET /koreader/v1/ping", s.requireKOReader(s.handleKOPing))
	mux.Handle("PUT /koreader/v1/books/{doc}/progress", s.requireKOReader(s.handleKOPutProgress))
	mux.Handle("GET /koreader/v1/books/{doc}/progress", s.requireKOReader(s.handleKOGetProgress))
	mux.Handle("PUT /koreader/v1/books/{doc}/annotations", s.requireKOReader(s.handleKOPutNotes))
	// Its shelf, a book's file from the read-only library folder, and the notes Tippani holds that it lacks (koreader_shelf.go, ADR-0972).
	mux.Handle("GET /koreader/v1/shelf", s.requireKOReader(s.handleKOShelf))
	mux.Handle("GET /koreader/v1/books/{id}/file", s.requireKOReader(s.handleKOFile))
	mux.Handle("GET /koreader/v1/books/{doc}/annotations", s.requireKOReader(s.handleKONotesDown))
	// The same place, spoken in the kosync protocol for Readest and its kind (kosync.go, ADR-0975); the credential is the same one, as a basic-auth password.
	mux.Handle("GET /kosync/users/auth", s.requireKOSync(s.handleKOSyncAuth))
	mux.Handle("POST /kosync/users/create", http.HandlerFunc(s.handleKOSyncCreate))
	mux.Handle("PUT /kosync/syncs/progress", s.requireKOSync(s.handleKOSyncPut))
	mux.Handle("GET /kosync/syncs/progress/{doc}", s.requireKOSync(s.handleKOSyncGet))
	// The reader's side of it: which books sit on which KOReader's shelf, and the setup page's state.
	mux.Handle("GET /koreader/devices", s.requireAuth(s.handleKODevices))
	mux.Handle("GET /koreader/devices/{id}/shelf", s.requireAuth(s.handleKOGetShelf))
	mux.Handle("PUT /koreader/devices/{id}/shelf/{book}", s.requireAuth(s.handleKOAssign))
	mux.Handle("DELETE /koreader/devices/{id}/shelf/{book}", s.requireAuth(s.handleKOUnassign))
	mux.Handle("GET /koreader/setup", s.requireAuth(s.handleKOSetup))
	mux.Handle("POST /koreader/setup", s.requireAuth(s.handleKOSetupCode))

	// Export (PLAN §6b): single-item markdown + whole-library zip.
	mux.Handle("GET /books/{id}/export", s.requireAuth(s.handleExportBook))
	mux.Handle("GET /movies/{id}/export", s.requireAuth(s.handleExportMovie))
	mux.Handle("GET /export", s.requireAuth(s.handleExportAll))
	// Export a chosen set (the in-view/filtered set the UI passes) as one
	// multi-item markdown file; empty ids => everything of that kind.
	mux.Handle("POST /export/books", s.requireAuth(s.handleExportBooks))
	mux.Handle("POST /export/movies", s.requireAuth(s.handleExportMovies))
	mux.Handle("POST /export/quotes", s.requireAuth(s.handleExportQuotes))

	// Library stats + metadata source status (§10).
	mux.Handle("GET /stats", s.requireAuth(s.handleStats))
	mux.Handle("GET /metadata/status", s.requireAuth(s.handleMetadataStatus))
	// Force-fetch & re-verify (ROADMAP §2): preview per-field diffs against the
	// live sources (nothing written), then apply only the approved fields. Own
	// rows only, so requireAuth — the per-call cap bounds provider load.
	mux.Handle("POST /metadata/reverify", s.requireAuth(s.handleMetadataReverify))
	mux.Handle("POST /metadata/reverify/apply", s.requireAuth(s.handleMetadataReverifyApply))
	// Metadata tab: review-and-fill overview + bulk dialogue speaker remap.
	mux.Handle("GET /metadata/library", s.requireAuth(s.handleMetadataLibrary))
	mux.Handle("POST /movies/{id}/remap-speakers", s.requireAuth(s.handleRemapSpeakers))
	// Bulk metadata management (Calibre-inspired): batch field correction,
	// duplicate detection, and merge — books.
	mux.Handle("POST /books/bulk", s.requireAuth(s.handleBulkUpdateBooks))
	mux.Handle("POST /books/merge", s.requireAuth(s.handleMergeBooks))
	mux.Handle("POST /movies/merge", s.requireAuth(s.handleMergeMovies))
	mux.Handle("GET /metadata/duplicates", s.requireAuth(s.handleBookDuplicates))
	// Bulk actions over a selection (e.g. from search results): tag a set of
	// annotations/dialogues, field-correct a set of films/shows.
	mux.Handle("POST /movies/bulk", s.requireAuth(s.handleBulkUpdateMovies))
	mux.Handle("POST /annotations/bulk", s.requireAuth(s.handleBulkTagAnnotations))
	mux.Handle("POST /dialogues/bulk", s.requireAuth(s.handleBulkTagDialogues))
	mux.Handle("POST /quotes/bulk", s.requireAuth(s.handleBulkTagQuotes))
	// Bulk delete is its own route per kind, never a flag on the bulk edit above: a
	// body that can both retag and delete is a body where one typo does the wrong
	// one. Each requires a typed phrase naming the count and the kind.
	mux.Handle("POST /annotations/bulk/delete", s.requireAuth(s.handleBulkDeleteAnnotations))
	mux.Handle("POST /dialogues/bulk/delete", s.requireAuth(s.handleBulkDeleteDialogues))
	mux.Handle("POST /quotes/bulk/delete", s.requireAuth(s.handleBulkDeleteQuotes))
	// Deleting works is the heaviest of the five: a book carries its highlights,
	// their tags, their review schedules, its genres and its read log, and all of
	// it lands in one bin entry.
	mux.Handle("POST /books/bulk/delete", s.requireAuth(s.handleBulkDeleteBooks))
	mux.Handle("POST /movies/bulk/delete", s.requireAuth(s.handleBulkDeleteMovies))
	// Shelf state over a selection ("I finished these four"). Status only, no
	// position: "page 143" is not a fact about forty books.
	mux.Handle("POST /books/bulk/status", s.requireAuth(s.handleBulkStatusBooks))
	mux.Handle("POST /movies/bulk/status", s.requireAuth(s.handleBulkStatusMovies))
	// Fill in what is MISSING from a selection's metadata, and touch nothing that
	// is already there. The unattended half of re-verify — see metadata_fill.go.
	mux.Handle("POST /metadata/fill", s.requireAuth(s.handleMetadataFill))

	// The mux above owns every JSON + covers route. Mount it under /api so the
	// root path space belongs to the client-side router (the SPA); a thin outer
	// mux keeps /healthz at the root for ops and serves the SPA (index.html
	// fallback) for everything else — so a hard refresh on /library or /books/42
	// loads the app instead of hitting an API route.
	//
	// admitDB guards the /api mount, so no API request queues for ever on a pool
	// that has stopped giving connections; /healthz asks the same question and
	// answers it for Docker (health.go).
	root := http.NewServeMux()
	root.Handle("/api/", s.admitDB(s.markWrites(http.StripPrefix("/api", mux))))
	root.HandleFunc("GET /healthz", s.handleHealthz)
	s.registerOPDS(root) // the OPDS catalogue, outside /api (ADR-0973)
	root.Handle("/", s.spaHandler())

	// Sign-in by the proxy's header, when the operator switched it on: outermost of the routes, so every handler below sees
	// the session it made and none sees the header (forward_auth.go).
	var top http.Handler = s.forwardAuth(root)

	csrf := http.NewCrossOriginProtection()
	// gzip sits inside logRequests so the logged byte count is what actually
	// went over the wire, not the pre-compression size. running.track sits
	// inside it too, so it sees the request id logRequests assigned.
	return s.logRequests(s.running.track(gzipResponses(securityHeaders(exceptBearer(csrf.Handler(top), top)))))
}

// exceptBearer routes requests that carry an Authorization: Bearer credential
// around the CSRF wrapper, and everything else through it.
//
// Cross-origin protection exists to stop a hostile page making a browser spend
// an *ambient* credential — the session cookie, which the browser attaches on
// its own. A bearer token is never attached automatically: it has to be read
// from storage and set deliberately, which a cross-origin page cannot do. So
// the protection buys nothing on that path.
//
// Today a header-less request already passes (no Sec-Fetch-Site, no Origin, so
// nothing to reject — pinned by TestCSRFAllowsHeaderlessPost). This makes the
// native client's exemption explicit rather than incidental, so a stricter
// stdlib default in a future Go release can't silently break every phone.
//
// It deliberately does not weaken the cookie path: a cookie-only request still
// goes through csrf, cross-site or not (TestBearerBypassDoesNotWeakenCookieCSRF).
// Skipping CSRF is also not skipping auth — the token still has to validate in
// requireAuth, so a forged header buys an attacker a 401.
func exceptBearer(protected, bare http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, present := bearerToken(r); present {
			bare.ServeHTTP(w, r)
			return
		}
		protected.ServeHTTP(w, r)
	})
}

// statusRecorder captures the response status + byte count for request logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Unwrap is what lets http.ResponseController reach the CONNECTION through this
// wrapper, and it is not optional politeness.
//
// WITHOUT IT, EVERY SetWriteDeadline/SetReadDeadline IN THIS PACKAGE IS A NO-OP
// THAT REPORTS NOTHING. ResponseController walks the writer chain by calling
// Unwrap; a wrapper that does not implement it ends the walk and every method
// returns http.ErrNotSupported — which every call site here discards with `_ =`,
// because there is nothing useful to do with it. So backup, restore and the
// multi-GB upload each carried a comment saying the deadline had been cleared
// for them, and none of them had cleared anything: the server's 60s WriteTimeout
// and 30s ReadTimeout (cmd/tippani/main.go) still applied to all three.
// TestTheWriteDeadlineReachesTheConnection is the guard, and it fails on the day
// a new wrapper is added to this chain without this method.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// logRequests logs one line per request (method, path, status, duration, size,
// client) to stderr — visible in `docker logs`. /healthz is skipped so the
// container's periodic probe doesn't drown the log; a failing probe logs its own
// [error] line (health.go). The line is written when the request finishes, so a
// request that never finishes is named by the in-flight tracker instead
// (inflight.go). This is the baseline visibility; handlers add
// [error]/[import]/[movies] lines for detail.
//
// IT IS ALSO THE SECOND OF THE TWO HOOKS THAT FEED THE KEPT LOG (the owner's: "one
// in the outbound gate, one in the request logger"), and it does two things for
// that when the server has a logbook:
//
//   - it keeps a line per request in the system log — not the terminal's line,
//     which carries whatever a query string or a share link holds, but the
//     persisted one (request_log.go), at a level that lets the Jobs tab hide the
//     flood of file requests by default, and none at all for the tab's own reads;
//   - it gives every request a *jobs.Lazy, in the context beside reqUser, so that
//     a request which looks outward is kept as an in-request job with every call
//     it made, and one that does not leaves nothing. requireAuth notes who the
//     request is for and which route it matched; Finish hands the job to the
//     logbook once the status is known.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		rid := nextReqID()
		// WHO, as well as what. The roadmap's line for this section is
		// "method · path · user · outcome · cause", and the user was the one part
		// missing — which on a multi-user instance is the difference between "a
		// request failed" and "this account's request failed", the question an
		// operator actually has.
		//
		// A POINTER IN THE CONTEXT, because of the order the middleware runs in.
		// requireAuth wraps individual handlers and puts the identity on ITS copy
		// of the request; this logger wraps the whole chain and only sees the
		// outer one, so a plain context value written downstream is invisible up
		// here. A pointer placed before the chain runs and filled in by
		// requireAuth is the one shape that survives that, and it costs one
		// allocation per request. The request's job is the same shape for the
		// same reason.
		who := &reqUser{}
		ctx := context.WithValue(r.Context(), ctxReqID, rid)
		ctx = context.WithValue(ctx, ctxReqUser, who)
		var job *jobs.Lazy
		if s.Logbook != nil {
			job = jobs.NewLazy(s.Logbook, jobKind)
			ctx = jobs.WithRecorder(ctx, job)
		}
		r = r.WithContext(ctx)
		rec := &statusRecorder{ResponseWriter: w}
		start := time.Now()
		// THE LINES ARE WRITTEN IN A DEFER, SO A HANDLER THAT PANICS STILL LEAVES
		// THEM. net/http recovers a handler's panic per connection and the server
		// goes on, so the request that panicked is the one somebody opens the log to
		// find — and with the tail after ServeHTTP it was the one request missing
		// from it: no line, and no job for the outward calls it had already made.
		// The panic is recovered only long enough to write them, as a 500 (whatever
		// the handler had begun to send, the client got a response cut short), and
		// then goes on up to net/http, which logs it and closes the connection as
		// it always did.
		defer func() {
			p := recover()
			status := rec.status
			switch {
			case p != nil:
				status = http.StatusInternalServerError
			case status == 0:
				status = http.StatusOK
			}
			took := time.Since(start).Round(time.Millisecond)
			// rid ties this summary line to any [error]/[warn]/[trace] lines the
			// handler logged for the same request (they all carry "(req rNNN)").
			// An unauthenticated request logs "-" rather than an empty column, so the
			// fields stay in the same positions for anything reading these lines.
			name := who.name
			if name == "" {
				name = "-"
			}
			olog.Accessf("%s %s %d %s %dB %s %s %s",
				r.Method, r.URL.RequestURI(), status, took, rec.bytes, r.RemoteAddr, name, rid)
			if job != nil {
				job.Finish(status)
			}
			if s.Logbook != nil {
				if level, keep := requestLevel(r.Method, r.URL.Path, status); keep {
					s.Logbook.System(level, "", fmt.Sprintf("%s %s %d %s %dB %s %s %s",
						r.Method, keptURI(r.URL), status, took, rec.bytes, r.RemoteAddr, name, rid))
				}
			}
			if p != nil {
				panic(p)
			}
		}()
		next.ServeHTTP(rec, r)
	})
}

// codedError logs the real cause of a 500 server-side with a stable lookup code
// (see internal/olog/codes.go + docs/wiki/Troubleshooting.md), then returns the opaque
// "internal error" to the client — the cause never leaks into the response
// (ROADMAP §12). The line is `[error] TIP-XXX-NNN METHOD PATH (req rNNN): ctx: err`,
// so an operator greps the code, and the req id ties it to the request's summary
// line. Prefer this over internalError in new/updated handlers.
func codedError(w http.ResponseWriter, r *http.Request, code olog.Code, ctx string, err error) {
	olog.Errorf(code, "%s %s%s: %s: %v", r.Method, r.URL.Path, reqSuffix(r), ctx, err)
	// A lock held too long is not a fault, and the reader can do something about
	// it: try again.
	if store.IsBusy(err) {
		writeErr(w, http.StatusServiceUnavailable, busySaid)
		return
	}
	writeErr(w, http.StatusInternalServerError, "internal error")
}

// busySaid is what a reader is told when SQLite's write lock never came free.
const busySaid = "Tippani is busy saving other changes and could not finish this. Try again in a minute."

// markWrites tells the store that a request which may write is running, so a job
// working beside it stands aside between items (store.Writing).
func (s *Server) markWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			defer s.Store.Writing()()
		}
		next.ServeHTTP(w, r)
	})
}

// internalError is the generic 500 funnel — codedError with the catch-all
// TIP-HTTP-000. It stays for the many call sites not yet assigned a specific code;
// the per-subsystem rollout migrates them to codedError with a precise code.
func internalError(w http.ResponseWriter, r *http.Request, ctx string, err error) {
	codedError(w, r, olog.CodeHTTPInternal, ctx, err)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// img-src also allows the metadata cover CDNs so candidate thumbnails and
		// the cover picker can preview remote images before they're fetched and
		// stored locally (matches metadata.coverHosts).
		// font-src allows data: because Vite inlines small @fontsource subset files
		// (< 4 KB) as base64 data: URIs; without it default-src blocks them and those
		// glyphs silently fall back to a system face. data: fonts are inert (parsed,
		// never executed), same rationale as data: images above.
		h.Set("Content-Security-Policy",
			"default-src 'self'; font-src 'self' data:; img-src 'self' data: "+
				"https://covers.openlibrary.org https://books.google.com "+
				"https://books.googleusercontent.com https://image.tmdb.org "+
				"https://artworks.thetvdb.com "+
				// OL covers redirect to archive.org download nodes; CSP checks
				// redirect targets, so previews need these hosts too.
				"https://archive.org https://*.us.archive.org "+
				"https://images-na.ssl-images-amazon.com https://m.media-amazon.com "+
				// Wikidata portraits (re-verify previews a fresh author photo by URL).
				"https://commons.wikimedia.org https://upload.wikimedia.org "+
				// Commons' resizer, where Special:FilePath?width= lands (the portrait strip draws such
				// addresses directly, and CSP checks every redirect hop).
				"https://thumb.wikimedia.org "+
				// Fandom character art, previewed in the picture strip before it
				// is picked and stored (metadata.coverHosts carries the same host).
				"https://static.wikia.nocookie.net "+
				// A WEB IMAGE SEARCH CANNOT BE ALLOWLISTED, which is why the
				// picture strip previews Google's own thumbnail host rather than
				// the pictures' hosts: a Custom Search hit lives wherever the
				// picture lives, and that set is the web. The full-size image is
				// never loaded by the page — the server fetches it, where no CSP
				// applies, and only once the reader has picked it.
				"https://*.gstatic.com; "+
				"frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

// ---- session middleware ----

type ctxKey int

const (
	ctxUserID ctxKey = iota
	ctxUsername
	ctxIsAdmin
	ctxReqID
	ctxReqUser
	ctxGen
)

// reqSeq numbers requests within a process run so every log line for one request
// shares an id (ROADMAP §12). A counter — not a random id — is enough to correlate
// lines in `docker logs`; it resets on restart, which is fine.
var reqSeq atomic.Uint64

func nextReqID() string { return "r" + strconv.FormatUint(reqSeq.Add(1), 10) }

// reqID returns the current request's correlation id (empty outside a served
// request, e.g. in tests that bypass logRequests).
func reqID(r *http.Request) string { v, _ := r.Context().Value(ctxReqID).(string); return v }

// reqUser is the slot the access logger hands downstream for requireAuth to fill
// in. Written once, on one goroutine, before the response is written and read
// after ServeHTTP returns — so it needs no lock.
type reqUser struct{ name string }

// noteRequestUser records who this request turned out to be, for the access
// line. A no-op when there is no slot, which is every call from a test that
// builds a request by hand.
func noteRequestUser(r *http.Request, name string) {
	if u, ok := r.Context().Value(ctxReqUser).(*reqUser); ok && u != nil {
		u.name = name
	}
}

// reqSuffix renders the request id for a log line as " (req rNNN)", or "" if none.
func reqSuffix(r *http.Request) string {
	if id := reqID(r); id != "" {
		return " (req " + id + ")"
	}
	return ""
}

const sessionCookie = "tippani_session"

// bearerToken returns the Authorization: Bearer credential and whether the
// header was present at all. A present-but-unusable header ("Bearer", "Bearer ",
// a different scheme) returns ok=true with an empty token, so requireAuth fails
// closed on it rather than quietly falling through to a cookie that happens to
// be attached — a revoked device would otherwise keep working alongside one.
func bearerToken(r *http.Request) (token string, ok bool) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return "", false
	}
	const prefix = "Bearer "
	if len(h) >= len(prefix) && strings.EqualFold(h[:len(prefix)], prefix) {
		return strings.TrimSpace(h[len(prefix):]), true
	}
	return "", true
}

func (s *Server) requireAuth(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The request's job, if it becomes one, belongs to the account resolved
		// below — but only in the database that account was read from. So the
		// generation is read first, before the session is looked up, never after:
		// store.Generation says why that order is the one that fails safe.
		gen := s.Store.Generation()
		job := requestJob(r)
		if job != nil {
			job.Route(r.Pattern)
		}
		var (
			uid     int64
			uname   string
			isAdmin bool
			err     error
		)
		// A native client (mobile/) presents a device token; a browser presents
		// the session cookie. Bearer wins when both are somehow present, so the
		// identity doesn't depend on header ordering.
		if token, present := bearerToken(r); present {
			uid, uname, isAdmin, err = s.Devices.Validate(token)
		} else {
			c, cerr := r.Cookie(sessionCookie)
			if cerr != nil {
				writeErr(w, http.StatusUnauthorized, "not logged in")
				return
			}
			uid, uname, isAdmin, err = s.Sessions.Validate(c.Value)
		}
		if err != nil && !errors.Is(err, auth.ErrInvalidSession) {
			// THE SESSION COULD NOT BE READ, WHICH IS NOT THE SAME AS NO SESSION (#49).
			// Answered 401, the app treats it as signed out and shows the sign-in
			// form to a reader whose cookie is good. 503 with the code beside it is
			// what the app's busy screen listens for, and the request changed nothing.
			olog.Errorf(olog.CodeAuthUnreadable, "%s %s%s: could not read the session: %v",
				r.Method, keptPath(r.URL), reqSuffix(r), err)
			writeErrDetail(w, http.StatusServiceUnavailable,
				"Tippani could not read your sign-in from its database, so this request changed nothing. "+
					"You are still signed in; try again in a minute.",
				map[string]any{"code": string(olog.CodeAuthUnreadable)})
			return
		}
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		noteRequestUser(r, uname)
		if job != nil {
			job.Viewer(uid, uname, gen)
		}
		// A PASSWORD SOMEBODY ELSE CHOSE OPENS ONE DOOR: choosing your own. Until
		// then the admin who set it could sign in as this reader, so the library
		// stays shut; only who-am-I, the change itself, signing out and the reader's
		// own fonts (loaded before any screen) answer — see passwordGateOpen.
		if !passwordGateOpen[r.Pattern] && mustChangePassword(s.Store.DB, uid) {
			writeErr(w, http.StatusForbidden, "choose your own password first")
			return
		}
		ctx := context.WithValue(r.Context(), ctxUserID, uid)
		ctx = context.WithValue(ctx, ctxUsername, uname)
		ctx = context.WithValue(ctx, ctxIsAdmin, isAdmin)
		// And the generation the account was read under, for the queue: a job
		// started, stopped or run again with an id from a file a restore has
		// since replaced is refused rather than filed under whoever holds that id
		// now (jobs.ErrStale; viewer, jobs_handlers.go).
		ctx = context.WithValue(ctx, ctxGen, gen)
		// The bin's retention sweep, at most once a calendar day, from whichever
		// authenticated request is first after midnight. This is the whole scheduler:
		// no ticker, no goroutine, nothing awake on an idle instance (see PurgeTrash).
		// It costs one settings read and a string compare on every other request.
		s.purgeIfNewDay()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// passwordGateOpen is what a session with a temporary password may still reach.
var passwordGateOpen = map[string]bool{
	"GET /auth/me":        true,
	"POST /auth/password": true,
	"POST /auth/logout":   true,
	// The reader's own uploaded faces: the app loads them before any screen,
	// and refusing them only filled the console with 403s.
	"GET /fonts":           true,
	"GET /fonts/{id}/file": true,
}

// requireAdmin is requireAuth plus an is_admin check, for user management.
func (s *Server) requireAdmin(next http.HandlerFunc) http.Handler {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if !isAdmin(r) {
			writeErr(w, http.StatusForbidden, "admin only")
			return
		}
		next(w, r)
	})
}

func userID(r *http.Request) int64    { v, _ := r.Context().Value(ctxUserID).(int64); return v }
func username(r *http.Request) string { v, _ := r.Context().Value(ctxUsername).(string); return v }
func isAdmin(r *http.Request) bool    { v, _ := r.Context().Value(ctxIsAdmin).(bool); return v }

// rebindDB repoints every auth store that caches a *sql.DB at the Store's
// current handle. An in-process restore closes the live database and reopens a
// different file (backup_handlers.go), leaving anything holding the old handle
// pointing at a closed connection — which surfaces as an unexplainable 401
// rather than an error, because a failed lookup is indistinguishable from a
// credential that doesn't exist.
//
// Every future DB-holding struct on Server belongs here too. Sessions was the
// only one for a long time and was rebound inline at both restore exits;
// adding Devices made a single place worth having.
func (s *Server) rebindDB() {
	s.Sessions.DB = s.Store.DB
	s.Devices.DB = s.Store.DB
}

func (s *Server) clientIP(r *http.Request) string {
	if s.TrustedProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			// Trust only the RIGHTMOST entry: a single reverse proxy appends the
			// real client IP to whatever the client already sent, so everything
			// left of the last comma is client-forgeable. Reading the leftmost
			// entry let an attacker rotate a fake IP per request and mint a fresh
			// rate-limiter bucket each time, defeating the login brute-force /
			// bcrypt-DoS protection (PLAN §2).
			if i := strings.LastIndexByte(xff, ','); i >= 0 {
				return strings.TrimSpace(xff[i+1:])
			}
			return strings.TrimSpace(xff)
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ---- helpers ----

// maxCRUDBody caps JSON request bodies; imports have their own 5 MB cap.
const maxCRUDBody = 64 << 10

// decodeBody reads a JSON body (capped at maxCRUDBody) into v.
// On failure it writes a 400 and returns false.
func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	return decodeBodyMax(w, r, v, maxCRUDBody)
}

// decodeBodyMax is decodeBody with a cap the route chose, for the few that take a list the reader can make long.
func decodeBodyMax(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// pathID parses the {id} wildcard.
func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

// nullable maps "" to NULL so the partial unique indexes (isbn/asin/tmdb_id)
// and COALESCE reads behave — an absent value is not an identity.
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullableInt(n int) any {
	if n == 0 {
		return nil
	}
	return n
}

// nullableCount reads a count that arrives as text, where a blank is the only
// "unset" and 0 is a value in its own right: NULL for blank (or unparseable —
// callers validate first), the number otherwise. The counterpart of nullableInt
// for columns where 0 means something, as a dialogue's season does.
func nullableCount(s string) any {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return nil
	}
	return n
}

// nullableMeasure parses a decimal typed into a bulk field and maps blank-or-junk
// to NULL. It is nullableCount's fractional twin, and exists for the same reason:
// three states have to be distinguishable through one field, and a *float64 carries
// only two. Absent is the pointer being nil (the caller checks that); "" is an
// explicit clear; "12.5" is a value.
func nullableMeasure(s string) any {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || f == 0 {
		return nil
	}
	return f
}

// nullableFloat maps 0 to NULL — used for series_index, where "unset" and
// "position 0" are not meaningfully distinct for a reading/watch order.
func nullableFloat(f float64) any {
	if f == 0 {
		return nil
	}
	return f
}

// nullableInt64 maps 0 to NULL for the partial-unique id columns (tmdb_id/tvdb_id).
func nullableInt64(n int64) any {
	if n == 0 {
		return nil
	}
	return n
}

// yearFloor / yearCeil bound a publication or release year.
//
// The floor is negative because a library that exists to keep quotes holds
// things written before the common era, and the old floor of 1000 refused them
// outright — the Meditations and the Analects could not be entered at all. The
// era boundary needs no sentinel: 0 has always meant "absent" here, and there is
// no year 0 between 1 BCE and 1 CE, so -1 is 1 BCE and nothing had to change
// meaning. -4000 is around the earliest thing anyone has a text of.
const (
	yearFloor = -4000
	yearCeil  = 3000
)

// validYear: 0 means absent; anything else must be a plausible year, BCE
// included. Callers that want "does this row have a year" must test `!= 0`, not
// `> 0` — a BCE year is a year, and > 0 reads it as missing.
func validYear(y int) bool { return y == 0 || (y >= yearFloor && y <= yearCeil) }

// hasYear is that test, named, so it cannot be written the wrong way twice.
func hasYear(y int) bool { return y != 0 }

// trimCap trims s and enforces the rune cap on short free-text fields
// (chapter/location/timestamp/character/actor).
func trimCap(s string, max int) (string, bool) {
	s = strings.TrimSpace(s)
	return s, len([]rune(s)) <= max
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeErrDetail answers an error with machine-readable fields beside the
// sentence, for a failure the interface has to describe in its own words rather
// than by matching on English.
//
// The import sniffer is the caller: "that is a Tippani backup" and "that is an
// EPUB" are different advice, and the client cannot pick between them by
// string-matching a message that exists in two languages.
func writeErrDetail(w http.ResponseWriter, status int, msg string, detail map[string]any) {
	reply := map[string]any{"error": msg}
	for k, v := range detail {
		reply[k] = v
	}
	writeJSON(w, status, reply)
}

// writeConflictExisting answers a duplicate-create 409 with the row that
// already occupies the slot, alongside the usual "error" string.
//
// A bare 409 is enough for a browser, where a person can see what happened. It
// strands an offline client: the phone POSTs a queued capture, the connection
// drops before the response arrives, it retries, and cannot tell its own
// earlier POST landing from a genuine clash with a different quote. Dropping
// the capture and reporting a permanent failure are both wrong. With the
// existing row attached, a retry returns what a first success would have, and
// the outbox entry is simply marked done.
func writeConflictExisting(w http.ResponseWriter, msg string, existing any) {
	writeJSON(w, http.StatusConflict, map[string]any{"error": msg, "existing": existing})
}

func (s *Server) spaHandler() http.Handler {
	fileServer := http.FileServerFS(s.Static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		// EVERY FILE IN /assets IS CONTENT-HASHED, AND NONE OF THEM WAS CACHED.
		//
		// Vite names these index-DsRtUZ5f.css, caveat-latin-500-normal-B9SDL8cy.woff2
		// — the hash IS the version, so a changed file is a changed URL and the old
		// one can be kept for a year. This handler sent no Cache-Control, no ETag
		// and no Last-Modified, which leaves a browser with no freshness lifetime
		// and nothing to revalidate against: it refetched the bundle, the
		// stylesheet and every font on essentially every navigation.
		//
		// That is most of what "the app has become sluggish" was on a LAN, and all
		// of what "opening Share takes 2-3 seconds and is not even cached" was:
		// the share card is the only thing in the app that asks for the Bengali,
		// Devanagari and handwriting faces, so opening it fetched a third of a
		// megabyte of fonts, and did it again the next time.
		//
		// index.html is deliberately NOT in here. It is the one file whose name
		// never changes, so it is also the one that must be revalidated — it is
		// what tells the browser which hashed bundle to ask for next.
		if strings.HasPrefix(p, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		if _, err := fs.Stat(s.Static, p); err != nil {
			// A MISSING FILE IS A 404, AND ONLY A ROUTE FALLS BACK.
			//
			// The fallback exists for the client-side router: /library, /quotes,
			// /library/12 are not files and have to be answered with the app. It was
			// applied to EVERYTHING missing, which meant a request for
			// /assets/index-abc123.js that was not in the bundle got index.html —
			// 200, Content-Type text/html — and the browser refused to execute HTML
			// as a module and rendered nothing. No error in the log, no failing
			// health check, no clue in the response status. A blank page.
			//
			// That is what a broken frontend build looked like from the outside, and
			// the fallback is why it looked like nothing at all. A path with an
			// extension is a claim about a file: if the file is absent, say so.
			// None of this app's routes contain a dot (see routes.js), so the test
			// is safe as well as cheap.
			if path.Ext(p) != "" {
				http.NotFound(w, r)
				return
			}
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}
