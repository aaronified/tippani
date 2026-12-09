package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"tippani/internal/auth"
	"tippani/internal/buildinfo"
	"tippani/internal/i18n"
	"tippani/internal/store"
)

const maxAuthBody = 4 << 10 // 4 KiB is plenty for credentials

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBody)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Username == "" || req.Password == "" {
		writeErr(w, http.StatusBadRequest, "username and password required")
		return
	}
	if !s.loginLimiter.Allow(s.clientIP(r) + "|" + req.Username) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; try again later")
		return
	}

	var id int64
	var hash string
	err := s.Store.DB.QueryRow(
		`SELECT id, password_hash FROM users WHERE username = ?`, req.Username,
	).Scan(&id, &hash)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		auth.CheckPasswordDummy(req.Password) // equalize timing
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	case err != nil:
		internalError(w, r, "look up user", err)
		return
	}
	if !auth.CheckPassword(hash, req.Password) {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	// Switching accounts from Profile logs in over a session that is still valid,
	// and startSession only overwrites the COOKIE — the old row would sit in the
	// sessions table until it expired, reachable by anyone who had the token.
	// Retire it here, after the password check, so a failed switch leaves the
	// session you are still using alone.
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		_ = s.Sessions.Delete(c.Value)
	}

	s.startSession(w, r, id, req.Username)
}

// startSession creates a session, sets the cookie, and writes {username}.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, id int64, uname string) {
	token, err := s.Sessions.Create(id)
	if err != nil {
		internalError(w, r, "create session", err)
		return
	}
	http.SetCookie(w, s.sessionCookie(token, int(auth.SessionLifetime.Seconds())))
	writeJSON(w, http.StatusOK, map[string]string{"username": uname})
}

// handleStatus is public: it tells the SPA whether first-run onboarding is
// still open (no users yet) so it can show the "create admin" screen. While it
// is, the kept backup archive (if an operator dropped one into <data>/backups)
// is surfaced too, so onboarding can offer restore-instead-of-signup — never
// afterwards, when backup existence is admin-only knowledge.
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	var n int
	if err := s.Store.DB.QueryRow(`SELECT count(*) FROM users`).Scan(&n); err != nil {
		internalError(w, r, "count users", err)
		return
	}
	resp := map[string]any{"needs_onboarding": n == 0, "oidc": s.oidcStatus(), "forward_auth": s.forwardAuthStatus(r)}
	if n == 0 {
		resp["backup"] = nil
		if name, info := s.newestBackup(); name != "" {
			// Includes how the archive is keyed, so onboarding can ask for the
			// right credential instead of guessing. For an account-keyed archive
			// that means the account NAME appears on an unauthenticated endpoint —
			// acceptable here and nowhere else: this branch only runs while the
			// users table is empty, the operator is the person who put the archive
			// there, and without the name they cannot be told whose password to
			// type. It stops being reported the moment an account exists.
			resp["backup"] = s.backupMetaAt(s.backupsDir(), name, info)
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleSignup creates the first user (the admin) during onboarding. It only
// succeeds while the users table is empty; afterwards the admin adds users
// in-app (PLAN §2). The insert is atomic, so concurrent onboarding requests
// can't create two admins.
func (s *Server) handleSignup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBody)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "username and password required")
		return
	}
	// Rate-limit this unauthenticated route so it can't be used to pin CPU via
	// repeated bcrypt hashing during the (brief) onboarding window.
	if !s.loginLimiter.Allow(s.clientIP(r) + "|signup") {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; try again later")
		return
	}
	uname, ok := normalizeUsername(req.Username)
	if !ok {
		writeErr(w, http.StatusBadRequest, "username required")
		return
	}
	if msg := passwordProblem(req.Password); msg != "" {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	// Serialize the whole check→hash→insert against an in-progress onboarding
	// restore (POST /auth/restore, which holds backupMu across its swap). Without
	// this, a signup could commit an admin during a slow restore that then swaps
	// the DB and discards it; the restore's late users-empty re-guard only closes
	// the race because a signup can't commit while the lock is held. TryLock so a
	// running restore returns a clean 409 instead of blocking for minutes.
	if !s.backupMu.TryLock() {
		writeErr(w, http.StatusConflict, "a restore is running; try again shortly")
		return
	}
	defer s.backupMu.Unlock()
	// Cheap check before the expensive hash: once any user exists onboarding is
	// closed, so don't spend bcrypt on a request we're going to reject.
	var exists bool
	if err := s.Store.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM users)`).Scan(&exists); err != nil {
		internalError(w, r, "check for existing users", err)
		return
	}
	if exists {
		writeErr(w, http.StatusForbidden, "onboarding is closed; ask an admin to add you")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		internalError(w, r, "hash password", err)
		return
	}
	// The INSERT ... WHERE NOT EXISTS stays as the atomic guard: if a concurrent
	// signup won the race after the check above, this inserts nothing.
	res, err := s.Store.DB.Exec(
		`INSERT INTO users (username, password_hash, is_admin)
		 SELECT ?, ?, 1 WHERE NOT EXISTS (SELECT 1 FROM users)`,
		uname, hash,
	)
	if err != nil {
		internalError(w, r, "create admin user", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeErr(w, http.StatusForbidden, "onboarding is closed; ask an admin to add you")
		return
	}
	id, _ := res.LastInsertId()
	if s.SeedNewUsers {
		seedDefaultTags(s.Store.DB, id) // starter tag vocabulary (v3)
		s.seedDefaultStickers(id)       // and the starter seals (see seed_stickers.go)
	}
	s.startSession(w, r, id, uname)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	// The proxy signs the reader straight back in, so ending the session here would look like nothing happened.
	if st, ok := fwdOf(r); ok && st.State == fwdSignedIn {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "forward_auth": true, "words": signedInByProxyWords})
		return
	}
	if c, err := r.Cookie(sessionCookie); err == nil {
		_ = s.Sessions.Delete(c.Value)
	}
	http.SetCookie(w, s.sessionCookie("", -1))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	p, err := s.loadPrefs(userID(r))
	if err != nil {
		internalError(w, r, "load prefs", err)
		return
	}
	var avatar string
	var linked bool
	_ = s.Store.DB.QueryRow(`SELECT avatar_path, oidc_subject IS NOT NULL FROM users WHERE id = ?`, userID(r)).Scan(&avatar, &linked)
	writeJSON(w, http.StatusOK, map[string]any{
		"id":          userID(r),
		"username":    username(r),
		"is_admin":    isAdmin(r),
		"preferences": p,
		"avatar_path": avatar,
		// Single sign-on: whether the provider is configured, and whether this
		// account is linked to it — the Settings row needs both.
		"oidc":        s.oidcStatus(),
		"oidc_linked": linked,
		// Signed in by the reverse proxy: Log out gives way to words (forward_auth.go).
		"forward_auth": s.forwardAuthStatus(r),
		// Set when an admin chose this account's password; the app shows nothing
		// but "choose your own" until it is cleared (requireAuth enforces it).
		"must_change_password": mustChangePassword(s.Store.DB, userID(r)),
		"version":              buildinfo.Version, // running build, for the Settings → Updates card
		// WHEN THAT BUILD CAME OUT, from the history embedded in the binary — see
		// releaseDate. "" for anything that is not a finished release, which the
		// card says in words rather than hiding the row: a missing row is
		// indistinguishable from a field that failed to arrive.
		"version_date": ReleaseDateOf(buildinfo.Version),
		// releases_url points at the GitHub releases page for the configured repo
		// (honours TIPPANI_REPO) — the "version → changelog" link in Settings and
		// the mobile drawer. Pure string, no network call.
		"releases_url": "https://github.com/" + buildinfo.Repo() + "/releases",
	})
}

// handleUpdateMe changes the caller's own display name. The session stores only
// the user id and re-reads username/is_admin on each request (auth.Validate's
// JOIN), so the new name takes effect on the next request with no re-issue.
func (s *Server) handleUpdateMe(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBody)
	var req struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	uname, ok := normalizeUsername(req.Username)
	if !ok {
		writeErr(w, http.StatusBadRequest, "username required")
		return
	}
	// Atomic uniqueness: rename only if no OTHER user holds the name. Setting it
	// to your own current name is a no-op that still reports success.
	res, err := s.Store.DB.Exec(
		`UPDATE users SET username = ? WHERE id = ?
		 AND NOT EXISTS (SELECT 1 FROM users WHERE username = ? AND id <> ?)`,
		uname, userID(r), uname, userID(r))
	if err != nil {
		internalError(w, r, "update username", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeErr(w, http.StatusConflict, "username already taken")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": uname})
}

// ---- UI preferences (§10; enums from the UI instructions §4) ----

var (
	// SEVEN MATERIAL SETS, AND THE SLUG IS NOT THE LABEL. The interface shows
	// "Film assembly" from a token in en.txt/bn.txt; what is stored is the slug, so a
	// renamed label never invalidates a stored preference and a translator can never
	// break one. Retired here in 3.0.0: "paper" and "film", the two whole-look
	// aesthetics these replace — see internal/store/onetime_3_0_0_material_sets.go,
	// which carries each reader's choice across rather than letting loadPrefs heal it
	// to the default.
	//
	// ATRIUM WAS MISSING FROM THIS LIST FOR A RELEASE while `theme.js` offered it,
	// labelled it and `en.txt` named it — so a reader who picked Atrium in Settings
	// got a 400 from an error message that listed the seven and did not mention the
	// one they had just chosen. It is the eighth set and the only one with no
	// material: four flat tiles, shipped deliberately ahead of the glass design that
	// will replace them, so the key has a meaning people can use now and the glass
	// version has somewhere to land without migrating everybody's stored preference.
	// `prefs-agree.test.js` now fails when this map and MAT_SETS disagree.
	prefMaterialSets = map[string]bool{
		"manuscript": true, "film-assembly": true, "office": true, "school": true,
		"atelier": true, "bindery": true, "quarry": true, "atrium": true,
	}
	prefThemes = map[string]bool{"light": true, "dark": true, "system": true}
	// §6 access. TWO VALUES AND NOT THREE: `auto` defers to the operating system's
	// own `prefers-contrast` / `prefers-reduced-transparency`, and `more` says so
	// regardless of what the machine thinks. There is deliberately no explicit
	// "normal": a reader who turns the switch off is back to asking the OS, which
	// is `auto`, and a third value would be a second way to spell it that the two
	// sides could then disagree about.
	prefContrasts = map[string]bool{"auto": true, "more": true}
	prefAccents   = map[string]bool{"terracotta": true, "ochre": true, "olive": true, "slate": true}
	// The single-medium scopes, and the legacy aliases. "both" predates
	// standalone quotes and now means all three media — see scopeFlags.
	//
	// Any COMBINATION is also accepted, as a comma-separated list: the three
	// media are independent choices and this preference could only ever express
	// one of them or all of them. Someone who wanted books and quotes but not
	// films had no way to say so, and the Settings screen could not even send
	// "quotes" — it offered Books, Films & shows, and a third option labelled
	// "Both" that silently meant all three. See srScopeValid.
	srScopes = map[string]bool{"books": true, "movies": true, "screen": true, "quotes": true, "both": true}
	// tourStates — the guided feature tour's lifecycle ("" = never seen, so it
	// auto-opens once on first login; the UI never writes "" back).
	tourStates = map[string]bool{"": true, "done": true, "skipped": true, "postponed": true}
)

// defaultCreditSeps is the full roadmap separator set for multi-author
// credit splitting (see metadata.SplitCredits).
const defaultCreditSeps = "comma,semicolon,amp,and"

// normalizeCreditSeps canonicalizes the creditSeparators pref: "none"
// (splitting off), or a comma-separated subset of comma/semicolon/amp/and in
// canonical order. ok=false for empty or unknown tokens.
func normalizeCreditSeps(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if strings.EqualFold(v, "none") {
		return "none", true
	}
	set := map[string]bool{}
	for _, tok := range strings.Split(v, ",") {
		t := strings.ToLower(strings.TrimSpace(tok))
		if t == "" {
			continue
		}
		switch t {
		case "comma", "semicolon", "amp", "and":
			set[t] = true
		default:
			return "", false
		}
	}
	if len(set) == 0 {
		return "", false
	}
	out := make([]string, 0, 4)
	for _, t := range []string{"comma", "semicolon", "amp", "and"} {
		if set[t] {
			out = append(out, t)
		}
	}
	return strings.Join(out, ","), true
}

// clampInt returns def when v is unset (0), else v bounded to [lo, hi].
func clampInt(v, lo, hi, def int) int {
	if v == 0 {
		return def
	}
	return max(lo, min(v, hi))
}

// clampFloat returns def when v is unset (0), else v bounded to [lo, hi].
func clampFloat(v, lo, hi, def float64) float64 {
	if v == 0 {
		return def
	}
	return max(lo, min(v, hi))
}

// prefs is the whole preference set. Retired keys — the pre-0.4 "home"
// start-page, the pre-0.7 "navUtilities" nav-placement toggle (Tags +
// Metadata are always in the navbar now), and the "srGrow"/"srShrink"
// half-life factors (the fixed interval ladder in review_handlers.go replaced
// the tunable update rule), and the pre-3.0 "aesthetic" look chooser (seven
// material sets replaced two aesthetics) — are dropped on read and on the next PUT.
type prefs struct {
	// MaterialSet was "aesthetic" until 3.0.0, and the rename is the point rather
	// than tidying: an aesthetic was a choice between two whole looks, palette
	// included. A set chooses what the surfaces are MADE OF, on one palette per
	// mode, with light/dark its own control beside it. The old key is not deleted
	// anywhere — it is simply unknown now, and this file has always dropped what it
	// does not know, on read and on the next PUT.
	MaterialSet string `json:"materialSet"`
	Theme       string `json:"theme"`
	Accent      string `json:"accent"`
	// Stored on the ACCOUNT rather than the device, unlike label density: what a
	// person can see follows them to every machine they open the library on, and
	// `auto` already covers the per-device case by deferring to that machine's OS.
	Contrast string `json:"contrast"`
	// Per-slot texture overrides: one tile name each, or empty for "whatever the
	// set says". A set is seven ready answers; these are for the reader who wants
	// Manuscript with a stone floor, and they are also the only way the tiles no
	// set happens to name are reachable at all.
	//
	// VALIDATED BY SHAPE, NOT AGAINST A LIST, and that is deliberate. The tile
	// inventory is declared exactly once, in index.css, as --tile-<name>: url(...)
	// — one place, which the build rewrites and the frontend reads. A copy of those
	// twenty-seven names here would be a second list to keep in step by hand, and
	// the failure would be silent in the worst direction: a tile that exists,
	// rejected with a 400 nobody can explain. So the server checks that the value
	// LOOKS like a tile name and theme.js falls back to the set's own tile for
	// anything it does not recognise, which is how every other retired or unknown
	// preference in this file already behaves.
	TileGround string `json:"tileGround"`
	TileShell  string `json:"tileShell"`
	TileCard   string `json:"tileCard"`
	TileCover  string `json:"tileCover"`
	// CreditSeparators: which separators split a joined multi-author credit
	// ("Gaiman & Pratchett") into distinct people — a comma-separated subset
	// of {comma, semicolon, amp, and} in canonical order, or "none" to turn
	// splitting off. Unset (older rows) defaults to all four; libraries that
	// store authors as "Last, First" turn comma off.
	CreditSeparators string `json:"creditSeparators"`
	// The type. Six roles, each with a face token and a comma-separated list of
	// style modifiers — twelve flat fields because prefs is compared with `!=` in
	// ui_test.go and a map would not compile. "" is unset and means the built-in.
	// The server validates the SHAPE of a token and nothing else; which face
	// `literata` names is a question for the browser that draws it. See
	// font_prefs.go.
	FontDisplay         string `json:"fontDisplay"`
	FontUI              string `json:"fontUi"`
	FontMono            string `json:"fontMono"`
	FontHand            string `json:"fontHand"`
	FontBengali         string `json:"fontBengali"`
	FontDevanagari      string `json:"fontDevanagari"`
	FontDisplayStyle    string `json:"fontDisplayStyle"`
	FontUIStyle         string `json:"fontUiStyle"`
	FontMonoStyle       string `json:"fontMonoStyle"`
	FontHandStyle       string `json:"fontHandStyle"`
	FontBengaliStyle    string `json:"fontBengaliStyle"`
	FontDevanagariStyle string `json:"fontDevanagariStyle"`
	// The four size dials, as PERCENTAGES of the designed size: 75, 100, 125, 150,
	// 175 or 200. One factor per role and nothing composes them — see type.js,
	// "one multiplication, not two".
	//
	// 0 IS "NOT CHOSEN" and renders at 100, which is why the zero value of this
	// struct is a correct set of preferences. Storing 100 for a reader who has
	// never touched a dial would mean an upgrade that changed a designed size
	// could never reach them.
	SizeDisplay int `json:"sizeDisplay"`
	SizeUI      int `json:"sizeUi"`
	SizeMono    int `json:"sizeMono"`
	SizeHand    int `json:"sizeHand"`
	// The QUOTE's two reading-comfort dials, and they are not size dials: leading
	// is a ratio in hundredths and measure is a line length in `ch` of the quote's
	// own face. Both are 0 when unchosen, and 0 renders as what the app has always
	// drawn — see quoteLeadings/quoteMeasures in font_prefs.go for the sets and
	// the reasoning, and type.js for the client half.
	QuoteLeading int `json:"quoteLeading"`
	QuoteMeasure int `json:"quoteMeasure"`
	// Locale: which language the interface is in. The file name in data/Locales, or
	// "en"/"bn" for a language that ships in the box; "" means the client decides,
	// which is what a device that has never chosen stores.
	//
	// AN OPEN PREFERENCE, NOT AN ENUM, and that is design §4 rather than laziness:
	// a language is a FILE, so the set of valid values is whatever is on disk at the
	// moment somebody asks, and this server may be older than the file. So it
	// validates the SHAPE and nothing else — exactly as normalizeFontToken does for
	// a face token — and an unrecognised value renders a built-in on the client
	// instead of blanking the interface.
	//
	// The client is the authority on what is RENDERING (see i18n.js): this field is
	// what carries the choice to the reader's other devices, and its localStorage
	// mirror is what makes the login screen readable before this field can be read.
	Locale string `json:"locale"`
	// LocaleFallback is the language a missing line falls back to. A translation
	// is never complete on the day it lands, so every interface language has a
	// second one standing behind it — the app has always had that behaviour, and
	// never a way for a reader to say which. Empty reads as English, which is what
	// it has always fallen back to.
	LocaleFallback string `json:"localeFallback"`
	// LanguageMarks: the mark a proverb card wears where every other quote wears
	// a face. A JSON object of folded language name -> glyph, stored as a STRING
	// because prefs is a flat comparable struct (ui_test.go compares two with
	// `!=`). "" is the default and means every language uses the letter from its
	// own script. See language_marks.go for why flags are offered and not assumed.
	LanguageMarks string `json:"languageMarks"`
	// ReadLanguages: the languages the reader says they can READ, as a JSON array
	// of folded names stored as a string. It decides one thing — which text a quote
	// card puts in the big type — and see read_languages.go for why that is the
	// whole of its scope and why an empty list means "every language as written".
	ReadLanguages string `json:"readLanguages"`
	// TextOrder: how much of the original a card shows, per language, plus the
	// master above the column. A JSON object stored as a string, because prefs is
	// a flat comparable struct. It SUPERSEDES ReadLanguages — the owner's ruling,
	// since the four states say what the declaration said and two things it could
	// not — and the client migrates an account that still has one. See
	// text_order.go for the four states and why their order is an axis.
	TextOrder string `json:"textOrder"`
	// FontsByLanguage: what a QUOTE in a given language is set in. A JSON object
	// of folded language name -> face token, stored as a string for the reason
	// TextOrder is. It exists because FontDisplay..FontDevanagari are per SCRIPT,
	// so German and English — one script — cannot differ, which is exactly what
	// the owner asked for. See font_scopes.go.
	FontsByLanguage string `json:"fontsByLanguage"`
	// VoicesByLanguage: which device voice reads a quote aloud, per language. A JSON object of language
	// code -> voice name, stored as a string like the tables around it. See font_scopes.go.
	VoicesByLanguage string `json:"voicesByLanguage"`
	// FontsByLocale: what the INTERFACE is set in, per UI language. A JSON object
	// of locale code -> the roles that locale answers differently from the six
	// flat fields above, which remain the answer for every locale that says
	// nothing. Also font_scopes.go.
	FontsByLocale string `json:"fontsByLocale"`
	// TrashDays: how long a deleted thing waits in the bin before the purge takes
	// it. One of 7, 30, 90, or -1 for "never expire" — never is -1 and not 0
	// because an absent field unmarshals to 0, and "nobody has set this" must not
	// mean "turn the purge off". Validated on read; see normalizeTrashDays.
	TrashDays int `json:"trashDays"`
	// Spaced repetition (v0.5.0 Daily Quiz & Practice), per-user, defaults +
	// clamps applied in loadPrefs. SRDaily (Daily Quiz deck size) is 2..10;
	// SRReviewScope bounds BOTH modes: one medium (books|movies|quotes), the
	// legacy "both" meaning all three, or any comma-separated combination of the
	// three — see scopeFlags. SRPracticeCounts
	// opts Practice into moving the schedule (off by default, so Practice is
	// study without distortion).
	SRDaily       int    `json:"srDaily"`
	SRReviewScope string `json:"srReviewScope"`
	// SRQuestions: which questions each deck may ask, per deck. A JSON document
	// stored as a STRING for the same reason LanguageMarks is — this struct is
	// compared with `!=` in ui_test.go, so it cannot hold a map or a slice.
	// Empty means the defaults. See review_questions.go, which owns the three
	// rules that stop a reader configuring the deck into something that cannot
	// ask them anything.
	SRQuestions string `json:"srQuestions"`
	// SRTuning: the numbers behind the schedule — the multipliers, the difficulty
	// weighting and the ladder's rungs. A JSON document stored as a STRING for the
	// same reason as the two above, and clamped on read as well as on write: these
	// multiply a half-life on every answer, so a bad one produces a quietly
	// useless schedule rather than a visible error. See review_tuning.go.
	SRTuning string `json:"srTuning"`
	// SRSeen is the "seeing" multiplier — sharing or favouriting a card, or
	// meeting it among the choices on a Daily Quiz card, lengthens its half-life
	// marginally. 1.0 = off (default), so this reinforcement is entirely opt-in.
	// PRACTICE IS NOT A SEEING EVENT: whether Practice moves a schedule is
	// srPracticeCounts' question alone, and two settings answering it is how a
	// reader gets a schedule neither of them describes.
	SRSeen           float64 `json:"srSeen"`
	SRPracticeCounts bool    `json:"srPracticeCounts"`
	// SRLadder puts a reader back on the fixed 7 → 30 → 100 → 365 ladder, where a
	// lapse falls straight to 7 from any rung. OFF by default, which is to say
	// ADAPTIVE IS THE DEFAULT: a lapse halves the half-life instead of resetting
	// it, which is the one place the ladder was harsher than the science asks —
	// a single miss on a card recalled four times cost the whole climb.
	//
	// IT IS SPELT AS THE OPT-IN RATHER THAN AS `srAdaptive: true`, and it had to
	// be. This is a flat bool in a JSON blob with no omitempty, so every stored
	// preference already carries `"srAdaptive": false` whether the reader chose
	// the ladder or never opened the panel — the two are indistinguishable in the
	// data and always were. A default cannot be flipped for a field like that; the
	// only honest move is to make the stored flag name the NON-default choice,
	// which is the convention the rest of this struct follows (srPracticeCounts,
	// srSubmit: zero means the default).
	//
	// SO EVERY EXISTING READER MOVES TO ADAPTIVE ONCE, and the release notes say
	// so rather than letting it be discovered. The ladder is one switch away and
	// stays fully supported — it is the version that can be explained in one
	// sentence, and some readers will prefer it. See nextStability, and prefs.adaptive.
	SRLadder bool `json:"srLadder"`
	// SRTier is how hard the QUESTIONS are — easy / medium / hard / random —
	// which is a different axis from srQuestions (which questions may be asked)
	// and from srTuning (how much an answer moves the schedule). Empty reads as
	// medium, which is the tier that changes none of the question dials — so an
	// account that never touches this is asked its questions the way it always
	// was. (The ROUND's same-author lure cap applies at every tier, medium
	// included; that is a lure rule and not one of these dials.) See
	// review_tier.go.
	SRTier string `json:"srTier"`
	// SRStart is where a line ENTERS the schedule, which is a different question
	// from SRTier above and was missing entirely: srTier is how hard the questions
	// are once a line is being asked, and this is whether a line you have never
	// been asked about starts as new or starts already known.
	//
	// TWO VALUES, NOT THE PACK'S THREE. The v3 prototype offers Fresh, Known and
	// Mastered; the owner's ruling is "either at not seen or mastered (first
	// tier)", so the middle rung is not offered. "unseen" is the default and is
	// what every account has always done.
	SRStart string `json:"srStart"`
	// SRSubmit puts a Submit button between choosing an answer and committing it,
	// so a misplaced tap can be corrected instead of costing a rung. Off by
	// default: tapping to answer is one gesture instead of two, and that is the
	// right trade for most people most of the time.
	//
	// The GRADING is client-side — POST /review/answer is unchanged and never
	// sees a half-answered card — but the preference is server state like every
	// other, or it would not survive a login.
	SRSubmit bool `json:"srSubmit"`
	// Guided feature tour (Settings → Onboarding). Tour is its lifecycle state
	// (see tourStates); "postponed" keeps TourStep as the 0-based step to resume
	// from — the Settings card shows a Resume button for it.
	Tour     string `json:"tour"`
	TourStep int    `json:"tourStep"`
	// DefaultBoardID (0036) is the shelf a standalone quote lands on when nothing
	// named one — the ＋ pressed outside a board, an import with no board key.
	//
	// IT IS HERE TO BE PRESERVED, NOT TO BE SET. Nothing in the request struct
	// below reads it and no client may write it: it points at a row, so a value
	// off the wire would be an unchecked reference to another account's board.
	// setDefaultBoard and 0036's backfill write it with SQL json_set, and this
	// field is what carries it back out through the marshal below.
	//
	// WITHOUT IT, EVERY PREFERENCES PUT DELETED IT. This handler ends in
	// json.Marshal(cur) and one full-row UPDATE, so a key that is not a field
	// here is a key loadPrefs drops and the write never restores. Clicking an
	// accent swatch silently unset the reader's default board; defaultBoardID
	// then fell back to `ORDER BY pos, id LIMIT 1` and repointed, so their chosen
	// shelf became their FIRST shelf and the next quote captured outside a board
	// was filed on the wrong one. Nothing threw and nothing on screen said so.
	//
	// Which is the general lesson for anything added to this blob: a preference
	// written from outside this file has to be a field in here, or the next
	// unrelated save eats it.
	DefaultBoardID int64 `json:"defaultBoardId,omitempty"`
	// Which sections of the app the reader has turned off (Settings → Features).
	//
	// HIDING IS COSMETIC AND THE URL IS THE PROOF. It takes away the DOORS — the
	// desktop strip, the drawer, the phone bar, Home's tiles, the ＋'s offer of
	// that kind, the search scope chip and the shortcut legend — and touches
	// nothing else. The route still resolves, a bookmark still opens, a quote
	// still links to the book it came from, the deck still draws from the section,
	// and every row stays exactly where it was. Somebody who keeps no films
	// should not have to look at a Catalogue tab; somebody who turns it back on a
	// year later finds everything in it.
	//
	// SPELLED AS `hide*` BECAUSE EVERY DEFAULT HERE IS THE ZERO VALUE. A
	// `showLibrary` defaulting to true would have to be added to the four whole-
	// struct literals ui_test.go compares with `!=`, and — worse — an older
	// client that sends a partial set would read as asking for the Library to be
	// hidden. The reader sees three switches that say Show; the wire says what
	// they turned OFF, which is the shorter list. The fourth section did arrive,
	// and it is spelled the other way round for exactly the same reason — see
	// ShowAnthologies below.
	//
	// NOT ALL THREE AT ONCE. Enforced in the validation switch below and again in
	// loadPrefs, because a blob can also arrive from a restore or a hand edit: an
	// app with no content sections has no ＋ that offers anything and no list to
	// stand in, which is a broken screen rather than a preference. Same rule
	// review_questions.go states for a deck and normalizeCats for the first
	// colour — a setting may not configure the app into nothing.
	HideLibrary   bool `json:"hideLibrary"`
	HideCatalogue bool `json:"hideCatalogue"`
	HideQuotes    bool `json:"hideQuotes"`
	// The fourth section, and the one spelled the OTHER way round.
	//
	// THE RULE ABOVE IS ABOUT THE ZERO VALUE, NOT ABOUT THE WORD. Library,
	// Catalogue and Quotes are on for everybody until somebody says otherwise, so
	// `false` has to mean "shown" for those three and `hide*` is what makes the
	// default the zero value. Anthologies is the reverse decision: it is a place
	// for readers who compose, most libraries will never hold one, and a fourth
	// permanent tab for a screen nobody has opened is the exact complaint the
	// Features card exists to answer. So its default is OFF, and `show*` is what
	// keeps `false` the default HERE too — same invariant, opposite word. An
	// account that has never heard of anthologies stores nothing, and the four
	// whole-struct literals in ui_test.go need no new field.
	//
	// IT DOES NOT COUNT TOWARDS "one section has to stay visible", below. An
	// anthology holds quotes that already live in the three sections — it is a way
	// of READING them, not a place to put anything — so an app showing only
	// Anthologies still has no ＋ that offers anything and no list to stand in.
	// Requiring it would also be absurd in the other direction: a rule satisfied
	// by a section that is off for every existing account is not a rule.
	ShowAnthologies bool `json:"showAnthologies"`
	// THE ORDER THE SECTIONS COME IN, as a comma-separated list of tab keys.
	//
	// A STRING RATHER THAN A LIST, and the reason is the same one that made the
	// three above booleans: every field in this struct is a scalar, a slice would
	// be the only one needing its own JSON shape and its own zero-value rule, and
	// the keys are four short words from a closed set. The empty string is the
	// default and means "the order the app declares", so an account that has never
	// reordered anything stores nothing and the whole-struct literals in ui_test.go
	// need no new field.
	//
	// NOT VALIDATED AGAINST THE KNOWN TABS HERE, deliberately. The client reads it
	// through a function that keeps only the keys it recognises and appends
	// anything it did not find, so a stale order written before a fifth section
	// existed still places the four it knows. Rejecting it server-side would turn
	// a harmless stale value into a failed save, and a key this server has never
	// heard of is exactly what a client one release ahead would send.
	SectionOrder string `json:"sectionOrder"`
	// THE GROUND EACH MODE SITS ON — a key into the four this build ships per
	// mode, empty meaning the shipped one. Two fields rather than one, because
	// light and dark are chosen independently and a reader who likes Sepia by day
	// has said nothing about their night.
	//
	// UNVALIDATED HERE, like SectionOrder above and for the same reason: the client
	// falls back to the shipped ground for a name it does not know, so a key from a
	// build one release ahead is harmless, and rejecting it would turn a forward
	// reference into a failed save.
	GroundLight string `json:"groundLight"`
	GroundDark  string `json:"groundDark"`
	// WHAT EACH MATERIAL DOES WITH LIGHT, where the reader has changed it from the
	// factory: a JSON object keyed by tile name, each value up to four numbers.
	// Stored as a string for the same reason SectionOrder is — every other field
	// here is a scalar — and unvalidated for the same reason too: the client parses
	// it defensively and a malformed value means "the factory behaviour", which is
	// a working app rather than an error worth failing a save over.
	TexTweak string `json:"texTweak"`
	// TRUE GLASS — the refracting lens, off unless the reader asks for it. A bool
	// whose zero value is the default, like the three section flags above, because
	// the answer for almost every account is "no" and an account that has never
	// heard of it stores nothing.
	TrueGlass bool `json:"trueGlass"`
	// UP TO FOUR SAVED LOOKS, as one JSON array. Each holds both grounds, the
	// accent, the material set, the per-slot tiles and the material dials — the
	// six that travel together, because a ground chosen against one accent is a
	// different decision against another.
	//
	// The cap is enforced on the client, not here, for the same reason the tile
	// names are not validated: a value from a build one release ahead is a forward
	// reference rather than an error, and the client already keeps the last four.
	SavedThemes string `json:"savedThemes"`
	// Colour categories. A quote's colour is the one thing above tags in the
	// hierarchy — it is what KIND of note this is — and until now the four were
	// called yellow, blue, pink and orange, which describes a highlighter rather
	// than a thought.
	//
	// The stored TOKEN never changes. `color` stays yellow|blue|pink|orange in
	// every table, in every Markdown export, and in the import rule that reads a
	// missing colour as yellow. What is per-user is presentation: what slot N is
	// CALLED, what it LOOKS like, and whether it is offered at all.
	//
	// FLAT FIELDS, not a map or a slice, and not for style: ui_test.go declares a
	// mirror of this struct and compares it with !=, and a struct containing a
	// map is not comparable in Go. Four slots is also not a number that grows —
	// widening the palette means rebuilding four tables whose CHECK constraints
	// SQLite cannot alter, each an FK parent with cascading children and two of
	// them backing FTS5 indexes with live triggers. That is its own release.
	//
	// EVERY DEFAULT IS THE ZERO VALUE, deliberately. "" means "use the built-in",
	// which keeps the mirror comparisons in ui_test.go honest, and means an
	// account that has never opened the card stores nothing at all.
	//
	// SLOT 1 IS NOT A CATEGORY and cannot be named or hidden. It is the DEFAULT:
	// the column default is 'yellow' and an import with no colour writes 'yellow'
	// too, so a yellow quote may be yellow because someone chose it or because
	// nobody chose anything. Naming it "Inspirational" would silently relabel
	// every unmarked quote ever imported. Its colour is presentation and stays
	// editable.
	CatName1   string `json:"catName1"`
	CatName2   string `json:"catName2"`
	CatName3   string `json:"catName3"`
	CatName4   string `json:"catName4"`
	CatName5   string `json:"catName5"`
	CatName6   string `json:"catName6"`
	CatColor1  string `json:"catColor1"`
	CatColor2  string `json:"catColor2"`
	CatColor3  string `json:"catColor3"`
	CatColor4  string `json:"catColor4"`
	CatColor5  string `json:"catColor5"`
	CatColor6  string `json:"catColor6"`
	CatHidden1 bool   `json:"catHidden1"`
	CatHidden2 bool   `json:"catHidden2"`
	CatHidden3 bool   `json:"catHidden3"`
	CatHidden4 bool   `json:"catHidden4"`
	CatHidden5 bool   `json:"catHidden5"`
	CatHidden6 bool   `json:"catHidden6"`
}

// catSlots is how many colour categories exist, and it is not a number this file
// gets to choose: it must match annotationColors, because a slot with no token
// is a name for a colour nothing can be. 0029 took it from four to six by
// rebuilding four tables to widen a CHECK SQLite cannot alter, so the next
// change to this constant is another migration, not an edit here.
const catSlots = 6

// catNameMax bounds a category name, in runes. Five words is the house rule for
// a label, and these ARE labels — they ride a swatch tooltip, a filter chip and a
// group heading, none of which has room for a sentence.
//
// Fifteen, down from twenty-four. Twenty-four was a number nothing on the client
// was built to hold: the Stats breakdown's label column ellipsised anything past
// about seventeen characters, which is a chart truncating the categories it is
// breaking down. The column is now cut to hold a full-length name, and this is
// the length it is cut for — so the cap and the layout agree instead of one
// apologising for the other. Every built-in name fits with room over.
//
// LOWERING A CAP IS NOT RETROACTIVE. Rows stored under the old limit are still in
// the database and are still served; nothing here rewrites them, because a
// preferences read is not the place to edit somebody's data. The client caps on
// the way in (capCategoryName in theme.js), so an over-long name displays capped
// everywhere at once and the next save it makes writes the capped value back.
const catNameMax = 15

// accentHexes is what a category colour may not be. The rule is that a category
// colour can never be mistaken for the app's own accent, and an exact match is
// the case worth refusing outright — the curated swatch list the picker offers
// stays clear of the neighbourhood as well, and a frontend test holds it there.
var accentHexes = map[string]bool{
	"#b4482d": true, // terracotta
	"#c8992b": true, // ochre
	"#3f7d5a": true, // olive
	"#2f6d8f": true, // slate
}

// catColorsValid checks every slot. A loop rather than a chain of ||, because a
// chain is where the fifth and sixth slots would have been forgotten.
func catColorsValid(p *prefs) bool {
	for _, c := range catColorPtrs(p) {
		if !catColorValid(*c) {
			return false
		}
	}
	return true
}

// normalizeCats drops anything a category slot may not hold, on READ as well as
// on write. The write path already refuses these, so this is about the row that
// did not come through it: a restored archive, a hand-edited database, or a
// preference written by a version that allowed something this one does not.
//
// Slot 1 is forced back to unnamed and visible every time. It is the DEFAULT
// colour — the column default and what an import with no colour writes — so a
// name on it is a claim about quotes nobody categorised, and hiding it would
// hide the bucket most quotes are in.
func normalizeCats(p *prefs) {
	p.CatName1 = ""
	p.CatHidden1 = false
	names := catNamePtrs(p)
	colors := catColorPtrs(p)
	for i := range names {
		// A stored value that no longer passes is cleared to "" — the built-in —
		// rather than truncated or kept. Every other field in loadPrefs falls back
		// to its default the same way, and a name silently cut in half is worse
		// than the name the app came with.
		if n, ok := trimCap(*names[i], catNameMax); ok {
			*names[i] = n
		} else {
			*names[i] = ""
		}
		if !catColorValid(*colors[i]) {
			*colors[i] = ""
		}
	}
}

// The three slot lists, in one place each. Flat FIELDS because ui_test.go
// compares the whole struct with != and a struct holding a map is not
// comparable; flat ACCESSORS because everything downstream wants to loop, and
// six hand-written repetitions of the same line is where a slot gets missed.
func catNamePtrs(p *prefs) []*string {
	return []*string{&p.CatName1, &p.CatName2, &p.CatName3, &p.CatName4, &p.CatName5, &p.CatName6}
}
func catColorPtrs(p *prefs) []*string {
	return []*string{&p.CatColor1, &p.CatColor2, &p.CatColor3, &p.CatColor4, &p.CatColor5, &p.CatColor6}
}
func catHiddenPtrs(p *prefs) []*bool {
	return []*bool{&p.CatHidden1, &p.CatHidden2, &p.CatHidden3, &p.CatHidden4, &p.CatHidden5, &p.CatHidden6}
}

// catColorValid accepts "" (use the built-in) or a six-digit hex that is not one
// of the theme accents.
//
// The SERVER does not hold the curated palette. The picker is a curated set of
// swatches because free hex entry produces libraries nobody can read, but that
// is an affordance rather than a data rule — and putting the list here would
// mean two copies of sixteen constants, which is the shape everything else in
// this release has been pulling apart. What the server owes is that the value is
// a colour and is not an accent.
func catColorValid(v string) bool {
	if v == "" {
		return true
	}
	if len(v) != 7 || v[0] != '#' {
		return false
	}
	for _, r := range v[1:] {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return !accentHexes[strings.ToLower(v)]
}

// badTileName rejects anything that could not be a tile name. Empty is fine — it
// means "whatever the set says" — and so is any lowercase/digit/hyphen word up to 24
// characters, which is every name in src/textures/ with room to spare. The point is
// not to police the inventory (see the note on TileGround) but to keep a stored value
// from ever being long, odd or capitalised enough to be interesting.
func badTileName(v string) bool {
	if v == "" {
		return false
	}
	if len(v) > 24 {
		return true
	}
	for _, r := range v {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return true
		}
	}
	return false
}

// loadPrefs reads users.preferences and applies defaults for anything unset:
// theme "system", accent "terracotta", material set "manuscript".
//
// THE SET NO LONGER DEPENDS ON THE THEME, and that is the release's whole shape.
// The old default read the theme and chose film for dark and paper for light,
// because the two aesthetics carried their own palettes and a light film looked
// wrong. There is now one palette per mode and the set only says what things are
// made of, so every set works in both modes and the default is a single answer.
func (s *Server) loadPrefs(uid int64) (prefs, error) {
	return s.loadPrefsFrom(s.Store.DB, uid)
}

// loadPrefsFrom is loadPrefs through a given connection, so a caller inside a
// transaction reads on the connection it already holds (see creditSeps).
func (s *Server) loadPrefsFrom(q store.Queryer, uid int64) (prefs, error) {
	var raw string
	if err := q.QueryRow(
		`SELECT preferences FROM users WHERE id = ?`, uid).Scan(&raw); err != nil {
		return prefs{}, err
	}
	var p prefs
	_ = json.Unmarshal([]byte(raw), &p) // bad stored JSON -> all defaults
	if !prefThemes[p.Theme] {
		p.Theme = "system"
	}
	if !prefAccents[p.Accent] {
		p.Accent = "terracotta"
	}
	if !prefMaterialSets[p.MaterialSet] {
		p.MaterialSet = "manuscript"
	}
	// An unset or unrecognised value reads as `auto`, which is the setting that
	// asks the machine — so a reader who has never touched this gets exactly the
	// behaviour the app had before the switch existed.
	if !prefContrasts[p.Contrast] {
		p.Contrast = "auto"
	}
	// A stored override that no longer has the SHAPE of a tile name reads as unset,
	// which puts the slot back on the set's own material rather than on nothing.
	for _, t := range []*string{&p.TileGround, &p.TileShell, &p.TileCard, &p.TileCover} {
		if badTileName(*t) {
			*t = ""
		}
	}
	if norm, ok := normalizeCreditSeps(p.CreditSeparators); ok {
		p.CreditSeparators = norm
	} else {
		p.CreditSeparators = defaultCreditSeps
	}
	normalizeFonts(&p)
	// A stored code that no longer has the SHAPE of one reads as unset. The client
	// falls back to a built-in for a code it cannot find, so the worst an unknown
	// language can do is render the box's own words.
	p.Locale = i18n.NormalizeCode(p.Locale)
	p.LocaleFallback = i18n.NormalizeCode(p.LocaleFallback)
	// A stored tier that is not one of the four reads as medium — the tier that
	// changes none of the question dials — so a corrupt preference cannot change
	// how hard the questions are.
	p.SRTier = normalizeReviewTier(p.SRTier)
	p.SRStart = normalizeReviewStart(p.SRStart)
	// A bad blob already in the database reads as NO marks rather than failing the
	// login. The PUT below is where a client's mistake is refused.
	if norm, ok := normalizeReadLanguages(p.ReadLanguages); ok {
		p.ReadLanguages = norm
	} else {
		// A blob this cannot read reads as "no declaration", which means every
		// language as written — the same direction normalizeLanguageMarks fails in,
		// and for the same reason: a corrupt preference must not be able to reorder
		// every card in the library.
		p.ReadLanguages = ""
	}
	// And the same direction of failure, for the same reason: a blob this cannot
	// read reads as no settings at all, which is every quote as written.
	if norm, ok := normalizeTextOrder(p.TextOrder); ok {
		p.TextOrder = norm
	} else {
		p.TextOrder = ""
	}
	// And the same direction again for the two type tables: a blob this cannot
	// read reads as no per-language type at all, which is the app's own faces —
	// never a login that fails over a preference about fonts.
	if norm, ok := normalizeFontsByLanguage(p.FontsByLanguage); ok {
		p.FontsByLanguage = norm
	} else {
		p.FontsByLanguage = ""
	}
	if norm, ok := normalizeVoicesByLanguage(p.VoicesByLanguage); ok {
		p.VoicesByLanguage = norm
	} else {
		p.VoicesByLanguage = ""
	}
	if norm, ok := normalizeFontsByLocale(p.FontsByLocale); ok {
		p.FontsByLocale = norm
	} else {
		p.FontsByLocale = ""
	}
	if norm, ok := normalizeLanguageMarks(p.LanguageMarks); ok {
		p.LanguageMarks = norm
	} else {
		p.LanguageMarks = ""
	}
	p.TrashDays = normalizeTrashDays(p.TrashDays)
	// The quote's two dials, normalised on READ as well as on write — the rule
	// this function states a few lines down for the review preferences. A blob
	// that predates a step, arrived through a restore, or was edited by hand falls
	// back to "not chosen" rather than reaching a page as a leading nothing can
	// draw.
	if !validQuoteLeading(p.QuoteLeading) {
		p.QuoteLeading = 0
	}
	if !validQuoteMeasure(p.QuoteMeasure) {
		p.QuoteMeasure = 0
	}
	p.SRDaily = clampInt(p.SRDaily, 5, 20, reviewQuota)
	if !srScopeValid(p.SRReviewScope) {
		p.SRReviewScope = "both"
	}
	p.SRSeen = clampFloat(p.SRSeen, 1.0, 1.5, reviewSeen)
	// Normalised on READ as well as on write, so a blob that predates a rule —
	// or arrived through a restore, or was edited by hand — is corrected before
	// any deck is built from it.
	p.SRQuestions = normalizeReviewQuestions(p.SRQuestions)
	p.SRTuning = normalizeReviewTuning(p.SRTuning)
	if !tourStates[p.Tour] {
		p.Tour = ""
	}
	normalizeCats(&p)
	if p.TourStep < 0 || p.TourStep > 99 {
		p.TourStep = 0
	}
	// The last content section cannot be hidden — on READ as well as on write,
	// because this blob also arrives from a restore, from a hand-edited row, and
	// from a build that knew a section this one does not. The Library comes back
	// rather than all three, so the correction is one predictable section instead
	// of silently undoing everything the reader chose.
	//
	// Three-way for the same reason the validator is — ShowAnthologies is not a
	// content section and cannot be the last one standing. See the prefs struct.
	if p.HideLibrary && p.HideCatalogue && p.HideQuotes {
		p.HideLibrary = false
	}
	return p, nil
}

// handleUpdatePreferences is a partial update: it loads the current set, overlays
// only the fields present in the body, validates, and stores. So the Appearance
// panel and the spaced-repetition card can each PUT just their own field(s)
// without clobbering the other's. Any appearance field it does receive is a
// required enum; the rest are optional (empty = leave as-is, so older clients
// that don't know a field aren't rejected).
func (s *Server) handleUpdatePreferences(w http.ResponseWriter, r *http.Request) {
	cur, err := s.loadPrefs(userID(r))
	if err != nil {
		internalError(w, r, "load prefs", err)
		return
	}
	var in struct {
		MaterialSet         *string  `json:"materialSet"`
		Theme               *string  `json:"theme"`
		Accent              *string  `json:"accent"`
		Contrast            *string  `json:"contrast"`
		TileGround          *string  `json:"tileGround"`
		TileShell           *string  `json:"tileShell"`
		TileCard            *string  `json:"tileCard"`
		TileCover           *string  `json:"tileCover"`
		CreditSeparators    *string  `json:"creditSeparators"`
		Locale              *string  `json:"locale"`
		LanguageMarks       *string  `json:"languageMarks"`
		ReadLanguages       *string  `json:"readLanguages"`
		TextOrder           *string  `json:"textOrder"`
		FontsByLanguage     *string  `json:"fontsByLanguage"`
		VoicesByLanguage    *string  `json:"voicesByLanguage"`
		FontsByLocale       *string  `json:"fontsByLocale"`
		FontDisplay         *string  `json:"fontDisplay"`
		FontUI              *string  `json:"fontUi"`
		FontMono            *string  `json:"fontMono"`
		FontHand            *string  `json:"fontHand"`
		FontBengali         *string  `json:"fontBengali"`
		FontDevanagari      *string  `json:"fontDevanagari"`
		FontDisplayStyle    *string  `json:"fontDisplayStyle"`
		FontUIStyle         *string  `json:"fontUiStyle"`
		FontMonoStyle       *string  `json:"fontMonoStyle"`
		FontHandStyle       *string  `json:"fontHandStyle"`
		FontBengaliStyle    *string  `json:"fontBengaliStyle"`
		QuoteLeading        *int     `json:"quoteLeading"`
		QuoteMeasure        *int     `json:"quoteMeasure"`
		SizeDisplay         *int     `json:"sizeDisplay"`
		SizeUI              *int     `json:"sizeUi"`
		SizeMono            *int     `json:"sizeMono"`
		SizeHand            *int     `json:"sizeHand"`
		FontDevanagariStyle *string  `json:"fontDevanagariStyle"`
		TrashDays           *int     `json:"trashDays"`
		SRDaily             *int     `json:"srDaily"`
		SRReviewScope       *string  `json:"srReviewScope"`
		SRQuestions         *string  `json:"srQuestions"`
		SRTuning            *string  `json:"srTuning"`
		SRSeen              *float64 `json:"srSeen"`
		SRPracticeCounts    *bool    `json:"srPracticeCounts"`
		SRLadder            *bool    `json:"srLadder"`
		SRTier              *string  `json:"srTier"`
		SRStart             *string  `json:"srStart"`
		LocaleFallback      *string  `json:"localeFallback"`
		SRSubmit            *bool    `json:"srSubmit"`
		Tour                *string  `json:"tour"`
		TourStep            *int     `json:"tourStep"`
		HideLibrary         *bool    `json:"hideLibrary"`
		HideCatalogue       *bool    `json:"hideCatalogue"`
		HideQuotes          *bool    `json:"hideQuotes"`
		ShowAnthologies     *bool    `json:"showAnthologies"`
		SectionOrder        *string  `json:"sectionOrder"`
		GroundLight         *string  `json:"groundLight"`
		GroundDark          *string  `json:"groundDark"`
		TexTweak            *string  `json:"texTweak"`
		TrueGlass           *bool    `json:"trueGlass"`
		SavedThemes         *string  `json:"savedThemes"`
		// Pointer-typed like the rest, and for the same reason: a client sending
		// one field must not clear the others. Unlike the rest, an EMPTY name or
		// colour is a real value here — it means "back to the built-in" — so
		// these cannot use the `!= ""` shorthand the older string fields use.
		CatName1   *string `json:"catName1"`
		CatName2   *string `json:"catName2"`
		CatName3   *string `json:"catName3"`
		CatName4   *string `json:"catName4"`
		CatName5   *string `json:"catName5"`
		CatName6   *string `json:"catName6"`
		CatColor1  *string `json:"catColor1"`
		CatColor2  *string `json:"catColor2"`
		CatColor3  *string `json:"catColor3"`
		CatColor4  *string `json:"catColor4"`
		CatColor5  *string `json:"catColor5"`
		CatColor6  *string `json:"catColor6"`
		CatHidden1 *bool   `json:"catHidden1"`
		CatHidden2 *bool   `json:"catHidden2"`
		CatHidden3 *bool   `json:"catHidden3"`
		CatHidden4 *bool   `json:"catHidden4"`
		CatHidden5 *bool   `json:"catHidden5"`
		CatHidden6 *bool   `json:"catHidden6"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.MaterialSet != nil {
		cur.MaterialSet = *in.MaterialSet
	}
	if in.TileGround != nil {
		cur.TileGround = *in.TileGround
	}
	if in.TileShell != nil {
		cur.TileShell = *in.TileShell
	}
	if in.TileCard != nil {
		cur.TileCard = *in.TileCard
	}
	if in.TileCover != nil {
		cur.TileCover = *in.TileCover
	}
	if in.Theme != nil {
		cur.Theme = *in.Theme
	}
	if in.Accent != nil {
		cur.Accent = *in.Accent
	}
	if in.Contrast != nil {
		// EMPTY MEANS NOT SET, NOT INVALID, and that distinction is the whole of a
		// compatibility bug this caught in its own test suite. This endpoint takes
		// the WHOLE preferences object, so a client that round-trips it through a
		// typed struct sends every field it does not know about as its zero value —
		// and refusing "" would 400 every save made by a client built before this
		// field existed, over a preference they never touched. `loadPrefs` already
		// reads an unset stored value as `auto`; the wire says the same thing the
		// same way.
		cur.Contrast = *in.Contrast
		if cur.Contrast == "" {
			cur.Contrast = "auto"
		}
	}
	// Optional fields: an empty/zero value means "leave unchanged", so a client
	// PUTting only one field (or an older client omitting the newer ones) is
	// neither rejected nor allowed to clobber the rest.
	// creditSeparators validates here rather than in the switch below — the
	// stored form is the normalized one ("none", or a canonical-order token
	// list), so a bad value must be rejected before it can be canonicalized.
	if in.CreditSeparators != nil && *in.CreditSeparators != "" {
		norm, ok := normalizeCreditSeps(*in.CreditSeparators)
		if !ok {
			writeErr(w, http.StatusBadRequest,
				`creditSeparators must be "none" or a comma-separated subset of comma, semicolon, amp, and`)
			return
		}
		cur.CreditSeparators = norm
	}
	// The type. An EMPTY string is a real value on every one of these — it means
	// "back to the built-in" — so none of them can use the `!= ""` shorthand the
	// older string fields above use.
	inFaces := []*string{in.FontDisplay, in.FontUI, in.FontMono, in.FontHand, in.FontBengali, in.FontDevanagari}
	inStyles := []*string{
		in.FontDisplayStyle, in.FontUIStyle, in.FontMonoStyle,
		in.FontHandStyle, in.FontBengaliStyle, in.FontDevanagariStyle,
	}
	curFaces, curStyles := fontFacePtrs(&cur), fontStylePtrs(&cur)
	for i := range inFaces {
		if inFaces[i] == nil {
			continue
		}
		v, ok := normalizeFontToken(*inFaces[i])
		if !ok {
			writeErr(w, http.StatusBadRequest, "font must be a short token like source-serif-4")
			return
		}
		*curFaces[i] = v
	}
	for i := range inStyles {
		if inStyles[i] == nil {
			continue
		}
		v, ok := normalizeFontStyles(*inStyles[i])
		if !ok {
			writeErr(w, http.StatusBadRequest,
				"font style must be a comma-separated subset of bold, italic, smallcaps, allcaps, figures")
			return
		}
		*curStyles[i] = v
	}
	// The four size dials. A CLOSED SET, unlike the face tokens above: a face is
	// open by design (§4's reasoning — the server has no business knowing which
	// typefaces exist), but a scaling factor is arithmetic the client and the
	// server both have to agree about, and 137% is not a position the dial has.
	//
	// 0 is accepted and means "not chosen", which is how a reader clears one.
	for i, want := range []*int{in.SizeDisplay, in.SizeUI, in.SizeMono, in.SizeHand} {
		if want == nil {
			continue
		}
		if !validSizeFactor(*want) {
			writeErr(w, http.StatusBadRequest, "text size must be 75, 100, 125, 150, 175 or 200")
			return
		}
		*sizeFactorPtrs(&cur)[i] = *want
	}
	// The quote's two dials, closed sets for the same reason and refused the same
	// way. 0 is a real value in both and is how a reader clears one.
	if in.QuoteLeading != nil {
		if !validQuoteLeading(*in.QuoteLeading) {
			writeErr(w, http.StatusBadRequest, "quote line height must be 130, 145, 155, 170 or 190, or 0 for the app's own")
			return
		}
		cur.QuoteLeading = *in.QuoteLeading
	}
	if in.QuoteMeasure != nil {
		if !validQuoteMeasure(*in.QuoteMeasure) {
			writeErr(w, http.StatusBadRequest, "quote line length must be 45, 55, 66 or 80 characters, or 0 for the full width")
			return
		}
		cur.QuoteMeasure = *in.QuoteMeasure
	}
	// Empty is a real value here too: it is "I have not chosen", which is what a
	// reader who wants the client's own default stores. REFUSED rather than
	// silently dropped when the shape is wrong, because unlike a face token there
	// is no visible fallback that tells them so — the language would simply not
	// change, which reads as a broken control.
	if in.Locale != nil {
		v := i18n.NormalizeCode(*in.Locale)
		if v == "" && strings.TrimSpace(*in.Locale) != "" {
			writeErr(w, http.StatusBadRequest,
				"locale must be a short language code like en, bn or pt-br")
			return
		}
		cur.Locale = v
	}
	// An EMPTY string is a real value here — "clear every mark I set" — so this
	// cannot use the `!= ""` shorthand its neighbour above uses.
	if in.LanguageMarks != nil {
		norm, ok := normalizeLanguageMarks(*in.LanguageMarks)
		if !ok {
			writeErr(w, http.StatusBadRequest,
				"languageMarks must be a JSON object of language name to a short mark")
			return
		}
		cur.LanguageMarks = norm
	}
	// The same shape and the same reason: an empty array is "I withdraw the
	// declaration", which is a real request and not an omission.
	if in.ReadLanguages != nil {
		norm, ok := normalizeReadLanguages(*in.ReadLanguages)
		if !ok {
			writeErr(w, http.StatusBadRequest,
				"readLanguages must be a JSON array of language names")
			return
		}
		cur.ReadLanguages = norm
	}
	// An EMPTY object is "put everything back to the default", which is a real
	// request: it is what the master slider at quote-first with no custom rows
	// means, and normalizeTextOrder returns "" for it rather than storing a blob
	// that says nothing.
	if in.TextOrder != nil {
		norm, ok := normalizeTextOrder(*in.TextOrder)
		if !ok {
			writeErr(w, http.StatusBadRequest,
				"textOrder must be a JSON object of "+strings.Join(textOrders, " / ")+" states")
			return
		}
		cur.TextOrder = norm
	}
	// The same "empty means default" reading as TextOrder above: a table with
	// every row cleared normalises to "" rather than to "{}", so clearing the last
	// row leaves the account as it was before the first one was set.
	if in.FontsByLanguage != nil {
		norm, ok := normalizeFontsByLanguage(*in.FontsByLanguage)
		if !ok {
			writeErr(w, http.StatusBadRequest,
				"fontsByLanguage must be a JSON object of language name -> face token")
			return
		}
		cur.FontsByLanguage = norm
	}
	if in.VoicesByLanguage != nil {
		norm, ok := normalizeVoicesByLanguage(*in.VoicesByLanguage)
		if !ok {
			writeErr(w, http.StatusBadRequest,
				"voicesByLanguage must be a JSON object of language code -> voice name")
			return
		}
		cur.VoicesByLanguage = norm
	}
	if in.FontsByLocale != nil {
		norm, ok := normalizeFontsByLocale(*in.FontsByLocale)
		if !ok {
			writeErr(w, http.StatusBadRequest,
				"fontsByLocale must be a JSON object of locale code -> role -> face token")
			return
		}
		cur.FontsByLocale = norm
	}
	// Category slots. Set before the validation switch so a bad value is caught
	// there rather than normalised into something the caller did not ask for.
	catNameTooLong := false
	inNames := []*string{in.CatName1, in.CatName2, in.CatName3, in.CatName4, in.CatName5, in.CatName6}
	inColors := []*string{in.CatColor1, in.CatColor2, in.CatColor3, in.CatColor4, in.CatColor5, in.CatColor6}
	inHidden := []*bool{in.CatHidden1, in.CatHidden2, in.CatHidden3, in.CatHidden4, in.CatHidden5, in.CatHidden6}
	curNames, curColors, curHidden := catNamePtrs(&cur), catColorPtrs(&cur), catHiddenPtrs(&cur)
	for i := 0; i < catSlots; i++ {
		if inNames[i] != nil {
			// Refused, not truncated. Every other short free-text field on this
			// server rejects an over-long value rather than storing a cut-off
			// one, and a name that comes back shorter than you typed it is a
			// worse answer than being told it does not fit.
			n, ok := trimCap(*inNames[i], catNameMax)
			if !ok {
				catNameTooLong = true
			}
			*curNames[i] = n
		}
		if inColors[i] != nil {
			*curColors[i] = strings.TrimSpace(*inColors[i])
		}
		if inHidden[i] != nil {
			*curHidden[i] = *inHidden[i]
		}
	}
	// 0 is "not saying", exactly as it is in storage — which is what lets a client
	// PUT the whole preferences struct without having to know this field exists.
	// "Never expire" is -1 for the same reason: an absent int and a deliberate one
	// have to be tellable apart, and JSON gives no way to do that at 0.
	if in.TrashDays != nil && *in.TrashDays != 0 {
		if !trashDayChoices[*in.TrashDays] {
			writeErr(w, http.StatusBadRequest, "trashDays must be 7, 30, 90, or -1 for never")
			return
		}
		cur.TrashDays = *in.TrashDays
	}
	if in.SRDaily != nil && *in.SRDaily != 0 {
		cur.SRDaily = *in.SRDaily
	}
	if in.SRReviewScope != nil && *in.SRReviewScope != "" {
		cur.SRReviewScope = *in.SRReviewScope
	}
	// AN EMPTY STRING IS A REAL VALUE HERE — it is "back to defaults" — so this
	// takes the pointer as presence, the way the colour names do, and not the
	// `!= ""` shorthand the older string fields use. Sending `""` is exactly what
	// the Back-to-defaults button does.
	if in.SRQuestions != nil {
		cur.SRQuestions = normalizeReviewQuestions(*in.SRQuestions)
	}
	// Empty is "back to defaults" here too, so presence is the pointer.
	if in.SRTuning != nil {
		cur.SRTuning = normalizeReviewTuning(*in.SRTuning)
	}
	if in.SRSeen != nil && *in.SRSeen != 0 {
		cur.SRSeen = *in.SRSeen
	}
	// A bool has no "empty" sentinel, so presence is the pointer being non-nil.
	if in.SRPracticeCounts != nil {
		cur.SRPracticeCounts = *in.SRPracticeCounts
	}
	if in.SRStart != nil {
		cur.SRStart = normalizeReviewStart(*in.SRStart)
	}
	if in.LocaleFallback != nil {
		// Normalised through the same function the locale itself is, so a code
		// this build has never heard of reads as unset rather than as a language.
		cur.LocaleFallback = i18n.NormalizeCode(*in.LocaleFallback)
	}
	if in.SRTier != nil {
		cur.SRTier = normalizeReviewTier(*in.SRTier)
	}
	if in.SRLadder != nil {
		cur.SRLadder = *in.SRLadder
	}
	if in.SRSubmit != nil {
		cur.SRSubmit = *in.SRSubmit
	}
	if in.Tour != nil && *in.Tour != "" {
		cur.Tour = *in.Tour
	}
	// Step 0 is a real resume point (postponed on the welcome step), so presence
	// is the signal here too — not the zero-value guard the other ints use.
	if in.TourStep != nil {
		cur.TourStep = *in.TourStep
	}
	// Presence, not truth: `false` is the whole point of these four — it is what
	// turning a section back ON looks like, and on the anthologies switch it is
	// what turning it back OFF looks like — so they cannot use the `!= nil && *v`
	// guard the strings use.
	if in.HideLibrary != nil {
		cur.HideLibrary = *in.HideLibrary
	}
	if in.HideCatalogue != nil {
		cur.HideCatalogue = *in.HideCatalogue
	}
	if in.HideQuotes != nil {
		cur.HideQuotes = *in.HideQuotes
	}
	if in.ShowAnthologies != nil {
		cur.ShowAnthologies = *in.ShowAnthologies
	}
	// Pointer-typed like the rest, and an EMPTY string is a real value here: it
	// means "back to the declared order", which is how a reset is spelled.
	if in.SectionOrder != nil {
		cur.SectionOrder = *in.SectionOrder
	}
	if in.GroundLight != nil {
		cur.GroundLight = *in.GroundLight
	}
	if in.GroundDark != nil {
		cur.GroundDark = *in.GroundDark
	}
	if in.TexTweak != nil {
		cur.TexTweak = *in.TexTweak
	}
	if in.TrueGlass != nil {
		cur.TrueGlass = *in.TrueGlass
	}
	if in.SavedThemes != nil {
		cur.SavedThemes = *in.SavedThemes
	}
	switch {
	case badTileName(cur.TileGround), badTileName(cur.TileShell),
		badTileName(cur.TileCard), badTileName(cur.TileCover):
		writeErr(w, http.StatusBadRequest,
			"a texture override must be a tile name: lowercase letters, digits and hyphens")
		return
	case !prefMaterialSets[cur.MaterialSet]:
		writeErr(w, http.StatusBadRequest,
			"materialSet must be manuscript, film-assembly, office, school, atelier, bindery, quarry or atrium")
		return
	case !prefThemes[cur.Theme]:
		writeErr(w, http.StatusBadRequest, "theme must be light, dark or system")
		return
	case !prefAccents[cur.Accent]:
		writeErr(w, http.StatusBadRequest, "accent must be terracotta, ochre, olive or slate")
		return
	case !prefContrasts[cur.Contrast]:
		writeErr(w, http.StatusBadRequest, "contrast must be auto or more")
		return
	// THE RANGE WIDENED FROM 2-10 TO 5-20 on the owner's instruction, the v3 pack
	// having drawn 5-60. An account already holding 2, 3 or 4 keeps it — this
	// validates what is being WRITTEN, and nothing rewrites a stored value — but
	// cannot set one of those again without going through the slider's new floor.
	case cur.SRDaily < 5 || cur.SRDaily > 20:
		writeErr(w, http.StatusBadRequest, "srDaily must be between 5 and 20")
		return
	case catNameTooLong:
		writeErr(w, http.StatusBadRequest,
			fmt.Sprintf("a category name must be %d characters or fewer", catNameMax))
		return
	case cur.CatName1 != "":
		writeErr(w, http.StatusBadRequest,
			"the first colour is the default one quotes get when nobody chooses, so it cannot be named")
		return
	case cur.CatHidden1:
		writeErr(w, http.StatusBadRequest,
			"the first colour is the default one quotes get when nobody chooses, so it cannot be hidden")
		return
	case !catColorsValid(&cur):
		writeErr(w, http.StatusBadRequest,
			"a category colour must be a #rrggbb hex, and not one of the theme accents")
		return
	case !srScopeValid(cur.SRReviewScope):
		writeErr(w, http.StatusBadRequest, "srReviewScope must be books, movies, quotes or both, or a comma-separated combination")
		return
	case cur.SRSeen < 1.0 || cur.SRSeen > 1.5:
		writeErr(w, http.StatusBadRequest, "srSeen must be between 1.0 and 1.5")
		return
	case !tourStates[cur.Tour]:
		writeErr(w, http.StatusBadRequest, "tour must be done, skipped or postponed")
		return
	case cur.TourStep < 0 || cur.TourStep > 99:
		writeErr(w, http.StatusBadRequest, "tourStep must be between 0 and 99")
		return
	case cur.HideLibrary && cur.HideCatalogue && cur.HideQuotes:
		// Refused rather than quietly corrected, on the rule review_questions.go
		// states for a deck: accepting it and handing back a different set is a
		// control that flips back under the reader's finger and explains nothing.
		// The message names the way out.
		//
		// THREE-WAY, AND ShowAnthologies IS DELIBERATELY NOT IN IT. Anthologies is
		// a way of reading quotes that live in the other three, so it cannot stand
		// in for them — and it is off by default, so a four-way test would be a
		// rule satisfied by a section no existing account has. The client applies
		// the same three-way rule (routes.js visibleSections), which is what stops
		// the Features switch moving under a finger and reverting on reload.
		writeErr(w, http.StatusBadRequest,
			"at least one of the Library, the Catalogue or Quotes has to stay visible — turn another one on first")
		return
	}
	raw, err := json.Marshal(cur)
	if err != nil {
		internalError(w, r, "marshal prefs", err)
		return
	}
	if _, err := s.Store.DB.Exec(
		`UPDATE users SET preferences = ? WHERE id = ?`, string(raw), userID(r)); err != nil {
		internalError(w, r, "save prefs", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handlePassword(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBody)
	var req struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if msg := passwordProblem(req.New); msg != "" {
		writeErr(w, http.StatusBadRequest, "new "+msg)
		return
	}
	var hash string
	if err := s.Store.DB.QueryRow(
		`SELECT password_hash FROM users WHERE id = ?`, userID(r),
	).Scan(&hash); err != nil {
		internalError(w, r, "load password hash", err)
		return
	}
	if !auth.CheckPassword(hash, req.Current) {
		writeErr(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}
	// A temporary password stays temporary if it is chosen again.
	if req.New == req.Current && mustChangePassword(s.Store.DB, userID(r)) {
		writeErr(w, http.StatusBadRequest, "choose a password of your own, not the one you were given")
		return
	}
	newHash, err := auth.HashPassword(req.New)
	if err != nil {
		internalError(w, r, "hash password", err)
		return
	}
	if _, err := s.Store.DB.Exec(
		`UPDATE users SET password_hash = ?, must_change_password = 0 WHERE id = ?`, newHash, userID(r),
	); err != nil {
		internalError(w, r, "update password", err)
		return
	}
	// Revoke every existing session for this user (a leaked cookie must not
	// survive a password change), then re-issue one for the current caller so
	// changing your own password doesn't log you out.
	if err := s.Sessions.DeleteAllForUser(userID(r)); err != nil {
		internalError(w, r, "revoke sessions", err)
		return
	}
	token, err := s.Sessions.Create(userID(r))
	if err != nil {
		internalError(w, r, "create session", err)
		return
	}
	http.SetCookie(w, s.sessionCookie(token, int(auth.SessionLifetime.Seconds())))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// Password shape (1.4.1). The upper bound used to be bcrypt's own 72-byte limit,
// validated only so a long password returned a clean 400 instead of a 500 out of
// HashPassword. It is 20 CHARACTERS now, and the alphabet is printable ASCII, for
// a reason beyond taste: a password is also a backup-archive passphrase (see
// backup_crypto.go), so it has to survive being typed on a phone keyboard, on
// another machine's keyboard, and possibly months later on a fresh install where
// getting it wrong means the archive does not open. Diacritics and non-Latin
// input are exactly what does not survive that trip — the same glyph can arrive
// as one code point or as two, and the bytes that get hashed differ.
const (
	minPasswordChars = 8
	maxPasswordChars = 20
)

// asciiPrintable reports whether every byte is in the printable ASCII range
// (0x20 space through 0x7E "~"). A multi-byte UTF-8 sequence necessarily has a
// byte ≥ 0x80, so scanning bytes rejects every non-ASCII rune without decoding.
func asciiPrintable(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

func passwordProblem(pw string) string {
	switch {
	case len(pw) < minPasswordChars:
		return "password must be at least 8 characters"
	// Length in BYTES is the right check given asciiPrintable below: for ASCII
	// the two are the same, and a non-ASCII password is refused outright.
	case len(pw) > maxPasswordChars:
		return "password must be at most 20 characters"
	case !asciiPrintable(pw):
		return "password may use letters, digits and punctuation only — no accents or non-Latin characters"
	}
	return ""
}

func (s *Server) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   s.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	}
}
