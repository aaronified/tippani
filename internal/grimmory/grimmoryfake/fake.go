// Package grimmoryfake is a Grimmory server in memory, answering the way Grimmory's published API reference says it does
// for the routes Tippani uses. It is for tests only (nothing outside a _test.go file imports it), and it is a real HTTP
// server on a loopback port, so the client under test goes through its real transport.
//
// IT IS NOT A SPEC OF GRIMMORY. It was written from the reference's route list and book object on 9 December 2026, and
// from a guess at the sign-in shape (internal/grimmory/shape.go): no real Grimmory has been run. A test that passes here
// proves the client and the sync do what the code says, not that Grimmory does the same.
//
// Refresh tokens rotate: a refresh token works once, then it is spent. A client that refreshes twice with the same token
// gets 401, which is what many servers do and what a careless client trips over.
package grimmoryfake

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
)

// File is one file of a book.
type File struct {
	BookType, Extension, FileName string
	SizeKB                        int64
}

// Book is a book on the fake server.
type Book struct {
	ID                     int
	LibraryID              int
	Title, Subtitle        string
	Authors                []string
	Publisher, Description string
	ISBN13                 string
	Language               string
	SeriesName             string
	SeriesNumber           float64
	// PublishedDate is written as the reference types it: a date string.
	PublishedDate string
	PageCount     int
	Categories    []string
	Narrator      string
	// Primary is the primary file; Alternatives are the other formats.
	Primary      *File
	Alternatives []File
	ReadStatus   string
	// PersonalRating is nil for a book the user has not rated, which the server writes as null.
	PersonalRating *int
	// Rating is a top-level rating, which a real Grimmory v3.5.1 never sends (it is 0 there); left in to prove it is not inherited.
	Rating float64
	// ProviderRatings are the sites' ratings in the metadata, by the provider's lower-case name (goodreads, hardcover, amazon,
	// audible, applebooks, douban, lubimyczytac, ranobedb), written as `<provider>Rating`; ProviderCounts are written as
	// `<provider>ReviewCount`. A zero or absent entry is left out, as the real server does.
	ProviderRatings map[string]float64
	ProviderCounts  map[string]int
	DurationSeconds int64
	NoCover         bool
	Shelves         []string
	// TextPercent and AudioPercent are written as the progress objects' `percentage` (0 to 100); nil leaves the object out.
	TextPercent, AudioPercent *float64
	// Annotations are the highlights and notes the reader made in this book, as GET /api/v1/annotations/book/{id} sends them.
	Annotations []Annotation
	// Locked names the metadata fields the user locked on the server (title, subtitle, publisher, published_date, description,
	// series_name, series_number, isbn_13, page_count, categories), written as `<field>Locked` in camel case.
	Locked map[string]bool
}

// Annotation is one highlight or note on a fake book. A zero ID is the next number; UpdatedAt defaults to CreatedAt.
type Annotation struct {
	ID                                          int
	CFI, Text, Note, Color, Style, ChapterTitle string
	CreatedAt, UpdatedAt                        string
}

// Percent is a pointer to p, for a Book's TextPercent or AudioPercent.
func Percent(p float64) *float64 { return &p }

// Write is one write the fake took: its route and the JSON body it carried.
type Write struct {
	Method, Path string
	Body         map[string]any
	// Query is the raw query string of the request (a metadata write carries replaceMode and mergeCategories there).
	Query string
}

// Library is a library on the fake.
type Library struct {
	ID   int
	Name string
}

// Server is the fake. Fields are guarded by Mu; a test changes them through the methods or holds Mu.
type Server struct {
	*httptest.Server

	Mu sync.Mutex
	// IsGrimmory false makes /api/v1/healthcheck answer 404, as some other program does.
	IsGrimmory     bool
	User, Password string
	LoginLimit     int
	FailedLogins   int
	Logins         int
	Refreshes      int
	Libraries      []Library
	books          []*Book
	Calls          []string
	// NoPaging makes /api/v1/books/page answer 404, so a client falls back to /api/v1/books.
	NoPaging bool
	// Wrap makes the sign-in answers carry their tokens under "data", as some servers wrap an answer.
	Wrap bool
	// Snake spells the token fields access_token and refresh_token.
	Snake bool
	// ExpireAccess makes the next authenticated request answer 401 once, as if the access token had just expired.
	ExpireAccess bool
	// Down makes every request answer 503.
	Down bool
	// Redirect, when set, makes every request answer 302 to that address and the same path.
	Redirect string
	// Gate, when set, holds every book listing until it is closed: a sync that is running while the test acts.
	Gate chan struct{}
	// PageIgnored makes /api/v1/books/page ignore the page number, as a server that does not know the parameter would.
	PageIgnored bool
	// MinimalList leaves the metadata object out of the list rows, as a list that sends only what a grid needs would, so a
	// client has to ask for each book.
	MinimalList bool
	// RatingScale is how many stars personalRating counts to: a write above it is refused with 400, as a server with a
	// range would. 0 accepts any whole number.
	RatingScale int
	// AnnotationsGone makes the annotations route answer 404, as a server without it (or an older one) would.
	AnnotationsGone bool
	// AnnotationsShape changes how the annotations route answers: "" a plain list, "wrapped" a list under "content",
	// "null" a null body, "bad" an object with no list in it (a shape the client cannot read).
	AnnotationsShape string
	// Writes records every write (PUT personal-rating, POST status), in order, with its body.
	Writes []Write
	// RefuseWrites makes both writes answer 403, as an account that may not edit would be told.
	RefuseWrites bool
	// RatingEcho, when set, is the personalRating every rating write answers with, whatever was written: a server that
	// stores a different number from the one sent (a scale it converts). StatusEcho does the same for read status.
	RatingEcho *int
	StatusEcho string
	// TruncateTo, when above 0, makes a metadata write store every text field cut to that many characters and answer with
	// the cut value: a server that shortens what it is given and says so only in what it answers.
	TruncateTo int

	n       int
	access  string
	refresh string
	spent   map[string]bool
	expired map[string]bool
}

// New starts a fake with one library, "Books" (id 1), and the user test / 1234.
func New() *Server {
	s := &Server{IsGrimmory: true, User: "test", Password: "1234", LoginLimit: 10,
		Libraries: []Library{{1, "Books"}}, spent: map[string]bool{}, expired: map[string]bool{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

// Add puts a book on the server. A zero ID is the next number, and a zero LibraryID is library 1.
func (s *Server) Add(b Book) *Book {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if b.ID == 0 {
		b.ID = len(s.books) + 100
		for s.byID(b.ID) != nil {
			b.ID++
		}
	}
	if b.LibraryID == 0 {
		b.LibraryID = 1
	}
	p := &b
	s.books = append(s.books, p)
	return p
}

// Remove takes a book off the server, as deleting it in Grimmory does.
func (s *Server) Remove(id int) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	for i, b := range s.books {
		if b.ID == id {
			s.books = append(s.books[:i], s.books[i+1:]...)
			return
		}
	}
}

// Set changes a book in place under the lock.
func (s *Server) Set(id int, f func(*Book)) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if b := s.byID(id); b != nil {
		f(b)
	}
}

func (s *Server) byID(id int) *Book {
	for _, b := range s.books {
		if b.ID == id {
			return b
		}
	}
	return nil
}

// ExpireCurrent makes the access token now held stop working while its refresh token stays good.
func (s *Server) ExpireCurrent() {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.expired[s.access] = true
}

// CallsTo counts the requests whose "METHOD path" starts with prefix.
func (s *Server) CallsTo(prefix string) int {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	n := 0
	for _, c := range s.Calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

// CurrentAccess is the access token the fake accepts now.
func (s *Server) CurrentAccess() string {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	return s.access
}

// Rating is a pointer to n, for a Book's PersonalRating.
func Rating(n int) *int { return &n }

// Image is a PNG large enough to pass the server's placeholder check, the same bytes every time for one seed.
func Image(seed int64) []byte {
	r := rand.New(rand.NewSource(seed))
	img := image.NewRGBA(image.Rect(0, 0, 48, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 48; x++ {
			img.Set(x, y, color.RGBA{uint8(r.Intn(256)), uint8(r.Intn(256)), uint8(r.Intn(256)), 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func (s *Server) mint() map[string]any {
	s.n++
	s.access, s.refresh = fmt.Sprintf("access-%d", s.n), fmt.Sprintf("refresh-%d", s.n)
	a, r := "accessToken", "refreshToken"
	if s.Snake {
		a, r = "access_token", "refresh_token"
	}
	out := map[string]any{a: s.access, r: s.refresh}
	if s.Wrap {
		return map[string]any{"data": out}
	}
	return out
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (f File) wire(id int) map[string]any {
	return map[string]any{"id": id, "bookType": f.BookType, "extension": f.Extension, "fileName": f.FileName, "fileSizeKb": f.SizeKB}
}

func (b *Book) wire(full bool) map[string]any {
	meta := map[string]any{"bookId": b.ID, "title": b.Title, "authors": nonNil(b.Authors), "language": b.Language,
		"categories": nonNil(b.Categories), "pageCount": b.PageCount}
	if b.Subtitle != "" {
		meta["subtitle"] = b.Subtitle
	}
	if b.ISBN13 != "" {
		meta["isbn13"] = b.ISBN13
	}
	if b.PublishedDate != "" {
		meta["publishedDate"] = b.PublishedDate
	}
	for f, on := range b.Locked {
		if on {
			meta[lockName(f)] = true
		}
	}
	if b.SeriesName != "" {
		meta["seriesName"], meta["seriesNumber"] = b.SeriesName, b.SeriesNumber
	}
	if full {
		meta["description"], meta["publisher"], meta["narrator"] = b.Description, b.Publisher, b.Narrator
	}
	for p, v := range b.ProviderRatings {
		if v != 0 {
			meta[p+"Rating"] = v
			if n := b.ProviderCounts[p]; n > 0 {
				meta[p+"ReviewCount"] = n
			}
		}
	}
	if b.DurationSeconds > 0 {
		meta["audiobookMetadata"] = map[string]any{"durationSeconds": b.DurationSeconds}
	}
	progress := func(p *float64) map[string]any {
		if p == nil {
			return nil
		}
		return map[string]any{"percentage": *p}
	}
	m := map[string]any{"id": b.ID, "libraryId": b.LibraryID, "title": b.Title, "readStatus": b.ReadStatus,
		"rating": b.Rating, "metadata": meta, "shelves": []any{}, "thumbnailUrl": fmt.Sprintf("/api/v1/media/book/%d/thumbnail", b.ID)}
	if b.ReadStatus == "" {
		m["readStatus"] = nil
	}
	if b.PersonalRating != nil {
		m["personalRating"] = *b.PersonalRating
	} else {
		m["personalRating"] = nil
	}
	if p := progress(b.TextPercent); p != nil {
		m["epubProgress"] = p
	}
	if p := progress(b.AudioPercent); p != nil {
		m["audiobookProgress"] = p
	}
	if b.Primary != nil {
		m["primaryFile"] = b.Primary.wire(b.ID)
	}
	var alts []any
	for i, a := range b.Alternatives {
		alts = append(alts, a.wire(b.ID*10+i))
	}
	m["alternativeFormats"] = nonNilAny(alts)
	var shelves []any
	for i, n := range b.Shelves {
		shelves = append(shelves, map[string]any{"id": i + 1, "name": n})
	}
	m["shelves"] = nonNilAny(shelves)
	return m
}

func nonNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

func nonNilAny(l []any) []any {
	if l == nil {
		return []any{}
	}
	return l
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	path := r.URL.Path
	s.Calls = append(s.Calls, r.Method+" "+path)
	if s.Down {
		http.Error(w, "down", http.StatusServiceUnavailable)
		return
	}
	if s.Redirect != "" {
		http.Redirect(w, r, s.Redirect+path, http.StatusFound)
		return
	}
	switch {
	case path == "/api/v1/healthcheck":
		if !s.IsGrimmory {
			http.NotFound(w, r)
			return
		}
		// The answer of a real Grimmory v3.5.1, as the owner's own server gave it.
		writeJSON(w, map[string]any{"data": map[string]any{"status": "UP", "message": "Application is running smoothly.", "timestamp": "2026-12-09T21:56:56.888825963", "version": "v3.5.1"},
			"message": "Pong", "status": 200, "timestamp": "2026-12-09T21:56:56.888840924"})
		return
	case path == "/api/v1/auth/login" && r.Method == http.MethodPost:
		s.Logins++
		if s.FailedLogins >= s.LoginLimit {
			http.Error(w, "Too many", http.StatusTooManyRequests)
			return
		}
		var b map[string]string
		_ = json.NewDecoder(r.Body).Decode(&b)
		// A blank field is a validation error, in the shape the owner's own Grimmory answers with.
		var details []string
		if b["username"] == "" {
			details = append(details, "username: Username must not be blank")
		}
		if b["password"] == "" {
			details = append(details, "password: Password must not be blank")
		}
		if len(details) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"details": details, "message": "Validation error", "status": 400, "timestamp": "2026-12-09T21:57:02.844929389"})
			return
		}
		if b["username"] != s.User || b["password"] != s.Password {
			s.FailedLogins++
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		writeJSON(w, s.mint())
		return
	case path == "/api/v1/auth/refresh" && r.Method == http.MethodPost:
		var b map[string]string
		_ = json.NewDecoder(r.Body).Decode(&b)
		t := b["refreshToken"]
		if t == "" || t != s.refresh || s.spent[t] {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		s.spent[t] = true
		s.Refreshes++
		writeJSON(w, s.mint())
		return
	}

	// Everything below needs the current access token, covers included.
	bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.ExpireAccess {
		s.ExpireAccess = false
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if bearer == "" || bearer != s.access || s.expired[bearer] {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch {
	case path == "/api/v1/libraries":
		var ls []any
		for _, l := range s.Libraries {
			ls = append(ls, map[string]any{"id": l.ID, "name": l.Name})
		}
		writeJSON(w, ls)
	case path == "/api/v1/books/page":
		if s.NoPaging {
			http.NotFound(w, r)
			return
		}
		s.gate()
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("size"))
		if size <= 0 {
			size = 20
		}
		if s.PageIgnored {
			page = 0
		}
		from, to := min(page*size, len(s.books)), min((page+1)*size, len(s.books))
		var rows []any
		for _, b := range s.books[from:to] {
			rows = append(rows, s.listRow(b))
		}
		pages := max(1, (len(s.books)+size-1)/size)
		// the shape the owner's Grimmory v3.5.1 gave: the paging is in a `page` object beside `content`
		writeJSON(w, map[string]any{"content": nonNilAny(rows), "links": []any{},
			"page": map[string]any{"number": page, "size": size, "totalElements": len(s.books), "totalPages": pages}})
	case path == "/api/v1/books":
		s.gate()
		var rows []any
		for _, b := range s.books {
			rows = append(rows, s.listRow(b))
		}
		writeJSON(w, nonNilAny(rows))
	case strings.HasPrefix(path, "/api/v1/annotations/book/") && r.Method == http.MethodGet:
		s.annotations(w, r, strings.TrimPrefix(path, "/api/v1/annotations/book/"))
	case path == "/api/v1/books/personal-rating" && r.Method == http.MethodPut:
		s.rateBooks(w, r)
	case path == "/api/v1/books/status" && r.Method == http.MethodPost:
		s.setStatus(w, r)
	case strings.HasPrefix(path, "/api/v1/books/") && strings.HasSuffix(path, "/metadata") && r.Method == http.MethodPut:
		s.putMetadata(w, r, strings.TrimSuffix(strings.TrimPrefix(path, "/api/v1/books/"), "/metadata"))
	case strings.HasPrefix(path, "/api/v1/media/book/"):
		rest := strings.TrimPrefix(path, "/api/v1/media/book/")
		id, _ := strconv.Atoi(strings.SplitN(rest, "/", 2)[0])
		if b := s.byID(id); b != nil && !b.NoCover {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(Image(int64(id)))
			return
		}
		http.NotFound(w, r)
	case strings.HasPrefix(path, "/api/v1/books/"):
		id, err := strconv.Atoi(strings.TrimPrefix(path, "/api/v1/books/"))
		if b := s.byID(id); err == nil && b != nil {
			writeJSON(w, b.wire(true))
			return
		}
		http.NotFound(w, r)
	default:
		http.NotFound(w, r)
	}
}

// annotations answers the annotations route for one book.
func (s *Server) annotations(w http.ResponseWriter, r *http.Request, rawID string) {
	id, err := strconv.Atoi(rawID)
	b := s.byID(id)
	if s.AnnotationsGone || err != nil || b == nil {
		http.NotFound(w, r)
		return
	}
	var rows []any
	for i, a := range b.Annotations {
		aid := a.ID
		if aid == 0 {
			aid = i + 1
		}
		upd := a.UpdatedAt
		if upd == "" {
			upd = a.CreatedAt
		}
		rows = append(rows, map[string]any{"id": aid, "userId": 1, "bookId": b.ID, "cfi": a.CFI, "text": a.Text, "note": a.Note,
			"color": a.Color, "style": a.Style, "chapterTitle": a.ChapterTitle, "createdAt": a.CreatedAt, "updatedAt": upd})
	}
	switch s.AnnotationsShape {
	case "wrapped":
		writeJSON(w, map[string]any{"content": nonNilAny(rows)})
	case "null":
		_, _ = w.Write([]byte("null"))
	case "bad":
		writeJSON(w, map[string]any{"message": "something else"})
	default:
		writeJSON(w, nonNilAny(rows))
	}
}

// listRow is a book as the list routes send it: everything, or with no metadata when MinimalList is set.
func (s *Server) listRow(b *Book) map[string]any {
	m := b.wire(true)
	if s.MinimalList {
		delete(m, "metadata")
	}
	return m
}

func (s *Server) gate() {
	if g := s.Gate; g != nil {
		s.Mu.Unlock()
		<-g
		s.Mu.Lock()
	}
}

// statusWords are the read statuses Grimmory's answer lists.
var statusWords = map[string]bool{"UNREAD": true, "READING": true, "RE_READING": true, "READ": true, "PARTIALLY_READ": true,
	"PAUSED": true, "WONT_READ": true, "ABANDONED": true, "UNSET": true}

// rateBooks is PUT /api/v1/books/personal-rating {ids, rating}. Called with Mu held.
func (s *Server) rateBooks(w http.ResponseWriter, r *http.Request) {
	var b struct {
		IDs    []int `json:"ids"`
		Rating *int  `json:"rating"`
	}
	if json.NewDecoder(r.Body).Decode(&b) != nil || b.Rating == nil || len(b.IDs) == 0 {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	s.Writes = append(s.Writes, Write{"PUT", r.URL.Path, map[string]any{"ids": b.IDs, "rating": *b.Rating}, r.URL.RawQuery})
	if s.RefuseWrites {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if *b.Rating < 0 || (s.RatingScale > 0 && *b.Rating > s.RatingScale) {
		http.Error(w, "rating out of range", http.StatusBadRequest)
		return
	}
	var out []any
	for _, id := range b.IDs {
		bk := s.byID(id)
		if bk == nil {
			continue
		}
		bk.PersonalRating = Rating(*b.Rating)
		shown := *b.Rating
		if s.RatingEcho != nil {
			shown = *s.RatingEcho
		}
		out = append(out, map[string]any{"bookId": id, "personalRating": shown})
	}
	writeJSON(w, nonNilAny(out))
}

// setStatus is POST /api/v1/books/status {bookIds, status}. Called with Mu held.
func (s *Server) setStatus(w http.ResponseWriter, r *http.Request) {
	var b struct {
		IDs    []int  `json:"bookIds"`
		Status string `json:"status"`
	}
	if json.NewDecoder(r.Body).Decode(&b) != nil || len(b.IDs) == 0 {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	s.Writes = append(s.Writes, Write{"POST", r.URL.Path, map[string]any{"bookIds": b.IDs, "status": b.Status}, r.URL.RawQuery})
	if s.RefuseWrites {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if !statusWords[b.Status] {
		http.Error(w, "unknown status", http.StatusBadRequest)
		return
	}
	var out []any
	for _, id := range b.IDs {
		bk := s.byID(id)
		if bk == nil {
			continue
		}
		bk.ReadStatus = b.Status
		shown := b.Status
		if s.StatusEcho != "" {
			shown = s.StatusEcho
		}
		out = append(out, map[string]any{"bookId": id, "readStatus": shown})
	}
	writeJSON(w, nonNilAny(out))
}

// WriteCount is how many writes the fake took.
func (s *Server) WriteCount() int {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	return len(s.Writes)
}

// LastWrite is the newest write taken, or the zero Write.
func (s *Server) LastWrite() Write {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if len(s.Writes) == 0 {
		return Write{}
	}
	return s.Writes[len(s.Writes)-1]
}

// lockName is the metadata flag of a locked field: "published_date" is "publishedDateLocked", "isbn_13" "isbn13Locked".
func lockName(field string) string {
	parts := strings.Split(strings.ReplaceAll(field, "isbn_13", "isbn13"), "_")
	for i := 1; i < len(parts); i++ {
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "") + "Locked"
}

// DateFloor is the earliest date the fake's database takes, which is MariaDB's documented DATE range (1000-01-01 to
// 9999-12-31): an earlier date is refused with a 500, as a column that cannot hold it would be.
const DateFloor = "1000-01-01"

// putMetadata is PUT /api/v1/books/{id}/metadata?replaceMode=&mergeCategories= {metadata, clearFlags}, as Grimmory's
// MetadataController.updateMetadata does it: with the default replaceMode (REPLACE_ALL) every field the body leaves out is
// written as empty; with REPLACE_WHEN_PROVIDED only the fields given and not blank are set; a field the user locked is written
// all the same (the route is the editor's, userEdit); and a value that does not fit its column fails the whole write with a
// 500. The column sizes are the ones Grimmory's migrations give: title, subtitle, publisher and series name 1000 characters,
// description TEXT (65535 bytes), isbn 64, a category name 255. Called with Mu held.
func (s *Server) putMetadata(w http.ResponseWriter, r *http.Request, rawID string) {
	id, err := strconv.Atoi(rawID)
	var body struct {
		Metadata map[string]any `json:"metadata"`
	}
	if err != nil || json.NewDecoder(r.Body).Decode(&body) != nil || body.Metadata == nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	s.Writes = append(s.Writes, Write{"PUT", r.URL.Path, body.Metadata, r.URL.RawQuery})
	if s.RefuseWrites {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	b := s.byID(id)
	if b == nil {
		http.NotFound(w, r)
		return
	}
	mode := r.URL.Query().Get("replaceMode")
	if mode == "" {
		mode = "REPLACE_ALL"
	}
	m := body.Metadata
	text := func(key string, limit int) (string, bool, bool) {
		v, has := m[key].(string)
		if !has {
			return "", false, true
		}
		if limit > 0 && len([]rune(v)) > limit {
			return "", true, false
		}
		if s.TruncateTo > 0 && len([]rune(v)) > s.TruncateTo {
			v = string([]rune(v)[:s.TruncateTo])
		}
		return v, true, true
	}
	set := func(key string, limit int, dst *string) bool {
		v, has, ok := text(key, limit)
		if !ok {
			return false
		}
		switch {
		case has && (v != "" || mode == "REPLACE_ALL"):
			*dst = v
		case !has && mode == "REPLACE_ALL":
			*dst = ""
		}
		return true
	}
	tooLong := func(what string) {
		http.Error(w, "could not execute statement: Data too long for column '"+what+"'", http.StatusInternalServerError)
	}
	next := *b
	for _, f := range []struct {
		key   string
		limit int
		dst   *string
	}{{"title", 1000, &next.Title}, {"subtitle", 1000, &next.Subtitle}, {"publisher", 1000, &next.Publisher},
		{"seriesName", 1000, &next.SeriesName}, {"isbn13", 64, &next.ISBN13}} {
		if !set(f.key, f.limit, f.dst) {
			tooLong(f.key)
			return
		}
	}
	if d, has := m["description"].(string); has && len(d) > 65535 {
		tooLong("description")
		return
	}
	if !set("description", 0, &next.Description) {
		return
	}
	if v, has := m["publishedDate"].(string); has && v != "" {
		if len(v) != 10 || v[4] != '-' || v[7] != '-' {
			http.Error(w, "bad date", http.StatusBadRequest)
			return
		}
		if v < DateFloor {
			http.Error(w, "could not execute statement: Incorrect date value: '"+v+"' for column 'published_date'", http.StatusInternalServerError)
			return
		}
		next.PublishedDate = v
	} else if mode == "REPLACE_ALL" {
		next.PublishedDate = ""
	}
	if v, has := m["seriesNumber"].(float64); has {
		next.SeriesNumber = float64(float32(v))
	}
	if v, has := m["pageCount"].(float64); has {
		next.PageCount = int(v)
	}
	if cats, has := m["categories"].([]any); has && len(cats) > 0 {
		var out []string
		for _, c := range cats {
			name, _ := c.(string)
			if len([]rune(name)) > 255 {
				tooLong("category.name")
				return
			}
			out = append(out, name)
		}
		next.Categories = out
	} else if mode == "REPLACE_ALL" {
		next.Categories = nil
	}
	*b = next
	meta := b.wire(true)["metadata"].(map[string]any)
	meta["bookId"] = b.ID
	writeJSON(w, meta)
}
