package httpapi

// Grimmory's annotations, pulled into the import queue (ADR-0958). READ ONLY: nothing is written to Grimmory.
//
// A linked book's highlights and notes are read from Grimmory and staged under source "grimmory", the queue the KOReader
// notes use (ADR-0953), where the reader accepts them as with every other source. grimmory_annotations (0103) remembers
// each one by Grimmory's own id, so a second sync stages nothing twice, and a quote the reader accepted or discarded does
// not come back.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"tippani/internal/grimmory"
	"tippani/internal/importer"
	"tippani/internal/jobs"
	"tippani/internal/store"
)

const (
	// grimmorySource is the import queue's source slug for a batch the Grimmory sync staged.
	grimmorySource = "grimmory"
	// grimAnnotationsPerRun bounds the requests made for annotations in one run. Grimmory's list does not say which books
	// have any, so each run asks for this many editions, the longest-unasked first, and every book is reached over a few
	// runs. A reader with a large library sees the rest come in on the next presses.
	grimAnnotationsPerRun = 200
)

// grimColors are the colours Tippani's quotes have, as RGB, to find the nearest one to the colour Grimmory sent.
var grimColors = []struct {
	name    string
	r, g, b int
}{
	{"yellow", 255, 214, 10}, {"green", 76, 175, 80}, {"blue", 66, 133, 244},
	{"pink", 236, 64, 122}, {"orange", 255, 152, 0}, {"purple", 156, 39, 176},
}

// grimColor is the quote colour nearest to hex (#RRGGBB, with or without the #, or the short #RGB). A colour it cannot
// read is "", which the queue stages as the default.
func grimColor(hex string) string {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return ""
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return ""
	}
	r, g, b := int(v>>16&0xff), int(v>>8&0xff), int(v&0xff)
	best, bestD := "", math.MaxInt
	for _, c := range grimColors {
		d := (r-c.r)*(r-c.r) + (g-c.g)*(g-c.g) + (b-c.b)*(b-c.b)
		if d < bestD {
			best, bestD = c.name, d
		}
	}
	return best
}

// grimQuote is what Tippani would stage for an annotation: the words, the note and the colour, and the chapter. A note
// with no highlighted words is the words, as a KOReader's is.
func grimQuote(a grimmory.Annotation) importer.Annotation {
	q := importer.Annotation{Quote: a.Text, Note: a.Note, Chapter: a.ChapterTitle, Color: grimColor(a.Color), NotedAt: grimNotedAt(a.CreatedAt)}
	if q.Quote == "" {
		q.Quote, q.Note = q.Note, ""
	}
	return q
}

// grimNotedAt is the date Grimmory gave in the form the queue stores, or "" when it is not one of the usual forms (the
// quote is then dated when it is accepted). Grimmory's own dates are timestamps with or without a zone and a fraction.
func grimNotedAt(raw string) string {
	raw = strings.TrimSpace(raw)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC().Format(sqliteTimeLayout)
		}
	}
	return ""
}

// grimContentHash identifies what would be staged, so a different one is an edit. The style (underline and the others)
// and the position are left out on purpose: Tippani keeps neither, so a change to only those is no change.
func grimContentHash(q importer.Annotation) string {
	sum := sha256.Sum256([]byte(q.Quote + "\x00" + q.Note + "\x00" + q.Color + "\x00" + q.Chapter))
	return hex.EncodeToString(sum[:8])
}

// grimSeen is what was remembered of one annotation.
type grimSeen struct{ ContentHash, DedupeHash string }

func (s *Server) grimSeenFor(editionID int64) (map[string]grimSeen, error) {
	rows, err := s.Store.DB.Query(`SELECT annotation_id, content_hash, dedupe_hash FROM grimmory_annotations WHERE edition_id = ?`, editionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]grimSeen{}
	for rows.Next() {
		var id string
		var g grimSeen
		if err := rows.Scan(&id, &g.ContentHash, &g.DedupeHash); err != nil {
			return nil, err
		}
		out[id] = g
	}
	return out, rows.Err()
}

// grimNew is an annotation to stage, with what to remember of it once the queue has it.
type grimNew struct {
	edition int64
	id, cfi string
	updated string
	hashes  grimSeen
}

// grimEditionToAsk is a linked edition and the book it belongs to, as the queue must name it.
type grimEditionToAsk struct {
	ID, BookID    int64
	Item          string
	Title, Author string
}

// syncAnnotations stages Grimmory's annotations for a bounded number of linked editions. A book with none, a route that
// answers 404 and a shape that cannot be read are told in the log and do not fail the run; only what would fail every
// later call (a sign-in refused, Grimmory down) stops it.
func (r *grimRun) syncAnnotations(ctx context.Context) error {
	s := r.s
	rows, err := s.Store.DB.Query(`SELECT e.id, e.item_id, e.book_id, b.title, COALESCE(b.author, '')
		FROM grimmory_editions e JOIN books b ON b.id = e.book_id AND b.user_id = e.user_id
		WHERE e.user_id = ? AND e.state = 'linked' ORDER BY e.annotations_at, e.id LIMIT ?`, r.uid, grimAnnotationsPerRun)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	var asks []grimEditionToAsk
	for rows.Next() {
		var e grimEditionToAsk
		if err := rows.Scan(&e.ID, &e.Item, &e.BookID, &e.Title, &e.Author); err != nil {
			rows.Close()
			return err
		}
		asks = append(asks, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	var results []*importer.Result
	var fresh, quiet []grimNew
	for i, e := range asks {
		if err := ctx.Err(); err != nil {
			return err
		}
		if r.stopping() {
			r.res.Stopped = true
			break
		}
		anns, err := r.reads.Annotations(ctx, e.Item)
		switch {
		case err == nil:
		case grimmory.KindOf(err) == grimmory.NotFound:
			// No annotations for this book, or no such route: either way there is nothing to take.
			r.markAsked(e.ID)
			continue
		case grimFatal(err):
			return err
		case grimmory.KindOf(err) != 0:
			r.res.AnnotationsFailed++
			r.logf(jobs.LevelWarn, "the annotations of %q could not be read: %s", e.Title, grimmory.Words(err))
			r.markAsked(e.ID)
			continue
		default:
			return err
		}
		r.markAsked(e.ID)
		seen, err := s.grimSeenFor(e.ID)
		if err != nil {
			return fmt.Errorf("the annotations already seen could not be read: %w", err)
		}
		res := &importer.Result{Book: importer.Book{Title: e.Title, Author: e.Author}}
		for _, a := range anns {
			if a.Empty() {
				// A place marked with nothing written. Counted and remembered once, so a later sync does not count it again,
				// and one that gets words later is staged then (see known below).
				if _, known := seen[a.ID]; !known {
					r.res.AnnotationsSkipped++
					g := grimSeen{ContentHash: "empty"}
					seen[a.ID] = g
					quiet = append(quiet, grimNew{edition: e.ID, id: a.ID, cfi: a.CFI, updated: a.UpdatedAt, hashes: g})
				}
				continue
			}
			q := grimQuote(a)
			g := grimSeen{ContentHash: grimContentHash(q), DedupeHash: store.DialogueDedupeHash(q.Quote, nil, nil, "", "")}
			was, known := seen[a.ID]
			known = known && was.DedupeHash != "" // an empty place that has words now is new
			switch {
			case !known:
				res.Annotations = append(res.Annotations, q)
				fresh = append(fresh, grimNew{edition: e.ID, id: a.ID, cfi: a.CFI, updated: a.UpdatedAt, hashes: g})
				seen[a.ID] = g // two annotations with one id in one answer stage once
			case was.ContentHash == g.ContentHash:
				// unchanged
			default:
				if r.editStaged(e.ID, a, q, was, g) {
					continue
				}
				r.res.AnnotationsSkipped++
			}
		}
		if len(res.Annotations) > 0 {
			results = append(results, res)
		}
		r.progress(i+1, len(asks))
	}
	if len(results) == 0 {
		if err := s.grimRemember(quiet); err != nil {
			r.logf(jobs.LevelWarn, "could not record %d annotations as seen: %v", len(quiet), err)
		}
		return nil
	}
	ans := s.stageBooks(ctx, r.uid, grimmorySource, "Grimmory", results, nil)
	switch {
	case ans.stopped:
		r.res.Stopped = true
		return nil
	case ans.Status >= 300:
		return fmt.Errorf("the import queue would not take the annotations: %v", ans.Body["error"])
	}
	// Remembered only once the queue has them: a failed stage leaves them to be staged again.
	if err := s.grimRemember(append(fresh, quiet...)); err != nil {
		r.logf(jobs.LevelWarn, "could not record %d annotations as seen, so the next sync may stage them again: %v", len(fresh)+len(quiet), err)
	}
	if n, ok := ans.Body["staged"].(int); ok {
		r.res.AnnotationsStaged += n
	}
	return nil
}

// markAsked records that an edition's annotations were asked for now, so the next run asks the editions asked longest ago.
func (r *grimRun) markAsked(editionID int64) {
	if _, err := r.s.Store.DB.Exec(`UPDATE grimmory_editions SET annotations_at = ? WHERE id = ?`, time.Now().UTC().Format(time.RFC3339), editionID); err != nil {
		r.logf(jobs.LevelWarn, "could not note when the annotations were asked for: %v", err)
	}
}

// grimRemember keeps what was staged, in one transaction.
func (s *Server) grimRemember(fresh []grimNew) error {
	if len(fresh) == 0 {
		return nil
	}
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, n := range fresh {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO grimmory_annotations (edition_id, user_id, annotation_id, content_hash, dedupe_hash, updated_at, cfi)
			SELECT ?, e.user_id, ?, ?, ?, ?, ? FROM grimmory_editions e WHERE e.id = ?`,
			n.edition, n.id, n.hashes.ContentHash, n.hashes.DedupeHash, n.updated, n.cfi, n.edition); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// editStaged applies an edited annotation to the row it was staged as, while that row still waits in the queue, and
// remembers the new content either way. It says whether a waiting row was changed. A row the reader already accepted or
// discarded is not there to find, and an accepted quote is the reader's own now: an edit in Grimmory does not rewrite it.
func (r *grimRun) editStaged(editionID int64, a grimmory.Annotation, q importer.Annotation, was, now grimSeen) bool {
	s := r.s
	tx, err := s.Store.DB.Begin()
	if err != nil {
		r.logf(jobs.LevelWarn, "an edited annotation could not be applied: %v", err)
		return false
	}
	defer tx.Rollback()
	changed := false
	var id int64
	err = tx.QueryRow(`SELECT sq.id FROM staged_quotes sq
		JOIN staged_works sw ON sw.id = sq.staged_work_id JOIN import_batches b ON b.id = sw.batch_id
		WHERE b.user_id = ? AND b.source = ? AND sq.dedupe_hash = ? ORDER BY sq.id DESC LIMIT 1`, r.uid, grimmorySource, was.DedupeHash).Scan(&id)
	switch {
	case err == nil:
		color := q.Color
		if color == "" {
			color = "yellow"
		}
		if _, err := tx.Exec(`UPDATE staged_quotes SET quote = ?, note = ?, color = ?, chapter = ?, dedupe_hash = ? WHERE id = ?`,
			nullable(q.Quote), nullable(q.Note), color, nullable(q.Chapter), now.DedupeHash, id); err == nil {
			changed = true
		} else {
			// The new words collide with a quote already staged under that book: keep the one that is there.
			r.logf(jobs.LevelInfo, "an edited annotation of Grimmory's could not replace its waiting quote: %v", err)
		}
	case err == sql.ErrNoRows:
		// accepted or discarded: not the sync's to change
	default:
		r.logf(jobs.LevelWarn, "a waiting quote could not be looked for: %v", err)
		return false
	}
	if _, err := tx.Exec(`UPDATE grimmory_annotations SET content_hash = ?, dedupe_hash = ?, updated_at = ?, cfi = ?
		WHERE edition_id = ? AND annotation_id = ?`, now.ContentHash, now.DedupeHash, a.UpdatedAt, a.CFI, editionID, a.ID); err != nil {
		r.logf(jobs.LevelWarn, "an edited annotation could not be recorded: %v", err)
		return false
	}
	if err := tx.Commit(); err != nil {
		return false
	}
	if changed {
		r.res.AnnotationsUpdated++
	}
	return changed
}
