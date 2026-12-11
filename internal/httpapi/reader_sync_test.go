package httpapi

// What the ebook reader keeps, as the Android app and the web page see it (ADR-0970): a word saved, a page bookmarked, a
// place reached. The journey is the API's own: create, list, save again (the same row), a second reader who can see and
// touch none of it, the newest place winning, delete, and then the two ways a library comes back — a backup restore and a
// deleted account restored from the bin — each with the three lists still there.

import (
	"net/http"
	"strings"
	"testing"
)

func TestTheEbookReaderKeepsAreOneListForTheAppAndTheServer(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	owner := signupAdmin(t, h)
	other := addUser(t, h, owner, "second")

	caps := decode[capabilitiesResp](t, owner.mustDo("GET", "/capabilities", nil, http.StatusOK))
	for _, want := range []string{"saved-words", "bookmarks", "reading-progress"} {
		found := false
		for _, f := range caps.Features {
			found = found || f == want
		}
		if !found {
			t.Errorf("capabilities do not advertise %s: %v", want, caps.Features)
		}
	}
	if caps.APIRevision < 27 {
		t.Errorf("api revision %d did not rise for the new routes", caps.APIRevision)
	}

	book := idOf(t, owner.mustDo("POST", "/books", map[string]any{"title": "Dune", "author": "Herbert"}, 201).Body.Bytes())
	theirs := idOf(t, other.mustDo("POST", "/books", map[string]any{"title": "Emma", "author": "Austen"}, 201).Body.Bytes())

	// ---- saved words ----
	type words struct {
		Words []savedWord `json:"saved_words"`
	}
	list := func(c *testClient, q string) []savedWord {
		return decode[words](t, c.mustDo("GET", "/saved-words"+q, nil, http.StatusOK)).Words
	}
	entry := `{"pos":"noun","gloss":"a long walk"}`
	a := decode[savedWord](t, owner.mustDo("POST", "/saved-words",
		map[string]any{"language": "en", "word": "Peregrination", "entry": entry, "work_id": book}, http.StatusCreated))
	if a.Language != "en" || a.Word != "Peregrination" || a.Entry != entry || a.WorkID == nil || *a.WorkID != book || a.Note != "" {
		t.Fatalf("created = %+v", a)
	}
	// The same word in another case is the same row, the note it is sent with is kept, and the entry it omits is not lost.
	again := decode[savedWord](t, owner.mustDo("POST", "/saved-words",
		map[string]any{"language": "en", "word": "peregrination", "note": "from chapter two"}, http.StatusOK))
	if again.ID != a.ID || again.Note != "from chapter two" || again.Entry != entry || again.Word != "Peregrination" {
		t.Fatalf("upsert = %+v after %+v", again, a)
	}
	// The same word in another language is another row.
	b := decode[savedWord](t, owner.mustDo("POST", "/saved-words",
		map[string]any{"language": "fr", "word": "peregrination"}, http.StatusCreated))
	if b.ID == a.ID {
		t.Fatal("two languages share a row")
	}
	if got := list(owner, ""); len(got) != 2 || got[0].ID != b.ID || got[1].ID != a.ID {
		t.Fatalf("list is not newest first: %+v", got)
	}
	if got := list(owner, "?language=en"); len(got) != 1 || got[0].ID != a.ID {
		t.Fatalf("language filter: %+v", got)
	}
	patched := decode[savedWord](t, owner.mustDo("PATCH", "/saved-words/"+itoa(a.ID), map[string]any{"note": "wander"}, http.StatusOK))
	if patched.Note != "wander" || patched.Word != "Peregrination" {
		t.Fatalf("patched = %+v", patched)
	}
	for name, body := range map[string]map[string]any{
		"no word":        {"language": "en"},
		"no language":    {"word": "x"},
		"long language":  {"language": strings.Repeat("e", 17), "word": "x"},
		"long word":      {"language": "en", "word": strings.Repeat("w", 201)},
		"long note":      {"language": "en", "word": "x", "note": strings.Repeat("n", 2001)},
		"entry not json": {"language": "en", "word": "x", "entry": "not json"},
		"huge entry":     {"language": "en", "word": "x", "entry": `"` + strings.Repeat("e", 64<<10) + `"`},
		"foreign work":   {"language": "en", "word": "x", "work_id": theirs},
	} {
		if rec := owner.do("POST", "/saved-words", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400: %s", name, rec.Code, rec.Body)
		}
	}
	owner.mustDo("PATCH", "/saved-words/"+itoa(a.ID), map[string]any{}, http.StatusBadRequest)

	// ---- bookmarks ----
	type marks struct {
		Marks []bookmark `json:"bookmarks"`
	}
	m1 := decode[bookmark](t, owner.mustDo("POST", "/bookmarks", map[string]any{
		"work_id": book, "location": "epubcfi(/6/8!/4/2)", "excerpt": "In the week before", "chapter": "Book One", "fraction": 0.4}, http.StatusCreated))
	if m1.WorkID != book || m1.Fraction != 0.4 || m1.Chapter != "Book One" || m1.Label != "" || m1.Pin != "" {
		t.Fatalf("bookmark = %+v", m1)
	}
	m2 := decode[bookmark](t, owner.mustDo("POST", "/bookmarks", map[string]any{
		"work_id": book, "location": "epubcfi(/6/2!/4/2)", "fraction": 0.1}, http.StatusCreated))
	// The same location again is the same bookmark, and a field it leaves out is kept.
	m1b := decode[bookmark](t, owner.mustDo("POST", "/bookmarks", map[string]any{
		"work_id": book, "location": "epubcfi(/6/8!/4/2)", "label": "the spice"}, http.StatusOK))
	if m1b.ID != m1.ID || m1b.Label != "the spice" || m1b.Excerpt != "In the week before" || m1b.Fraction != 0.4 {
		t.Fatalf("bookmark upsert = %+v", m1b)
	}
	got := decode[marks](t, owner.mustDo("GET", "/bookmarks?work_id="+itoa(book), nil, http.StatusOK)).Marks
	if len(got) != 2 || got[0].ID != m2.ID || got[1].ID != m1.ID {
		t.Fatalf("bookmarks are not in reading order: %+v", got)
	}
	pinned := decode[bookmark](t, owner.mustDo("PATCH", "/bookmarks/"+itoa(m1.ID), map[string]any{"pin": "star"}, http.StatusOK))
	if pinned.Pin != "star" || pinned.Label != "the spice" {
		t.Fatalf("pinned = %+v", pinned)
	}
	for name, body := range map[string]map[string]any{
		"no work":       {"location": "x"},
		"no location":   {"work_id": book},
		"foreign work":  {"work_id": theirs, "location": "x"},
		"fraction":      {"work_id": book, "location": "x", "fraction": 1.5},
		"long location": {"work_id": book, "location": strings.Repeat("l", 513)},
		"long pin":      {"work_id": book, "location": "x", "pin": strings.Repeat("p", 33)},
		"long excerpt":  {"work_id": book, "location": "x", "excerpt": strings.Repeat("e", 301)},
	} {
		if rec := owner.do("POST", "/bookmarks", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400: %s", name, rec.Code, rec.Body)
		}
	}

	// ---- reading progress ----
	type placed = readingProgress
	put := func(c *testClient, work int64, body map[string]any) placed {
		return decode[placed](t, c.mustDo("PUT", "/reading-progress/"+itoa(work), body, http.StatusOK))
	}
	owner.mustDo("GET", "/reading-progress/"+itoa(book)+"?format=epub", nil, http.StatusNotFound)
	first := put(owner, book, map[string]any{"format": "epub", "location": "cfi-a", "fraction": 0.2, "device": "phone", "updated_at": "2026-12-01T10:00:00Z"})
	if first.Format != "EPUB" || first.Location != "cfi-a" || first.Device != "phone" {
		t.Fatalf("first = %+v", first)
	}
	// An older stamp loses and the winner is what comes back.
	lost := put(owner, book, map[string]any{"format": "EPUB", "location": "cfi-old", "fraction": 0.1, "device": "kobo", "updated_at": "2026-12-01T09:00:00Z"})
	if lost.Location != "cfi-a" || lost.Device != "phone" {
		t.Fatalf("an older place won: %+v", lost)
	}
	won := put(owner, book, map[string]any{"format": "epub", "location": "cfi-b", "fraction": 0.5, "device": "kobo", "updated_at": "2026-12-01T11:00:00Z"})
	if won.Location != "cfi-b" || won.Device != "kobo" || won.Fraction != 0.5 {
		t.Fatalf("a newer place lost: %+v", won)
	}
	put(owner, book, map[string]any{"format": "pdf", "location": "17", "fraction": 0.9, "device": "phone", "updated_at": "2026-12-01T12:00:00Z"})
	if p := decode[placed](t, owner.mustDo("GET", "/reading-progress/"+itoa(book)+"?format=epub", nil, 200)); p.Location != "cfi-b" {
		t.Fatalf("epub place = %+v", p)
	}
	if p := decode[placed](t, owner.mustDo("GET", "/reading-progress/"+itoa(book), nil, 200)); p.Format != "PDF" || p.Location != "17" {
		t.Fatalf("latest of any format = %+v", p)
	}
	// No stamp: the server's own clock, which is later than 2026-12-01.
	if p := put(owner, book, map[string]any{"format": "epub", "location": "cfi-now", "fraction": 0.6, "device": "web"}); p.Location != "cfi-now" {
		t.Fatalf("an unstamped write lost to an old one: %+v", p)
	}
	for name, body := range map[string]map[string]any{
		"no format":   {"location": "x"},
		"bad format":  {"format": "e pub", "location": "x"},
		"fraction":    {"format": "epub", "location": "x", "fraction": -1},
		"bad stamp":   {"format": "epub", "location": "x", "updated_at": "yesterday"},
		"long device": {"format": "epub", "location": "x", "device": strings.Repeat("d", 65)},
		"long place":  {"format": "epub", "location": strings.Repeat("l", 513)},
	} {
		if rec := owner.do("PUT", "/reading-progress/"+itoa(book), body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400: %s", name, rec.Code, rec.Body)
		}
	}

	// ---- a second reader sees none of it: 404, never 403 ----
	if n := len(list(other, "")); n != 0 {
		t.Fatalf("a second reader lists %d of the first's words", n)
	}
	if n := len(decode[marks](t, other.mustDo("GET", "/bookmarks", nil, 200)).Marks); n != 0 {
		t.Fatalf("a second reader lists %d of the first's bookmarks", n)
	}
	if n := len(decode[marks](t, other.mustDo("GET", "/bookmarks?work_id="+itoa(book), nil, 200)).Marks); n != 0 {
		t.Fatalf("a second reader lists the first's bookmarks by work: %d", n)
	}
	other.mustDo("PATCH", "/saved-words/"+itoa(a.ID), map[string]any{"note": "mine now"}, http.StatusNotFound)
	other.mustDo("DELETE", "/saved-words/"+itoa(a.ID), nil, http.StatusNotFound)
	other.mustDo("PATCH", "/bookmarks/"+itoa(m1.ID), map[string]any{"label": "mine now"}, http.StatusNotFound)
	other.mustDo("DELETE", "/bookmarks/"+itoa(m1.ID), nil, http.StatusNotFound)
	other.mustDo("GET", "/reading-progress/"+itoa(book)+"?format=epub", nil, http.StatusNotFound)
	other.mustDo("PUT", "/reading-progress/"+itoa(book), map[string]any{"format": "epub", "location": "stolen"}, http.StatusNotFound)
	// Their own same-worded save is their own row and touches the first reader's not at all.
	mine := decode[savedWord](t, other.mustDo("POST", "/saved-words", map[string]any{"language": "en", "word": "peregrination", "note": "second's"}, http.StatusCreated))
	if mine.ID == a.ID {
		t.Fatal("two readers share a saved word")
	}
	if got := list(owner, "?language=en"); got[0].Note != "wander" {
		t.Fatalf("a second reader's save changed the first's: %+v", got)
	}
	if p := decode[placed](t, owner.mustDo("GET", "/reading-progress/"+itoa(book)+"?format=epub", nil, 200)); p.Location != "cfi-now" {
		t.Fatalf("a second reader's put changed the first's place: %+v", p)
	}

	// ---- a backup carries all three ----
	backupNow(owner)
	owner.mustDo("DELETE", "/saved-words/"+itoa(b.ID), nil, http.StatusNoContent)
	owner.mustDo("DELETE", "/bookmarks/"+itoa(m2.ID), nil, http.StatusNoContent)
	owner.mustDo("DELETE", "/saved-words/"+itoa(b.ID), nil, http.StatusNotFound)
	owner.mustDo("DELETE", "/bookmarks/"+itoa(m2.ID), nil, http.StatusNotFound)
	if n := len(list(owner, "")); n != 1 {
		t.Fatalf("after the delete %d words, want 1", n)
	}
	safetyBackup(t, owner)
	owner.mustDo("POST", "/admin/restore", map[string]any{"password": testPw}, http.StatusOK)
	fresh := &testClient{t: t, h: h}
	rec := fresh.do("POST", "/auth/login", map[string]string{"username": "alice", "password": "supersecret"})
	if rec.Code != 200 {
		t.Fatalf("login after restore: %d %s", rec.Code, rec.Body)
	}
	fresh.cookie = cookieOf(t, rec)
	if got := list(fresh, ""); len(got) != 2 || got[1].Entry != entry || got[1].Note != "wander" {
		t.Fatalf("saved words after the restore: %+v", got)
	}
	if got := decode[marks](t, fresh.mustDo("GET", "/bookmarks", nil, 200)).Marks; len(got) != 2 || got[1].Label != "the spice" || got[1].Pin != "star" {
		t.Fatalf("bookmarks after the restore: %+v", got)
	}
	if p := decode[placed](t, fresh.mustDo("GET", "/reading-progress/"+itoa(book)+"?format=pdf", nil, 200)); p.Location != "17" || p.Fraction != 0.9 {
		t.Fatalf("place after the restore: %+v", p)
	}

	// ---- deleting a work takes its bookmarks and place, and keeps the words ----
	fresh.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK)
	if n := len(decode[marks](t, fresh.mustDo("GET", "/bookmarks", nil, 200)).Marks); n != 0 {
		t.Fatalf("a deleted work left %d bookmarks", n)
	}
	fresh.mustDo("GET", "/reading-progress/"+itoa(book), nil, http.StatusNotFound)
	if got := list(fresh, ""); len(got) != 2 {
		t.Fatalf("a deleted work took the saved words: %+v", got)
	}
}

func TestADeletedAccountComesBackWithItsSavedWordsBookmarksAndPlace(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	admin := signupAdmin(t, h)
	bob := addUser(t, h, admin, "bob")
	book := idOf(t, bob.mustDo("POST", "/books", map[string]any{"title": "Dune", "author": "Herbert"}, 201).Body.Bytes())
	bob.mustDo("POST", "/saved-words", map[string]any{"language": "en", "word": "ornithopter", "note": "flies", "work_id": book}, http.StatusCreated)
	bob.mustDo("POST", "/bookmarks", map[string]any{"work_id": book, "location": "cfi-1", "label": "mark"}, http.StatusCreated)
	bob.mustDo("PUT", "/reading-progress/"+itoa(book), map[string]any{"format": "epub", "location": "cfi-9", "fraction": 0.3, "device": "phone"}, http.StatusOK)

	var bobID int64
	if err := srv.Store.DB.QueryRow(`SELECT id FROM users WHERE username = 'bob'`).Scan(&bobID); err != nil {
		t.Fatal(err)
	}
	admin.mustDo("DELETE", "/admin/users/"+itoa(bobID), nil, http.StatusOK)
	bin := binOf(t, admin).Trash
	if len(bin) != 1 {
		t.Fatalf("admin's bin: %+v", bin)
	}
	restore(t, admin, bin[0].ID, http.StatusOK)

	again := &testClient{t: t, h: h}
	rec := again.do("POST", "/auth/login", map[string]string{"username": "bob", "password": "supersecret"})
	if rec.Code != 200 {
		t.Fatalf("bob cannot log in after the restore: %d %s", rec.Code, rec.Body)
	}
	again.cookie = cookieOf(t, rec)
	w := decode[struct {
		Words []savedWord `json:"saved_words"`
	}](t, again.mustDo("GET", "/saved-words", nil, 200)).Words
	if len(w) != 1 || w[0].Word != "ornithopter" || w[0].Note != "flies" || w[0].WorkID == nil || *w[0].WorkID != book {
		t.Fatalf("saved words came back as %+v", w)
	}
	m := decode[struct {
		Marks []bookmark `json:"bookmarks"`
	}](t, again.mustDo("GET", "/bookmarks?work_id="+itoa(book), nil, 200)).Marks
	if len(m) != 1 || m[0].Label != "mark" {
		t.Fatalf("bookmarks came back as %+v", m)
	}
	if p := decode[readingProgress](t, again.mustDo("GET", "/reading-progress/"+itoa(book)+"?format=EPUB", nil, 200)); p.Location != "cfi-9" || p.Device != "phone" {
		t.Fatalf("place came back as %+v", p)
	}
}
