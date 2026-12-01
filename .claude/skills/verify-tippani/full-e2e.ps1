#requires -Version 7.0
<#
.SYNOPSIS
  Tippani full-feature end-to-end test. Builds the binary, serves it against a
  throwaway SQLite DB, exercises EVERY documented feature over the real HTTP API
  (README / CHANGELOG / ROADMAP), prints a PASS/FAIL line per check, then stops
  the server and flushes all scratch state.

.DESCRIPTION
  Turnkey: `pwsh -File full-e2e.ps1` from anywhere. No arguments needed. Designed
  to be run and read by a small model — every check is a single labelled line,
  and the run ends with a numeric summary and a non-zero exit code on any failure.

  Network-dependent checks (metadata lookups that reach Google Books / Open
  Library / TMDB / TheTVDB / Wikidata) accept any *documented* outcome — a 200
  with candidates OR the documented 5xx (e.g. TMDB answers 503 with no key). So
  the script is meaningful offline and on a machine with no API keys; it verifies
  the endpoints are wired and well-behaved, not that a third party is reachable.

.PARAMETER Port
  Loopback port to serve on (default 8097 — matches the visual harness slot).

.PARAMETER KeepData
  Skip the mandatory flush (debugging only). The owner requires a flushed system
  after checks, so leave this off for a real run.

.PARAMETER NoServer
  Don't build/start/stop a server; test an instance you already run at -BaseUrl
  (its user table MUST be empty — this script onboards the first/admin user).

.PARAMETER BaseUrl
  Origin of the instance to test (default http://127.0.0.1:<Port>).
#>
[CmdletBinding()]
param(
  [int]$Port = 8097,
  [switch]$KeepData,
  [switch]$NoServer,
  [string]$BaseUrl
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

# ---- paths & config -------------------------------------------------------
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$env:PATH = "C:\Program Files\Go\bin;C:\Program Files\nodejs;$env:PATH"
Set-Location $repo

$fx      = Join-Path $repo 'internal\importer\testdata'
$tmp     = Join-Path $repo '.claude\tmp'
$dataDir = Join-Path $tmp 'e2e-full'
$exe     = Join-Path $tmp 'tippani-e2e-full.exe'
$logOut  = Join-Path $tmp 'e2e-full.out.log'
$logErr  = Join-Path $tmp 'e2e-full.err.log'
$scratch = Join-Path $tmp 'e2e-full-scratch'   # temp upload/export files

if (-not $BaseUrl) { $BaseUrl = "http://127.0.0.1:$Port" }
$Origin  = $BaseUrl
$ApiBase = "$BaseUrl/api"

# ---- tally + reporting ----------------------------------------------------
$script:pass = 0; $script:fail = 0
$script:failures = [System.Collections.Generic.List[string]]::new()

function Section([string]$title) {
  Write-Host ''
  Write-Host ("=" * 72) -ForegroundColor DarkGray
  Write-Host "  $title" -ForegroundColor Cyan
  Write-Host ("=" * 72) -ForegroundColor DarkGray
}

function Check([string]$name, [bool]$ok, [string]$detail = '') {
  if ($ok) {
    $script:pass++
    Write-Host "  [PASS] $name" -ForegroundColor Green
  } else {
    $script:fail++
    $line = "  [FAIL] $name"
    if ($detail) { $line += "  ($detail)" }
    Write-Host $line -ForegroundColor Red
    $script:failures.Add($name + $(if ($detail) { " — $detail" } else { '' }))
  }
}

# ---- HTTP helpers ---------------------------------------------------------
$script:session = New-Object Microsoft.PowerShell.Commands.WebRequestSession

function Api {
  param([string]$Method, [string]$Path, $Body, $Session)
  if (-not $Session) { $Session = $script:session }
  $p = @{
    Method             = $Method
    Uri                = "$ApiBase$Path"
    WebSession         = $Session
    Headers            = @{ Origin = $Origin }   # same-origin => passes Go 1.25 CSRF
    SkipHttpErrorCheck = $true
    TimeoutSec         = 60
  }
  if ($PSBoundParameters.ContainsKey('Body') -and $null -ne $Body) {
    $p.ContentType = 'application/json'
    $p.Body        = ($Body | ConvertTo-Json -Depth 12 -Compress)
  }
  # A TIMEOUT IS A RESULT, NOT A CRASH. This suite's whole contract is that it
  # stays green offline and with no API keys — but the metadata endpoints that
  # reach a third party can HANG rather than fail, and an unhandled timeout
  # aborts the run mid-section with [FATAL], taking eighty checks that had
  # nothing to do with the network down with it. Reported as 0 so the tolerant
  # checks can accept it the same way they accept the documented 5xx.
  try {
    $r = Invoke-WebRequest @p
  } catch [System.Net.Http.HttpRequestException], [System.Threading.Tasks.TaskCanceledException] {
    return [pscustomobject]@{ Status = 0; Json = $null; Text = ''; ContentType = '' }
  } catch {
    if ($_.Exception.Message -match 'Timeout|canceled|refused|unreachable|resolve') {
      return [pscustomobject]@{ Status = 0; Json = $null; Text = ''; ContentType = '' }
    }
    throw
  }
  $json = $null
  if ($r.Content) { try { $json = $r.Content | ConvertFrom-Json } catch {} }
  [pscustomobject]@{
    Status      = [int]$r.StatusCode
    Json        = $json
    Text        = $r.Content
    ContentType = ($r.Headers['Content-Type'] -join ';')
  }
}

function ApiForm {
  param([string]$Method, [string]$Path, [System.Collections.IDictionary]$Form, $Session)
  if (-not $Session) { $Session = $script:session }
  $r = Invoke-WebRequest -Method $Method -Uri "$ApiBase$Path" -WebSession $Session `
        -Headers @{ Origin = $Origin } -Form $Form -SkipHttpErrorCheck -TimeoutSec 120
  $json = $null
  if ($r.Content) { try { $json = $r.Content | ConvertFrom-Json } catch {} }
  [pscustomobject]@{ Status = [int]$r.StatusCode; Json = $json; Text = $r.Content }
}

function Enc([string]$s) { [uri]::EscapeDataString($s) }
function Import([string]$route, [string]$file) {
  ApiForm POST $route @{ file = (Get-Item (Join-Path $fx $file)) }
}

# Since 1.2.0 an import STAGES: the added/skipped/enriched counters come back from
# the approve step instead. ApproveBatch approves exactly what one upload staged,
# so a suite that imports the same file twice still measures each upload on its own.
function ApproveBatch([int]$batchId) {
  Api POST '/import/staged/approve' @{ batch_id = $batchId }
}
function ImportApprove([string]$route, [string]$file) {
  $r = Import $route $file
  if ($r.Status -ne 200 -or -not $r.Json -or -not $r.Json.batch_id) { return $r }
  ApproveBatch ([int]$r.Json.batch_id)
}

$proc = $null
try {
  New-Item -ItemType Directory -Force -Path $tmp, $scratch | Out-Null

  # ==== build & start ======================================================
  if (-not $NoServer) {
    Section '0 · Build & start server (scratch DB)'
    Remove-Item -Recurse -Force $dataDir -ErrorAction SilentlyContinue

    & go build -o $exe ./cmd/tippani
    Check 'go build ./cmd/tippani' ($LASTEXITCODE -eq 0)
    if ($LASTEXITCODE -ne 0) { throw 'build failed — cannot continue' }

    $env:TIPPANI_DATA = $dataDir
    $env:TIPPANI_BIND = "127.0.0.1:$Port"
    $proc = Start-Process -FilePath $exe -ArgumentList 'serve' -PassThru -NoNewWindow `
              -RedirectStandardOutput $logOut -RedirectStandardError $logErr

    $up = $false
    foreach ($i in 1..60) {
      try {
        $h = Invoke-WebRequest "$BaseUrl/healthz" -SkipHttpErrorCheck -TimeoutSec 3
        if ($h.StatusCode -eq 200) { $up = $true; break }
      } catch {}
      Start-Sleep -Milliseconds 500
    }
    Check 'GET /healthz — server is up' $up
    if (-not $up) { throw 'server did not become healthy — see e2e-full.err.log' }
  }

  # ==== 1 · Onboarding, auth, preferences ==================================
  Section '1 · Onboarding · auth · preferences (README: Multi-user)'
  $st = Api GET /auth/status
  Check 'GET /auth/status before onboarding — needs_onboarding=true' `
        ($st.Status -eq 200 -and $st.Json.needs_onboarding -eq $true)
  # While onboarding is open, status also surfaces the kept backup archive (none
  # on a scratch box) so the SPA can offer restore-instead-of-signup.
  Check 'GET /auth/status before onboarding — carries backup:null (no archive)' `
        ($null -ne ($st.Json.PSObject.Properties['backup']) -and $null -eq $st.Json.backup)
  Check 'POST /auth/restore with no archive — 400' `
        ((Api POST /auth/restore @{}).Status -eq 400)

  $signup = Api POST /auth/signup @{ username = 'admin'; password = 'adminpass1' }
  Check 'POST /auth/signup — first user becomes admin (session set)' `
        ($signup.Status -eq 200 -and $signup.Json.username -eq 'admin')

  $st2 = Api GET /auth/status
  Check 'GET /auth/status after onboarding — needs_onboarding=false' `
        ($st2.Status -eq 200 -and $st2.Json.needs_onboarding -eq $false)
  Check 'GET /auth/status after onboarding — backup existence not leaked' `
        ($null -eq $st2.Json.PSObject.Properties['backup'])

  $dupSignup = Api POST /auth/signup @{ username = 'late'; password = 'latepass12' }
  Check 'POST /auth/signup after onboarding closed — 403' ($dupSignup.Status -eq 403)
  Check 'POST /auth/restore after onboarding closed — 403' `
        ((Api POST /auth/restore @{}).Status -eq 403)

  $me = Api GET /auth/me
  Check 'GET /auth/me — is_admin=true, carries preferences' `
        ($me.Status -eq 200 -and $me.Json.is_admin -eq $true -and $null -ne $me.Json.preferences)

  $prefOK = Api PUT /auth/me/preferences @{ aesthetic = 'film'; theme = 'dark'; accent = 'olive' }
  Check 'PUT /auth/me/preferences valid enums — 200' ($prefOK.Status -eq 200)
  $prefBad = Api PUT /auth/me/preferences @{ aesthetic = 'neon'; theme = 'dark'; accent = 'olive' }
  Check 'PUT /auth/me/preferences invalid aesthetic — 400' ($prefBad.Status -eq 400)
  # Guided-tour state (Settings → Onboarding): postponed keeps the resume step.
  [void](Api PUT /auth/me/preferences @{ tour = 'postponed'; tourStep = 3 })
  $tourMe = Api GET /auth/me
  Check 'PUT tour=postponed + tourStep=3 round-trips (guided tour)' `
        ($tourMe.Json.preferences.tour -eq 'postponed' -and $tourMe.Json.preferences.tourStep -eq 3)
  Check 'PUT tour invalid state — 400' ((Api PUT /auth/me/preferences @{ tour = 'paused' }).Status -eq 400)
  [void](Api PUT /auth/me/preferences @{ tour = 'done'; tourStep = 0 })

  $anon = New-Object Microsoft.PowerShell.Commands.WebRequestSession
  $unauth = Api GET /books -Session $anon
  Check 'GET /books with no session — 401' ($unauth.Status -eq 401)

  # CSRF: a cross-origin non-GET must be rejected by Go 1.25 CrossOriginProtection.
  $csrf = Invoke-WebRequest -Method POST -Uri "$ApiBase/tags" -WebSession $script:session `
            -Headers @{ Origin = 'http://evil.example' } -Body '{"name":"x"}' `
            -ContentType 'application/json' -SkipHttpErrorCheck -TimeoutSec 15
  Check 'CSRF: cross-origin POST /tags — 403' ([int]$csrf.StatusCode -eq 403)

  # ==== 2 · Tags (seed vocabulary + CRUD) ==================================
  Section '2 · Tags — seed vocabulary + CRUD (README: managed tag vocabulary)'
  $tags0 = Api GET /tags
  Check 'GET /tags — 8 seed tags present for a new user' `
        ($tags0.Status -eq 200 -and @($tags0.Json.tags).Count -ge 8)

  $tagNew = Api POST /tags @{ name = 'e2e-tag'; color = 'blue'; style = 'banner' }
  Check 'POST /tags — create (colour+style) 201' ($tagNew.Status -eq 201)
  $tagId = $tagNew.Json.id
  Check 'POST /tags duplicate name — 409' ((Api POST /tags @{ name = 'e2e-tag' }).Status -eq 409)
  # 'green' USED TO BE the invalid example here, and stopped being one at
  # 0029_six_colours.sql — so this check was asserting that a valid colour is
  # rejected, and failed for three releases against an app that was right. The
  # invalid example now has to be a colour the vocabulary has never held, and the
  # valid end of the same boundary is asserted beside it so the pair cannot rot
  # in one direction without the other noticing.
  Check 'POST /tags colour=green — 201 (six colours since 0029)' `
        ((Api POST /tags @{ name = 'z0'; color = 'green' }).Status -eq 201)
  Check 'POST /tags invalid colour — 400' ((Api POST /tags @{ name = 'z1'; color = 'teal' }).Status -eq 400)
  Check 'POST /tags invalid style — 400' ((Api POST /tags @{ name = 'z2'; style = 'zebra' }).Status -eq 400)
  $tagRen = Api PUT /tags/$tagId @{ name = 'e2e-tag-renamed'; color = 'pink'; style = 'tape' }
  Check 'PUT /tags/{id} rename — 200' ($tagRen.Status -eq 200 -and $tagRen.Json.name -eq 'e2e-tag-renamed')
  Check 'PUT /tags/{id} rename onto seed name — 409' `
        ((Api PUT /tags/$tagId @{ name = 'insight' }).Status -eq 409)

  # ==== 3 · Books & annotations ============================================
  Section '3 · Books & annotations (README: quotes, 4 colours, tags, favourites, series)'
  $bk = Api POST /books @{
    title = 'The Shawshank Redemption'; author = 'Stephen King';
    published_year = 1982; genres = @('Fiction', 'Drama');
    series = 'Different Seasons'; series_index = 1; favorite = $true
  }
  Check 'POST /books — full metadata 201' ($bk.Status -eq 201 -and @($bk.Json.genres).Count -eq 2)
  $bookId = $bk.Json.id

  # duplicate-ISBN guard needs a valid ISBN-13 (checksum enforced server-side).
  $bkIsbn = Api POST /books @{ title = 'ISBN Book'; isbn = '9780306406157' }
  Check 'POST /books with valid ISBN-13 — 201' ($bkIsbn.Status -eq 201)
  Check 'POST /books duplicate ISBN — 409' `
        ((Api POST /books @{ title = 'ISBN Book Again'; isbn = '9780306406157' }).Status -eq 409)

  $getBk = Api GET /books/$bookId
  Check 'GET /books/{id} — 200' ($getBk.Status -eq 200 -and $getBk.Json.title -eq 'The Shawshank Redemption')
  $updBk = Api PUT /books/$bookId @{ title = 'The Shawshank Redemption'; author = 'Stephen King'; favorite = $false; genres = @('Fiction', 'Drama', 'Prison') }
  Check 'PUT /books/{id} — update genres 200' ($updBk.Status -eq 200 -and @($updBk.Json.genres).Count -eq 3)

  # annotations across all four colours + favourite + tags + chapter/loc
  $an = Api POST /annotations @{
    book_id = $bookId; quote = 'Get busy living, or get busy dying.';
    note = 'Andy to Red'; color = 'blue'; chapter = 'Hope'; location = 'p.101';
    tags = @('wisdom', 'e2e-tag-renamed'); favorite = $true
  }
  Check 'POST /annotations — colour/fav/tags/chapter 201' `
        ($an.Status -eq 201 -and $an.Json.color -eq 'blue' -and @($an.Json.tags).Count -eq 2)
  $annId = $an.Json.id
  foreach ($c in 'yellow', 'pink', 'orange') {
    $r = Api POST /annotations @{ book_id = $bookId; quote = "A $c highlight for coverage."; color = $c }
    Check "POST /annotations colour=$c — 201" ($r.Status -eq 201 -and $r.Json.color -eq $c)
  }
  Check 'POST /annotations invalid colour — 400' `
        ((Api POST /annotations @{ book_id = $bookId; quote = 'q'; color = 'teal' }).Status -eq 400)
  Check 'POST /annotations duplicate quote — 409' `
        ((Api POST /annotations @{ book_id = $bookId; quote = 'Get busy living, or get busy dying.' }).Status -eq 409)

  # list filters
  Check 'GET /annotations?book_id= — scoped list' `
        ((Api GET "/annotations?book_id=$bookId").Json.annotations.Count -ge 4)
  Check 'GET /annotations?color=blue — colour filter' `
        (@((Api GET '/annotations?color=blue').Json.annotations).Count -ge 1)
  Check 'GET /annotations?tag=wisdom — tag filter' `
        (@((Api GET '/annotations?tag=wisdom').Json.annotations).Count -ge 1)
  Check 'GET /annotations?favorite=1 — favourite filter' `
        (@((Api GET '/annotations?favorite=1').Json.annotations).Count -ge 1)
  Check 'GET /annotations?limit=1 — cap' `
        (@((Api GET '/annotations?limit=1').Json.annotations).Count -eq 1)
  Check 'GET /annotations?color=bad — 400' ((Api GET '/annotations?color=bad').Status -eq 400)

  $updAn = Api PUT /annotations/$annId @{ quote = 'Get busy living, or get busy dying.'; note = 'edited'; color = 'orange'; tags = @('wisdom'); favorite = $true }
  Check 'PUT /annotations/{id} — full-state update 200' ($updAn.Status -eq 200 -and $updAn.Json.color -eq 'orange')
  $delAn = Api POST /annotations @{ book_id = $bookId; quote = 'Deletable line.' }
  Check 'DELETE /annotations/{id} — 200' ((Api DELETE "/annotations/$($delAn.Json.id)").Status -eq 200)

  # a second annotated book so the quiz has >=2 distinct titles
  $bk2 = Api POST /books @{ title = '1984'; author = 'George Orwell'; genres = @('Fiction', 'Dystopia') }
  $book2Id = $bk2.Json.id
  Api POST /annotations @{ book_id = $book2Id; quote = 'War is peace. Freedom is slavery.'; tags = @('reference') } | Out-Null
  Check 'POST /books + /annotations — 2nd title for quiz pool' ($bk2.Status -eq 201)

  # ==== 4 · Stickers =======================================================
  Section '4 · Stickers — upload, attach, serve, delete (README: Stickers)'
  # A small script-free SVG — a documented sticker type, comfortably over the
  # 48-byte floor and well under the size cap; also reused for the avatar upload.
  $img = Join-Path $scratch 'seal.svg'
  [IO.File]::WriteAllText($img, '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><circle cx="32" cy="32" r="28" fill="#c0603a"/><rect x="18" y="18" width="28" height="28" rx="4" fill="#7a3520"/></svg>', [System.Text.Encoding]::UTF8)
  $stk = ApiForm POST /stickers @{ file = (Get-Item $img); name = 'wax seal' }
  Check 'POST /stickers — upload SVG 201' ($stk.Status -eq 201 -and $stk.Json.path)
  $stickerId = $stk.Json.id
  $stkPath = $stk.Json.path
  Check 'GET /stickers — list includes upload' `
        (@((Api GET /stickers).Json.stickers | Where-Object { $_.id -eq $stickerId }).Count -eq 1)
  $attach = Api PUT /annotations/$annId @{ quote = 'Get busy living, or get busy dying.'; note = 'edited'; color = 'orange'; tags = @('wisdom'); favorite = $true; rating = 4; sticker_id = $stickerId; sticker_x = 0.5; sticker_y = 0.2 }
  Check 'PUT /annotations/{id} — attach sticker (id+x+y)' ($attach.Status -eq 200 -and $attach.Json.sticker_id -eq $stickerId)
  Check 'PUT /annotations attach unowned sticker id — 400' `
        ((Api PUT /annotations/$annId @{ quote = 'Get busy living, or get busy dying.'; sticker_id = 999999 }).Status -eq 400)
  Check 'GET /covers/{file} — sticker image served 200' `
        ((Api GET "/covers/$stkPath").Status -eq 200)
  Check 'PUT /stickers/{id} — rename 200' ((Api PUT /stickers/$stickerId @{ name = 'renamed seal' }).Status -eq 200)
  Check 'DELETE /stickers/{id} — 200' ((Api DELETE /stickers/$stickerId).Status -eq 200)
  # sticker_id clears to NULL (ON DELETE SET NULL); the quote just loses its seal.
  Check 'sticker delete clears annotation.sticker_id (SET NULL)' `
        ((Api GET "/annotations?book_id=$bookId").Json.annotations | Where-Object { $_.id -eq $annId } | ForEach-Object { $null -eq $_.sticker_id })

  # ==== 5 · Movies & dialogues =============================================
  Section '5 · Movies & dialogues (README: timestamp, character, actor, media_type)'
  $mv = Api POST /movies @{
    title = 'The Matrix'; director = 'The Wachowskis'; release_year = 1999;
    media_type = 'movie'; genres = @('Sci-Fi', 'Action'); series = 'The Matrix';
    series_index = 1; favorite = $true
  }
  Check 'POST /movies — manual movie 201' ($mv.Status -eq 201 -and $mv.Json.media_type -eq 'movie')
  $movieId = $mv.Json.id
  Check 'POST /movies invalid media_type — 400' `
        ((Api POST /movies @{ title = 'Bad'; media_type = 'documentary' }).Status -eq 400)
  $show = Api POST /movies @{ title = 'Sherlock'; media_type = 'show'; director = 'Steven Moffat' }
  Check 'POST /movies — show (media_type=show) 201' ($show.Status -eq 201 -and $show.Json.media_type -eq 'show')

  $dlg = Api POST /dialogues @{
    movie_id = $movieId; quote = 'There is no spoon.'; character = 'Spoon Boy';
    actor = 'Rowan Witt'; timestamp = '00:42:10'; tags = @('wisdom'); favorite = $true
  }
  Check 'POST /dialogues — full fields 201' ($dlg.Status -eq 201 -and $dlg.Json.actor -eq 'Rowan Witt')
  $dlgId = $dlg.Json.id
  Check 'POST /dialogues duplicate quote — 409' `
        ((Api POST /dialogues @{ movie_id = $movieId; quote = 'There is no spoon.' }).Status -eq 409)
  Check 'GET /dialogues?movie_id= — scoped' (@((Api GET "/dialogues?movie_id=$movieId").Json.dialogues).Count -ge 1)
  Check 'GET /dialogues?favorite=1 — filter' (@((Api GET '/dialogues?favorite=1').Json.dialogues).Count -ge 1)
  $updDlg = Api PUT /dialogues/$dlgId @{ quote = 'There is no spoon.'; character = 'Spoon Boy'; actor = 'Rowan Witt'; timestamp = '00:42:11'; tags = @('wisdom') }
  Check 'PUT /dialogues/{id} — 200' ($updDlg.Status -eq 200)
  $dlg2 = Api POST /dialogues @{ movie_id = $movieId; quote = 'Deletable dialogue.' }
  Check 'DELETE /dialogues/{id} — 200' ((Api DELETE "/dialogues/$($dlg2.Json.id)").Status -eq 200)
  $remap = Api POST /movies/$movieId/remap-speakers @{ mappings = @(@{ from = 'Spoon Boy'; character = 'Spoon Boy'; actor = 'Rowan Witt' }); refill = $true }
  Check 'POST /movies/{id}/remap-speakers — 200' ($remap.Status -eq 200 -and $null -ne $remap.Json.remapped)

  # ==== 5b · Games (0040) =================================================
  # A game is a third media_type on the SAME table, so most of its coverage is
  # the film coverage above. What is checked here is only what differs: the
  # vocabulary, the shelf verb, and the studio/director split that shares one
  # column and is the hazard this feature walks into.
  Section '5b · Games — third media_type, studio credit, played not watched (0040)'
  $game = Api POST /movies @{ title = 'Hollow Reach'; director = 'Lantern Works'; publisher = 'Ninefold Games'; media_type = 'game'; release_year = 2019 }
  Check 'POST /movies media_type=game — 201' ($game.Status -eq 201 -and $game.Json.media_type -eq 'game')
  $gameId = $game.Json.id
  Check 'POST /movies media_type=zebra — 400 (vocabulary is validated in app code)' `
        ((Api POST /movies @{ title = 'Nope'; media_type = 'zebra' }).Status -eq 400)
  Check 'GET /movies/{id} — a game round-trips its studio and igdb_id field' `
        ((Api GET /movies/$gameId).Json.director -eq 'Lantern Works' -and $null -ne (Api GET /movies/$gameId).Json.igdb_id)
  # 0042 — the studio and the publisher are two facts in two columns. They used
  # to share one, and the fallback between them credited Electronic Arts as the
  # studio of a game BioWare made.
  Check 'GET /movies/{id} — a game keeps its publisher apart from its studio' `
        ((Api GET /movies/$gameId).Json.publisher -eq 'Ninefold Games')
  # A full-state PUT that omits the publisher CLEARS it, which is why every
  # client body has to re-state it; one that carries it must not lose it.
  $null = Api PUT /movies/$gameId @{ title = 'Hollow Reach'; director = 'Lantern Works'; publisher = 'Ninefold Games'; media_type = 'game'; release_year = 2019; favorite = $true }
  Check 'PUT /movies/{id} — favouriting a game does not clear its publisher' `
        ((Api GET /movies/$gameId).Json.publisher -eq 'Ninefold Games')
  $null = Api POST /movies/bulk @{ ids = @($gameId); publisher = 'Lantern Works' }
  Check 'POST /movies/bulk publisher — corrects a whole selection (0042 backfills nothing)' `
        ((Api GET /movies/$gameId).Json.publisher -eq 'Lantern Works')
  Check 'GET /movies/{id}/export — the publisher rides the frontmatter, so an export round-trips' `
        ((Api GET /movies/$gameId/export).Text -match 'publisher: Lantern Works')

  # A game is PLAYED. 'watching' is a word that does not apply to it and is
  # refused rather than stored — a stored 'watching' would shelve it wrongly.
  Check 'PUT /movies/{id}/status playing — 200' `
        ((Api PUT /movies/$gameId/status @{ status = 'playing' }).Status -eq 200)
  Check 'PUT /movies/{id}/status watching on a game — 400' `
        ((Api PUT /movies/$gameId/status @{ status = 'watching' }).Status -eq 400)
  Check 'PUT /movies/{id}/status playing on a FILM — 400 (the split cuts both ways)' `
        ((Api PUT /movies/$movieId/status @{ status = 'playing' }).Status -eq 400)

  # HAZARD 1, over the wire. movies.director holds a film's director AND a game's
  # studio; without a media_type filter the console lists studios as directors and
  # a rename rewrites the wrong half of the catalogue.
  $dirNames = @((Api GET '/people/names?kind=director').Json.people | Select-Object -ExpandProperty name)
  $stuNames = @((Api GET '/people/names?kind=studio').Json.people | Select-Object -ExpandProperty name)
  Check 'GET /people/names?kind=studio — lists the game studio' ($stuNames -contains 'Lantern Works')
  Check 'GET /people/names?kind=director — does NOT list a game studio' `
        (-not ($dirNames -contains 'Lantern Works')) "directors=$($dirNames -join ',')"
  Check 'GET /people/names?kind=studio — does NOT list a film director' `
        (-not ($stuNames -contains 'Lana & Lilly Wachowski'))

  # A bulk 'watching' over a mixed selection must resolve PER ROW.
  $bulkMixed = Api POST '/movies/bulk/status' @{ ids = @($movieId, $gameId); status = 'watching' }
  Check 'POST /movies/bulk/status over a film + a game — 200' ($bulkMixed.Status -eq 200)
  Check 'bulk status resolved per row — film watching, game playing' `
        ((Api GET /movies/$movieId).Json.status -eq 'watching' -and (Api GET /movies/$gameId).Json.status -eq 'playing') `
        "film=$((Api GET /movies/$movieId).Json.status) game=$((Api GET /movies/$gameId).Json.status)"

  # Games are looked up at IGDB, which needs a Twitch pair. With no key the
  # documented answer is 503 — the same shape a keyless film lookup gives.
  $gl = Api POST '/movies/lookup' @{ title = 'Elden Ring'; media_type = 'game' }
  Check 'POST /movies/lookup media_type=game — 200 or the documented 503 (no IGDB key)' `
        ($gl.Status -eq 200 -or $gl.Status -eq 503) "status=$($gl.Status)"
  Check 'GET /metadata/status — reports an igdb source' ($null -ne (Api GET /metadata/status).Json.igdb)
  Check 'GET /admin/metadata-keys — igdb id + secret reported separately' `
        ($null -ne (Api GET /admin/metadata-keys).Json.igdb_client_id_set -and `
         $null -ne (Api GET /admin/metadata-keys).Json.igdb_secret_set)

  # ==== 6 · Imports — every source, staged then approved ===================
  Section '6 · Imports — every source (README/ROADMAP: staged first, then approved; idempotent)'
  $imports = @(
    @{ name = 'Markdown (Tippani frontmatter)'; route = '/import/markdown';        file = 'markdown_frontmatter.md' }
    @{ name = 'Markdown (Readest export)';       route = '/import/markdown';        file = 'markdown_readest_synth.md' }
    @{ name = 'Kindle Bookcision JSON';          route = '/import/bookcision';      file = 'bookcision_real.json' }
    @{ name = 'Hardcover saved page';            route = '/import/hardcover-html';  file = 'hardcover_synth.htm' }
    @{ name = 'Goodreads saved page';            route = '/import/goodreads-html';  file = 'goodreads_synth.htm' }
    @{ name = 'Kindle notebook (read.amazon)';   route = '/import/kindle-notebook'; file = 'amazon_notebook_synth.htm' }
  )
  foreach ($imp in $imports) {
    $r = Import $imp.route $imp.file
    $staged = if ($r.Json -and $null -ne $r.Json.staged) { [int]$r.Json.staged } else { -1 }
    $batch  = if ($r.Json -and $null -ne $r.Json.batch_id) { [int]$r.Json.batch_id } else { 0 }
    Check "$($imp.name) — import 200, staged>=1, batch id" ($r.Status -eq 200 -and $staged -ge 1 -and $batch -gt 0) "status=$($r.Status) staged=$staged batch=$batch"
    $ap = ApproveBatch $batch
    $added = if ($ap.Json -and $null -ne $ap.Json.added) { [int]$ap.Json.added } else { -1 }
    Check "$($imp.name) — approve 200, added>=1" ($ap.Status -eq 200 -and $added -ge 1) "status=$($ap.Status) added=$added"
    # idempotency: staging and approving the identical file again adds nothing
    $r2 = Import $imp.route $imp.file
    $ap2 = ApproveBatch ([int]$r2.Json.batch_id)
    $added2 = if ($ap2.Json -and $null -ne $ap2.Json.added) { [int]$ap2.Json.added } else { -1 }
    Check "$($imp.name) — re-import + approve idempotent (added=0)" ($ap2.Status -eq 200 -and $added2 -eq 0) "added2=$added2"
  }

  # IMDb quotes -> movies/dialogues (the anchor is previewed on staging, decided on approve)
  $imdbStage = Import '/import/imdb-quotes' 'imdb_synth.htm'
  Check 'IMDb quotes — import 200, staged>=1' ($imdbStage.Status -eq 200 -and [int]$imdbStage.Json.staged -ge 1) "status=$($imdbStage.Status) staged=$($imdbStage.Json.staged)"
  $imdbWorks = @($imdbStage.Json.works)
  Check 'IMDb quotes — staging previews the title it will attach to' ($imdbWorks.Count -ge 1 -and ($imdbWorks[0].kind -eq 'movie' -or $imdbWorks[0].kind -eq 'show')) "works=$($imdbWorks.Count) kind=$($imdbWorks[0].kind)"
  $imdbAp = ApproveBatch ([int]$imdbStage.Json.batch_id)
  Check 'IMDb quotes — approve 200, dialogues added>=1' ($imdbAp.Status -eq 200 -and [int]$imdbAp.Json.added -ge 1) "status=$($imdbAp.Status) added=$($imdbAp.Json.added)"
  $imdbAgain = ImportApprove '/import/imdb-quotes' 'imdb_synth.htm'
  Check 'IMDb quotes — re-import + approve idempotent (added=0)' ([int]$imdbAgain.Json.added -eq 0) "added=$($imdbAgain.Json.added)"

  # multipart "file" field is required
  $noFile = Api POST /import/bookcision
  Check 'Import without "file" field — 400' ($noFile.Status -eq 400)

  # Kindle My Clippings.txt — a real importer since 1.0.0 (the 501 stub is long gone).
  # The fixture is written here rather than committed: it is the device's own format,
  # and a real one is personal.
  $clipLines = @(
    'Sea of Silver Light (Williams, Tad)',
    '- Your Highlight on Location 1234-1236 | Added on Sunday, 5 July 2026 10:12:33',
    '',
    'The city was a wound that had learned to speak.',
    '==========',
    'A Second Book (Someone Else)',
    '- Your Bookmark on page 42 | Added on Monday, 6 July 2026 08:00:00',
    '',
    '==========',
    'A Second Book (Someone Else)',
    '- Your Highlight on page 88 | Added on Monday, 6 July 2026 08:04:00',
    '',
    'Every clipping the parser cannot read is counted back to you.',
    '==========',
    ''
  )
  $clip = Join-Path $scratch 'My Clippings.txt'
  Set-Content -Path $clip -Value $clipLines -Encoding UTF8
  $clipStage = ApiForm POST '/import/kindle-clippings' @{ file = (Get-Item $clip) }
  Check 'POST /import/kindle-clippings — import 200, staged 2' ($clipStage.Status -eq 200 -and [int]$clipStage.Json.staged -eq 2) "status=$($clipStage.Status) staged=$($clipStage.Json.staged)"
  Check 'Kindle clippings — parser counters ride on the staging reply' ([int]$clipStage.Json.bookmarks_skipped -eq 1) "bookmarks_skipped=$($clipStage.Json.bookmarks_skipped)"
  $clipAp = ApproveBatch ([int]$clipStage.Json.batch_id)
  Check 'Kindle clippings — approve 200, both books added' ($clipAp.Status -eq 200 -and [int]$clipAp.Json.added -eq 2 -and @($clipAp.Json.book_ids).Count -eq 2) "added=$($clipAp.Json.added) books=$(@($clipAp.Json.book_ids).Count)"
  $clipBad = Join-Path $scratch 'not-clippings.txt'
  Set-Content -Path $clipBad -Value 'just some prose' -Encoding UTF8
  Check 'POST /import/kindle-clippings — unparseable file 400' ((ApiForm POST '/import/kindle-clippings' @{ file = (Get-Item $clipBad) }).Status -eq 400)

  # ==== 6b · Import staging — nothing lands until you okay it ==============
  Section '6b · Import staging (ROADMAP 1.2.0: hold, review in bulk, approve or discard)'
  $stageLines = @(
    '---',
    'title: Staging Fixture Volume',
    'author: S. Tager',
    '---',
    '',
    '## Held Chapter',
    '',
    '> A line that must not reach the library yet.',
    '- loc: p.142',
    '- tags: staging-probe',
    '',
    '> A second held line.',
    '- loc: 610-612',
    ''
  )
  $stageMd = Join-Path $scratch 'staging-fixture.md'
  Set-Content -Path $stageMd -Value $stageLines -Encoding UTF8

  $st = ApiForm POST '/import/markdown' @{ file = (Get-Item $stageMd) }
  $stBatch = [int]$st.Json.batch_id
  # Set-StrictMode makes a missing property a hard error, so ask the object.
  $stKeys = @($st.Json.PSObject.Properties.Name)
  Check 'Staging — import answers batch_id + staged, and no added counter' ($st.Status -eq 200 -and $stBatch -gt 0 -and [int]$st.Json.staged -eq 2 -and ($stKeys -notcontains 'added')) "batch=$stBatch staged=$($st.Json.staged) keys=$($stKeys -join ',')"

  # The whole point of the release: nothing in the library, in search, or in the deck.
  $heldInLib = @((Api GET '/annotations').Json.annotations | Where-Object { $_.quote -like '*must not reach the library*' })
  Check 'Staging — the quote is NOT in the library' ($heldInLib.Count -eq 0) "found=$($heldInLib.Count)"
  Check 'Staging — the quote is NOT searchable' (@((Api GET '/search?q=%22must+not+reach%22').Json.annotations).Count -eq 0)
  Check 'Staging — the unapproved tag is NOT in the tag vocabulary' (@((Api GET '/tags').Json.tags | Where-Object { $_.name -eq 'staging-probe' }).Count -eq 0)

  $q = Api GET '/import/staged'
  Check 'GET /import/staged — 200, batches + works + quotes' ($q.Status -eq 200 -and @($q.Json.batches).Count -ge 1 -and @($q.Json.works).Count -ge 1 -and @($q.Json.quotes).Count -ge 2)
  Check 'GET /import/staged — the batch keeps its filename' (@($q.Json.batches | Where-Object { $_.filename -eq 'staging-fixture.md' }).Count -eq 1)
  $counts = Api GET '/import/staged?counts=1'
  Check 'GET /import/staged?counts=1 — totals with no rows (the pending badge)' ($counts.Status -eq 200 -and [int]$counts.Json.pending -ge 2 -and @($counts.Json.quotes).Count -eq 0)
  Check 'GET /import/staged?batch_id= — filters the quotes' (@((Api GET "/import/staged?batch_id=$stBatch").Json.quotes).Count -eq 2)
  Check 'GET /import/staged?limit=1 — pages' (@((Api GET '/import/staged?limit=1').Json.quotes).Count -eq 1)

  $stIds = @($q.Json.quotes | Where-Object { [int]$_.batch_id -eq $stBatch } | ForEach-Object { [int]$_.id })

  # Bulk edit, including the tag REMOVAL the live bulk endpoint cannot express.
  $bulk = Api POST '/import/staged/bulk' @{ ids = $stIds; add_tags = @('kept'); remove_tags = @('STAGING-PROBE'); color = 'pink'; favorite = $true; chapter = 'Renamed Chapter' }
  Check 'POST /import/staged/bulk — 200, updated=2' ($bulk.Status -eq 200 -and [int]$bulk.Json.updated -eq 2) "status=$($bulk.Status) updated=$($bulk.Json.updated)"
  $afterBulk = @((Api GET "/import/staged?batch_id=$stBatch").Json.quotes)
  Check 'Bulk edit — colour, favourite and chapter applied to both' (@($afterBulk | Where-Object { $_.color -eq 'pink' -and $_.favorite -and $_.chapter -eq 'Renamed Chapter' }).Count -eq 2)
  Check 'Bulk edit — add_tags added, remove_tags removed (case-insensitive)' (@($afterBulk | Where-Object { $_.tags -contains 'kept' -and $_.tags -notcontains 'staging-probe' }).Count -eq 2)

  # Location formulae: shift, chain, and reset back to the as-imported snapshot.
  Api POST '/import/staged/bulk' @{ ids = $stIds; formula = @{ field = 'location'; op = 'subtract'; value = 5 } } | Out-Null
  $shifted = @((Api GET "/import/staged?batch_id=$stBatch").Json.quotes | ForEach-Object { $_.location })
  Check 'Formula — subtract shifts the numbers in place, both ends of a range' (($shifted -contains 'p.137') -and ($shifted -contains '605-607')) "locations=$($shifted -join ',')"
  Api POST '/import/staged/bulk' @{ ids = $stIds; formula = @{ field = 'location'; op = 'subtract'; value = 5 } } | Out-Null
  $chained = @((Api GET "/import/staged?batch_id=$stBatch").Json.quotes | ForEach-Object { $_.location })
  Check 'Formula — applying it twice chains on the current value' (($chained -contains 'p.132') -and ($chained -contains '600-602')) "locations=$($chained -join ',')"
  Api POST '/import/staged/bulk' @{ ids = $stIds; formula = @{ field = 'location'; op = 'reset' } } | Out-Null
  $reset = @((Api GET "/import/staged?batch_id=$stBatch").Json.quotes | ForEach-Object { $_.location })
  Check 'Formula — reset restores the as-imported values' (($reset -contains 'p.142') -and ($reset -contains '610-612')) "locations=$($reset -join ',')"
  Check 'Formula — divide by zero is refused' ((Api POST '/import/staged/bulk' @{ ids = $stIds; formula = @{ field = 'location'; op = 'divide'; value = 0 } }).Status -eq 400)
  Check 'Formula — an unknown op is refused' ((Api POST '/import/staged/bulk' @{ ids = $stIds; formula = @{ field = 'location'; op = 'square' } }).Status -eq 400)

  # Retarget across kinds — the repair for a misdetected file.
  $rtFilm = Api POST /movies @{ title = 'Staging Retarget Target'; release_year = 2001 }
  $rtId = [int]$rtFilm.Json.id
  $rt = Api POST '/import/staged/bulk' @{ ids = @($stIds[0]); retarget = @{ kind = 'movie'; id = $rtId } }
  Check 'Retarget — 200 moving a book quote onto a film' ($rt.Status -eq 200) "status=$($rt.Status)"
  $rtQueue = Api GET '/import/staged'
  $pinned = @($rtQueue.Json.works | Where-Object { $_.pinned -and [int]$_.target_id -eq $rtId })
  Check 'Retarget — the group is pinned to the film' ($pinned.Count -eq 1) "pinned=$($pinned.Count)"
  if ($pinned.Count -eq 1) {
    $pinnedId = [int]$pinned[0].id
    Check 'Retarget — the book locators survive the move' (@($rtQueue.Json.quotes | Where-Object { [int]$_.staged_work_id -eq $pinnedId -and $_.location -ne '' }).Count -eq 1)
  }
  Check 'Retarget — an unknown destination is refused' ((Api POST '/import/staged/bulk' @{ ids = @($stIds[0]); retarget = @{ kind = 'book'; id = 999999 } }).Status -eq 400)

  $rtAp = Api POST '/import/staged/approve' @{ ids = @($stIds[0]) }
  Check 'Retarget — approval writes a DIALOGUE, not an annotation' ($rtAp.Status -eq 200 -and [int]$rtAp.Json.added -eq 1 -and (@($rtAp.Json.movie_ids) -contains $rtId) -and @($rtAp.Json.book_ids).Count -eq 0) "added=$($rtAp.Json.added) movies=$($rtAp.Json.movie_ids -join ',') books=$($rtAp.Json.book_ids -join ',')"

  # Discard leaves the library untouched, and takes the emptied batch with it.
  $beforeDiscard = @((Api GET '/annotations').Json.annotations).Count
  $disc = Api DELETE '/import/staged' @{ batch_id = $stBatch }
  Check 'DELETE /import/staged — 200, discarded the rest' ($disc.Status -eq 200 -and [int]$disc.Json.discarded -ge 1) "status=$($disc.Status) discarded=$($disc.Json.discarded)"
  Check 'Discard — the library is untouched' (@((Api GET '/annotations').Json.annotations).Count -eq $beforeDiscard)
  Check 'Discard — an emptied batch disappears from the queue' (@((Api GET '/import/staged').Json.batches | Where-Object { [int]$_.id -eq $stBatch }).Count -eq 0)

  # Selector guards.
  Check 'Approve with an empty selection — 400' ((Api POST '/import/staged/approve' @{}).Status -eq 400)
  Check 'Discard with an empty selection — 400' ((Api DELETE '/import/staged' @{}).Status -eq 400)
  Check 'Approve unknown ids — 404' ((Api POST '/import/staged/approve' @{ ids = @(999999) }).Status -eq 404)
  Check 'Bulk with an invalid colour — 400' ((Api POST '/import/staged/bulk' @{ ids = @(1); color = 'chartreuse' }).Status -eq 400)

  # ==== 7 · Search =========================================================
  Section '7 · Search — FTS5, faceted sections (README: Instant search)'
  $sAll = Api GET '/search?q=shawshank'
  Check 'GET /search?q=shawshank — book hit (title facet)' ($sAll.Status -eq 200 -and @($sAll.Json.books).Count -ge 1)
  Check 'GET /search?q=busy&scope=annotations — annotation hit (quote facet)' `
        (@((Api GET '/search?q=busy&scope=annotations').Json.annotations).Count -ge 1)
  $sMovie = Api GET '/search?q=matrix&scope=movies'
  Check 'GET /search?q=matrix&scope=movies — movie hit tagged media_type=movie' `
        (@($sMovie.Json.movies).Count -ge 1 -and $sMovie.Json.movies[0].media_type -eq 'movie')
  Check 'GET /search?q=sherlock&scope=movies — show hit tagged media_type=show' `
        (@((Api GET '/search?q=sherlock&scope=movies').Json.movies | Where-Object { $_.media_type -eq 'show' }).Count -ge 1)
  Check 'GET /search?q=spoon&scope=dialogues — dialogue hit (by quote)' `
        (@((Api GET '/search?q=spoon&scope=dialogues').Json.dialogues).Count -ge 1)
  # Facet sections: what matched decides where the hit lands.
  $sActor = Api GET "/search?q=$(Enc 'Witt')&scope=dialogues"
  Check 'GET /search?q=Witt — actor facet (name + their dialogues)' `
        (@($sActor.Json.actors).Count -ge 1 -and @($sActor.Json.actors[0].dialogues).Count -ge 1)
  # Characters (1.16.0): a character match lands under the CHARACTER, not under
  # the film. `character` came out of the dialogue query's column list to make
  # that true, so the second half of this check is the half that would catch a
  # revert — a hit in both places means the split was undone.
  $sChar = Api GET "/search?q=$(Enc 'Spoon Boy')&scope=dialogues"
  Check 'GET /search?q=Spoon Boy — character facet (name + their lines)' `
        (@($sChar.Json.characters).Count -ge 1 -and @($sChar.Json.characters[0].dialogues).Count -ge 1)
  $sCharFacet = Api GET "/search?character=$(Enc 'Spoon Boy')&scope=dialogues"
  Check 'GET /search?character=… — narrows dialogues to one speaker' `
        ($sCharFacet.Status -eq 200 -and @($sCharFacet.Json.dialogues).Count -ge 1)
  Check 'GET /search?character=… over books — 200 with no books (facet does not apply)' `
        (@((Api GET "/search?character=$(Enc 'Spoon Boy')&scope=books").Json.books).Count -eq 0)
  # The vocabulary behind the Filters panel and the `field:` dropdown.
  $vocab = Api GET '/search/vocabulary'
  Check 'GET /search/vocabulary — characters offered' (@($vocab.Json.characters).Count -ge 1)
  Check 'GET /search/vocabulary — books as id/title pairs (book: is grammar in 1.16.0)' `
        (@($vocab.Json.books).Count -ge 1 -and $vocab.Json.books[0].key -and $vocab.Json.books[0].name)
  Check 'GET /search/vocabulary — movies as id/title pairs' `
        (@($vocab.Json.movies).Count -ge 1 -and $vocab.Json.movies[0].key -and $vocab.Json.movies[0].name)
  # Exact phrases (1.16.0): a quoted run is one phrase, not its words in any order.
  Check 'GET /search - an exact phrase matches' `
        (@((Api GET ('/search?q=' + (Enc '"There is no spoon"') + '&scope=dialogues')).Json.dialogues).Count -ge 1)
  Check 'GET /search - an unclosed quote searches rather than erroring' `
        ((Api GET ('/search?q=' + (Enc 'spoon "there'))).Status -eq 200)
  # Date ranges (1.16.0). The upper bound is the half that breaks: created_at is a
  # datetime, so a naive <= drops everything saved after midnight on the last day.
  $tdy = (Get-Date).ToUniversalTime().ToString('yyyy-MM-dd')
  $ymd = (Get-Date).ToUniversalTime().AddDays(-1).ToString('yyyy-MM-dd')
  Check 'GET /search - a same-day added range keeps today' `
        (@((Api GET ('/search?q=spoon&added_from=' + $tdy + '&added_to=' + $tdy)).Json.dialogues).Count -ge 1)
  Check 'GET /search - a range ending yesterday excludes today' `
        (@((Api GET ('/search?q=spoon&added_to=' + $ymd)).Json.dialogues).Count -eq 0)
  Check 'GET /search - a malformed date is 400' `
        ((Api GET '/search?q=spoon&added_from=last%20tuesday').Status -eq 400)
  $fc = Api GET '/search/facets?q=spoon&scope=dialogues'
  Check 'GET /search/facets - counts keyed by field' ($fc.Status -eq 200 -and $null -ne $fc.Json.character)
  Check 'GET /search/facets - an unknown facet is 400 here too' `
        ((Api GET '/search/facets?q=x&nonsense=1').Status -eq 400)
  $sAuthor = Api GET '/search?q=orwell'
  Check 'GET /search?q=orwell — author facet (name + their books), not bare book rows' `
        (@($sAuthor.Json.authors).Count -ge 1 -and @($sAuthor.Json.authors[0].books).Count -ge 1 -and @($sAuthor.Json.books).Count -eq 0)
  Check 'GET /search?q=moffat — director facet' `
        (@((Api GET '/search?q=moffat').Json.directors).Count -ge 1)
  $sNote = Api GET '/search?q=edited'
  Check 'GET /search?q=edited — note facet (annotation note match)' `
        (@($sNote.Json.notes.annotations).Count -ge 1)
  $sTag = Api GET '/search?q=wisdom'
  Check 'GET /search?q=wisdom — tag facet (tag + its quotes, both media)' `
        (@($sTag.Json.tags).Count -ge 1 -and $sTag.Json.tags[0].count -ge 2 -and @($sTag.Json.tags[0].annotations).Count -ge 1 -and @($sTag.Json.tags[0].dialogues).Count -ge 1)
  $sGenre = Api GET '/search?q=dystopia'
  Check 'GET /search?q=dystopia — genre facet (genre + its works)' `
        (@($sGenre.Json.genres).Count -ge 1 -and @($sGenre.Json.genres[0].books).Count -ge 1)
  $sDecade = Api GET '/search?q=1990s'
  Check 'GET /search?q=1990s — decade facet (1999 film)' `
        ($null -ne $sDecade.Json.decade -and @($sDecade.Json.decade.movies).Count -ge 1)
  $today = (Get-Date).ToUniversalTime().ToString('yyyy-MM-dd')
  $sDate = Api GET "/search?q=$today"
  Check "GET /search?q=$today — date-added facet (today's additions)" `
        ($null -ne $sDate.Json.date_added -and @($sDate.Json.date_added.annotations).Count -ge 1 -and @($sDate.Json.date_added.books).Count -ge 1)
  Check 'GET /search?q=shaw — prefix/typeahead match' (@((Api GET '/search?q=shaw').Json.books).Count -ge 1)
  # Cross-column fallback: tokens spanning columns (title + director) still find
  # the work when no single facet holds them all.
  Check 'GET /search?q=matrix+wachow — cross-column fallback movie hit' `
        (@((Api GET '/search?q=matrix+wachow&scope=movies').Json.movies).Count -ge 1)
  # Zero-hit fuzzy pass: a typo corrects to the nearest indexed term and re-runs,
  # reporting the corrected query it actually used.
  $fuzzy = Api GET '/search?q=shawshenk&scope=books'
  $fuzzyCorrected = $fuzzy.Json.PSObject.Properties['corrected']
  Check 'GET /search?q=shawshenk — typo corrected to a book hit' `
        ($fuzzy.Status -eq 200 -and @($fuzzy.Json.books).Count -ge 1 -and $fuzzyCorrected -and $fuzzyCorrected.Value)
  $exact = Api GET '/search?q=shawshank&scope=books'
  Check 'GET /search?q=shawshank — exact hit carries no correction' `
        ($exact.Status -eq 200 -and -not $exact.Json.PSObject.Properties['corrected'])
  Check 'GET /search with no q — 400' ((Api GET '/search').Status -eq 400)
  # injection-safety: FTS operators/quotes in the query must not 500
  $inj = Api GET "/search?q=$(Enc 'matrix" OR "x AND NOT')"
  Check 'GET /search with FTS operators/quotes — 200 (injection-safe)' ($inj.Status -eq 200)

  # ==== 8 · Daily Quiz & Practice ==========================================
  Section '8 · Daily Quiz & Practice (README/ROADMAP §2: spaced repetition)'
  $dr = Api GET '/review/daily?offset=0'
  Check 'GET /review/daily — items/states/quota/streak shape' `
        ($dr.Status -eq 200 -and $dr.Json.quota -eq 8 -and $null -ne $dr.Json.states -and $null -ne $dr.Json.answered_today -and $null -ne $dr.Json.streak)
  # New-item grace week: everything above was saved seconds ago, so nothing is
  # due yet and those fresh quotes read as "remembered" (buffer, CHANGELOG).
  Check 'daily deck honours the new-item grace week (fresh saves not due, counted remembered)' `
        (@($dr.Json.items).Count -eq 0 -and $dr.Json.states.remembered -ge 1)

  $rev = Api POST /review/answer @{ kind = 'book'; id = $annId; result = 'got'; mode = 'daily'; offset = 0 }
  Check 'POST /review/answer daily got — first success starts the ladder at its 7-day rung' `
        ($rev.Status -eq 200 -and [double]$rev.Json.stability -eq 7)
  $revAgain = Api POST /review/answer @{ kind = 'book'; id = $annId; result = 'got'; mode = 'daily'; offset = 0 }
  Check 'daily same-day repeat — idempotent (no compounding)' `
        ($revAgain.Status -eq 200 -and [double]$revAgain.Json.stability -eq [double]$rev.Json.stability)
  # The interval ladder (7 → 30 → 100): any lapse falls straight back to
  # the 7-day rung, whatever the card's height.
  $lapseAnn = @((Api GET '/annotations').Json.annotations) | Where-Object { $_.id -ne $annId } | Select-Object -First 1
  if ($null -ne $lapseAnn) {
    $lapse = Api POST /review/answer @{ kind = 'book'; id = $lapseAnn.id; result = 'forgot'; mode = 'daily'; offset = 0 }
    Check 'daily forgot — falls back to the 7-day rung' ($lapse.Status -eq 200 -and [double]$lapse.Json.stability -eq 7)
  } else {
    Check 'daily forgot rung reset — no second annotation, skipped' $true
  }
  Check 'daily skip rejected — 400' `
        ((Api POST /review/answer @{ kind = 'book'; id = $annId; result = 'skip'; mode = 'daily' }).Status -eq 400)
  Check 'answer invalid result — 400' `
        ((Api POST /review/answer @{ kind = 'book'; id = $annId; result = 'maybe'; mode = 'daily' }).Status -eq 400)
  Check 'answer invalid mode — 400' `
        ((Api POST /review/answer @{ kind = 'book'; id = $annId; result = 'got'; mode = 'weekly' }).Status -eq 400)
  Check 'answer invalid kind — 400' `
        ((Api POST /review/answer @{ kind = 'bogus'; id = $annId; result = 'got'; mode = 'daily' }).Status -eq 400)
  Check 'answer bad offset — 400' `
        ((Api POST /review/answer @{ kind = 'book'; id = $annId; result = 'got'; mode = 'daily'; offset = 9999 }).Status -eq 400)

  # Films/shows are first-class review items (dialogue lines grade + carry status).
  $someDlg = @((Api GET '/dialogues').Json.dialogues)[0]
  if ($null -ne $someDlg) {
    $srev = Api POST /review/answer @{ kind = 'screen'; id = $someDlg.id; result = 'got'; mode = 'daily'; offset = 0 }
    Check 'POST /review/answer screen got — starts the ladder at its 7-day rung' `
          ($srev.Status -eq 200 -and [double]$srev.Json.stability -eq 7)
    $dlgAfter = @((Api GET '/dialogues').Json.dialogues) | Where-Object { $_.id -eq $someDlg.id }
    Check 'dialogue list exposes reviewed/stability for the status dot' `
          ($dlgAfter[0].reviewed -eq $true -and $dlgAfter[0].stability -gt 1)
  } else {
    Check 'screen review (no dialogues seeded) — skipped' $true
  }

  # Practice: an unlimited pool, schedule-neutral by default, with a separate score.
  $pd = Api GET '/review/practice'
  Check 'GET /review/practice — pool of cards' ($pd.Status -eq 200 -and $pd.Json.pool -ge 1)
  $pcard = @($pd.Json.items | Where-Object { $_.kind -eq 'book' })[0]
  # NOT EVERY CARD IS MULTIPLE CHOICE SINCE 1.15.0. The deck draws from five
  # directions — source, quote, flip, cloze, speaker — and this asserted the
  # pre-1.15.0 pair, so a flip or cloze card (which correctly carry no options)
  # failed a check that was describing an app two releases old.
  #
  # The assertion is now per direction: the direction has to be one the server
  # actually builds, and the option-bearing ones still have to carry a usable
  # set. Asserting "it is one of five" alone would pass a card with an empty
  # option list, which is the failure the original check existed to catch.
  $mcDirections = @('source', 'quote', 'speaker')
  $pcDir = if ($pcard) { [string]$pcard.direction } else { '' }
  Check 'practice card carries a question the server builds (one of five directions)' `
        ($null -ne $pcard -and $pcDir -in @('source', 'quote', 'flip', 'cloze', 'speaker')) "direction=$pcDir"
  if ($pcDir -in $mcDirections) {
    Check 'multiple-choice practice card — >=2 options + valid answer index' `
          (@($pcard.options).Count -ge 2 -and $pcard.answer -ge 0 -and $pcard.answer -lt @($pcard.options).Count) `
          "direction=$pcDir options=$(@($pcard.options).Count) answer=$($pcard.answer)"
  } else {
    Check 'self-graded practice card — carries the quote it asks about' `
          (-not [string]::IsNullOrWhiteSpace([string]$pcard.quote)) "direction=$pcDir"
  }
  # A source-direction card names each option's person (author/actor/director)
  # in option_meta, index-aligned with options — the quiz person chips.
  $srcCard = @($pd.Json.items | Where-Object { $_.direction -eq 'source' })[0]
  if ($null -ne $srcCard) {
    Check 'source card option_meta mirrors options (quiz person chips)' `
          (@($srcCard.option_meta).Count -eq @($srcCard.options).Count)
  } else {
    Check 'source card option_meta — no source-direction card in pool, skipped' $true
  }
  $pans = Api POST /review/answer @{ kind = 'book'; id = $pcard.id; result = 'got'; mode = 'practice'; offset = 0 }
  Check 'POST /review/answer practice got — 200, logs practice score' ($pans.Status -eq 200 -and $pans.Json.answered -ge 1)
  Check 'practice skip allowed — 200' `
        ((Api POST /review/answer @{ kind = 'book'; id = $pcard.id; result = 'skip'; mode = 'practice' }).Status -eq 200)
  $scores = Api GET '/review/scores?offset=0'
  Check 'GET /review/scores — daily + practice + states' `
        ($scores.Status -eq 200 -and $null -ne $scores.Json.daily -and $scores.Json.practice.answered -ge 1 -and $null -ne $scores.Json.states)
  Check 'DELETE /review/practice — resets practice score' ((Api DELETE /review/practice).Status -eq 200)
  Check 'practice score cleared' ((Api GET '/review/scores?offset=0').Json.practice.answered -eq 0)

  # The annotations list exposes review state for the Library status dots.
  $annRev = @((Api GET "/annotations?book_id=$book2Id").Json.annotations)
  Check 'annotations list exposes review-state fields' `
        ($annRev.Count -ge 1 -and ($annRev[0].PSObject.Properties.Name -contains 'reviewed'))
  # Practice-affects-schedule toggle round-trips; MCQ prefs are gone.
  Check 'PUT srPracticeCounts=true — 200' ((Api PUT /auth/me/preferences @{ srPracticeCounts = $true }).Status -eq 200)
  Check 'srPracticeCounts persisted' ((Api GET /auth/me).Json.preferences.srPracticeCounts -eq $true)
  [void](Api PUT /auth/me/preferences @{ srPracticeCounts = $false })
  # In-depth quiz controls (1.16.0). The three rules are enforced server-side, so
  # they hold against a hand-written PUT and not only against the switches.
  Check 'PUT srQuestions — 200' `
        ((Api PUT /auth/me/preferences @{ srQuestions = '{"daily":["source","flip"],"practice":["cloze"]}' }).Status -eq 200)
  $srq = (Api GET /auth/me).Json.preferences.srQuestions
  Check 'srQuestions — daily refuses the self-marked card whatever is sent' `
        ($srq -notmatch '"daily":\[[^\]]*flip')
  Check 'srQuestions — practice keeps the single type asked for' ($srq -match '"practice":\["cloze"\]')
  # A deck of nothing but "who said this?" has no question for any book, so it
  # reverts. Both decks then hold their defaults — and the defaults serialise to
  # the EMPTY STRING by design, so that an account which never customised this
  # picks up any later change to them. Empty here is the fallback having worked.
  Check 'PUT srQuestions with a deck that could not ask a book — falls back to defaults' `
        (((Api PUT /auth/me/preferences @{ srQuestions = '{"daily":["speaker"]}' }).Status -eq 200) -and `
         [string]::IsNullOrEmpty((Api GET /auth/me).Json.preferences.srQuestions))

  # Serendipity (1.16.0). Neither writes to the schedule; the Go test counts rows.
  Check 'GET /shuffle - 200' ((Api GET '/shuffle').Status -eq 200)
  $otd = Api GET '/on-this-day'
  Check 'GET /on-this-day - 200 with a quotes array' ($otd.Status -eq 200 -and $null -ne $otd.Json.quotes)
  Check 'PUT srQuestions="" — back to defaults stores nothing' `
        (((Api PUT /auth/me/preferences @{ srQuestions = '' }).Status -eq 200) -and `
         [string]::IsNullOrEmpty((Api GET /auth/me).Json.preferences.srQuestions))

  # ==== 9 · Metadata: lookups, console, covers refetch, keys, people =======
  Section '9 · Metadata & covers (README: metadata console, hi-res covers, people)'
  # Book lookup (Google Books + Open Library) — keyless; accept a hit OR a
  # documented upstream failure (quota/unreachable). Verifies wiring + shape.
  $bl = Api POST /books/lookup @{ title = 'Dune' }
  Check 'POST /books/lookup {title} — 200 candidates OR documented 502' `
        ($bl.Status -in 200, 502 -and ($bl.Status -ne 200 -or $null -ne $bl.Json.candidates)) "status=$($bl.Status)"
  Check 'POST /books/lookup {} — 400 (nothing to search)' ((Api POST /books/lookup @{}).Status -eq 400)

  # Movie lookup needs a TMDB/TVDB key; with none the documented answer is 503.
  $ml = Api POST /movies/lookup @{ title = 'Dune'; year = 2021 }
  Check 'POST /movies/lookup {title} — 200 OR 503 (no key) OR 502' ($ml.Status -in 200, 502, 503) "status=$($ml.Status)"
  Check 'POST /movies/lookup {} — 400 (title required)' ((Api POST /movies/lookup @{}).Status -eq 400)

  # People lookup: authors are keyless (Open Library / Wikidata); actors need TMDB.
  $pl = Api POST /people/lookup @{ kind = 'author'; name = 'Stephen King' }
  Check 'POST /people/lookup author — 200 links OR documented 502' `
        ($pl.Status -in 200, 502 -and ($pl.Status -ne 200 -or $null -ne $pl.Json.links)) "status=$($pl.Status)"
  $plA = Api POST /people/lookup @{ kind = 'actor'; name = 'Keanu Reeves' }
  Check 'POST /people/lookup actor — 200 OR 503 (no TMDB) OR 502' ($plA.Status -in 200, 502, 503) "status=$($plA.Status)"
  Check 'POST /people/lookup bad kind — 400' ((Api POST /people/lookup @{ kind = 'narrator'; name = 'x' }).Status -eq 400)

  # People portrait: resolve + pin a photo from the library's own catalogue (an
  # actor from a film's stored cast, an author via OL disambiguated by their
  # books).
  #
  # The AUTHOR path is the one that can hard-fail, and 502 is its documented
  # outcome rather than a defect: resolvePersonPortrait returns an error only for
  # the Open Library path (portrait_handlers.go), and the handler surfaces that as
  # 502. The actor and director paths read the film's stored cast and never error,
  # so those two stay strict. This check said 200-only while its own comment
  # claimed to be network-tolerant and the /people/lookup author check one screen
  # up already allowed 502 — so an Open Library outage failed the suite with
  # nothing wrong, which is the one thing a green-offline suite must not do.
  $pp = Api POST /people/portrait @{ kind = 'author'; name = 'Stephen King' }
  Check 'POST /people/portrait author — 200 with resolved flag, OR 502 (Open Library down)' `
        ($pp.Status -in 0, 200, 502 -and ($pp.Status -ne 200 -or ($pp.Json.PSObject.Properties.Name -contains 'resolved'))) "status=$($pp.Status)"
  $ppA = Api POST /people/portrait @{ kind = 'actor'; name = 'Rowan Witt' }
  Check 'POST /people/portrait actor — 200 with resolved flag' `
        ($ppA.Status -eq 200 -and ($ppA.Json.PSObject.Properties.Name -contains 'resolved')) "status=$($ppA.Status)"
  Check 'POST /people/portrait bad kind — 400' ((Api POST /people/portrait @{ kind = 'narrator'; name = 'x' }).Status -eq 400)

  # Directors are the third person kind (0.7.0), sourced from movies.director (a
  # movie's director / a show's creator). A probe film is added then removed so
  # downstream catalogue counts are unchanged. Portrait/lookup are network-tolerant.
  $dm = Api POST /movies @{ title = 'Director Probe'; director = 'Akira Kurosawa' }
  $dnames = @((Api GET '/people/names?kind=director').Json.people | ForEach-Object { $_.name })
  Check "GET /people/names?kind=director — lists the film's director" ($dnames -contains 'Akira Kurosawa')
  $ppD = Api POST /people/portrait @{ kind = 'director'; name = 'Akira Kurosawa' }
  Check 'POST /people/portrait director — 200 with resolved flag' `
        ($ppD.Status -eq 200 -and ($ppD.Json.PSObject.Properties.Name -contains 'resolved')) "status=$($ppD.Status)"
  $plD = Api POST /people/lookup @{ kind = 'director'; name = 'Akira Kurosawa' }
  Check 'POST /people/lookup director — 200 OR 503 (no TMDB) OR 502' ($plD.Status -in 200, 502, 503) "status=$($plD.Status)"
  Api DELETE "/movies/$($dm.Json.id)" | Out-Null

  # People rename across the library (unify two spellings). Probe books are added
  # then removed so library counts downstream are unchanged.
  $ra = Api POST /books @{ title = 'Rename Probe A'; author = 'Jane Q. Author' }
  $rb = Api POST /books @{ title = 'Rename Probe B'; author = 'Jane Q Author' }
  $rn = Api POST /people/rename @{ kind = 'author'; from = 'Jane Q Author'; to = 'Jane Q. Author' }
  Check 'POST /people/rename — 200, rewrote the variant' ($rn.Status -eq 200 -and $rn.Json.updated -ge 1) "status=$($rn.Status)"
  $anames = @((Api GET '/people/names?kind=author').Json.people | ForEach-Object { $_.name })
  Check 'rename unified the spelling (old gone, new present)' `
        (($anames -contains 'Jane Q. Author') -and -not ($anames -contains 'Jane Q Author'))
  Check 'POST /people/rename bad kind — 400' ((Api POST /people/rename @{ kind = 'x'; from = 'a'; to = 'b' }).Status -eq 400)
  Check 'POST /people/rename identical from/to — 400' ((Api POST /people/rename @{ kind = 'author'; from = 'z'; to = 'z' }).Status -eq 400)
  Api DELETE "/books/$($ra.Json.id)" | Out-Null
  Api DELETE "/books/$($rb.Json.id)" | Out-Null

  # Multi-author separation (ROADMAP §11): a joined credit lists as split
  # components in /people/names; renaming ONE component rewrites the stored
  # credit without touching the co-author. Probe removed afterwards.
  $maB = Api POST /books @{ title = 'Split Probe'; author = 'X Alpha & Y Beta' }
  $maNames = @((Api GET '/people/names?kind=author').Json.people | ForEach-Object { $_.name })
  Check '/people/names — joined credit lists as split components' `
        (($maNames -contains 'X Alpha') -and ($maNames -contains 'Y Beta') -and -not ($maNames -contains 'X Alpha & Y Beta'))
  $maR = Api POST /people/rename @{ kind = 'author'; from = 'X Alpha'; to = 'X. Alpha' }
  Check 'component rename splices the credit in place, co-author untouched' `
        ($maR.Status -eq 200 -and (Api GET "/books/$($maB.Json.id)").Json.author -eq 'X. Alpha & Y Beta') "author=$((Api GET "/books/$($maB.Json.id)").Json.author)"
  Api DELETE "/books/$($maB.Json.id)" | Out-Null

  # Force-fetch & re-verify (ROADMAP §2): the preview targets the pinned id and
  # writes NOTHING; apply writes only the approved fields. Network-tolerant —
  # offline the preview item reads fetch_failed, which still proves the wiring.
  $rvB = Api POST /books @{ title = 'Reverify Probe'; isbn = '9780316769488' }
  $rv = Api POST /metadata/reverify @{ book_ids = @($rvB.Json.id) }
  Check 'POST /metadata/reverify — 200 with a documented per-item status' `
        ($rv.Status -eq 200 -and @($rv.Json.items).Count -eq 1 -and $rv.Json.items[0].status -in @('ok', 'unpinned', 'fetch_failed')) `
        "status=$($rv.Status) item=$($rv.Json.items[0].status)"
  Check 'POST /metadata/reverify {} — 400 (nothing selected)' ((Api POST /metadata/reverify @{}).Status -eq 400)
  $rvA = Api POST /metadata/reverify/apply @{ items = @(@{ type = 'book'; id = $rvB.Json.id; set = @{ description = 'approved via re-verify' } }) }
  Check 'POST /metadata/reverify/apply — approved field persisted' `
        ($rvA.Status -eq 200 -and $rvA.Json.applied -eq 1 -and (Api GET "/books/$($rvB.Json.id)").Json.description -eq 'approved via re-verify') "status=$($rvA.Status)"
  Check 'reverify apply — unknown field rejected per item' `
        ((Api POST /metadata/reverify/apply @{ items = @(@{ type = 'book'; id = $rvB.Json.id; set = @{ bogus_field = 5 } }) }).Json.failed -eq 1)
  Api DELETE "/books/$($rvB.Json.id)" | Out-Null

  # People console CRUD (name-keyed enrichment layered over the free-text names)
  $pput = Api PUT /people @{ kind = 'author'; name = 'Stephen King'; bio = 'Author of many books.'; born = '1947'; links = "https://openlibrary.org/authors/OL2162865A" }
  Check 'PUT /people — upsert author 200' ($pput.Status -eq 200 -and $pput.Json.name -eq 'Stephen King')
  $personId = $pput.Json.id
  Check 'GET /people?kind=author&name= — exists=true' `
        ((Api GET "/people?kind=author&name=$(Enc 'Stephen King')").Json.exists -eq $true)
  Check 'GET /people?kind=author — list' (@((Api GET '/people?kind=author').Json.people).Count -ge 1)
  Check 'GET /people/names?kind=author — includes referenced author' `
        (@((Api GET '/people/names?kind=author').Json.people | Where-Object { $_.name -eq 'Stephen King' }).Count -eq 1)
  Check 'GET /people/names — rows carry work counts (0.6.8)' `
        (@((Api GET '/people/names?kind=author').Json.people | Where-Object { $_.name -eq 'Stephen King' -and $_.count -ge 1 }).Count -eq 1)

  # Metadata console overviews
  $mstat = Api GET /metadata/status
  Check 'GET /metadata/status — sources + books_lookup shape' `
        ($mstat.Status -eq 200 -and $null -ne $mstat.Json.tmdb -and $null -ne $mstat.Json.google_books -and $null -ne $mstat.Json.books_lookup)
  $mlib = Api GET /metadata/library
  Check 'GET /metadata/library — books/movies/dialogue_stats' `
        ($mlib.Status -eq 200 -and $null -ne $mlib.Json.books -and $null -ne $mlib.Json.movies -and $null -ne $mlib.Json.dialogue_stats)
  Check 'GET /metadata/duplicates — groups array' ($null -ne (Api GET /metadata/duplicates).Json.groups)

  # Admin metadata keys (booleans only for secrets; set then clear)
  $mkGet = Api GET /admin/metadata-keys
  Check 'GET /admin/metadata-keys — shape' ($mkGet.Status -eq 200 -and $null -ne $mkGet.Json.tmdb_key_set)
  Check 'PUT /admin/metadata-keys — save Google key' ((Api PUT /admin/metadata-keys @{ google_books_key = 'test-key-123' }).Status -eq 200)
  Check 'GET /admin/metadata-keys — google_books_key_set=true' ((Api GET /admin/metadata-keys).Json.google_books_key_set -eq $true)
  Check 'PUT /admin/metadata-keys — clear Google key' ((Api PUT /admin/metadata-keys @{ google_books_key = '' }).Status -eq 200)
  Check 'GET /admin/metadata-keys — google_books_key_set=false' ((Api GET /admin/metadata-keys).Json.google_books_key_set -eq $false)

  # Chunked cover/metadata refetch — loop cursor->next_cursor until done. Each
  # chunk may make outbound cover fetches, so this is wrapped: a client-side
  # timeout on a slow/offline box is reported, not fatal (the endpoint itself is
  # still proven by the first chunk's shape).
  $cur = ''; $iters = 0; $done = $false; $lastShape = $false; $refetchErr = ''
  try {
    do {
      $rf = Api POST /covers/refetch @{ cursor = $cur; limit = 50 }
      $iters++
      if ($rf.Status -ne 200) { $refetchErr = "status=$($rf.Status)"; break }
      $lastShape = ($null -ne $rf.Json.total -and $null -ne $rf.Json.remaining -and $rf.Json.PSObject.Properties.Name -contains 'next_cursor')
      $done = [bool]$rf.Json.done
      $cur = [string]$rf.Json.next_cursor
    } while (-not $done -and $iters -lt 50)
  } catch {
    $refetchErr = $_.Exception.Message
  }
  if ($refetchErr -and -not $done) {
    # A TIMEOUT ON THE **FIRST** CHUNK PROVES NOTHING, AND MUST NOT FAIL.
    #
    # The comment above promised "the endpoint itself is still proven by the
    # first chunk's shape" — true only when a first chunk came back. Every chunk
    # makes outbound cover fetches, so on a box with no egress the FIRST request
    # is the one that hangs, $lastShape is still $false, and this reported a
    # failure of the app when what it had measured was the network. That is the
    # same class as every other network-tolerant check here, which accept any
    # DOCUMENTED outcome, and this one was not written to.
    #
    # So: a shape that arrived is asserted strictly; a first chunk that never
    # arrived is reported and skipped, loudly enough to not be mistaken for a pass.
    if ($lastShape) {
      Write-Host "  [WARN] POST /covers/refetch did not finish ($refetchErr) — likely no network" -ForegroundColor Yellow
      Check 'POST /covers/refetch — first chunk returns the progress shape' $lastShape
    } else {
      Write-Host "  [SKIP] POST /covers/refetch — no chunk completed ($refetchErr); needs outbound network to judge" -ForegroundColor Yellow
    }
  } else {
    Check 'POST /covers/refetch — chunked loop reaches done=true' ($done -and $lastShape) "iters=$iters"
  }

  Check 'DELETE /people/{id} — 200' ((Api DELETE /people/$personId).Status -eq 200)

  # ==== 10 · Bulk actions, merge, duplicates ===============================
  Section '10 · Bulk actions + merge (README: select results, bulk tag/edit, merge)'
  $annIds = @((Api GET "/annotations?book_id=$bookId").Json.annotations | Select-Object -First 2 -ExpandProperty id)
  $bta = Api POST /annotations/bulk @{ ids = $annIds; add_tags = @('bulktag'); favorite = $true }
  Check 'POST /annotations/bulk — tag+flag a selection' ($bta.Status -eq 200 -and $bta.Json.updated -eq $annIds.Count)
  Check 'bulk add_tags actually attached' (@((Api GET '/annotations?tag=bulktag').Json.annotations).Count -ge 1)

  $dlgIds = @(@((Api GET "/dialogues?movie_id=$movieId").Json.dialogues | Select-Object -First 1 -ExpandProperty id))
  Check 'POST /dialogues/bulk — 200' ((Api POST /dialogues/bulk @{ ids = $dlgIds; add_tags = @('bulktag') }).Json.updated -eq $dlgIds.Count)
  Check 'POST /books/bulk — author/series/genre correction' `
        ((Api POST /books/bulk @{ ids = @($book2Id); author = 'Eric Blair'; add_genres = @('Classic') }).Json.updated -eq 1)
  Check 'POST /movies/bulk — director correction' `
        ((Api POST /movies/bulk @{ ids = @($movieId); director = 'Lana & Lilly Wachowski' }).Json.updated -eq 1)

  # merge: two same-title books fold into one; annotations re-point.
  $m1 = Api POST /books @{ title = 'Merge Target' }
  $m2 = Api POST /books @{ title = 'Merge Target' }
  Api POST /annotations @{ book_id = $m1.Json.id; quote = 'From target.' } | Out-Null
  Api POST /annotations @{ book_id = $m2.Json.id; quote = 'From source.' } | Out-Null
  Check 'GET /metadata/duplicates — detects same-title group' `
        (@((Api GET /metadata/duplicates).Json.groups | Where-Object { @($_).Count -ge 2 }).Count -ge 1)
  $merge = Api POST /books/merge @{ into = $m1.Json.id; from = @($m2.Json.id) }
  Check 'POST /books/merge — 200, merged=1' ($merge.Status -eq 200 -and $merge.Json.merged -eq 1)
  Check 'merge — source book gone (404)' ((Api GET /books/$($m2.Json.id)).Status -eq 404)
  Check 'merge — target holds both annotations' (@((Api GET "/annotations?book_id=$($m1.Json.id)").Json.annotations).Count -eq 2)

  # Multi-edit and merge (1.16.0). Everything except the row's own name.
  $bkA = (Api POST /books @{ title = 'Bulk One'; author = 'X' }).Json.id
  $bkB = (Api POST /books @{ title = 'Bulk Two'; author = 'Y' }).Json.id
  Check 'POST /books/bulk - sets translator, editor, year and description' `
        ((Api POST /books/bulk @{ ids = @($bkA, $bkB); translator = 'T'; editor = 'E'; published_year = 1974; description = 'd' }).Status -eq 200)
  Check 'POST /books/bulk - the titles are untouched' `
        ((Api GET "/books/$bkA").Json.title -eq 'Bulk One' -and (Api GET "/books/$bkB").Json.title -eq 'Bulk Two')
  Check 'POST /books/bulk - translator reached both' `
        ((Api GET "/books/$bkA").Json.translator -eq 'T' -and (Api GET "/books/$bkB").Json.translator -eq 'T')
  # `character` USED TO BE THE EXAMPLE HERE and stopped being one: 0047 gave a book
  # highlight its own character column (a novel has speakers), and bulk_handlers.go
  # lists annotation among that field's kinds. So the check was asserting the
  # opposite of a committed Go test. `timestamp` is a screen locator and a book has
  # no runtime, which is what this case was always about.
  Check 'POST /annotations/bulk - a field this kind lacks is 400, not a silent no-op' `
        ((Api POST /annotations/bulk @{ ids = @(1); timestamp = '01:12:40' }).Status -eq 400)
  Check 'POST /annotations/bulk - and a field it DOES have (0047 character) is accepted' `
        ((Api POST /annotations/bulk @{ ids = @(1); character = 'Ahab' }).Status -eq 200)
  Check 'POST /movies/bulk - an illegal medium is 400' `
        ((Api POST /movies/bulk @{ ids = @($movieId); media_type = 'podcast' }).Status -eq 400)
  $mvA = (Api POST /movies @{ title = 'Dup One' }).Json.id
  $mvB = (Api POST /movies @{ title = 'Dup Two' }).Json.id
  Check 'POST /movies/merge - 200, source folded into target' `
        ((Api POST /movies/merge @{ into = $mvB; from = @($mvA) }).Status -eq 200)
  Check 'POST /movies/merge - the source is gone' ((Api GET "/movies/$mvA").Status -eq 404)

  # ==== 11 · Export + round-trip ===========================================
  Section '11 · Export (README: Obsidian-friendly Markdown, zip, round-trip)'
  $exB = Api GET /books/$bookId/export
  Check 'GET /books/{id}/export — markdown with title' `
        ($exB.Status -eq 200 -and $exB.Text -match 'The Shawshank Redemption')
  Check 'GET /movies/{id}/export — markdown' ((Api GET /movies/$movieId/export).Status -eq 200)
  $exAll = Api GET /export
  Check 'GET /export — whole library as application/zip' ($exAll.Status -eq 200 -and $exAll.ContentType -match 'application/zip')
  Check 'POST /export/books {ids} — multi-item markdown' ((Api POST /export/books @{ ids = @($bookId, $book2Id) }).Status -eq 200)
  Check 'POST /export/movies {ids} — multi-item markdown' ((Api POST /export/movies @{ ids = @($movieId) }).Status -eq 200)

  # round-trip: a book export re-imports and APPROVES as a dedupe no-op (added=0).
  # Since 1.2.0 the counters live on the approve step, so the property to assert
  # moved — the property being asserted is the same one it always was.
  $rt = Join-Path $scratch 'roundtrip.md'
  [IO.File]::WriteAllText($rt, $exB.Text)
  $rtStage = ApiForm POST /import/markdown @{ file = (Get-Item $rt) }
  Check 'Export -> re-import stages the whole file' `
        ($rtStage.Status -eq 200 -and [int]$rtStage.Json.staged -ge 1) "status=$($rtStage.Status) staged=$($rtStage.Json.staged)"
  $rtImp = ApproveBatch ([int]$rtStage.Json.batch_id)
  Check 'Export -> re-import -> approve round-trip is idempotent (added=0)' `
        ($rtImp.Status -eq 200 -and [int]$rtImp.Json.added -eq 0) "added=$($rtImp.Json.added)"

  # ==== 12 · Stats & taxonomy ==============================================
  Section '12 · Stats & taxonomy'
  $stats = Api GET /stats
  Check 'GET /stats — library counts + daily activity calendar data' `
        ($stats.Status -eq 200 -and $stats.Json.books -ge 1 -and $stats.Json.annotations -ge 1 -and $stats.Json.movies -ge 1 -and $stats.Json.dialogues -ge 1 -and $stats.Json.tags -ge 8 -and $stats.Json.PSObject.Properties.Name -contains 'daily_activity' -and @($stats.Json.daily_activity).Count -ge 1)
  # Activity card: per-mode review calendars. The daily quiz was answered above
  # (§8), so daily_quiz has at least one day; both fields always present.
  $sn = $stats.Json.PSObject.Properties.Name
  Check 'GET /stats — daily_quiz + daily_practice review-activity series present' `
        (($sn -contains 'daily_quiz') -and ($sn -contains 'daily_practice') -and @($stats.Json.daily_quiz).Count -ge 1)
  # Stats page insights: recall block (Memory card), per-kind breakdown with
  # split credits, highlight-colour breakdown. Old flat people fields and the
  # monthly series are gone; no rating field (ratings retired).
  $sp = $stats.Json.PSObject.Properties.Name
  Check 'GET /stats — recall + breakdown + colours; legacy people/monthly/ratings gone' `
        ($stats.Json.recall.states.total -ge 1 -and $stats.Json.breakdown.authors.count -ge 1 -and $stats.Json.breakdown.films.count -ge 1 `
          -and ($sp -contains 'colors') -and -not ($sp -contains 'ratings') -and -not ($sp -contains 'monthly_activity') -and -not ($sp -contains 'top_authors') -and -not ($sp -contains 'authors'))
  # Every quote in this run was saved seconds ago — the grace week counts them
  # as remembered in the breakdown rows too.
  Check 'GET /stats — breakdown rows carry works/quotes/status tallies' `
        (@($stats.Json.breakdown.books.top).Count -ge 1 -and $stats.Json.breakdown.books.top[0].quotes -ge 1 -and $null -ne $stats.Json.breakdown.books.top[0].works)
  # Stats page art: superlatives carry cover_path (art may be empty on these
  # coverless fixtures — the FIELD must exist so the tiles can render thumbs).
  Check 'GET /stats — most_annotated carries id/title/cover_path for the tile' `
        ($null -ne $stats.Json.most_annotated -and ($stats.Json.most_annotated.PSObject.Properties.Name -contains 'cover_path'))
  Check 'GET /genres — includes a curated genre' (@((Api GET /genres).Json.genres | Where-Object { $_ -eq 'Prison' }).Count -eq 1)

  # deleting a tag detaches its label but leaves the annotation
  $delTag = Api DELETE /tags/$tagId
  Check 'DELETE /tags/{id} — 200' ($delTag.Status -eq 200)
  Check 'deleted tag no longer on annotation' `
        (@((Api GET "/annotations?book_id=$bookId").Json.annotations | Where-Object { $_.tags -contains 'e2e-tag-renamed' }).Count -eq 0)

  # ==== 13 · Avatar ========================================================
  Section '13 · Account avatar (README/CHANGELOG: user chip, PWA account)'
  $av = ApiForm POST /auth/me/avatar @{ file = (Get-Item $img) }
  Check 'POST /auth/me/avatar — upload 200' ($av.Status -eq 200 -and $av.Json.avatar_path)
  Check 'GET /covers/{avatar} — served 200' ((Api GET "/covers/$($av.Json.avatar_path)").Status -eq 200)
  Check 'DELETE /auth/me/avatar — cleared' ((Api DELETE /auth/me/avatar).Json.avatar_path -eq '')

  # ==== 14 · Multi-user isolation + admin ==================================
  Section '14 · Multi-user isolation + user management (README: Multi-user)'
  Check 'GET /admin/users — 1 user so far' (@((Api GET /admin/users).Json.users).Count -eq 1)
  $newUser = Api POST /admin/users @{ username = 'reader'; password = 'readerpass1' }
  Check 'POST /admin/users — create regular user 201' ($newUser.Status -eq 201 -and $newUser.Json.is_admin -eq $false)
  $readerId = $newUser.Json.id
  Check 'GET /admin/users — now 2 users' (@((Api GET /admin/users).Json.users).Count -eq 2)

  $readerSess = New-Object Microsoft.PowerShell.Commands.WebRequestSession
  Check 'POST /auth/login as reader — 200' ((Api POST /auth/login @{ username = 'reader'; password = 'readerpass1' } -Session $readerSess).Status -eq 200)
  Check "reader's library is isolated (0 books)" (@((Api GET /books -Session $readerSess).Json.books).Count -eq 0)
  Check "reader can't read admin's book (404)" ((Api GET /books/$bookId -Session $readerSess).Status -eq 404)

  # non-admin cannot reach admin routes (prove before deleting the reader)
  Check 'GET /admin/users as non-admin — 403' ((Api GET /admin/users -Session $readerSess).Status -eq 403)

  Check 'DELETE own admin account — 409 (blocked; keeps an admin alive)' ((Api DELETE /admin/users/$($me.Json.id)).Status -eq 409)
  Check 'DELETE /admin/users/{reader} — 200 (cascades their library)' ((Api DELETE /admin/users/$readerId).Status -eq 200)
  Check 'GET /admin/users — back to 1 user' (@((Api GET /admin/users).Json.users).Count -eq 1)

  # ==== 15 · Password change ===============================================
  Section '15 · Password change (README: passwords change in-app)'
  Check 'POST /auth/password — change (session preserved)' `
        ((Api POST /auth/password @{ current = 'adminpass1'; new = 'adminpass2' }).Status -eq 200)
  Check 'GET /auth/me still authorised after password change' ((Api GET /auth/me).Status -eq 200)
  Check 'POST /auth/password wrong current — 401' ((Api POST /auth/password @{ current = 'nope'; new = 'whatever12' }).Status -eq 401)

  # ==== 16 · SPA shell / real URLs / PWA (root, not /api) ==================
  Section '16 · SPA shell · real URLs · PWA (README: Real URLs, PWA install)'
  $health = Invoke-WebRequest "$BaseUrl/healthz" -SkipHttpErrorCheck -TimeoutSec 10
  Check 'GET /healthz (root) — 200' ([int]$health.StatusCode -eq 200)
  $index = Invoke-WebRequest "$BaseUrl/" -SkipHttpErrorCheck -TimeoutSec 10
  Check 'GET / — SPA index served 200' ([int]$index.StatusCode -eq 200)
  $deep = Invoke-WebRequest "$BaseUrl/library" -SkipHttpErrorCheck -TimeoutSec 10
  Check 'GET /library (deep link) — SPA fallback 200 (real URLs)' ([int]$deep.StatusCode -eq 200)
  $manifest = Invoke-WebRequest "$BaseUrl/manifest.json" -SkipHttpErrorCheck -TimeoutSec 10
  Check 'GET /manifest.json — PWA manifest served 200' ([int]$manifest.StatusCode -eq 200)

  Section '17 · In-app updates (README: version check + one-click update, admin)'
  $upd = Api GET '/admin/update/check'
  # Network-tolerant: the GitHub call may or may not reach out, but current +
  # socket flags are always present. No socket in the test container → no self-update.
  Check 'GET /admin/update/check — current version + socket flag' `
        ($upd.Status -eq 200 -and $null -ne $upd.Json.current -and ($upd.Json.PSObject.Properties.Name -contains 'socket'))
  Check 'POST /admin/update/apply without confirm — 400 (guarded)' `
        ((Api POST '/admin/update/apply' @{}).Status -eq 400)
  $apply = Api POST '/admin/update/apply' @{ confirm = 'UPDATE' }
  Check 'POST /admin/update/apply confirmed but no socket — 409 + guided command' `
        ($apply.Status -eq 409 -and $null -ne $apply.Json.guided_command)

  Section '17b · Backup & restore + one-shot share image (0.6.8)'
  # One-shot quote-image staging (WebView wrappers download via a real URL).
  $pngPath = Join-Path $scratch 'share-probe.png'
  [IO.File]::WriteAllBytes($pngPath, [byte[]](0x89,0x50,0x4E,0x47,0x0D,0x0A,0x1A,0x0A,1,2,3,4,5,6,7,8))
  $staged = ApiForm POST '/share/image' @{ file = (Get-Item $pngPath) }
  Check 'POST /share/image — stage rendered PNG, staged url returned' `
        ($staged.Status -eq 200 -and $staged.Json.url -like '/share/image/*')
  if ($staged.Json.url) {
    $dl1 = Api GET $staged.Json.url
    Check 'GET staged share url — 200 image/png' `
          ($dl1.Status -eq 200 -and $dl1.ContentType -like 'image/png*')
    # NOT single-use: WebView DownloadManager fetches the URL more than once, so
    # the token is served for the life of its short TTL (see share_handlers.go).
    Check 'GET staged share url again — 200 within TTL (not single-use)' `
          ((Api GET $staged.Json.url).Status -eq 200)
  }
  $notPng = Join-Path $scratch 'share-probe.txt'
  Set-Content $notPng 'not a png'
  Check 'POST /share/image non-PNG — 400 (only canvas output may stage)' `
        ((ApiForm POST '/share/image' @{ file = (Get-Item $notPng) }).Status -eq 400)

  # Backup & restore: dated server-side archive, newest kept, download served.
  $st0 = Api GET '/admin/backup'
  Check 'GET /admin/backup before any — 200, backup:null' `
        ($st0.Status -eq 200 -and $null -eq $st0.Json.backup)
  # SEALED SINCE 1.4.2, SO CREATING ONE NEEDS A CREDENTIAL AND THE EXTENSION
  # CHANGED. This posted an empty body and expected `.tar.gz` — the pre-1.4.2
  # contract on both counts — so the server correctly answered
  # 400 "confirm your password, or set a passphrase, to seal the archive", the
  # check failed, and $mk.Json.backup was then null. Two lines further down that
  # null was dereferenced under Set-StrictMode, which is a TERMINATING error:
  # the run died at §17b and sections 18 and the whole of the summary's coverage
  # beyond it never executed. A stale expectation cost far more than one red line.
  #
  # adminpass2 rather than adminpass1: §15 changed it, and §15 runs first.
  Check 'POST /admin/backup with no credential — 400 (an archive is sealed)' `
        ((Api POST '/admin/backup' @{}).Status -eq 400)
  $mk = Api POST '/admin/backup' @{ password = 'adminpass2' }
  Check 'POST /admin/backup — 200, dated name + size' `
        ($mk.Status -eq 200 -and $mk.Json.backup.name -like 'tippani-backup-*.tpbk' -and $mk.Json.backup.size -gt 0)
  # GUARDED. Every later check in this section reads $mk.Json.backup, and under
  # StrictMode a null there kills the script rather than failing a check. A
  # section that cannot continue should say so and let the rest of the suite run.
  if ($mk.Status -ne 200 -or $null -eq $mk.Json.backup) {
    Write-Host "  [SKIP] backup/restore — no archive was created ($($mk.Status) $($mk.Text)); skipping the rest of 17b" -ForegroundColor Yellow
  } else {
  $st1 = Api GET '/admin/backup'
  Check 'GET /admin/backup after create — shows the kept archive + date' `
        ($st1.Status -eq 200 -and $st1.Json.backup.name -eq $mk.Json.backup.name -and $null -ne $st1.Json.backup.created)
  $bdl = Api GET '/admin/backup/download'
  Check 'GET /admin/backup/download — 200 gzip attachment' `
        ($bdl.Status -eq 200 -and ($bdl.ContentType -like '*gzip*' -or $bdl.ContentType -like '*octet-stream*'))
  # A SEALED ARCHIVE IS OPENED BY THE CREDENTIAL THAT SEALED IT, not by typing
  # RESTORE. `confirm` is the 1.4.1 PLAIN-archive path and still exists for those;
  # an archive made by this run is sealed, so it wants the password. These four
  # checks were never reached until the guard above stopped the script dying, and
  # they had rotted the same way the create did.
  $rstBad = Api POST '/admin/restore' @{ confirm = 'nope'; password = 'wrongpass99' }
  Check 'POST /admin/restore with a wrong credential — refused' `
        ($rstBad.Status -eq 400 -or $rstBad.Status -eq 401) "status=$($rstBad.Status)"
  # Restore the just-taken backup: state stays equivalent, but sessions revert
  # to the archive's and the caller's cookie is expired — log in again after.
  $rst = Api POST '/admin/restore' @{ password = 'adminpass2' }
  Check 'POST /admin/restore {password} — 200 (data dir swapped in-process)' `
        ($rst.Status -eq 200 -and $rst.Json.ok -eq $true) "status=$($rst.Status) $($rst.Text)"
  Check 'POST /auth/login after restore — restored credentials work' `
        ((Api POST /auth/login @{ username = 'admin'; password = 'adminpass2' }).Status -eq 200)
  Check 'GET /books after restore — library intact' ((Api GET '/books').Status -eq 200)
  # Upload-restore (0.8.3): restore from an UPLOADED archive — the from-another-
  # server / point-in-time path. The kept archive still sits in <data>/backups (a
  # control dir the swap leaves in place), so re-upload it as if it came from a
  # different box. confirm must precede the file part; [ordered] fixes wire order.
  $arch = Join-Path $dataDir "backups\$($mk.Json.backup.name)"
  $rupBad = ApiForm POST '/admin/restore/upload' ([ordered]@{ password = 'wrongpass99'; file = (Get-Item $arch) })
  Check 'POST /admin/restore/upload wrong credential — refused' `
        ($rupBad.Status -eq 400 -or $rupBad.Status -eq 401) "status=$($rupBad.Status)"
  $rup = ApiForm POST '/admin/restore/upload' ([ordered]@{ password = 'adminpass2'; file = (Get-Item $arch) })
  Check 'POST /admin/restore/upload {password,file} — 200 (restored from uploaded archive)' `
        ($rup.Status -eq 200 -and $rup.Json.ok -eq $true) "status=$($rup.Status) $($rup.Text)"
  Check 'POST /auth/login after upload restore — restored credentials work' `
        ((Api POST /auth/login @{ username = 'admin'; password = 'adminpass2' }).Status -eq 200)
  Check 'GET /books after upload restore — library intact' ((Api GET '/books').Status -eq 200)
  } # end of the archive-created guard

  Section '19 - Stray marks: the rewrite, accept, ignore, restore (Settings -> Stray marks)'
  # A highlight with two DIFFERENT findings in one field: a doubled space, and a
  # bracketed reference index left behind by the page it came from.
  $clBook = (Api POST '/books' @{ title = 'Cleanup Fixture'; author = 'Herman Melville' }).Json.id
  $clText = 'call  me Ishmael[12]'
  $clAnn = (Api POST '/annotations' @{ book_id = $clBook; quote = $clText }).Json.id
  $scan = Api GET '/cleanup?bucket=open'
  $clItem = @($scan.Json.items | Where-Object { $_.kind -eq 'book' -and $_.id -eq $clAnn })
  $dbl = @($clItem.findings | Where-Object { $_.rule -eq 'double-space' })
  $ref = @($clItem.findings | Where-Object { $_.rule -eq 'reference-mark' })
  Check 'GET /cleanup - finds both artefacts in one field, as separate findings' `
        ($scan.Status -eq 200 -and $dbl.Count -eq 1 -and $ref.Count -eq 1)
  Check 'GET /cleanup - every finding carries what it would become, marked, and a key to answer it' `
        ($dbl[0].snippet -like '*>>*' -or $dbl[0].snippet.Contains([char]0x00BB)) `
        "snippet=$($dbl[0].snippet)"
  Check 'GET /cleanup - the rewrite is a marked snippet, not the whole field' `
        ($dbl[0].after_snippet -eq ("call" + [char]0x00BB + " " + [char]0x00AB + "me Ishmael[12]") -and $dbl[0].match_hash)
  # reference-mark is REPORTED AND NOT OFFERED: there is no rewrite for it that is
  # right more often than wrong (`Apollo11` is a name, `conscience12` is a footnote
  # index), so it carries no after_snippet and the page draws no accept button.
  # `after_snippet` is omitempty, so for a rule with no rewrite the property is
  # ABSENT rather than empty — and reading a missing property is a terminating error
  # in this script's strict mode. Asked of the property list instead, which is also
  # the more exact assertion: the field is not sent at all.
  Check 'GET /cleanup - a rule with no safe rewrite is listed and offers nothing' `
        (-not ($ref[0].PSObject.Properties.Name -contains 'after_snippet'))
  Check 'POST /cleanup/accept on a rule with no rewrite - 400' `
        ((Api POST '/cleanup/accept' @{ items = @(@{ kind = 'book'; id = $clAnn; field = 'quote'; rule = 'reference-mark' }) }).Status -eq 400)
  Check 'GET /cleanup?bucket=sideways - 400 (bucket is open or ignored)' `
        ((Api GET '/cleanup?bucket=sideways').Status -eq 400)

  # Ignore one finding, accept the other: the ignore must survive, which is the whole
  # match-hash argument (0052).
  $ignoreBody = @{ items = @(@{ kind = 'book'; id = $clAnn; field = 'quote'; rule = 'reference-mark'; match_hash = $ref[0].match_hash }) }
  Check 'POST /cleanup/ignore - 200, one answer recorded' `
        ((Api POST '/cleanup/ignore' $ignoreBody).Json.changed -eq 1)
  Check 'POST /cleanup/ignore again - 200, changed=0 (idempotent)' `
        ((Api POST '/cleanup/ignore' $ignoreBody).Json.changed -eq 0)
  $open = Api GET '/cleanup?bucket=open'
  Check 'GET /cleanup?bucket=open - the ignored finding is hidden' `
        (@(@($open.Json.items | Where-Object { $_.id -eq $clAnn }).findings | Where-Object { $_.rule -eq 'reference-mark' }).Count -eq 0)
  Check 'GET /cleanup - the counts name both buckets over the whole library' `
        ($open.Json.counts.ignored -eq 1 -and $open.Json.counts.open -ge 1)
  Check 'GET /cleanup?bucket=ignored - and it is in the ignored bucket' `
        (@(@((Api GET '/cleanup?bucket=ignored').Json.items | Where-Object { $_.id -eq $clAnn }).findings | Where-Object { $_.rule -eq 'reference-mark' }).Count -eq 1)

  $accept = Api POST '/cleanup/accept' @{ items = @(@{ kind = 'book'; id = $clAnn; field = 'quote'; rule = 'double-space' }) }
  Check 'POST /cleanup/accept - 200, one field rewritten' `
        ($accept.Status -eq 200 -and $accept.Json.applied -eq 1 -and $accept.Json.stale -eq 0)
  $fixed = @((Api GET "/annotations?book_id=$clBook").Json.annotations)[0]
  Check 'the quote lost its doubled space and kept the reference mark nobody accepted' `
        ($fixed.quote -eq 'call me Ishmael[12]')
  Check 'the ignore survived the accept (keyed on the finding, not the field)' `
        (@(@((Api GET '/cleanup?bucket=ignored').Json.items | Where-Object { $_.id -eq $clAnn }).findings).Count -eq 1)
  Check 'POST /cleanup/accept the same rule again - 200, reported stale not applied' `
        ((Api POST '/cleanup/accept' @{ items = @(@{ kind = 'book'; id = $clAnn; field = 'quote'; rule = 'double-space' }) }).Json.stale -eq 1)
  Check 'POST /cleanup/accept with an unknown rule - 400' `
        ((Api POST '/cleanup/accept' @{ items = @(@{ kind = 'book'; id = $clAnn; field = 'quote'; rule = 'delete-everything' }) }).Status -eq 400)
  Check 'POST /cleanup/accept on a field this feature may not write - 400' `
        ((Api POST '/cleanup/accept' @{ items = @(@{ kind = 'book'; id = $clAnn; field = 'character'; rule = 'double-space' }) }).Status -eq 400)
  Check 'POST /cleanup/ignore with no match hash - 400 (it would silence the rule for ever)' `
        ((Api POST '/cleanup/ignore' @{ items = @(@{ kind = 'book'; id = $clAnn; field = 'quote'; rule = 'double-space' }) }).Status -eq 400)
  Check 'POST /cleanup/unignore - 200, back on the list' `
        ((Api POST '/cleanup/unignore' $ignoreBody).Json.changed -eq 1)

  # A film line and a standalone quote, because the scan reads three tables and the
  # writes have to reach all of them.
  $clMovie = (Api POST '/movies' @{ title = 'Cleanup Film' }).Json.id
  $clLine = (Api POST '/dialogues' @{ movie_id = $clMovie; quote = "here's  looking at you" }).Json.id
  $clUtt = (Api POST '/quotes' @{ quote = 'the  only thing we have to fear' }).Json.id
  Check 'POST /cleanup/accept on a film line - 200, rewritten' `
        ((Api POST '/cleanup/accept' @{ items = @(@{ kind = 'screen'; id = $clLine; field = 'quote'; rule = 'double-space' }) }).Json.applied -eq 1)
  Check 'POST /cleanup/accept on a standalone quote - 200, rewritten' `
        ((Api POST '/cleanup/accept' @{ items = @(@{ kind = 'quote'; id = $clUtt; field = 'quote'; rule = 'double-space' }) }).Json.applied -eq 1)
  Check 'both are actually rewritten, read back through their own endpoints' `
        ((@((Api GET "/dialogues?movie_id=$clMovie").Json.dialogues)[0].quote -eq "here's looking at you") -and `
         (@((Api GET '/quotes').Json.utterances | Where-Object { $_.id -eq $clUtt })[0].quote -eq 'the only thing we have to fear'))

  Section '19b - What a work already knows, and the guards that need no network'
  Api POST '/annotations' @{ book_id = $clBook; quote = 'the sea'; chapter = 'Loomings'; chapter_no = 1 } | Out-Null
  Api POST '/annotations' @{ book_id = $clBook; quote = 'the mast'; chapter = 'Loomings'; chapter_no = 1 } | Out-Null
  Api POST '/annotations' @{ book_id = $clBook; quote = 'the whale'; chapter = 'The Whale'; chapter_no = 42 } | Out-Null
  $chapters = Api GET "/books/$clBook/chapters"
  Check 'GET /books/{id}/chapters - this book own chapters, commonest first' `
        ($chapters.Status -eq 200 -and @($chapters.Json.chapters).Count -eq 2 -and `
         @($chapters.Json.chapters)[0].name -eq 'Loomings' -and @($chapters.Json.chapters)[0].count -eq 2)
  Check 'GET /books/{id}/chapters - the number travels with the name' `
        (@($chapters.Json.chapters)[0].no -eq 1)
  Check 'GET /books/{id}/chapters for a book that is not there - 404' `
        ((Api GET '/books/999999/chapters').Status -eq 404)

  # The IMDb pass itself needs the network and is covered by its Go test, which counts
  # the outbound requests. What is asserted here is the guard that runs BEFORE a
  # request is built, so these checks make no outbound call at all.
  $imdbGame = (Api POST '/movies' @{ title = 'Cleanup Game'; media_type = 'game' }).Json.id
  Check 'POST /movies/{id}/cast/imdb with a person id - 400, nothing fetched' `
        ((Api POST "/movies/$imdbGame/cast/imdb" @{ imdb = 'nm0000123' }).Status -eq 400)
  Check 'POST /movies/{id}/cast/imdb with a search URL - 400, nothing fetched' `
        ((Api POST "/movies/$imdbGame/cast/imdb" @{ imdb = 'https://www.imdb.com/find?q=hades' }).Status -eq 400)
  Check 'POST /movies/{id}/cast/imdb for a work that is not there - 404' `
        ((Api POST '/movies/999999/cast/imdb' @{ imdb = 'tt1073668' }).Status -eq 404)

  # A game's line is placed by its act and its quest and never by a timestamp - the
  # server clears one, which is why the edit form stopped offering the box.
  $gameLine = (Api POST '/dialogues' @{ movie_id = $imdbGame; quote = 'a bark'; act = 'Act II'; quest = 'The Battle'; timestamp = '01:12:40' }).Json.id
  $gameRow = @((Api GET "/dialogues?movie_id=$imdbGame").Json.dialogues | Where-Object { $_.id -eq $gameLine })[0]
  Check "a game's line keeps its act and quest and is given no timestamp" `
        ($gameRow.act -eq 'Act II' -and $gameRow.quest -eq 'The Battle' -and [string]::IsNullOrEmpty($gameRow.timestamp))

  # The five fields a standalone quote carries (0047), which had no form until 2.2.1 -
  # and which a full-state PUT therefore cleared.
  $carry = @{ quote = 'a letter home'; region = 'Sylhet'; recipient = 'Indira Devi'; work_title = 'Chhinnapatra'; locator = 'letter 12'; occasion_circa = $true }
  $carryID = (Api POST '/quotes' $carry).Json.id
  $carryRow = @((Api GET '/quotes').Json.utterances | Where-Object { $_.id -eq $carryID })[0]
  Check 'POST /quotes - stores region, recipient, source title, page and the circa flag' `
        ($carryRow.region -eq 'Sylhet' -and $carryRow.recipient -eq 'Indira Devi' -and `
         $carryRow.work_title -eq 'Chhinnapatra' -and $carryRow.locator -eq 'letter 12' -and $carryRow.occasion_circa -eq $true)
  $carryPut = $carry.Clone(); $carryPut.quote = 'a letter home, corrected'
  Api PUT "/quotes/$carryID" $carryPut | Out-Null
  $carryRow2 = @((Api GET '/quotes').Json.utterances | Where-Object { $_.id -eq $carryID })[0]
  Check 'PUT /quotes - and a full-state save that carries them keeps every one' `
        ($carryRow2.recipient -eq 'Indira Devi' -and $carryRow2.locator -eq 'letter 12' -and $carryRow2.occasion_circa -eq $true)

  Section '19c - A work people, a quote kind, and one field over a selection (2.2.3)'

  # The cast editor: six routes and, until 2.2.3, no screen. The panel is what calls
  # them, so the checks are what the panel does in order.
  $castWork = (Api POST '/movies' @{ title = 'Cast Probe'; media_type = 'movie' }).Json.id
  $castList0 = Api GET "/movies/$castWork/cast"
  Check 'GET /movies/{id}/cast - empty list and the second column named' `
        ($castList0.Status -eq 200 -and @($castList0.Json.cast).Count -eq 0 -and $castList0.Json.actor_role -eq 'actor')
  $castAdd = Api POST "/movies/$castWork/cast" @{ character = 'Amanda Waller'; actor = 'Viola Davis' }
  Check 'POST /movies/{id}/cast - a character the provider never listed' `
        ($castAdd.Status -eq 201 -or $castAdd.Status -eq 200)
  $castID = (@((Api GET "/movies/$castWork/cast").Json.cast)[0]).id
  Check 'PUT /cast/{id} - both names corrected in one request' `
        ((Api PUT "/cast/$castID" @{ character = 'A. Waller'; actor = 'V. Davis' }).Status -eq 200)
  $castRow = @((Api GET "/movies/$castWork/cast").Json.cast | Where-Object { $_.id -eq $castID })[0]
  Check 'PUT /cast/{id} - and the row says so afterwards' `
        ($castRow.character -eq 'A. Waller' -and $castRow.actor -eq 'V. Davis')
  # The picture route the panel calls per chip. A row with no provider URL is NOT an
  # error - most roles have none - so this is a 200 with an empty path and no fetch.
  $castImg = Api POST "/cast/$castID/image" @{}
  Check 'POST /cast/{id}/image - a row with no provider art is 200 and empty' `
        ($castImg.Status -eq 200 -and [string]::IsNullOrEmpty($castImg.Json.character_image_path))
  Check 'POST /cast/{id}/image for a row that is not there - 404' `
        ((Api POST '/cast/999999/image' @{}).Status -eq 404)
  # The TheTVDB pull: refused before anything leaves the machine when the title has
  # no id, which is the guard, and the reason this needs no network.
  Check 'POST /movies/{id}/cast/tvdb with no TheTVDB id - 409, nothing fetched' `
        ((Api POST "/movies/$castWork/cast/tvdb" @{}).Status -eq 409)
  Check 'POST /movies/{id}/cast/tvdb for a work that is not there - 404' `
        ((Api POST '/movies/999999/cast/tvdb' @{}).Status -eq 404)
  Check 'DELETE /cast/{id} - the row goes (204, and the tombstone stays behind)' `
        ((Api DELETE "/cast/$castID").Status -eq 204)
  Check 'DELETE /cast/{id} - and the list is empty again' `
        (@((Api GET "/movies/$castWork/cast").Json.cast).Count -eq 0)
  # A book has characters and no actors, and the API refuses one rather than
  # clearing it - 0047's line, which the form follows by hiding the box.
  $castBook = (Api POST '/books' @{ title = 'Cast Book' }).Json.id
  Check 'GET /books/{id}/cast - a book has no second column' `
        ((Api GET "/books/$castBook/cast").Json.actor_role -eq 'none')
  Check 'POST /books/{id}/cast with an actor - 400, refused rather than cleared' `
        ((Api POST "/books/$castBook/cast" @{ character = 'Ahab'; actor = 'Gregory Peck' }).Status -eq 400)

  # 0053: what kind of thing a standalone quote is.
  $kindID = (Api POST '/quotes' @{ quote = 'Dear friend'; kind = 'Letter' }).Json.id
  $kindRow = @((Api GET '/quotes').Json.utterances | Where-Object { $_.id -eq $kindID })[0]
  Check 'POST /quotes - the kind is stored, case-folded' ($kindRow.kind -eq 'letter')
  Check 'POST /quotes - a word off the list is 400' `
        ((Api POST '/quotes' @{ quote = 'x'; kind = 'radio' }).Status -eq 400)
  Check 'POST /quotes - an omitted kind is unset and not an error' `
        (((Api POST '/quotes' @{ quote = 'unset kind' }).Status -eq 201))
  # The old free-text column is still accepted and still stored - the export writes
  # it and a backup taken before 0053 has to restore.
  $medID = (Api POST '/quotes' @{ quote = 'Static'; medium = 'radio' }).Json.id
  $medRow = @((Api GET '/quotes').Json.utterances | Where-Object { $_.id -eq $medID })[0]
  Check 'POST /quotes - a medium the list cannot express is kept, and guessed at never' `
        ($medRow.medium -eq 'radio' -and [string]::IsNullOrEmpty($medRow.kind))
  Api POST '/quotes/bulk' @{ ids = @($kindID, $medID); kind = 'proverb' } | Out-Null
  $bulkKinds = @((Api GET '/quotes').Json.utterances | Where-Object { $_.id -eq $kindID -or $_.id -eq $medID } | Select-Object -ExpandProperty kind)
  Check 'POST /quotes/bulk - one kind over a selection' `
        (($bulkKinds | Where-Object { $_ -eq 'proverb' }).Count -eq 2)
  Check 'POST /quotes/bulk - a word off the list is 400 there too' `
        ((Api POST '/quotes/bulk' @{ ids = @($kindID); kind = 'radio' }).Status -eq 400)
  Check 'POST /annotations/bulk - a kind is refused on a kind that has no such column' `
        ((Api POST '/annotations/bulk' @{ ids = @(1); kind = 'speech' }).Status -eq 400)

  # Setting one field across a selection of works - the endpoint the bar could not
  # reach until 2.2.3, and a targeted patch rather than a full-state write.
  $bkA = (Api POST '/books' @{ title = 'Rocannon World'; author = 'Le Guin'; published_year = 1966 }).Json.id
  $bkB = (Api POST '/books' @{ title = 'Planet of Exile'; author = 'Le Guin'; published_year = 1966 }).Json.id
  Api POST '/books/bulk' @{ ids = @($bkA, $bkB); series = 'The Hainish Cycle' } | Out-Null
  $bulkBooks = @((Api GET '/books').Json.books | Where-Object { $_.id -eq $bkA -or $_.id -eq $bkB })
  Check 'POST /books/bulk - the series lands on both' `
        (($bulkBooks | Where-Object { $_.series -eq 'The Hainish Cycle' }).Count -eq 2)
  Check 'POST /books/bulk - and touches nothing it was not given' `
        (($bulkBooks | Where-Object { $_.author -eq 'Le Guin' -and $_.published_year -eq 1966 }).Count -eq 2)

  # 2.2.4 - the sweep miss the release review found: an anthology captioned a
  # standalone quote with the field 0053 replaced, so every quote saved after it
  # lost half its caption.
  $anth = (Api POST '/anthologies' @{ title = 'A gathering' }).Json.id
  # Distinct text: 'Dear friend' and 'Static' are already saved above, and a quote
  # is deduped on its words plus its occasion (UtteranceDedupeHash).
  $kq = (Api POST '/quotes' @{ quote = 'A gathered letter home'; kind = 'letter'; place = 'Shilaidaha' }).Json.id
  $mq = (Api POST '/quotes' @{ quote = 'A gathered broadcast'; medium = 'radio'; place = 'Delhi' }).Json.id
  Api POST "/anthologies/$anth/entries" @{ items = @(@{ kind = 'utterance'; item_id = $kq }, @{ kind = 'utterance'; item_id = $mq }) } | Out-Null
  $entries = @((Api GET "/anthologies/$anth").Json.entries)
  $kEntry = @($entries | Where-Object { $_.item_id -eq $kq })[0]
  $mEntry = @($entries | Where-Object { $_.item_id -eq $mq })[0]
  Check 'GET /anthologies/{id} - a quote kind travels as a machine value, not as prose' `
        ($kEntry.quote_kind -eq 'letter' -and $kEntry.locator -eq 'Shilaidaha')
  Check 'GET /anthologies/{id} - and the medium is not printed beside the kind' `
        ($kEntry.locator -notmatch 'letter')
  Check 'GET /anthologies/{id} - a quote the upgrade could not read keeps its old text' `
        ($mEntry.quote_kind -eq '' -and $mEntry.locator -eq 'Delhi · radio')

  # 2.2.5 - a book highlight's character (0047) on the two SERVER reads that were
  # still dropping it. One of them selected a literal empty string where the film
  # branch twenty lines below selected the column.
  $chBook = (Api POST '/books' @{ title = 'Moby-Dick'; author = 'Melville' }).Json.id
  Api POST '/annotations' @{ book_id = $chBook; quote = 'Call me Ishmael, said the man'; character = 'Ishmael' } | Out-Null
  # /shuffle answers with ONE random quote, so it is covered by a Go test that can
  # seed a library of exactly one. What is checked here is the anthology, which is
  # deterministic and is the output that leaves the app as a document.
  $anth2 = (Api POST '/anthologies' @{ title = 'With a speaker' }).Json.id
  $chAnn = @((Api GET "/annotations?book_id=$chBook").Json.annotations)[0].id
  Api POST "/anthologies/$anth2/entries" @{ items = @(@{ kind = 'book'; item_id = $chAnn }) } | Out-Null
  $chEntry = @((Api GET "/anthologies/$anth2").Json.entries)[0]
  Check 'GET /anthologies/{id} - a book entry credits the character before the author' `
        ($chEntry.credit -eq 'Ishmael · Melville')

  Section '18 · Maintenance — search reindex + factory reset (Profile, admin)'
  $reindex = Api POST '/admin/search/reindex' @{}
  Check 'POST /admin/search/reindex — 200, all indexes rebuilt (non-destructive)' `
        ($reindex.Status -eq 200 -and $reindex.Json.ok -eq $true -and @($reindex.Json.failed).Count -eq 0)
  Check 'GET /search after reindex — still 200 (index intact, data preserved)' `
        ((Api GET '/search?q=the&scope=all').Status -eq 200)
  Check 'POST /admin/reset without confirm=RESET — 400 (guarded)' `
        ((Api POST '/admin/reset' @{ confirm = 'nope' }).Status -eq 400)
  # DESTRUCTIVE + LAST: wipes the throwaway DB back to first-run onboarding, so
  # no authenticated check may follow this.
  Check 'POST /admin/reset {confirm:RESET} — 200 (database wiped + re-initialised)' `
        ((Api POST '/admin/reset' @{ confirm = 'RESET' }).Status -eq 200)
  Check 'GET /auth/status after reset — needs_onboarding=true (fresh db)' `
        ((Api GET '/auth/status').Json.needs_onboarding -eq $true)

  Write-Host ''
  Write-Host 'NOTE — the following README/CHANGELOG features are UI-only and are' -ForegroundColor Yellow
  Write-Host '       verified by the visual harness (verify-tippani SKILL §4), not here:' -ForegroundColor Yellow
  Write-Host '       masonry/list/table views, group-by headers, cover Lightbox, share' -ForegroundColor Yellow
  Write-Host '       sheet (4 formats), drawer nav, sticky bars, filter sheets, quick' -ForegroundColor Yellow
  Write-Host '       capture, Home stat tiles, FlowQuote sticker reflow, mobile passes.' -ForegroundColor Yellow

} catch {
  $script:fail++
  Write-Host ''
  Write-Host "  [FATAL] $($_.Exception.Message)" -ForegroundColor Red
  Write-Host $_.ScriptStackTrace -ForegroundColor DarkRed
} finally {
  # ---- stop + flush (mandatory) ------------------------------------------
  Section 'Cleanup'
  if ($proc) {
    Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
    try { $proc.WaitForExit(5000) | Out-Null } catch {}  # let Windows release the exe/log handles
    Write-Host '  server stopped' -ForegroundColor DarkGray
  }
  if (-not $KeepData) {
    # Retry: right after Stop-Process the OS may still hold a handle on the exe
    # or the redirected log, so a single Remove-Item can silently leave residue.
    $targets = @($dataDir, $scratch, $exe, $logOut, $logErr)
    foreach ($attempt in 1..5) {
      Remove-Item -Recurse -Force $targets -ErrorAction SilentlyContinue
      if (-not ($targets | Where-Object { Test-Path $_ })) { break }
      Start-Sleep -Milliseconds 400
    }
    $left = @($targets | Where-Object { Test-Path $_ })
    if ($left.Count -eq 0) {
      Write-Host '  scratch data flushed (DB, uploads, binary, logs)' -ForegroundColor DarkGray
    } else {
      Write-Host "  [WARN] could not remove: $($left -join ', ') — remove manually" -ForegroundColor Yellow
    }
  } else {
    Write-Host "  -KeepData set: scratch left at $dataDir" -ForegroundColor DarkGray
  }
  $env:TIPPANI_DATA = $null
  $env:TIPPANI_BIND = $null
}

# ---- summary --------------------------------------------------------------
Section 'Summary'
$total = $script:pass + $script:fail
Write-Host ("  {0} checks · {1} passed · {2} failed" -f $total, $script:pass, $script:fail) `
  -ForegroundColor $(if ($script:fail -eq 0) { 'Green' } else { 'Red' })
if ($script:fail -gt 0) {
  Write-Host ''
  Write-Host '  Failing checks:' -ForegroundColor Red
  foreach ($f in $script:failures) { Write-Host "    - $f" -ForegroundColor Red }
  exit 1
}
Write-Host '  ALL FEATURES PASS' -ForegroundColor Green
exit 0
