package httpapi

// Context for the quotes a work gained AFTER its file was attached.
//
// Context is cut from a file on attach, and was otherwise cut only when the reader found
// and pressed "rescan" on that work's Source files row. So every highlight imported, and
// every line typed, after the file arrived had no context, no proposed time or place, and
// nothing anywhere saying why: Checks' Locators section simply did not list it (#58). A
// reader who attaches a book once and keeps importing its highlights hit that every time.
//
// THE CATCH-UP RUNS WHEN A SCREEN ASKS FOR WHAT IT IS ABOUT TO DRAW, which is the one
// kind of work the app starts by itself ("the app's own lookup"): the Locators and
// Corrections sections of Checks read through it. It reads only a file whose work has a
// quote with no context yet, and remembers what it last tried per file, so a quote no
// file holds (a paraphrase, a line from a different cut) is looked for once and not on
// every load. That memory is the process's: after a restart each such file is read once
// more, which costs what the first load after an upgrade costs and nothing after it.
//
// IT IS BOUNDED BY TIME, not by count: a library of hundreds of files fills across a few
// loads rather than holding one request open for minutes. Extraction itself is unchanged
// and still never overwrites a row.

import (
	"hash/fnv"
	"sort"
	"strconv"
	"strings"
	"time"

	"tippani/internal/importer"
	"tippani/internal/olog"
)

// contextFillBudget is how long one load may spend reading files before it answers.
const contextFillBudget = 4 * time.Second

// fillNewContext cuts context for the reader's quotes that have none yet, from the files
// their works already keep. A fill already running (another tab, another section) is not
// waited for: this load answers from what is stored, and the next one sees the rest.
func (s *Server) fillNewContext(uid int64, budget time.Duration) {
	if !s.contextFill.TryLock() {
		return
	}
	defer s.contextFill.Unlock()
	rows, err := s.Store.DB.Query(
		`SELECT id, subject, subject_id, subject_key, format, path, origin, mount_id
		 FROM work_sources WHERE user_id = ? AND pruned_at = '' AND path != '' ORDER BY id`, uid)
	if err != nil {
		olog.Printf("[sources] context catch-up: list files: %v", err)
		return
	}
	type src struct {
		key           sourceKey
		origin, mount string
	}
	var srcs []src
	for rows.Next() {
		var x src
		if rows.Scan(&x.key.id, &x.key.subject, &x.key.subjectID, &x.key.key, &x.key.format, &x.key.path, &x.origin, &x.mount) == nil {
			srcs = append(srcs, x)
		}
	}
	rows.Close()
	deadline := time.Now().Add(budget)
	for _, x := range srcs {
		if time.Now().After(deadline) {
			return
		}
		fp, err := s.pendingContext(uid, x.key)
		if err != nil {
			olog.Printf("[sources] context catch-up: source %d: %v", x.key.id, err)
			continue
		}
		if fp == "" {
			continue
		}
		if last, ok := s.contextTried.Load(x.key.id); ok && last.(string) == fp {
			continue
		}
		// Remembered before the read, so a file that cannot be read now (an unplugged mount)
		// is not retried on every load; a new quote changes the fingerprint and tries again.
		s.contextTried.Store(x.key.id, fp)
		var data []byte
		if x.origin == "mount" {
			data, err = s.readMountedSource(x.mount, x.key.path)
		} else {
			data, err = s.readSourceFile(x.key.path)
		}
		if err != nil {
			continue // the Source files row already says the file is missing
		}
		if _, err := s.extractContext(uid, x.key, data); err != nil {
			olog.Printf("[sources] context catch-up: source %d: %v", x.key.id, err)
		}
	}
}

// pendingContext answers a fingerprint of the quotes of a source's work that the file has
// not yet been asked to place: no context row at all, or (for an ebook) a row stored before
// positions existed. Empty means there is nothing to do. The quote's text is part of it, so
// a quote the reader edits is looked for again.
func (s *Server) pendingContext(uid int64, src sourceKey) (string, error) {
	quotes, err := s.quotesOfSource(uid, src.subject, src.subjectID, src.key)
	if err != nil || len(quotes) == 0 {
		return "", err
	}
	have := map[string]int{}
	rows, err := s.Store.DB.Query(`SELECT subject, item_id, loc_pct, source_id FROM source_context WHERE user_id = ? AND subject = ?`,
		uid, quotes[0].subject)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var sub string
		var id, sid int64
		var pct int
		if rows.Scan(&sub, &id, &pct, &sid) == nil {
			// A row from another file counts as placed; a row from this one without a place
			// counts as pending only where this file could give it one.
			if sid != src.id || pct >= 0 || !ebookFormat(src.format) {
				pct = 0
			}
			have[sub+":"+strconv.FormatInt(id, 10)] = pct
		}
	}
	if err := rows.Close(); err != nil {
		return "", err
	}
	var keys []string
	for _, q := range quotes {
		k := q.subject + ":" + strconv.FormatInt(q.id, 10)
		if pct, ok := have[k]; ok && pct >= 0 {
			continue
		}
		h := fnv.New64a()
		_, _ = h.Write([]byte(q.text))
		keys = append(keys, k+":"+strconv.FormatUint(h.Sum64(), 36))
	}
	sort.Strings(keys)
	return strings.Join(keys, ","), nil
}

func ebookFormat(format string) bool {
	switch format {
	case importer.SourceFormatEPUB, importer.SourceFormatMOBI, importer.SourceFormatPDF:
		return true
	}
	return false
}
