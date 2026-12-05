---
name: run-tippani
description: Build and run the Tippani server (and the Vite dev loop) on this Windows machine. Use whenever you need a live instance to exercise endpoints or look at the UI.
---

# Run Tippani locally

Toolchains are installed but **not on PATH** (winget defaults). Every block below assumes
this line has been run first in the same shell:

```powershell
$env:PATH = "C:\Program Files\Go\bin;C:\Program Files\nodejs;" + $env:PATH
```

## Backend (serves the embedded SPA from `web/dist`)

```powershell
cd "d:\Code Projects\tippani"
$env:TIPPANI_DATA = ".claude\tmp\rundata"   # NEVER ./data — workbench only
go run ./cmd/tippani serve                   # http://127.0.0.1:8080
```

- The binary defaults to `127.0.0.1:8080`; the **Docker image overrides this to
  `0.0.0.0:8080`**. A check that assumes either one is wrong half the time.
- Env vars live in one table — `cmd/tippani/main.go`'s header comment — and are documented
  for users in README `## Configuration`. The ones that matter here: `TIPPANI_BIND`,
  `TIPPANI_COOKIE_SECURE=1`, `TIPPANI_TRUSTED_PROXY=1`, `TIPPANI_TLS_CERT`+`TIPPANI_TLS_KEY`
  (PEM pair → HTTPS, hot-reloaded), `TIPPANI_DOCKER_HOST` (socket proxy for one-click
  updates), `TIPPANI_TMDB_API_KEY` / `TIPPANI_LOG_LEVEL=debug`.
- Movie lookup answers **503 without a TMDB key — that is the documented behaviour**, not a
  failure. Same for TheTVDB.
- Health probe: `go run ./cmd/tippani healthcheck` (exit 0 = healthy), or `GET /healthz`.
- First run: `POST /auth/signup` only works while the users table is empty. The first
  account created becomes the admin.
- Run it with `run_in_background`, keep the task id, and stop it when done.

## Frontend dev loop (hot reload, proxies `/api` to :8080)

```powershell
cd "d:\Code Projects\tippani\web\frontend"
npm install
npm run dev
```

Point the proxy elsewhere with `TIPPANI_DEV_API`. `npm run build` regenerates `web/dist`,
which `go build` embeds — **rebuild the binary after**, or you are looking at the old UI
with nothing telling you so.

## Cleanup (mandatory)

The owner requires the system flushed after checks. Stop the server, then:

```powershell
Remove-Item -Recurse -Force "d:\Code Projects\tippani\.claude\tmp\rundata"
```

Never point `TIPPANI_DATA` at `./data` — that is the real library, and a factory-reset or
restore check would eat it.
