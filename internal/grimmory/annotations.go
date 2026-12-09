package grimmory

import (
	"context"
	"net/url"
	"strings"
)

// Annotation is one highlight or note a reader made in Grimmory's own reader, kept to the fields Tippani uses. All the
// knowledge of what the answer looks like is in this file: Grimmory marks its API unstable, so a reader here is forgiving
// and a shape it cannot read is an error with plain words, not a guess.
//
// Read from the published reference (grimmory.org/api, 9 December 2026), not from a running server (UNVERIFIED):
// `GET /api/v1/annotations/book/{bookId}` answers a list of {id, userId, bookId, cfi, text, note, color, style,
// chapterTitle, createdAt, updatedAt}. `color` is a hex colour (#RRGGBB) and `style` one of highlight, underline,
// strikethrough and squiggly.
type Annotation struct {
	ID           string
	BookID       string
	CFI          string // an EPUB position; opaque to Tippani, kept and not shown
	Text         string
	Note         string
	Color        string // as Grimmory sent it, normally #RRGGBB; "" when none
	Style        string // lower case; "" when none
	ChapterTitle string
	CreatedAt    string
	UpdatedAt    string
}

// Empty says an annotation carries no words at all: a place marked with nothing written.
func (a Annotation) Empty() bool {
	return strings.TrimSpace(a.Text) == "" && strings.TrimSpace(a.Note) == ""
}

// Annotations lists a book's annotations. A 404 is a NotFound error: the route is not there, or the book has none and
// this server says so that way, and the caller decides what that means. An answer that is neither a list nor an object
// holding one is a BadResponse.
func (c *Client) Annotations(ctx context.Context, bookID string) ([]Annotation, error) {
	j, _, _, err := c.authed(ctx, "GET", "/api/v1/annotations/book/"+url.PathEscape(bookID), nil)
	if err != nil {
		return nil, err
	}
	items, ok := annotationItems(j)
	if !ok {
		return nil, &Error{Kind: BadResponse, Detail: "no list of annotations"}
	}
	out := make([]Annotation, 0, len(items))
	for _, it := range items {
		if a := annotationFrom(it); a.ID != "" {
			if a.BookID == "" {
				a.BookID = bookID
			}
			out = append(out, a)
		}
	}
	return out, nil
}

// annotationItems finds the list: the answer itself, or under the usual names for a wrapped one. A null answer (a book
// with none) is an empty list, which is not a failure.
func annotationItems(j any) ([]any, bool) {
	switch x := j.(type) {
	case nil:
		return nil, true
	case []any:
		return x, true
	case map[string]any:
		for _, k := range []string{"content", "items", "annotations", "data", "results"} {
			switch l := x[k].(type) {
			case []any:
				return l, true
			case nil:
				if _, has := x[k]; has {
					return nil, true
				}
			}
		}
	}
	return nil, false
}

func annotationFrom(v any) Annotation {
	m := obj(v)
	return Annotation{
		ID:           trimmed(m["id"]),
		BookID:       trimmed(m["bookId"]),
		CFI:          trimmed(m["cfi"]),
		Text:         strings.TrimSpace(str(m["text"])),
		Note:         strings.TrimSpace(str(m["note"])),
		Color:        trimmed(m["color"]),
		Style:        strings.ToLower(trimmed(m["style"])),
		ChapterTitle: trimmed(m["chapterTitle"]),
		CreatedAt:    trimmed(m["createdAt"]),
		UpdatedAt:    trimmed(m["updatedAt"]),
	}
}
