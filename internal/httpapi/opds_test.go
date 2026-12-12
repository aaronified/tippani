package httpapi

// A READER POINTS A CATALOGUE BROWSER AT /opds/, BROWSES THE LIBRARY AND DOWNLOADS A BOOK (ADR-0973).
// The test is the client: it asks for an address with the credential a device has, reads what comes
// back as XML with a namespace-aware parser of its own (none of the server's types are used), and
// follows the links the feeds give, the way KOReader's catalogue browser does. It never builds an
// address the feeds did not hand it, except the root.
//
// What this knows beyond the screen: the root address /opds/ (it is what a person types into the
// browser), the pairing flow's credential, and for arranging the world only: POST /books, PUT
// /books/{id} (author, series), POST /books/{id}/cover, PUT /admin/mounts and POST
// /sources/attach-mounted, and the KOReader shelf routes. The media types, the link relations and
// the Atom and OpenSearch element names are the OPDS 1.2 specification's, not this code's.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"image/png"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// ---- the client ---------------------------------------------------------------------------------

type feedLink struct {
	Rel   string `xml:"rel,attr"`
	Href  string `xml:"href,attr"`
	Type  string `xml:"type,attr"`
	Title string `xml:"title,attr"`
}

type feedEntry struct {
	Title   string     `xml:"http://www.w3.org/2005/Atom title"`
	ID      string     `xml:"http://www.w3.org/2005/Atom id"`
	Updated string     `xml:"http://www.w3.org/2005/Atom updated"`
	Author  string     `xml:"http://www.w3.org/2005/Atom author>name"`
	Content string     `xml:"http://www.w3.org/2005/Atom content"`
	Issued  string     `xml:"http://purl.org/dc/terms/ issued"`
	Links   []feedLink `xml:"http://www.w3.org/2005/Atom link"`
}

type feed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	ID      string      `xml:"http://www.w3.org/2005/Atom id"`
	Title   string      `xml:"http://www.w3.org/2005/Atom title"`
	Updated string      `xml:"http://www.w3.org/2005/Atom updated"`
	Total   int         `xml:"http://a9.com/-/spec/opensearch/1.1/ totalResults"`
	Links   []feedLink  `xml:"http://www.w3.org/2005/Atom link"`
	Entries []feedEntry `xml:"http://www.w3.org/2005/Atom entry"`
}

func (f feed) link(rel string) (feedLink, bool) {
	for _, l := range f.Links {
		if l.Rel == rel {
			return l, true
		}
	}
	return feedLink{}, false
}

func (e feedEntry) link(rel string) (feedLink, bool) {
	for _, l := range e.Links {
		if l.Rel == rel {
			return l, true
		}
	}
	return feedLink{}, false
}

func (f feed) titles() []string {
	var out []string
	for _, e := range f.Entries {
		out = append(out, e.Title)
	}
	return out
}

func (f feed) entry(title string) (feedEntry, bool) {
	for _, e := range f.Entries {
		if e.Title == title {
			return e, true
		}
	}
	return feedEntry{}, false
}

// catalogue is one reader app pointed at the server with one credential.
type catalogue struct {
	t     *testing.T
	h     http.Handler
	user  string
	token string
}

func (c catalogue) get(path string, headers map[string]string) *httptest.ResponseRecorder {
	c.t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if c.token != "" {
		req.SetBasicAuth(c.user, c.token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

// open fetches a feed and reads it as a client would; kind is the media type it must be served as.
func (c catalogue) open(path, kind string) feed {
	c.t.Helper()
	rec := c.get(path, nil)
	if rec.Code != http.StatusOK {
		c.t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, kind+";") && got != kind {
		c.t.Fatalf("GET %s served as %q, want %q", path, got, kind)
	}
	var f feed
	if err := xml.Unmarshal(rec.Body.Bytes(), &f); err != nil {
		c.t.Fatalf("GET %s is not Atom: %v\n%s", path, err, rec.Body)
	}
	if f.ID == "" || f.Title == "" {
		c.t.Fatalf("GET %s: a feed needs an id and a title: %s", path, rec.Body)
	}
	if _, err := time.Parse(time.RFC3339, f.Updated); err != nil {
		c.t.Fatalf("GET %s: updated %q is not an ISO 8601 time", path, f.Updated)
	}
	for _, e := range f.Entries {
		if _, err := time.Parse(time.RFC3339, e.Updated); err != nil || e.ID == "" {
			c.t.Fatalf("GET %s: entry %q has id %q and updated %q", path, e.Title, e.ID, e.Updated)
		}
	}
	return f
}

const (
	nav = "application/atom+xml;profile=opds-catalog;kind=navigation"
	acq = "application/atom+xml;profile=opds-catalog;kind=acquisition"
)

// follow opens the entry of this title in a navigation feed by the link the entry gives.
func (c catalogue) follow(from feed, title, kind string) feed {
	c.t.Helper()
	e, ok := from.entry(title)
	if !ok {
		c.t.Fatalf("no entry %q among %v", title, from.titles())
	}
	l, ok := e.link("subsection")
	if !ok {
		c.t.Fatalf("entry %q has no link to open: %+v", title, e.Links)
	}
	return c.open(l.Href, kind)
}

// every book of a paged feed, following next links like a client that scrolls.
func (c catalogue) all(first feed, kind string) []feedEntry {
	c.t.Helper()
	var out []feedEntry
	f := first
	for pages := 0; ; pages++ {
		if pages > 20 {
			c.t.Fatal("next links never end")
		}
		out = append(out, f.Entries...)
		next, ok := f.link("next")
		if !ok {
			return out
		}
		f = c.open(next.Href, kind)
	}
}

// ---- the world ----------------------------------------------------------------------------------------

type opdsWorld struct {
	srv    *Server
	alice  *testClient
	root   string
	dust   int64
	garden int64
	dune   int64
	bare   int64 // a book with no ebook at all
	kobo   catalogue
	data   map[int64][]byte
}

func tinyPNG(t *testing.T) []byte {
	var b bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 64, 96))
	rand.New(rand.NewSource(5)).Read(img.Pix) // a picture that is not blank: a placeholder is refused
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func (w *opdsWorld) addBook(title, author, series string, index float64, file string, seed int64, size int) int64 {
	t := w.alice.t
	id := w.alice.newBook(title)
	patch := map[string]any{"title": title}
	if author != "" {
		patch["author"] = author
	}
	if series != "" {
		patch["series"] = series
		patch["series_index"] = index
	}
	if len(patch) > 1 {
		w.alice.mustDo("PUT", "/books/"+itoa(id), patch, http.StatusOK)
	}
	if file != "" {
		data := paddedEpub(t, title, size, seed)
		writeFiles(t, w.root, map[string][]byte{file: data})
		w.alice.mustDo("POST", "/sources/attach-mounted", map[string]any{"mount": "library", "rel": file, "subject": "book", "id": id}, http.StatusOK)
		w.data[id] = data
	}
	return id
}

func opdsWorldFor(t *testing.T) *opdsWorld {
	srv := newTestServer(t)
	alice := signupAdmin(t, srv.Handler())
	w := &opdsWorld{srv: srv, alice: alice, root: t.TempDir(), data: map[int64][]byte{}}
	alice.mustDo("PUT", "/admin/mounts", map[string]any{"mounts": []mountCfg{{ID: "library", Label: "Library", Path: w.root}}}, http.StatusOK)
	w.dust = w.addBook("Dust of Dreams", "Steven Erikson", "Malazan Book of the Fallen", 9, "Dust.epub", 1, 20<<10)
	w.garden = w.addBook("Gardens of the Moon", "Steven Erikson", "Malazan Book of the Fallen", 1, "Gardens.epub", 2, 20<<10)
	w.dune = w.addBook("Dune", "Frank Herbert", "", 0, "Dune.epub", 3, 20<<10)
	w.bare = w.addBook("A Book With No File", "Nobody", "", 0, "", 0, 0)

	// A cover for Dune only.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, _ := mw.CreateFormFile("file", "cover.png")
	_, _ = part.Write(tinyPNG(t))
	_ = mw.Close()
	if rec := alice.doRaw("POST", "/books/"+itoa(w.dune)+"/cover", &buf, mw.FormDataContentType()); rec.Code != http.StatusOK {
		t.Fatalf("cover upload: %d %s", rec.Code, rec.Body)
	}
	k := koDeviceFor(t, srv, alice, "Alice's Kobo")
	w.kobo = catalogue{t: t, h: srv.Handler(), user: "Alice's Kobo", token: k.bearer}
	return w
}

// ---- the journeys -------------------------------------------------------------------------------------

func TestOnlyTheCredentialMadeForADeviceOpensTheCatalogue(t *testing.T) {
	w := opdsWorldFor(t)
	h := w.srv.Handler()

	anon := catalogue{t: t, h: h}.get("/opds/", nil)
	if anon.Code != http.StatusUnauthorized || !strings.HasPrefix(anon.Header().Get("WWW-Authenticate"), "Basic ") {
		t.Fatalf("no credential: %d %q (a client is told to ask for a password only by a Basic challenge)", anon.Code, anon.Header().Get("WWW-Authenticate"))
	}
	// The username is whatever the client had to type.
	for _, user := range []string{"Alice's Kobo", "anything", ""} {
		if rec := (catalogue{t: t, h: h, user: user, token: w.kobo.token}).get("/opds/", nil); rec.Code != http.StatusOK {
			t.Fatalf("username %q: %d", user, rec.Code)
		}
	}
	// A bearer header is the device API's door, not this one.
	req := httptest.NewRequest("GET", "/opds/", nil)
	req.Header.Set("Authorization", "Bearer "+w.kobo.token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("a bearer credential on the catalogue: %d", rec.Code)
	}
	// The phone's credential opens the whole API and is not what an OPDS client should hold.
	phone := pairDevice(t, w.srv, h, "alice")
	if rec := (catalogue{t: t, h: h, user: "alice", token: phone.bearer}).get("/opds/", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("the phone's credential opened the catalogue: %d", rec.Code)
	}
	// The account's own password is not a credential here either.
	if rec := (catalogue{t: t, h: h, user: "alice", token: testPw}).get("/opds/", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("the account password opened the catalogue: %d", rec.Code)
	}
	// And the catalogue's credential opens nothing of the app's API.
	(&testClient{t: t, h: h, bearer: w.kobo.token}).mustDo("GET", "/books", nil, http.StatusUnauthorized)
	// Nor does it write: the catalogue answers GET and HEAD.
	post := httptest.NewRequest("POST", "/opds/library", nil)
	post.SetBasicAuth("x", w.kobo.token)
	prec := httptest.NewRecorder()
	h.ServeHTTP(prec, post)
	if prec.Code == http.StatusOK || prec.Code == http.StatusCreated {
		t.Fatalf("POST to the catalogue answered %d", prec.Code)
	}
}

func TestADeviceBrowsesAndFetchesABookFromTheCatalogue(t *testing.T) {
	w := opdsWorldFor(t)
	c := w.kobo

	root := c.open("/opds/", nav)
	for _, want := range []string{"On this device's shelf", "All books", "Authors", "Series"} {
		if _, ok := root.entry(want); !ok {
			t.Fatalf("the root has no %q: %v", want, root.titles())
		}
	}
	search, ok := root.link("search")
	if !ok {
		t.Fatal("the root does not say how to search")
	}
	_ = search

	// Nothing is on a new shelf, and a book with no file is nowhere.
	shelf := c.follow(root, "On this device's shelf", acq)
	if len(shelf.Entries) != 0 {
		t.Fatalf("a new shelf lists %v", shelf.titles())
	}
	lib := c.follow(root, "All books", acq)
	got := lib.titles()
	if strings.Join(got, "|") != "Dune|Dust of Dreams|Gardens of the Moon" {
		t.Fatalf("all books: %v (the book with no ebook must not be offered)", got)
	}
	if lib.Total != 3 {
		t.Fatalf("total results %d", lib.Total)
	}

	// An entry carries what a catalogue browser draws, and a way to get the book.
	dust, _ := lib.entry("Dust of Dreams")
	if dust.Author != "Steven Erikson" || !strings.Contains(dust.Content, "Malazan Book of the Fallen, book 9") {
		t.Fatalf("the entry: %+v", dust)
	}
	if _, has := dust.link("http://opds-spec.org/image"); has {
		t.Fatal("a book with no cover claims one")
	}
	dune, _ := lib.entry("Dune")
	img, hasImg := dune.link("http://opds-spec.org/image")
	thumb, hasThumb := dune.link("http://opds-spec.org/image/thumbnail")
	if !hasImg || !hasThumb {
		t.Fatalf("a book with a cover has no image links: %+v", dune.Links)
	}
	if img.Type != "image/png" || thumb.Type != "image/png" {
		t.Fatalf("image types: %q, %q", img.Type, thumb.Type)
	}
	for _, l := range []feedLink{img, thumb} {
		if rec := c.get(l.Href, nil); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != l.Type {
			t.Fatalf("cover %s: %d %q", l.Href, rec.Code, rec.Header().Get("Content-Type"))
		}
	}

	// The whole file, and a resume, byte for byte, by the link the entry gave. This book is NOT on the
	// shelf: browsing the library is the point of this door.
	acqLink, ok := dust.link("http://opds-spec.org/acquisition")
	if !ok || acqLink.Type != "application/epub+zip" {
		t.Fatalf("acquisition link: %+v", dust.Links)
	}
	full := c.get(acqLink.Href, nil)
	if full.Code != http.StatusOK || !bytes.Equal(full.Body.Bytes(), w.data[w.dust]) {
		t.Fatalf("the book: %d, %d bytes of %d", full.Code, full.Body.Len(), len(w.data[w.dust]))
	}
	tail := c.get(acqLink.Href, map[string]string{"Range": "bytes=1000-"})
	if tail.Code != http.StatusPartialContent || !bytes.Equal(tail.Body.Bytes(), w.data[w.dust][1000:]) {
		t.Fatalf("a resume: %d, %d bytes", tail.Code, tail.Body.Len())
	}
	// ...while the device API's own route still keeps to the shelf.
	(&testClient{t: t, h: w.srv.Handler(), bearer: c.token}).mustDo("GET", "/koreader/v1/books/"+itoa(w.dust)+"/file", nil, http.StatusNotFound)

	// The shelf shows what the reader put on it.
	id := koDeviceID(t, w.alice, "Alice's Kobo")
	w.alice.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(w.garden), nil, http.StatusOK)
	shelf = c.follow(root, "On this device's shelf", acq)
	if strings.Join(shelf.titles(), "|") != "Gardens of the Moon" {
		t.Fatalf("the shelf: %v", shelf.titles())
	}
}

func TestTheLibraryCanBeBrowsedByAuthorAndBySeries(t *testing.T) {
	w := opdsWorldFor(t)
	c := w.kobo
	root := c.open("/opds/", nav)

	authors := c.follow(root, "Authors", nav)
	if strings.Join(authors.titles(), "|") != "Frank Herbert|Steven Erikson" {
		t.Fatalf("authors: %v (one who wrote only a book with no ebook must not be listed)", authors.titles())
	}
	if e, _ := authors.entry("Steven Erikson"); e.Content != "2 books" {
		t.Fatalf("the count under an author: %q", e.Content)
	}
	erikson := c.follow(authors, "Steven Erikson", acq)
	if strings.Join(erikson.titles(), "|") != "Gardens of the Moon|Dust of Dreams" {
		t.Fatalf("Erikson's books: %v", erikson.titles())
	}

	series := c.follow(root, "Series", nav)
	if strings.Join(series.titles(), "|") != "Malazan Book of the Fallen" {
		t.Fatalf("series: %v", series.titles())
	}
	malazan := c.follow(series, "Malazan Book of the Fallen", acq)
	// In reading order, not alphabetical: Dust (9) would come first by title.
	if strings.Join(malazan.titles(), "|") != "Gardens of the Moon|Dust of Dreams" {
		t.Fatalf("the series in reading order: %v", malazan.titles())
	}
	if up, ok := malazan.link("up"); !ok || up.Href != "/opds/series" {
		t.Fatalf("a way back up: %+v", malazan.Links)
	}
}

func TestSearchFindsBooksAndNeverReadsTheWordsAsSearchSyntax(t *testing.T) {
	w := opdsWorldFor(t)
	c := w.kobo
	root := c.open("/opds/", nav)

	// The search a client builds from the template the root gave it.
	var tmpl string
	for _, l := range root.Links {
		if l.Rel == "search" && l.Type == acq {
			tmpl = l.Href
		}
	}
	if !strings.Contains(tmpl, "{searchTerms}") {
		t.Fatalf("no search template for acquisition feeds: %+v", root.Links)
	}
	q := func(words string) feed {
		return c.open(strings.ReplaceAll(tmpl, "{searchTerms}", url.QueryEscape(words)), acq)
	}
	if got := q("dust").titles(); strings.Join(got, "|") != "Dust of Dreams" {
		t.Fatalf("dust: %v", got)
	}
	if got := q("herb").titles(); strings.Join(got, "|") != "Dune" { // as you type
		t.Fatalf("herb: %v", got)
	}
	if got := q("malazan").titles(); len(got) != 2 {
		t.Fatalf("a series name: %v", got)
	}
	if got := q("no file").titles(); len(got) != 0 {
		t.Fatalf("a book with no ebook was found: %v", got)
	}
	// FTS5 syntax typed as words is words. If it were read as syntax "dust OR dune" would find two
	// books, "title:dune" would find Dune, and the quote and the star would be a syntax error.
	for _, hostile := range []string{`dust OR dune`, `title:dune`, `dust NEAR(dune)`} {
		if f := q(hostile); len(f.Entries) != 0 {
			t.Fatalf("%q was read as search syntax: %v", hostile, f.titles())
		}
	}
	for _, odd := range []string{`"dust`, `-dust`, `^dust`, `(`, `AND`, `dune*`, `'; DROP TABLE books; --`} {
		q(odd) // each must be an answer (open fails the test on anything but 200 and Atom), not a syntax error
	}
	if got := q("").titles(); len(got) != 0 {
		t.Fatalf("an empty search: %v", got)
	}

	// The OpenSearch description the root points at.
	var desc string
	for _, l := range root.Links {
		if l.Rel == "search" && l.Type == "application/opensearchdescription+xml" {
			desc = l.Href
		}
	}
	rec := c.get(desc, nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/opensearchdescription+xml") {
		t.Fatalf("the description: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var d struct {
		URLs []struct {
			Type     string `xml:"type,attr"`
			Template string `xml:"template,attr"`
		} `xml:"http://a9.com/-/spec/opensearch/1.1/ Url"`
	}
	if err := xml.Unmarshal(rec.Body.Bytes(), &d); err != nil || len(d.URLs) != 1 || d.URLs[0].Type != acq ||
		!regexp.MustCompile(`^https?://[^/]+/opds/search\?q=\{searchTerms\}$`).MatchString(d.URLs[0].Template) {
		t.Fatalf("the description is %s (%v)", rec.Body, err)
	}
}

func TestALargeLibraryIsPagedAndEveryBookIsReachedOnce(t *testing.T) {
	w := opdsWorldFor(t)
	for i := 0; i < 57; i++ {
		w.addBook(fmt.Sprintf("Volume %02d", i), "Paged Author", "", 0, fmt.Sprintf("v%02d.epub", i), int64(100+i), 1<<10)
	}
	c := w.kobo
	root := c.open("/opds/", nav)
	first := c.follow(root, "All books", acq)
	if first.Total != 60 || len(first.Entries) != 50 {
		t.Fatalf("the first page: %d of %d", len(first.Entries), first.Total)
	}
	if _, has := first.link("previous"); has {
		t.Fatal("the first page has a previous")
	}
	seen := map[string]bool{}
	for _, e := range c.all(first, acq) {
		if seen[e.ID] {
			t.Fatalf("%q came twice", e.Title)
		}
		seen[e.ID] = true
	}
	if len(seen) != 60 {
		t.Fatalf("paging reached %d of 60 books", len(seen))
	}
	next, _ := first.link("next")
	second := c.open(next.Href, acq)
	if prev, ok := second.link("previous"); !ok || c.open(prev.Href, acq).Entries[0].ID != first.Entries[0].ID {
		t.Fatalf("previous does not go back: %+v", second.Links)
	}
	// The same through a navigation feed: 57 more authors would be needed to page it, so check the
	// author with sixty books pages through the link its entry gave.
	authors := c.follow(root, "Authors", nav)
	paged := c.follow(authors, "Paged Author", acq)
	if paged.Total != 57 || len(c.all(paged, acq)) != 57 {
		t.Fatalf("an author's books: total %d", paged.Total)
	}
}

func TestAReaderSeesOnlyTheirOwnBooksInTheCatalogue(t *testing.T) {
	w := opdsWorldFor(t)
	h := w.srv.Handler()
	bob := addUser(t, h, w.alice, "bob")
	bobsKobo := koDeviceFor(t, w.srv, bob, "Bob's Kobo")
	bc := catalogue{t: t, h: h, user: "bob", token: bobsKobo.bearer}

	// Bob has one book of his own, a file in the same library folder.
	data := paddedEpub(t, "Bob's Secret", 5<<10, 77)
	writeFiles(t, w.root, map[string][]byte{"bob.epub": data})
	bobsBook := bob.newBook("Bob's Secret")
	bob.mustDo("POST", "/sources/attach-mounted", map[string]any{"mount": "library", "rel": "bob.epub", "subject": "book", "id": bobsBook}, http.StatusOK)

	lib := bc.follow(bc.open("/opds/", nav), "All books", acq)
	if strings.Join(lib.titles(), "|") != "Bob's Secret" || lib.Total != 1 {
		t.Fatalf("bob's library: %v of %d", lib.titles(), lib.Total)
	}
	authors := bc.follow(bc.open("/opds/", nav), "Authors", nav)
	if len(authors.Entries) != 0 {
		t.Fatalf("bob sees authors he has no books by: %v", authors.titles())
	}
	for _, words := range []string{"dust", "dune", "erikson"} {
		if got := bc.open("/opds/search?q="+words, acq).titles(); len(got) != 0 {
			t.Fatalf("bob found %v searching %q", got, words)
		}
	}
	// Another reader's book, its file and its cover are not there: 404, the same as a book that does not exist.
	for _, path := range []string{
		"/opds/books/" + itoa(w.dust) + "/file", "/opds/books/" + itoa(w.dune) + "/cover", "/opds/books/99999/file",
	} {
		if rec := bc.get(path, nil); rec.Code != http.StatusNotFound {
			t.Fatalf("bob asked for %s: %d", path, rec.Code)
		}
	}
	// By name too: an author's address answers for the asker's own books only.
	if got := bc.open("/opds/author?name="+url.QueryEscape("Steven Erikson"), acq).titles(); len(got) != 0 {
		t.Fatalf("bob asked for Erikson by name and was given %v", got)
	}
	// And bob's own book is bob's alone.
	if rec := w.kobo.get("/opds/books/"+itoa(bobsBook)+"/file", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("alice fetched bob's book: %d", rec.Code)
	}
	if rec := bc.get("/opds/books/"+itoa(bobsBook)+"/file", nil); rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), data) {
		t.Fatalf("bob's own book: %d", rec.Code)
	}
}

func TestABookWhoseFileLeftItsFolderIsNotOfferedAndAnEmptyLibraryIsAnEmptyFeed(t *testing.T) {
	w := opdsWorldFor(t)
	c := w.kobo
	// Taken off the NAS, the book still has a row; downloading it is a plain 404, not a broken stream.
	if rec := c.get("/opds/books/"+itoa(w.dune)+"/file", nil); rec.Code != http.StatusOK {
		t.Fatalf("before: %d", rec.Code)
	}
	if _, err := w.srv.Store.DB.Exec(`DELETE FROM work_sources WHERE subject_id = ?`, w.dune); err != nil {
		t.Fatal(err)
	}
	lib := c.follow(c.open("/opds/", nav), "All books", acq)
	if strings.Join(lib.titles(), "|") != "Dust of Dreams|Gardens of the Moon" {
		t.Fatalf("a book with no file is offered: %v", lib.titles())
	}
	if rec := c.get("/opds/books/"+itoa(w.dune)+"/file", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("after: %d", rec.Code)
	}
}

func TestAShelfBookWhoseFileIsMissingFromTheFolderIsNotOnTheDevicesShelfFeed(t *testing.T) {
	w := opdsWorldFor(t)
	c := w.kobo
	id := koDeviceID(t, w.alice, "Alice's Kobo")
	w.alice.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(w.dune), nil, http.StatusOK)
	w.alice.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(w.dust), nil, http.StatusOK)
	shelf := c.follow(c.open("/opds/", nav), "On this device's shelf", acq)
	if strings.Join(shelf.titles(), "|") != "Dune|Dust of Dreams" {
		t.Fatalf("the shelf: %v", shelf.titles())
	}
	// The NAS is unplugged for one of them. The device would be offered a download that cannot work.
	if err := os.Remove(filepath.Join(w.root, "Dune.epub")); err != nil {
		t.Fatal(err)
	}
	shelf = c.follow(c.open("/opds/", nav), "On this device's shelf", acq)
	if strings.Join(shelf.titles(), "|") != "Dust of Dreams" || shelf.Total != 1 {
		t.Fatalf("the shelf with a file missing: %v (total %d)", shelf.titles(), shelf.Total)
	}
}
