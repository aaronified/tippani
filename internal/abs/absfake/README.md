# internal/abs/absfake

An Audiobookshelf server in memory, for tests only: nothing outside a `_test.go` file imports it. It is a real HTTP server on a loopback port, so the client under
test goes through its real transport. It answers the way ABS 2.37.2 does for the routes Tippani uses, as the Android app's `test/support/fake_abs.dart` does.

- `fake.go`: `Server`. `New` starts one with a library of books (`lib-1`), a library of podcasts (`lib-2`) and the user `test` / `1234`. `Add` and `Remove` change the
  items, `SetProgress` and `ProgressOf` the listener's progress, `Calls` and `Patches` record what was asked. Refresh tokens rotate: a refresh token works once, and a
  second use gets 401. Writes answer a bare `OK`. `ExpireAccess` and `ExpireCurrent` end an access token's life, `Gate` holds the library listing so a test can act
  while a sync runs, `Down` answers 503, `Redirect` answers 302, `LoginLimit` answers 429 after that many failed logins.

It is not a spec of ABS. It is what the app measured, so a case it does not cover is a case nobody has measured.
