package httpapi

// GRIMMORY'S ANNOTATIONS INTO THE IMPORT QUEUE (ADR-0958), as a reader meets them: a sync stages a linked book's highlights and
// notes, a second sync stages nothing twice, an edit in Grimmory changes the quote while it waits, and an edit to a quote the
// reader already accepted changes nothing. A book with none, a route that is not there and a shape nobody can read do not fail
// the sync.
//
// WHAT IT KNOWS: the sync's address and the job's counts and log, the import queue's routes (GET /import/staged, POST
// /import/staged/approve) and the annotations list the approved quotes land in, and grimmoryfake. NOTHING HERE PROVES GRIMMORY
// SENDS WHAT THE FAKE DOES: the annotation shape is from the published reference and has not run against a real server.

import (
	"net/http"
	"strings"
	"testing"

	"tippani/internal/grimmory/grimmoryfake"
)

const (
	annFirst  = "A beginning is the very time for taking the most delicate care that the balances are correct."
	annSecond = "Fear is the mind-killer."
)

func (w *grimWorld) dunePlusAnnotations() {
	w.t.Helper()
	d := w.addDune()
	w.fk.Set(d.ID, func(b *grimmoryfake.Book) {
		b.Annotations = []grimmoryfake.Annotation{
			{ID: 1, Text: annFirst, Color: "#FFEB3B", Style: "highlight", ChapterTitle: "Book One", CFI: "epubcfi(/6/4!/4/2/1:0)", CreatedAt: "2026-12-01T10:20:30.123456"},
			{ID: 2, Text: "", Note: "", CFI: "epubcfi(/6/6!/4/8)", CreatedAt: "2026-12-01T10:21:00"}, // a place with nothing written
			{ID: 3, Text: annSecond, Note: "the litany", Color: "#4CAF50", Style: "underline", CreatedAt: "2026-12-02T08:00:00Z"},
		}
	})
	w.addSapiens() // none at all
}

func (w *grimWorld) queue() string {
	w.t.Helper()
	return w.c.mustDo("GET", "/import/staged", nil, http.StatusOK).Body.String()
}

func TestGrimmoryAnnotationsWaitInTheImportQueueOnceAndAnEditReachesAWaitingQuote(t *testing.T) {
	w := newGrimWorld(t)
	w.connect()
	w.dunePlusAnnotations()

	job := w.sync()
	if job.Counts["annotations_staged"] != 2.0 || job.Counts["annotations_skipped"] != 1.0 {
		t.Fatalf("first sync counts: %v, want 2 staged and the empty place left out", job.Counts)
	}
	q := w.queue()
	for _, want := range []string{annFirst, annSecond, "the litany", "Book One", `"grimmory"`} {
		if !strings.Contains(q, want) {
			t.Errorf("the queue does not show %q: %s", want, q)
		}
	}
	if !strings.Contains(w.status().LastMessage, "2 annotations waiting in the import queue") {
		t.Errorf("the sync's words do not say what was staged: %q", w.status().LastMessage)
	}

	// A second sync with nothing changed stages nothing, and the queue holds each passage once.
	again := w.sync()
	if again.Counts["annotations_staged"] != 0.0 || again.Counts["annotations_updated"] != 0.0 || again.Counts["annotations_skipped"] != 0.0 {
		t.Fatalf("second sync counts: %v, want nothing staged and nothing changed", again.Counts)
	}
	if n := strings.Count(w.queue(), annSecond); n != 1 {
		t.Fatalf("the queue holds %q %d times after a second sync, want once", annSecond, n)
	}

	// An edit in Grimmory reaches the quote while it still waits.
	w.fk.Set(11, func(b *grimmoryfake.Book) {
		b.Annotations[2].Text = annSecond + " Fear is the little-death."
		b.Annotations[2].UpdatedAt = "2026-12-03T09:00:00Z"
	})
	edit := w.sync()
	if edit.Counts["annotations_updated"] != 1.0 || edit.Counts["annotations_staged"] != 0.0 {
		t.Fatalf("an edit's counts: %v, want one waiting quote changed and none staged again", edit.Counts)
	}
	q = w.queue()
	if !strings.Contains(q, "little-death") || strings.Count(q, annSecond) != 1 {
		t.Fatalf("the waiting quote was not changed in place: %s", q)
	}

	// The reader accepts everything. A later edit in Grimmory does not touch the accepted quote and stages nothing.
	w.c.mustFollow("POST", "/import/staged/approve", map[string]any{"all": true}, http.StatusOK)
	if strings.Contains(w.queue(), annFirst) {
		t.Fatal("the queue still holds a quote that was approved")
	}
	w.fk.Set(11, func(b *grimmoryfake.Book) {
		b.Annotations[0].Text = annFirst + " (revised)"
		b.Annotations[0].UpdatedAt = "2026-12-04T09:00:00Z"
	})
	late := w.sync()
	if late.Counts["annotations_staged"] != 0.0 || late.Counts["annotations_updated"] != 0.0 || late.Counts["annotations_skipped"] != 1.0 {
		t.Fatalf("a late edit's counts: %v, want it left out, nothing staged or changed", late.Counts)
	}
	if strings.Contains(w.queue(), "(revised)") {
		t.Fatal("an edit to an accepted quote came back into the queue")
	}
	library := w.c.mustDo("GET", "/annotations", nil, http.StatusOK).Body.String()
	if !strings.Contains(library, annFirst) || strings.Contains(library, "(revised)") {
		t.Fatalf("the accepted quote was rewritten by Grimmory's edit: %s", library)
	}
	// And the same, synced again, is still nothing: the edit was remembered.
	if last := w.sync(); last.Counts["annotations_skipped"] != 0.0 {
		t.Fatalf("an edit already dealt with was counted again: %v", last.Counts)
	}
}

func TestGrimmoryAnnotationsAreReadOnlyAndTakeColoursToTheNearestOfSix(t *testing.T) {
	w := newGrimWorld(t)
	w.connect()
	w.dunePlusAnnotations()
	before := w.fk.WriteCount()
	w.sync()
	if got := w.fk.WriteCount(); got != before {
		t.Fatalf("pulling annotations wrote to Grimmory %d times", got-before)
	}
	for hex, want := range map[string]string{"#FFEB3B": "yellow", "#4CAF50": "green", "#2196F3": "blue", "#E91E63": "pink",
		"#FF9800": "orange", "#9C27B0": "purple", "9c27b0": "purple", "#f90": "orange", "": "", "nonsense": "", "#12345": ""} {
		if got := grimColor(hex); got != want {
			t.Errorf("grimColor(%q) = %q, want %q", hex, got, want)
		}
	}
	for in, want := range map[string]string{"2026-12-01T10:20:30.123456": "2026-12-01 10:20:30", "2026-12-02T08:00:00Z": "2026-12-02 08:00:00",
		"2026-12-02": "2026-12-02 00:00:00", "last week": "", "": ""} {
		if got := grimNotedAt(in); got != want {
			t.Errorf("grimNotedAt(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGrimmoryAnAnnotationsRouteThatIsMissingOrUnreadableDoesNotFailTheSync(t *testing.T) {
	w := newGrimWorld(t)
	w.connect()
	w.dunePlusAnnotations()

	w.fk.AnnotationsGone = true
	job := w.sync() // w.sync fails the test if the sync does not succeed
	if job.Counts["annotations_staged"] != 0.0 || job.Counts["annotations_failed"] != 0.0 || job.Counts["created"] != 2.0 {
		t.Fatalf("with no annotations route: %v, want the books made and nothing staged or failed", job.Counts)
	}
	w.fk.AnnotationsGone = false

	// A shape nobody can read is told in plain words, is counted, and stops nothing.
	w.fk.AnnotationsShape = "bad"
	bad := w.sync()
	if bad.Counts["annotations_failed"] != 2.0 || bad.Counts["annotations_staged"] != 0.0 {
		t.Fatalf("an unreadable shape: %v, want both books counted as failed and nothing staged", bad.Counts)
	}
	if !strings.Contains(strings.Join(logOf(t, w.c, bad.ID), "\n"), "annotations of") ||
		!strings.Contains(w.status().LastMessage, "annotations of 2 books could not be read") {
		t.Fatalf("the failure was not told in words: %q / %v", w.status().LastMessage, logOf(t, w.c, bad.ID))
	}

	// A wrapped list reads, and a null answer is a book with none.
	w.fk.AnnotationsShape = "wrapped"
	if ok := w.sync(); ok.Counts["annotations_staged"] != 2.0 {
		t.Fatalf("a wrapped list: %v, want the two staged", ok.Counts)
	}
	w.fk.AnnotationsShape = "null"
	if empty := w.sync(); empty.Counts["annotations_failed"] != 0.0 || empty.Counts["annotations_staged"] != 0.0 {
		t.Fatalf("a null answer: %v, want it read as no annotations", empty.Counts)
	}
}

func TestGrimmoryAnnotationsAreAskedForInTurnsWhenThereAreMoreBooksThanOneRunTakes(t *testing.T) {
	w := newGrimWorld(t)
	w.connect()
	for i := 0; i < grimAnnotationsPerRun+5; i++ {
		w.fk.Add(grimmoryfake.Book{ID: 1000 + i, Title: "Book " + itoa(int64(i)), Authors: []string{"A. Writer"}, Primary: grimEpub("b")})
	}
	unasked := func() int {
		var n int
		if err := w.srv.Store.DB.QueryRow(`SELECT COUNT(*) FROM grimmory_editions WHERE annotations_at = ''`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	w.sync()
	first := w.fk.CallsTo("GET /api/v1/annotations/book/")
	if first != grimAnnotationsPerRun || unasked() != 5 {
		t.Fatalf("a run asked for %d books and left %d unasked, want %d and 5", first, unasked(), grimAnnotationsPerRun)
	}
	// The five not yet asked for come first in the next run, so every book is reached.
	w.sync()
	if second := w.fk.CallsTo("GET /api/v1/annotations/book/") - first; second != grimAnnotationsPerRun || unasked() != 0 {
		t.Fatalf("the second run asked for %d books and left %d unasked, want %d and none", second, unasked(), grimAnnotationsPerRun)
	}
}

func TestGrimmoryAPlaceMarkedWithNothingIsCountedOnceAndStagedWhenItGainsWords(t *testing.T) {
	w := newGrimWorld(t)
	w.connect()
	d := w.addDune()
	w.fk.Set(d.ID, func(b *grimmoryfake.Book) {
		b.Annotations = []grimmoryfake.Annotation{{ID: 5, CFI: "epubcfi(/6/8!/4/2)", CreatedAt: "2026-12-01T10:00:00Z"}}
	})
	if first := w.sync(); first.Counts["annotations_skipped"] != 1.0 || first.Counts["annotations_staged"] != 0.0 {
		t.Fatalf("an empty place: %v, want it counted once and nothing staged", first.Counts)
	}
	if second := w.sync(); second.Counts["annotations_skipped"] != 0.0 {
		t.Fatalf("an empty place was counted again: %v", second.Counts)
	}
	w.fk.Set(d.ID, func(b *grimmoryfake.Book) {
		b.Annotations[0].Note = "come back to this"
		b.Annotations[0].UpdatedAt = "2026-12-02T10:00:00Z"
	})
	if third := w.sync(); third.Counts["annotations_staged"] != 1.0 {
		t.Fatalf("a place that gained a note: %v, want it staged now", third.Counts)
	}
	if !strings.Contains(w.queue(), "come back to this") {
		t.Fatal("the note is not in the queue")
	}
}
