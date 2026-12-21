package httpapi

// A quote kept AFTER its work's file was attached is proposed a time or a place too (#58).
//
// WHAT THIS FILE KNOWS: PUT /sources to give a work its file, POST /dialogues and
// /annotations to keep a quote afterwards, the routes under /locators and their fields,
// and a line's stored time read from the database for the claim that accepting wrote it.

import "testing"

func TestALineKeptAfterTheSubtitleWasAttachedIsProposedItsTime(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	film := c.newScreen("V for Vendetta", "movie")
	c.newLine(film, "People should not be afraid of their governments.", nil)
	c.putSource(sourceFields("screen", film), "v.srt", []byte(filmSRT))
	// Kept the next evening, with the file long since attached and nobody pressing rescan.
	later := c.newLine(film, "Remember, remember the fifth of November.", nil)

	p, ok := c.proposalFor("dialogue", later)
	if !ok {
		t.Fatalf("a line kept after the file was attached has no proposed time: %+v", c.proposals().Proposals)
	}
	if p.Proposed != "00:03:00" || p.ProposedEnd != "00:03:03" || p.Bucket != "exact" {
		t.Fatalf("%+v", p)
	}
	res := decode[map[string]int](t, c.mustDo("POST", "/locators/accept", map[string]any{"bucket": "exact", "items": []locatorItem{itemOf(p)}}, 200))
	if res["applied"] != 1 {
		t.Fatalf("%+v", res)
	}
	if ts, end := srv.timeOf(t, later); ts != "00:03:00" || end != "00:03:03" {
		t.Fatalf("stored %q %q", ts, end)
	}
}

func TestAHighlightKeptAfterTheEbookWasAttachedIsProposedItsPlace(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	book := c.newBook("The Keeper")
	c.newHighlight(book, bookCh1[2])
	c.putSource(sourceFields("book", book), "k.epub", placeBook(t))
	later := c.newHighlight(book, bookCh2[0])

	p, ok := c.proposalFor("annotation", later)
	if !ok {
		t.Fatalf("a highlight kept after the ebook was attached has no proposed place: %+v", c.proposals().Proposals)
	}
	if want := percentBefore(bookParagraphs(), 4); p.Proposed != want || p.ProposedChapter != "Chapter Two" {
		t.Fatalf("proposed %q %q, want %q Chapter Two", p.Proposed, p.ProposedChapter, want)
	}
	// A quote no file holds is not an error and proposes nothing.
	c.newHighlight(book, "A sentence this book never printed anywhere at all.")
	for _, q := range c.proposals().Proposals {
		if q.Quote == "A sentence this book never printed anywhere at all." {
			t.Fatalf("proposed a place for a quote the file does not hold: %+v", q)
		}
	}
	if _, ok := c.proposalFor("annotation", later); !ok {
		t.Fatal("the placed highlight's proposal went away on the next load")
	}
}
