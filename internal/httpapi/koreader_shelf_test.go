package httpapi

// A READER PUTS A BOOK ON A KOREADER'S SHELF, THE KOREADER FETCHES IT, AND ITS PLACE AND NOTES FIND
// THE BOOK BY THE HASH THE KOREADER COMPUTES ITSELF (ADR-0972). The world is arranged the way a
// person does: a library folder on disk, a book in it attached to a work, a device paired with a
// code. What is asserted is what each side is shown and what arrives byte for byte.
//
// What this knows beyond the screen: the addresses under /koreader/ and /koreader/v1/ and their
// fields (the plugin team builds against them), POST /sources/attach-mounted and PUT /admin/mounts
// to attach a file, and the one claim a response cannot make: the hash KOReader would compute. That
// is computed below from the file on disk by reading it the way KOReader's Lua does (a literal list
// of offsets, seek and read), independently of internal/koreader.

import (
	"archive/zip"
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// luaStylePartialMD5 hashes a file's bytes the way KOReader reads them.
func luaStylePartialMD5(data []byte) string {
	h := md5.New()
	for _, off := range []int{0, 1024, 4096, 16384, 65536, 262144, 1048576, 4194304, 16777216, 67108864, 268435456, 1073741824} {
		if off >= len(data) {
			break
		}
		end := off + 1024
		if end > len(data) {
			end = len(data)
		}
		h.Write(data[off:end])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// paddedEpub is a readable EPUB with an incompressible file inside, so it is long enough for the
// hash to take samples far apart.
func paddedEpub(t *testing.T, title string, padding int, seed int64) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, body []byte) {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(body)
	}
	add("mimetype", []byte("application/epub+zip"))
	add("META-INF/container.xml", []byte(`<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf"/></rootfiles></container>`))
	add("OEBPS/content.opf", []byte(`<package xmlns="http://www.idpf.org/2007/opf" xmlns:dc="http://purl.org/dc/elements/1.1/" version="2.0"><metadata><dc:title>`+title+`</dc:title><dc:creator>Steven Erikson</dc:creator></metadata><manifest><item id="a" href="c.xhtml"/></manifest><spine><itemref idref="a"/></spine></package>`))
	add("OEBPS/c.xhtml", []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>A paragraph of the book.</p></body></html>`))
	pad := make([]byte, padding)
	rand.New(rand.NewSource(seed)).Read(pad)
	add("OEBPS/padding.bin", pad)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (c *testClient) doWith(method, path string, headers map[string]string) *httptest.ResponseRecorder {
	c.t.Helper()
	req := httptest.NewRequest(method, apiPath(path), nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

type koShelfFixture struct {
	srv   *Server
	alice *testClient
	root  string
	book  int64 // Dust of Dreams, with its ebook attached from the library folder
	data  []byte
}

// koShelfWorld: a reader with a library folder holding a book of 300 KiB, a work for it, and the file
// attached to the work the way the Source files screen does.
func koShelfWorld(t *testing.T) koShelfFixture {
	srv := newTestServer(t)
	alice := signupAdmin(t, srv.Handler())
	root := t.TempDir()
	data := paddedEpub(t, "Dust of Dreams", 300<<10, 1)
	writeFiles(t, root, map[string][]byte{"books/Dust of Dreams - Erikson.epub": data})
	alice.mustDo("PUT", "/admin/mounts", map[string]any{"mounts": []mountCfg{{ID: "library", Label: "Library", Path: root}}}, http.StatusOK)
	book := alice.newBook("Dust of Dreams")
	alice.mustDo("POST", "/sources/attach-mounted", map[string]any{
		"mount": "library", "rel": "books/Dust of Dreams - Erikson.epub", "subject": "book", "id": book}, http.StatusOK)
	return koShelfFixture{srv, alice, root, book, data}
}

type koDeviceList struct {
	Devices []koDeviceInfo `json:"devices"`
}

func koDeviceID(t *testing.T, c *testClient, name string) int64 {
	t.Helper()
	for _, d := range decode[koDeviceList](t, c.mustDo("GET", "/koreader/devices", nil, http.StatusOK)).Devices {
		if d.Name == name {
			return d.ID
		}
	}
	t.Fatalf("no KOReader named %q", name)
	return 0
}

func TestABookOnAKOReadersShelfIsFetchedWholeOrInPartsAndHashesAsKOReaderWould(t *testing.T) {
	w := koShelfWorld(t)
	kobo := koDeviceFor(t, w.srv, w.alice, "Alice's Kobo")
	kindle := koDeviceFor(t, w.srv, w.alice, "Alice's Kindle")
	koboID := koDeviceID(t, w.alice, "Alice's Kobo")
	shelf := "/koreader/devices/" + itoa(koboID) + "/shelf/" + itoa(w.book)

	// Nothing is on a shelf until the reader puts it there.
	if got := decode[struct {
		Books []koDeviceBook `json:"books"`
	}](t, kobo.mustDo("GET", "/koreader/v1/shelf", nil, http.StatusOK)); len(got.Books) != 0 {
		t.Fatalf("a new shelf lists %+v", got.Books)
	}
	kobo.mustDo("GET", "/koreader/v1/books/"+itoa(w.book)+"/file", nil, http.StatusNotFound)

	w.alice.mustDo("PUT", shelf, nil, http.StatusOK)
	w.alice.mustDo("PUT", shelf, nil, http.StatusOK) // idempotent

	want := luaStylePartialMD5(w.data)
	got := decode[struct {
		Books []koDeviceBook `json:"books"`
	}](t, kobo.mustDo("GET", "/koreader/v1/shelf", nil, http.StatusOK)).Books
	if len(got) != 1 {
		t.Fatalf("the Kobo's shelf: %+v", got)
	}
	b := got[0]
	if b.ID != w.book || b.Title != "Dust of Dreams" || b.Format != "epub" || b.Size != int64(len(w.data)) ||
		b.Filename != "Dust of Dreams - Erikson.epub" || b.MD5 != want {
		t.Fatalf("the Kobo was told %+v, want the book, its size, its file name and md5 %s", b, want)
	}
	// The Kindle has its own shelf, and it is empty.
	if k := decode[struct {
		Books []koDeviceBook `json:"books"`
	}](t, kindle.mustDo("GET", "/koreader/v1/shelf", nil, http.StatusOK)).Books; len(k) != 0 {
		t.Fatalf("the Kindle was given the Kobo's books: %+v", k)
	}
	kindle.mustDo("GET", "/koreader/v1/books/"+itoa(w.book)+"/file", nil, http.StatusNotFound)

	// The whole file, byte for byte, and the hash the device will compute from it is the one it was told.
	url := "/koreader/v1/books/" + itoa(w.book) + "/file"
	full := kobo.doWith("GET", url, nil)
	if full.Code != http.StatusOK || !bytes.Equal(full.Body.Bytes(), w.data) {
		t.Fatalf("the whole file: %d, %d bytes of %d", full.Code, full.Body.Len(), len(w.data))
	}
	if luaStylePartialMD5(full.Body.Bytes()) != b.MD5 || full.Header().Get("X-Tippani-MD5") != b.MD5 {
		t.Fatalf("what arrived hashes to %s, the device was told %s (header %s)", luaStylePartialMD5(full.Body.Bytes()), b.MD5, full.Header().Get("X-Tippani-MD5"))
	}
	if ct := full.Header().Get("Content-Type"); ct != "application/epub+zip" {
		t.Fatalf("served as %q", ct)
	}

	// A resume: the tail from where an interrupted download stopped, and a slice from the middle.
	tail := kobo.doWith("GET", url, map[string]string{"Range": "bytes=1000-"})
	if tail.Code != http.StatusPartialContent || !bytes.Equal(tail.Body.Bytes(), w.data[1000:]) {
		t.Fatalf("a resume: %d, %d bytes", tail.Code, tail.Body.Len())
	}
	mid := kobo.doWith("GET", url, map[string]string{"Range": "bytes=65000-65999"})
	if mid.Code != http.StatusPartialContent || !bytes.Equal(mid.Body.Bytes(), w.data[65000:66000]) ||
		!strings.HasPrefix(mid.Header().Get("Content-Range"), "bytes 65000-65999/") {
		t.Fatalf("a slice: %d %q", mid.Code, mid.Header().Get("Content-Range"))
	}
	if past := kobo.doWith("GET", url, map[string]string{"Range": "bytes=99999999-"}); past.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("a range past the end answered %d", past.Code)
	}

	// Taken off the shelf, the device is no longer told of it and cannot fetch it.
	w.alice.mustDo("DELETE", shelf, nil, http.StatusOK)
	kobo.mustDo("GET", url, nil, http.StatusNotFound)
	if k := decode[struct {
		Books []koDeviceBook `json:"books"`
	}](t, kobo.mustDo("GET", "/koreader/v1/shelf", nil, http.StatusOK)).Books; len(k) != 0 {
		t.Fatalf("an unassigned book is still offered: %+v", k)
	}
}

func TestAFileChangedOnTheNASIsHashedAgainAndAMissingOneIsNotOffered(t *testing.T) {
	w := koShelfWorld(t)
	kobo := koDeviceFor(t, w.srv, w.alice, "Kobo")
	id := koDeviceID(t, w.alice, "Kobo")
	w.alice.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(w.book), nil, http.StatusOK)

	shelfMD5 := func() string {
		got := decode[struct {
			Books []koDeviceBook `json:"books"`
		}](t, kobo.mustDo("GET", "/koreader/v1/shelf", nil, http.StatusOK)).Books
		if len(got) != 1 {
			return ""
		}
		return got[0].MD5
	}
	if shelfMD5() != luaStylePartialMD5(w.data) {
		t.Fatal("the first hash is not KOReader's")
	}

	// Replaced on the NAS by another edition of the same length class.
	path := filepath.Join(w.root, "books", "Dust of Dreams - Erikson.epub")
	other := paddedEpub(t, "Dust of Dreams", 300<<10, 2)
	if err := os.WriteFile(path, other, 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour)
	_ = os.Chtimes(path, later, later)
	if shelfMD5() != luaStylePartialMD5(other) {
		t.Fatal("a changed file kept its old hash")
	}

	// Gone from the NAS: the reader still sees it on the shelf, marked not available; the device is not offered it.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if shelfMD5() != "" {
		t.Fatal("a missing file is offered to the device")
	}
	mine := decode[struct {
		Books []koShelfBook `json:"books"`
	}](t, w.alice.mustDo("GET", "/koreader/devices/"+itoa(id)+"/shelf", nil, http.StatusOK)).Books
	if len(mine) != 1 || mine[0].Available || mine[0].Title != "Dust of Dreams" {
		t.Fatalf("the reader's shelf: %+v", mine)
	}
}

func TestAShelfNeverServesAnythingOutsideTheLibraryFolder(t *testing.T) {
	w := koShelfWorld(t)
	kobo := koDeviceFor(t, w.srv, w.alice, "Kobo")
	id := koDeviceID(t, w.alice, "Kobo")
	w.alice.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(w.book), nil, http.StatusOK)
	secret := []byte("the operator's other files are not a book")
	if err := os.WriteFile(filepath.Join(filepath.Dir(w.root), "outside.epub"), secret, 0o644); err != nil {
		t.Fatal(err)
	}
	// The row says a path that climbs out of the folder, and a link inside it points out.
	if _, err := w.srv.Store.DB.Exec(`UPDATE work_sources SET path = '../outside.epub', ko_md5 = '' WHERE subject_id = ?`, w.book); err != nil {
		t.Fatal(err)
	}
	if rec := kobo.doWith("GET", "/koreader/v1/books/"+itoa(w.book)+"/file", nil); rec.Code != http.StatusNotFound || bytes.Contains(rec.Body.Bytes(), secret) {
		t.Fatalf("a path out of the folder answered %d: %q", rec.Code, rec.Body)
	}
	if err := os.Symlink(filepath.Join(filepath.Dir(w.root), "outside.epub"), filepath.Join(w.root, "books", "link.epub")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.Store.DB.Exec(`UPDATE work_sources SET path = 'books/link.epub' WHERE subject_id = ?`, w.book); err != nil {
		t.Fatal(err)
	}
	if rec := kobo.doWith("GET", "/koreader/v1/books/"+itoa(w.book)+"/file", nil); rec.Code != http.StatusNotFound || bytes.Contains(rec.Body.Bytes(), secret) {
		t.Fatalf("a link out of the folder answered %d: %q", rec.Code, rec.Body)
	}
}

func TestOnlyABookWithAFileInALibraryFolderCanBePutOnAShelf(t *testing.T) {
	w := koShelfWorld(t)
	bob := addUser(t, w.srv.Handler(), w.alice, "bob")
	koDeviceFor(t, w.srv, w.alice, "Kobo")
	koDeviceFor(t, w.srv, bob, "Bob's Kobo")
	id := koDeviceID(t, w.alice, "Kobo")
	bobsID := koDeviceID(t, bob, "Bob's Kobo")

	bare := w.alice.newBook("A Book With No File")
	w.alice.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(bare), nil, http.StatusConflict)
	w.alice.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/99999", nil, http.StatusNotFound)

	// Another reader's book and another reader's device are not there to be found.
	bob.mustDo("PUT", "/koreader/devices/"+itoa(bobsID)+"/shelf/"+itoa(w.book), nil, http.StatusNotFound)
	bob.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(w.book), nil, http.StatusNotFound)
	bob.mustDo("GET", "/koreader/devices/"+itoa(id)+"/shelf", nil, http.StatusNotFound)
	bob.mustDo("DELETE", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(w.book), nil, http.StatusNotFound)
	if len(decode[koDeviceList](t, bob.mustDo("GET", "/koreader/devices", nil, http.StatusOK)).Devices) != 1 {
		t.Fatal("bob sees a device that is not his")
	}

	// A phone's credential is not a KOReader: its id is no shelf.
	phone := pairDevice(t, w.srv, w.srv.Handler(), "alice")
	phone.mustDo("GET", "/koreader/v1/shelf", nil, http.StatusUnauthorized)
}

func TestAPlaceSentBeforeTheBookWasAttachedFindsItsBookWhenItIs(t *testing.T) {
	srv := newTestServer(t)
	alice := signupAdmin(t, srv.Handler())
	kobo := koDeviceFor(t, srv, alice, "Kobo")
	root := t.TempDir()
	data := paddedEpub(t, "Dust of Dreams", 50<<10, 3)
	doc := luaStylePartialMD5(data)
	type progress struct {
		BookID int64 `json:"book_id"`
	}
	kobo.mustDo("PUT", "/koreader/v1/books/"+doc+"/progress", map[string]any{"position": "/body/DocFragment[3]", "percentage": 0.4}, http.StatusOK)
	if p := decode[progress](t, kobo.mustDo("GET", "/koreader/v1/books/"+doc+"/progress", nil, http.StatusOK)); p.BookID != 0 {
		t.Fatalf("a place is linked to book %d before any book has that file", p.BookID)
	}

	writeFiles(t, root, map[string][]byte{"Dust.epub": data})
	alice.mustDo("PUT", "/admin/mounts", map[string]any{"mounts": []mountCfg{{ID: "library", Label: "Library", Path: root}}}, http.StatusOK)
	book := alice.newBook("Dust of Dreams")
	alice.mustDo("POST", "/sources/attach-mounted", map[string]any{"mount": "library", "rel": "Dust.epub", "subject": "book", "id": book}, http.StatusOK)

	if p := decode[progress](t, kobo.mustDo("GET", "/koreader/v1/books/"+doc+"/progress", nil, http.StatusOK)); p.BookID != book {
		t.Fatalf("the place is linked to book %d, want %d", p.BookID, book)
	}
	// And a place sent after the link is made carries it from the start.
	kobo.mustDo("PUT", "/koreader/v1/books/"+doc+"/progress", map[string]any{"position": "/body/DocFragment[4]", "percentage": 0.5}, http.StatusOK)
	if p := decode[progress](t, kobo.mustDo("GET", "/koreader/v1/books/"+doc+"/progress", nil, http.StatusOK)); p.BookID != book {
		t.Fatalf("a later place lost its book: %d", p.BookID)
	}
}

type koNotesDown struct {
	Book struct {
		ID      int64  `json:"id"`
		Title   string `json:"title"`
		Authors string `json:"authors"`
	} `json:"book"`
	Annotations []koNoteOut `json:"annotations"`
	NextSince   string      `json:"next_since"`
	More        bool        `json:"more"`
}

func TestNotesTippaniHoldsComeDownToTheKOReaderThatLacksThemAndDoNotGoRoundAgain(t *testing.T) {
	w := koShelfWorld(t)
	kobo := koDeviceFor(t, w.srv, w.alice, "Kobo")
	doc := luaStylePartialMD5(w.data)
	notes := "/koreader/v1/books/" + doc + "/annotations"
	// The work is credited as the device credits it, so an approved send lands on this work and not a namesake.
	if _, err := w.srv.Store.DB.Exec(`UPDATE books SET author = 'Steven Erikson' WHERE id = ?`, w.book); err != nil {
		t.Fatal(err)
	}

	// Notes made elsewhere: one with a note and a colour, one plain.
	first := idOf(t, w.alice.mustDo("POST", "/annotations", map[string]any{
		"book_id": w.book, "quote": "Cities, like dreams, are made of desires and fears.", "note": "from the Kindle", "color": "pink", "chapter": "Memory"}, http.StatusCreated).Body.Bytes())
	second := w.alice.newHighlight(w.book, "A second line, from the web page.")
	old := "2020-01-01 00:00:00"
	if _, err := w.srv.Store.DB.Exec(`UPDATE annotations SET updated_at = ? WHERE id = ?`, old, first); err != nil {
		t.Fatal(err)
	}

	got := decode[koNotesDown](t, kobo.mustDo("GET", notes, nil, http.StatusOK))
	if got.Book.ID != w.book || got.Book.Title != "Dust of Dreams" || len(got.Annotations) != 2 || got.More {
		t.Fatalf("notes down: %+v", got)
	}
	a := got.Annotations[0]
	if a.ID != first || a.Text != "Cities, like dreams, are made of desires and fears." || a.Note != "from the Kindle" ||
		a.Chapter != "Memory" || a.Color != "red" || a.Datetime == "" {
		t.Fatalf("the first note came down as %+v (the app's pink is KOReader's red)", a)
	}
	if got.Annotations[1].ID != second || got.NextSince == "" {
		t.Fatalf("%+v", got)
	}

	// since: only what changed from that moment on.
	only := decode[koNotesDown](t, kobo.mustDo("GET", notes+"?since=2021-01-01%2000:00:00", nil, http.StatusOK))
	if len(only.Annotations) != 1 || only.Annotations[0].ID != second {
		t.Fatalf("since: %+v", only.Annotations)
	}
	kobo.mustDo("GET", notes+"?since=yesterday", nil, http.StatusBadRequest)

	// The device sends up what it already has (the two it was given) and one of its own.
	up := map[string]any{"title": "Dust of Dreams", "authors": "Steven Erikson", "annotations": []map[string]any{
		{"text": "Cities, like dreams, are made of desires and fears.", "note": "from the Kindle", "color": "red"},
		{"text": "A second line, from the web page."},
		{"text": "A line marked on the e-reader itself.", "pageno": 77, "color": "green"},
	}}
	sent := decode[struct {
		Staged  int   `json:"staged"`
		Known   int   `json:"known"`
		BatchID int64 `json:"batch_id"`
	}](t, kobo.mustDo("PUT", notes, up, http.StatusOK))
	if sent.Staged != 1 || sent.Known != 2 {
		t.Fatalf("the send staged %+v, want only the e-reader's own line", sent)
	}
	approveStaged(t, w.alice, sent.BatchID)

	// Approved, it is in the library, and the device that wrote it is not handed it back.
	after := decode[koNotesDown](t, kobo.mustDo("GET", notes, nil, http.StatusOK))
	for _, n := range after.Annotations {
		if strings.Contains(n.Text, "marked on the e-reader") {
			t.Fatalf("the device was given back a note it sent: %+v", n)
		}
	}
	if len(after.Annotations) != 2 {
		t.Fatalf("after approval: %+v", after.Annotations)
	}
	var inLibrary int
	if err := w.srv.Store.DB.QueryRow(`SELECT COUNT(*) FROM annotations WHERE book_id = ? AND quote LIKE '%marked on the e-reader%'`, w.book).Scan(&inLibrary); err != nil || inLibrary != 1 {
		t.Fatalf("the e-reader's line is in the library %d times (%v)", inLibrary, err)
	}
}

func TestAnotherReadersNotesAreNotAnswered(t *testing.T) {
	w := koShelfWorld(t)
	bob := addUser(t, w.srv.Handler(), w.alice, "bob")
	bkobo := koDeviceFor(t, w.srv, bob, "Bob's Kobo")
	w.alice.newHighlight(w.book, "Alice's private line.")
	doc := luaStylePartialMD5(w.data)
	bkobo.mustDo("GET", "/koreader/v1/books/"+doc+"/annotations", nil, http.StatusNotFound)
	// Even when Bob has the same file in a folder of his own, it is his book that answers.
	bobsBook := bob.newBook("Dust of Dreams")
	bob.mustDo("POST", "/sources/attach-mounted", map[string]any{
		"mount": "library", "rel": "books/Dust of Dreams - Erikson.epub", "subject": "book", "id": bobsBook}, http.StatusOK)
	got := decode[koNotesDown](t, bkobo.mustDo("GET", "/koreader/v1/books/"+doc+"/annotations", nil, http.StatusOK))
	if got.Book.ID != bobsBook || len(got.Annotations) != 0 {
		t.Fatalf("Bob was shown %+v", got)
	}
}

func TestAFileAttachedBeforeHashesExistIsHashedTheFirstTimeSomeoneAsks(t *testing.T) {
	w := koShelfWorld(t)
	kobo := koDeviceFor(t, w.srv, w.alice, "Kobo")
	// A library attached by an earlier release has no hash kept.
	if _, err := w.srv.Store.DB.Exec(`UPDATE work_sources SET ko_md5 = '', ko_md5_size = 0, ko_md5_mtime = 0`); err != nil {
		t.Fatal(err)
	}
	w.alice.newHighlight(w.book, "A line.")
	got := decode[koNotesDown](t, kobo.mustDo("GET", "/koreader/v1/books/"+luaStylePartialMD5(w.data)+"/annotations", nil, http.StatusOK))
	if got.Book.ID != w.book || len(got.Annotations) != 1 {
		t.Fatalf("%+v", got)
	}
	kobo.mustDo("GET", "/koreader/v1/books/"+strings.Repeat("a", 32)+"/annotations", nil, http.StatusNotFound)
}

func TestTheSetupPageTicksWhatTippaniHasHeardFromTheDevice(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	type setup struct {
		ServerAddress string          `json:"server_address"`
		APIBase       string          `json:"api_base"`
		Code          string          `json:"code"`
		ExpiresAt     string          `json:"expires_at"`
		Devices       []koDeviceInfo  `json:"devices"`
		Steps         map[string]bool `json:"steps"`
	}
	state := func() setup { return decode[setup](t, alice.mustDo("GET", "/koreader/setup", nil, http.StatusOK)) }
	assertSteps := func(want map[string]bool) {
		t.Helper()
		got := state().Steps
		for k, v := range want {
			if got[k] != v {
				t.Fatalf("steps %v, want %s=%v", got, k, v)
			}
		}
	}
	assertSteps(map[string]bool{"paired": false, "connected": false, "progress_sent": false, "notes_sent": false})

	made := decode[setup](t, alice.mustDo("POST", "/koreader/setup", nil, http.StatusCreated))
	if made.Code == "" || made.ExpiresAt == "" || !strings.HasPrefix(made.ServerAddress, "http") || made.APIBase != made.ServerAddress+"/api/koreader/v1/" {
		t.Fatalf("setup: %+v", made)
	}
	assertSteps(map[string]bool{"paired": false})

	// The plugin trades the code for a credential.
	anon := &testClient{t: t, h: h}
	claim := decode[struct {
		Token string `json:"token"`
	}](t, anon.mustDo("POST", "/auth/devices/claim", map[string]string{"code": made.Code, "name": "Kobo Libra"}, http.StatusCreated))
	kobo := &testClient{t: t, h: h, bearer: claim.Token}
	assertSteps(map[string]bool{"paired": true, "connected": false, "progress_sent": false, "notes_sent": false})

	kobo.mustDo("GET", "/koreader/v1/ping", nil, http.StatusOK)
	assertSteps(map[string]bool{"paired": true, "connected": true, "progress_sent": false, "notes_sent": false})

	kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/progress", map[string]any{"position": "p", "percentage": 0.1}, http.StatusOK)
	assertSteps(map[string]bool{"connected": true, "progress_sent": true, "notes_sent": false})

	kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/annotations", map[string]any{"title": "T", "annotations": []map[string]any{{"text": "x"}}}, http.StatusOK)
	assertSteps(map[string]bool{"progress_sent": true, "notes_sent": true})
	if d := state().Devices; len(d) != 1 || d[0].Name != "Kobo Libra" || d[0].ProgressAt == "" || d[0].NotesAt == "" {
		t.Fatalf("devices: %+v", d)
	}

	// One reader's setup says nothing of another's.
	bob := addUser(t, h, alice, "bob")
	if got := decode[setup](t, bob.mustDo("GET", "/koreader/setup", nil, http.StatusOK)); got.Steps["paired"] || len(got.Devices) != 0 {
		t.Fatalf("bob sees %+v", got)
	}
	// A code is one-shot.
	anon.mustDo("POST", "/auth/devices/claim", map[string]string{"code": made.Code, "name": "again"}, http.StatusUnauthorized)
}

func TestAShelvedBookSurvivesTheDeviceBeingPairedAgain(t *testing.T) {
	w := koShelfWorld(t)
	koDeviceFor(t, w.srv, w.alice, "Kobo")
	id := koDeviceID(t, w.alice, "Kobo")
	w.alice.mustDo("PUT", "/koreader/devices/"+itoa(id)+"/shelf/"+itoa(w.book), nil, http.StatusOK)
	w.alice.mustDo("DELETE", "/auth/devices/"+itoa(id), nil, http.StatusNoContent)
	again := koDeviceFor(t, w.srv, w.alice, "Kobo")
	got := decode[struct {
		Books []koDeviceBook `json:"books"`
	}](t, again.mustDo("GET", "/koreader/v1/shelf", nil, http.StatusOK)).Books
	if len(got) != 1 || got[0].ID != w.book {
		t.Fatalf("a device paired again was given %+v", got)
	}
}
