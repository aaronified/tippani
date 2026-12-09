package httpapi

// THE GRIMMORY DATABASE READ PATH, as a reader sees it (ADR-0964): a sync reads books, reading state and annotations from
// Grimmory's own database when one is set up and can be used, writes through the API only, and falls back to the API, in
// plain words, when the database cannot be reached, is not laid out the way gdb knows, has no such user, or gives out partway.
//
// The database is a fake behind the same interface the real one has (grimDBSource); internal/grimmory/gdb tests the queries
// themselves against SQLite, and they were run by hand against the owner's MariaDB 11.4 (ADR-0964). What these cases prove is
// what the sync does with whichever answers.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"tippani/internal/grimmory"
	"tippani/internal/grimmory/gdb"
)

// fakeGrimDB is a Grimmory database behind the interface the sync reads through.
type fakeGrimDB struct {
	books       []grimmory.Book
	annotations map[string][]grimmory.Annotation
	annErr      error
	asked       []string
	annAsked    int
}

func (f *fakeGrimDB) Books(ctx context.Context, page, size int) (grimmory.BookPage, error) {
	f.asked = append(f.asked, "books")
	if page > 0 {
		return grimmory.BookPage{Last: true}, nil
	}
	return grimmory.BookPage{Books: f.books, Total: len(f.books), Last: true}, nil
}

func (f *fakeGrimDB) Annotations(ctx context.Context, id string) ([]grimmory.Annotation, error) {
	f.annAsked++
	if f.annErr != nil {
		return nil, f.annErr
	}
	return f.annotations[id], nil
}

func (f *fakeGrimDB) Info() gdb.Info { return gdb.Info{Schema: 148, UserID: 1} }

// useDB makes the server read this database for every reader.
func (w *grimWorld) useDB(db *fakeGrimDB) {
	w.srv.grimDBFor = func(ctx context.Context, c *grimConn) (grimDBSource, func(), error) { return db, func() {}, nil }
}

// duneAndSapiensInTheDatabase is the two books the fake Grimmory API holds, as the database would give them, with Dune
// finished there (the API fake says it is being read, so a shelf that says finished came from the database).
func duneAndSapiensInTheDatabase() *fakeGrimDB {
	return &fakeGrimDB{
		books: []grimmory.Book{
			{ID: "11", LibraryID: "1", Title: "Dune", Authors: []string{"Frank Herbert"}, Year: 1965, ISBN: "9780441013593", Language: "en", HasMeta: true,
				Publisher: "Chilton", Pages: 412, Series: "Dune", SeriesIndex: 1, Genres: []string{"Science fiction"}, ReadStatus: "READ",
				Files: []grimmory.File{{Format: "epub", Extension: "epub"}, {Format: "audiobook", Extension: "m4b"}}},
			{ID: "12", LibraryID: "1", Title: "Sapiens", Authors: []string{"Yuval Noah Harari"}, Year: 2015, ISBN: "9780062316097", HasMeta: true,
				Files: []grimmory.File{{Format: "pdf", Extension: "pdf"}}},
		},
		annotations: map[string][]grimmory.Annotation{
			"11": {
				{ID: "7", BookID: "11", Text: annFirst, Color: "#FFEB3B", Style: "highlight", ChapterTitle: "Book One", CFI: "epubcfi(/6/4)"},
				{ID: gdb.NotePrefix + "7", BookID: "11", Text: annSecond, Note: "the litany", Color: "#4CAF50", ChapterTitle: "Book One"},
			},
		},
	}
}

func TestGrimmoryDBAReadersSyncReadsTheDatabaseAndTheAPIIsNotAskedForTheBooksOrTheirNotes(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	db := duneAndSapiensInTheDatabase()
	w.useDB(db)
	w.connect()
	job := w.sync()

	books := w.books()
	if len(books) != 2 || books["Dune"].Title == "" || books["Sapiens"].Title == "" {
		t.Fatalf("books after a database sync: %v", books)
	}
	// Dune is finished in the database and being read in the API fake: the shelf says which one was read.
	if st := books["Dune"].Status; st != "completed" {
		t.Fatalf("Dune's status is %q; the database says READ, so the shelf should say completed", st)
	}
	if n := w.fk.CallsTo("GET /api/v1/books/page"); n != 0 {
		t.Fatalf("the books were asked of the API %d times although the database answered", n)
	}
	if n := w.fk.CallsTo("GET /api/v1/annotations"); n != 0 {
		t.Fatalf("annotations were asked of the API %d times although the database answered", n)
	}
	if len(db.asked) == 0 || db.annAsked == 0 {
		t.Fatalf("the database was not asked: books %v, annotations %d", db.asked, db.annAsked)
	}
	// What the sync says, and what the job's result says.
	if msg := w.status().LastMessage; !strings.Contains(msg, "read from Grimmory's database") {
		t.Fatalf("the sync's words do not say where it read: %q", msg)
	}
	// The file types from the database reach the phone, as they do from the API.
	if f := books["Dune"].Formats; len(f) != 2 {
		t.Fatalf("Dune's file types: %+v", f)
	}
	// The annotations: the table's own id and the note table's prefixed id are two quotes, and a second sync stages nothing again.
	if job.Counts["annotations_staged"] != 2.0 {
		t.Fatalf("annotations staged: %v", job.Counts)
	}
	again := w.sync()
	if again.Counts["annotations_staged"] != 0.0 {
		t.Fatalf("a second sync staged again: %v", again.Counts)
	}
	if n := strings.Count(w.queue(), annSecond); n != 1 {
		t.Fatalf("the queue holds %q %d times, want once", annSecond, n)
	}
	// Nothing was written to Grimmory: reading the database is not a reason to send anything.
	if n := w.fk.WriteCount(); n != 0 {
		t.Fatalf("%d writes reached Grimmory", n)
	}
}

func TestGrimmoryDBWhatIsSentBackStillGoesThroughTheAPI(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	w.useDB(duneAndSapiensInTheDatabase())
	w.connect()
	w.sync()
	duneID := w.rows()["Dune"].ID
	w.rate(duneID, map[string]any{"book": 9})
	w.patch(map[string]any{"rating_scale": 10, "push": true})
	job := w.sync()
	if job.Counts["ratings_sent"] != 1.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	lw := w.fk.LastWrite()
	if lw.Method != "PUT" || lw.Path != "/api/v1/books/personal-rating" || lw.Body["rating"].(int) != 9 {
		t.Fatalf("the rating was not sent through Grimmory's API: %+v", lw)
	}
	if n := w.fk.CallsTo("GET /api/v1/books/page"); n != 0 {
		t.Fatalf("the books were asked of the API %d times", n)
	}
}

func TestGrimmoryDBADatabaseThatCannotBeUsedFallsBackToTheAPIInPlainWords(t *testing.T) {
	for _, c := range []struct {
		name string
		err  error
		say  string
	}{
		{"unreachable", &gdb.Error{Kind: gdb.Unavailable, Detail: "db.test:3306: the connection was refused"}, "the connection was refused"},
		{"another layout", &gdb.Error{Kind: gdb.SchemaMismatch, Detail: "missing user_book_progress.read_status"}, "user_book_progress.read_status"},
		{"no such user", &gdb.Error{Kind: gdb.NoSuchUser}, "no user by the name you connected with"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newGrimWorld(t)
			w.addDune()
			w.addSapiens()
			w.srv.grimDBFor = func(ctx context.Context, conn *grimConn) (grimDBSource, func(), error) { return nil, nil, c.err }
			w.connect()
			w.sync()
			if w.bookCount() != 2 {
				t.Fatalf("the API did not make the books: %d", w.bookCount())
			}
			if n := w.fk.CallsTo("GET /api/v1/books/page"); n == 0 {
				t.Fatal("the API was not asked for the books")
			}
			msg := w.status().LastMessage
			if !strings.Contains(msg, "read through Grimmory's API") || !strings.Contains(msg, c.say) {
				t.Fatalf("the sync's words do not say why: %q", msg)
			}
			// the reason never carries a secret
			if strings.Contains(msg, "password") {
				t.Fatalf("the message mentions a password: %q", msg)
			}
		})
	}
}

func TestGrimmoryDBADatabaseThatGivesOutPartwayLeavesTheRestToTheAPI(t *testing.T) {
	w := newGrimWorld(t)
	w.dunePlusAnnotations() // the API fake holds Dune's annotations
	db := duneAndSapiensInTheDatabase()
	db.annErr = &gdb.Error{Kind: gdb.Unavailable, Detail: "db.test:3306: it took too long to answer"}
	w.useDB(db)
	w.connect()
	job := w.sync()
	if job.Counts["annotations_staged"] != 2.0 {
		t.Fatalf("the API's annotations were not taken after the database gave out: %v", job.Counts)
	}
	if db.annAsked != 1 {
		t.Fatalf("the database was asked for annotations %d times; once it gives out it is not asked again in the run", db.annAsked)
	}
	msg := w.status().LastMessage
	if !strings.Contains(msg, "until it stopped answering") || !strings.Contains(msg, "took too long") {
		t.Fatalf("the sync's words: %q", msg)
	}
	// the next run tries the database again
	db.annErr = nil
	w.sync()
	if db.annAsked < 2 {
		t.Fatal("the database was not tried again at the next run")
	}
}

func TestGrimmoryDBAStoppedRunIsNotMistakenForADatabaseFailure(t *testing.T) {
	g := &grimReads{db: &fakeGrimDB{}, api: nil, logf: func(string, string, ...any) {}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.giveUp(ctx, errors.New("context canceled")) {
		t.Fatal("a cancelled run was taken for a database that stopped answering")
	}
	if g.failed != "" {
		t.Fatalf("failed = %q", g.failed)
	}
}

func TestGrimmoryDBNothingChangesWhereNoDatabaseIsSetUp(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	w.connect()
	w.sync()
	if msg := w.status().LastMessage; strings.Contains(msg, "database") {
		t.Fatalf("a server with no database mentions one: %q", msg)
	}
	if n := w.fk.CallsTo("GET /api/v1/books/page"); n == 0 {
		t.Fatal("the API was not used")
	}
	_ = http.StatusOK
}
