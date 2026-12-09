package httpapi

// The reader's own ratings of a work, and the ones inherited from where it came (ADR-0956).
//
// TIPPANI'S RATING IS FINAL. A work has two of the reader's own, one for the book and one for the audiobook, each in half
// stars from 0 to 10 (0 is none). Where the reader has not rated, the rating a source holds is INHERITED: shown, marked as
// inherited, and never copied into the reader's own, so it follows the source until the reader rates the work and is gone
// the moment they do. Today the one source is Grimmory (grimmory_editions); Audiobookshelf has no rating of a user's own,
// so an audiobook rating is inherited only from a Grimmory audiobook and otherwise lives in Tippani alone.
//
// The shape, on a book's list row (so also GET /sync/changes) and its detail:
//
//	"ratings": {"book":  {"own": 0..10 | null, "inherited": {"value": 1..10, "source": "grimmory"} | null},
//	            "audio": {"own": 0..10 | null, "inherited": {...} | null}}
//
// `own` is null for none, never 0. `inherited` is null whenever `own` is set. The reader's own is written only by
// PUT /books/{id}/ratings, a route of its own like the status one, so an ordinary save of a book can never rewrite it.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"

	"tippani/internal/olog"
)

// ratingInherited is a rating a source holds, in half stars, and which source.
type ratingInherited struct {
	Value  int    `json:"value"`
	Source string `json:"source"`
}

// ratingSide is the rating of one form of a work.
type ratingSide struct {
	Own       *int             `json:"own"`
	Inherited *ratingInherited `json:"inherited"`
}

// bookRatings is both forms' ratings; the zero value is "no rating of either kind", which marshals as nulls.
type bookRatings struct {
	Book  ratingSide `json:"book"`
	Audio ratingSide `json:"audio"`
}

// inheritedHalfStars turns what a Grimmory edition holds into half stars from 1 to 10, or 0 for none.
//
// It is the reader's OWN Grimmory rating, personal (a whole number in the scale they said, 5 or 10; 0 and absent are none),
// and nothing else. Until they say the scale nothing is inherited, because a whole number whose range is not known cannot be
// turned into half stars. The public ratings of the sites Grimmory looks a book up on are NOT a stand-in for it: they are
// provider ratings, kept and shown as such (provider_ratings, 0104, ADR-0963). The owner, 9 December 2026: "Public rating can
// be added in Tippani, as provider ratings. Will come via grimmory".
func inheritedHalfStars(personal *int, scale int) int {
	if (scale == 5 || scale == 10) && personal != nil && *personal > 0 {
		v := *personal
		if scale == 5 {
			v *= 2
		}
		return min(v, 10)
	}
	return 0
}

// bookRatings maps book id -> its ratings, for the reader's books or the ones named (nil: all), in one query. The one
// Grimmory book linked to a work gives its rating to the book form unless it holds only an audiobook file, which gives it to
// the audiobook form: Grimmory keeps one rating for a book, and a book that is held as both an ebook and an audiobook is
// rated as the book.
func (s *Server) bookRatings(uid int64, only []int64) (map[int64]bookRatings, error) {
	onlyClause, onlyArgs := onlyIDs("b.id", only)
	rows, err := s.Store.DB.Query(`SELECT b.id, b.rating_book, b.rating_audio, e.personal_rating, COALESCE(c.rating_scale, 0),
		EXISTS(SELECT 1 FROM grimmory_formats f WHERE f.edition_id = e.id AND f.format <> 'audiobook'),
		EXISTS(SELECT 1 FROM grimmory_formats f WHERE f.edition_id = e.id AND f.format = 'audiobook'),
		e.id IS NOT NULL
		FROM books b
		LEFT JOIN grimmory_editions e ON e.book_id = b.id AND e.user_id = b.user_id AND e.state = 'linked'
		LEFT JOIN grimmory_connections c ON c.user_id = b.user_id
		WHERE b.user_id = ?`+onlyClause+` ORDER BY b.id, e.id`, append([]any{uid}, onlyArgs...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bookRatings{}
	for rows.Next() {
		var id int64
		var own, ownAudio, scale int
		var personal sql.NullInt64
		var hasText, hasAudio, linked bool
		if err := rows.Scan(&id, &own, &ownAudio, &personal, &scale, &hasText, &hasAudio, &linked); err != nil {
			olog.Warnf(olog.CodeBookRowScan, "[book] rating row scan failed: %v", err)
			continue
		}
		r, seen := out[id]
		if !seen {
			if own > 0 {
				r.Book.Own = &own
			}
			if ownAudio > 0 {
				r.Audio.Own = &ownAudio
			}
		}
		if linked {
			var p *int
			if personal.Valid {
				v := int(personal.Int64)
				p = &v
			}
			if v := inheritedHalfStars(p, scale); v > 0 {
				side := &r.Book
				if hasAudio && !hasText {
					side = &r.Audio
				}
				if side.Own == nil && side.Inherited == nil {
					side.Inherited = &ratingInherited{Value: v, Source: "grimmory"}
				}
			}
		}
		out[id] = r
	}
	return out, rows.Err()
}

// ratingValue reads one side of a PUT /books/{id}/ratings body. absent: the key was not sent (keep what is stored). A
// JSON null clears. Anything else must be a whole number of half stars from 0 to 10, and 0 clears.
func ratingValue(raw json.RawMessage) (value int, absent bool, problem string) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return 0, true, ""
	}
	if string(bytes.TrimSpace(raw)) == "null" {
		return 0, false, ""
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err != nil || f != math.Trunc(f) || f < 0 || f > 10 {
		return 0, false, "A rating is a whole number of half stars from 0 to 10 (10 is five stars). Send null or 0 to clear it."
	}
	return int(f), false, ""
}

// handleSetBookRatings is PUT /books/{id}/ratings {"book": 0..10|null, "audio": 0..10|null}: an absent key keeps what is
// stored, null or 0 clears it. It answers with the book, as the status route does.
func (s *Server) handleSetBookRatings(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid book id")
		return
	}
	var req struct {
		Book  json.RawMessage `json:"book"`
		Audio json.RawMessage `json:"audio"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	book, noBook, msg := ratingValue(req.Book)
	if msg == "" {
		var audio int
		var noAudio bool
		audio, noAudio, msg = ratingValue(req.Audio)
		if msg == "" {
			if noBook && noAudio {
				writeErr(w, http.StatusBadRequest, "Send a book rating, an audiobook rating, or both.")
				return
			}
			uid := userID(r)
			// The reader's books only: another reader's id changes nothing and is told it is not there.
			res, err := s.Store.DB.Exec(`UPDATE books SET
				rating_book  = CASE WHEN ? THEN rating_book  ELSE ? END,
				rating_audio = CASE WHEN ? THEN rating_audio ELSE ? END
				WHERE id = ? AND user_id = ?`, noBook, book, noAudio, audio, id, uid)
			if err != nil {
				internalError(w, r, "set ratings", err)
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				writeErr(w, http.StatusNotFound, "book not found")
				return
			}
			b, err := s.fetchBook(uid, id)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					writeErr(w, http.StatusNotFound, "book not found")
					return
				}
				internalError(w, r, "set ratings: fetch book", err)
				return
			}
			writeJSON(w, http.StatusOK, b)
			return
		}
	}
	writeErr(w, http.StatusBadRequest, msg)
}

// ratingScaleWords says in plain words what is inherited from Grimmory while the reader has not yet said how many
// stars Grimmory's own rating counts to.
func ratingScaleWords(scale int) string {
	if scale == 5 || scale == 10 {
		return fmt.Sprintf("Your own Grimmory rating is read as out of %d.", scale)
	}
	return "Nothing is taken from Grimmory as your rating until you say how many stars your own Grimmory rating counts to. The ratings of the sites it looks books up on are kept as provider ratings, not as yours."
}
