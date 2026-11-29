package httpapi

// Listening progress, both ways, for every linked audiobook, finished ones too (ADR-0937, which keeps ADR-0039 of the
// Android app and its lib/listen/mirror/progress_sync.dart exactly).
//
// A THREE-WAY COMPARE. After each run the state both sides agreed on is kept on the edition (base_status,
// base_progress). Next time a side that differs from the base has changed: only ABS changed, so it goes onto the
// shelf; only the shelf changed (Finished pressed, the status cleared), so it goes to ABS; both changed, ABS wins,
// because it knows what was actually listened to. With no base yet (the first run, and the first time an item is seen)
// ABS's state is taken when it has one, and the shelf's own is left alone otherwise.
//
// The shelf side is the book's audio_status and audio_progress, changed only through applyStatusChange, the one status
// machine, so the read log stays in step with the status. Paused and abandoned have no ABS equivalent: they stay on the
// shelf and nothing is sent.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"tippani/internal/abs"
	"tippani/internal/jobs"
)

// audioState is where a listener is with an audiobook, in the shelf's words: "" (not started), "reading" (listening,
// with a percent) or "completed".
type audioState struct {
	Status  string
	Percent int
}

// audioStateOf is what ABS says about p: finished, partway (at least 1% in) or not started. A record with no time
// listened is not started.
func audioStateOf(p *abs.Progress) audioState {
	if p == nil {
		return audioState{}
	}
	if p.Finished {
		return audioState{"completed", 100}
	}
	frac := 0.0
	if p.Duration > 0 {
		frac = p.CurrentTime / p.Duration
	}
	pct := int(math.Round(frac * 100))
	pct = max(0, min(pct, 99))
	if pct > 0 || p.CurrentTime > 0 {
		return audioState{"reading", max(pct, 1)}
	}
	return audioState{}
}

// same: two states mean the same thing when the status is the same and, while listening, so is the percent.
func (a audioState) same(b audioState) bool {
	return a.Status == b.Status && (a.Status != "reading" || a.Percent == b.Percent)
}

// absDay is a day in the server's own time zone, as the shelf dates a read.
func absDay(ms int64) string { return time.UnixMilli(ms).Format("2006-01-02") }

func (r *absRun) syncProgress(ctx context.Context) error {
	s := r.s
	me, err := r.cl.MyProgress(ctx)
	if err != nil {
		return err
	}
	byItem := map[string]*abs.Progress{}
	for i := range me {
		byItem[me[i].ItemID] = &me[i]
	}
	editions, err := s.absEditions(r.uid)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	for i, e := range editions {
		if e.State != "linked" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if r.stopping() {
			r.res.Stopped = true
			return nil
		}
		if err := r.syncOne(ctx, e, byItem[e.ItemID]); err != nil {
			if fatal(err) {
				return err
			}
			r.res.Failed++
			r.logf(jobs.LevelWarn, "progress of item %s was left as it was: %s", e.ItemID, absWords(err))
		}
		r.progress(i+1, len(editions))
	}
	return nil
}

func (r *absRun) syncOne(ctx context.Context, e absEdition, p *abs.Progress) error {
	s := r.s
	var shelf audioState
	err := s.Store.DB.QueryRow(`SELECT audio_status, audio_progress FROM books WHERE id = ? AND user_id = ?`, e.BookID, r.uid).
		Scan(&shelf.Status, &shelf.Percent)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	now := audioStateOf(p)
	var base *audioState
	if e.HasBase {
		base = &audioState{e.BaseStatus, e.BaseProg}
	}

	agreed := base
	absChanged := now.Status != ""
	if base != nil {
		absChanged = !now.same(*base)
	}
	shelfChanged := base != nil && !shelf.same(*base)
	switch {
	case absChanged && !now.same(shelf):
		// ABS changed, alone or with the shelf: it wins.
		if err := s.absToShelf(r.uid, e.BookID, now, p); err != nil {
			return err
		}
		r.res.ToShelf++
		agreed = &now
	case shelfChanged && !shelf.same(now):
		sent, err := r.toABS(ctx, e.ItemID, p, shelf)
		if err != nil {
			return err
		}
		if sent {
			r.res.ToABS++
			agreed = &shelf
		} else {
			// NOTHING TO SEND (paused, abandoned), so what both sides agree on is what ABS still says, not the shelf's
			// word. The app's progress_sync.dart records the shelf's state here, and then the next run sees ABS differ
			// from that base, takes it as an ABS change and puts it on the shelf: a pause lasts exactly one run. Keeping
			// ABS's own state as the base leaves the pause alone until ABS really moves, and then ABS wins as it should.
			agreed = &now
		}
	default:
		if now.same(shelf) {
			agreed = &now
		} else if base == nil {
			agreed = &now
		}
	}
	if agreed == nil {
		return nil
	}
	_, err = s.Store.DB.Exec(`UPDATE abs_editions SET has_base = 1, base_status = ?, base_progress = ? WHERE id = ?`,
		agreed.Status, agreed.Percent, e.ID)
	return err
}

// absToShelf puts ABS's state on the book's audiobook side through the status machine. A finish brought in from ABS is
// dated with the day ABS has for it, not today's.
func (s *Server) absToShelf(uid, bookID int64, st audioState, p *abs.Progress) error {
	c := statusChange{Status: st.Status, Progress: st.Percent, Format: FormatAudio}
	today := time.Now().Format("2006-01-02")
	switch st.Status {
	case StatusReading:
		if p != nil && p.StartedAt > 0 {
			c.StartedAt = absDay(p.StartedAt)
		}
	case StatusCompleted:
		c.FinishedAt = today
		if p != nil {
			if p.StartedAt > 0 {
				c.StartedAt = absDay(p.StartedAt)
			}
			if p.FinishedAt > 0 {
				c.FinishedAt = absDay(p.FinishedAt)
			}
		}
	}
	if msg := c.validate("book", ""); msg != "" {
		return errors.New(msg)
	}
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var from string
	if err := tx.QueryRow(`SELECT audio_status FROM books WHERE id = ? AND user_id = ?`, bookID, uid).Scan(&from); err != nil {
		return err
	}
	if st.Status == StatusReading && c.StartedAt == "" {
		// A read that is already open keeps its start date; one that is not starts today.
		var open int
		if err := tx.QueryRow(`SELECT count(*) FROM work_reads WHERE user_id = ? AND kind = 'book' AND work_id = ? AND outcome = ? AND format = ?`,
			uid, bookID, ReadOpen, FormatAudio).Scan(&open); err != nil {
			return err
		}
		if open == 0 || from == StatusCompleted {
			c.StartedAt = today
		}
	}
	if !statusTransitionAllowed("book", "", from, c.Status) {
		return fmt.Errorf("a completed audiobook can only be started again or cleared")
	}
	if err := applyStatusChange(tx, "book", "", uid, bookID, from, c); err != nil {
		return err
	}
	if st.Status == StatusReading {
		// Starting again from a finish begins at 0 in the machine; ABS says how far in it is.
		if _, err := tx.Exec(`UPDATE books SET audio_progress = ? WHERE id = ? AND user_id = ?`, st.Percent, bookID, uid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// toABS puts the shelf's state on ABS. False, with no error, when there is nothing to send for that status.
func (r *absRun) toABS(ctx context.Context, itemID string, p *abs.Progress, shelf audioState) (bool, error) {
	switch shelf.Status {
	case StatusCompleted:
		yes := true
		return true, r.cl.SetProgress(ctx, itemID, abs.ProgressPatch{Finished: &yes})
	case StatusNone:
		if p == nil || p.ID == "" {
			return false, nil
		}
		return true, r.cl.ResetProgress(ctx, p.ID)
	case StatusReading:
		duration := 0.0
		if p != nil {
			duration = p.Duration
		}
		if duration <= 0 {
			d, err := r.cl.Item(ctx, itemID)
			if err != nil {
				return false, err
			}
			duration = d.Duration
		}
		if duration <= 0 {
			return false, nil
		}
		// Started at 0% is nothing to send: ABS would keep a record with currentTime 0, which it reads back as not
		// started, and the next run would take that as ABS clearing the shelf's reading status.
		if shelf.Percent <= 0 {
			return false, nil
		}
		no, at := false, duration*float64(shelf.Percent)/100
		return true, r.cl.SetProgress(ctx, itemID, abs.ProgressPatch{Finished: &no, CurrentTime: &at, Duration: &duration})
	}
	return false, nil
}
