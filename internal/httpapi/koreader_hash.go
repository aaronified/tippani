package httpapi

// THE PARTIAL MD5 THAT LINKS A KOREADER'S FILE TO A WORK (ADR-0972). KOReader names a book by a hash
// of about twelve kilobytes of it (internal/koreader). Tippani works that hash out for each ebook a
// work keeps in a library folder, so a position or a note arriving under a hash finds its book, and
// a book put on a device's shelf can be told to the device by the hash it will compute itself.
//
// Computed when a mounted ebook is attached (the bytes are already in hand), and lazily for a file
// attached before this existed, the first time something asks. What is kept is the hash with the size
// and modification time it was taken at, so a later look is a stat and not a read, and a file changed
// on the NAS is hashed again. Nothing here runs on a timer and nothing writes to a mount.

import (
	"bytes"
	"database/sql"
	"path"

	"tippani/internal/importer"
	"tippani/internal/koreader"
	"tippani/internal/mount"
	"tippani/internal/olog"
)

// koFormats are the ebook formats a KOReader opens, with the media type each is served as.
var koFormats = map[string]string{
	importer.SourceFormatEPUB: "application/epub+zip",
	importer.SourceFormatPDF:  "application/pdf",
	importer.SourceFormatMOBI: "application/x-mobipocket-ebook",
}

// koSweepLimit bounds how many files one lazy look hashes, so a first look at a library of thousands
// is spread over several requests instead of holding one for minutes.
const koSweepLimit = 200

// koFile is one ebook a work keeps in a library folder.
type koFile struct {
	SourceID int64
	BookID   int64
	Title    string
	Authors  string
	Format   string
	Mount    string
	Rel      string
	MD5      string
	MD5Size  int64
	MD5Mtime int64
}

const koFileCols = `ws.id, b.id, b.title, COALESCE(b.author, ''), ws.format, ws.mount_id, ws.path, ws.ko_md5, ws.ko_md5_size, ws.ko_md5_mtime`

func scanKoFile(row interface{ Scan(...any) error }) (koFile, error) {
	var f koFile
	err := row.Scan(&f.SourceID, &f.BookID, &f.Title, &f.Authors, &f.Format, &f.Mount, &f.Rel, &f.MD5, &f.MD5Size, &f.MD5Mtime)
	return f, err
}

// koFileFor is a book's ebook in a library folder, if it has one the reader owns.
func (s *Server) koFileFor(uid, bookID int64) (koFile, bool) {
	f, err := scanKoFile(s.Store.DB.QueryRow(`
		SELECT `+koFileCols+` FROM work_sources ws JOIN books b ON b.id = ws.subject_id AND b.user_id = ws.user_id
		WHERE ws.user_id = ? AND ws.subject = 'book' AND ws.subject_id = ? AND ws.role = 'text'
		  AND ws.origin = 'mount' AND ws.path != '' AND ws.format IN ('epub', 'pdf', 'mobi')`, uid, bookID))
	return f, err == nil
}

// koRecordHash stores a hash on its source row and links the kept positions that were waiting for it.
// A file that changed has a new hash, so the positions of the old bytes stop pointing at this book.
func (s *Server) koRecordHash(uid int64, f koFile, md5 string, size, mtime int64) {
	if _, err := s.Store.DB.Exec(
		`UPDATE work_sources SET ko_md5 = ?, ko_md5_size = ?, ko_md5_mtime = ? WHERE id = ? AND user_id = ?`,
		md5, size, mtime, f.SourceID, uid); err != nil {
		olog.Printf("[koreader] could not keep the hash of source %d: %v", f.SourceID, err)
		return
	}
	s.koLinkProgress(uid, f.BookID, md5)
}

func (s *Server) koLinkProgress(uid, bookID int64, md5 string) {
	if _, err := s.Store.DB.Exec(
		`UPDATE koreader_progress SET book_id = NULL WHERE user_id = ? AND book_id = ? AND doc != ?`, uid, bookID, md5); err != nil {
		olog.Printf("[koreader] could not unlink old positions of book %d: %v", bookID, err)
	}
	if _, err := s.Store.DB.Exec(
		`UPDATE koreader_progress SET book_id = ? WHERE user_id = ? AND doc = ?`, bookID, uid, md5); err != nil {
		olog.Printf("[koreader] could not link positions to book %d: %v", bookID, err)
	}
}

// koHashOfBytes is the hash of a file whose bytes the caller already holds: an attach reads the
// whole file to cut its context, so hashing it costs nothing more.
func koHashOfBytes(data []byte) (string, error) {
	return koreader.PartialMD5(bytes.NewReader(data), int64(len(data)))
}

// koEnsure answers the file's current partial MD5 and size, reading it only when it has not been
// hashed or has changed since (size and modification time). ok is false when the folder or the file
// is not there, which is what "missing" means to a shelf.
func (s *Server) koEnsure(uid int64, f koFile) (md5 string, size int64, ok bool) {
	root, _, err := s.mountByID(f.Mount)
	if err != nil {
		return "", 0, false
	}
	size, mtime, err := root.Stat(f.Rel)
	if err != nil {
		return "", 0, false
	}
	if f.MD5 != "" && f.MD5Size == size && f.MD5Mtime == mtime {
		return f.MD5, size, true
	}
	md5, err = koHashFile(root, f.Rel)
	if err != nil {
		olog.Printf("[koreader] hashing %s: %v", f.Rel, err)
		return "", 0, false
	}
	s.koRecordHash(uid, f, md5, size, mtime)
	return md5, size, true
}

func koHashFile(root *mount.Root, rel string) (string, error) {
	rd, size, err := root.OpenReader(rel)
	if err != nil {
		return "", err
	}
	defer rd.Close()
	return koreader.PartialMD5(rd, size)
}

// koSweep hashes the reader's mounted ebooks that have no hash yet, at most koSweepLimit of them.
func (s *Server) koSweep(uid int64) {
	rows, err := s.Store.DB.Query(`
		SELECT `+koFileCols+` FROM work_sources ws JOIN books b ON b.id = ws.subject_id AND b.user_id = ws.user_id
		WHERE ws.user_id = ? AND ws.subject = 'book' AND ws.role = 'text' AND ws.origin = 'mount' AND ws.path != ''
		  AND ws.format IN ('epub', 'pdf', 'mobi') AND ws.ko_md5 = ''
		ORDER BY ws.id LIMIT ?`, uid, koSweepLimit)
	if err != nil {
		olog.Printf("[koreader] listing unhashed files: %v", err)
		return
	}
	var todo []koFile
	for rows.Next() {
		if f, err := scanKoFile(rows); err == nil {
			todo = append(todo, f)
		}
	}
	rows.Close()
	for _, f := range todo {
		s.koEnsure(uid, f)
	}
}

// koBookForDoc is the book of the reader's whose file has this hash. cached only looks at hashes
// already kept; otherwise a miss first hashes what is still unhashed and looks again.
func (s *Server) koBookForDoc(uid int64, doc string, cached bool) (int64, bool) {
	find := func() (int64, bool) {
		var id int64
		err := s.Store.DB.QueryRow(`
			SELECT ws.subject_id FROM work_sources ws JOIN books b ON b.id = ws.subject_id AND b.user_id = ws.user_id
			WHERE ws.user_id = ? AND ws.subject = 'book' AND ws.ko_md5 = ? ORDER BY ws.id LIMIT 1`, uid, doc).Scan(&id)
		return id, err == nil
	}
	if id, ok := find(); ok || cached {
		return id, ok
	}
	s.koSweep(uid)
	return find()
}

// koBookRow is the book a hash names, for a response.
func (s *Server) koBookRow(uid, id int64) (title, authors string, err error) {
	err = s.Store.DB.QueryRow(`SELECT title, COALESCE(author, '') FROM books WHERE id = ? AND user_id = ?`, id, uid).Scan(&title, &authors)
	if err == sql.ErrNoRows {
		return "", "", err
	}
	return
}

// koFilename is what a device is told to call the file: the last part of its path in the library
// folder, never the path.
func koFilename(rel string) string { return path.Base(rel) }
