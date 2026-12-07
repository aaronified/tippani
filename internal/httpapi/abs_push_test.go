package httpapi

// AN EDIT GOES BACK TO AUDIOBOOKSHELF (ADR-0949), as a reader sees it: change a linked book here and its item there
// carries the change, only the change, and a cover put in here is the cover there.
//
// WHAT IT KNOWS, declared because a test here may not know the code: the book routes (PUT /books/{id}, the cover
// upload), the JSON fields they take, and absfake's record of what Audiobookshelf was sent (Media, CoverUploads).

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"

	"tippani/internal/abs/absfake"
)

// edit saves the book as the form does: the whole record back, with [change] applied.
func (w *absWorld) edit(id int64, change map[string]any) {
	w.t.Helper()
	rec := decode[map[string]any](w.t, w.c.mustDo("GET", "/books/"+itoa(id), nil, http.StatusOK))
	for k, v := range change {
		rec[k] = v
	}
	w.c.mustDo("PUT", "/books/"+itoa(id), rec, http.StatusOK)
}

func TestAnEditToALinkedBookReachesAudiobookshelfAndOnlyWhatChanged(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	id := w.books()["Sapiens"].ID

	w.edit(id, map[string]any{"publisher": "Harper Audio", "description": "Humankind, briefly."})
	if len(w.fk.Media) != 1 {
		t.Fatalf("what Audiobookshelf was sent: %v", w.fk.Media)
	}
	got := w.fk.Media[0]
	if got["_item"] != "li-1" || got["publisher"] != "Harper Audio" || got["description"] != "Humankind, briefly." {
		t.Fatalf("the changed fields: %v", got)
	}
	for _, left := range []string{"title", "authors", "isbn", "genres", "series", "publishedYear"} {
		if _, sent := got[left]; sent {
			t.Fatalf("%s was sent though it did not change: %v", left, got)
		}
	}

	// Saving again with nothing changed sends nothing.
	w.edit(id, map[string]any{})
	if len(w.fk.Media) != 1 {
		t.Fatalf("a save that changed nothing was sent: %v", w.fk.Media)
	}

	w.edit(id, map[string]any{"series": "Human Cycle", "series_index": 2.0})
	last := w.fk.Media[len(w.fk.Media)-1]
	series, _ := last["series"].([]any)
	if len(series) != 1 || series[0].(map[string]any)["name"] != "Human Cycle" || series[0].(map[string]any)["sequence"] != "2" {
		t.Fatalf("series: %v", last)
	}
}

func TestACoverIPutInGoesToAudiobookshelf(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	id := w.books()["Sapiens"].ID

	png := absfake.Image(99)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, _ := mw.CreateFormFile("file", "cover.png")
	_, _ = part.Write(png)
	_ = mw.Close()
	rec := w.c.doRaw("POST", "/books/"+itoa(id)+"/cover", &buf, mw.FormDataContentType())
	if rec.Code != http.StatusOK {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
	}
	if !bytes.Equal(w.fk.CoverUploads["li-1"], png) {
		t.Fatalf("Audiobookshelf's cover is not the one uploaded (%d bytes held)", len(w.fk.CoverUploads["li-1"]))
	}
}

func TestABookWithNoAudiobookIsNotSentAnywhere(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	mine := decode[struct {
		ID int64 `json:"id"`
	}](t, w.c.mustDo("POST", "/books", map[string]any{"title": "Mine Alone", "author": "Me"}, http.StatusCreated))
	w.edit(mine.ID, map[string]any{"publisher": "Nobody"})
	if len(w.fk.Media) != 0 {
		t.Fatalf("a book with no audiobook was sent: %v", w.fk.Media)
	}
}

func TestAnAudiobookshelfThatRefusesTheWriteNeverFailsMySave(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	id := w.books()["Sapiens"].ID
	w.fk.Mu.Lock()
	w.fk.Forbid = true
	w.fk.Mu.Unlock()

	w.edit(id, map[string]any{"publisher": "Kept Here"})
	if got := w.books()["Sapiens"].Publisher; got != "Kept Here" {
		t.Fatalf("the edit was not kept here: %q", got)
	}
}
