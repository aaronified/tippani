package httpapi

// POST /images/search — "what pictures can this app find for this thing?"
//
// ONE ROUTE FOR THREE PICKERS, and that is the point of it. A book's cover, a
// film's poster and a person's portrait are three surfaces asking the same
// question of the same suppliers, and until now each answered it differently: a
// book's picker read whatever art the CATALOGUE lookup happened to return, a
// film's the same, and a person's had no answer at all — the people console
// opened a web image search in a browser tab and asked the reader to copy an
// address back into a text field.
//
// WHY IT IS NOT PART OF /books/lookup. That route answers with RECORDS — title,
// author, year, blurb, the fields a reader adopts to fill a form — and its
// candidates are things you can BE. Art is a different question with different
// suppliers and a different failure mode (a source with no key contributes
// nothing rather than making the call fail), and folding image results into a
// candidate list would put rows in the metadata picker that cannot be adopted as
// a record.
//
// THE SOURCES ARE WHATEVER IS CONFIGURED, and none of them is required:
//
//	amazon-by-id  keyless. A print ISBN (converted to the ISBN-10 the image CDN
//	              indexes by) or an ASIN addresses a cover directly. Checked with
//	              a HEAD before it is offered, because that CDN answers 200 with
//	              a placeholder for a book it does not stock.
//	google        the reader's own Custom Search key + engine id.
//	amazon-search the stored session cookie, which is the opt-in for scraping.
//
// Nothing here writes anything. The reader picks a URL and the existing
// user-image path stores it — which is the same path a pasted address has always
// taken, and is why an image from a host no allowlist knows about can be stored
// at all.

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"tippani/internal/metadata"
	"tippani/internal/olog"
)

// The image kinds a strip can be asked for. Named for the thing being pictured
// rather than for the screen asking, because two screens ask for a poster.
const (
	imageKindCover    = "cover"    // a book
	imageKindPoster   = "poster"   // a film, show or game
	imageKindPortrait = "portrait" // a person
	// A ROLE, WHICH IS NOT A PERSON AND NOT A WORK. Amanda Waller is a picture of
	// Viola Davis in costume, and neither "Viola Davis" nor "Suicide Squad" finds
	// it: the first finds the actor on a red carpet and the second finds the
	// poster. TheTVDB has an image per role and is the only supplier that does —
	// so every TMDB-sourced row, every game's typed voice cast, and every
	// character in a BOOK has never had a picture available to it at all.
	imageKindCharacter = "character"
)

// imageSearchMax is how many pictures one strip may carry, across all sources.
const imageSearchMax = 18

// handleImageSearch: POST /images/search
//
//	{kind, title, author, year, isbn, asin, media_type, name}
//	-> {images: [{url, thumb, source}], sources: {google: bool, amazon: bool},
//	    tried: [{source, supplier, hits, note, failed}]}
//
// `sources` is what the client needs to say something useful when the strip
// comes back empty: "nothing found" and "nothing is configured" are different
// answers and only one of them is the reader's to fix.
func (s *Server) handleImageSearch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind      string `json:"kind"`
		Title     string `json:"title"`
		Author    string `json:"author"`
		Name      string `json:"name"`  // portrait: the person · character: the role
		Actor     string `json:"actor"` // character: who plays it, when anybody does
		Year      int    `json:"year"`
		ISBN      string `json:"isbn"`
		ASIN      string `json:"asin"`
		MediaType string `json:"media_type"` // movie | show | game | book
		// THE PINNED IDENTITIES, sent as OUR ids and never as a supplier's.
		// The ladder needs a TheTVDB work id to find a role and a TheTVDB person
		// id to find a face, and both are read back from the reader's own rows —
		// so what crosses the wire is a cast row id and a person id, scoped by
		// user_id on arrival. A client that sent a tvdb_id directly could name a
		// work in somebody else's library; one that sends a cast_id can only ever
		// name its own, and a row that is not theirs costs the ladder its top
		// rung rather than leaking that the row exists.
		CastID   int64 `json:"cast_id"`
		PersonID int64 `json:"person_id"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	uid := userID(r)
	kind := strings.TrimSpace(req.Kind)
	switch kind {
	case imageKindCover, imageKindPoster, imageKindPortrait, imageKindCharacter:
	default:
		writeErr(w, http.StatusBadRequest, "kind must be cover, poster, portrait or character")
		return
	}
	subject := strings.TrimSpace(req.Name)
	if subject == "" {
		subject = strings.TrimSpace(req.Title)
	}
	if subject == "" && strings.TrimSpace(req.ISBN) == "" && strings.TrimSpace(req.ASIN) == "" {
		writeErr(w, http.StatusBadRequest, "a title, a name, an isbn or an asin is required")
		return
	}
	// The field this kind searches by: a person's or a role's name, a work's
	// title, or failing both the ISBN or ASIN.
	jobSubject(r.Context(), cmp.Or(subject, strings.TrimSpace(req.ISBN), strings.TrimSpace(req.ASIN)))
	cookie, err3 := s.Store.GetSetting(settingAmazonCookie)
	domain, err4 := s.Store.GetSetting(settingAmazonDomain)
	if err3 != nil || err4 != nil {
		internalError(w, r, "load image search settings", errors.Join(err3, err4))
		return
	}
	olog.Tracef("[meta] handleImageSearch kind=%s subject=%q amazon=%t", kind, subject, cookie != "")

	seen := map[string]bool{}
	images := []metadata.ImageHit{}
	add := func(hits ...metadata.ImageHit) {
		for _, h := range hits {
			if h.URL == "" || seen[h.URL] || len(images) >= imageSearchMax {
				continue
			}
			seen[h.URL] = true
			images = append(images, h)
		}
	}

	query := imageSearchQuery(kind, subject, req.Author, req.Actor, req.Title, req.MediaType, req.Year)

	// THE LADDER, ASSEMBLED BEFORE ANY RUNG RUNS. Order is priority, every rung
	// that applies still runs, and a rung that cannot run is simply absent — see
	// image_search_tiers.go for why that is the shape rather than a chain of ifs.
	var tiers []imageTier
	tier := func(t *imageTier) {
		if t != nil {
			tiers = append(tiers, *t)
		}
	}

	switch kind {
	case imageKindCharacter:
		// THE ROLE, FROM THE ONE SUPPLIER THAT HAS ROLES. Everything below it is
		// a search engine being asked to guess from a sentence.
		pin := s.castPinFor(uid, req.CastID)
		role := firstNonEmpty(subject, pin.Character)
		// FANDOM LEADS FOR A GAME, and the reason is that the two rungs above it
		// cannot answer at all: TheTVDB has no games, and Wikipedia writes about a
		// character only when the character is notable outside their own story —
		// which almost no game character is. A wiki has an article for every one of
		// them, with a picture. Asking Wikipedia first for a game spends a request
		// to be told nothing, before reaching the supplier that has the thing.
		//
		// Films and shows keep TheTVDB on top: it holds the actual photograph of
		// the actual role, which no wiki illustration is.
		if req.MediaType == "game" {
			tier(s.fandomCharacterTier(uid, pin, role, req.Title))
			tier(s.wikimediaCharacterTier(role, req.Title))
		} else {
			tier(s.tvdbCharacterTier(pin, subject))
			tier(s.wikimediaCharacterTier(role, req.Title))
			tier(s.fandomCharacterTier(uid, pin, role, req.Title))
		}
	case imageKindPortrait:
		pin := s.personPinFor(uid, req.PersonID, subject)
		cast := s.castPinFor(uid, req.CastID)
		castPersonID := ""
		if cast.Source == "tvdb" {
			castPersonID = cast.PersonID
		}
		tier(s.tvdbPortraitTier(uid, pin, castPersonID, subject))
		tier(s.tmdbPortraitTier(pin, subject))
		tier(s.wikimediaPortraitTier(pin, subject))
	case imageKindCover:
		// KEYLESS AND FIRST, so a reader who has configured nothing at all still
		// gets something for a book they typed an ISBN into. This is the half of
		// "Amazon" that needs no permission and no cookie: the CDN indexes covers
		// by ISBN-10, and it is a direct address rather than a search.
		isbn, asin := req.ISBN, req.ASIN
		tier(&imageTier{name: "amazon-by-id", run: func(ctx context.Context) []metadata.ImageHit {
			var out []metadata.ImageHit
			for _, u := range amazonCoverURLs(isbn, asin) {
				if metadata.ImageIsReal(ctx, u) {
					out = append(out, metadata.ImageHit{URL: u, Source: "amazon"})
				}
			}
			return out
		}})
	}

	// GOOGLE SITS BELOW EVERY PINNED SUPPLIER, which is where a search engine
	// belongs when another supplier holds the actual thing being asked for.
	//
	// It used to be two rungs — the Custom Search JSON API, then the results page
	// as a last resort. Google closed that API to new customers and set it to
	// retire on 1 January 2027, so the keyed rung was asking readers to register
	// for something they could not get and would lose. Reading the page is what
	// is left: worse in every way except the one that now decides it.
	tier(s.googleScrapeTier(query))
	if amazonSuits(kind) && cookie != "" {
		tier(&imageTier{name: "amazon-search", run: func(ctx context.Context) []metadata.ImageHit {
			hits, err := metadata.AmazonImageSearch(ctx, query, cookie, domain, 8)
			if err != nil {
				return nil
			}
			return hits
		}})
	}

	// EVERY RUNG'S OWN ACCOUNT OF ITS ATTEMPT, which is what an empty strip could
	// never give. `sources` says which suppliers were ASKED; this says what each
	// one did — how many pictures it found, and anything it has to add about how
	// it looked. A reader whose character has no picture can now see that Fandom
	// was reached, which wiki it decided the work lives on, and whether the miss
	// was the wiki or the page. Those are three different problems and only one of
	// them is theirs to fix.
	//
	// `failed` is set where the supplier did not answer (failureReason, or "other"):
	// a rung that could not ask is not a rung that found nothing. `supplier` is the
	// name the reader knows, as `source` is the rung's.
	type attempt struct {
		Source   string `json:"source"`
		Supplier string `json:"supplier"`
		Hits     int    `json:"hits"`
		Note     string `json:"note,omitempty"`
		Failed   string `json:"failed,omitempty"`
	}
	names := make([]string, 0, len(tiers))
	tried := make([]attempt, 0, len(tiers))
	for _, t := range tiers {
		names = append(names, t.name)
		ctx, heard := metadata.Listen(r.Context())
		hits := t.run(ctx)
		add(hits...)
		var failed error
		if len(hits) == 0 {
			failed = heard.Err()
		}
		who := faultSourceOf(t.name)
		// The keyless cover address has no fault row of its own and is Amazon to a reader.
		a := attempt{Source: t.name, Supplier: cmp.Or(who, "amazon"), Hits: len(hits)}
		if t.note != nil {
			a.Note = *t.note
		}
		if failed != nil {
			a.Failed = cmp.Or(failureReason(failed), "other")
		}
		tried = append(tried, a)
		// AND THE SERVER REMEMBERS, which is the half `tried` could never be.
		//
		// `tried` is this request's account of itself and dies with the response:
		// it tells the reader looking at ONE empty strip which rungs were asked.
		// It cannot tell anybody that a rung has answered nothing to everything
		// for a week, because nothing was keeping score — which is exactly the
		// state the owner reported ("google photo search is yielding zero results,
		// zilch") and exactly what no screen in the app could say.
		//
		// A SUPPLIER THAT DID NOT ANSWER is recorded as a failed call, and one that
		// answered with nothing as a call that found none, which is what the empty
		// run counts. A reader who closed the page mid-search records neither
		// (recordAsk).
		if who != "" {
			s.recordAsk(r.Context(), faultAreaPictures, who, len(hits), a.Note, failed)
		}
		if len(images) >= imageSearchMax {
			break // the cap is spent, and it was spent from the top
		}
	}
	olog.Tracef("[meta] image ladder kind=%s tiers=%v -> %d hit(s)", kind, names, len(images))

	// `sources` NAMES EVERY RUNG THIS REQUEST HAD, not the two it used to have.
	// The client uses it to tell "nothing found" from "nothing configured", and
	// after the ladder those are no longer the same two suppliers for every kind:
	// a character strip can be fully configured with no Google key at all, and
	// reporting only google/amazon would have it announce an unconfigured app to
	// a reader whose TheTVDB key is working.
	srcs := map[string]bool{
		"amazon": amazonSuits(kind) && cookie != "",
	}
	for _, t := range tiers {
		switch t.name {
		case "google-scrape":
			// Reported under the name the reader knows and the hits carry.
			srcs["google"] = true
		case "tvdb", "tmdb", "wikimedia", "fandom":
			srcs[t.name] = true
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"images": images, "sources": srcs, "tried": tried})
}

// amazonSuits reports whether the Amazon search scrape has any business
// answering this kind of strip.
//
// IT IS A SHOP, AND THAT IS THE WHOLE ARGUMENT. Amazon's search page indexes
// PRODUCTS, so it answers a title with the edition somebody sells and a poster
// with the print somebody sells — which is exactly right for a cover and a
// poster, and worthless for a face. Asked for "Hugo Weaving as V in V for
// Vendetta", it returns the DVD, a T-shirt and a mask, because those are the
// things it has; asked for an author's portrait it returns their books. Every
// one of those is a confident, well-lit, entirely wrong picture, and they crowd
// out the suppliers that do have faces by filling the strip first.
//
// So this is a whitelist and not a blacklist: a kind added later gets no Amazon
// until somebody decides it should, which is the safe direction for a source
// whose failure mode is plausible-looking junk rather than an empty strip.
//
// THE `sources` FLAG FOLLOWS THE SAME RULE, deliberately. That flag exists so
// the client can tell "nothing found" from "nothing configured", and reporting
// Amazon as a live source on a portrait strip it will never contribute to makes
// the client blame the search for a supplier that was never asked.
func amazonSuits(kind string) bool {
	return kind == imageKindCover || kind == imageKindPoster
}

// amazonCoverURLs is the keyless pair: the ASIN the reader typed, and the
// ISBN-10 a print ISBN converts to. Both may be empty, and a 979- ISBN converts
// to nothing at all (the CDN only indexes the 978- range).
func amazonCoverURLs(isbn, asin string) []string {
	var out []string
	if a := strings.TrimSpace(asin); a != "" {
		out = append(out, metadata.AmazonCoverURL(a))
	}
	if i := strings.TrimSpace(isbn); i != "" {
		if u := metadata.AmazonCoverByISBN(metadata.NormalizeISBN(i)); u != "" {
			out = append(out, u)
		}
	}
	return out
}

// imageSearchQuery is the sentence handed to a web image search, and the words
// in it are the difference between a poster and a fan drawing.
//
// The NOUN matters more than the title does: "Heat 1995 movie poster" finds the
// poster, "Heat" finds a thermodynamics diagram. So each kind names what it is
// after, and the year — which a catalogue search uses to disambiguate — is
// included for the same reason here.
func imageSearchQuery(kind, subject, author, actor, title, mediaType string, year int) string {
	parts := []string{subject}
	switch kind {
	case imageKindCover:
		if a := strings.TrimSpace(author); a != "" {
			parts = append(parts, a)
		}
		parts = append(parts, "book cover")
	case imageKindPoster:
		// A GAME HAS COVER ART AND NOT A POSTER, which is the word its pictures are
		// published under — so this one does not go through mediaNoun.
		if mediaType == "game" {
			parts = append(parts, "game cover art")
		} else {
			// A POSTER ALWAYS HAS A MEDIUM WORTH NAMING — this branch is only
			// reached for a screen work — so where the caller said nothing, the
			// branch itself knows enough to say "movie". That is the one place
			// the old default in mediaNoun was earning its keep, and it belongs
			// here, where "this is a screen work" is a fact rather than a guess.
			noun := mediaNoun(mediaType)
			if noun == "" {
				noun = "movie"
			}
			parts = append(parts, noun+" poster")
		}
	case imageKindPortrait:
		parts = append(parts, "portrait photo")
	case imageKindCharacter:
		// "ACTOR as CHARACTER in TITLE" IS THE SENTENCE THAT FINDS A ROLE, and it
		// is worth writing out rather than concatenating names: "as" is how a
		// still is captioned everywhere pictures of one are published, so the
		// three words carry more than the three names do. `subject` is the
		// character, so the actor goes in FRONT of it and the title after.
		//
		// Without an actor — a book's character, a game's typed cast, anything
		// nobody is credited for — the same sentence loses its subject, so the
		// role is named as a role instead: "character in TITLE the game".
		parts = nil
		if a := strings.TrimSpace(actor); a != "" {
			parts = append(parts, a, "as", subject)
		} else {
			parts = append(parts, subject, "character")
		}
		if tt := strings.TrimSpace(title); tt != "" {
			parts = append(parts, "in", tt)
		}
		// SKIPPED WHERE THERE IS NO NOUN, or the join leaves a double space in the
		// middle of the query — which Google forgives and a reader reading the
		// trace does not.
		//
		// AN ACTOR IS ITSELF A MEDIUM. Nobody is credited with playing a novel's
		// character, so a role that names a performer is a screen role whatever
		// the caller managed to say about the medium — and "X as Y in Z movie"
		// is the caption a still is published under. That inference is the whole
		// difference between this and the case the rule was written for: the
		// character sheet sent a bare name with nobody credited, and a bare name
		// is where a guessed noun turns a miss into a search for a film that was
		// never made.
		n := mediaNoun(mediaType)
		if n == "" && strings.TrimSpace(actor) != "" {
			n = "movie"
		}
		if n != "" {
			parts = append(parts, n)
		}
	}
	// A YEAR DISAMBIGUATES A WORK AND NOT A FACE. Two films share a title far
	// more often than two people share a name, and a portrait search narrowed by
	// a year finds that person in that year, which is not what was asked.
	if year > 0 && kind != imageKindPortrait {
		parts = append(parts, strconv.Itoa(year))
	}
	return strings.Join(parts, " ")
}

// mediaNoun is what to call the work in a search sentence, and it ANSWERS ONLY
// WHAT IT WAS TOLD — an unknown medium gets no noun. It used to answer "movie".
//
// That default is how a book character's search became a search for a film. A
// caller with nothing to say about the medium — and the character sheet was one,
// sending only a name — got "movie" appended to its query, so "Itkovian" went to
// Google as "Itkovian character movie" and came back with nothing, correctly.
// The owner: "WHY DOES ITKOVIAN YIELD ZERO HITS?"
//
// A WRONG NOUN IS WORSE THAN NO NOUN. Two of these words narrow a search usefully
// and one of them narrowed it to a film that does not exist — and the caller that
// triggered it was not a film caller answering badly, it was a caller with nothing
// to say. Silence is what "I do not know" should produce; guessing the commonest
// case is what makes a miss look like an honest empty result.
//
// THE DEFAULT WAS NOT WRONG EVERYWHERE, WHICH IS WHY IT MOVED RATHER THAN DIED.
// Deleting it outright broke the two callers that could justify it and a suite
// caught both: a poster search is only ever made for a screen work, and a role
// naming a credited performer is a screen role whatever the payload said, because
// nobody is credited with playing a novel's character. Both now supply "movie"
// themselves, at the site where it is a fact rather than a guess. A default in
// here could not tell those two from the one that had nothing to say.
//
// The callers that DO know still say so, and the one that did not now does — see
// the character sheet's `search()`.
func mediaNoun(mediaType string) string {
	switch mediaType {
	case "show":
		return "tv series"
	case "game":
		return "game"
	case "book":
		return "book"
	case "movie":
		return "movie"
	default:
		return ""
	}
}

// imageSearchConfigured reports whether a picture search can find anything —
// read by GET /metadata/status so a picker can offer the strip rather than
// promising a search with nothing behind it.
//
// IT IS ALWAYS TRUE NOW, and that is the honest answer rather than a shortcut.
// It was written when every rung needed a credential, so "is anything set up"
// was a real question. The ladder has since grown three keyless rungs —
// Wikimedia, Fandom, and TheTVDB on the bundled key — so a picture search always
// has somebody to ask. Kept as a function, and kept in the status payload,
// because the client asks the question and a constant is the correct answer to
// it rather than a reason to make the client stop asking.
func (s *Server) imageSearchConfigured(_ context.Context) bool { return true }

// faultSourceOf turns a rung's internal name into the supplier a reader would name,
// or "" for a rung that must not be judged this way at all.
//
// ONE TABLE, AND IT IS THE ONE THE RESPONSE ALREADY USES. `sources` in the reply
// below maps google-scrape onto "google" for exactly this reason — the reader knows
// the company, not the technique — and a second table in the client would be the
// same fact in two languages, drifting the first time a rung is renamed.
//
// `amazon-by-id` IS EXCLUDED, and this is the interesting entry. It is not a search:
// it composes a cover URL from an ISBN or an ASIN and asks whether a picture is
// there. Asked for a book with neither, it correctly does nothing and returns
// nothing — which, counted as an empty answer, would build a permanent run and put
// "Amazon found nothing" on the card of every reader who searches covers by title.
// A probe that was never given anything to probe with has not failed.
func faultSourceOf(rung string) string {
	switch rung {
	// "google-images" AND NOT "google", and the distinction is the reader's rather
	// than a nicety: `vocab.source.google.label` reads "Google Books", which is the
	// supplier behind a book lookup and has nothing to do with this rung. One label
	// for both would put "Google Books found nothing" on a card about pictures.
	case "google-scrape":
		return "google-images"
	case "amazon-search":
		return "amazon"
	case "amazon-by-id":
		return ""
	default:
		return rung
	}
}

// handleImagePreview: POST /images/preview  {url} -> {image: "data:<type>;base64,…"}
//
// THE PICTURE THE READER JUST CHOSE, HANDED BACK SO THE PAGE CAN FRAME IT. A cover
// picked from a search is held as an address until the form is saved, and the page
// may not load that address (its img-src is 'self' and `data:`) — and an image from
// another origin could not be drawn to a canvas and read back if it did. So the
// server fetches it, as it will on save, and returns the bytes as a `data:` URL,
// which the page may draw and which does not taint a canvas.
//
// NOTHING IS KEPT. The fetcher writes a file under a random name because that is
// what it does; it is read back and removed before the reply, as downloadSignature
// does, so previewing leaves no orphan in the covers directory however many pictures
// the reader looks at before choosing. The reader's framed result goes up by the
// ordinary upload, which is what stores it.
//
// Through `fetchUserImage` — the path a pasted address has always taken — because a
// web image search offers pictures from hosts no allowlist can name; the scheme
// check and the private-address dial guard are what bound it, and the 10 MB cap is
// the fetcher's own.
func (s *Server) handleImagePreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	address := strings.TrimSpace(req.URL)
	if address == "" {
		writeErr(w, http.StatusBadRequest, "url is required")
		return
	}
	file, err := s.fetchUserImage(r.Context(), address, s.coversDir())
	if err != nil {
		logOutwardFailure(olog.CodeCoverFetch, err, "[images] preview url=%q failed: %v", address, err)
		writeErr(w, http.StatusBadGateway, "that picture could not be fetched")
		return
	}
	defer s.removeCoverFile(file)
	raw, err := os.ReadFile(filepath.Join(s.coversDir(), file))
	if err != nil {
		internalError(w, r, "read previewed image", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"image": "data:" + previewType(file, raw) + ";base64," + base64.StdEncoding.EncodeToString(raw),
	})
}

// previewType is the media type a previewed picture's data: URL carries. net/http's sniffer
// never answers image/svg+xml (an SVG sniffs as text/xml or text/plain), and a page cannot decode an
// image under that type — so a fetched SVG, which the fetcher accepts, would not draw.
func previewType(file string, raw []byte) string {
	// The fetcher named the file by what it recognised the bytes as, and its SVG test looks past
	// a prolog, comments and a doctype; asking it again here with a shorter test would be two
	// rules for one question, so the name it chose is the answer.
	if strings.EqualFold(filepath.Ext(file), ".svg") {
		return "image/svg+xml"
	}
	return http.DetectContentType(raw)
}
