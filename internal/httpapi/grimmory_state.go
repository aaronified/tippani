package httpapi

// Reading state and ratings between a reader's shelf and their Grimmory (ADR-0957), the second part of the Grimmory sync
// (Plan-Grimmory-Sync.md).
//
// STATE, BOTH WAYS, BY THE SAME THREE-WAY COMPARE the Audiobookshelf audiobook uses (abs_progress.go, ADR-0937). After each
// run the state both sides agreed on is kept on the edition (base_status, base_progress). Next time a side that differs from
// the base has changed: only Grimmory changed, so it goes onto the shelf; only the shelf changed, so it goes to Grimmory (when
// the reader has switched pushing on); both changed, Grimmory wins, because it knows what was actually read. With no base yet
// (the first run, and the first time a book is seen) Grimmory's state is taken when it has one, and the shelf's own is left
// alone otherwise.
//
// WHAT "STATE" IS HERE is the STATUS ('' not started, reading, paused, completed, abandoned). The percent is carried from
// Grimmory to the shelf and not back: Grimmory's write route for it (PUT /api/v1/books/progress) has a body its reference
// does not give, so nothing is sent for it. base_progress therefore keeps the percent Grimmory last REPORTED, so a percent
// that Tippani could not send never reads as Grimmory moving.
//
// AUDIOBOOKSHELF WINS (ADR-0961). When Grimmory holds only an audiobook file for a book that a linked Audiobookshelf edition
// also holds, the audiobook's status and position come from Audiobookshelf alone: nothing is read from or sent to Grimmory for
// the audiobook form, and its base is left as it was. The book form, and the audiobook rating, are not affected.
//
// WHICH SIDE OF THE BOOK. A Grimmory book gives its state to the book's text form (status, progress) unless it holds only an
// audiobook file, which gives it to the audiobook form (audio_status, audio_progress), the same rule that places its rating.
//
// A status Grimmory sends that is not one of its documented words says nothing: the book is left as it was and the run says
// so once. An answer that leaves the status out says nothing either, and is never read as "not started".
//
// PUSH, which is off until the reader turns it on (grimmory_connections.push) and never leaves this file's two functions:
//   - read state: the shelf's status as Grimmory's own word (UNSET, READING, PAUSED, READ, ABANDONED);
//   - the book rating, in Grimmory's scale, and only when the reader has said how many stars that is (rating_scale).
// Each write is checked against what Grimmory's answer says it now holds. A write Grimmory refuses, or answers with a
// different value from the one sent (a scale or a word it did not take the way it was meant), stops the pushing for this run,
// switches it off, and says why in the sync's message. Nothing is retried.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"tippani/internal/grimmory"
	"tippani/internal/jobs"
)

// gState is where a reader is with a book, in the shelf's words, and how far in.
type gState struct {
	Status  string
	Percent int
}

// grimStatusOf maps Grimmory's read status to the shelf's. known is false for a word that is not one of Grimmory's.
func grimStatusOf(readStatus string, percent float64, has bool) (gState, bool) {
	pct := 0
	if has {
		pct = max(0, min(100, int(math.Round(percent))))
	}
	switch readStatus {
	case "UNREAD", "UNSET":
		return gState{StatusNone, 0}, true
	case "READING", "RE_READING":
		// Reading is below 100: a full bar is a finished book, and Grimmory says so with READ.
		return gState{StatusReading, min(pct, 99)}, true
	case "READ":
		return gState{StatusCompleted, 100}, true
	case "PAUSED", "PARTIALLY_READ":
		return gState{StatusPaused, pct}, true
	case "WONT_READ", "ABANDONED":
		return gState{StatusAbandoned, 0}, true
	}
	return gState{}, false
}

// grimWord is the word Grimmory is sent for a shelf status.
func grimWord(status string) string {
	switch status {
	case StatusReading:
		return "READING"
	case StatusPaused:
		return "PAUSED"
	case StatusCompleted:
		return "READ"
	case StatusAbandoned:
		return "ABANDONED"
	}
	return "UNSET"
}

// grimStarsFor is a half-star rating in Grimmory's own scale: out of 5 it is the nearest whole star (a half rounds up), out
// of 10 it is the half-star number itself. ok is false when the reader has not said which scale Grimmory counts to.
func grimStarsFor(half, scale int) (int, bool) {
	switch scale {
	case 5:
		return (half + 1) / 2, true
	case 10:
		return half, true
	}
	return 0, false
}

// grimShelfState is the book's status and progress on the side a Grimmory edition gives its state to.
func (s *Server) grimShelfState(uid, bookID int64, audio bool) (gState, error) {
	q := `SELECT status, progress FROM books WHERE id = ? AND user_id = ?`
	if audio {
		q = `SELECT audio_status, audio_progress FROM books WHERE id = ? AND user_id = ?`
	}
	var st gState
	err := s.Store.DB.QueryRow(q, bookID, uid).Scan(&st.Status, &st.Percent)
	return st, err
}

// grimToShelf puts Grimmory's state on the book's shelf through the status machine, so the read log stays in step with the
// status. It says false, with no error, when the machine does not allow the move (a finished book can only be started again or
// cleared): the shelf is left as it was.
func (s *Server) grimToShelf(uid, bookID int64, audio bool, st gState) (bool, error) {
	c := statusChange{Status: st.Status, Progress: st.Percent}
	if audio {
		c.Format = FormatAudio
	}
	today := time.Now().Format("2006-01-02")
	switch st.Status {
	case StatusCompleted, StatusAbandoned:
		c.FinishedAt = today
	}
	if msg := c.validate("book", ""); msg != "" {
		return false, errors.New(msg)
	}
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	col, format := "status", FormatText
	if audio {
		col, format = "audio_status", FormatAudio
	}
	var from string
	if err := tx.QueryRow(`SELECT `+col+` FROM books WHERE id = ? AND user_id = ?`, bookID, uid).Scan(&from); err != nil {
		return false, err
	}
	if st.Status == StatusReading {
		var open int
		if err := tx.QueryRow(`SELECT count(*) FROM work_reads WHERE user_id = ? AND kind = 'book' AND work_id = ? AND outcome = ? AND format = ?`,
			uid, bookID, ReadOpen, format).Scan(&open); err != nil {
			return false, err
		}
		if open == 0 || from == StatusCompleted {
			c.StartedAt = today
		}
	}
	if !statusTransitionAllowed("book", "", from, c.Status) {
		return false, nil
	}
	if err := applyStatusChange(tx, "book", "", uid, bookID, from, c); err != nil {
		return false, err
	}
	if st.Status == StatusReading {
		// Starting again from a finish begins at 0 in the machine; Grimmory says how far in it is.
		pcol := "progress"
		if audio {
			pcol = "audio_progress"
		}
		if _, err := tx.Exec(`UPDATE books SET `+pcol+` = ? WHERE id = ? AND user_id = ?`, st.Percent, bookID, uid); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}

// grimPercentToShelf moves only the percent of a book that is being read on both sides.
func (s *Server) grimPercentToShelf(uid, bookID int64, audio bool, pct int) error {
	col := "progress"
	if audio {
		col = "audio_progress"
	}
	_, err := s.Store.DB.Exec(`UPDATE books SET `+col+` = ? WHERE id = ? AND user_id = ? AND `+map[bool]string{true: "audio_status", false: "status"}[audio]+` = ?`,
		pct, bookID, uid, StatusReading)
	return err
}

// grimStateEdition is one linked edition with what the compare needs of it.
type grimStateEdition struct {
	ID, BookID   int64
	ItemID       string
	HasBase      bool
	BaseStatus   string
	BaseProgress int
	RatingPushed int
	Personal     sql.NullInt64
	AudioOnly    bool
	// AudioFromABS is true when this is an audio-only Grimmory edition of a book that Audiobookshelf also holds (a linked abs
	// edition). Audiobookshelf then owns the audiobook's status and position (ADR-0961).
	AudioFromABS bool
}

func (s *Server) grimStateEditions(uid int64) ([]grimStateEdition, error) {
	rows, err := s.Store.DB.Query(`SELECT e.id, e.item_id, e.book_id, e.has_base, e.base_status, e.base_progress, e.rating_pushed, e.personal_rating,
		EXISTS(SELECT 1 FROM grimmory_formats f WHERE f.edition_id = e.id AND f.format = 'audiobook')
		  AND NOT EXISTS(SELECT 1 FROM grimmory_formats f WHERE f.edition_id = e.id AND f.format <> 'audiobook'),
		EXISTS(SELECT 1 FROM abs_editions a WHERE a.user_id = e.user_id AND a.book_id = e.book_id AND a.state = 'linked')
		FROM grimmory_editions e JOIN books b ON b.id = e.book_id AND b.user_id = e.user_id
		WHERE e.user_id = ? AND e.state = 'linked' ORDER BY e.id`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []grimStateEdition
	for rows.Next() {
		var e grimStateEdition
		var hb int
		if err := rows.Scan(&e.ID, &e.ItemID, &e.BookID, &hb, &e.BaseStatus, &e.BaseProgress, &e.RatingPushed, &e.Personal, &e.AudioOnly, &e.AudioFromABS); err != nil {
			return nil, err
		}
		e.HasBase = hb != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

// pushOff stops the pushing for the rest of this run and switches it off, with the reason in the words the reader reads.
func (r *grimRun) pushOff(why string) {
	if r.pushStopped != "" {
		return
	}
	r.pushStopped = why
	r.res.PushStopped = why
	r.logf(jobs.LevelWarn, "%s", why)
	if _, err := r.s.Store.DB.Exec(`UPDATE grimmory_connections SET push = 0 WHERE user_id = ?`, r.uid); err != nil {
		r.logf(jobs.LevelWarn, "pushing could not be switched off: %v", err)
	}
}

// canPush says whether state may be sent to Grimmory in this run.
func (r *grimRun) canPush() bool { return r.push && r.pushStopped == "" }

// pushRefused says what to tell the reader about a write Grimmory refused.
func pushRefused(what string, err error) string {
	return fmt.Sprintf("Grimmory did not take %s (%s), so nothing more is sent. Sending is switched off; turn it on again once that is sorted out.", what, grimWords(err))
}

// syncState does the three-way compare of reading state for every linked edition Grimmory listed in this run, then sends
// the reader's own ratings (when allowed).
func (r *grimRun) syncState(ctx context.Context) error {
	s := r.s
	eds, err := s.grimStateEditions(r.uid)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	for i, e := range eds {
		if err := ctx.Err(); err != nil {
			return err
		}
		if r.stopping() {
			r.res.Stopped = true
			return nil
		}
		it, ok := r.listed[e.ItemID]
		if !ok {
			continue // not listed this run (another library): left for a run that lists it
		}
		if e.AudioOnly && e.AudioFromABS {
			// Audiobookshelf holds this audiobook too and wins (ADR-0961): its status and position are the audiobook's, so
			// Grimmory's are neither read nor written. The rating below is not state and is handled as before.
			r.res.AudioLeftToABS++
		} else if err := r.stateOne(ctx, e, it); err != nil {
			if grimFatal(err) {
				return err
			}
			r.res.Failed++
			r.logf(jobs.LevelWarn, "the reading state of %q was left as it was: %s", it.Title, grimWords(err))
		}
		if err := r.rateOne(ctx, e, it); err != nil {
			if grimFatal(err) {
				return err
			}
			r.res.Failed++
			r.logf(jobs.LevelWarn, "the rating of %q was left as it was: %s", it.Title, grimWords(err))
		}
		r.progress(i+1, len(eds))
	}
	return nil
}

func (r *grimRun) stateOne(ctx context.Context, e grimStateEdition, it grimmory.Book) error {
	s := r.s
	if it.ReadStatus == "" {
		return nil // an answer that leaves it out says nothing
	}
	pct, has := it.TextPercent, it.HasTextPercent
	if e.AudioOnly {
		pct, has = it.AudioPercent, it.HasAudioPercent
	}
	now, known := grimStatusOf(it.ReadStatus, pct, has)
	if !known {
		if !r.unknownStatus[it.ReadStatus] {
			if r.unknownStatus == nil {
				r.unknownStatus = map[string]bool{}
			}
			r.unknownStatus[it.ReadStatus] = true
			r.logf(jobs.LevelWarn, "Grimmory sent the read status %q, which is not one of the words its reference lists, so books with it are left as they are", it.ReadStatus)
		}
		return nil
	}
	shelf, err := s.grimShelfState(r.uid, e.BookID, e.AudioOnly)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var base *gState
	if e.HasBase {
		base = &gState{e.BaseStatus, e.BaseProgress}
	}
	grimChanged := now.Status != StatusNone
	if base != nil {
		grimChanged = now.Status != base.Status
	}
	shelfChanged := base != nil && shelf.Status != base.Status

	agreed := base
	switch {
	case grimChanged && now.Status != shelf.Status:
		// Grimmory changed, alone or with the shelf: it wins.
		moved, err := s.grimToShelf(r.uid, e.BookID, e.AudioOnly, now)
		if err != nil {
			return err
		}
		if moved {
			r.res.StateToShelf++
		} else {
			r.logf(jobs.LevelInfo, "%q is finished on your shelf, so Grimmory's %q was not applied", it.Title, it.ReadStatus)
		}
		// When the machine refused the move, the shelf keeps its word and what both agree on is what Grimmory says, so the
		// shelf's word is the change next time.
		agreed = &gState{now.Status, now.Percent}
	case shelfChanged && shelf.Status != now.Status:
		sent := false
		if r.canPush() {
			var err error
			if sent, err = r.sendStatus(ctx, it, shelf.Status); err != nil {
				return err
			}
		}
		if sent {
			r.res.StateToGrimmory++
			agreed = &gState{shelf.Status, now.Percent}
		} else {
			// NOTHING WAS SENT, so what both sides agree on is what Grimmory still says, not the shelf's word: otherwise the
			// next run reads Grimmory as having changed and takes it onto the shelf, and a change made here lasts one run.
			agreed = &gState{now.Status, now.Percent}
		}
	default:
		if now.Status == shelf.Status {
			// Equal statuses: while reading, Grimmory's percent goes onto the shelf when Grimmory is the one that moved it.
			if now.Status == StatusReading && has && shelf.Percent != now.Percent && (base == nil || base.Percent != now.Percent) {
				if err := s.grimPercentToShelf(r.uid, e.BookID, e.AudioOnly, now.Percent); err != nil {
					return err
				}
			}
			agreed = &gState{now.Status, now.Percent}
		} else if base == nil {
			agreed = &gState{now.Status, now.Percent}
		}
	}
	if agreed == nil || (base != nil && *agreed == *base) {
		return nil
	}
	_, err = s.Store.DB.Exec(`UPDATE grimmory_editions SET has_base = 1, base_status = ?, base_progress = ? WHERE id = ?`,
		agreed.Status, agreed.Percent, e.ID)
	return err
}

// sendStatus writes the shelf's status to Grimmory and checks the answer. A refusal, or an answer that holds a different
// status from the one sent, stops the pushing (pushOff) and says false with no error, so one book's trouble never fails the
// run; only a failure that would fail every call does.
func (r *grimRun) sendStatus(ctx context.Context, it grimmory.Book, status string) (bool, error) {
	word := grimWord(status)
	got, ok, err := r.cl.SetReadStatus(ctx, it.ID, word)
	if err != nil {
		if grimFatal(err) {
			return false, err
		}
		r.pushOff(pushRefused("a reading state", err))
		return false, nil
	}
	if ok && got != word {
		r.pushOff(fmt.Sprintf("Tippani sent the read status %s and Grimmory answered that the book is %s, so the words are not being understood the same way. Nothing more is sent. Sending is switched off; turn it on again once that is sorted out.", word, got))
		return false, nil
	}
	return true, nil
}

// rateOne sends the reader's own book rating to Grimmory when pushing is on, they have said how many stars Grimmory counts
// to, and the rating is one that has not been sent. An audio-only Grimmory book is sent the audiobook rating; a book held
// with a text file is sent the book rating, and its audiobook rating stays in Tippani (Grimmory keeps one rating per book).
func (r *grimRun) rateOne(ctx context.Context, e grimStateEdition, it grimmory.Book) error {
	if !r.canPush() || r.scale == 0 {
		return nil
	}
	s := r.s
	col := "rating_book"
	if e.AudioOnly {
		col = "rating_audio"
	}
	var own int
	if err := s.Store.DB.QueryRow(`SELECT `+col+` FROM books WHERE id = ? AND user_id = ?`, e.BookID, r.uid).Scan(&own); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	// A cleared rating is not sent: Grimmory's reference gives no way to say "no rating", and writing 0 may mean a rating of
	// zero stars there.
	if own == 0 || own == e.RatingPushed {
		return nil
	}
	want, _ := grimStarsFor(own, r.scale)
	if it.HasPersonalRating && it.PersonalRating == want {
		// Grimmory already holds it: nothing to send, and it counts as sent.
		_, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET rating_pushed = ? WHERE id = ?`, own, e.ID)
		return err
	}
	got, ok, err := r.cl.SetPersonalRating(ctx, it.ID, want)
	if err != nil {
		if grimFatal(err) {
			return err
		}
		r.pushOff(pushRefused("a rating", err))
		return nil
	}
	if ok && got != want {
		r.pushOff(fmt.Sprintf("Tippani sent the rating %d and Grimmory answered that the book is rated %d, so its stars may count to a different number than %d. Nothing more is sent. Sending is switched off; check the stars setting and turn it on again.", want, got, r.scale))
		return nil
	}
	if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET rating_pushed = ?, personal_rating = ? WHERE id = ?`, own, want, e.ID); err != nil {
		return err
	}
	r.res.RatingsSent++
	return nil
}
