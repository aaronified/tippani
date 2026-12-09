---
name: add-endpoint
description: HTTP handler conventions for Tippani (internal/httpapi). Use when adding or changing any route, request/response shape, or handler test.
---

# Adding or changing an endpoint

Routes are wired in `internal/httpapi/server.go` with Go 1.22 method+wildcard patterns.
The middleware chain is built at `server.go:382` and reads **outermost first**:

```text
logRequests → gzipResponses → securityHeaders → exceptBearer( csrf.Handler ) → mux
```

`exceptBearer` is the part people miss: a browser carries a **cookie session** and must pass
CSRF; a phone carries `Authorization: Bearer <device token>` and bypasses it, because it was
never subject to it. A bearer header that is present but unusable **fails closed** rather
than falling through to the cookie.

`internal/httpapi` is flat and by a wide margin the largest package (155 files, ~48k lines).
The convention: **`*_handlers.go` is a route group named for its noun; a bare noun is a
shared shape or a helper.** A new endpoint joins the nearest existing group and only earns
its own file when it is a new noun.

## Mandatory conventions

- **Auth**: wrap with `s.requireAuth(...)` or `s.requireAdmin(...)`. Only `/auth/status`,
  `/auth/signup`, `/auth/restore` (both self-guarded to first-run), `/auth/login`,
  `/healthz` and the static assets are public.
- **Ownership is a security property, not a filter.** Every SQL statement filters by the
  session user — `user_id = ?` on books/movies, JOIN through the parent for
  annotations/dialogues. A foreign row returns **404, never 403**; a 403 confirms the row
  exists. Cross-user isolation gets its own test proving a second user gets 404.
- **Bodies**: `http.MaxBytesReader` before decoding. The caps are named constants, not
  literals — use the existing one:

  | Constant | Value | Where |
  | :-- | :-- | :-- |
  | `maxAuthBody` | 4 KiB | `auth_handlers.go` |
  | `maxCRUDBody` | 64 KiB | `server.go` |
  | `maxImportBody` | 5 MiB | `import_handlers.go` |
  | `maxStickerUpload` | 3 MiB | `sticker_handlers.go` |
  | `maxAvatarUpload` | 6 MiB | `avatar_handlers.go` |
  | `maxUploadBytes` / `maxFontUpload` / `maxShareImage` | 12 MiB | covers / fonts / share |
  | `maxRestoreUpload` | 2 GiB | `backup_handlers.go` |

  Decode into an anonymous struct, validate and trim, reject with `writeErr(w, 400, ...)`.
- **Responses**: `writeJSON` / `writeErr` only. Errors are `{"error":"msg"}` and the message
  is written to be shown to a person. Lists return `{plural:[...]}`, never a bare array.
  Initialise empty slices (`[]T{}`) so JSON is `[]` and not `null`.
- **Search/FTS**: user input NEVER reaches a `MATCH` raw. `internal/search/fts.go` is the
  only sanctioned builder — it is the highest-value grep target in the repo.
- **Free-text metadata fields** (chapter, location, timestamp, character, actor): trim, cap
  128 runes, optional.
- **Colours are six and the list is append-only** — `annotationColors` in `quote.go:143` is
  `yellow, blue, pink, orange, green, purple`, default `yellow`. Read the slice; never spell
  the set out in a handler. (Four handlers once each spelled out "yellow, blue, pink or
  orange", which was four messages to forget when the set grew.)
- **Ratings were retired once and are back (ADR-0956).** `0018_retire_ratings.sql` dropped the old 1-5 stars; the owner
  has since reinstated ratings. A work carries two of the reader's own, `books.rating_book` and `books.rating_audio`, in
  half stars (0-10, 0 is none), written only by `PUT /books/{id}/ratings`. A source's rating is shown as `inherited` and is
  never copied into the reader's own. Do not reuse the old `books.rating` column or add a rating to an ordinary save.
- Tag/genre names: trim, cap 64 runes, case-insensitive dedupe; after changing joins,
  garbage-collect orphans and (genres) recompute `genre_text`.
- **Duplicates**: `dedupe_hash` UNIQUE violations map to 409 `"duplicate"`.
- **Outbound fetches** go through `internal/metadata` — never hand-roll an outbound HTTP
  call in a handler. The SSRF guard, host allowlist, User-Agent and timeouts live there, and
  nothing outside that package is allowed to make one.
- **Read-only transactions must say so**: `BeginTx(ctx, &sql.TxOptions{ReadOnly: true})`.
  The connection is opened `_txlock=immediate`, so an unmarked transaction takes the write
  lock and serialises against real writers for nothing.

## Tests

Extend the harness in `internal/httpapi/crud_test.go` — **`newTestServer(t)`**, a real server
over a real temporary SQLite database. Sign in through it the way a browser would rather than
constructing a session by hand; the middleware chain is part of what is under test. There are
no mocks, and a test that needs one is usually a design smell.

Cover: happy path, validation 400, **ownership 404 for a second user**, duplicate 409 where
relevant. Assert on **values, not counts** — "got 3, wanted 3" passes happily while the three
are the wrong three, which is the entire failure mode of a filter or a facet.

**A passing new test is not evidence yet.** Break the handler on purpose and watch it go red
before trusting it.

## Then

- Add the helper to `web/frontend/src/api.js` if the frontend calls it.
- Update `web/frontend/vite.config.js`'s dev-proxy list when adding a new **top-level** path.
- `web/frontend/src/demo/install.js` must learn the new response shape — see `doc-drift`.
- Record any design departure in `docs/PLAN.md`. Response shapes are documented per-decision
  there, not in one API section; §2 is ownership/auth and §7 is search.
