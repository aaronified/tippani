package grimmory

import (
	"context"
	"strconv"
	"strings"
)

// The two writes Tippani makes to Grimmory, and only when the reader has switched pushing on (ADR-0957). Both are written
// from the published reference, not from a running server: the paths and the bodies are as it lists them, and what the
// values may be is not all documented, so each call returns what Grimmory says the book holds AFTER the write. The caller
// compares that with what it sent, and a difference means the value was not understood the way it was meant.

// bookNumber is a Grimmory book id as the number its write routes take.
func bookNumber(id string) (int64, error) {
	n, err := strconv.ParseInt(strings.TrimSpace(id), 10, 64)
	if err != nil || n <= 0 {
		return 0, &Error{Kind: BadResponse, Detail: "a book id that is not a number"}
	}
	return n, nil
}

// entryFor finds the answer's object for book n in the array a write answers with, or any object when it answered with one.
func entryFor(j any, n int64) map[string]any {
	l := list(j)
	if len(l) == 0 {
		if m, ok := j.(map[string]any); ok {
			return m
		}
		return nil
	}
	for _, x := range l {
		m := obj(x)
		if int64(num(m["bookId"])) == n {
			return m
		}
	}
	return nil
}

// SetPersonalRating writes the signed-in user's own rating of a book, in Grimmory's own scale, and returns the rating it
// says the book holds now. ok is false when the answer carried none (so it cannot be compared).
func (c *Client) SetPersonalRating(ctx context.Context, id string, rating int) (got int, ok bool, err error) {
	n, err := bookNumber(id)
	if err != nil {
		return 0, false, err
	}
	j, _, _, err := c.authedBody(ctx, "PUT", c.base+"/api/v1/books/personal-rating", map[string]any{"ids": []int64{n}, "rating": rating})
	if err != nil {
		return 0, false, err
	}
	e := entryFor(j, n)
	if e == nil {
		return 0, false, nil
	}
	if _, has := e["personalRating"].(float64); !has {
		return 0, false, nil
	}
	return int(num(e["personalRating"])), true, nil
}

// SetReadStatus writes the signed-in user's read status of a book (one of the words Grimmory's answer lists: UNREAD,
// READING, RE_READING, READ, PARTIALLY_READ, PAUSED, WONT_READ, ABANDONED, UNSET) and returns the status it says the book
// holds now, in upper case. ok is false when the answer carried none.
func (c *Client) SetReadStatus(ctx context.Context, id, status string) (got string, ok bool, err error) {
	n, err := bookNumber(id)
	if err != nil {
		return "", false, err
	}
	j, _, _, err := c.authedBody(ctx, "POST", c.base+"/api/v1/books/status", map[string]any{"bookIds": []int64{n}, "status": status})
	if err != nil {
		return "", false, err
	}
	e := entryFor(j, n)
	if e == nil {
		return "", false, nil
	}
	s := strings.ToUpper(trimmed(e["readStatus"]))
	return s, s != "", nil
}

// SetMetadata writes the given metadata fields of a book (ADR-0978), under the names Grimmory's own BookMetadata object
// uses (title, subtitle, publisher, publishedDate as "YYYY-MM-DD", description, seriesName, seriesNumber, isbn13, pageCount,
// categories), and returns what the book's metadata holds AFTER the write, which the caller compares with what it sent.
//
// The route is PUT /api/v1/books/{id}/metadata, read from Grimmory's source (MetadataController.updateMetadata on
// grimmory-tools/grimmory at 4b33e3a). It takes {metadata, clearFlags} and two query parameters, and BOTH ARE SET HERE ON
// PURPOSE: the default replace mode, REPLACE_ALL, writes every field the body leaves out as empty, so a body of one field
// would wipe the rest of the book's metadata. REPLACE_WHEN_PROVIDED sets only the fields that are present and not blank, and
// mergeCategories=false makes a category list replace the book's own instead of being added to it. Nothing is cleared: no
// clearFlags are sent, so a field emptied in Tippani is not emptied in Grimmory.
//
// The route is the one Grimmory's own editor uses, so it also does what an edit there does: a field the Grimmory user LOCKED
// is overwritten by it (the caller leaves a locked field out), and a Grimmory set up to write metadata into the book's file,
// into a sidecar, or to move files to a naming pattern will do that for this edit too.
func (c *Client) SetMetadata(ctx context.Context, id string, fields map[string]any) (got Book, ok bool, err error) {
	n, err := bookNumber(id)
	if err != nil {
		return Book{}, false, err
	}
	u := c.base + "/api/v1/books/" + strconv.FormatInt(n, 10) + "/metadata?replaceMode=REPLACE_WHEN_PROVIDED&mergeCategories=false"
	j, _, _, err := c.authedBody(ctx, "PUT", u, map[string]any{"metadata": fields, "clearFlags": map[string]any{}})
	if err != nil {
		return Book{}, false, err
	}
	m, isObj := j.(map[string]any)
	if !isObj || len(m) == 0 {
		return Book{}, false, nil
	}
	return MetadataFrom(m), true, nil
}
