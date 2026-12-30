package metadata

// Who could this name be? (ADR-0995)
//
// Every supplier the app asks about people is asked for EVERY person carrying the
// name, the same person found in two of them is counted once, and nobody is
// ranked into being the answer. Choosing is httpapi's business (the reader's
// library, or the reader); this file only finds and describes.
//
// Two records are one person where a source says so itself: a Wikidata id that
// Open Library or TMDB carries, the Open Library and TMDB ids Wikidata carries,
// or the Wikipedia article IGDB lists for a company. One thing more is read as
// saying so: a record with no Wikidata id whose years are exactly one namesake's
// (absorbDatedCopies). Nothing else is guessed.
//
// A speaker is asked of Open Library and Wikidata, and of TMDB only where
// neither calls anybody exactly that.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// PersonOption is one person, or one company, a name may mean.
type PersonOption struct {
	// Name is the fullest form a source gives: a birth name where Wikidata has
	// one. The record keeps the name the reader's library credits.
	Name    string `json:"name"`
	About   string `json:"about,omitempty"`
	Born    string `json:"born,omitempty"`
	Died    string `json:"died,omitempty"`
	Founded string `json:"founded,omitempty"`
	Bio     string `json:"bio,omitempty"`
	// Works is every title the sources listed, the fuller list the library is
	// checked against; a screen shows the first few. WorksTotal is how many the
	// person has, which can be more than were listed (joinedTotal where several
	// sources count them).
	Works      []string `json:"works,omitempty"`
	WorksTotal int      `json:"works_total,omitempty"`
	// Sources are slugs: tmdb, igdb, wikipedia or wikidata, openlibrary.
	Sources []string          `json:"sources"`
	Links   map[string]string `json:"links,omitempty"`

	ImageURL     string `json:"image_url,omitempty"`
	SignatureURL string `json:"signature_url,omitempty"`

	// The person's id in each source that has them.
	OpenLibrary string `json:"openlibrary,omitempty"`
	Wikidata    string `json:"wikidata,omitempty"`
	TMDB        string `json:"tmdb,omitempty"`
	IGDB        string `json:"igdb,omitempty"`

	// Exact says one of the sources calls them exactly the name asked for.
	Exact bool `json:"exact,omitempty"`
}

// PersonRef names one person in one source.
type PersonRef struct{ Source, ID string }

// PersonSources are the keyed suppliers; a nil one is not set up and not asked.
// Open Library and Wikidata need no key.
type PersonSources struct {
	TMDB *TMDB
	IGDB *IGDB
}

// personFamily is which suppliers a role is looked up in.
type personFamily int

const (
	bookPeople personFamily = iota
	speakerPeople
	screenPeople
	companies
)

func familyOf(kind string) personFamily {
	switch kind {
	case "speaker":
		return speakerPeople
	case "actor", "director":
		return screenPeople
	case "studio", "publisher":
		return companies
	}
	return bookPeople
}

// Identified says there is something to tell this person by: a Wikidata id, a
// year, a picture, a description or a biography. Without one a record is BARE, a
// name and some titles, which is what Open Library's empty duplicates of a
// well-known author are.
func (p PersonOption) Identified() bool {
	return p.Wikidata != "" || p.Born != "" || p.Died != "" || p.Founded != "" ||
		p.ImageURL != "" || p.About != "" || p.Bio != ""
}

// Identity is the (source, id) a record of this role stores for the person: the
// supplier the role's ordinary fetch uses where it knows them, else the other.
func (p PersonOption) Identity(kind string) (source, id string) {
	order := []PersonRef{{"openlibrary", p.OpenLibrary}, {"wikidata", p.Wikidata}, {"tmdb", p.TMDB}}
	switch familyOf(kind) {
	case speakerPeople:
		order = []PersonRef{{"wikidata", p.Wikidata}, {"openlibrary", p.OpenLibrary}, {"tmdb", p.TMDB}}
	case screenPeople:
		order = []PersonRef{{"tmdb", p.TMDB}, {"wikidata", p.Wikidata}, {"openlibrary", p.OpenLibrary}}
	case companies:
		order = []PersonRef{{"igdb", p.IGDB}, {"wikidata", p.Wikidata}}
	}
	for _, r := range order {
		if r.ID != "" {
			return r.Source, r.ID
		}
	}
	return "", ""
}

// ---- names ----

// latinFolds is the Latin letters with their marks built in, by the letters they
// read as. Letters of other scripts are left alone: their vowel signs are marks
// that ARE the name.
var latinFolds = func() map[rune]string {
	m := map[rune]string{}
	for base, forms := range map[string]string{
		"a": "àáâãäåāăąǎạả", "c": "çćĉċč", "d": "ďđḍ", "e": "èéêëēĕėęěẹẻẽếềểễệ",
		"g": "ĝğġģǧ", "h": "ĥħḥ", "i": "ìíîïĩīĭįıǐịỉ", "j": "ĵ", "k": "ķḳ", "l": "ĺļľŀłḷ",
		"m": "ṁṃ", "n": "ñńņňṅṇ", "o": "òóôõöøōŏőơǒọỏốồổỗộớờởỡợ", "r": "ŕŗřṛṝ",
		"s": "śŝşšșṣ", "t": "ţťŧțṭ", "u": "ùúûüũūŭůűųưǔụủứừửữự", "w": "ŵ", "y": "ýÿŷỳỵỷỹ",
		"z": "źżžẓ", "ss": "ß", "ae": "æ", "oe": "œ", "th": "þ",
	} {
		for _, r := range forms {
			m[r] = base
		}
	}
	return m
}()

// FoldName is a name reduced to what two spellings of one name share: case,
// diacritics, punctuation and spacing all go, so "J.K. Rowling" and
// "J. K. Rowling" are one name. "" for a string with no letter or digit.
func FoldName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 0x0300 && r <= 0x036F: // a Latin mark written separately
		case latinFolds[r] != "":
			b.WriteString(latinFolds[r])
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FoldTitle is FoldName for a work's title, with the subtitle dropped: a
// reader's "Dune: Deluxe Edition" is a source's "Dune".
func FoldTitle(s string) string {
	s = strings.TrimSpace(s)
	for _, cut := range []string{":", "—", "–", " - ", " (", ";"} {
		if i := strings.Index(s, cut); i > 0 {
			s = s[:i]
		}
	}
	return FoldName(s)
}

var trailingQualifier = regexp.MustCompile(`\s*\([^()]*\)\s*$`)

// ---- one source's answer ----

// personNode is one person as one source described them, before merging.
type personNode struct {
	source string
	opt    PersonOption
	// keys are every id this source says the person has, in every source; two
	// nodes sharing one are the same person.
	keys []string
	// human is Wikidata's: whether the item is a person.
	human bool
}

func (n *personNode) key(source, id string) {
	if id != "" {
		n.keys = append(n.keys, source+":"+id)
	}
}

// maxPerSource bounds how many people one source is asked to describe: each
// costs up to two more requests.
const maxPerSource = 12

// SearchPeople answers everybody the role's suppliers know by name: those a
// source calls exactly that, or, where none does, whoever their searches
// returned. The order is most-to-show first and means nothing else.
//
// An error is a supplier that did not answer. A list built from the others would
// be kept and offered as everybody, so there is none.
func SearchPeople(ctx context.Context, kind, name string, src PersonSources) ([]PersonOption, error) {
	ctx = retryingBusy(ctx)
	name = strings.TrimSpace(name)
	key := FoldName(name)
	if key == "" {
		return nil, nil
	}
	fam := familyOf(kind)
	var nodes []*personNode
	var err error
	switch fam {
	case bookPeople, speakerPeople:
		nodes, err = searchOpenLibraryPeople(ctx, name, key)
	case screenPeople:
		if src.TMDB != nil {
			nodes, err = src.TMDB.searchPeople(ctx, name, key, false)
		}
	case companies:
		if src.IGDB != nil {
			nodes, err = src.IGDB.searchCompanies(ctx, name, key)
		}
	}
	if err != nil {
		return nil, err
	}
	var refs []string
	for _, n := range nodes {
		if n.opt.Wikidata != "" {
			refs = append(refs, n.opt.Wikidata)
		}
	}
	wd, err := searchWikidataPeople(ctx, name, key, fam, refs)
	if err != nil {
		return nil, err
	}
	nodes = append(nodes, wd...)
	if fam == speakerPeople && src.TMDB != nil && !slices.ContainsFunc(nodes, func(n *personNode) bool { return n.opt.Exact }) {
		screen, err := screenSpeakers(ctx, src.TMDB, name, key, refs)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, screen...)
	}
	out := mergePeople(nodes, fam)
	if slices.ContainsFunc(out, func(p PersonOption) bool { return p.Exact }) {
		out = slices.DeleteFunc(out, func(p PersonOption) bool { return !p.Exact })
	}
	out = absorbDatedCopies(out)
	addWikipediaBios(ctx, out, fam)
	rankPeople(out)
	return out, nil
}

// screenSpeakers is who TMDB calls exactly name, with the Wikidata items it
// names for them that asked does not already hold.
//
// EXACTLY, AND ONLY EXACTLY. TMDB's search answers with whoever is nearest, and
// the first of those was taken for a speaker without a word. One person of the
// name is them; several are the reader's to tell apart; a near name is nobody.
func screenSpeakers(ctx context.Context, t *TMDB, name, key string, asked []string) ([]*personNode, error) {
	nodes, err := t.searchPeople(ctx, name, key, true)
	if err != nil {
		return nil, err
	}
	var refs []string
	for _, n := range nodes {
		if q := n.opt.Wikidata; wikidataID.MatchString(q) && !slices.Contains(asked, q) && !slices.Contains(refs, q) {
			refs = append(refs, q)
		}
	}
	if len(refs) == 0 {
		return nodes, nil
	}
	items, err := wikidataEntities(ctx, refs, "labels|aliases|descriptions|claims|sitelinks")
	if err != nil {
		return nil, err
	}
	var more []*personNode
	for _, id := range refs {
		if e, ok := items[id]; ok {
			more = append(more, wikidataPerson(id, e, key))
		}
	}
	addWikidataWorks(ctx, more, items)
	return append(nodes, more...), nil
}

// ---- merging ----

// sourceOrder is which source's word is taken first where two describe one
// person: the one the role's ordinary fetch has always used.
func sourceOrder(fam personFamily) []string {
	switch fam {
	case speakerPeople:
		return []string{"wikidata", "openlibrary"}
	case screenPeople:
		return []string{"tmdb", "wikidata", "openlibrary"}
	case companies:
		return []string{"igdb", "wikidata"}
	}
	return []string{"openlibrary", "wikidata", "tmdb"}
}

// mergePeople joins the nodes that share a key and describes each group once.
func mergePeople(nodes []*personNode, fam personFamily) []PersonOption {
	parent := make([]int, len(nodes))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	seen := map[string]int{}
	for i, n := range nodes {
		for _, k := range n.keys {
			if j, ok := seen[k]; ok {
				parent[find(i)] = find(j)
			} else {
				seen[k] = i
			}
		}
	}
	var roots []int
	groups := map[int][]*personNode{}
	for i, n := range nodes {
		r := find(i)
		if groups[r] == nil {
			roots = append(roots, r)
		}
		groups[r] = append(groups[r], n)
	}
	order := sourceOrder(fam)
	rank := func(n *personNode) int {
		if i := slices.Index(order, n.source); i >= 0 {
			return i
		}
		return len(order)
	}
	out := make([]PersonOption, 0, len(roots))
	for _, r := range roots {
		g := groups[r]
		sort.SliceStable(g, func(a, b int) bool { return rank(g[a]) < rank(g[b]) })
		out = append(out, combine(g))
	}
	return out
}

// combine describes one person from the nodes that are them, the first node's
// word first, except where Wikidata is the better witness: the full name, the
// dates, the description and the signature.
func combine(g []*personNode) PersonOption {
	p := PersonOption{Links: map[string]string{}}
	var wd *personNode
	for _, n := range g {
		if n.source == "wikidata" && wd == nil {
			wd = n
		}
	}
	ordered := g
	if wd != nil {
		ordered = append([]*personNode{wd}, g...)
	}
	for _, n := range ordered {
		o := n.opt
		p.Name = firstNonEmpty(p.Name, o.Name)
		p.About = firstNonEmpty(p.About, o.About)
		p.Born = firstNonEmpty(p.Born, o.Born)
		p.Died = firstNonEmpty(p.Died, o.Died)
		p.Founded = firstNonEmpty(p.Founded, o.Founded)
		p.SignatureURL = firstNonEmpty(p.SignatureURL, o.SignatureURL)
	}
	works := map[string]bool{}
	var sources []string
	var counts []worksCount
	for _, n := range g {
		o := n.opt
		p.Exact = p.Exact || o.Exact
		p.Bio = firstNonEmpty(p.Bio, o.Bio)
		p.ImageURL = firstNonEmpty(p.ImageURL, o.ImageURL)
		p.OpenLibrary = firstNonEmpty(p.OpenLibrary, o.OpenLibrary)
		p.Wikidata = firstNonEmpty(p.Wikidata, o.Wikidata)
		p.TMDB = firstNonEmpty(p.TMDB, o.TMDB)
		p.IGDB = firstNonEmpty(p.IGDB, o.IGDB)
		for slug, address := range o.Links {
			if p.Links[slug] == "" {
				p.Links[slug] = address
			}
		}
		for _, w := range o.Works {
			if f := FoldName(w); f != "" && !works[f] {
				works[f] = true
				p.Works = append(p.Works, w)
			}
		}
		counts = append(counts, worksCount{total: o.WorksTotal, listed: len(o.Works), selection: n.source == "wikidata"})
		sources = append(sources, n.source)
	}
	p.WorksTotal = joinedTotal(len(p.Works), counts...)
	if p.Links["wikipedia"] != "" {
		for i, s := range sources {
			if s == "wikidata" {
				sources[i] = "wikipedia"
			}
		}
	}
	p.Sources = orderedSources(sources)
	return p
}

// worksCount is one record's word on a person's works: how many it counts and
// how many titles it listed. selection marks a list that was never all of them,
// which is what Wikidata's "notable works" are.
type worksCount struct {
	total, listed int
	selection     bool
}

// joinedTotal is how many works a person has where several records count them,
// union being the different titles all of them listed.
//
// ADDING THE COUNTS COUNTS A WORK TWICE, and Wikidata's two notable works are two
// of Open Library's twenty-five. The union is the number only where every record
// listed all it counts; otherwise the largest count is what is known.
func joinedTotal(union int, counts ...worksCount) int {
	counts = slices.DeleteFunc(counts, func(c worksCount) bool { return c.total == 0 })
	if len(counts) < 2 {
		if len(counts) == 1 {
			return max(counts[0].total, union)
		}
		return union
	}
	largest, whole := 0, true
	for _, c := range counts {
		largest = max(largest, c.total)
		whole = whole && !c.selection && c.listed >= c.total
	}
	if whole {
		return union
	}
	return largest
}

// absorbDatedCopies folds a record with no Wikidata id into the one namesake
// whose years it states. Open Library keeps a second record of a well-known
// author with nothing on it but a year of death, and that record is the author.
// Every year the record states has to be the namesake's, and exactly one
// namesake's: where two have them, nothing says which it is.
func absorbDatedCopies(list []PersonOption) []PersonOption {
	years := func(p PersonOption) [3]string { return [3]string{p.Born, p.Died, p.Founded} }
	states := func(namesake, copied PersonOption) bool {
		have := years(namesake)
		for i, y := range years(copied) {
			if y != "" && y != have[i] {
				return false
			}
		}
		return true
	}
	for i := 0; i < len(list); i++ {
		p := list[i]
		if p.Wikidata != "" || years(p) == ([3]string{}) {
			continue
		}
		var into []int
		for j, q := range list {
			if j != i && (p.Exact && q.Exact || FoldName(p.Name) == FoldName(q.Name)) && states(q, p) {
				into = append(into, j)
			}
		}
		if len(into) != 1 {
			continue
		}
		list[into[0]] = absorb(list[into[0]], p)
		list = slices.Delete(list, i, i+1)
		// One record fewer may leave another with only one namesake to be.
		i = -1
	}
	return list
}

// absorb adds to p what another record of the same person holds and p does not.
func absorb(p, other PersonOption) PersonOption {
	p.About = firstNonEmpty(p.About, other.About)
	p.Born = firstNonEmpty(p.Born, other.Born)
	p.Died = firstNonEmpty(p.Died, other.Died)
	p.Founded = firstNonEmpty(p.Founded, other.Founded)
	p.Bio = firstNonEmpty(p.Bio, other.Bio)
	p.ImageURL = firstNonEmpty(p.ImageURL, other.ImageURL)
	p.SignatureURL = firstNonEmpty(p.SignatureURL, other.SignatureURL)
	p.OpenLibrary = firstNonEmpty(p.OpenLibrary, other.OpenLibrary)
	p.TMDB = firstNonEmpty(p.TMDB, other.TMDB)
	p.IGDB = firstNonEmpty(p.IGDB, other.IGDB)
	p.Exact = p.Exact || other.Exact
	// Read before the two lists are joined.
	countOf := func(o PersonOption) worksCount {
		onlyWikidata := !slices.ContainsFunc(o.Sources, func(s string) bool { return s != "wikidata" && s != "wikipedia" })
		return worksCount{total: o.WorksTotal, listed: len(o.Works), selection: onlyWikidata}
	}
	counts := []worksCount{countOf(p), countOf(other)}
	for slug, address := range other.Links {
		if p.Links[slug] == "" {
			p.Links[slug] = address
		}
	}
	works := map[string]bool{}
	for _, w := range p.Works {
		works[FoldName(w)] = true
	}
	for _, w := range other.Works {
		if f := FoldName(w); f != "" && !works[f] {
			works[f] = true
			p.Works = append(p.Works, w)
		}
	}
	p.WorksTotal = joinedTotal(len(p.Works), counts...)
	p.Sources = orderedSources(append(slices.Clone(p.Sources), other.Sources...))
	return p
}

// orderedSources is the slugs in the order an option names them, each once.
func orderedSources(have []string) []string {
	var out []string
	for _, s := range []string{"tmdb", "igdb", "wikipedia", "wikidata", "openlibrary"} {
		if slices.Contains(have, s) {
			out = append(out, s)
		}
	}
	return out
}

// rankPeople puts the people with the most to show first, so a list cut short
// loses the bare records.
func rankPeople(list []PersonOption) {
	score := func(p PersonOption) int {
		n := min(len(p.Works), 5) + len(p.Sources)
		if p.SignatureURL != "" {
			n += 4
		}
		if p.ImageURL != "" {
			n += 3
		}
		if p.Born != "" || p.Died != "" || p.Founded != "" {
			n += 2
		}
		if p.About != "" {
			n += 2
		}
		return n
	}
	sort.SliceStable(list, func(a, b int) bool { return score(list[a]) > score(list[b]) })
}

// ---- Open Library ----

// olJSON asks Open Library for one record. found is false for a record that is
// not there, which costs that record's details and nothing else.
func olJSON(ctx context.Context, address string, into any) (found bool, err error) {
	body, status, err := httpGet(ctx, address, "")
	if err != nil {
		return false, fmt.Errorf("open library: %w", err)
	}
	if status == 404 {
		return false, nil
	}
	if status != 200 {
		return false, fmt.Errorf("open library: status %d", status)
	}
	if err := json.Unmarshal(body, into); err != nil {
		return false, fmt.Errorf("open library: %w", err)
	}
	return true, nil
}

func searchOpenLibraryPeople(ctx context.Context, name, key string) ([]*personNode, error) {
	type doc struct {
		Key        string   `json:"key"`
		Name       string   `json:"name"`
		Alternates []string `json:"alternate_names"`
		BirthDate  string   `json:"birth_date"`
		DeathDate  string   `json:"death_date"`
		WorkCount  int      `json:"work_count"`
		exact      bool
	}
	var r struct {
		Docs []doc `json:"docs"`
	}
	q := url.Values{"q": {name}, "limit": {"20"}}
	if _, err := olJSON(ctx, openLibraryBase+"/search/authors.json?"+q.Encode(), &r); err != nil {
		return nil, err
	}
	var all, exact []doc
	for _, d := range r.Docs {
		d.Key = strings.TrimPrefix(d.Key, "/authors/")
		if d.Key == "" {
			continue
		}
		d.exact = FoldName(d.Name) == key ||
			slices.ContainsFunc(d.Alternates, func(a string) bool { return FoldName(a) == key })
		all = append(all, d)
		if d.exact {
			exact = append(exact, d)
		}
	}
	picks := exact
	if len(picks) == 0 {
		picks = all
	}
	// Which of too many to describe: the dated, then the fuller. Never which one
	// is meant.
	sort.SliceStable(picks, func(a, b int) bool {
		ad, bd := picks[a].BirthDate != "", picks[b].BirthDate != ""
		if ad != bd {
			return ad
		}
		return picks[a].WorkCount > picks[b].WorkCount
	})
	if len(picks) > maxPerSource {
		picks = picks[:maxPerSource]
	}
	var out []*personNode
	for _, d := range picks {
		n, err := openLibraryPerson(ctx, d.Key)
		if err != nil {
			return nil, err
		}
		if n == nil {
			n = &personNode{source: "openlibrary", opt: PersonOption{OpenLibrary: d.Key}}
			n.key("openlibrary", d.Key)
		}
		n.opt.Name = firstNonEmpty(n.opt.Name, d.Name)
		n.opt.Born = firstNonEmpty(n.opt.Born, yearOnly(d.BirthDate))
		n.opt.Died = firstNonEmpty(n.opt.Died, yearOnly(d.DeathDate))
		n.opt.WorksTotal = max(d.WorkCount, len(n.opt.Works))
		n.opt.Exact = d.exact
		o := n.opt
		// A record with nothing on it is a catalogue's stray line, not a person
		// anybody could pick.
		if o.WorksTotal == 0 && o.Born == "" && o.Died == "" && o.Wikidata == "" && o.ImageURL == "" {
			continue
		}
		out = append(out, n)
	}
	return out, nil
}

// openLibraryPerson is one author record and its works, nil when Open Library
// has no such record.
func openLibraryPerson(ctx context.Context, key string) (*personNode, error) {
	var a struct {
		Name      string  `json:"name"`
		Fuller    string  `json:"fuller_name"`
		Photos    []int64 `json:"photos"`
		RemoteIDs struct {
			Wikidata string `json:"wikidata"`
			TMDB     string `json:"tmdb"`
		} `json:"remote_ids"`
		Wikipedia string          `json:"wikipedia"`
		Bio       json.RawMessage `json:"bio"`
		BirthDate string          `json:"birth_date"`
		DeathDate string          `json:"death_date"`
	}
	address := openLibraryBase + "/authors/" + url.PathEscape(key)
	found, err := olJSON(ctx, address+".json", &a)
	if err != nil || !found {
		return nil, err
	}
	n := &personNode{source: "openlibrary", opt: PersonOption{
		Name:        strings.TrimSpace(firstNonEmpty(a.Fuller, a.Name)),
		Bio:         parseOLBio(a.Bio),
		Born:        yearOnly(a.BirthDate),
		Died:        yearOnly(a.DeathDate),
		OpenLibrary: key,
		Wikidata:    strings.TrimSpace(a.RemoteIDs.Wikidata),
		Links:       map[string]string{"openlibrary": address},
	}}
	n.key("openlibrary", key)
	n.key("wikidata", n.opt.Wikidata)
	if strings.Contains(a.Wikipedia, "wikipedia.org/wiki/") {
		n.opt.Links["wikipedia"] = strings.TrimSpace(a.Wikipedia)
	}
	for _, id := range a.Photos {
		if id > 0 {
			n.opt.ImageURL = fmt.Sprintf("https://covers.openlibrary.org/a/id/%d-L.jpg", id)
			break
		}
	}
	var w struct {
		Entries []struct {
			Title string `json:"title"`
		} `json:"entries"`
	}
	if _, err := olJSON(ctx, address+"/works.json?limit=50", &w); err != nil {
		return nil, err
	}
	for _, e := range w.Entries {
		if t := strings.TrimSpace(e.Title); t != "" {
			n.opt.Works = append(n.opt.Works, t)
		}
	}
	n.opt.WorksTotal = len(n.opt.Works)
	return n, nil
}

var fourDigits = regexp.MustCompile(`\d{4}`)

// yearOnly is the four-digit year in a date as a source writes it, "" for none:
// an option prints a year or nothing.
func yearOnly(s string) string { return fourDigits.FindString(s) }

// ---- Wikidata ----

// maxWikidataBody is the cap on a batch of items, each with all its claims.
const maxWikidataBody = 48 << 20

// wikidataBatch is how many items one wbgetentities asks for.
const wikidataBatch = 20

type wdText struct {
	Value string `json:"value"`
}

type wdEntity struct {
	Missing      *string                  `json:"missing"`
	Labels       map[string]wdText        `json:"labels"`
	Descriptions map[string]wdText        `json:"descriptions"`
	Aliases      map[string][]wdText      `json:"aliases"`
	Claims       map[string][]wdStatement `json:"claims"`
	Sitelinks    map[string]struct {
		Title string `json:"title"`
	} `json:"sitelinks"`
}

// wikidataEntities reads the items ids name, in batches.
func wikidataEntities(ctx context.Context, ids []string, props string) (map[string]wdEntity, error) {
	out := map[string]wdEntity{}
	for start := 0; start < len(ids); start += wikidataBatch {
		batch := ids[start:min(start+wikidataBatch, len(ids))]
		q := url.Values{"action": {"wbgetentities"}, "ids": {strings.Join(batch, "|")}, "props": {props},
			"languages": {"en|mul"}, "sitefilter": {"enwiki"}, "format": {"json"}}
		body, status, err := httpGetMax(ctx, wikidataBase+"/w/api.php?"+q.Encode(), "", maxWikidataBody)
		if err != nil {
			return nil, fmt.Errorf("wikidata: %w", err)
		}
		if status != 200 {
			return nil, fmt.Errorf("wikidata: status %d", status)
		}
		var r struct {
			Entities map[string]wdEntity `json:"entities"`
		}
		if err := json.Unmarshal(body, &r); err != nil {
			return nil, fmt.Errorf("wikidata: %w", err)
		}
		for id, e := range r.Entities {
			if e.Missing == nil {
				out[id] = e
			}
		}
	}
	return out, nil
}

var wikidataID = regexp.MustCompile(`^Q[1-9]\d*$`)

// searchWikidataPeople answers the people (or companies) Wikidata knows by name,
// and the items the other source named (refs), whatever those are called.
func searchWikidataPeople(ctx context.Context, name, key string, fam personFamily, refs []string) ([]*personNode, error) {
	q := url.Values{"action": {"wbsearchentities"}, "search": {name}, "language": {"en"}, "uselang": {"en"},
		"type": {"item"}, "limit": {"20"}, "format": {"json"}}
	var found struct {
		Search []struct {
			ID string `json:"id"`
		} `json:"search"`
	}
	if err := getJSON(ctx, "wikidata", wikidataBase+"/w/api.php?"+q.Encode(), &found); err != nil {
		return nil, err
	}
	var ids []string
	add := func(id string) {
		if wikidataID.MatchString(id) && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, id := range refs {
		add(id)
	}
	for _, s := range found.Search {
		add(s.ID)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	items, err := wikidataEntities(ctx, ids, "labels|aliases|descriptions|claims|sitelinks")
	if err != nil {
		return nil, err
	}
	var all []*personNode
	for _, id := range ids {
		e, ok := items[id]
		if !ok {
			continue
		}
		n := wikidataPerson(id, e, key)
		referred := slices.Contains(refs, id)
		if !referred {
			if fam == companies && (n.human || !soundsLikeACompany(n.opt.About)) {
				continue
			}
			if fam != companies && !n.human {
				continue
			}
			o := n.opt
			if o.About == "" && o.ImageURL == "" && o.Born == "" && o.Links["wikipedia"] == "" && len(e.Claims["P800"]) == 0 {
				continue // a bare item: nothing to tell anybody by
			}
		}
		all = append(all, n)
	}
	// Exactly named ones only, where there are any; what the other source named
	// stays whatever it is called.
	if slices.ContainsFunc(all, func(n *personNode) bool { return n.opt.Exact }) {
		all = slices.DeleteFunc(all, func(n *personNode) bool {
			return !n.opt.Exact && !slices.Contains(refs, n.opt.Wikidata)
		})
	}
	if len(all) > maxPerSource {
		all = all[:maxPerSource]
	}
	addWikidataWorks(ctx, all, items)
	return all, nil
}

var companyWords = regexp.MustCompile(`(?i)compan|studio|developer|publish|imprint|distribut|record label|corporation|enterprise|business|press\b`)

// soundsLikeACompany reads Wikidata's one-line description, which is what tells
// a studio from a place, a film or an album of the same name.
func soundsLikeACompany(about string) bool { return companyWords.MatchString(about) }

// wikidataPerson reads one item; Exact is whether it is called key.
func wikidataPerson(id string, e wdEntity, key string) *personNode {
	n := &personNode{source: "wikidata", opt: PersonOption{Wikidata: id, Links: map[string]string{}}}
	o := &n.opt
	n.key("wikidata", id)
	label := firstNonEmpty(e.Labels["en"].Value, e.Labels["mul"].Value)
	o.Name = firstNonEmpty(wikidataBirthName(e.Claims["P1477"]), label)
	o.About = e.Descriptions["en"].Value
	called := []string{label, e.Labels["mul"].Value, o.Name}
	for _, lang := range []string{"en", "mul"} {
		for _, a := range e.Aliases[lang] {
			called = append(called, a.Value)
		}
	}
	if s, ok := e.Sitelinks["enwiki"]; ok && s.Title != "" {
		o.Links["wikipedia"] = "https://en.wikipedia.org/wiki/" + url.PathEscape(strings.ReplaceAll(s.Title, " ", "_"))
		n.key("wikipedia", strings.ReplaceAll(s.Title, " ", "_"))
		called = append(called, trailingQualifier.ReplaceAllString(s.Title, ""))
	}
	o.Exact = slices.ContainsFunc(called, func(c string) bool { return FoldName(c) == key })
	for _, st := range e.Claims["P31"] {
		n.human = n.human || st.entityID() == wdHuman
	}
	if n.human {
		o.Born = wikidataLifeYear(e.Claims["P569"])
		o.Died = wikidataLifeYear(e.Claims["P570"])
	} else {
		o.Founded = wikidataLifeYear(e.Claims["P571"])
	}
	o.ImageURL = commonsFileURL(e.Claims["P18"])
	o.SignatureURL = commonsFileURL(e.Claims["P109"])
	for _, key := range wikidataStrings(e.Claims["P648"]) {
		// P648 holds works' and editions' ids too; an author's ends in A.
		if strings.HasSuffix(key, "A") {
			n.key("openlibrary", key)
			o.OpenLibrary = firstNonEmpty(o.OpenLibrary, key)
		}
	}
	for _, tm := range wikidataStrings(e.Claims["P4985"]) {
		n.key("tmdb", tm)
		if o.TMDB == "" {
			o.TMDB = tm
			o.Links["tmdb"] = "https://www.themoviedb.org/person/" + url.PathEscape(tm)
		}
	}
	if o.OpenLibrary != "" {
		o.Links["openlibrary"] = openLibraryBase + "/authors/" + url.PathEscape(o.OpenLibrary)
	}
	o.Links["wikidata"] = "https://www.wikidata.org/wiki/" + id
	return n
}

// wikidataStrings is the plain string values of one property.
func wikidataStrings(sts []wdStatement) []string {
	var out []string
	for _, st := range ranked(sts) {
		var v string
		if json.Unmarshal(st.Mainsnak.DataValue.Value, &v) == nil && strings.TrimSpace(v) != "" {
			out = append(out, strings.TrimSpace(v))
		}
	}
	return out
}

// wikidataBirthName is P1477 in English or in every language, "" where the item
// has none in either.
func wikidataBirthName(sts []wdStatement) string {
	for _, st := range ranked(sts) {
		var v struct {
			Text     string `json:"text"`
			Language string `json:"language"`
		}
		if json.Unmarshal(st.Mainsnak.DataValue.Value, &v) == nil && (v.Language == "en" || v.Language == "mul") {
			return strings.TrimSpace(v.Text)
		}
	}
	return ""
}

// addWikidataWorks names each person's notable works (P800). A batch that fails
// costs the titles and nothing else.
func addWikidataWorks(ctx context.Context, people []*personNode, items map[string]wdEntity) {
	of := map[*personNode][]string{}
	var ids []string
	for _, n := range people {
		for _, st := range ranked(items[n.opt.Wikidata].Claims["P800"]) {
			id := st.entityID()
			if id == "" || len(of[n]) >= 8 {
				continue
			}
			of[n] = append(of[n], id)
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	works, err := wikidataEntities(ctx, ids, "labels")
	if err != nil {
		return
	}
	for n, list := range of {
		for _, id := range list {
			if t := firstNonEmpty(works[id].Labels["en"].Value, works[id].Labels["mul"].Value); t != "" {
				n.opt.Works = append(n.opt.Works, t)
			}
		}
		n.opt.WorksTotal = len(n.opt.Works)
	}
}

// ---- Wikipedia ----

// addWikipediaBios gives each person with an English article its first
// paragraph, as the role's ordinary lookup would have: a speaker's biography is
// the article's, everyone else keeps their own supplier's and takes the article's
// only where that has none. A request that fails leaves what there was.
func addWikipediaBios(ctx context.Context, people []PersonOption, fam personFamily) {
	at := map[string]int{}
	var titles []string
	for i, p := range people {
		u, err := url.Parse(p.Links["wikipedia"])
		if err != nil || u.Path == "" || !strings.HasPrefix(u.Path, "/wiki/") {
			continue
		}
		t := strings.ReplaceAll(strings.TrimPrefix(u.Path, "/wiki/"), "_", " ")
		at[t] = i
		titles = append(titles, t)
	}
	for start := 0; start < len(titles); start += 20 {
		batch := titles[start:min(start+20, len(titles))]
		q := url.Values{"action": {"query"}, "titles": {strings.Join(batch, "|")}, "prop": {"extracts"},
			"exintro": {"1"}, "explaintext": {"1"}, "exlimit": {"max"}, "format": {"json"}, "formatversion": {"2"}}
		var r struct {
			Query struct {
				Pages []mwPage `json:"pages"`
			} `json:"query"`
		}
		if getJSON(ctx, "wikipedia", wikipediaHostFor("en")+"/w/api.php?"+q.Encode(), &r) != nil {
			return
		}
		for _, page := range r.Query.Pages {
			i, ok := at[page.Title]
			if !ok {
				continue
			}
			if first, _, _ := strings.Cut(strings.TrimSpace(page.Extract), "\n"); first != "" && (fam == speakerPeople || people[i].Bio == "") {
				people[i].Bio = capExtract(first)
			}
		}
	}
}

// ---- TMDB ----

// searchPeople is who TMDB calls name, or, where it calls nobody that and
// exactOnly is not asked for, whoever its search returned.
func (t *TMDB) searchPeople(ctx context.Context, name, key string, exactOnly bool) ([]*personNode, error) {
	body, err := t.get(ctx, "/search/person", url.Values{"query": {name}})
	if err != nil {
		return nil, err
	}
	type hit struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	var r struct {
		Results []hit `json:"results"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("tmdb: %w", err)
	}
	var exact []hit
	for _, h := range r.Results {
		if FoldName(h.Name) == key {
			exact = append(exact, h)
		}
	}
	picks := exact
	if len(picks) == 0 && !exactOnly {
		picks = r.Results
	}
	if len(picks) > maxPerSource {
		picks = picks[:maxPerSource]
	}
	var out []*personNode
	for _, h := range picks {
		if h.ID == 0 {
			continue
		}
		n, err := t.person(ctx, strconv.FormatInt(h.ID, 10))
		if err != nil {
			return nil, err
		}
		if n == nil {
			continue
		}
		n.opt.Exact = n.opt.Exact || FoldName(h.Name) == key
		o := n.opt
		if o.ImageURL == "" && o.Bio == "" && o.Born == "" && len(o.Works) == 0 {
			continue
		}
		out = append(out, n)
	}
	return out, nil
}

// person is one TMDB person with their ids and credits.
func (t *TMDB) person(ctx context.Context, id string) (*personNode, error) {
	body, err := t.get(ctx, "/person/"+url.PathEscape(id), url.Values{"append_to_response": {"external_ids,combined_credits"}})
	if err != nil {
		return nil, err
	}
	type credit struct {
		Title string `json:"title"`
		Name  string `json:"name"`
		Job   string `json:"job"`
		Votes int    `json:"vote_count"`
	}
	var r struct {
		Name       string `json:"name"`
		Biography  string `json:"biography"`
		Birthday   string `json:"birthday"`
		Deathday   string `json:"deathday"`
		Profile    string `json:"profile_path"`
		Department string `json:"known_for_department"`
		External   struct {
			IMDB     string `json:"imdb_id"`
			TVDB     int64  `json:"tvdb_id"`
			Wikidata string `json:"wikidata_id"`
		} `json:"external_ids"`
		Credits struct {
			Cast []credit `json:"cast"`
			Crew []credit `json:"crew"`
		} `json:"combined_credits"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("tmdb: %w", err)
	}
	if r.Name == "" {
		return nil, nil
	}
	n := &personNode{source: "tmdb", opt: PersonOption{
		Name:     r.Name,
		Bio:      strings.TrimSpace(r.Biography),
		Born:     yearOnly(r.Birthday),
		Died:     yearOnly(r.Deathday),
		ImageURL: TMDBProfileURL(r.Profile),
		TMDB:     id,
		Wikidata: r.External.Wikidata,
		Links:    map[string]string{"tmdb": "https://www.themoviedb.org/person/" + url.PathEscape(id)},
	}}
	n.key("tmdb", id)
	n.key("wikidata", r.External.Wikidata)
	if r.External.IMDB != "" {
		n.opt.Links["imdb"] = "https://www.imdb.com/name/" + url.PathEscape(r.External.IMDB) + "/"
	}
	if r.External.TVDB != 0 {
		n.opt.Links["tvdb"] = "https://thetvdb.com/people/" + strconv.FormatInt(r.External.TVDB, 10)
	}
	// What they are known for first: a director's films, an actor's roles.
	byVotes := func(list []credit) []credit {
		sort.SliceStable(list, func(a, b int) bool { return list[a].Votes > list[b].Votes })
		return list
	}
	cast, crew := byVotes(r.Credits.Cast), byVotes(r.Credits.Crew)
	list := append(cast, crew...)
	if r.Department == "Directing" {
		directed := slices.DeleteFunc(slices.Clone(crew), func(c credit) bool { return c.Job != "Director" })
		list = append(directed, list...)
	}
	seen := map[string]bool{}
	for _, c := range list {
		title := firstNonEmpty(c.Title, c.Name)
		if f := FoldName(title); f != "" && !seen[f] {
			seen[f] = true
			n.opt.Works = append(n.opt.Works, title)
		}
	}
	n.opt.WorksTotal = len(n.opt.Works)
	if len(n.opt.Works) > 60 {
		n.opt.Works = n.opt.Works[:60]
	}
	return n, nil
}

// ---- IGDB ----

type igdbCompanyFull struct {
	igdbCompany
	Start       int64  `json:"start_date"`
	Description string `json:"description"`
	Developed   []struct {
		Name string `json:"name"`
	} `json:"developed"`
	Published []struct {
		Name string `json:"name"`
	} `json:"published"`
}

const igdbCompanyFields = "fields id,name,url,logo.image_id,websites.category,websites.url," +
	"start_date,description,developed.name,published.name;"

func (g *IGDB) companyNodes(ctx context.Context, apicalypse string) ([]*personNode, error) {
	body, err := g.query(ctx, "/companies", apicalypse)
	if err != nil {
		return nil, err
	}
	var cos []igdbCompanyFull
	if err := json.Unmarshal(body, &cos); err != nil {
		return nil, fmt.Errorf("igdb: %w", err)
	}
	var out []*personNode
	for _, c := range cos {
		id := strconv.FormatInt(c.ID, 10)
		n := &personNode{source: "igdb", opt: PersonOption{
			Name:  c.Name,
			Bio:   strings.TrimSpace(c.Description),
			IGDB:  id,
			Links: map[string]string{},
		}}
		n.key("igdb", id)
		if c.Start != 0 {
			n.opt.Founded = strconv.Itoa(time.Unix(c.Start, 0).UTC().Year())
		}
		if c.URL != "" {
			n.opt.Links["igdb"] = c.URL
		}
		for _, w := range c.Websites {
			switch {
			case w.Category == 1 && w.URL != "":
				n.opt.Links["official"] = w.URL
			case w.Category == 4 && w.URL != "":
				n.opt.Links["wikipedia"] = w.URL
				if _, t, ok := strings.Cut(w.URL, "en.wikipedia.org/wiki/"); ok {
					if t, err := url.PathUnescape(t); err == nil {
						n.key("wikipedia", t)
					}
				}
			}
		}
		if c.Logo != nil {
			n.opt.ImageURL = IGDBCoverURL(c.Logo.ImageID)
		}
		seen := map[string]bool{}
		for _, game := range append(c.Developed, c.Published...) {
			if f := FoldName(game.Name); f != "" && !seen[f] {
				seen[f] = true
				n.opt.Works = append(n.opt.Works, game.Name)
			}
		}
		n.opt.WorksTotal = len(n.opt.Works)
		if len(n.opt.Works) > 60 {
			n.opt.Works = n.opt.Works[:60]
		}
		out = append(out, n)
	}
	return out, nil
}

func (g *IGDB) searchCompanies(ctx context.Context, name, key string) ([]*personNode, error) {
	nodes, err := g.companyNodes(ctx, fmt.Sprintf("search %s; %s limit %d;", apicalypseString(name), igdbCompanyFields, maxPerSource))
	if err != nil {
		return nil, err
	}
	for _, n := range nodes {
		n.opt.Exact = FoldName(n.opt.Name) == key
	}
	if slices.ContainsFunc(nodes, func(n *personNode) bool { return n.opt.Exact }) {
		nodes = slices.DeleteFunc(nodes, func(n *personNode) bool { return !n.opt.Exact })
	}
	return nodes, nil
}

// ---- one person, by id ----

// ErrNotAPersonLink is a pasted address this file cannot read a person from.
var ErrNotAPersonLink = errors.New("not a link to a person")

var (
	olAuthorPath   = regexp.MustCompile(`^/authors/(OL\d+A)(/|$)`)
	wikidataPath   = regexp.MustCompile(`^/(?:wiki|entity)/(Q[1-9]\d*)/?$`)
	tmdbPersonPath = regexp.MustCompile(`^/person/(\d+)(-[^/]*)?/?$`)
	wikiLanguage   = regexp.MustCompile(`^[a-z][a-z-]{1,11}$`)
)

// PersonLinkKinds is the kinds of link ParsePersonLink reads for a role, as the
// slugs a field's hint is written from.
func PersonLinkKinds(kind string, src PersonSources) []string {
	switch familyOf(kind) {
	case companies:
		return []string{"wikipedia", "wikidata"}
	default:
		if src.TMDB != nil {
			return []string{"wikipedia", "wikidata", "openlibrary", "tmdb"}
		}
		return []string{"wikipedia", "wikidata", "openlibrary"}
	}
}

// ParsePersonLink reads a pasted Wikipedia, Wikidata, Open Library or TMDB
// address. It is read for its ids and never requested as written: what is asked
// is the supplier's own API.
func ParsePersonLink(link string) (PersonRef, bool) {
	link = strings.TrimSpace(link)
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return PersonRef{}, false
	}
	host := strings.ToLower(u.Hostname())
	host = strings.TrimPrefix(host, "www.")
	switch {
	case host == "openlibrary.org":
		if m := olAuthorPath.FindStringSubmatch(u.Path); m != nil {
			return PersonRef{"openlibrary", m[1]}, true
		}
	case host == "wikidata.org" || host == "m.wikidata.org":
		if m := wikidataPath.FindStringSubmatch(u.Path); m != nil {
			return PersonRef{"wikidata", m[1]}, true
		}
	case host == "themoviedb.org":
		if m := tmdbPersonPath.FindStringSubmatch(u.Path); m != nil {
			return PersonRef{"tmdb", m[1]}, true
		}
	case strings.HasSuffix(host, ".wikipedia.org"):
		lang := strings.TrimSuffix(strings.TrimSuffix(host, ".wikipedia.org"), ".m")
		title := strings.TrimPrefix(u.Path, "/wiki/")
		if wikiLanguage.MatchString(lang) && title != u.Path && title != "" && !strings.ContainsAny(title, "|#<>[]{}") {
			return PersonRef{"wikipedia", lang + ":" + title}, true
		}
	}
	return PersonRef{}, false
}

// PersonByRef describes the one person ref names, with what the other sources
// that person is cross-referenced to add. (nil, nil) is nobody: no such record,
// or one that is not a person (or, for a studio or a publisher, not a company).
func PersonByRef(ctx context.Context, kind string, ref PersonRef, src PersonSources) (*PersonOption, error) {
	ctx = retryingBusy(ctx)
	fam := familyOf(kind)
	var nodes []*personNode
	qid := ""
	switch ref.Source {
	case "openlibrary":
		n, err := openLibraryPerson(ctx, ref.ID)
		if err != nil || n == nil {
			return nil, err
		}
		qid = n.opt.Wikidata
		nodes = append(nodes, n)
	case "tmdb":
		if src.TMDB == nil {
			return nil, nil
		}
		n, err := src.TMDB.person(ctx, ref.ID)
		if err != nil || n == nil {
			return nil, err
		}
		qid = n.opt.Wikidata
		nodes = append(nodes, n)
	case "igdb":
		if _, err := strconv.ParseInt(ref.ID, 10, 64); err != nil || src.IGDB == nil {
			return nil, nil
		}
		found, err := src.IGDB.companyNodes(ctx, fmt.Sprintf("%s where id = %s; limit 1;", igdbCompanyFields, ref.ID))
		if err != nil || len(found) == 0 {
			return nil, err
		}
		nodes = append(nodes, found[0])
	case "wikidata":
		qid = ref.ID
	case "wikipedia":
		id, err := wikipediaItem(ctx, ref.ID)
		if err != nil || id == "" {
			return nil, err
		}
		qid = id
	default:
		return nil, nil
	}
	if wikidataID.MatchString(qid) {
		items, err := wikidataEntities(ctx, []string{qid}, "labels|aliases|descriptions|claims|sitelinks")
		if err != nil {
			return nil, err
		}
		if e, ok := items[qid]; ok {
			n := wikidataPerson(qid, e, "")
			// What was pasted or stored as Wikidata has to be what the role is:
			// a town's article is not a speaker.
			if len(nodes) == 0 && (fam == companies) == n.human {
				return nil, nil
			}
			addWikidataWorks(ctx, []*personNode{n}, items)
			nodes = append(nodes, n)
		}
	}
	// The other way round: an item that names its Open Library or TMDB record.
	for _, n := range slices.Clone(nodes) {
		if n.source != "wikidata" {
			continue
		}
		var more *personNode
		var err error
		switch {
		case (fam == bookPeople || fam == speakerPeople) && n.opt.OpenLibrary != "" && ref.Source != "openlibrary":
			more, err = openLibraryPerson(ctx, n.opt.OpenLibrary)
		case fam == screenPeople && n.opt.TMDB != "" && ref.Source != "tmdb" && src.TMDB != nil:
			more, err = src.TMDB.person(ctx, n.opt.TMDB)
		}
		if err != nil {
			return nil, err
		}
		if more != nil {
			nodes = append(nodes, more)
		}
	}
	if len(nodes) == 0 {
		return nil, nil
	}
	// One person was named, so these are all them, whatever keys they share.
	nodes[0].keys = append(nodes[0].keys, "ref:one")
	for _, n := range nodes[1:] {
		n.keys = append(n.keys, "ref:one")
	}
	out := mergePeople(nodes, fam)
	addWikipediaBios(ctx, out, fam)
	return &out[0], nil
}

// wikipediaItem is the Wikidata id of the article "lang:Title" names, "" where
// there is none or the page is a list of people.
func wikipediaItem(ctx context.Context, ref string) (string, error) {
	lang, title, ok := strings.Cut(ref, ":")
	if !ok || !wikiLanguage.MatchString(lang) {
		return "", nil
	}
	q := url.Values{"action": {"query"}, "titles": {strings.ReplaceAll(title, "_", " ")}, "redirects": {"1"},
		"prop": {"pageprops"}, "ppprop": {"disambiguation|wikibase_item"}, "format": {"json"}, "formatversion": {"2"}}
	var r struct {
		Query struct {
			Pages []mwPage `json:"pages"`
		} `json:"query"`
	}
	if err := getJSON(ctx, "wikipedia", wikipediaHostFor(lang)+"/w/api.php?"+q.Encode(), &r); err != nil {
		return "", err
	}
	if len(r.Query.Pages) != 1 || r.Query.Pages[0].Missing || r.Query.Pages[0].disambiguation() {
		return "", nil
	}
	id, _ := r.Query.Pages[0].Props["wikibase_item"].(string)
	return id, nil
}
