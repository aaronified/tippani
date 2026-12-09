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
