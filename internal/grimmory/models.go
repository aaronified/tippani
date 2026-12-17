package grimmory

import (
	"fmt"
	"strconv"
	"strings"
)

// What a Grimmory server says, kept to the fields Tippani uses. Every reader is forgiving, because Grimmory marks its
// own API unstable: a missing or oddly typed field becomes an empty value instead of an error. Read from the published
// reference (grimmory.org/api) on 9 December 2026, not from a running server.

func str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	}
	return fmt.Sprint(v)
}

func num(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	}
	return 0
}

func obj(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func list(v any) []any {
	if l, ok := v.([]any); ok {
		return l
	}
	return nil
}

// Tokens is the pair Grimmory issues. A credential: never log it.
type Tokens struct {
	Access, Refresh, Username string
}

// Library is one Grimmory library.
type Library struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// File is one file of a book: the book in one format.
type File struct {
	// Format is Grimmory's own `bookType` in lower case: pdf, epub, cbx, fb2, mobi, azw3, audiobook.
	Format string `json:"format"`
	// Extension is the file's own, without a dot and in lower case (epub, cbz, m4b), or empty.
	Extension string `json:"extension"`
	FileName  string `json:"file_name,omitempty"`
	SizeKB    int64  `json:"size_kb,omitempty"`
}

// Book is a book as Grimmory lists it: enough to make a work of, and what it holds for it.
type Book struct {
	ID, LibraryID, Title, Subtitle string
	Authors                        []string
	Publisher, Description         string
	ISBN, Language                 string
	Series                         string
	SeriesIndex                    float64
	Year                           int
	// PublishedDate is the metadata's own date as Grimmory holds it, "2020-05-01" (empty when none). Grimmory's date is a full
	// calendar date, so Year is only its first part; the metadata push compares and records the whole date (ADR-0978).
	PublishedDate string
	Pages         int
	// Locked says which metadata fields the Grimmory user has locked there ("title", "subtitle", "publisher", "published_date",
	// "description", "series_name", "series_number", "isbn_13", "page_count", "categories"; "all" when the whole book is
	// locked). A locked field is never written to (ADR-0978).
	Locked   map[string]bool
	Genres   []string
	Narrator string
	// ThumbnailURL is the cover's address as Grimmory gave it, an absolute URL or a path.
	ThumbnailURL string
	// Files is every format the book is held in, the primary file first, each format once.
	Files []File
	// DurationSeconds is the audiobook's length, 0 when it has none.
	DurationSeconds int64
	// ReadStatus is Grimmory's own word (UNREAD, READING, READ, ...), kept raw.
	ReadStatus string
	// PersonalRating is the rating the Grimmory user gave, in Grimmory's own integer scale (its range is not
	// documented). HasPersonalRating is false when the field was absent or null, which is not a rating of 0.
	PersonalRating    int
	HasPersonalRating bool
	// Rating is a top-level `rating` or `metadata.rating`, which the owner's Grimmory v3.5.1 never sent (every book had it
	// null on 9 December 2026), so it is 0 there. It is kept as read and NOT inherited as the reader's own: the public
	// ratings are ProviderRatings (ADR-0963).
	Rating float64
	// ProviderRatings are the ratings of the sites Grimmory looks the book up on, from its metadata. Empty when there are none.
	ProviderRatings []ProviderRating
	// TextPercent and AudioPercent are how far the reader is, 0 to 100, from the progress object of the book's text formats
	// (epub, pdf, cbx, KOReader, Kobo; the furthest one) and of its audiobook. They are read as a percentage from 0 to 100,
	// which the reference does not say (UNVERIFIED), and 0 when the answer has none. HasTextPercent and HasAudioPercent say
	// whether there was one.
	TextPercent, AudioPercent       float64
	HasTextPercent, HasAudioPercent bool
	Shelves                         []string
	// HasMeta says the answer carried a metadata object, so a list that leaves it out is told from one that has nothing to
	// say. A book without it needs one request of its own before its details can be filled in.
	HasMeta bool
}

// ProviderRating is what one site Grimmory looks a book up on says of it: Goodreads, Hardcover and so on. It is not the
// reader's rating and is never used as a stand-in for it (ADR-0963); it is kept and shown beside the book as what that
// provider thinks. Scale is what the value is out of (5 or 10) and Count how many ratings it is the mean of, 0 when
// Grimmory does not say.
type ProviderRating struct {
	Provider string  `json:"provider"`
	Value    float64 `json:"value"`
	Scale    int     `json:"scale"`
	Count    int     `json:"count"`
}

// providerFields are the metadata ratings Grimmory carries, in the order they are kept, with the scale each is out of and
// the field that holds how many ratings it is the mean of ("" when there is none). Goodreads, Hardcover and Amazon were
// read on the owner's Grimmory v3.5.1 on 9 December 2026 (values like 4.41, out of 5). Audible and Apple Books are out of 5
// by their own sites and the three out of 10 (Douban, Lubimyczytac, RanobeDB) by theirs, but none of those five had a value
// on that server: their scales and field names are UNVERIFIED, from Grimmory's published reference.
var providerFields = []struct {
	provider, field, count string
	scale                  int
}{
	{"goodreads", "goodreadsRating", "goodreadsReviewCount", 5},
	{"hardcover", "hardcoverRating", "hardcoverReviewCount", 5},
	{"amazon", "amazonRating", "amazonReviewCount", 5},
	{"audible", "audibleRating", "audibleReviewCount", 5},
	{"applebooks", "applebooksRating", "applebooksReviewCount", 5},
	{"douban", "doubanRating", "doubanReviewCount", 10},
	{"lubimyczytac", "lubimyczytacRating", "", 10},
	{"ranobedb", "ranobedbRating", "", 10},
}

// providerRatings reads the metadata's ratings, forgivingly: a missing, null or zero value is no rating, and so is one
// above its own scale (a mark that cannot be right is not shown as one).
func providerRatings(meta map[string]any) []ProviderRating {
	var out []ProviderRating
	for _, f := range providerFields {
		v := num(meta[f.field])
		if v <= 0 || v > float64(f.scale) {
			continue
		}
		n := 0
		if f.count != "" {
			n = max(0, int(num(meta[f.count])))
		}
		out = append(out, ProviderRating{Provider: f.provider, Value: v, Scale: f.scale, Count: n})
	}
	return out
}

// Author is the authors as one credit line, as the library keeps them.
func (b Book) Author() string { return strings.Join(b.Authors, ", ") }

// HasAudio says the book has an audiobook file.
func (b Book) HasAudio() bool {
	for _, f := range b.Files {
		if f.Format == "audiobook" {
			return true
		}
	}
	return false
}

// percent reads a progress percentage and keeps it between 0 and 100.
func percent(v any) float64 { return max(0, min(100, num(v))) }

func trimmed(v any) string { return strings.TrimSpace(str(v)) }

func strList(v any) []string {
	var out []string
	for _, x := range list(v) {
		s := ""
		if m, ok := x.(map[string]any); ok {
			s = trimmed(m["name"])
		} else {
			s = trimmed(x)
		}
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// yearOf reads a published date: "2020-05-01", "2020", or the array [2020, 5, 1] a Java date can be written as.
func yearOf(v any) int {
	switch x := v.(type) {
	case string:
		s := strings.TrimSpace(x)
		if len(s) >= 4 {
			if y, err := strconv.Atoi(s[:4]); err == nil && y > 0 {
				return y
			}
		}
	case []any:
		if len(x) > 0 {
			if y := int(num(x[0])); y > 0 {
				return y
			}
		}
	case float64:
		return int(x)
	}
	return 0
}

func fileFrom(j any) (File, bool) {
	m := obj(j)
	f := File{Format: strings.ToLower(trimmed(m["bookType"])), Extension: strings.ToLower(strings.TrimPrefix(trimmed(m["extension"]), ".")),
		FileName: trimmed(m["fileName"]), SizeKB: int64(num(m["fileSizeKb"]))}
	if f.Extension == "" && strings.Contains(f.FileName, ".") {
		f.Extension = strings.ToLower(f.FileName[strings.LastIndex(f.FileName, ".")+1:])
	}
	if f.Format == "" && f.Extension == "" {
		return File{}, false
	}
	if f.Format == "" {
		f.Format = f.Extension
	}
	return f, true
}

// lockFields are the metadata fields Tippani can send, with the name of the lock flag Grimmory's API carries for each.
var lockFields = []struct{ field, flag string }{
	{"title", "titleLocked"}, {"subtitle", "subtitleLocked"}, {"publisher", "publisherLocked"},
	{"published_date", "publishedDateLocked"}, {"description", "descriptionLocked"}, {"series_name", "seriesNameLocked"},
	{"series_number", "seriesNumberLocked"}, {"isbn_13", "isbn13Locked"}, {"page_count", "pageCountLocked"},
	{"categories", "categoriesLocked"},
}

// LockFlag is the name of the metadata flag for a locked field in Grimmory's database ("title" is "title_locked").
func LockFlag(field string) string { return field + "_locked" }

// LockFields are the field names of Book.Locked.
func LockFields() []string {
	out := make([]string, 0, len(lockFields))
	for _, f := range lockFields {
		out = append(out, f.field)
	}
	return out
}

// dateString is a published date as "2020-05-01": the string, the array [2020, 5, 1] a Java date can be written as, or "".
func dateString(v any) string {
	switch x := v.(type) {
	case string:
		s := strings.TrimSpace(x)
		if len(s) > 10 {
			s = s[:10]
		}
		return s
	case []any:
		if len(x) >= 3 {
			return fmt.Sprintf("%04d-%02d-%02d", int(num(x[0])), int(num(x[1])), int(num(x[2])))
		}
	}
	return ""
}

// metaInto reads the metadata object's fields onto b. The list row and the answer of a metadata write carry the same one.
func metaInto(b *Book, meta map[string]any) {
	b.Subtitle = trimmed(meta["subtitle"])
	b.Authors = strList(meta["authors"])
	b.Publisher = trimmed(meta["publisher"])
	b.Description = trimmed(meta["description"])
	b.ISBN = trimmed(meta["isbn13"])
	if b.ISBN == "" {
		b.ISBN = trimmed(meta["isbn10"])
	}
	b.Language = trimmed(meta["language"])
	b.Series = trimmed(meta["seriesName"])
	b.SeriesIndex = num(meta["seriesNumber"])
	b.Year = yearOf(meta["publishedDate"])
	b.PublishedDate = dateString(meta["publishedDate"])
	b.Pages = int(num(meta["pageCount"]))
	b.Genres = strList(meta["categories"])
	b.Narrator = trimmed(meta["narrator"])
	for _, f := range lockFields {
		if on, _ := meta[f.flag].(bool); on {
			if b.Locked == nil {
				b.Locked = map[string]bool{}
			}
			b.Locked[f.field] = true
		}
	}
	if on, _ := meta["allMetadataLocked"].(bool); on {
		if b.Locked == nil {
			b.Locked = map[string]bool{}
		}
		b.Locked["all"] = true
	}
}

// MetadataFrom reads the answer of a metadata write, which is the book's metadata object itself (not a book).
func MetadataFrom(j any) Book {
	m := obj(j)
	b := Book{ID: trimmed(m["bookId"]), HasMeta: len(m) > 0}
	b.Title = trimmed(m["title"])
	metaInto(&b, m)
	return b
}

func bookFrom(j any) Book {
	m := obj(j)
	meta := obj(m["metadata"])
	b := Book{ID: trimmed(m["id"]), LibraryID: trimmed(m["libraryId"]), HasMeta: len(meta) > 0}
	b.Title = trimmed(meta["title"])
	if b.Title == "" {
		b.Title = trimmed(m["title"])
	}
	metaInto(&b, meta)
	b.ThumbnailURL = trimmed(m["thumbnailUrl"])
	b.ReadStatus = strings.ToUpper(trimmed(m["readStatus"]))
	if _, ok := m["personalRating"].(float64); ok {
		b.PersonalRating, b.HasPersonalRating = int(num(m["personalRating"])), true
	}
	b.Rating = num(m["rating"])
	if b.Rating == 0 {
		b.Rating = num(meta["rating"])
	}
	b.ProviderRatings = providerRatings(meta)
	b.DurationSeconds = int64(num(obj(meta["audiobookMetadata"])["durationSeconds"]))
	for _, k := range []string{"epubProgress", "pdfProgress", "cbxProgress", "koreaderProgress", "koboProgress"} {
		if p, ok := m[k].(map[string]any); ok {
			if _, has := p["percentage"]; has {
				b.HasTextPercent = true
				b.TextPercent = max(b.TextPercent, percent(p["percentage"]))
			}
		}
	}
	if p, ok := m["audiobookProgress"].(map[string]any); ok {
		if _, has := p["percentage"]; has {
			b.HasAudioPercent, b.AudioPercent = true, percent(p["percentage"])
		}
	}
	for _, s := range list(m["shelves"]) {
		if n := trimmed(obj(s)["name"]); n != "" {
			b.Shelves = append(b.Shelves, n)
		}
	}
	seen := map[string]bool{}
	add := func(raw any) {
		f, ok := fileFrom(raw)
		if !ok {
			return
		}
		key := f.Format + "/" + f.Extension
		if seen[key] {
			return
		}
		seen[key] = true
		b.Files = append(b.Files, f)
	}
	if p, ok := m["primaryFile"]; ok {
		add(p)
	}
	for _, a := range list(m["alternativeFormats"]) {
		add(a)
	}
	return b
}

// BookPage is a page of books and how many there are in all.
type BookPage struct {
	Books []Book
	Total int
	// Last says this is known to be the final page.
	Last bool
}
