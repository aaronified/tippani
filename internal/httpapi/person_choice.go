package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strings"

	"tippani/internal/metadata"
	"tippani/internal/olog"
)

// WHICH PERSON IS MEANT (ADR-0995).
//
// A name is not a person. Open Library alone holds several authors called exactly
// "Bhagat Singh", and the app took the one with the most works: a record that
// mixes the revolutionary's books with computer textbooks and names no Wikidata
// item, so no signature ever arrived. Where the reader's library cannot tell the
// namesakes apart, the app now keeps a question and fills nothing until the
// reader answers it.
//
// EVERY BY-NAME LOOKUP COMES THROUGH resolveRecord: the portrait endpoint, a work
// page's headshots, a record's Fetch, the people job, the signature fetch and the
// re-verify. The link lookup has the same three gates (handlePersonLookup). A new
// path that asks a supplier about a name belongs behind one of the two.

const (
	choiceWaiting = "waiting"
	choiceNone    = "none"
	// choiceAside is a question "Not this person?" raised on a record that
	// already says who it is. It is answered by its id like any other, and until
	// then it is nowhere: not on Checks, not in its count, and it stops no lookup,
	// so crossing it out leaves the record as it was.
	choiceAside = "asked"

	// maxChoiceOptions is how many people one question offers, and
	// maxChoiceWorks how many of each one's works it lists.
	maxChoiceOptions = 8
	maxChoiceWorks   = 5
)

// choiceRef is a standing question as the other routes mention it.
type choiceRef struct {
	ID      int64  `json:"id"`
	State   string `json:"state"`
	Options int    `json:"options"`
}

// choiceData is what a question keeps of one person: what the option shows, and
// what picking it writes. The two pictures are columns beside it.
type choiceData struct {
	Name       string            `json:"name"`
	About      string            `json:"about,omitempty"`
	Born       string            `json:"born,omitempty"`
	Died       string            `json:"died,omitempty"`
	Founded    string            `json:"founded,omitempty"`
	Bio        string            `json:"bio,omitempty"`
	Works      []string          `json:"works,omitempty"`
	WorksTotal int               `json:"works_total,omitempty"`
	Sources    []string          `json:"sources"`
	Links      map[string]string `json:"links,omitempty"`
	Source     string            `json:"source"`
	SourceID   string            `json:"source_id"`
	ImageFrom  string            `json:"image_from,omitempty"`
}

// personAnswer is what a by-name lookup may write onto a record.
type personAnswer struct {
	source, sourceID, imageURL, bio, born, died string
	links                                       map[string]string
	signatureURL                                string
	unanswered                                  error
	// choice is a standing question: nothing may be written.
	choice *choiceRef
	// settled says who this is was decided (by the library, or by the record's
	// own identity), so no reference page is then looked up by name.
	settled bool
}

// personSources is the keyed suppliers as they are set up now.
func (s *Server) personSources() metadata.PersonSources {
	var src metadata.PersonSources
	src.TMDB, _ = s.resolveTMDB()
	src.IGDB, _ = s.resolveIGDB()
	return src
}

// asksByName is whether the role's ordinary lookup asks a supplier about a name
// at all: without its key, an actor or a studio gets nothing by name, and so
// there is nothing to ask the reader about either.
func (s *Server) asksByName(kind string) bool {
	src := s.personSources()
	switch kind {
	case "actor", "director":
		return src.TMDB != nil
	case "studio", "publisher":
		return src.IGDB != nil
	}
	return true
}

// pinnedByLibrary is whether a film's own cast or crew already says which person
// this is, by id. Such a person is never asked about.
func (s *Server) pinnedByLibrary(uid int64, kind, name string) bool {
	id := ""
	switch kind {
	case "actor":
		_, id, _ = s.actorPortraitFromCast(uid, name)
	case "director":
		_, id, _ = s.directorPortraitFromCrew(uid, name)
	}
	return id != ""
}

// recordByName is the record a by-name lookup of name writes to: the lowest id.
func (s *Server) recordByName(uid int64, name string) (personRow, bool) {
	id, err := s.personIDByName(uid, name)
	if err != nil || id == 0 {
		return personRow{}, false
	}
	p, err := s.personByID(uid, id)
	return p, err == nil
}

// standingChoice is the question that stops a by-name lookup of name, nil for
// none: one waiting with people to choose between, or one answered "None of
// these".
func (s *Server) standingChoice(uid int64, kind, name string) (*choiceRef, error) {
	key := metadata.FoldName(name)
	if key == "" {
		return nil, nil
	}
	var ref choiceRef
	var raisedFor string
	err := s.Store.DB.QueryRow(`
		SELECT c.id, c.state, c.kind,
		       (SELECT count(*) FROM person_choice_options o WHERE o.choice_id = c.id)
		  FROM person_choices c WHERE c.user_id = ? AND c.name_key = ?`, uid, key).
		Scan(&ref.ID, &ref.State, &raisedFor, &ref.Options)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if ref.State == choiceAside {
		return nil, nil
	}
	if ref.State == choiceWaiting {
		if ref.Options == 0 {
			return nil, nil
		}
		// A film added since the question was raised may name the person by id.
		// Only an actor's or director's question is answered that way, and not one
		// about a record that has an identity: the reader asked that one ("Not
		// this person?").
		if rec, ok := s.recordByName(uid, name); (raisedFor == "actor" || raisedFor == "director") &&
			(!ok || rec.Source == "") && s.pinnedByLibrary(uid, kind, name) {
			return nil, s.dropChoice(uid, ref.ID)
		}
	}
	return &ref, nil
}

// resolveRecord answers what a by-name lookup of name may write onto rec (nil:
// the record the name writes to). It is resolvePersonPortrait with three things
// in front of it:
//
//  1. a standing question, under which nothing is written;
//  2. a record that already has an identity, which no name may change: the
//     ordinary lookup is used while it leads to the same person, and the record's
//     own identity is asked about when it does not;
//  3. namesakes, which are settled by the library or become a question.
func (s *Server) resolveRecord(ctx context.Context, uid int64, kind, name string, rec *personRow) (personAnswer, error) {
	choice, err := s.standingChoice(uid, kind, name)
	if err != nil || choice != nil {
		return personAnswer{choice: choice}, err
	}
	if rec == nil {
		if p, ok := s.recordByName(uid, name); ok {
			rec = &p
		}
	}
	if rec != nil && rec.Source != "" && rec.SourceID != "" {
		return s.resolveIdentified(ctx, uid, kind, name, *rec)
	}
	if !s.asksByName(kind) || s.pinnedByLibrary(uid, kind, name) {
		return s.resolveByName(ctx, uid, kind, name)
	}

	people, err := s.findPeople(ctx, kind, name, s.personSources())
	s.recordPeopleAsk(ctx, kind, len(people), err)
	if err != nil {
		// What a film's own cast holds is not a by-name answer, and a supplier
		// that is down must not cost the reader that picture.
		if kind == "actor" || kind == "director" {
			a := personAnswer{links: map[string]string{}, unanswered: err, settled: true}
			if kind == "actor" {
				a.source, a.sourceID, a.imageURL = s.actorPortraitFromCast(uid, name)
			} else {
				a.source, a.sourceID, a.imageURL = s.directorPortraitFromCrew(uid, name)
			}
			return a, nil
		}
		return personAnswer{}, err
	}
	if len(people) == 0 {
		return s.resolveByName(ctx, uid, kind, name)
	}
	one, ask := s.settlePeople(uid, name, people)
	if one != nil {
		return answerFrom(*one, kind), nil
	}
	personID := int64(0)
	if rec != nil {
		personID = rec.ID
	}
	ref, err := s.raiseChoice(ctx, uid, kind, name, personID, ask, false)
	return personAnswer{choice: ref}, err
}

// resolveByName is the role's ordinary lookup.
func (s *Server) resolveByName(ctx context.Context, uid int64, kind, name string) (personAnswer, error) {
	var a personAnswer
	var err error
	a.source, a.sourceID, a.imageURL, a.bio, a.born, a.died, a.links, a.signatureURL, a.unanswered, err =
		s.resolvePersonPortrait(ctx, uid, kind, name)
	return a, err
}

// resolveIdentified looks up a record that already says who it is. Nothing here
// asks the reader anything.
func (s *Server) resolveIdentified(ctx context.Context, uid int64, kind, name string, rec personRow) (personAnswer, error) {
	a, err := s.resolveByName(ctx, uid, kind, name)
	if err != nil {
		return a, err
	}
	if a.source == "" {
		a.source, a.sourceID = rec.Source, rec.SourceID
		return a, nil
	}
	if a.source == rec.Source && a.sourceID == rec.SourceID {
		return a, nil
	}
	// The name led to somebody else: ask about the person the record is.
	p, err := s.personByRef(ctx, kind, metadata.PersonRef{Source: rec.Source, ID: rec.SourceID}, s.personSources())
	if err != nil {
		return personAnswer{}, err
	}
	if p == nil {
		return personAnswer{source: rec.Source, sourceID: rec.SourceID, links: map[string]string{}, settled: true}, nil
	}
	out := answerFrom(*p, kind)
	out.source, out.sourceID = rec.Source, rec.SourceID
	return out, nil
}

// linksFor is resolveRecord's three gates for the link lookup: a standing
// question, the record's own identity, and namesakes. Where none of them has
// anything to say it is lookupLinks, the role's ordinary answer.
func (s *Server) linksFor(ctx context.Context, uid int64, kind, name string) (map[string]string, *choiceRef, error) {
	choice, err := s.standingChoice(uid, kind, name)
	if err != nil || choice != nil {
		return nil, choice, err
	}
	ordinary := func() (map[string]string, *choiceRef, error) {
		links, err := s.lookupLinks(ctx, kind, name)
		return links, nil, err
	}
	rec, saved := s.recordByName(uid, name)
	if saved && rec.Source != "" && rec.SourceID != "" {
		p, err := s.personByRef(ctx, kind, metadata.PersonRef{Source: rec.Source, ID: rec.SourceID}, s.personSources())
		if err != nil {
			logOutwardFailure(olog.CodePeopleLookupFailed, err, "[people] lookup kind=%s by identity failed: %v", kind, err)
			return nil, nil, &refusal{http.StatusBadGateway, errPortraitLookup}
		}
		if p != nil && len(p.Links) > 0 {
			return dataFrom(*p, kind).Links, nil, nil
		}
		return ordinary()
	}
	if !s.asksByName(kind) || s.pinnedByLibrary(uid, kind, name) {
		return ordinary()
	}
	people, err := s.findPeople(ctx, kind, name, s.personSources())
	s.recordPeopleAsk(ctx, kind, len(people), err)
	if errors.Is(err, metadata.ErrTMDBAuth) {
		return nil, nil, &refusal{http.StatusBadGateway, errTMDBKeyForLinks}
	}
	if err != nil {
		return nil, nil, &refusal{http.StatusBadGateway, errPortraitLookup}
	}
	if len(people) == 0 {
		return ordinary()
	}
	one, ask := s.settlePeople(uid, name, people)
	if one != nil {
		return dataFrom(*one, kind).Links, nil, nil
	}
	personID := int64(0)
	if saved {
		personID = rec.ID
	}
	ref, err := s.raiseChoice(ctx, uid, kind, name, personID, ask, false)
	return nil, ref, err
}

// recordPeopleAsk records the search on the role's primary supplier's row.
func (s *Server) recordPeopleAsk(ctx context.Context, kind string, found int, err error) {
	who := "openlibrary"
	switch kind {
	case "actor", "director":
		who = "tmdb"
	case "studio", "publisher":
		who = "igdb"
	case "speaker":
		who = "wikidata"
		// TMDB is asked too where the others know nobody, and a key it rejects
		// is its fault and not theirs.
		if errors.Is(err, metadata.ErrTMDBAuth) {
			who = "tmdb"
		}
	}
	s.recordAsk(ctx, faultAreaPeople, who, found, "", err)
	if err != nil {
		logOutwardFailure(olog.CodePeopleLookupFailed, err, "[people] search kind=%s failed: %v", kind, err)
	}
}

// answerFrom is what a lookup writes for a person it has settled on: what the
// role's ordinary fetch would have written for them.
func answerFrom(p metadata.PersonOption, kind string) personAnswer {
	d := dataFrom(p, kind)
	return personAnswer{
		source: d.Source, sourceID: d.SourceID, imageURL: p.ImageURL, signatureURL: p.SignatureURL,
		bio: d.Bio, born: d.Born, died: d.Died, links: d.Links, settled: true,
	}
}

// dataFrom is p as a record of this role takes them.
func dataFrom(p metadata.PersonOption, kind string) choiceData {
	d := choiceData{
		Name: p.Name, About: p.About, Born: p.Born, Died: p.Died, Founded: p.Founded, Bio: p.Bio,
		Works: p.Works, WorksTotal: p.WorksTotal, Sources: p.Sources, Links: map[string]string{},
	}
	d.Source, d.SourceID = p.Identity(kind)
	for slug, address := range p.Links {
		// A record's links carry its Wikidata page only where a speaker's always
		// have, or where there is no other page to read.
		if slug == "wikidata" && kind != "speaker" && len(p.Links) > 1 {
			continue
		}
		d.Links[slug] = address
	}
	// A company has no life: the ordinary studio fetch writes a logo and an
	// identity, and a founding year is not a birth year.
	if kind == "studio" || kind == "publisher" {
		d.Bio, d.Born, d.Died = "", "", ""
	}
	return d
}

// ---- the library's word ----

// choiceWork is one of the reader's works that credits the name in question.
type choiceWork struct {
	// Kind is "book", "movie" (any screen work) or "quote" (a loose quote).
	Kind      string `json:"kind"`
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	MediaType string `json:"media_type"`
	Role      string `json:"role"`
	Cover     string `json:"cover"`
	Quotes    int    `json:"quotes"`
	Quote     string `json:"quote"`
}

// worksByName reads, once, every work of uid's crediting one of the folded names
// in want.
func (s *Server) worksByName(uid int64, want map[string]bool) (map[string][]choiceWork, error) {
	out := map[string][]choiceWork{}
	if len(want) == 0 {
		return out, nil
	}
	seps := s.creditSeps(s.Store.DB, uid)
	// The keys of want that a credit names, whole or as one of several.
	named := func(credit string) []string {
		var hits []string
		parts := []string{credit}
		parts = append(parts, metadata.SplitCredits(credit, seps)...)
		parts = append(parts, metadata.SplitCredits(credit, metadata.DefaultCreditSeps)...)
		for _, c := range parts {
			if k := metadata.FoldName(c); want[k] && !slices.Contains(hits, k) {
				hits = append(hits, k)
			}
		}
		return hits
	}
	add := func(credit string, w choiceWork) {
		for _, k := range named(credit) {
			if !slices.ContainsFunc(out[k], func(have choiceWork) bool { return have.Kind == w.Kind && have.ID == w.ID }) {
				out[k] = append(out[k], w)
			}
		}
	}
	each := func(query string, scan func(rows *sql.Rows) error, args ...any) error {
		rows, err := s.Store.DB.Query(query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if err := scan(rows); err != nil {
				return err
			}
		}
		return rows.Err()
	}

	err := each(`
		SELECT b.id, b.title, COALESCE(b.author, ''), b.translator, b.editor, b.publisher, COALESCE(b.cover_path, ''),
		       (SELECT count(*) FROM annotations a WHERE a.book_id = b.id),
		       COALESCE((SELECT a.quote FROM annotations a WHERE a.book_id = b.id AND a.quote <> '' ORDER BY a.id LIMIT 1), '')
		  FROM books b WHERE b.user_id = ? ORDER BY b.id`, func(rows *sql.Rows) error {
		w := choiceWork{Kind: "book"}
		var author, translator, editor, publisher sql.NullString
		if err := rows.Scan(&w.ID, &w.Title, &author, &translator, &editor, &publisher, &w.Cover, &w.Quotes, &w.Quote); err != nil {
			return err
		}
		for _, c := range []struct{ role, credit string }{
			{"author", author.String}, {"translator", translator.String}, {"editor", editor.String}, {"publisher", publisher.String},
		} {
			w.Role = c.role
			add(c.credit, w)
		}
		return nil
	}, uid)
	if err != nil {
		return nil, err
	}

	err = each(`
		SELECT m.id, m.title, COALESCE(m.director, ''), m.publisher, m.media_type, COALESCE(m.poster_path, ''),
		       (SELECT count(*) FROM dialogues d WHERE d.movie_id = m.id),
		       COALESCE((SELECT d.quote FROM dialogues d WHERE d.movie_id = m.id AND d.quote <> '' ORDER BY d.id LIMIT 1), '')
		  FROM movies m WHERE m.user_id = ? ORDER BY m.id`, func(rows *sql.Rows) error {
		w := choiceWork{Kind: "movie"}
		var director, publisher sql.NullString
		if err := rows.Scan(&w.ID, &w.Title, &director, &publisher, &w.MediaType, &w.Cover, &w.Quotes, &w.Quote); err != nil {
			return err
		}
		w.Role = "director"
		if w.MediaType == "game" {
			w.Role = "studio"
		}
		add(director.String, w)
		w.Role = "publisher"
		add(publisher.String, w)
		return nil
	}, uid)
	if err != nil {
		return nil, err
	}

	// An actor's works: the cast a work carries, and the lines said in it. The
	// count and the line are that actor's own.
	err = each(`
		SELECT c.actor, m.id, m.title, m.media_type, COALESCE(m.poster_path, '')
		  FROM work_cast c JOIN movies m ON m.id = c.work_id AND m.user_id = c.user_id
		 WHERE c.user_id = ? AND c.kind = 'movie' AND c.origin <> ? AND c.actor <> ''
		 UNION
		SELECT d.actor, m.id, m.title, m.media_type, COALESCE(m.poster_path, '')
		  FROM dialogues d JOIN movies m ON m.id = d.movie_id
		 WHERE m.user_id = ? AND d.actor IS NOT NULL AND d.actor <> ''`, func(rows *sql.Rows) error {
		w := choiceWork{Kind: "movie", Role: "actor"}
		var actor string
		if err := rows.Scan(&actor, &w.ID, &w.Title, &w.MediaType, &w.Cover); err != nil {
			return err
		}
		add(actor, w)
		return nil
	}, uid, castRemoved, uid)
	if err != nil {
		return nil, err
	}
	err = each(`
		SELECT d.movie_id, d.actor, COALESCE(d.quote, '') FROM dialogues d JOIN movies m ON m.id = d.movie_id
		 WHERE m.user_id = ? AND d.actor IS NOT NULL AND d.actor <> '' ORDER BY d.id`, func(rows *sql.Rows) error {
		var movie int64
		var actor, quote string
		if err := rows.Scan(&movie, &actor, &quote); err != nil {
			return err
		}
		for _, k := range named(actor) {
			for i := range out[k] {
				if w := &out[k][i]; w.Kind == "movie" && w.ID == movie && w.Role == "actor" {
					if w.Quotes == 0 {
						w.Quote = quote
					}
					w.Quotes++
				}
			}
		}
		return nil
	}, uid)
	if err != nil {
		return nil, err
	}

	// A speaker's loose quotes, one line per titled work and one for the rest.
	err = each(`
		SELECT id, speaker, work_title, COALESCE(quote, '') FROM utterances
		 WHERE user_id = ? AND speaker <> '' ORDER BY id`, func(rows *sql.Rows) error {
		var id int64
		var speaker, title, quote string
		if err := rows.Scan(&id, &speaker, &title, &quote); err != nil {
			return err
		}
		for _, k := range named(speaker) {
			i := slices.IndexFunc(out[k], func(w choiceWork) bool { return w.Kind == "quote" && w.Title == title })
			if i < 0 {
				out[k] = append(out[k], choiceWork{Kind: "quote", ID: id, Title: title, Role: "speaker", Quote: quote, Quotes: 1})
				continue
			}
			out[k][i].Quotes++
			if out[k][i].Quote == "" {
				out[k][i].Quote = quote
			}
		}
		return nil
	}, uid)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// settlePeople is the library's say between namesakes: the one person, or the
// people to ask the reader about.
//
// Only those a source calls exactly the name count, where any is, and only those
// offered keeps. One of them is taken. Of several, the one whose works hold one
// of the reader's works credited to the name is taken, and only if it is exactly
// one; a bare record among identified namesakes is never that one, however much
// it holds. Nobody is taken for having written the most.
func (s *Server) settlePeople(uid int64, name string, people []metadata.PersonOption) (one *metadata.PersonOption, ask []metadata.PersonOption) {
	pool := slices.DeleteFunc(slices.Clone(people), func(p metadata.PersonOption) bool { return !p.Exact })
	if len(pool) == 0 {
		pool = slices.Clone(people)
	}
	if len(pool) == 1 {
		return &pool[0], nil
	}
	pool, holds := s.offered(uid, name, pool)
	if len(pool) == 1 {
		return &pool[0], nil
	}
	identified := slices.ContainsFunc(pool, metadata.PersonOption.Identified)
	var holding []int
	for i, p := range pool {
		if holds(p) && (p.Identified() || !identified) {
			holding = append(holding, i)
		}
	}
	if len(holding) == 1 {
		return &pool[holding[0]], nil
	}
	if len(pool) > maxChoiceOptions {
		pool = pool[:maxChoiceOptions]
	}
	return nil, pool
}

// offered is which of the people of a name a question puts to the reader, and
// the test of whether the library knows something of one.
//
// A BARE RECORD IS NOT ANOTHER PERSON. Open Library keeps empty copies of a
// well-known author, a name and some titles, and eight of them made Tagore a
// question. Where anybody of the name is identified, a bare record is offered
// only where it holds one of the reader's works credited to the name. Those the
// library knows something of come first, so a cut to maxChoiceOptions cannot
// lose them.
func (s *Server) offered(uid int64, name string, people []metadata.PersonOption) ([]metadata.PersonOption, func(metadata.PersonOption) bool) {
	key := metadata.FoldName(name)
	works, err := s.worksByName(uid, map[string]bool{key: true})
	if err != nil {
		// Unread, the library settles nothing: the reader is asked.
		olog.Warnf(olog.CodePeopleRowScan, "[people] the works crediting a name could not be read: %v", err)
	}
	mine := map[string]bool{}
	for _, w := range works[key] {
		if t := metadata.FoldTitle(w.Title); t != "" {
			mine[t] = true
		}
	}
	holds := func(p metadata.PersonOption) bool {
		return slices.ContainsFunc(p.Works, func(t string) bool { return mine[metadata.FoldTitle(t)] })
	}
	pool := slices.Clone(people)
	if slices.ContainsFunc(pool, metadata.PersonOption.Identified) {
		pool = slices.DeleteFunc(pool, func(p metadata.PersonOption) bool { return !p.Identified() && !holds(p) })
	}
	sort.SliceStable(pool, func(a, b int) bool { return holds(pool[a]) && !holds(pool[b]) })
	return pool, holds
}

// ---- keeping a question ----

// choicePictures is one option's two pictures, downloaded.
type choicePictures struct {
	image     string
	signature []byte
}

// downloadChoicePictures fetches what an option shows. A picture that will not
// come costs that picture.
func (s *Server) downloadChoicePictures(ctx context.Context, kind, name, imageURL, signatureURL string) choicePictures {
	var out choicePictures
	if imageURL != "" && ctx.Err() == nil {
		file, err := s.fetchImage(ctx, imageURL, s.coversDir())
		if err != nil {
			logOutwardFailure(olog.CodeCoverFetch, err, "[people] choice kind=%s name=%q url=%q failed: %v", kind, name, imageURL, err)
		} else {
			out.image = file
		}
	}
	if signatureURL != "" && ctx.Err() == nil {
		out.signature = s.fetchSignatureImage(ctx, signatureURL, kind, name)
	}
	return out
}

// raiseChoice keeps a question about name, offering people. replace puts it in
// the place of a question already there (the reader asking afresh); otherwise
// the one already there stands, and is what is answered.
//
// WHAT A REPLACEMENT IS: what the one it replaces was, where that one was
// waiting on Checks or answered "None of these", so asking again undoes neither.
// Otherwise it is waiting, or set aside (choiceAside) for a record that already
// has an identity. One set aside gives way to any lookup that has to ask.
func (s *Server) raiseChoice(ctx context.Context, uid int64, kind, name string, personID int64, people []metadata.PersonOption, replace bool) (*choiceRef, error) {
	if len(people) > maxChoiceOptions {
		people = people[:maxChoiceOptions]
	}
	data := make([]choiceData, len(people))
	pictures := make([]choicePictures, len(people))
	for i, p := range people {
		data[i] = dataFrom(p, kind)
		if len(data[i].Works) > maxChoiceWorks {
			data[i].Works = data[i].Works[:maxChoiceWorks]
		}
		pictures[i] = s.downloadChoicePictures(ctx, kind, name, p.ImageURL, p.SignatureURL)
		if pictures[i].image != "" {
			data[i].ImageFrom = pictureSupplier(p.ImageURL, data[i].Source)
		}
	}
	var images []string
	for _, p := range pictures {
		if p.image != "" {
			images = append(images, p.image)
		}
	}
	drop := func(files []string) {
		for _, f := range files {
			s.removeCoverFile(f)
		}
	}
	if ctx.Err() != nil {
		drop(images)
		return nil, errStoppedItem
	}

	// Stored and named under the one lock, so a removal cannot delete a signature
	// between the two (signature_handlers.go).
	signatureFiles.Lock()
	signatures := make([]string, len(pictures))
	for i, p := range pictures {
		if p.signature == nil {
			continue
		}
		file, err := metadata.StoreSignature(p.signature, s.coversDir())
		if err != nil {
			olog.Warnf(olog.CodeCoverFetch, "[people] could not store a fetched signature: %v", err)
			continue
		}
		signatures[i] = file
	}
	var ref choiceRef
	var oldImages, oldSignatures []string
	kept := false
	err := writeAgain(func() error {
		tx, err := s.Store.DB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		oldImages, oldSignatures, kept = nil, nil, false
		key := metadata.FoldName(name)
		state := choiceWaiting
		var was string
		var offered int
		err = tx.QueryRow(`SELECT c.state, (SELECT count(*) FROM person_choice_options o WHERE o.choice_id = c.id)
			FROM person_choices c WHERE c.user_id = ? AND c.name_key = ?`, uid, key).Scan(&was, &offered)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if replace {
			switch {
			case was == choiceNone || was == choiceWaiting && offered > 0:
				state = was
			default:
				var identified bool
				if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM people WHERE id = ? AND user_id = ? AND source <> '' AND source_id <> '')`,
					personID, uid).Scan(&identified); err != nil {
					return err
				}
				if identified {
					state = choiceAside
				}
			}
		}
		if replace || was == choiceAside {
			if oldImages, oldSignatures, err = deleteChoiceOn(tx, uid, `name_key = ?`, key); err != nil {
				return err
			}
		}
		// A question with nobody to offer (asked afresh and nothing found, or
		// restored with its account, whose options are not kept) gives way to one
		// that has somebody.
		if len(data) > 0 {
			if _, err := tx.Exec(`DELETE FROM person_choices WHERE user_id = ? AND name_key = ? AND state = ?
				AND NOT EXISTS (SELECT 1 FROM person_choice_options o WHERE o.choice_id = person_choices.id)`,
				uid, key, choiceWaiting); err != nil {
				return err
			}
		}
		var person any
		if personID != 0 {
			person = personID
		}
		res, err := tx.Exec(`
			INSERT INTO person_choices (user_id, name_key, name, kind, person_id, state) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (user_id, name_key) DO NOTHING`, uid, key, name, kind, person, state)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			// Another request asked the same thing while this one was looking.
			return tx.QueryRow(`SELECT c.id, c.state, (SELECT count(*) FROM person_choice_options o WHERE o.choice_id = c.id)
				FROM person_choices c WHERE c.user_id = ? AND c.name_key = ?`, uid, key).Scan(&ref.ID, &ref.State, &ref.Options)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		for i, d := range data {
			raw, err := json.Marshal(d)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(`
				INSERT INTO person_choice_options (choice_id, user_id, seq, data, image_path, signature_path)
				VALUES (?, ?, ?, ?, ?, ?)`, id, uid, i, string(raw), pictures[i].image, signatures[i]); err != nil {
				return err
			}
		}
		ref = choiceRef{ID: id, State: state, Options: len(data)}
		kept = true
		return tx.Commit()
	})
	signatureFiles.Unlock()
	if err != nil || !kept {
		drop(images)
		for _, f := range signatures {
			s.removeSignatureFile(f)
		}
	}
	if err != nil {
		return nil, err
	}
	drop(oldImages)
	for _, f := range oldSignatures {
		s.removeSignatureFile(f)
	}
	return &ref, nil
}

// deleteChoiceOn removes uid's question matching where (a literal of this file's)
// and answers the files its options named, for the caller to remove after its
// transaction has committed.
func deleteChoiceOn(tx *sql.Tx, uid int64, where string, arg any) (images, signatures []string, err error) {
	rows, err := tx.Query(`
		SELECT o.image_path, o.signature_path FROM person_choice_options o
		  JOIN person_choices c ON c.id = o.choice_id
		 WHERE c.user_id = ? AND c.`+where, uid, arg)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var image, sig string
		if err := rows.Scan(&image, &sig); err != nil {
			return nil, nil, err
		}
		if image != "" {
			images = append(images, image)
		}
		if sig != "" {
			signatures = append(signatures, sig)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	_, err = tx.Exec(`DELETE FROM person_choices WHERE user_id = ? AND `+where, uid, arg)
	return images, signatures, err
}

// dropChoice removes question id of uid's and its files.
func (s *Server) dropChoice(uid, id int64) error {
	var images, signatures []string
	err := writeAgain(func() error {
		tx, err := s.Store.DB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if images, signatures, err = deleteChoiceOn(tx, uid, `id = ?`, id); err != nil {
			return err
		}
		return tx.Commit()
	})
	if err != nil {
		return err
	}
	for _, f := range images {
		s.removeCoverFile(f)
	}
	for _, f := range signatures {
		s.removeSignatureFile(f)
	}
	return nil
}

// userChoiceFiles is every file the account's questions name, for the account's
// deletion: the rows cascade away and the files are nobody's.
func (s *Server) userChoiceFiles(uid int64) (images, signatures []string) {
	rows, err := s.Store.DB.Query(`SELECT image_path, signature_path FROM person_choice_options WHERE user_id = ?`, uid)
	if err != nil {
		return nil, nil
	}
	defer rows.Close()
	for rows.Next() {
		var image, sig string
		if rows.Scan(&image, &sig) != nil {
			continue
		}
		if image != "" {
			images = append(images, image)
		}
		if sig != "" {
			signatures = append(signatures, sig)
		}
	}
	return images, signatures
}

// ---- reading a question ----

type choiceRow struct {
	ID       int64
	Name     string
	Kind     string
	PersonID sql.NullInt64
	State    string
	Options  int
	Updated  string
}

const choiceCols = `c.id, c.name, c.kind, c.person_id, c.state,
	(SELECT count(*) FROM person_choice_options o WHERE o.choice_id = c.id), c.updated_at`

func scanChoice(row interface{ Scan(...any) error }) (choiceRow, error) {
	var c choiceRow
	err := row.Scan(&c.ID, &c.Name, &c.Kind, &c.PersonID, &c.State, &c.Options, &c.Updated)
	return c, err
}

// choiceOrphaned is a question whose name the library no longer credits and no
// record carries: a renamed or deleted credit. There is nothing left to choose
// for.
func (s *Server) choiceOrphaned(uid int64, c choiceRow, works []choiceWork) bool {
	if len(works) > 0 {
		return false
	}
	id, err := s.personIDByName(uid, c.Name)
	return err == nil && id == 0
}

// choiceFor reads uid's question id with the works crediting its name; false
// where there is none to read (and the 404 or 500 has been written).
func (s *Server) choiceFor(w http.ResponseWriter, r *http.Request) (choiceRow, []choiceWork, bool) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return choiceRow{}, nil, false
	}
	uid := userID(r)
	c, err := scanChoice(s.Store.DB.QueryRow(`SELECT `+choiceCols+` FROM person_choices c WHERE c.id = ? AND c.user_id = ?`, id, uid))
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "not found")
		return choiceRow{}, nil, false
	}
	if err != nil {
		internalError(w, r, "read person choice", err)
		return choiceRow{}, nil, false
	}
	key := metadata.FoldName(c.Name)
	works, err := s.worksByName(uid, map[string]bool{key: true})
	if err != nil {
		internalError(w, r, "read person choice works", err)
		return choiceRow{}, nil, false
	}
	return c, works[key], true
}

// choiceOption is one person a question offers, as a screen draws them.
type choiceOption struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Born       string   `json:"born"`
	Died       string   `json:"died"`
	Founded    string   `json:"founded"`
	About      string   `json:"about"`
	Image      string   `json:"image"`
	Signature  string   `json:"signature"`
	Works      []string `json:"works"`
	WorksTotal int      `json:"works_total"`
	Sources    []string `json:"sources"`
}

type choiceDetail struct {
	ID        int64          `json:"id"`
	Name      string         `json:"name"`
	Kind      string         `json:"kind"`
	State     string         `json:"state"`
	PersonID  *int64         `json:"person_id"`
	Options   []choiceOption `json:"options"`
	Works     []choiceWork   `json:"works"`
	LinkKinds []string       `json:"link_kinds"`
	// Filled says the record the answer is written on already holds something, so
	// "None of these" keeps it as it is and does not leave it blank.
	Filled bool `json:"filled"`
	// Replaces says picking somebody else would write over a biography or years.
	// Nothing records who wrote those, so a screen says so before the tick.
	Replaces bool `json:"replaces"`
}

type storedOption struct {
	id               int64
	data             choiceData
	image, signature string
}

func (s *Server) choiceOptions(uid, choiceID int64) ([]storedOption, error) {
	rows, err := s.Store.DB.Query(`
		SELECT id, data, image_path, signature_path FROM person_choice_options
		 WHERE choice_id = ? AND user_id = ? ORDER BY seq, id`, choiceID, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []storedOption
	for rows.Next() {
		var o storedOption
		var raw string
		if err := rows.Scan(&o.id, &raw, &o.image, &o.signature); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &o.data); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Server) choiceDetail(uid int64, c choiceRow, works []choiceWork) (choiceDetail, error) {
	d := choiceDetail{ID: c.ID, Name: c.Name, Kind: c.Kind, State: c.State, Options: []choiceOption{},
		Works: works, LinkKinds: metadata.PersonLinkKinds(c.Kind, s.personSources())}
	if d.Works == nil {
		d.Works = []choiceWork{}
	}
	// The role the question is about first.
	sort.SliceStable(d.Works, func(a, b int) bool { return d.Works[a].Role == c.Kind && d.Works[b].Role != c.Kind })
	if c.PersonID.Valid {
		d.PersonID = &c.PersonID.Int64
	}
	if rec, ok := s.choiceRecord(uid, c); ok {
		facts := rec.Bio != "" || rec.Born != "" || rec.Died != ""
		identified := rec.Source != "" && rec.SourceID != ""
		d.Filled = facts || identified || rec.ImagePath != "" || rec.SignaturePath != "" || strings.TrimSpace(rec.Links) != ""
		d.Replaces = facts && identified
	}
	options, err := s.choiceOptions(uid, c.ID)
	if err != nil {
		return d, err
	}
	for _, o := range options {
		out := choiceOption{ID: o.id, Name: o.data.Name, Born: o.data.Born, Died: o.data.Died, Founded: o.data.Founded,
			About: o.data.About, Image: o.image, Signature: o.signature, Works: o.data.Works,
			WorksTotal: o.data.WorksTotal, Sources: o.data.Sources}
		if out.Works == nil {
			out.Works = []string{}
		}
		if out.Sources == nil {
			out.Sources = []string{}
		}
		d.Options = append(d.Options, out)
	}
	return d, nil
}

// choiceRecord is the record an answer to c is written on, where there is one:
// the one it was raised about while that still carries the name, else the one
// the name writes to (applyChoice makes the same choice).
func (s *Server) choiceRecord(uid int64, c choiceRow) (personRow, bool) {
	if c.PersonID.Valid {
		if p, err := s.personByID(uid, c.PersonID.Int64); err == nil && metadata.FoldName(p.Name) == metadata.FoldName(c.Name) {
			return p, true
		}
	}
	return s.recordByName(uid, c.Name)
}

// handlePersonChoices: GET /people/choices, the questions waiting.
func (s *Server) handlePersonChoices(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	rows, err := s.Store.DB.Query(`SELECT `+choiceCols+` FROM person_choices c
		 WHERE c.user_id = ? AND c.state = ? ORDER BY c.id`, uid, choiceWaiting)
	if err != nil {
		internalError(w, r, "list person choices", err)
		return
	}
	var list []choiceRow
	for rows.Next() {
		c, err := scanChoice(rows)
		if err != nil {
			rows.Close()
			internalError(w, r, "scan person choice", err)
			return
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		internalError(w, r, "list person choices", err)
		return
	}
	rows.Close()

	want := map[string]bool{}
	for _, c := range list {
		want[metadata.FoldName(c.Name)] = true
	}
	works, err := s.worksByName(uid, want)
	if err != nil {
		internalError(w, r, "list person choice works", err)
		return
	}
	type item struct {
		ID       int64       `json:"id"`
		Name     string      `json:"name"`
		Kind     string      `json:"kind"`
		PersonID *int64      `json:"person_id"`
		Options  int         `json:"options"`
		Work     *choiceWork `json:"work"`
		Updated  string      `json:"updated_at"`
	}
	out := []item{}
	for _, c := range list {
		of := works[metadata.FoldName(c.Name)]
		if s.choiceOrphaned(uid, c, of) {
			if err := s.dropChoice(uid, c.ID); err != nil {
				olog.Warnf(olog.CodePeopleRowScan, "[people] stale choice %d not removed: %v", c.ID, err)
			}
			continue
		}
		if c.Options == 0 {
			continue
		}
		it := item{ID: c.ID, Name: c.Name, Kind: c.Kind, Options: c.Options, Updated: c.Updated}
		if c.PersonID.Valid {
			id := c.PersonID.Int64
			it.PersonID = &id
		}
		if len(of) > 0 {
			first := of[0]
			if i := slices.IndexFunc(of, func(w choiceWork) bool { return w.Role == c.Kind }); i >= 0 {
				first = of[i]
			}
			it.Work = &first
		}
		out = append(out, it)
	}
	writeJSON(w, http.StatusOK, map[string]any{"choices": out, "count": len(out)})
}

// handlePersonChoice: GET /people/choices/{id}.
func (s *Server) handlePersonChoice(w http.ResponseWriter, r *http.Request) {
	c, works, ok := s.choiceFor(w, r)
	if !ok {
		return
	}
	d, err := s.choiceDetail(userID(r), c, works)
	if err != nil {
		internalError(w, r, "read person choice", err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handleAskPersonChoice: POST /people/id/{id}/choices[?kind=], "Not this
// person?". It asks the suppliers afresh whatever the record holds, and whatever
// was answered before, and offers everybody found: the reader is the one saying
// the current answer may be wrong, so the library settles nothing here.
func (s *Server) handleAskPersonChoice(w http.ResponseWriter, r *http.Request) {
	uid, id, ok := s.identityTarget(w, r, "people")
	if !ok {
		return
	}
	p, err := s.personByID(uid, id)
	if err != nil {
		internalError(w, r, "read person", err)
		return
	}
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	if kind == "" {
		kind = s.fetchKind(uid, id)
	} else if !validPersonKind(kind) {
		writeErr(w, http.StatusBadRequest, "kind must be "+personKindsList)
		return
	}
	jobSubject(r.Context(), p.Name)
	people, err := s.findPeople(r.Context(), kind, p.Name, s.personSources())
	s.recordPeopleAsk(r.Context(), kind, len(people), err)
	if err != nil {
		writeErr(w, http.StatusBadGateway, errPortraitLookup)
		return
	}
	people, _ = s.offered(uid, p.Name, people)
	// Kept even with nobody to offer: the reader can still paste a link.
	ref, err := s.raiseChoice(r.Context(), uid, kind, p.Name, id, people, true)
	if err != nil {
		internalError(w, r, "keep person choice", err)
		return
	}
	c, err := scanChoice(s.Store.DB.QueryRow(`SELECT `+choiceCols+` FROM person_choices c WHERE c.id = ? AND c.user_id = ?`, ref.ID, uid))
	if err != nil {
		internalError(w, r, "read person choice", err)
		return
	}
	key := metadata.FoldName(c.Name)
	works, err := s.worksByName(uid, map[string]bool{key: true})
	if err != nil {
		internalError(w, r, "read person choice works", err)
		return
	}
	d, err := s.choiceDetail(uid, c, works[key])
	if err != nil {
		internalError(w, r, "read person choice", err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// ---- answering ----

// A studio or a publisher is a company, and only two of the links name one.
const errPersonLink = "paste a Wikipedia, Wikidata, Open Library or TMDB link"
const errCompanyLink = "paste a Wikipedia or Wikidata link"

// handleAnswerPersonChoice: POST /people/choices/{id}/answer with exactly one of
// {"option": id}, {"none": true} or {"link": url}.
func (s *Server) handleAnswerPersonChoice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Option int64  `json:"option"`
		None   bool   `json:"none"`
		Link   string `json:"link"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	req.Link = strings.TrimSpace(req.Link)
	answers := 0
	for _, given := range []bool{req.Option != 0, req.None, req.Link != ""} {
		if given {
			answers++
		}
	}
	if answers != 1 {
		writeErr(w, http.StatusBadRequest, "answer with exactly one of option, none or link")
		return
	}
	c, _, ok := s.choiceFor(w, r)
	if !ok {
		return
	}
	uid := userID(r)
	jobSubject(r.Context(), c.Name)

	if req.None {
		if _, err := s.Store.DB.Exec(`UPDATE person_choices SET state = ?, updated_at = datetime('now')
			 WHERE id = ? AND user_id = ?`, choiceNone, c.ID, uid); err != nil {
			internalError(w, r, "answer person choice", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"answered": "none", "person": nil, "changed": false})
		return
	}

	var picked storedOption
	// release frees the signature lock a linked answer holds from storing its
	// file until the row that names it is committed; the removals come after,
	// because they take the same lock.
	release := func() {}
	defer func() { release() }()
	answered := "picked"
	if req.Option != 0 {
		options, err := s.choiceOptions(uid, c.ID)
		if err != nil {
			internalError(w, r, "read person choice", err)
			return
		}
		i := slices.IndexFunc(options, func(o storedOption) bool { return o.id == req.Option })
		if i < 0 {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		picked = options[i]
	} else {
		answered = "linked"
		company := c.Kind == "studio" || c.Kind == "publisher"
		ref, ok := metadata.ParsePersonLink(req.Link)
		kinds := metadata.PersonLinkKinds(c.Kind, s.personSources())
		if !ok || !slices.Contains(kinds, ref.Source) {
			if company {
				writeErr(w, http.StatusBadRequest, errCompanyLink)
			} else {
				writeErr(w, http.StatusBadRequest, errPersonLink)
			}
			return
		}
		p, err := s.personByRef(r.Context(), c.Kind, ref, s.personSources())
		if err != nil {
			logOutwardFailure(olog.CodePeopleLookupFailed, err, "[people] link kind=%s failed: %v", c.Kind, err)
			writeErr(w, http.StatusBadGateway, errPortraitLookup)
			return
		}
		if p == nil {
			if company {
				writeErr(w, http.StatusBadRequest, "that link does not lead to a company")
				return
			}
			writeErr(w, http.StatusBadRequest, "that link does not lead to a person")
			return
		}
		picked.data = dataFrom(*p, c.Kind)
		pictures := s.downloadChoicePictures(r.Context(), c.Kind, c.Name, p.ImageURL, p.SignatureURL)
		picked.image = pictures.image
		if picked.image != "" {
			picked.data.ImageFrom = pictureSupplier(p.ImageURL, picked.data.Source)
		}
		if pictures.signature != nil {
			f := portraitFind{signatureData: pictures.signature}
			release = s.lockFoundSignature(&f)
			picked.signature = f.signature
		}
	}

	if c.PersonID.Valid {
		defer s.watchClears(uid, c.PersonID.Int64)()
	}
	person, changed, unsigned, err := s.applyChoice(uid, c, picked)
	release()
	release = func() {}
	for _, f := range unsigned {
		s.removeSignatureFile(f)
	}
	if err != nil {
		if req.Link != "" {
			s.removeCoverFile(picked.image)
		}
		internalError(w, r, "answer person choice", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"answered": answered, "person": person, "changed": changed})
}

// applyChoice writes the person the reader chose onto the question's record,
// closes the question, and removes the pictures nothing names any more. The
// signature files that may now be unnamed are answered for the caller to remove
// once it holds no signature lock.
//
// WHAT IS REPLACED AND WHAT IS NOT. Choosing a different person than the record
// held takes away what was fetched for the old one. A portrait or signature the
// reader uploaded or picked is kept, and so is one whose source was never
// recorded, which cannot be told from an upload. A link the reader typed is kept
// for the same reason unless it is the old identity's own page. Biography, born
// and died carry no record of who wrote them: they are replaced when the record
// had an identity (they came with it, or were written about that person), and
// only filled where empty when it had none.
func (s *Server) applyChoice(uid int64, c choiceRow, o storedOption) (personRow, bool, []string, error) {
	var pid int64
	var dropImages, dropSignatures []string
	changed := false
	err := writeAgain(func() error {
		tx, err := s.Store.DB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		changed, dropImages, dropSignatures = false, nil, nil

		pid = 0
		if c.PersonID.Valid {
			var name string
			err := tx.QueryRow(`SELECT name FROM people WHERE id = ? AND user_id = ?`, c.PersonID.Int64, uid).Scan(&name)
			switch {
			case err == nil && metadata.FoldName(name) == metadata.FoldName(c.Name):
				pid = c.PersonID.Int64
			case err != nil && !errors.Is(err, sql.ErrNoRows):
				return err
			}
		}
		if pid == 0 {
			if pid, err = personRowByNameOn(tx, uid, c.Name); err != nil {
				return err
			}
		}

		type fields struct {
			bio, born, died, source, sourceID, image, imageFrom, links, linkFrom, signature, signatureFrom string
		}
		var was fields
		if err := tx.QueryRow(`
			SELECT bio, born, died, source, source_id, image_path, image_source, links, link_sources,
			       signature_path, signature_source FROM people WHERE id = ? AND user_id = ?`, pid, uid).
			Scan(&was.bio, &was.born, &was.died, &was.source, &was.sourceID, &was.image, &was.imageFrom,
				&was.links, &was.linkFrom, &was.signature, &was.signatureFrom); err != nil {
			return err
		}
		is := was
		d := o.data
		switching := was.source != "" && (was.source != d.Source || was.sourceID != d.SourceID)
		is.source, is.sourceID = d.Source, d.SourceID

		for _, f := range []struct {
			have  *string
			fresh string
		}{{&is.bio, d.Bio}, {&is.born, d.Born}, {&is.died, d.Died}} {
			if switching || *f.have == "" {
				*f.have = f.fresh
			}
		}

		// The reader's own: chosen or uploaded, or never recorded.
		theirs := func(file, from string) bool { return file != "" && (from == "" || from == "manual") }
		if !theirs(was.image, was.imageFrom) {
			if o.image != "" {
				is.image, is.imageFrom = o.image, d.ImageFrom
			} else if switching {
				is.image, is.imageFrom = "", ""
			}
		}
		if !theirs(was.signature, was.signatureFrom) {
			if o.signature != "" {
				is.signature, is.signatureFrom = o.signature, "wikidata"
			} else if switching {
				is.signature, is.signatureFrom = "", ""
			}
		}

		sources := readLinkSources(was.linkFrom)
		keep := was.links
		if switching {
			keep = linksWithout(was.links, sources, was.sourceID)
		}
		is.links = strings.TrimSpace(mergeLinks(keep, d.Links))
		if is.links == strings.TrimSpace(mergeLinks(was.links, nil)) {
			is.links = was.links
		}
		is.linkFrom = relinkSources(was.links, is.links, sources, d.Source)

		changed = is != was
		if _, err := tx.Exec(`
			UPDATE people SET bio = ?, born = ?, died = ?, source = ?, source_id = ?, image_path = ?, image_source = ?,
			       links = ?, link_sources = ?, signature_path = ?, signature_source = ?,
			       signature_removed = CASE WHEN ? <> '' THEN 0 ELSE signature_removed END
			 WHERE id = ? AND user_id = ?`,
			is.bio, is.born, is.died, is.source, is.sourceID, is.image, is.imageFrom,
			is.links, is.linkFrom, is.signature, is.signatureFrom, o.signature, pid, uid); err != nil {
			return err
		}
		if err := recordPersonKindOn(tx, pid, c.Kind); err != nil {
			return err
		}
		images, signatures, err := deleteChoiceOn(tx, uid, `id = ?`, c.ID)
		if err != nil {
			return err
		}
		// Every picture the question held, and what the record let go; the one
		// the record now names stays.
		for _, f := range append(images, was.image, o.image) {
			if f != "" && f != is.image {
				dropImages = append(dropImages, f)
			}
		}
		for _, f := range append(signatures, was.signature) {
			if f != "" && f != is.signature {
				dropSignatures = append(dropSignatures, f)
			}
		}
		return tx.Commit()
	})
	if err != nil {
		return personRow{}, false, nil, err
	}
	slices.Sort(dropImages)
	for _, f := range slices.Compact(dropImages) {
		s.removeCoverFile(f)
	}
	p, err := s.personByID(uid, pid)
	if err != nil {
		return personRow{}, false, dropSignatures, err
	}
	p.Kind = c.Kind
	return p, changed, dropSignatures, nil
}

// linksWithout is the links field without what was fetched for the identity
// oldID: addresses a supplier is recorded as giving, and that identity's own
// page whoever is recorded.
func linksWithout(text string, sources map[string]string, oldID string) string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		address, _, _ := strings.Cut(line, linkLabelSep)
		drop := false
		for _, token := range strings.Fields(address) {
			from := sources[token]
			own := oldID != "" && slices.Contains(strings.FieldsFunc(token, func(r rune) bool { return r == '/' }), oldID)
			drop = drop || own || (from != "" && from != "manual")
		}
		if !drop && strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}
