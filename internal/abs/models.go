package abs

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// What an Audiobookshelf server says, kept to the fields Tippani uses. Every reader is forgiving: ABS adds fields
// between releases and leaves others null, so a missing or oddly typed field becomes an empty value instead of an
// error. Read from ABS 2.37.2.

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
	if f, ok := v.(float64); ok {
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

// Status is GET /status: what the server is and how a person may sign in. It needs no credential.
type Status struct {
	Version     string
	AuthMethods []string
}

// HasPassword says whether the server takes a username and password.
func (s Status) HasPassword() bool {
	for _, m := range s.AuthMethods {
		if m == "local" {
			return true
		}
	}
	return false
}

// Tokens is the pair of tokens ABS issues and who they belong to. A credential: never log it.
type Tokens struct {
	Access, Refresh, UserID, Username string
}

// tokensFrom reads a login or refresh answer. ABS puts the tokens on the `user` object; a bare object is accepted
// too. A refresh answer that carries no new refresh token keeps the one that was used.
func tokensFrom(j any, previous *Tokens) (Tokens, bool) {
	root := obj(j)
	user := root
	if u, ok := root["user"].(map[string]any); ok {
		user = u
	}
	t := Tokens{Access: str(user["accessToken"]), Refresh: str(user["refreshToken"]),
		UserID: str(user["id"]), Username: str(user["username"])}
	if t.Access == "" {
		return Tokens{}, false
	}
	if previous != nil {
		if t.Refresh == "" {
			t.Refresh = previous.Refresh
		}
		if t.UserID == "" {
			t.UserID = previous.UserID
		}
		if t.Username == "" {
			t.Username = previous.Username
		}
	}
	return t, true
}

// Library is one ABS library.
type Library struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
}

// IsBooks says the library holds books (the other kind is podcasts).
func (l Library) IsBooks() bool { return l.MediaType == "book" }

// Book is an item in a library list: enough to make a book of it, nothing that needs a second request.
type Book struct {
	ID, LibraryID, Title, Subtitle, Author, Narrator string
	Series                                           string
	SeriesIndex                                      float64
	ISBN, ASIN, Language                             string
	Year                                             int
	// PublishedDate is ABS's free-text publishedDate, as written.
	PublishedDate string
	Duration      float64
}

var seriesSuffix = regexp.MustCompile(`^(.*\S)\s+#([0-9]+(?:\.[0-9]+)?)$`)

// splitSeries separates "Name #2" into the name and the number. A minified item carries the two as one string.
func splitSeries(name string) (string, float64) {
	name = strings.TrimSpace(name)
	if m := seriesSuffix.FindStringSubmatch(name); m != nil {
		n, _ := strconv.ParseFloat(m[2], 64)
		return m[1], n
	}
	return name, 0
}

func bookFrom(j any) Book {
	m := obj(j)
	media := obj(m["media"])
	meta := obj(media["metadata"])
	b := Book{
		ID: str(m["id"]), LibraryID: str(m["libraryId"]),
		Title: strings.TrimSpace(str(meta["title"])), Subtitle: strings.TrimSpace(str(meta["subtitle"])),
		Author: strings.TrimSpace(str(meta["authorName"])), Narrator: strings.TrimSpace(str(meta["narratorName"])),
		ISBN: strings.TrimSpace(str(meta["isbn"])), ASIN: strings.TrimSpace(str(meta["asin"])),
		Language: strings.TrimSpace(str(meta["language"])), Duration: num(media["duration"]),
	}
	b.Year, _ = strconv.Atoi(strings.TrimSpace(str(meta["publishedYear"])))
	b.PublishedDate = strings.TrimSpace(str(meta["publishedDate"]))
	// Expanded items carry series as a list of {name, sequence}; minified ones as a "Name #n" string.
	if s := list(meta["series"]); len(s) > 0 {
		first := obj(s[0])
		b.Series = strings.TrimSpace(str(first["name"]))
		b.SeriesIndex, _ = strconv.ParseFloat(strings.TrimSpace(str(first["sequence"])), 64)
	}
	if b.Series == "" {
		b.Series, b.SeriesIndex = splitSeries(str(meta["seriesName"]))
	}
	return b
}

// BookPage is a page of a library's items and how many there are in all.
type BookPage struct {
	Books []Book
	Total int
}

// Detail is an item with what the list leaves out.
type Detail struct {
	Book
	Description, Publisher string
	Genres                 []string
}

func detailFrom(j any) Detail {
	meta := obj(obj(obj(j)["media"])["metadata"])
	d := Detail{Book: bookFrom(j), Description: strings.TrimSpace(str(meta["description"])),
		Publisher: strings.TrimSpace(str(meta["publisher"]))}
	for _, g := range list(meta["genres"]) {
		if s := strings.TrimSpace(str(g)); s != "" {
			d.Genres = append(d.Genres, s)
		}
	}
	return d
}

// Progress is where a listener is in one item.
type Progress struct {
	// ID is the server's id for the progress record, which resetting it names.
	ID          string
	ItemID      string
	CurrentTime float64
	Duration    float64
	Finished    bool
	// StartedAt and FinishedAt are milliseconds since 1970, 0 when not known.
	StartedAt, FinishedAt int64
}

func progressFrom(j any) Progress {
	m := obj(j)
	return Progress{ID: str(m["id"]), ItemID: str(m["libraryItemId"]), CurrentTime: num(m["currentTime"]),
		Duration: num(m["duration"]), Finished: m["isFinished"] == true,
		StartedAt: int64(num(m["startedAt"])), FinishedAt: int64(num(m["finishedAt"]))}
}
