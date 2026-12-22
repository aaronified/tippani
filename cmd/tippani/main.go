// Tippani (ṭippaṇī, टिप्पणी: a marginal annotation) — self-hosted book
// annotations. See docs/wiki/Design-decisions.md.
//
// Usage:
//
//	tippani serve                 start the server (default)
//	tippani user add <name>       create a user (password read from stdin)
//	tippani user passwd <name>    reset a user's password (stdin)
//	tippani user del <name>       delete a user and their data
//	tippani healthcheck           probe /healthz; exit 0 if healthy (Docker HEALTHCHECK)
//	tippani version               print the build version and exit
//
// Configuration (env):
//
//	TIPPANI_BIND           listen address        (default 127.0.0.1:8080)
//	TIPPANI_DATA           data directory        (default ./data)
//	TIPPANI_TLS_CERT       PEM certificate path — with TIPPANI_TLS_KEY, serve HTTPS directly
//	TIPPANI_TLS_KEY        PEM private-key path  (both or neither; pair hot-reloads on change)
//	TIPPANI_COOKIE_SECURE  "1" when TLS-fronted  (default 0; implied when TLS_CERT/KEY are set)
//	TIPPANI_TRUSTED_PROXY  "1" to trust X-Forwarded-For (default 0)
//	TIPPANI_FORWARD_AUTH_USER_HEADER  sign in by your proxy: the header that names the reader (Authelia: Remote-User). Off when empty.
//	TIPPANI_FORWARD_AUTH_PROXIES      the proxy's IPs or CIDRs, comma separated; the header is trusted from these and nowhere else
//	TIPPANI_FORWARD_AUTH_CREATE       "1" to make an account for a name Tippani does not know (default 0)
//	TIPPANI_DOCKER_HOST    Engine API for one-click updates: tcp://host:port (socket proxy) or unix:///path
//	TIPPANI_DOCKER_SOCK    Engine API unix-socket path (default /var/run/docker.sock; DOCKER_HOST wins)
//	TIPPANI_LOG_LEVEL      "debug" for verbose [trace] logs (default info/quiet)
//
// Metadata API keys (TMDB, TheTVDB, Google Books) are configured in-app
// (Settings → metadata keys) — there are no metadata-key env vars. TMDB also has
// the optional built-in slot below for shipping a shared app key.
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"tippani/internal/auth"
	"tippani/internal/buildinfo"
	"tippani/internal/httpapi"
	"tippani/internal/i18n"
	"tippani/internal/jobs"
	"tippani/internal/olog"
	"tippani/internal/outbound"
	"tippani/internal/store"
	"tippani/web"
)

func main() {
	// Log level for the whole process: TIPPANI_LOG_LEVEL=debug turns on the gated
	// [trace] per-operation logging (ROADMAP §12); anything else stays quiet.
	olog.SetLevel(os.Getenv("TIPPANI_LOG_LEVEL"))
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "serve":
		serve()
	case "user":
		userCmd(args[1:])
	case "notify":
		notifyCmd(args[1:])
	case "healthcheck":
		healthcheck()
	case "version":
		fmt.Println(buildinfo.Version)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		os.Exit(2)
	}
}

// healthcheck probes GET /healthz and exits 0 when healthy, non-zero otherwise.
// It is the container HEALTHCHECK command: the distroless image has no shell or
// curl, so the binary checks itself. It dials the loopback interface on the
// configured port (TIPPANI_BIND may be 0.0.0.0, which isn't a valid dial target).
// Healthy means a request arriving now could reach the database (see handleHealthz);
// an unhealthy answer's reason is printed, so `docker inspect` shows it.
func healthcheck() {
	host, port, err := net.SplitHostPort(envOr("TIPPANI_BIND", "127.0.0.1:8080"))
	if err != nil {
		host, port = "127.0.0.1", "8080"
	}
	switch host {
	case "", "0.0.0.0", "::": // SplitHostPort strips brackets, so [::] arrives as "::"
		host = "127.0.0.1"
	}
	// When the server itself terminates TLS (TIPPANI_TLS_CERT set), the probe
	// must speak https. InsecureSkipVerify is fine HERE and only here: this is
	// a liveness check against our own loopback port — the cert names the LAN
	// host, not 127.0.0.1, and identity isn't what's being probed.
	scheme := "http"
	client := &http.Client{Timeout: 3 * time.Second}
	if os.Getenv("TIPPANI_TLS_CERT") != "" {
		scheme = "https"
		client.Transport = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	}
	url := scheme + "://" + net.JoinHostPort(host, port) + "/healthz"
	resp, err := client.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// The reason is in the body (a TIP-HEALTH code and the pool's counts), and
		// Docker keeps a check's output in `docker inspect`, so it is printed.
		why, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		fmt.Fprintf(os.Stderr, "healthcheck: unhealthy (status %d): %s\n", resp.StatusCode, strings.TrimSpace(string(why)))
		os.Exit(1)
	}
}

func openStore() (*store.Store, string) {
	dataDir := envOr("TIPPANI_DATA", "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		if advice := dataDirAdvice(filepath.Dir(dataDir)); advice != "" {
			log.Fatalf("create data dir: %v\n  %s", err, advice)
		}
		log.Fatalf("create data dir: %v", err)
	}
	st, err := store.Open(filepath.Join(dataDir, "tippani.db"))
	if err != nil {
		// The most common cause is a data directory the process cannot write
		// to, and SQLite's own words for it name neither the directory nor the
		// fix. See dataDirAdvice.
		if advice := dataDirAdvice(dataDir); advice != "" {
			log.Fatalf("open db: %v\n  %s", err, advice)
		}
		log.Fatalf("open db: %v", err)
	}
	if err := st.Migrate(); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	// Startup health: a structural corruption sweep of the whole DB file
	// (alerted loudly on stdout+stderr if the image is malformed), then an
	// FTS-index check that self-heals any corrupt full-text index by rebuilding
	// it from the intact base tables — so search recovers on the next boot
	// instead of 500ing until someone notices.
	st.CheckIntegrity()
	st.RepairFTS()
	return st, dataDir
}

// defaultTMDBKey is Tippani's registered TMDB credential, embedded
// Jellyfin-style so installs work without configuration: TMDB permits
// open-source apps shipping their app key (attribution required, see README)
// and rate-limits per client IP, so a shared key never pools into one quota.
// Resolution order per request (PLAN §6): Settings-saved custom key >
// this built-in > none. (No env slot — the key is managed in-app.)
//
// A VAR AND NOT A CONST, AND EMPTY IN THE SOURCE ON PURPOSE. It is filled at
// BUILD time — `-ldflags "-X main.defaultTMDBKey=…"`, which only works on a
// string variable — so the credential lives in a CI secret rather than in a
// public repository. A local `make build` produces a binary with no built-in,
// which is the honest default for a fork: lookups answer 503 until a key is
// saved in Settings, and manual entry has always worked regardless.
//
// WHAT THIS DOES AND DOES NOT BUY. It keeps the token out of the source, out of
// every clone and out of the git history. It does NOT make it secret in a
// released binary — anything embedded can be read back out of one — which is why
// the credential to ship is a v4 READ ACCESS TOKEN and not a v3 API key: the
// read token cannot write to the account it belongs to (TMDB's write operations
// take a per-user access token), so the worst an extracted copy buys is the
// quota, which is rate-limited per client IP anyway. metadata.TMDB detects which
// of the two it has been given — a JWT goes in the Authorization header, a v3
// key on the query string — so both forms work here with no further change.
var defaultTMDBKey = ""

// defaultTVDBKey is the same slot for TheTVDB, and it exists for the same reason:
// a fresh install should be able to look a film up before anybody has been to
// Settings. Filled at build time from a CI secret (`-X main.defaultTVDBKey=…`),
// empty in a locally built binary, and overridden by a key saved in Settings.
//
// NO PIN GOES WITH IT. TheTVDB's free user-supported key needs the subscriber's
// PIN, which is a PERSON's — it stands for their subscription and is not ours to
// ship — so the credential that can be bundled is a project key, which
// authenticates on its own. A reader with the free kind saves both halves in
// Settings and their key wins over this one.
var defaultTVDBKey = ""

func serve() {
	// THE KEPT LOG STARTS BEFORE THE STORE DOES. The logbook buffers until it is
	// given the store, so the lines openStore writes — the migrations, the
	// integrity sweep, an FTS repair — are in Settings › Jobs › System logs too,
	// and those are the lines somebody opens it after a bad boot to read. The
	// sink takes this package's olog lines; the tee takes package log's (the boot
	// and shutdown lines here, and the handlers that still use it), and the
	// terminal keeps every line it had.
	lb := jobs.NewLogbook()
	olog.SetSink(func(e olog.Entry) { lb.System(e.Level, e.Code, e.Line) })
	log.SetOutput(io.MultiWriter(os.Stderr, olog.StdWriter()))

	// No deferred Close: shutdown closes the store, within Docker's grace, and it
	// is the one way serve returns (every other exit is a log.Fatal, which runs
	// no defers).
	st, dataDir := openStore()
	lb.Attach(st)
	// Every outward call, refused or not, is a line in the log of whoever made it.
	outbound.SetObserver(lb.Outbound)
	// The queue. Boot settles what the last run left — here and ONLY here: the
	// command-line tools open this same store beside a live server, and Boot
	// there would mark that server's running job interrupted under it.
	runner := jobs.NewRunner(st, lb, jobs.Options{})
	if err := runner.Boot(); err != nil {
		olog.Errorf(olog.CodeJobRecord, "[jobs] settling the jobs the last run left: %v", err)
	}
	// Covers and posters are downloaded once and served locally from
	// <DataDir>/MediaCover (PLAN §6; *arr-style, §9 of the UI instructions).
	// Migrate the pre-rename covers/ directory in place, once.
	mediaDir := filepath.Join(dataDir, "MediaCover")
	if _, err := os.Stat(mediaDir); os.IsNotExist(err) {
		if oldDir := filepath.Join(dataDir, "covers"); dirExists(oldDir) {
			if err := os.Rename(oldDir, mediaDir); err != nil {
				log.Fatalf("migrate covers dir: %v", err)
			}
			log.Printf("migrated cover store %s -> %s", oldDir, mediaDir)
		}
	}
	if err := os.MkdirAll(mediaDir, 0o700); err != nil {
		log.Fatalf("create MediaCover dir: %v", err)
	}
	// A crash mid-backup/restore can leave staging dirs behind; sweep them.
	// The .pre-restore-<ts> safety copy is deliberately kept (troubleshoot.md).
	httpapi.CleanupBackupStaging(dataDir)
	// And a picture download a crash cut short leaves its temp file; so sweep that.
	httpapi.CleanupDownloads(dataDir)

	// <DataDir>/Locales, with the translation template in it. Answers the
	// question the folder could not: where do my translations go. Never fatal —
	// a read-only mount or a directory owned by another uid costs the template
	// and nothing else, and the app has always run with no Locales at all.
	if path, wrote, err := i18n.EnsureTemplate(dataDir); err != nil {
		log.Printf("locale template: %v (the app runs without it; add a language by hand in %s)", err, filepath.Join(dataDir, i18n.DirName))
	} else if wrote {
		log.Printf("wrote locale template %s — copy it to fr.txt (or your own code) and translate the copy", path)
	}

	dist, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		log.Fatalf("embedded frontend: %v", err)
	}

	// Native HTTPS (opt-in): both TIPPANI_TLS_CERT and TIPPANI_TLS_KEY, or
	// neither — one without the other is a misconfiguration worth failing loud
	// on, not a silent fall-back to plain HTTP.
	certPath, keyPath := os.Getenv("TIPPANI_TLS_CERT"), os.Getenv("TIPPANI_TLS_KEY")
	tlsOn := certPath != "" || keyPath != ""
	if tlsOn && (certPath == "" || keyPath == "") {
		log.Fatal("TIPPANI_TLS_CERT and TIPPANI_TLS_KEY must be set together (got only one)")
	}
	// Serving TLS ourselves means every connection is HTTPS, so the session
	// cookie is safe to mark Secure without the operator remembering the env.
	cookieSecure := os.Getenv("TIPPANI_COOKIE_SECURE") == "1" || tlsOn

	srv := httpapi.New(st, dist,
		dataDir,
		cookieSecure,
		os.Getenv("TIPPANI_TRUSTED_PROXY") == "1",
	)
	configureOutside(srv)
	srv.TMDBBuiltin = defaultTMDBKey // last fallback before 503 (key otherwise set in Settings)
	srv.TVDBBuiltin = defaultTVDBKey // ditto for TheTVDB, which is the default film/show source
	srv.Jobs, srv.Logbook = runner, lb
	// The kinds a person can start, on the queue before the first request.
	srv.RegisterJobKinds()
	// The 15-minute run (ADR-0937, ADR-0962): queues a sync for each reader connected to Audiobookshelf and each connected to
	// Grimmory, on one clock, and is stopped first at shutdown.
	stopABS := srv.StartSchedule(0)
	// The uploads waiting for their imports: kept for the ones Boot just marked
	// interrupted, so they can be run again, and gone for everything else.
	srv.SweepSpool()

	// One-shot: hand the starter stickers to the accounts that existed before
	// they shipped, so an upgrade opens the same box a fresh install does. Not a
	// migration — it writes image files into the cover store, which is the
	// server's business rather than the schema's. Runs once per instance.
	srv.BackfillDefaultStickers()

	// The bin's retention sweep, once at boot. It also runs at most once a day from
	// the first request after midnight (purgeIfNewDay) — no ticker and no goroutine,
	// so nothing is expiring on an instance that is switched off, which is the
	// honest reading of "30 days" on a box that sleeps.
	srv.PurgeTrash()

	// Identity + one-line config summary at boot so `docker logs` shows the
	// running version and what's wired without leaking secrets (presence only).
	// Per-request lines follow (logRequests).
	log.Printf("tippani %s (%s)", buildinfo.Version, buildinfo.Image())
	log.Printf("config: data=%s tmdb(builtin=%t) tls=%t cookie_secure=%t trusted_proxy=%t oidc=%t pushover_token=%t",
		dataDir, defaultTMDBKey != "", tlsOn,
		cookieSecure, os.Getenv("TIPPANI_TRUSTED_PROXY") == "1", srv.OIDC.Enabled(), srv.PushoverToken != "")

	bind := envOr("TIPPANI_BIND", "127.0.0.1:8080") // localhost-only by default (PLAN §2)
	httpServer := &http.Server{
		Addr:              bind,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		// Go's default is 1 MB of headers. Nothing this app is sent needs more
		// than a cookie, a bearer token and a few short headers, and every
		// request is now kept in the log: a megabyte of path and query is a
		// megabyte a stranger can make the log hold per request.
		MaxHeaderBytes: 64 << 10,
		// net/http's own lines (a handler's panic, a failed TLS handshake) go
		// through olog rather than the standard logger, which would keep every one
		// at info: a panic is an error, and a stream of scanners' handshakes is not
		// worth the middle of the log. olog.ServerLog says where each goes.
		ErrorLog: olog.ServerLog(),
	}
	if tlsOn {
		reloader, err := newCertReloader(certPath, keyPath)
		if err != nil {
			log.Fatalf("load TLS cert/key: %v", err)
		}
		httpServer.TLSConfig = &tls.Config{
			GetCertificate: reloader.GetCertificate,
			MinVersion:     tls.VersionTLS12,
		}
	}
	// Graceful shutdown. `docker stop` and the Watchtower self-updater send
	// SIGTERM, then SIGKILL after a grace period (~10s by default). Without a
	// handler the Go runtime terminates immediately: the store is never closed
	// and the WAL is left un-checkpointed, so an unclean kill on a volume that
	// doesn't guarantee fsync ordering can tear the WAL and corrupt the search
	// indexes on the next boot. shutdown (below) stops the queue, drains in-flight
	// requests, writes the last log lines, folds the WAL back into the main file
	// and closes the store — all inside the grace period.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	serveErr := make(chan error, 1)
	go func() {
		if tlsOn {
			log.Printf("tippani listening on https://%s", bind)
			// Cert/key paths live in the TLSConfig's GetCertificate hook (with
			// hot-reload), so the arguments here are deliberately empty.
			if err := httpServer.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
				serveErr <- err
			}
			return
		}
		log.Printf("tippani listening on http://%s", bind)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		log.Fatal(err)
	case sig := <-stop:
		log.Printf("received %s — shutting down gracefully", sig)
		shutdown(httpServer, runner, lb, st, stopABS)
	}
}

// shutdownBudget is how long shutdown's steps may take in all, the checkpoint's
// wait for the lock included: Docker's ten-second grace, less a second for closing
// the database and exiting. Each step has a budget of its own too, which is all
// it takes when nothing is stuck. The whole is what holds when something is.
const shutdownBudget = 9 * time.Second

// shutdown stops the server in the one order that loses nothing it can keep, and
// all of it inside Docker's ten-second grace:
//
//  1. The queue. New jobs are refused and the running one is asked to stop after
//     the item in hand; after 3 s its context is cancelled, so its outward calls
//     abort, and after 1 s more a job still not back is marked interrupted. First,
//     because a job is the longest thing running and the only one that writes
//     for minutes, and its end should be recorded while the database is open.
//  2. The requests: 4 s to finish, then the connections are closed.
//  3. The last log lines: 1 s to write what the first two steps logged, and then
//     the logbook stops keeping lines. It closes rather than only flushing, so a
//     line logged after this (the checkpoint's own) goes to the terminal alone
//     and never wakes a writer against the pool closed next.
//  4. The log pool, which has nothing left to write, or 1 s for the write it is
//     still waiting on.
//  5. The checkpoint, with no pool left that could add to the WAL behind it: 2 s
//     for a writer to finish, then as much as can be folded back without it.
//  6. Both pools, for what is left of the grace, and then the process exits
//     whether they closed or not.
//
// THE STEPS ADD UP TO MORE THAN THE GRACE, AND ONE DEADLINE HOLDS THEM TO IT.
// Every wait above is bounded by its own budget and by shutdownBudget from the
// signal, whichever ends first, and that includes the waits nobody counted. When
// another connection held SQLite's lock (an abandoned job, a handler Close did
// not stop), the queue's two last writes and the log pool's in-flight write each
// used to wait busy_timeout (5 s) before giving up, which put the checkpoint's
// start past Docker's SIGKILL — the torn WAL this sequence exists to prevent —
// and the checkpoint then waited 5 s more itself. A step that runs out does not
// stop the ones after it; the checkpoint always runs, however late, because what
// it folds back is what a kill could tear.
func shutdown(httpServer *http.Server, runner *jobs.Runner, lb *jobs.Logbook, st *store.Store, stopABS func()) {
	end := time.Now().Add(shutdownBudget)
	// Before the queue closes, so the timer cannot queue a job into a queue that is stopping.
	stopABS()
	// within is d, or what is left of the whole, whichever is less; at least
	// floor, for a step that must run even when nothing is left.
	within := func(d, floor time.Duration) time.Duration {
		return max(min(d, time.Until(end)), floor)
	}

	ctx, cancel := context.WithTimeout(context.Background(), within(3*time.Second, 0))
	if err := runner.Close(ctx); err != nil {
		olog.Errorf(olog.CodeJobRecord, "[jobs] stopping the queue: %v", err)
	}
	cancel()

	ctx, cancel = context.WithTimeout(context.Background(), within(4*time.Second, 0))
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown timed out (%v) — forcing close", err)
		_ = httpServer.Close()
	}
	cancel()

	ctx, cancel = context.WithTimeout(context.Background(), within(time.Second, 0))
	if err := lb.Close(ctx); err != nil {
		olog.Errorf(olog.CodeLogShutdown, "the last log lines were not all kept in the database: %v", err)
	}
	cancel()

	if err := st.CloseLog(within(time.Second, 100*time.Millisecond)); err != nil {
		olog.Alertf("closing the log pool on shutdown returned: %v (continuing to the checkpoint)", err)
	}
	if err := st.CheckpointWithin(within(2*time.Second, 100*time.Millisecond)); err != nil {
		olog.Errorf(olog.CodeStoreCheckpoint, "wal checkpoint on shutdown failed: %v (db still valid; WAL replays on reopen)", err)
	} else {
		log.Printf("wal checkpointed into main database — clean shutdown")
	}

	// Close waits for every statement still running, a job's or a handler's
	// that nothing stopped, and for the log pool's last write; none of that may
	// hold the process past the grace. The checkpoint has run, so leaving
	// without it leaves nothing the next open does not fold back.
	closed := make(chan error, 1)
	go func() { closed <- st.Close() }()
	t := time.NewTimer(max(time.Until(end.Add(700*time.Millisecond)), 0))
	defer t.Stop()
	select {
	case <-closed:
	case <-t.C:
		log.Printf("the database was still busy after the checkpoint; exiting without waiting for it (the next start folds back what is left)")
	}
}

// configureOutside reads the settings for the three things that reach outside
// the app — single sign-on and Pushover — from the environment. Shared by
// serve and notify so the two cannot read them differently.
func configureOutside(srv *httpapi.Server) {
	if iss := os.Getenv("TIPPANI_OIDC_ISSUER"); iss != "" {
		srv.OIDC = &auth.OIDC{
			Issuer:       iss,
			ClientID:     os.Getenv("TIPPANI_OIDC_CLIENT_ID"),
			ClientSecret: os.Getenv("TIPPANI_OIDC_CLIENT_SECRET"),
			RedirectURL:  os.Getenv("TIPPANI_OIDC_REDIRECT_URL"),
			Name:         os.Getenv("TIPPANI_OIDC_NAME"),
			Scopes:       strings.Fields(os.Getenv("TIPPANI_OIDC_SCOPES")),
		}
		if srv.OIDC.ClientID == "" {
			log.Fatal("TIPPANI_OIDC_ISSUER is set but TIPPANI_OIDC_CLIENT_ID is not")
		}
	}
	srv.OIDCAutoCreate = os.Getenv("TIPPANI_OIDC_AUTO_CREATE") == "1"
	// Sign-in by the proxy's header: off unless the header, the trusted-proxy switch and the proxy's address are all set.
	if fa, err := httpapi.ParseForwardAuth(os.Getenv("TIPPANI_FORWARD_AUTH_USER_HEADER"), os.Getenv("TIPPANI_FORWARD_AUTH_PROXIES"),
		os.Getenv("TIPPANI_FORWARD_AUTH_CREATE") == "1", os.Getenv("TIPPANI_TRUSTED_PROXY") == "1"); err != nil {
		olog.Errorf(olog.CodeForwardAuth, "[forward-auth] left off: %v", err)
	} else if fa != nil {
		srv.FwdAuth = fa
		log.Printf("forward-auth: on, trusting %q from %d proxy address(es), create=%t", fa.UserHeader, len(fa.Proxies), fa.Create)
	}
	srv.OIDCLinkByUsername = os.Getenv("TIPPANI_OIDC_LINK_USERNAME") == "1"
	srv.PushoverToken = os.Getenv("TIPPANI_PUSHOVER_TOKEN")
}

// notifyCmd is the host-cron half of Pushover: the app has no timer of its
// own (CLAUDE.md's invariants), so the operator's cron runs this once a day.
//
//	tippani notify daily [-offset MINUTES]
//
// offset is the readers' UTC offset in minutes, as the browser sends it; it
// defaults to this process's local zone, so TZ=Asia/Kolkata on the container
// is enough. Running it twice in a day sends once.
func notifyCmd(args []string) {
	if len(args) < 1 || args[0] != "daily" {
		fmt.Fprintln(os.Stderr, "usage: tippani notify daily [-offset MINUTES]")
		os.Exit(2)
	}
	_, secs := time.Now().Zone()
	offset := secs / 60
	if len(args) == 3 && args[1] == "-offset" {
		n, err := strconv.Atoi(args[2])
		if err != nil || n < -720 || n > 840 {
			log.Fatal("-offset must be minutes between -720 and 840")
		}
		offset = n
	} else if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: tippani notify daily [-offset MINUTES]")
		os.Exit(2)
	}
	st, dataDir := openStore()
	defer st.Close()
	// THE DAILY DECK IS A JOB LIKE ANY OTHER THAT LOOKS OUTWARD, so it is kept
	// like one: a notify.daily job with a line per reader and every Pushover
	// call it made, in Settings › Jobs where the server's own jobs are. This
	// process is not the server, so it brings its own logbook and observer onto
	// the same database; and it never calls the runner's Boot, which would mark
	// a live server's running job interrupted. It belongs to no account (the
	// operator's cron started it), so only an admin sees it.
	lb := jobs.NewLogbook()
	lb.Attach(st)
	outbound.SetObserver(lb.Outbound)
	job := &cliJob{}
	started := time.Now()
	srv := httpapi.New(st, nil, dataDir, false, false)
	configureOutside(srv)
	results, err := srv.SendDailyDecks(jobs.WithRecorder(context.Background(), job), offset)
	for _, r := range results {
		line := fmt.Sprintf("%s: not sent — %s", r.Username, r.Skipped)
		if r.Sent {
			line = fmt.Sprintf("%s: sent (%d cards)", r.Username, r.Cards)
		}
		fmt.Println(line)
		job.Log(jobs.LevelInfo, "%s", line)
	}
	row := jobs.Row{Kind: "notify.daily", State: jobs.StateSucceeded, Created: started, Finished: time.Now()}
	if err != nil {
		row.State, row.Error = jobs.StateFailed, err.Error()
	}
	lb.InRequest(row, job.lines)
	// Before exiting, and before log.Fatalf below, which skips every defer.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if cerr := lb.Close(ctx); cerr != nil {
		olog.Errorf(olog.CodeLogShutdown, "notify daily: its job's log was not all kept: %v", cerr)
	}
	cancel()
	if err != nil {
		log.Fatalf("notify daily: %v", err)
	}
}

// cliJob is a command's job while it runs: the lines logged into it, held until
// the command hands the finished row to the logbook. A server request has
// jobs.Lazy for this, whose end is an HTTP status; a command's end is its error.
type cliJob struct {
	mu    sync.Mutex
	lines []jobs.Line
}

func (c *cliJob) Log(level, format string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lines = append(c.lines, jobs.Line{At: time.Now(), Level: level, Text: fmt.Sprintf(format, args...)})
}

// Subject is a no-op: the daily deck is about every reader at once.
func (c *cliJob) Subject(string) {}

func userCmd(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: tippani user add|passwd|del <username>")
		os.Exit(2)
	}
	action, name := args[0], args[1]
	st, dataDir := openStore()
	defer st.Close()

	switch action {
	case "add":
		hash := readPasswordHash()
		// The first user becomes the admin (same rule as first-run onboarding),
		// so a CLI-bootstrapped instance always has someone who can manage users.
		if _, err := st.DB.Exec(
			// Anyone after the first is given a password by the operator, so it is
			// temporary; the first account is the operator's own.
			`INSERT INTO users (username, password_hash, is_admin, must_change_password)
			 SELECT ?, ?, CASE WHEN NOT EXISTS (SELECT 1 FROM users) THEN 1 ELSE 0 END,
			        CASE WHEN EXISTS (SELECT 1 FROM users) THEN 1 ELSE 0 END`,
			name, hash,
		); err != nil {
			log.Fatalf("add user: %v", err)
		}
		var admin bool
		_ = st.DB.QueryRow(`SELECT is_admin FROM users WHERE username = ?`, name).Scan(&admin)
		if admin {
			fmt.Printf("user %q created (admin)\n", name)
		} else {
			fmt.Printf("user %q created\n", name)
		}
	case "passwd":
		hash := readPasswordHash()
		res, err := st.DB.Exec(
			// A reset is a password the operator knows: temporary until its owner
			// picks their own.
			`UPDATE users SET password_hash = ?, password_unknown = 0, must_change_password = 1 WHERE username = ?`, hash, name,
		)
		if err != nil {
			log.Fatalf("passwd: %v", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			log.Fatalf("no such user %q", name)
		}
		fmt.Printf("password updated for %q\n", name)
	case "del":
		// Collect the user's cover/poster filenames before the cascade removes
		// their rows, so we can delete the now-orphaned files (mirrors the in-app
		// admin delete). Names are server-generated; filepath.Base guards anyway.
		var covers []string
		if rows, err := st.DB.Query(
			`SELECT cover_path FROM books WHERE user_id = (SELECT id FROM users WHERE username = ?) AND cover_path IS NOT NULL
			 UNION ALL
			 SELECT poster_path FROM movies WHERE user_id = (SELECT id FROM users WHERE username = ?) AND poster_path IS NOT NULL`,
			name, name); err == nil {
			for rows.Next() {
				var f string
				if rows.Scan(&f) == nil && f != "" {
					covers = append(covers, f)
				}
			}
			rows.Close()
		}
		res, err := st.DB.Exec(`DELETE FROM users WHERE username = ?`, name)
		if err != nil {
			log.Fatalf("del: %v", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			log.Fatalf("no such user %q", name)
		}
		for _, f := range covers {
			_ = os.Remove(filepath.Join(dataDir, "MediaCover", filepath.Base(f))) // best-effort
			httpapi.RemoveCoverThumbs(dataDir, filepath.Base(f))
		}
		fmt.Printf("user %q deleted (books/annotations cascade)\n", name)
	default:
		fmt.Fprintln(os.Stderr, "usage: tippani user add|passwd|del <username>")
		os.Exit(2)
	}
}

// readPasswordHash reads one line from stdin and bcrypts it.
// Interactive input echoes; pipe it to avoid that:
//
//	printf '%s' "$PASS" | tippani user add alice
func readPasswordHash() string {
	fmt.Fprint(os.Stderr, "password: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		log.Fatalf("read password: %v", err)
	}
	pw := strings.TrimRight(line, "\r\n")
	if len(pw) < 8 {
		log.Fatal("password must be at least 8 characters")
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}
	return hash
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
