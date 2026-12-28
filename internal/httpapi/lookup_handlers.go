package httpapi

import (
	"cmp"
	"errors"
	"maps"
	"net/http"
	"strconv"
	"strings"

	"tippani/internal/metadata"
	"tippani/internal/olog"
)

// handleBookLookup implements POST /books/lookup (PLAN §6): on-demand only,
// candidate list -> user picks -> POST /books persists.
func (s *Server) handleBookLookup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ISBN   string `json:"isbn"`
		Title  string `json:"title"`
		Author string `json:"author"` // when known, refines + ranks the match (name AND author)
		ASIN   string `json:"asin"`   // Kindle/print ASIN — enables the Amazon source
	}
	if !decodeBody(w, r, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Author = strings.TrimSpace(req.Author)
	req.ISBN = strings.TrimSpace(req.ISBN)
	req.ASIN = strings.TrimSpace(req.ASIN)
	olog.Tracef("[meta] handleBookLookup isbn=%q title=%q asin=%q", req.ISBN, req.Title, req.ASIN)
	if req.ISBN == "" && req.Title == "" && req.ASIN == "" {
		writeErr(w, http.StatusBadRequest, "isbn, title, or asin is required")
		return
	}
	jobSubject(r.Context(), cmp.Or(req.Title, req.ISBN, req.ASIN))
	var isbn string
	if req.ISBN != "" {
		// The same reason the save form gives. A look-up is the OTHER place somebody
		// types an ISBN by hand, and it is where a mistyped one is most likely — the
		// number is being copied off a book at the time.
		if why := metadata.ISBNProblem(req.ISBN); why != "" {
			writeErr(w, http.StatusBadRequest, why)
			return
		}
		isbn = metadata.NormalizeISBN(req.ISBN)
	}
	gkey, err := s.Store.GetSetting(settingGoogleBooksKey)
	if err != nil {
		internalError(w, r, "load google books key", err)
		return
	}

	// Google Books + Open Library, only when there's an isbn/title to query.
	var cands []metadata.BookCandidate
	var searchErr error
	if isbn != "" || req.Title != "" {
		cands, searchErr = s.searchBooks(r.Context(), isbn, req.Title, req.Author, gkey)
		// GET /metadata/status surfaces this (§10). The COUNT goes with it now:
		// a books search that works and finds nothing, over and over, is a fault
		// the old boolean could not express — see metadata_faults.go.
		s.recordBooksLookup(r.Context(), cands, searchErr)
	}

	// Amazon (opt-in): an ASIN + a stored session cookie. Best-effort and
	// prepended, since for Kindle books it's usually the best match; its errors
	// are swallowed so Google/OL results still show.
	if req.ASIN != "" {
		if cookie, _ := s.Store.GetSetting(settingAmazonCookie); cookie != "" {
			domain, _ := s.Store.GetSetting(settingAmazonDomain)
			a, aerr := metadata.FetchAmazonBook(r.Context(), req.ASIN, cookie, domain)
			s.recordAsk(r.Context(), faultAreaBooks, "amazon", one(a != nil), "", aerr)
			if aerr == nil {
				if a.ISBN13 == "" {
					a.ISBN13 = isbn
				}
				cands = append([]metadata.BookCandidate{*a}, cands...)
			}
		}
	}

	if len(cands) == 0 {
		// Nothing found. The dominant keyless failure is Google's shared daily
		// quota (429) — say so with the one-step remedy, not a generic error.
		if errors.Is(searchErr, metadata.ErrQuota) {
			olog.Errorf(olog.CodeMetaLookupFailed, "[meta] book lookup isbn=%q title=%q: google quota/key rejected (own key set=%t): %v",
				isbn, req.Title, gkey != "", searchErr)
			msg := "Google Books' free shared quota is used up for today, and Open Library " +
				"had no match. Add your own free Google Books API key in Settings › Connections " +
				"— it's instant and gives you a private quota."
			if gkey != "" {
				msg = "Your Google Books API key was rejected or is out of quota, and Open " +
					"Library had no match. Check the key in Settings › Connections."
			}
			writeErr(w, http.StatusBadGateway, msg)
			return
		}
		if searchErr != nil {
			// The client only sees "book lookup failed" — log the real cause.
			logOutwardFailure(olog.CodeMetaLookupFailed, searchErr, "[meta] book lookup isbn=%q title=%q failed: %v", isbn, req.Title, searchErr)
			writeErr(w, http.StatusBadGateway, "book lookup failed")
			return
		}
	}
	if cands == nil {
		cands = []metadata.BookCandidate{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"candidates": cands})
}

// handleMovieLookup implements POST /movies/lookup (PLAN §6). It queries every
// configured supplier (TMDB and/or TheTVDB) for the requested media_type and
// merges the candidates, each tagged with its source — mirroring how book
// lookup blends Google Books + Open Library. A source with no key is skipped;
// only when NO source is configured do we answer 503.
//
// A tmdb_id/tvdb_id in the body PINS that supplier's record: it is fetched by
// id and listed first, ahead of whatever the title search guessed at. That is
// the point of being able to type the ids — a title search cannot tell two films
// called "Persuasion" apart, and an id can.
func (s *Server) handleMovieLookup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title     string `json:"title"`
		Year      int    `json:"year"`
		MediaType string `json:"media_type"` // "movie" (default) | "show" | "game"
		TMDBID    int64  `json:"tmdb_id"`    // pin TMDB's record for this id
		TVDBID    int64  `json:"tvdb_id"`    // pin TheTVDB's record for this id
		IGDBID    int64  `json:"igdb_id"`    // pin IGDB's record for this id
	}
	if !decodeBody(w, r, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" && req.TMDBID <= 0 && req.TVDBID <= 0 && req.IGDBID <= 0 {
		writeErr(w, http.StatusBadRequest, "title, tmdb_id, tvdb_id, or igdb_id is required")
		return
	}
	mediaType := "movie"
	switch req.MediaType {
	case "show", "game":
		mediaType = req.MediaType
	}
	// The title, or the supplier's id when that is all the reader typed.
	jobSubject(r.Context(), cmp.Or(req.Title, pinnedID("tmdb", req.TMDBID), pinnedID("tvdb", req.TVDBID), pinnedID("igdb", req.IGDBID)))

	// GAMES TAKE A DIFFERENT SUPPLIER ENTIRELY, so they branch before the
	// TMDB/TVDB pair rather than joining their candidate merge. Neither of those
	// two has games at all, so running them for a game would spend two requests
	// to guarantee zero hits — and, worse, a title that happens to name both a
	// film and a game ("Alan Wake") would return the FILM as a candidate for a
	// game lookup, which reads as a successful match.
	if mediaType == "game" {
		s.gameLookup(w, r, req.Title, req.Year, req.IGDBID)
		return
	}

	olog.Tracef("[meta] handleMovieLookup title=%q year=%d media=%s tmdb_id=%d tvdb_id=%d",
		req.Title, req.Year, mediaType, req.TMDBID, req.TVDBID)

	tmdb, _ := s.resolveTMDB()
	tvdb, _ := s.resolveTVDB()
	if tmdb == nil && tvdb == nil {
		// NEITHER supplier is configured, so the message names the one to
		// configure first — which since 2.2.0 is TheTVDB. It was tmdbKeyMissing,
		// and sending somebody to add a TMDB key when the default source is the
		// other one is a wrong turn the app itself caused. Both still work, and
		// the message says so.
		writeErr(w, http.StatusServiceUnavailable, movieKeysMissing)
		return
	}

	// Pinned first, so the record the user named outranks every guess. A pin
	// that fails (wrong id, supplier down) is not fatal on its own — the title
	// search is still worth running — so its message is only surfaced at the end
	// if nothing at all came back.
	cands := []metadata.MovieCandidate{}
	pinMsg, pinCode := "", 0
	pin := func(source, sourceID string) {
		d, msg, code := s.fetchSourceDetails(r.Context(), source, sourceID, mediaType)
		if d == nil {
			olog.Tracef("[meta] movie lookup pin %s#%s failed: %s", source, sourceID, msg)
			if pinMsg == "" {
				pinMsg, pinCode = msg, code
			}
			return
		}
		cands = append(cands, d.Candidate())
	}
	// THETVDB FIRST, HERE AND IN THE SEARCH BELOW, and the order is the whole of
	// what "the default source" means for a film or a show.
	//
	// It buys one thing TMDB cannot supply at any endpoint: an image PER ROLE.
	// TheTVDB's character record carries the character in costume beside the
	// actor's headshot, so a cast row seeded from it can show Amanda Waller rather
	// than Viola Davis. TMDB has a profile image per person and nothing per role.
	//
	// Nothing here is exclusive — both suppliers are still consulted and both sets
	// of hits are offered — so "default" is about which record is at the top of
	// the picker when a reader takes the first sensible-looking one, and which
	// record a title therefore ends up pinned to. Neither provider becoming
	// unreachable changes the other's behaviour: the partial-failure handling
	// below is unchanged.
	//
	// A request carrying BOTH ids is ordered the same way, deliberately. It means
	// the reader has already identified the title in both databases, and the
	// question this order answers is which of the two records the app should
	// prefer — the one with the character art.
	if req.TVDBID > 0 && tvdb != nil {
		pin("tvdb", strconv.FormatInt(req.TVDBID, 10))
	}
	if req.TMDBID > 0 && tmdb != nil {
		pin("tmdb", strconv.FormatInt(req.TMDBID, 10))
	}
	// A pinned record would otherwise appear twice — once by id, once as its own
	// search hit — and the duplicate reads as two different matches.
	seen := map[string]bool{}
	for _, c := range cands {
		seen[c.Source+"#"+c.SourceID] = true
	}
	add := func(found []metadata.MovieCandidate) {
		for _, c := range found {
			if seen[c.Source+"#"+c.SourceID] {
				continue
			}
			seen[c.Source+"#"+c.SourceID] = true
			cands = append(cands, c)
		}
	}

	// EACH SUPPLIER'S OWN ANSWER IS RECORDED, not the merged one, and that is the
	// point: this handler already tolerates one source being down while the other
	// answers — the reader sees candidates and nothing is reported — so the half
	// that failed is invisible to everyone unless it is written down here. That is
	// how an install can run for a month on TMDB alone and never be told TheTVDB
	// has been refusing since a key expired.
	var firstErr, tvdbErr error
	if tvdb != nil && req.Title != "" {
		c, err := tvdb.Search(r.Context(), req.Title, req.Year, mediaType)
		if err != nil {
			firstErr, tvdbErr = err, err
		} else {
			add(c)
		}
		s.recordLookup(faultAreaFilms, "tvdb", len(c), "", err)
	}
	if tmdb != nil && req.Title != "" {
		var c []metadata.MovieCandidate
		var err error
		if mediaType == "show" {
			c, err = tmdb.SearchTV(r.Context(), req.Title, req.Year)
		} else {
			c, err = tmdb.Search(r.Context(), req.Title, req.Year)
		}
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
		} else {
			add(c)
		}
		s.recordLookup(faultAreaFilms, "tmdb", len(c), "", err)
	}
	olog.Tracef("[meta] movie lookup %q year=%d media=%s: tmdb=%t tvdb=%t -> %d candidate(s), err=%v",
		req.Title, req.Year, mediaType, tmdb != nil, tvdb != nil, len(cands), firstErr)

	// THETVDB NOT ANSWERING IS A FIELD OF ITS OWN, beside an error or beside TMDB's hits. The cast fill keeps only
	// TheTVDB's hits, so without it that reads as no match (W-330). Not a warning: the lookup screens draw those, and
	// this one is for a caller that wanted TheTVDB in particular. A refused key is said in words instead.
	down := map[string]any{}
	if tvdbErr != nil && !errors.Is(tvdbErr, metadata.ErrTVDBAuth) {
		down["tvdb_failed"] = failureReason(tvdbErr)
	}

	// A lookup that was nothing but a pin has no search error to report, so the
	// pin's own failure is the only thing left to say.
	if len(cands) == 0 && firstErr == nil && pinMsg != "" {
		writeErr(w, pinCode, pinMsg)
		return
	}

	// Only surface an error when nothing came back at all — a partial failure
	// (one source down, the other returning hits) still yields useful results.
	if len(cands) == 0 && firstErr != nil {
		// The client only sees a short message; log the real provider cause.
		logOutwardFailure(olog.CodeMetaLookupFailed, firstErr, "[meta] movie lookup %q year=%d media=%s failed: %v",
			req.Title, req.Year, mediaType, firstErr)
		switch {
		case errors.Is(firstErr, metadata.ErrTMDBAuth):
			writeErr(w, http.StatusBadGateway,
				"TMDB rejected the key. A v4 token starts with 'ey' — paste the v3 API key "+
					"(not the account username) in Settings › Connections, or re-check the token.")
		case errors.Is(firstErr, metadata.ErrTVDBAuth):
			writeErr(w, http.StatusBadGateway,
				"TheTVDB rejected the key — re-check it in Settings › Connections.")
		case len(down) > 0: // TheTVDB did not answer: the two sentences below, with the field beside them.
			sentence := "movie lookup failed"
			if mediaType == "show" {
				sentence = showLookupFailed
			}
			writeErrDetail(w, http.StatusBadGateway, sentence, down)
		case mediaType == "show":
			writeErr(w, http.StatusBadGateway, showLookupFailed)
		default:
			writeErr(w, http.StatusBadGateway, "movie lookup failed")
		}
		return
	}
	out := map[string]any{"candidates": cands}
	maps.Copy(out, down)
	// A SUPPLIER THAT WAS ASKED AND REFUSED, said out loud even though the other
	// one answered.
	//
	// The partial-failure rule above is right — one supplier being down must not
	// hide the other's hits — but it was also SILENT, and silence is how a reader
	// comes to believe TheTVDB is answering when TMDB is. The reported case:
	// "TVDB says the API key is inactive! but i can search TVDB from the app!"
	// Both halves were true and the second was TMDB.
	//
	// Only for an auth failure, and only when there are hits to explain. A
	// timeout is noise the reader can do nothing about; a rejected key is a thing
	// to go and fix, and the fix is usually the PIN — TheTVDB's free
	// user-supported key does not log in without one.
	if errors.Is(tvdbErr, metadata.ErrTVDBAuth) && len(cands) > 0 {
		out["warning"] = "TheTVDB rejected the key, so these results are TMDB's. " +
			"A free (user-supported) TheTVDB key also needs your subscriber PIN — " +
			"add it in Settings › Connections."
	}
	writeJSON(w, http.StatusOK, out)
}

// gameLookup is the games arm of POST /movies/lookup. Same response shape as the
// film path — {candidates: [...]} — so the picker needs no second code path.
//
// A 503 for "no key" rather than an empty result, matching the film path: an
// empty candidate list means "IGDB has no such game", and answering that when the
// truth is "you never entered a key" sends the reader looking for a game that is
// there.
func (s *Server) gameLookup(w http.ResponseWriter, r *http.Request, title string, year int, igdbID int64) {
	olog.Tracef("[meta] gameLookup title=%q year=%d igdb_id=%d", title, year, igdbID)
	igdb, _ := s.resolveIGDB()

	cands := []metadata.MovieCandidate{}
	seen := map[string]bool{}
	add := func(found []metadata.MovieCandidate) {
		for _, c := range found {
			if seen[c.SourceID] {
				continue
			}
			seen[c.SourceID] = true
			cands = append(cands, c)
		}
	}

	// The pinned record first, exactly as the film path does it: an id names one
	// game and a title search cannot.
	var pinMsg string
	if igdbID > 0 && igdb != nil {
		d, err := igdb.Details(r.Context(), strconv.FormatInt(igdbID, 10))
		s.recordAsk(r.Context(), faultAreaGames, "igdb", one(d != nil), "", err)
		if err == nil {
			add([]metadata.MovieCandidate{d.Candidate()})
		} else {
			olog.Tracef("[meta] game lookup pin igdb#%d failed: %v", igdbID, err)
			pinMsg = "that IGDB id did not resolve to a game"
			if errors.Is(err, metadata.ErrIGDBAuth) {
				pinMsg = ""
			}
		}
	}

	var searchErr error
	if title != "" && igdb != nil {
		c, err := igdb.Search(r.Context(), title, year)
		if err != nil {
			searchErr = err
		} else {
			add(c)
		}
		// RECORDED EVEN THOUGH WIKIDATA CATCHES THE FALL, and because of it: the
		// floor below means a reader with a dead IGDB pair still gets candidates,
		// so nothing on any screen would ever say the pair had stopped working.
		// A thinner record arriving silently in place of a full one is exactly the
		// kind of degradation a status card exists to name.
		s.recordLookup(faultAreaGames, "igdb", len(c), "", err)
	}

	// WIKIDATA IS THE FLOOR UNDER IGDB, and it runs only when IGDB did not
	// answer — never as a second opinion beside it.
	//
	// Games were the one medium in the app with no floor. Books need no key,
	// films run on a shared built-in TMDB key, and a game needed a Twitch
	// application, a client id and a secret before it could be looked up at all
	// — so the medium with the highest setup cost was also the only one that
	// answered 503 and told you to type it in yourself. It now degrades the way
	// the others do.
	//
	// Thinner, and deliberately tagged so: a Wikidata game usually arrives with
	// no cover art (the art is not freely licensed) and a one-line description
	// where IGDB gives a paragraph. The candidate carries `source: "wikidata"`,
	// so the picker can say where a record came from and the reader can see that
	// this one is the fallback before choosing it.
	//
	// The FOUR cases are one case, and for a long time this counted three.
	// Unconfigured (igdb == nil), refused credentials, and a query that errored
	// were the three; the fourth is IGDB answering perfectly well and finding
	// NOTHING, which is the commonest of the lot and was the one the gate let
	// through to an empty screen.
	//
	// It is the same sentence either way from where the reader sits: they typed a
	// title and got no candidates. `len(cands) == 0` already says that — the inner
	// test could only ever narrow it to the three ways of failing that are not
	// simply "no match", and a fallback that declines to run precisely when the
	// supplier above it is healthy is a fallback for the rarest case instead of
	// the usual one.
	if len(cands) == 0 && title != "" {
		wd, wdErr := metadata.SearchGamesWikidata(r.Context(), title, year)
		if wdErr != nil {
			olog.Tracef("[meta] game lookup wikidata fallback %q failed: %v", title, wdErr)
		} else {
			add(wd)
		}
		// RECORDED LIKE EVERY OTHER SUPPLIER, and it was the only one that was
		// not. Wikidata is the floor under IGDB — it runs when the pair is
		// missing or failed, which is exactly when a reader most needs to know
		// whether the thing catching them is itself working — and it answered
		// into silence: its row on the sources console read "nothing has asked
		// it yet" however many games it had found. That is the same defect as
		// Open Library's, one screen along, and a rating found it in the same
		// pass.
		s.recordLookup(faultAreaGames, "wikidata", len(wd), "", wdErr)
		if len(cands) > 0 {
			olog.Tracef("[meta] game lookup %q served %d candidate(s) from wikidata", title, len(cands))
			// The fallback answering is not an error, so a search failure that
			// it covered for must not be reported as one below.
			searchErr, pinMsg = nil, ""
		}
	}

	// Nothing anywhere, and no key at all: the message names the missing pair,
	// because "no results" would be false — nothing was asked.
	if len(cands) == 0 && igdb == nil && searchErr == nil {
		writeErr(w, http.StatusServiceUnavailable, igdbKeyMissing)
		return
	}
	if len(cands) == 0 && searchErr == nil && pinMsg != "" {
		writeErr(w, http.StatusNotFound, pinMsg)
		return
	}
	if len(cands) == 0 && searchErr != nil {
		logOutwardFailure(olog.CodeMetaIGDBLookup, searchErr, "[meta] game lookup %q year=%d failed: %v", title, year, searchErr)
		if errors.Is(searchErr, metadata.ErrIGDBAuth) {
			writeErr(w, http.StatusBadGateway,
				"IGDB rejected the credentials. Twitch answers a wrong client id OR secret the same way, "+
					"so re-check both in Settings › Connections.")
			return
		}
		writeErr(w, http.StatusBadGateway, "game lookup failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"candidates": cands})
}

// pinnedID is a supplier's id as a lookup's subject names it, "tmdb:603", or ""
// for none.
func pinnedID(source string, id int64) string {
	if id <= 0 {
		return ""
	}
	return source + ":" + strconv.FormatInt(id, 10)
}
