package httpapi

// Where in an audiobook a book highlight was said (ADR-0943, API revision 17).
//
// A highlight bookmarked from an audiobook keeps the portion the reader selected: when it starts and ends (seconds into
// the audiobook), the chapter it starts in, the chapter it ends in when that is another one, and the Audiobookshelf item
// the seconds were measured in. "Play from here" in the phone app reads the start as a number.
//
// ONE OBJECT, NOT SEVEN FIELDS, because the whole thing is written and cleared together and because an old client that
// has never heard of it sends none of it. The rule the other revisions' hazard notes ask for (see revisions 5, 7 and 8 in
// capabilities_handler.go: every PUT here is full-state, so a client that omits a field clears it) is therefore:
//
//	"audio" absent or null   leave what is stored exactly as it is
//	"audio": {"clear": true} remove it
//	"audio": {"start": ...}  replace it, all of it
//
// Every shipped client, including the web app, sends no `audio`, so none of them can wipe a time they cannot see.

import (
	"database/sql"
	"fmt"
	"math"
)

// audioReq is the request half. Pointers tell "not sent" from zero: second 0 and chapter index 0 are real answers.
type audioReq struct {
	Clear      bool          `json:"clear"`
	Start      *float64      `json:"start"`
	End        *float64      `json:"end"`
	ItemID     string        `json:"item_id"`
	Chapter    *audioChapter `json:"chapter"`
	EndChapter *audioChapter `json:"end_chapter"`
}

// audioChapter is Audiobookshelf's own chapter: its 0-based index and the title it gave.
type audioChapter struct {
	Index *int   `json:"index"`
	Title string `json:"title"`
}

// quoteAudio is the response half, present only when the highlight has a position.
type quoteAudio struct {
	Start      float64          `json:"start"`
	End        *float64         `json:"end,omitempty"`
	ItemID     string           `json:"item_id,omitempty"`
	Chapter    *audioChapterOut `json:"chapter,omitempty"`
	EndChapter *audioChapterOut `json:"end_chapter,omitempty"`
}

type audioChapterOut struct {
	Index int    `json:"index"`
	Title string `json:"title"`
}

const (
	// A year of audio. Nothing is longer, and a number past it is a unit mistake (milliseconds) worth saying so.
	audioMaxSeconds = 365 * 24 * 3600
	audioMaxIndex   = 100000
)

// audioCols is what the INSERT and UPDATE bind, in the column order of audioSet.
type audioCols struct {
	start, end         any
	chapterNo, chapter any
	endNo, endChapter  any
	itemID             string
}

// audioSetSQL is the assignment list the update and the create share; args() matches it.
const audioSetSQL = `audio_start = ?, audio_end = ?, audio_chapter_no = ?, audio_chapter = ?,
		       audio_end_chapter_no = ?, audio_end_chapter = ?, audio_item_id = ?`

func (c audioCols) args() []any {
	return []any{c.start, c.end, c.chapterNo, c.chapter, c.endNo, c.endChapter, c.itemID}
}

// plan validates the request. write is false for an absent or null `audio`, which must leave the columns alone.
func (a *audioReq) plan() (cols audioCols, write bool, problem string) {
	if a == nil {
		return cols, false, ""
	}
	if a.Clear {
		return audioCols{chapter: "", endChapter: ""}, true, ""
	}
	if a.Start == nil {
		return cols, false, "audio needs a start time in seconds, or clear: true to remove it"
	}
	start := *a.Start
	if math.IsNaN(start) || math.IsInf(start, 0) || start < 0 {
		return cols, false, "audio start must be a number of seconds, zero or more"
	}
	if start > audioMaxSeconds {
		return cols, false, "audio start is longer than a year; it is in seconds, not milliseconds"
	}
	cols.start = start
	if a.End != nil {
		end := *a.End
		if math.IsNaN(end) || math.IsInf(end, 0) || end < 0 {
			return cols, false, "audio end must be a number of seconds, zero or more"
		}
		if end > audioMaxSeconds {
			return cols, false, "audio end is longer than a year; it is in seconds, not milliseconds"
		}
		if end < start {
			return cols, false, "audio end cannot be before the start"
		}
		cols.end = end
	}
	var ok bool
	if a.ItemID, ok = trimCap(a.ItemID, 128); !ok {
		return cols, false, "audio item_id too long (max 128 characters)"
	}
	cols.itemID = a.ItemID
	cols.chapter, cols.endChapter = "", ""
	startIdx := -1
	if a.Chapter != nil {
		idx, title, msg := a.Chapter.check("chapter")
		if msg != "" {
			return cols, false, msg
		}
		startIdx = idx
		cols.chapterNo, cols.chapter = idx, title
	}
	if a.EndChapter != nil {
		if a.Chapter == nil {
			return cols, false, "audio end_chapter needs a chapter (where the portion starts)"
		}
		idx, title, msg := a.EndChapter.check("end_chapter")
		if msg != "" {
			return cols, false, msg
		}
		if idx < startIdx {
			return cols, false, "audio end_chapter cannot come before the chapter it starts in"
		}
		// Only when different: the same chapter twice is one fact said twice, and a reader must be able to
		// tell "ends in the same chapter" from the stored shape alone.
		if idx != startIdx {
			cols.endNo, cols.endChapter = idx, title
		}
	}
	return cols, true, ""
}

func (c *audioChapter) check(name string) (int, string, string) {
	if c.Index == nil {
		return 0, "", fmt.Sprintf("audio %s needs its index", name)
	}
	if *c.Index < 0 || *c.Index > audioMaxIndex {
		return 0, "", fmt.Sprintf("audio %s index must be zero or more", name)
	}
	title, ok := trimCap(c.Title, 256)
	if !ok {
		return 0, "", fmt.Sprintf("audio %s title too long (max 256 characters)", name)
	}
	return *c.Index, title, ""
}

// audioSelect is the column list every read of a highlight appends, and audioScan the matching scan targets.
const audioSelect = `a.audio_start, a.audio_end, a.audio_chapter_no, a.audio_chapter,
		       a.audio_end_chapter_no, a.audio_end_chapter, a.audio_item_id`

type audioScan struct {
	start, end        sql.NullFloat64
	chapterNo, endNo  sql.NullInt64
	chapter, endTitle string
	itemID            string
}

func (s *audioScan) dest() []any {
	return []any{&s.start, &s.end, &s.chapterNo, &s.chapter, &s.endNo, &s.endTitle, &s.itemID}
}

// value is nil for a highlight with no audio position, so the JSON key is left out and an older reader sees what it
// always saw.
func (s *audioScan) value() *quoteAudio {
	if !s.start.Valid {
		return nil
	}
	out := &quoteAudio{Start: s.start.Float64, ItemID: s.itemID}
	if s.end.Valid {
		e := s.end.Float64
		out.End = &e
	}
	if s.chapterNo.Valid {
		out.Chapter = &audioChapterOut{Index: int(s.chapterNo.Int64), Title: s.chapter}
	}
	if s.endNo.Valid {
		out.EndChapter = &audioChapterOut{Index: int(s.endNo.Int64), Title: s.endTitle}
	}
	return out
}
