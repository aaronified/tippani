---
name: error-logging
description: Error-code and structured-logging conventions for Tippani (internal/olog). Use when adding or changing any error path, log line, or making a failure traceable from docker logs.
---

# Error logging and codes

All logging goes through `internal/olog`, which writes to **both** stdout and stderr. The
code registry is `internal/olog/codes.go` (61 codes); the operator-facing lookup is
`docs/troubleshoot.md`. `TestCodesDocumented` in `internal/olog/codes_test.go` fails the
build if the two drift apart — that test is the authority, not a count in any document.

## Which call to reach for

- **Handled error** → `olog.Errorf(olog.CodeXxx, "[subsys] …: %v", err)`, emitting
  `[error] TIP-<SUBSYS>-<NNN> …`. Log where the error is **handled**, not where it is
  wrapped and returned: backend packages (importer, metadata, updater, auth) keep returning
  `fmt.Errorf("subsys: %w", err)`, and the httpapi or store caller that consumes it logs
  the code.
- **HTTP 500** → `codedError(w, r, olog.CodeXxx, "context", err)` in `server.go`. It logs
  code + method + path + `(req rNNN)` and returns the opaque `"internal error"` — the cause
  **never** leaks into the response body. `internalError` is the un-coded fallback
  (`TIP-HTTP-000`); give a new or edited handler a real code instead.
- **Recovered or degraded but worth knowing** → `olog.Warnf(olog.CodeXxx, …)`. For a bulk
  row-skip, log **one** line with a count, never one per row.
- **Per-operation trace** → `olog.Tracef("[subsys] fn args…", …)`. A no-op unless
  `TIPPANI_LOG_LEVEL=debug`. Add it to request and operation steps (handlers, store, import,
  metadata, updater), not to trivial getters or pure helpers.
- **Startup / operator-must-see** → `olog.Alertf`. `olog.Printf` is the plain line.
- **4xx validation stays `writeErr(w, 4xx, "msg")` with no code.** Client errors are
  self-explanatory; codes are for server-side failures.

## Never silently swallow a genuine failure

Row loops get `if err := rows.Scan(...); err != nil { olog.Warnf(code, …); continue }`, and
`rows.Err()` is checked after. `_ = someCall()` is acceptable only for deliberately
best-effort paths — constant-time login padding, the SSRF guard's `return nil`,
`defer x.Close()`, temp-file cleanup — and each one carries a comment saying why.

## Adding a code

1. Append `CodeXxx Code = "TIP-<SUBSYS>-NNN"` **and** its `Registry` entry in
   `internal/olog/codes.go`.
2. Add the matching row to `docs/troubleshoot.md`: `Code | Meaning | Likely cause | What to do`.
3. `go test ./internal/olog/`.

**Never renumber or reuse a code.** An old log line in somebody's `docker logs` must always
mean the same thing.

Subsystem short-codes actually in the registry, by weight:

```text
META BACKUP STORE TRASH SRCH IMPORT PEOPLE BOOK MOVIE STICKER HTTP
TAG STATS REVIEW ADMIN EXPORT DLG COVER BULK BOARD ANNO UPDATE UTT
```

## Env

`TIPPANI_LOG_LEVEL` (unset or `info` = quiet; `debug` = trace on), applied in
`cmd/tippani/main.go` via `olog.SetLevel`. A new env var is documented in **both** the
`main.go` header comment table and README's `## Configuration`.

Run `go test ./internal/olog/` after changing codes, and `go test ./...` before declaring
anything done.
