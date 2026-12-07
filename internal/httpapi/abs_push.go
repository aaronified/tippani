package httpapi

// AN EDIT GOES BACK TO AUDIOBOOKSHELF (ADR-0949). When the reader changes a book that is linked to an Audiobookshelf item,
// the fields they changed, and a cover they put in, are sent on to that item as the reader. Only what changed is sent:
// a field the save left alone is not named, so ABS keeps whatever it has for it.
//
// BEST EFFORT, AND NEVER THE SAVE'S PROBLEM. The edit is already kept here when this runs, so an Audiobookshelf that is
// down, offline mode, a sign-in that has lapsed, or an account that may not update items is a line in the system log
// (TIP-ABS-001) and nothing else. The reader's own library is the record; ABS is told.

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"tippani/internal/abs"
	"tippani/internal/metadata"
	"tippani/internal/olog"
	"tippani/internal/outbound"
)

// absPushTimeout bounds the whole push, so a stuck Audiobookshelf cannot hold a save open.
const absPushTimeout = 20 * time.Second

// absMetadataPatch turns the fields a save changed into ABS's metadata object, from the book as it is now. A field ABS
// has no place for (links, pages) is left out.
func absMetadataPatch(b *bookDetail, changed []string) map[string]any {
	out := map[string]any{}
	for _, f := range changed {
		switch f {
		case "title":
			out["title"] = b.Title
		case "subtitle":
			out["subtitle"] = b.Subtitle
		case "author":
			names := []map[string]any{}
			for _, n := range metadata.SplitCredits(b.Author, metadata.DefaultCreditSeps) {
				if n = strings.TrimSpace(n); n != "" {
					names = append(names, map[string]any{"name": n})
				}
			}
			out["authors"] = names
		case "description":
			out["description"] = b.Description
		case "isbn":
			out["isbn"] = b.ISBN
		case "publisher":
			out["publisher"] = b.Publisher
		case "published_year":
			if b.PublishedYear > 0 {
				out["publishedYear"] = strconv.Itoa(b.PublishedYear)
			} else {
				out["publishedYear"] = nil
			}
		case "genres":
			g := b.Genres
			if g == nil {
				g = []string{}
			}
			out["genres"] = g
		case "series", "series_index":
			series := []map[string]any{}
			if name := strings.TrimSpace(b.Series); name != "" {
				seq := ""
				if b.SeriesIndex > 0 {
					seq = strconv.FormatFloat(b.SeriesIndex, 'f', -1, 64)
				}
				series = append(series, map[string]any{"name": name, "sequence": seq})
			}
			out["series"] = series
		}
	}
	return out
}

// pushToABS sends [changed] (the names recordEdits uses) and the cover file [cover] (a name under MediaCover, "" for
// none) of one book to every Audiobookshelf item linked to it.
func (s *Server) pushToABS(uid, bookID int64, changed []string, cover string) {
	if outbound.Off() {
		return
	}
	conn, err := s.absConnOf(uid)
	if err != nil || conn == nil || conn.NeedsLogin {
		return
	}
	rows, err := s.Store.DB.Query(`SELECT item_id FROM abs_editions WHERE user_id = ? AND book_id = ? AND state = 'linked'`, uid, bookID)
	if err != nil {
		return
	}
	var items []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			items = append(items, id)
		}
	}
	rows.Close()
	if len(items) == 0 {
		return
	}
	var patch map[string]any
	if len(changed) > 0 {
		b, err := s.fetchBook(uid, bookID)
		if err != nil {
			return
		}
		patch = absMetadataPatch(b, changed)
	}
	var pic []byte
	if cover != "" && coverFile.MatchString(cover) {
		pic, _ = os.ReadFile(filepath.Join(s.coversDir(), cover))
	}
	if len(patch) == 0 && len(pic) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), absPushTimeout)
	defer cancel()
	cl := s.absClientFor(conn)
	for _, item := range items {
		var err error
		if len(patch) > 0 {
			err = cl.UpdateMetadata(ctx, item, patch)
		}
		if err == nil && len(pic) > 0 {
			err = cl.SetCover(ctx, item, cover, pic)
		}
		if err != nil {
			if abs.KindOf(err) == abs.Unauthorised {
				s.absNeedsLogin(uid)
			}
			olog.Warnf(olog.CodeABSPush, "[abs] book %d was not sent to item %s: %s", bookID, item, abs.Words(err))
		}
	}
}
