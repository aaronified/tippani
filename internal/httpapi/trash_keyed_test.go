package httpapi

// Undo gives back what hangs off a quote or a work by its number rather than by a foreign key:
// the recall history, the dismissed cleanup findings, the passage around a quote and the files
// refused to a work. A delete clears all four by trigger.
//
// WHAT THIS KNOWS: the routes and answer fields a client uses. Declared exceptions:
//
//   - A highlight is moved to another book in the database, which no request does.

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// card is what the review popup shows of one quote: how often it was answered, and each answer.
func card(t *testing.T, c *testClient, kind string, id int64) recallCardResp {
	t.Helper()
	return decode[recallCardResp](t, c.mustDo("GET", "/review/card?kind="+kind+"&id="+itoa(id), nil, http.StatusOK))
}

func answerTwice(t *testing.T, c *testClient, kind string, id int64) {
	t.Helper()
	for _, a := range [][2]string{{"daily", "got"}, {"practice", "forgot"}} {
		c.mustDo("POST", "/review/answer",
			map[string]any{"kind": kind, "id": id, "mode": a[0], "result": a[1]}, http.StatusOK)
	}
}

// ignoreDoubleSpace dismisses that finding on one quote.
func ignoreDoubleSpace(t *testing.T, c *testClient, kind string, id int64) {
	t.Helper()
	for _, it := range cleanupList(t, c, "").Items {
		for _, f := range it.Findings {
			if it.Kind == kind && it.ID == id && f.Rule == "double-space" {
				c.mustDo("POST", "/cleanup/ignore", map[string]any{"items": []map[string]any{
					{"kind": kind, "id": id, "field": f.Field, "rule": f.Rule, "match_hash": f.Hash},
				}}, http.StatusOK)
				return
			}
		}
	}
	t.Fatalf("no double-space finding on %s %d", kind, id)
}

func dismissed(t *testing.T, c *testClient, kind string, id int64) bool {
	t.Helper()
	for _, it := range cleanupList(t, c, "ignored").Items {
		if it.Kind == kind && it.ID == id {
			return true
		}
	}
	return false
}

func TestUndoBringsBackWhatAQuoteKeepsByItsNumber(t *testing.T) {
	const words = "It was a bright cold  day in April, and the clocks were striking thirteen."
	const srt = "1\n00:00:01,000 --> 00:00:04,000\n" +
		"It was a bright cold day in April, and the clocks were striking thirteen.\n"

	// Each case makes one quote, its work and the file it came from, and names the delete.
	type made struct {
		id     int64
		delete string
	}
	cases := []struct {
		name, review, cleanup, context string
		make                           func(t *testing.T, c *testClient) made
	}{
		{"a highlight", kindBook, "book", "annotation", func(t *testing.T, c *testClient) made {
			book := c.newBook("Nineteen Eighty-Four")
			id := c.newHighlight(book, words)
			c.putSource(sourceFields("book", book), "b.txt", []byte(prose))
			return made{id, "/annotations/" + itoa(id)}
		}},
		{"a highlight, with its book", kindBook, "book", "annotation", func(t *testing.T, c *testClient) made {
			book := c.newBook("Nineteen Eighty-Four")
			id := c.newHighlight(book, words)
			c.putSource(sourceFields("book", book), "b.txt", []byte(prose))
			return made{id, "/books/" + itoa(book)}
		}},
		{"a film line", kindScreen, "screen", "dialogue", func(t *testing.T, c *testClient) made {
			film := c.newScreen("1984", "movie")
			id := c.newLine(film, words, nil)
			c.putSource(sourceFields("screen", film), "f.srt", []byte(srt))
			return made{id, "/dialogues/" + itoa(id)}
		}},
		{"a film line, with its film", kindScreen, "screen", "dialogue", func(t *testing.T, c *testClient) made {
			film := c.newScreen("1984", "movie")
			id := c.newLine(film, words, nil)
			c.putSource(sourceFields("screen", film), "f.srt", []byte(srt))
			return made{id, "/movies/" + itoa(film)}
		}},
		{"a standalone quote", kindUtterance, "quote", "utterance", func(t *testing.T, c *testClient) made {
			id := idOf(t, c.mustDo("POST", "/quotes", map[string]any{
				"quote": words, "speaker": "Orwell", "work_title": "1984", "kind": "essay",
			}, http.StatusCreated).Body.Bytes())
			c.putSource(sourceFields("utterance", id), "e.txt", []byte(prose))
			return made{id, "/quotes/" + itoa(id)}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := signupAdmin(t, newTestServer(t).Handler())
			m := tc.make(t, c)
			answerTwice(t, c, tc.review, m.id)
			ignoreDoubleSpace(t, c, tc.cleanup, m.id)
			before, around := card(t, c, tc.review, m.id), c.contextOf(tc.context, m.id)
			if before.Logged != 2 || around.Body == "" || !dismissed(t, c, tc.cleanup, m.id) {
				t.Fatalf("setup: %+v %+v", before, around)
			}

			c.mustDo("DELETE", m.delete, nil, http.StatusOK)
			restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

			if after := card(t, c, tc.review, m.id); after.Logged != 2 || !reflect.DeepEqual(after.History, before.History) {
				t.Errorf("the recall history came back as %d answers: %+v, was %+v", after.Logged, after.History, before.History)
			}
			if got := c.contextOf(tc.context, m.id); got.Body != around.Body {
				t.Errorf("the passage around it came back as %q, was %q", got.Body, around.Body)
			}
			if !dismissed(t, c, tc.cleanup, m.id) {
				t.Error("the dismissed finding is being asked about again")
			}
		})
	}
}

// The numbers a binned row had are free while it waits, and the next answer or dismissal takes
// them: Undo must not collide with those.
func TestUndoAfterOtherAnswersHaveBeenGiven(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := c.newBook("B")
	first, second := c.newHighlight(book, "one  line"), c.newHighlight(book, "another  line")
	answerTwice(t, c, kindBook, first)
	ignoreDoubleSpace(t, c, "book", first)

	c.mustDo("DELETE", "/annotations/"+itoa(first), nil, http.StatusOK)
	answerTwice(t, c, kindBook, second)
	ignoreDoubleSpace(t, c, "book", second)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	for _, id := range []int64{first, second} {
		if n := card(t, c, kindBook, id).Logged; n != 2 || !dismissed(t, c, "book", id) {
			t.Errorf("highlight %d: %d answers, dismissed %v", id, n, dismissed(t, c, "book", id))
		}
	}
}

// A file removed while the quote waited takes its passages with it, and the quote still comes back.
func TestUndoAfterTheSourceFileWasRemoved(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := c.newBook("B")
	hl := c.newHighlight(book, "It was a bright cold day in April, and the clocks were striking thirteen.")
	src := decode[workSourceRow](t, c.putSource(sourceFields("book", book), "b.txt", []byte(prose)))

	c.mustDo("DELETE", "/annotations/"+itoa(hl), nil, http.StatusOK)
	c.mustDo("DELETE", "/sources/"+itoa(src.ID), nil, http.StatusNoContent)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	c.mustDo("GET", "/quotes/annotation/"+itoa(hl)+"/context", nil, http.StatusNotFound)
	if got := annotationsOf(t, c); len(got) != 1 {
		t.Errorf("the highlight did not come back: %+v", got)
	}
}

// A highlight that has moved to a book with a file of its own keeps the passage read from the
// first one.
func TestUndoKeepsAPassageReadFromAnotherBooksFile(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	from, to := c.newBook("From"), c.newBook("To")
	hl := c.newHighlight(from, "It was a bright cold day in April, and the clocks were striking thirteen.")
	c.newHighlight(to, "The hallway smelt of boiled cabbage and old rag mats.")
	c.putSource(sourceFields("book", from), "b.txt", []byte(prose))
	c.putSource(sourceFields("book", to), "c.txt", []byte(prose))
	if _, err := srv.Store.DB.Exec(`UPDATE annotations SET book_id = ? WHERE id = ?`, to, hl); err != nil {
		t.Fatal(err)
	}

	c.mustDo("DELETE", "/books/"+itoa(to), nil, http.StatusOK)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	if got := c.contextOf("annotation", hl); !strings.Contains(got.Body, "striking thirteen") {
		t.Errorf("the passage did not come back: %+v", got)
	}
}

// One passage can be reached twice by one selection: through the file of the book it was read
// from, and through the highlight that has since moved to another book.
func TestUndoOfTwoBooksThatShareAPassage(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	from, to := c.newBook("From"), c.newBook("To")
	hl := c.newHighlight(from, "It was a bright cold day in April, and the clocks were striking thirteen.")
	c.putSource(sourceFields("book", from), "b.txt", []byte(prose))
	if _, err := srv.Store.DB.Exec(`UPDATE annotations SET book_id = ? WHERE id = ?`, to, hl); err != nil {
		t.Fatal(err)
	}

	c.mustDo("POST", "/books/bulk/delete",
		map[string]any{"ids": []int64{from, to}, "confirm": bulkDeletePhrase("book", 2)}, http.StatusOK)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	if got := c.contextOf("annotation", hl); !strings.Contains(got.Body, "striking thirteen") {
		t.Errorf("the passage did not come back: %+v", got)
	}
}

func TestUndoRemembersTheFilesRefusedToAWork(t *testing.T) {
	_, c, _, film, _, _ := mountFixture(t)
	var token, refused string
	for _, cand := range c.scan().Candidates {
		if cand.WorkID == film && cand.Subject == "screen" {
			token, refused = cand.Token, cand.Rel
		}
	}
	c.mustDo("POST", "/sources/ignore-found", map[string]any{"tokens": []string{token}}, http.StatusOK)

	c.mustDo("DELETE", "/movies/"+itoa(film), nil, http.StatusOK)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	for _, cand := range c.scan().Candidates {
		if cand.Rel == refused {
			t.Errorf("a refused file is offered again after Undo: %+v", cand)
		}
	}
}

func schemaStrings(t *testing.T, s *Server, query string, args ...any) []string {
	t.Helper()
	rows, err := s.Store.DB.Query(query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}
