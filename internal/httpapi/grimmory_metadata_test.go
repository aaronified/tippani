package httpapi

// A BOOK'S DETAILS GO TO GRIMMORY, AND THE ONES IT CANNOT HOLD ARE MARKED (ADR-0978), as a reader meets it: they edit a book,
// switch sending details on, and the next sync sends them; what Grimmory cannot keep is kept by Tippani and named on the book.
//
// WHAT IT KNOWS, declared because a test here may not know the code: the addresses under /integrations/grimmory and /books, the
// JSON fields they carry (the book's own fields and `grimmory_limited`), the sync job's result, and grimmoryfake, a Grimmory in
// memory whose metadata route refuses what Grimmory's database would (the sizes of its columns, the range of its dates) and
// answers as the real route does. It reads the fake's writes to ask "what was sent" and the fake's book to ask "what does
// Grimmory hold", because those are the two things a reader cannot see from Tippani. The field names of a metadata write
// (publishedDate, seriesName, ...) are Grimmory's own.
//
// THE FAKE IS NOT GRIMMORY. Whether a real MariaDB refuses a date before 1000-01-01, and whether a real Grimmory answers a
// metadata write with the object this fake sends, are unverified (the ADR says so).

import (
	"net/http"
	"strings"
	"testing"

	"tippani/internal/grimmory/grimmoryfake"
)

type limitOut struct {
	Field string `json:"field"`
	Why   string `json:"why"`
}

type detailOut struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Publisher       string     `json:"publisher"`
	Description     string     `json:"description"`
	PublishedYear   int        `json:"published_year"`
	PublishedCirca  bool       `json:"published_circa"`
	Series          string     `json:"series"`
	GrimmoryLimited []limitOut `json:"grimmory_limited"`
}

// edited is the book as the reader sees it, with the reader's edit made through the form's own route (PUT /books/{id}).
func (w *grimWorld) editBook(id int64, edit func(m map[string]any)) {
	w.t.Helper()
	m := decode[map[string]any](w.t, w.c.mustDo("GET", "/books/"+itoa(id), nil, http.StatusOK))
	edit(m)
	w.c.mustDo("PUT", "/books/"+itoa(id), m, http.StatusOK)
}

func (w *grimWorld) detail(id int64) detailOut {
	w.t.Helper()
	return decode[detailOut](w.t, w.c.mustDo("GET", "/books/"+itoa(id), nil, http.StatusOK))
}

// listed is the same book as the list row (and so the sync feed) carries it.
func (w *grimWorld) listed(id int64) []limitOut {
	w.t.Helper()
	list := decode[struct {
		Books []struct {
			ID              int64      `json:"id"`
			GrimmoryLimited []limitOut `json:"grimmory_limited"`
		} `json:"books"`
	}](w.t, w.c.mustDo("GET", "/books", nil, http.StatusOK))
	for _, b := range list.Books {
		if b.ID == id {
			if b.GrimmoryLimited == nil {
				w.t.Fatalf("book %d: grimmory_limited is null on the list row, want an array", id)
			}
			return b.GrimmoryLimited
		}
	}
	w.t.Fatalf("book %d is not on the list", id)
	return nil
}

// holds is what the fake Grimmory holds of a book now.
func (w *grimWorld) holds(id int) grimmoryfake.Book {
	var got grimmoryfake.Book
	w.fk.Set(id, func(b *grimmoryfake.Book) { got = *b })
	return got
}

// metadataWrites are the metadata writes the fake took, in order.
func (w *grimWorld) metadataWrites() []grimmoryfake.Write {
	w.fk.Mu.Lock()
	defer w.fk.Mu.Unlock()
	var out []grimmoryfake.Write
	for _, x := range w.fk.Writes {
		if strings.HasSuffix(x.Path, "/metadata") {
			out = append(out, x)
		}
	}
	return out
}

func (w *grimWorld) idOf(title string) int64 {
	w.t.Helper()
	b, ok := w.books()[title]
	if !ok {
		w.t.Fatalf("no book called %q", title)
	}
	return b.ID
}

func wantLimit(t *testing.T, what string, got []limitOut, want ...limitOut) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: grimmory_limited = %+v, want %+v", what, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: grimmory_limited = %+v, want %+v", what, got, want)
		}
	}
}

func (w *grimWorld) republic() *grimmoryfake.Book {
	return w.fk.Add(grimmoryfake.Book{ID: 40, Title: "The Republic", Authors: []string{"Plato"}, ISBN13: "9780141442433", PageCount: 416,
		Publisher: "Penguin", Primary: &grimmoryfake.File{BookType: "EPUB", Extension: "epub", FileName: "republic.epub"}})
}

func TestNothingIsSentToGrimmoryWhileSendingDetailsIsOff(t *testing.T) {
	w := newGrimWorld(t)
	w.republic()
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.editBook(id, func(m map[string]any) { m["published_year"] = -380; m["subtitle"] = "On Justice" })
	w.sync()
	if got := decode[struct {
		PushMetadata bool `json:"push_metadata"`
	}](t, w.c.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK)); got.PushMetadata {
		t.Fatalf("sending details is on by default")
	}
	if n := len(w.metadataWrites()); n != 0 {
		t.Fatalf("%d metadata writes reached Grimmory with sending details off: %+v", n, w.metadataWrites())
	}
	if got := w.holds(40); got.PublishedDate != "" || got.Subtitle != "" {
		t.Fatalf("Grimmory was changed with sending off: %+v", got)
	}
}

// THE OWNER'S CASE: a book from the 4th century BCE, which Grimmory's date cannot say.
func TestABCEYearIsSentAsTheEarliestDateGrimmoryTakesAndTippaniKeepsTheTrueYear(t *testing.T) {
	w := newGrimWorld(t)
	w.republic()
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.editBook(id, func(m map[string]any) { m["published_year"] = -380; m["published_circa"] = true })
	w.patch(map[string]any{"push_metadata": true})
	if n := len(w.metadataWrites()); n != 0 {
		t.Fatalf("turning sending on wrote to Grimmory")
	}
	job := w.sync()
	writes := w.metadataWrites()
	if len(writes) != 1 {
		t.Fatalf("%d metadata writes, want 1: %+v", len(writes), writes)
	}
	// Only the changed field travels, under the replace mode that leaves the rest of the book alone.
	if len(writes[0].Body) != 1 || writes[0].Body["publishedDate"] != "1000-01-01" {
		t.Fatalf("the write carried %+v, want only publishedDate 1000-01-01", writes[0].Body)
	}
	if !strings.Contains(writes[0].Query, "replaceMode=REPLACE_WHEN_PROVIDED") || !strings.Contains(writes[0].Query, "mergeCategories=false") {
		t.Fatalf("the write's query was %q: the default mode would blank every field the body leaves out", writes[0].Query)
	}
	got := w.holds(40)
	if got.PublishedDate != "1000-01-01" {
		t.Fatalf("Grimmory holds the date %q, want 1000-01-01", got.PublishedDate)
	}
	if got.Title != "The Republic" || got.ISBN13 != "9780141442433" || got.PageCount != 416 || got.Publisher != "Penguin" {
		t.Fatalf("the rest of the book changed in Grimmory: %+v", got)
	}
	if job.Counts["meta_sent"] != 1.0 || job.Counts["meta_limited"] != 1.0 {
		t.Fatalf("counts %+v", job.Counts)
	}
	d := w.detail(id)
	if d.PublishedYear != -380 || !d.PublishedCirca {
		t.Fatalf("Tippani's year is %d (circa %v), want -380 and circa", d.PublishedYear, d.PublishedCirca)
	}
	wantLimit(t, "detail", d.GrimmoryLimited, limitOut{"published_year", "range"})
	wantLimit(t, "list row", w.listed(id), limitOut{"published_year", "range"})

	// A later sync pulls Grimmory's book again. It holds exactly what was sent, so the true year stays, the marker stays, and
	// nothing is sent a second time.
	w.sync()
	w.sync()
	d = w.detail(id)
	if d.PublishedYear != -380 || !d.PublishedCirca {
		t.Fatalf("a later pull replaced the true year: %d (circa %v)", d.PublishedYear, d.PublishedCirca)
	}
	wantLimit(t, "after pulls", d.GrimmoryLimited, limitOut{"published_year", "range"})
	if n := len(w.metadataWrites()); n != 1 {
		t.Fatalf("%d metadata writes after two more syncs, want still 1", n)
	}

	// An edit in Grimmory wins, and a date it can hold is no longer a limit.
	w.fk.Set(40, func(b *grimmoryfake.Book) { b.PublishedDate = "1850-03-04" })
	job = w.sync()
	d = w.detail(id)
	if d.PublishedYear != 1850 || d.PublishedCirca {
		t.Fatalf("Grimmory's edit did not win: year %d circa %v", d.PublishedYear, d.PublishedCirca)
	}
	wantLimit(t, "after Grimmory's edit", d.GrimmoryLimited)
	wantLimit(t, "list row after Grimmory's edit", w.listed(id))
	if job.Counts["meta_taken"] != 1.0 {
		t.Fatalf("counts %+v", job.Counts)
	}
	if n := len(w.metadataWrites()); n != 1 {
		t.Fatalf("Grimmory's edit was sent back: %d writes", n)
	}
}

func TestACircaYearIsHeldInGrimmoryAsAPlainYearAndMarked(t *testing.T) {
	w := newGrimWorld(t)
	w.republic()
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.patch(map[string]any{"push_metadata": true})
	w.editBook(id, func(m map[string]any) { m["published_year"] = 1923; m["published_circa"] = true })
	w.sync()
	if got := w.holds(40).PublishedDate; got != "1923-01-01" {
		t.Fatalf("Grimmory holds %q, want 1923-01-01", got)
	}
	wantLimit(t, "circa", w.detail(id).GrimmoryLimited, limitOut{"published_year", "circa"})
	// The reader makes it exact: the same date is a year Grimmory can hold, and the marker goes.
	w.editBook(id, func(m map[string]any) { m["published_circa"] = false })
	w.sync()
	wantLimit(t, "exact", w.detail(id).GrimmoryLimited)
	// A full date Grimmory already held for that year is not replaced by the first of January.
	w.fk.Set(40, func(b *grimmoryfake.Book) { b.PublishedDate = "1923-06-15" })
	w.sync()
	if got := w.holds(40).PublishedDate; got != "1923-06-15" {
		t.Fatalf("Grimmory's day was replaced: %q", got)
	}
}

func TestAnOverLongTitleIsCutForGrimmoryAndKeptWholeInTippani(t *testing.T) {
	w := newGrimWorld(t)
	w.republic()
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.patch(map[string]any{"push_metadata": true})
	long := strings.Repeat("Politeia ", 140) // 1260 characters: Grimmory's title column is 1000
	long = strings.TrimSpace(long)
	w.editBook(id, func(m map[string]any) { m["title"] = long })
	w.sync()
	got := w.holds(40).Title
	if n := len([]rune(got)); n == 0 || n > 1000 || !strings.HasPrefix(long, got) {
		t.Fatalf("Grimmory holds a title of %d characters: %.40q", n, got)
	}
	if d := w.detail(id); d.Title != long {
		t.Fatalf("Tippani's title was cut to %d characters", len([]rune(d.Title)))
	} else {
		wantLimit(t, "long title", d.GrimmoryLimited, limitOut{"title", "length"})
	}
	// Pulling it again leaves the whole title where it is, and sends nothing more.
	w.sync()
	if d := w.detail(id); d.Title != long {
		t.Fatalf("a later pull cut the title to %d characters", len([]rune(d.Title)))
	}
	if n := len(w.metadataWrites()); n != 1 {
		t.Fatalf("%d metadata writes, want 1", n)
	}
	// An edit made in Grimmory wins and clears the marker.
	w.fk.Set(40, func(b *grimmoryfake.Book) { b.Title = "Politeia" })
	w.sync()
	if d := w.detail(id); d.Title != "Politeia" || len(d.GrimmoryLimited) != 0 {
		t.Fatalf("after Grimmory's edit: %q, %+v", d.Title, d.GrimmoryLimited)
	}
}

func TestADetailGrimmoryHoldsFaithfullyIsSentAndNotMarkedAndAnEditThereWins(t *testing.T) {
	w := newGrimWorld(t)
	w.republic()
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.patch(map[string]any{"push_metadata": true})
	w.editBook(id, func(m map[string]any) {
		m["series"], m["series_index"] = "Dialogues", 7.5
		m["genres"] = []string{"Philosophy"}
		m["published_year"] = 1888
	})
	w.sync()
	got := w.holds(40)
	if got.SeriesName != "Dialogues" || got.SeriesNumber != 7.5 || got.PublishedDate != "1888-01-01" || len(got.Categories) != 1 || got.Categories[0] != "Philosophy" {
		t.Fatalf("Grimmory holds %+v", got)
	}
	wantLimit(t, "faithful", w.detail(id).GrimmoryLimited)
	if n := len(w.metadataWrites()); n != 1 {
		t.Fatalf("%d writes, want one for the whole book", n)
	}
	// Somebody edits the publisher and the series in Grimmory: both come onto the book.
	w.fk.Set(40, func(b *grimmoryfake.Book) { b.Publisher = "Oxford"; b.SeriesName = "Socratic dialogues" })
	w.sync()
	if d := w.detail(id); d.Publisher != "Oxford" || d.Series != "Socratic dialogues" {
		t.Fatalf("Grimmory's edits did not come: %+v", d)
	}
}

func TestAServerThatAnswersWithAShorterValueIsMarkedAndNotSentAgain(t *testing.T) {
	w := newGrimWorld(t)
	w.republic()
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.patch(map[string]any{"push_metadata": true})
	w.fk.TruncateTo = 20
	pub := "The Association of Greek Philosophical Publishers"
	w.editBook(id, func(m map[string]any) { m["publisher"] = pub })
	w.sync()
	if got := w.holds(40).Publisher; got != pub[:20] {
		t.Fatalf("the fake kept %q", got)
	}
	d := w.detail(id)
	if d.Publisher != pub {
		t.Fatalf("Tippani's publisher became %q", d.Publisher)
	}
	wantLimit(t, "server", d.GrimmoryLimited, limitOut{"publisher", "server"})
	w.sync()
	if n := len(w.metadataWrites()); n != 1 {
		t.Fatalf("%d writes, want 1", n)
	}
	if d := w.detail(id); d.Publisher != pub {
		t.Fatalf("a later pull replaced the publisher with %q", d.Publisher)
	}
}

func TestAFieldTheGrimmoryUserLockedIsNotWrittenTo(t *testing.T) {
	w := newGrimWorld(t)
	w.republic().Locked = map[string]bool{"published_date": true}
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.patch(map[string]any{"push_metadata": true})
	w.editBook(id, func(m map[string]any) { m["published_year"] = -380; m["subtitle"] = "On Justice" })
	w.sync()
	writes := w.metadataWrites()
	if len(writes) != 1 {
		t.Fatalf("%d writes: %+v", len(writes), writes)
	}
	if _, has := writes[0].Body["publishedDate"]; has {
		t.Fatalf("a locked date was sent: %+v", writes[0].Body)
	}
	if writes[0].Body["subtitle"] != "On Justice" {
		t.Fatalf("the unlocked subtitle was not sent: %+v", writes[0].Body)
	}
	wantLimit(t, "locked", w.detail(id).GrimmoryLimited)
}

func TestAWriteGrimmoryRefusesSwitchesSendingDetailsOffAndTheSyncStillSucceeds(t *testing.T) {
	w := newGrimWorld(t)
	w.republic()
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.patch(map[string]any{"push_metadata": true})
	w.fk.RefuseWrites = true
	w.editBook(id, func(m map[string]any) { m["subtitle"] = "On Justice" })
	w.sync()
	if got := decode[struct {
		PushMetadata bool   `json:"push_metadata"`
		LastMessage  string `json:"last_message"`
	}](t, w.c.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK)); got.PushMetadata || !strings.Contains(got.LastMessage, "did not take") {
		t.Fatalf("after a refusal: %+v", got)
	}
	if n := len(w.metadataWrites()); n != 1 {
		t.Fatalf("%d writes, want 1 (nothing is retried)", n)
	}
	wantLimit(t, "refused", w.detail(id).GrimmoryLimited)
}
