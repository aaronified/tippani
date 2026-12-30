package httpapi

// What Undo writes back onto a PERSON, and what it must not: a biography, a picture or a name the
// reader has removed since stays removed.
//
// WHAT THIS KNOWS: the routes and answer fields a client uses. Declared exceptions:
//
//   - A portrait or signature is looked for on disk, in the covers dir and the bin's corner of it:
//     whether the FILE is there is what is asked. One is removed by hand to make it "gone".
//   - A record's date of creation is written into the database, to make two records of one name and
//     the same second, which no request can do on purpose.
//   - The suppliers of a person are choiceWorld's stubs, declared where it is.

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type personShown struct {
	Bio       string   `json:"bio"`
	Born      string   `json:"born"`
	ImagePath string   `json:"image_path"`
	Signature string   `json:"signature_path"`
	Aliases   []string `json:"aliases"`
	Credits   []struct {
		Title string `json:"title"`
	} `json:"credits"`
}

const oldBio = "Wrote and played."

func personByNumber(t *testing.T, c *testClient, id int64) personShown {
	t.Helper()
	return decode[personShown](t, c.mustDo("GET", "/people/id/"+itoa(id), nil, http.StatusOK))
}

// personNamed is the record of a role and a name: its number, 0 for none, and what is shown of it.
func personNamed(t *testing.T, c *testClient, kind, name string) (int64, personShown) {
	t.Helper()
	p := decodeText[savedPerson](t, shownPerson(t, c, kind, name))
	if !p.Exists {
		return 0, personShown{}
	}
	return p.Person.ID, personByNumber(t, c, p.Person.ID)
}

// recordOf is the number of the record a name has, made if there is none: a new book writes one
// with nothing on it, which only a save by name answers the number of.
func recordOf(t *testing.T, c *testClient, kind, name string) int64 {
	t.Helper()
	return idOf(t, c.mustDo("PUT", "/people", map[string]any{"kind": kind, "name": name}, http.StatusOK).Body.Bytes())
}

func setPerson(t *testing.T, c *testClient, id int64, fields map[string]any) {
	t.Helper()
	c.mustDo("PUT", "/people/id/"+itoa(id), fields, http.StatusOK)
}

func bookBy(t *testing.T, c *testClient, title, author string) int64 {
	t.Helper()
	return idOf(t, c.mustDo("POST", "/books", map[string]any{"title": title, "author": author}, http.StatusCreated).Body.Bytes())
}

func unbin(t *testing.T, c *testClient, label string) {
	t.Helper()
	for _, e := range binOf(t, c).Trash {
		if e.Label == label {
			restore(t, c, e.ID, http.StatusOK)
			return
		}
	}
	t.Fatalf("no %q in the bin", label)
}

// herbert is two books by one author whose record has a biography, a portrait and a signature.
func herbert(t *testing.T) (srv *Server, c *testClient, dune, messiah, id int64) {
	t.Helper()
	srv = newTestServer(t)
	c = signupAdmin(t, srv.Handler())
	dune, messiah = bookBy(t, c, "Dune", "Herbert"), bookBy(t, c, "Messiah", "Herbert")
	writePerson(t, c, "author", "Herbert")
	id, _ = personNamed(t, c, "author", "Herbert")
	if rec := postSignature(c, "/people/id/"+itoa(id)+"/signature", aSignaturePhoto(t), nil); rec.Code != 200 {
		t.Fatalf("signature: %d %s", rec.Code, rec.Body)
	}
	return
}

func binBoth(c *testClient, dune, messiah int64) {
	c.mustDo("DELETE", "/books/"+itoa(dune), nil, http.StatusOK)
	c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
}

var cleared = map[string]any{"bio": "", "clear_image": true, "clear_signature": true}

func wantNothingBack(t *testing.T, p personShown) {
	t.Helper()
	if p.Bio != "" || p.ImagePath != "" || p.Signature != "" {
		t.Errorf("Undo brought back what was removed: %+v", p)
	}
}

func TestTheSecondUndoDoesNotBringBackWhatTheReaderRemovedAfterTheFirst(t *testing.T) {
	_, c, dune, messiah, _ := herbert(t)
	binBoth(c, dune, messiah)
	unbin(t, c, "Messiah")
	id, p := personNamed(t, c, "author", "Herbert")
	if p.Bio != oldBio || p.ImagePath == "" || p.Signature == "" {
		t.Fatalf("setup: the first Undo gave back %+v", p)
	}
	setPerson(t, c, id, cleared)
	unbin(t, c, "Dune")
	_, p = personNamed(t, c, "author", "Herbert")
	wantNothingBack(t, p)
}

func TestAnEntryHoldsNothingOlderThanTheRecordWasWhenLastRemoved(t *testing.T) {
	t.Run("cleared, then binned again", func(t *testing.T) {
		_, c, dune, messiah, _ := herbert(t)
		binBoth(c, dune, messiah)
		unbin(t, c, "Messiah")
		id, _ := personNamed(t, c, "author", "Herbert")
		setPerson(t, c, id, cleared)
		c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
		unbin(t, c, "Dune")
		_, p := personNamed(t, c, "author", "Herbert")
		wantNothingBack(t, p)
	})
	t.Run("rewritten, then binned again", func(t *testing.T) {
		_, c, dune, messiah, _ := herbert(t)
		binBoth(c, dune, messiah)
		unbin(t, c, "Messiah")
		id, _ := personNamed(t, c, "author", "Herbert")
		setPerson(t, c, id, map[string]any{"bio": "Rewritten."})
		c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
		unbin(t, c, "Dune")
		if _, p := personNamed(t, c, "author", "Herbert"); p.Bio != "Rewritten." {
			t.Errorf("Undo wrote the older biography: %+v", p)
		}
	})
	t.Run("a name removed, then binned again", func(t *testing.T) {
		_, c, dune, messiah, id := herbert(t)
		c.mustDo("POST", "/people/id/"+itoa(id)+"/aliases", map[string]any{"alias": "Frank"}, http.StatusNoContent)
		binBoth(c, dune, messiah)
		unbin(t, c, "Messiah")
		id, p := personNamed(t, c, "author", "Herbert")
		if !slices.Contains(p.Aliases, "Frank") {
			t.Fatalf("setup: %+v", p)
		}
		c.mustDo("DELETE", "/people/id/"+itoa(id)+"/aliases?alias=Frank", nil, http.StatusNoContent)
		c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
		unbin(t, c, "Dune")
		if _, p := personNamed(t, c, "author", "Herbert"); slices.Contains(p.Aliases, "Frank") {
			t.Errorf("Undo gave back a name the reader had removed: %+v", p)
		}
	})
	// The record made again and removed again is not the one the first delete took.
	t.Run("made again bare and removed again", func(t *testing.T) {
		_, c, dune, messiah, _ := herbert(t)
		c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
		c.mustDo("DELETE", "/books/"+itoa(dune), nil, http.StatusOK)
		other := bookBy(t, c, "Heretics", "Herbert")
		id := recordOf(t, c, "author", "Herbert")
		c.mustDo("POST", "/people/id/"+itoa(id)+"/aliases", map[string]any{"alias": "Second"}, http.StatusNoContent)
		c.mustDo("DELETE", "/books/"+itoa(other), nil, http.StatusOK)
		unbin(t, c, "Dune")
		if _, p := personNamed(t, c, "author", "Herbert"); p.Bio != oldBio || slices.Contains(p.Aliases, "Second") {
			t.Errorf("Undo of the first delete gave %+v", p)
		}
	})
}

func TestAnActorDeletedByHandAfterOneUndoIsNotMadeAgainByAnother(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	film := c.newScreen("Heat", "movie")
	one := c.newLine(film, "one", map[string]any{"actor": "Pacino", "character": "Vincent"})
	two := c.newLine(film, "two", map[string]any{"actor": "Pacino", "character": "Vincent"})
	writePerson(t, c, "actor", "Pacino")
	c.mustDo("DELETE", "/dialogues/"+itoa(one), nil, http.StatusOK)
	c.mustDo("DELETE", "/dialogues/"+itoa(two), nil, http.StatusOK)
	undoLast(t, c)
	id, _ := personNamed(t, c, "actor", "Pacino")
	c.mustDo("DELETE", "/people/"+itoa(id), nil, http.StatusOK)
	unbin(t, c, "one")
	if _, p := personNamed(t, c, "actor", "Pacino"); p.Bio != "" || p.ImagePath != "" {
		t.Errorf("the deleted record came back: %+v", p)
	}
}

// Whatever the reader takes off a record made again while the work waited, Undo leaves off.
func TestUndoAfterTheReaderRemovedSomethingFromARecordMadeAgain(t *testing.T) {
	for how, act := range map[string]func(t *testing.T, c *testClient, id int64){
		"cleared by name": func(t *testing.T, c *testClient, _ int64) {
			c.mustDo("PUT", "/people", map[string]any{"kind": "author", "name": "Herbert", "born": "1920"}, http.StatusOK)
			c.mustDo("PUT", "/people", map[string]any{"kind": "author", "name": "Herbert"}, http.StatusOK)
		},
		"cleared by number": func(t *testing.T, c *testClient, id int64) {
			setPerson(t, c, id, map[string]any{"born": "1920"})
			setPerson(t, c, id, map[string]any{"born": ""})
		},
		"another name removed": func(t *testing.T, c *testClient, id int64) {
			c.mustDo("POST", "/people/id/"+itoa(id)+"/aliases", map[string]any{"alias": "Frank"}, http.StatusNoContent)
			c.mustDo("DELETE", "/people/id/"+itoa(id)+"/aliases?alias=Frank", nil, http.StatusNoContent)
		},
		"a line of the name field removed": func(t *testing.T, c *testClient, id int64) {
			c.mustDo("PUT", "/people/id/"+itoa(id)+"/names", map[string]any{"lines": []string{"Herbert", "Frank"}}, http.StatusOK)
			c.mustDo("PUT", "/people/id/"+itoa(id)+"/names", map[string]any{"lines": []string{"Herbert"}}, http.StatusOK)
		},
		"another name split off": func(t *testing.T, c *testClient, id int64) {
			c.mustDo("POST", "/people/id/"+itoa(id)+"/aliases", map[string]any{"alias": "Frank"}, http.StatusNoContent)
			c.mustDo("POST", "/people/id/"+itoa(id)+"/split", map[string]any{"alias": "Frank"}, http.StatusCreated)
		},
	} {
		t.Run(how, func(t *testing.T) {
			srv, c, dune, messiah, _ := herbert(t)
			_, was := personNamed(t, c, "author", "Herbert")
			c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
			c.mustDo("DELETE", "/books/"+itoa(dune), nil, http.StatusOK)
			bookBy(t, c, "Heretics", "Herbert")
			id := recordOf(t, c, "author", "Herbert")
			act(t, c, id)
			// Nothing can bring the old portrait back now, so it is not kept.
			if inBin(srv, was.ImagePath) || inCovers(srv, was.ImagePath) {
				t.Errorf("the old portrait is still stored")
			}
			unbin(t, c, "Dune")
			_, p := personNamed(t, c, "author", "Herbert")
			wantNothingBack(t, p)
		})
	}
}

// A record the reader deletes for good, by either door, does not come back from an older entry.
func TestUndoAfterTheReaderDeletedTheRecordMadeAgain(t *testing.T) {
	for how, act := range map[string]func(c *testClient, id int64){
		"deleted by hand": func(c *testClient, id int64) { c.mustDo("DELETE", "/people/"+itoa(id), nil, http.StatusOK) },
		"pruned":          func(c *testClient, _ int64) { c.mustDo("POST", "/people/prune", nil, http.StatusOK) },
	} {
		t.Run(how, func(t *testing.T) {
			_, c, dune, messiah, _ := herbert(t)
			binBoth(c, dune, messiah)
			c.mustDo("PUT", "/people", map[string]any{"kind": "author", "name": "Herbert", "bio": "New."}, http.StatusOK)
			id, _ := personNamed(t, c, "author", "Herbert")
			act(c, id)
			if gone, _ := personNamed(t, c, "author", "Herbert"); gone != 0 {
				t.Fatalf("setup: the record is still there")
			}
			unbin(t, c, "Dune")
			_, p := personNamed(t, c, "author", "Herbert")
			wantNothingBack(t, p)
		})
	}
}

// Choosing somebody else takes away what came with the first choice, and Undo does not refill it.
func TestUndoAfterTheReaderChoseAnotherPersonForTheRecordMadeAgain(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	book := bookBy(t, c, "Why I Am an Atheist", "Bhagat Singh")
	setPerson(t, c, recordOf(t, c, "author", "Bhagat Singh"), map[string]any{"bio": oldBio})
	c.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK)
	c.mustDo("POST", "/books", map[string]any{"title": "Jail Notebook", "author": "Bhagat Singh"}, http.StatusCreated)
	id := recordOf(t, c, "author", "Bhagat Singh")
	answer := func(born string) {
		t.Helper()
		d := decode[wireChoice](t, c.mustDo("POST", "/people/id/"+itoa(id)+"/choices?kind=author", nil, http.StatusOK))
		for _, o := range d.Options {
			if o.Born == born {
				c.mustDo("POST", "/people/choices/"+itoa(d.ID)+"/answer", map[string]any{"option": o.ID}, http.StatusOK)
				return
			}
		}
		t.Fatalf("no option born %q in %+v", born, d.Options)
	}
	answer("1907")
	answer("")
	unbin(t, c, "Why I Am an Atheist")
	if p := personByNumber(t, c, id); p.Bio == oldBio {
		t.Errorf("Undo refilled a record the reader had chosen somebody else for: %+v", p)
	}
}

func TestUndoNeverWritesASignatureTheReaderRemoved(t *testing.T) {
	srv, c, dune, messiah, _ := herbert(t)
	_, was := personNamed(t, c, "author", "Herbert")
	// One entry holds the record: nothing else is left to claim the signature after its Undo.
	c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
	c.mustDo("DELETE", "/trash", nil, http.StatusOK)
	c.mustDo("DELETE", "/books/"+itoa(dune), nil, http.StatusOK)
	bookBy(t, c, "Heretics", "Herbert")
	id := recordOf(t, c, "author", "Herbert")
	// It has none yet: this says it is to have none.
	setPerson(t, c, id, map[string]any{"clear_signature": true})
	unbin(t, c, "Dune")
	if _, p := personNamed(t, c, "author", "Herbert"); p.Signature != "" || p.Bio != oldBio {
		t.Errorf("after Undo: %+v", p)
	}
	if inCovers(srv, was.Signature) || inBin(srv, was.Signature) {
		t.Errorf("the signature nothing names is still stored")
	}
}

func TestUndoNamesNoPortraitWhoseFileIsGone(t *testing.T) {
	for how, madeAgain := range map[string]bool{"made by Undo": false, "made again since": true} {
		t.Run(how, func(t *testing.T) {
			srv, c, dune, messiah, _ := herbert(t)
			_, was := personNamed(t, c, "author", "Herbert")
			binBoth(c, dune, messiah)
			if madeAgain {
				bookBy(t, c, "Heretics", "Herbert")
			}
			if err := os.Remove(filepath.Join(srv.trashDir(), was.ImagePath)); err != nil {
				t.Fatal(err)
			}
			unbin(t, c, "Dune")
			if _, p := personNamed(t, c, "author", "Herbert"); p.ImagePath != "" || p.Bio != oldBio {
				t.Errorf("after Undo: %+v", p)
			}
		})
	}
}

func TestUndoMakesBothOfTwoPeopleWhoShareAName(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := bookBy(t, c, "Both", "Ann Smith & Bo Jones")
	ann, bo := recordOf(t, c, "author", "Ann Smith"), recordOf(t, c, "author", "Bo Jones")
	setPerson(t, c, ann, map[string]any{"bio": "The first."})
	setPerson(t, c, bo, map[string]any{"name": "Ann Smith", "bio": "The second."})
	c.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK)
	undoLast(t, c)
	for id, bio := range map[int64]string{ann: "The first.", bo: "The second."} {
		if p := personByNumber(t, c, id); p.Bio != bio || len(p.Credits) != 1 {
			t.Errorf("record %d after Undo: %+v", id, p)
		}
	}
}

// Somebody else of the name, there all along, is not the one the delete removed.
func TestUndoWritesNothingOntoANamesakeWhoWasThereAllAlong(t *testing.T) {
	_, c, dune, messiah, _ := herbert(t)
	other := idOf(t, c.mustDo("PUT", "/people", map[string]any{"kind": "speaker", "name": "Other"}, http.StatusOK).Body.Bytes())
	setPerson(t, c, other, map[string]any{"name": "Herbert"})
	binBoth(c, dune, messiah)
	unbin(t, c, "Dune")
	if p := personByNumber(t, c, other); p.Bio != "" || p.ImagePath != "" || len(p.Credits) != 0 {
		t.Errorf("the namesake was written to: %+v", p)
	}
	if _, p := personNamed(t, c, "author", "Herbert"); p.Bio != oldBio || len(p.Credits) != 1 {
		t.Errorf("the author did not come back: %+v", p)
	}
}

// Two of one name made in the same second: the one that stayed keeps its work.
func TestUndoDoesNotGiveOneNamesakesEntryToAnother(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	book := bookBy(t, c, "Dune", "Herbert")
	stays := recordOf(t, c, "author", "Herbert")
	recordOf(t, c, "actor", "Herbert") // a second role, so the delete leaves the record
	other := idOf(t, c.mustDo("PUT", "/people", map[string]any{"kind": "author", "name": "Other"}, http.StatusOK).Body.Bytes())
	setPerson(t, c, other, map[string]any{"name": "Herbert", "bio": "Another."})
	if _, err := srv.Store.DB.Exec(`UPDATE people SET created_at = '2026-01-01 00:00:00'`); err != nil {
		t.Fatal(err)
	}
	c.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK)
	undoLast(t, c)
	listed := decode[struct {
		People []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
			Bio  string `json:"bio"`
		} `json:"people"`
	}](t, c.mustDo("GET", "/people?kind=author", nil, http.StatusOK))
	if len(listed.People) != 1 || listed.People[0].ID != stays || listed.People[0].Bio != "" {
		t.Errorf("the book's author should be the record that stayed, alone: %+v", listed.People)
	}
}

// A record the reader folded into another while the work waited: the work goes to the other one,
// which is given nothing of the old record.
func TestUndoFollowsAPersonMergedSince(t *testing.T) {
	for how, removed := range map[string]bool{"still there when merged": false, "removed by the delete, made again, merged": true} {
		t.Run(how, func(t *testing.T) {
			_, c, dune, messiah, from := herbert(t)
			bookBy(t, c, "Solo", "Frank H")
			into := recordOf(t, c, "author", "Frank H")
			c.mustDo("DELETE", "/books/"+itoa(dune), nil, http.StatusOK)
			if removed {
				c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
				bookBy(t, c, "Heretics", "Herbert")
				from = recordOf(t, c, "author", "Herbert")
			}
			c.mustDo("POST", "/people/merge", map[string]any{"keep_id": into, "drop_id": from}, http.StatusOK)
			before := personByNumber(t, c, into)
			unbin(t, c, "Dune")
			p := personByNumber(t, c, into)
			if len(p.Credits) != len(before.Credits)+1 {
				t.Errorf("the book was not credited to the record merged into: %+v", p)
			}
			if p.Bio != before.Bio || p.ImagePath != before.ImagePath {
				t.Errorf("the record merged into was written to: %+v", p)
			}
		})
	}
}

// The person comes back under another number when theirs has been taken, and the other entry
// still knows them.
func TestUndoStillKnowsAPersonWhoCameBackUnderAnotherNumber(t *testing.T) {
	_, c, dune, messiah, id := herbert(t)
	binBoth(c, dune, messiah)
	tolstoy := idOf(t, c.mustDo("PUT", "/people", map[string]any{"kind": "author", "name": "Tolstoy"}, http.StatusOK).Body.Bytes())
	if tolstoy != id {
		t.Fatalf("setup: the number was not taken: %d %d", tolstoy, id)
	}
	unbin(t, c, "Messiah")
	c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
	unbin(t, c, "Dune")
	now, p := personNamed(t, c, "author", "Herbert")
	if p.Bio != oldBio {
		t.Errorf("after Undo: %+v", p)
	}
	// And the newer entry of the same record is spent with it.
	setPerson(t, c, now, map[string]any{"name": "Frank Herbert"})
	unbin(t, c, "Messiah")
	if _, p := personNamed(t, c, "author", "Herbert"); p.Bio != "" {
		t.Errorf("a second record was made with the old biography: %+v", p)
	}
}

// A signature two readers share: a bin entry that will give it back keeps the file, and the file
// goes when the last claim on it does.
func TestASignatureHeldForUndoIsKeptWithTheEntryAndReleasedWithIt(t *testing.T) {
	for _, then := range []string{"Undo", "empty the bin", "throw the entry away"} {
		t.Run(then, func(t *testing.T) {
			srv, alice, dune, messiah, _ := herbert(t)
			_, was := personNamed(t, alice, "author", "Herbert")
			bob := addUser(t, srv.Handler(), alice, "bob")
			b := makePerson(t, bob, "Herbert")
			if rec := postSignature(bob, "/people/id/"+itoa(b)+"/signature", aSignaturePhoto(t), nil); rec.Code != 200 {
				t.Fatalf("signature: %d %s", rec.Code, rec.Body)
			}
			c := alice
			c.mustDo("DELETE", "/books/"+itoa(messiah), nil, http.StatusOK)
			c.mustDo("DELETE", "/trash", nil, http.StatusOK)
			c.mustDo("DELETE", "/books/"+itoa(dune), nil, http.StatusOK)
			bob.mustDo("PUT", "/people/id/"+itoa(b), map[string]any{"clear_signature": true}, http.StatusOK)
			if !inCovers(srv, was.Signature) {
				t.Fatal("the file went while a bin entry still held it")
			}
			switch then {
			case "Undo":
				undoLast(t, c)
				if _, p := personNamed(t, c, "author", "Herbert"); p.Signature != was.Signature || !inCovers(srv, was.Signature) {
					t.Errorf("after Undo: %+v", p)
				}
				return
			case "empty the bin":
				c.mustDo("DELETE", "/trash", nil, http.StatusOK)
			default:
				c.mustDo("DELETE", "/trash/"+itoa(binOf(t, c).Trash[0].ID), nil, http.StatusOK)
			}
			if inCovers(srv, was.Signature) || inBin(srv, was.Signature) {
				t.Errorf("the file nothing names is still stored")
			}
		})
	}
}

// A show keeps a file for each episode, so a work can have two.
func TestAWorkWithTwoSourceFilesIsDeletedAndComesBackWithBoth(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	show := c.newScreen("Severance", "show")
	for _, episode := range []string{"s01e01", "s01e02"} {
		if rec := c.putSource(sourceFields("screen", show, "episode", episode), episode+".srt", []byte(srtSample)); rec.Code != http.StatusCreated {
			t.Fatalf("put %s: %d %s", episode, rec.Code, rec.Body)
		}
	}
	listed := func() string {
		return c.mustDo("GET", "/sources?subject=screen&subject_id="+itoa(show)+"&episode=s01e01", nil, http.StatusOK).Body.String() +
			c.mustDo("GET", "/sources?subject=screen&subject_id="+itoa(show)+"&episode=s01e02", nil, http.StatusOK).Body.String()
	}
	before := listed()
	c.mustDo("DELETE", "/movies/"+itoa(show), nil, http.StatusOK)
	undoLast(t, c)
	if after := listed(); after != before || liveSourceFiles(t, srv) != 2 {
		t.Errorf("after Undo, %d files: %s\nwas: %s", liveSourceFiles(t, srv), after, before)
	}
}
