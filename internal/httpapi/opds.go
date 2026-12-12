package httpapi

// THE OPDS CATALOGUE (ADR-0973). A standard OPDS 1.2 feed at /opds/, outside /api, so KOReader's own
// catalogue browser and any other reader app that speaks OPDS can browse the library and fetch a book
// with no plugin.
//
// It is read-only and per-reader. The credential is a KOReader-scope device credential given as the
// password of HTTP basic auth (the username is ignored: a client asks for one and a device's name is
// as good as any). The phone's credential is NOT accepted here, nor is the account's password: an
// OPDS client keeps its password in plain text and sends it on every request, often over plain HTTP
// on a LAN, and the credential made for that is the one that opens a catalogue and a device API and
// nothing that writes.
//
// What the catalogue offers is the reader's books that have an ebook in a library folder: this
// device's shelf, all of them, by author, by series, and a search. A book's file is streamed by the
// same code as the device API's (serveKOFile), under /opds/books/{id}/file, and unlike the device API
// it does not ask for shelf membership, because browsing the library is what this door is for.

import (
	"database/sql"
	"encoding/xml"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"tippani/internal/olog"
	"tippani/internal/search"
)

const (
	opdsNavType = "application/atom+xml;profile=opds-catalog;kind=navigation"
	opdsAcqType = "application/atom+xml;profile=opds-catalog;kind=acquisition"
	opdsPage    = 50

	// opdsHasEbook is the one definition of "a book Tippani can hand over": an ebook in a library folder.
	opdsHasEbook = `EXISTS (SELECT 1 FROM work_sources ws WHERE ws.user_id = b.user_id AND ws.subject = 'book'
		AND ws.subject_id = b.id AND ws.role = 'text' AND ws.origin = 'mount' AND ws.path != ''
		AND ws.format IN ('epub', 'pdf', 'mobi'))`
)

// ---- the Atom document ------------------------------------------------------------------------

type atomLink struct {
	Rel   string `xml:"rel,attr,omitempty"`
	Href  string `xml:"href,attr"`
	Type  string `xml:"type,attr,omitempty"`
	Title string `xml:"title,attr,omitempty"`
}

type atomText struct {
	Type string `xml:"type,attr,omitempty"`
	Text string `xml:",chardata"`
}

type atomEntry struct {
	Title   string     `xml:"title"`
	ID      string     `xml:"id"`
	Updated string     `xml:"updated"`
	Author  *atomName  `xml:"author,omitempty"`
	Issued  string     `xml:"dc:issued,omitempty"`
	Summary *atomText  `xml:"summary,omitempty"`
	Content *atomText  `xml:"content,omitempty"`
	Links   []atomLink `xml:"link"`
}

type atomName struct {
	Name string `xml:"name"`
}

type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Attrs   []xml.Attr  `xml:",attr"`
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Author  atomName    `xml:"author"`
	Total   *int        `xml:"opensearch:totalResults,omitempty"`
	PerPage *int        `xml:"opensearch:itemsPerPage,omitempty"`
	Start   *int        `xml:"opensearch:startIndex,omitempty"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

func opdsClock(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// opdsStamp turns a stored timestamp ("2006-01-02 15:04:05", UTC) into the ISO 8601 form Atom wants.
func opdsStamp(stored string) string {
	if t, err := time.Parse(koTime, stored); err == nil {
		return opdsClock(t)
	}
	if t, err := time.Parse(time.RFC3339, stored); err == nil {
		return opdsClock(t)
	}
	return opdsClock(time.Now())
}

func writeOPDS(w http.ResponseWriter, kind string, f atomFeed) {
	f.Attrs = []xml.Attr{
		{Name: xml.Name{Local: "xmlns:dc"}, Value: "http://purl.org/dc/terms/"},
		{Name: xml.Name{Local: "xmlns:opds"}, Value: "http://opds-spec.org/2010/catalog"},
		{Name: xml.Name{Local: "xmlns:opensearch"}, Value: "http://a9.com/-/spec/opensearch/1.1/"},
	}
	f.Author = atomName{Name: "Tippani"}
	f.Links = append(f.Links,
		atomLink{Rel: "start", Href: "/opds/", Type: opdsNavType},
		atomLink{Rel: "search", Href: "/opds/opensearch.xml", Type: "application/opensearchdescription+xml", Title: "Search"},
		atomLink{Rel: "search", Href: "/opds/search?q={searchTerms}", Type: opdsAcqType, Title: "Search"},
	)
	body, err := xml.MarshalIndent(f, "", "  ")
	if err != nil {
		olog.Printf("[opds] could not write a feed: %v", err)
		http.Error(w, "could not write the feed", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", kind+"; charset=utf-8")
	h.Set("Cache-Control", "private, no-store")
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(body)
}

// ---- the door -----------------------------------------------------------------------------------

// requireOPDS admits a KOReader-scope credential given as a basic-auth password. A refusal says what
// to ask for, because a client that is not told "Basic" does not ask its person for a password.
func (s *Server) requireOPDS(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, token, ok := r.BasicAuth()
		var r2 *http.Request
		status := http.StatusUnauthorized
		if ok && token != "" {
			r2, status = s.koAdmit(r, token)
		}
		if status != 0 {
			if status == http.StatusUnauthorized {
				w.Header().Set("WWW-Authenticate", `Basic realm="Tippani", charset="UTF-8"`)
			}
			http.Error(w, http.StatusText(status), status)
			return
		}
		next(w, r2)
	})
}

// ---- reading the library ----------------------------------------------------------------------------

type opdsBook struct {
	ID          int64
	Title       string
	Author      string
	Description string
	Series      string
	SeriesIndex sql.NullFloat64
	Year        sql.NullInt64
	Cover       string
	Updated     string
}

// opdsBooks returns one page of the reader's books that have an ebook, and how many there are in all.
// where and order are fragments written in this file, never anything a client sent; what a client sent
// is in args.
func (s *Server) opdsBooks(uid int64, from, where, order string, args []any, page int) ([]opdsBook, int, error) {
	base := ` FROM ` + from + ` WHERE b.user_id = ? AND ` + opdsHasEbook + where
	all := append([]any{uid}, args...)
	var total int
	if err := s.Store.DB.QueryRow(`SELECT COUNT(*)`+base, all...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.Store.DB.Query(`SELECT b.id, b.title, COALESCE(b.author, ''), COALESCE(b.description, ''), COALESCE(b.series, ''),
		b.series_index, b.published_year, COALESCE(b.cover_path, ''), COALESCE(b.updated_at, b.created_at)`+base+` ORDER BY `+order+` LIMIT ? OFFSET ?`,
		append(all, opdsPage, (page-1)*opdsPage)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []opdsBook
	for rows.Next() {
		var b opdsBook
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Description, &b.Series, &b.SeriesIndex, &b.Year, &b.Cover, &b.Updated); err != nil {
			return nil, 0, err
		}
		out = append(out, b)
	}
	return out, total, rows.Err()
}

func opdsPageOf(r *http.Request) int {
	n, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || n < 1 {
		return 1
	}
	if n > 100000 {
		return 100000
	}
	return n
}

// opdsEntry is one book as an acquisition entry. A book whose file has gone from its row is left out,
// as the device API leaves it out.
func (s *Server) opdsEntry(uid int64, b opdsBook) (atomEntry, bool) {
	f, ok := s.koFileFor(uid, b.ID)
	if !ok {
		return atomEntry{}, false
	}
	id := strconv.FormatInt(b.ID, 10)
	e := atomEntry{
		Title:   b.Title,
		ID:      "urn:tippani:book:" + id,
		Updated: opdsStamp(b.Updated),
		Links: []atomLink{{
			Rel: "http://opds-spec.org/acquisition", Type: koFormats[f.Format],
			Href: "/opds/books/" + id + "/file", Title: koFilename(f.Rel),
		}},
	}
	if b.Author != "" {
		e.Author = &atomName{Name: b.Author}
	}
	if b.Year.Valid && b.Year.Int64 > 0 {
		e.Issued = strconv.FormatInt(b.Year.Int64, 10)
	}
	text := strings.TrimSpace(b.Description)
	if b.Series != "" {
		line := b.Series
		if b.SeriesIndex.Valid {
			line += ", book " + strconv.FormatFloat(b.SeriesIndex.Float64, 'f', -1, 64)
		}
		text = strings.TrimSpace(line + "\n\n" + text)
	}
	if text != "" {
		e.Content = &atomText{Type: "text", Text: text}
	}
	if b.Cover != "" {
		e.Links = append(e.Links,
			atomLink{Rel: "http://opds-spec.org/image", Type: opdsImageType(b.Cover), Href: "/opds/books/" + id + "/cover"},
			atomLink{Rel: "http://opds-spec.org/image/thumbnail", Type: opdsThumbType(b.Cover), Href: "/opds/books/" + id + "/cover?w=240"})
	}
	return e, true
}

// opdsThumbType is the type ?w= answers in: a smaller copy where one can be made (a GIF's is a PNG),
// otherwise the original, as serveThumb falls back to it.
func opdsThumbType(name string) string {
	if t := thumbType(name); t != "" {
		return t
	}
	return opdsImageType(name)
}

// opdsImageType is a stored picture's media type from its name, which the server gave it (coverFile).
func opdsImageType(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	}
	return ""
}

// opdsAcquisition answers a page of books as an acquisition feed, with first, previous and next links
// built on self (the feed's own address without ?page=; it may already carry a query).
func (s *Server) opdsAcquisition(w http.ResponseWriter, r *http.Request, id, title, self string, books []opdsBook, total, page int, up atomLink) {
	uid := userID(r)
	join := "?"
	if strings.Contains(self, "?") {
		join = "&"
	}
	at := func(p int) string {
		if p <= 1 {
			return self
		}
		return self + join + "page=" + strconv.Itoa(p)
	}
	f := atomFeed{ID: "urn:tippani:opds:" + id, Title: title, Updated: opdsClock(time.Now())}
	perPage, start := opdsPage, (page-1)*opdsPage+1
	f.Total, f.PerPage, f.Start = &total, &perPage, &start
	f.Links = append(f.Links, atomLink{Rel: "self", Href: at(page), Type: opdsAcqType}, up)
	if page > 1 {
		f.Links = append(f.Links, atomLink{Rel: "first", Href: at(1), Type: opdsAcqType}, atomLink{Rel: "previous", Href: at(page - 1), Type: opdsAcqType})
	}
	if page*opdsPage < total {
		f.Links = append(f.Links, atomLink{Rel: "next", Href: at(page + 1), Type: opdsAcqType},
			atomLink{Rel: "last", Href: at((total + opdsPage - 1) / opdsPage), Type: opdsAcqType})
	}
	for _, b := range books {
		if e, ok := s.opdsEntry(uid, b); ok {
			f.Entries = append(f.Entries, e)
		}
	}
	writeOPDS(w, opdsAcqType, f)
}

var opdsUp = atomLink{Rel: "up", Href: "/opds/", Type: opdsNavType}

func (s *Server) opdsFail(w http.ResponseWriter, r *http.Request, what string, err error) {
	internalError(w, r, what, err)
}

// ---- the feeds ------------------------------------------------------------------------------------

func opdsNavEntry(id, title, content, href, kind string) atomEntry {
	return atomEntry{
		Title: title, ID: "urn:tippani:opds:" + id, Updated: opdsClock(time.Now()),
		Content: &atomText{Type: "text", Text: content},
		Links:   []atomLink{{Rel: "subsection", Href: href, Type: kind}},
	}
}

// handleOPDSRoot: GET /opds/.
func (s *Server) handleOPDSRoot(w http.ResponseWriter, r *http.Request) {
	device, _ := s.koDeviceName(r)
	f := atomFeed{ID: "urn:tippani:opds:root", Title: "Tippani", Updated: opdsClock(time.Now())}
	f.Links = append(f.Links, atomLink{Rel: "self", Href: "/opds/", Type: opdsNavType})
	f.Entries = []atomEntry{
		opdsNavEntry("shelf", "On this device's shelf", "The books put on "+device+"'s shelf in Tippani.", "/opds/shelf", opdsAcqType),
		opdsNavEntry("library", "All books", "Every book with an ebook in a library folder.", "/opds/library", opdsAcqType),
		opdsNavEntry("authors", "Authors", "The same books, by author.", "/opds/authors", opdsNavType),
		opdsNavEntry("series", "Series", "The same books, by series.", "/opds/series", opdsNavType),
	}
	writeOPDS(w, opdsNavType, f)
}

// handleOPDSShelf: GET /opds/shelf. The books the reader put on this device's shelf, and no more:
// the same list the device API gives, in the shape a catalogue browser reads.
func (s *Server) handleOPDSShelf(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	name, err := s.koDeviceName(r)
	if err != nil {
		s.opdsFail(w, r, "opds device name", err)
		return
	}
	shelf, err := s.koShelf(uid, name)
	if err != nil {
		s.opdsFail(w, r, "opds shelf", err)
		return
	}
	var ids []int64
	for _, b := range shelf {
		if b.Available && b.MD5 != "" {
			ids = append(ids, b.BookID)
		}
	}
	page := opdsPageOf(r)
	total := len(ids)
	lo, hi := (page-1)*opdsPage, page*opdsPage
	if lo > total {
		lo = total
	}
	if hi > total {
		hi = total
	}
	var books []opdsBook
	for _, id := range ids[lo:hi] {
		bs, _, err := s.opdsBooks(uid, "books b", ` AND b.id = ?`, "b.id", []any{id}, 1)
		if err != nil {
			s.opdsFail(w, r, "opds shelf book", err)
			return
		}
		books = append(books, bs...)
	}
	s.opdsAcquisition(w, r, "shelf", "On this device's shelf", "/opds/shelf", books, total, page, opdsUp)
}

// handleOPDSLibrary: GET /opds/library.
func (s *Server) handleOPDSLibrary(w http.ResponseWriter, r *http.Request) {
	page := opdsPageOf(r)
	books, total, err := s.opdsBooks(userID(r), "books b", "", "b.title COLLATE NOCASE, b.id", nil, page)
	if err != nil {
		s.opdsFail(w, r, "opds library", err)
		return
	}
	s.opdsAcquisition(w, r, "library", "All books", "/opds/library", books, total, page, opdsUp)
}

// opdsGroups answers a navigation feed of the distinct values of a books column (author or series)
// among the books that have an ebook, each pointing at the acquisition feed of its books. column is one
// of two constants written below.
func (s *Server) opdsGroups(w http.ResponseWriter, r *http.Request, column, id, title, noun, itemPath string) {
	uid := userID(r)
	if column != "author" && column != "series" {
		return
	}
	page := opdsPageOf(r)
	base := ` FROM books b WHERE b.user_id = ? AND COALESCE(b.` + column + `, '') != '' AND ` + opdsHasEbook
	var total int
	if err := s.Store.DB.QueryRow(`SELECT COUNT(DISTINCT b.`+column+`)`+base, uid).Scan(&total); err != nil {
		s.opdsFail(w, r, "opds "+id, err)
		return
	}
	rows, err := s.Store.DB.Query(`SELECT b.`+column+`, COUNT(*)`+base+` GROUP BY b.`+column+` ORDER BY b.`+column+` COLLATE NOCASE, b.`+column+` LIMIT ? OFFSET ?`,
		uid, opdsPage, (page-1)*opdsPage)
	if err != nil {
		s.opdsFail(w, r, "opds "+id, err)
		return
	}
	defer rows.Close()
	f := atomFeed{ID: "urn:tippani:opds:" + id, Title: title, Updated: opdsClock(time.Now())}
	perPage, start := opdsPage, (page-1)*opdsPage+1
	f.Total, f.PerPage, f.Start = &total, &perPage, &start
	self := "/opds/" + id
	at := func(p int) string {
		if p <= 1 {
			return self
		}
		return self + "?page=" + strconv.Itoa(p)
	}
	f.Links = append(f.Links, atomLink{Rel: "self", Href: at(page), Type: opdsNavType}, opdsUp)
	if page > 1 {
		f.Links = append(f.Links, atomLink{Rel: "first", Href: at(1), Type: opdsNavType}, atomLink{Rel: "previous", Href: at(page - 1), Type: opdsNavType})
	}
	if page*opdsPage < total {
		f.Links = append(f.Links, atomLink{Rel: "next", Href: at(page + 1), Type: opdsNavType})
	}
	for rows.Next() {
		var name string
		var n int
		if err := rows.Scan(&name, &n); err != nil {
			s.opdsFail(w, r, "opds "+id, err)
			return
		}
		books := strconv.Itoa(n) + " book"
		if n != 1 {
			books += "s"
		}
		f.Entries = append(f.Entries, atomEntry{
			Title: name, ID: "urn:tippani:opds:" + noun + ":" + url.PathEscape(name), Updated: opdsClock(time.Now()),
			Content: &atomText{Type: "text", Text: books},
			Links:   []atomLink{{Rel: "subsection", Href: itemPath + "?name=" + url.QueryEscape(name), Type: opdsAcqType}},
		})
	}
	if err := rows.Err(); err != nil {
		s.opdsFail(w, r, "opds "+id, err)
		return
	}
	writeOPDS(w, opdsNavType, f)
}

func (s *Server) handleOPDSAuthors(w http.ResponseWriter, r *http.Request) {
	s.opdsGroups(w, r, "author", "authors", "Authors", "author", "/opds/author")
}

func (s *Server) handleOPDSSeriesList(w http.ResponseWriter, r *http.Request) {
	s.opdsGroups(w, r, "series", "series", "Series", "series", "/opds/series/books")
}

// opdsByName answers the books whose column equals ?name=, which is the exact string the navigation
// feed printed. A name nobody has is an empty feed, not an error: a catalogue browser keeps links.
func (s *Server) opdsByName(w http.ResponseWriter, r *http.Request, column, self, listPath, title, order string) {
	name := r.URL.Query().Get("name")
	if len(name) > 500 || name == "" {
		http.NotFound(w, r)
		return
	}
	page := opdsPageOf(r)
	books, total, err := s.opdsBooks(userID(r), "books b", ` AND b.`+column+` = ?`, order, []any{name}, page)
	if err != nil {
		s.opdsFail(w, r, "opds "+column, err)
		return
	}
	up := atomLink{Rel: "up", Href: listPath, Type: opdsNavType}
	s.opdsAcquisition(w, r, column+":"+name, title+name, self+"?name="+url.QueryEscape(name), books, total, page, up)
}

func (s *Server) handleOPDSAuthor(w http.ResponseWriter, r *http.Request) {
	s.opdsByName(w, r, "author", "/opds/author", "/opds/authors", "Author: ", "COALESCE(b.series, '') COLLATE NOCASE, b.series_index, b.title COLLATE NOCASE, b.id")
}

func (s *Server) handleOPDSSeries(w http.ResponseWriter, r *http.Request) {
	s.opdsByName(w, r, "series", "/opds/series/books", "/opds/series", "Series: ", "b.series_index, b.title COLLATE NOCASE, b.id")
}

// handleOPDSSearch: GET /opds/search?q=. The words go through internal/search, and only through it: they
// are never written into the MATCH.
func (s *Server) handleOPDSSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 200 {
		q = q[:200]
	}
	page := opdsPageOf(r)
	var books []opdsBook
	total := 0
	if q != "" {
		var err error
		books, total, err = s.opdsBooks(userID(r), "books_fts JOIN books b ON b.id = books_fts.rowid",
			` AND books_fts MATCH ?`, "books_fts.rank, b.id", []any{search.PrefixQuery(q)}, page)
		if err != nil {
			s.opdsFail(w, r, "opds search", err)
			return
		}
	}
	s.opdsAcquisition(w, r, "search:"+q, "Search: "+q, "/opds/search?q="+url.QueryEscape(q), books, total, page, opdsUp)
}

type opensearchDescription struct {
	XMLName     xml.Name `xml:"http://a9.com/-/spec/opensearch/1.1/ OpenSearchDescription"`
	ShortName   string   `xml:"ShortName"`
	Description string   `xml:"Description"`
	InputEnc    string   `xml:"InputEncoding"`
	URL         struct {
		Type     string `xml:"type,attr"`
		Template string `xml:"template,attr"`
	} `xml:"Url"`
}

// handleOPDSOpenSearch: GET /opds/opensearch.xml. The template is absolute, because a description is
// fetched on its own and a client resolves it against nothing.
func (s *Server) handleOPDSOpenSearch(w http.ResponseWriter, r *http.Request) {
	d := opensearchDescription{ShortName: "Tippani", Description: "Search the books in Tippani", InputEnc: "UTF-8"}
	d.URL.Type = opdsAcqType
	d.URL.Template = s.requestOrigin(r) + "/opds/search?q={searchTerms}"
	body, err := xml.MarshalIndent(d, "", "  ")
	if err != nil {
		http.Error(w, "could not write the description", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/opensearchdescription+xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(body)
}

// handleOPDSFile: GET /opds/books/{id}/file.
func (s *Server) handleOPDSFile(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	s.serveKOFile(w, r, userID(r), id)
}

// handleOPDSCover: GET /opds/books/{id}/cover[?w=]. The reader's own book's picture and nobody else's.
func (s *Server) handleOPDSCover(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	var name string
	if err := s.Store.DB.QueryRow(`SELECT COALESCE(cover_path, '') FROM books WHERE id = ? AND user_id = ?`, id, userID(r)).Scan(&name); err != nil || !coverFile.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(s.coversDir(), name)
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	if width := thumbWidth(r.URL.Query().Get("w")); width > 0 && s.serveThumb(w, r, name, st, width) {
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, path)
}

// registerOPDS mounts the catalogue on the outer mux, outside /api.
func (s *Server) registerOPDS(root *http.ServeMux) {
	m := http.NewServeMux()
	m.Handle("GET /opds/{$}", s.requireOPDS(s.handleOPDSRoot))
	m.Handle("GET /opds/shelf", s.requireOPDS(s.handleOPDSShelf))
	m.Handle("GET /opds/library", s.requireOPDS(s.handleOPDSLibrary))
	m.Handle("GET /opds/authors", s.requireOPDS(s.handleOPDSAuthors))
	m.Handle("GET /opds/author", s.requireOPDS(s.handleOPDSAuthor))
	m.Handle("GET /opds/series", s.requireOPDS(s.handleOPDSSeriesList))
	m.Handle("GET /opds/series/books", s.requireOPDS(s.handleOPDSSeries))
	m.Handle("GET /opds/search", s.requireOPDS(s.handleOPDSSearch))
	m.Handle("GET /opds/opensearch.xml", s.requireOPDS(s.handleOPDSOpenSearch))
	m.Handle("GET /opds/books/{id}/file", s.requireOPDS(s.handleOPDSFile))
	m.Handle("GET /opds/books/{id}/cover", s.requireOPDS(s.handleOPDSCover))
	root.Handle("/opds/", s.admitDB(m))
}
