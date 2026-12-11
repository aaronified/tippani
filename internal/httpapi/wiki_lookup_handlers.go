package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"tippani/internal/metadata"
	"tippani/internal/olog"
)

// GET /lookup/wiki?q=<text>&lang=<code>&work_id=<movie id> (ADR-0971): what a
// phrase means on Wikipedia and, for a work, on its own Fandom wiki.
//
// A READER'S LOOKUP, NOT A SUPPLIER'S: nothing is written, and nothing here is
// credited to a field. The phone asks it for the word or the name a reader is
// looking at.
//
// AN UPSTREAM THAT DOES NOT ANSWER IS A NULL, NEVER A 5XX. Offline mode, a wiki
// being down and a wiki having nothing all look the same to the reader — nothing
// to show on that side — and the other side still answers. The failure is a
// trace line, not a coded error: it is the ordinary case for a lookup nobody
// scheduled, and TIPPANI_OFFLINE makes every outbound call fail this way on purpose.
//
// work_id IS A MOVIE, SHOW OR GAME ID: the table that stores a work's Fandom wiki.
// Another reader's id is 404, as everywhere, and the wiki is the one fandomWikiFor
// resolves for re-verify and the picture ladder — the stored one, else a probe
// that is remembered.

const maxWikiQuery = 200

type wikiPageOut struct {
	Title   string `json:"title"`
	Extract string `json:"extract"`
	URL     string `json:"url"`
	Image   string `json:"image"`
}

type fandomPageOut struct {
	Wiki string `json:"wiki"`
	wikiPageOut
}

func (s *Server) handleWikiLookup(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeErr(w, http.StatusBadRequest, "q is required")
		return
	}
	if utf8.RuneCountInString(q) > maxWikiQuery {
		writeErr(w, http.StatusBadRequest, "q is too long (max 200 characters)")
		return
	}
	lang := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang")))
	if lang == "" {
		lang = "en"
	}
	if !metadata.ValidWikiLang(lang) {
		writeErr(w, http.StatusBadRequest, "lang is not a Wikipedia language code")
		return
	}
	uid := userID(r)
	var workID int64
	var work storedMovie
	if raw := strings.TrimSpace(r.URL.Query().Get("work_id")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, http.StatusBadRequest, "work_id must be a work's id")
			return
		}
		work, err = s.readStoredMovie(uid, id)
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		if err != nil {
			codedError(w, r, olog.CodeMetaLookupFailed, "reading the work for a wiki lookup", err)
			return
		}
		workID = id
	}
	olog.Tracef("[meta] handleWikiLookup uid=%d lang=%s work=%d", uid, lang, workID)

	ctx := r.Context()
	out := map[string]any{"wikipedia": nil, "fandom": nil}
	if p, err := metadata.WikipediaLookup(ctx, lang, q); err != nil {
		olog.Tracef("[meta] wiki lookup: wikipedia did not answer: %v", err)
	} else if p != nil {
		out["wikipedia"] = wikiPageOut{p.Title, p.Extract, p.URL, p.Image}
	}
	if workID != 0 && ctx.Err() == nil {
		wiki, _ := s.fandomWikiFor(ctx, uid, workID, work.fandomWiki, work.title, work.series)
		if wiki != "" {
			if p, err := metadata.FandomLookup(ctx, wiki, q); err != nil {
				olog.Tracef("[meta] wiki lookup: fandom %s did not answer: %v", wiki, err)
			} else if p != nil {
				out["fandom"] = fandomPageOut{wiki, wikiPageOut{p.Title, p.Extract, p.URL, p.Image}}
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}
