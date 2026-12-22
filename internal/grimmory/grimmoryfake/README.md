# internal/grimmory/grimmoryfake

A Grimmory server in memory, for tests only: nothing outside a `_test.go` file imports it. It is a real HTTP server on a loopback port, so the client under test
goes through its real transport.

- `fake.go`: `Server`. `New` starts one with a library `Books` (id 1) and the user `test` / `1234`. `Add`, `Remove` and `Set` change the books; `Calls`, `CallsTo`
  and `CurrentAccess` say what was asked. Routes: `/api/v1/healthcheck` (answers as a real v3.5.1 does), `/api/v1/auth/login` (a blank field is a 400 in Grimmory's validation shape) and `/auth/refresh` (a refresh token works once, then is spent),
  `/api/v1/libraries`, `/api/v1/books/page` (answering the real shape: `content` and a `page` object with `totalElements` and `totalPages`), `/api/v1/books`, `/api/v1/books/{id}` and the cover routes under `/api/v1/media/book/{id}/`. Switches for the cases a
  client meets: `NoPaging` (the page route answers 404), `PageIgnored` (the page number is ignored), `Wrap` and `Snake` (the sign-in answer is wrapped, or its fields
  are spelled `access_token`), `ExpireAccess` and `ExpireCurrent`, `Gate` (hold a listing while a test acts), `Down`, `Redirect`, `LoginLimit` and `IsGrimmory`.
  The two writes Tippani makes (ADR-0957), `PUT /api/v1/books/personal-rating` and `POST /api/v1/books/status`, are recorded in `Writes` (`WriteCount`, `LastWrite`), and a book can carry
  `TextPercent` and `AudioPercent` as progress objects. Switches for them: `RatingScale` (a rating above it is refused with 400, as a server with a range would), `RatingEcho` and
  `StatusEcho` (the answer holds another value than the one sent), and `RefuseWrites` (both answer 403). A book can also carry `ProviderRatings` and `ProviderCounts`, written into `metadata` as `<provider>Rating` and `<provider>ReviewCount` as the real server does (a zero is left out), and a top-level `Rating`, which a real Grimmory never sends, left in to prove it is not inherited.

A book can carry `Annotations` (`GET /api/v1/annotations/book/{id}`), with switches `AnnotationsGone` (404) and `AnnotationsShape` (`wrapped`, `null` or `bad`).

**It is not a spec of Grimmory.** It was written from the published API reference's route list and book object, and from a guess at the sign-in shape
(`../shape.go`). No real Grimmory has been run (ADR-0955), so a case it does not cover is a case nobody has measured.
