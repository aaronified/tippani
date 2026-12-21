package olog

// Code is a stable, greppable error identifier of the form TIP-<SUBSYS>-<NNN>.
// It appears verbatim in `[error]`/`[warn]` log lines and in docs/wiki/Troubleshooting.md,
// so an operator who sees a code in `docker logs` can look up its cause and fix.
//
// Rules (see the error-logging skill):
//   - Every Code MUST have an entry in Registry below AND a row in
//     docs/wiki/Troubleshooting.md. TestCodesDocumented (codes_test.go) fails the build if
//     the two ever drift apart.
//   - Codes are append-only within a subsystem: never renumber or reuse a code, so
//     a code seen in an old log always means the same thing.
type Code string

const (
	// HTTP — cross-cutting web layer.
	CodeHTTPInternal     Code = "TIP-HTTP-000" // unclassified internal error (generic 500 fallback)
	CodeHTTPTLSReload    Code = "TIP-HTTP-001" // the TLS cert/key pair failed to re-load after changing on disk; the previous pair is still served
	CodeHTTPNoConnection Code = "TIP-HTTP-002" // an API request was refused 503 because no database connection came free in time
	CodeHTTPStillRunning Code = "TIP-HTTP-003" // a request was still running past the server's 60s write deadline (reported once)
	CodeHTTPPanic        Code = "TIP-HTTP-004" // a request's handler panicked; net/http recovered it, closed that connection and went on

	CodeHealthNoConnection Code = "TIP-HEALTH-001" // /healthz: no database connection came free within its budget
	CodeHealthNoAnswer     Code = "TIP-HEALTH-002" // /healthz: the database did not answer the probe (closed, or failing)

	// UPDATE — in-app self-update (Settings → Updates, admin).
	CodeUpdateEngine Code = "TIP-UPDATE-001" // a Docker Engine API call failed during self-update (identify/pull/recreate)

	// STORE — database lifecycle, integrity, repair, checkpoint.
	CodeStoreIntegrityRun  Code = "TIP-STORE-001" // PRAGMA quick_check could not run
	CodeStoreCorruption    Code = "TIP-STORE-002" // quick_check found page-level corruption
	CodeStoreFTSRebuild    Code = "TIP-STORE-003" // an FTS index could not be reconstructed in place
	CodeStoreRecoverFailed Code = "TIP-STORE-004" // whole-database recovery-from-content failed
	CodeStoreCheckpoint    Code = "TIP-STORE-005" // WAL checkpoint on shutdown failed, or could not finish
	CodeStoreResetDelete   Code = "TIP-STORE-006" // factory reset could not delete a database file
	CodeStoreOneTimePass   Code = "TIP-STORE-007" // a one-time upgrade pass failed; skipped, unrecorded, retried next start

	// SRCH — full-text search.
	CodeSearchQuery   Code = "TIP-SRCH-001" // an FTS MATCH query failed at runtime
	CodeSearchRepair  Code = "TIP-SRCH-002" // a corrupt FTS index could not be reconstructed at query time
	CodeSearchRowScan Code = "TIP-SRCH-003" // a search result row failed to scan (dropped from results)
	CodeSearchVocab   Code = "TIP-SRCH-004" // fuzzy-search vocabulary read failed; typo correction skipped

	// LOCALE — the language files an operator drops in data/Locales. Not "I18N":
	// codes_test.go matches TIP-[A-Z]+-[0-9]+ against the doc, and a subsystem with a
	// digit in its name can never satisfy its own registry gate.
	CodeLocaleDuplicate Code = "TIP-LOCALE-001" // two files in data/Locales resolve to one language code; one is ignored

	// Per-subsystem "list row failed to scan" — a SELECT/struct drift that would
	// otherwise silently shorten a list with a 200 (the class the 0.6.4 favourites
	// bug exposed). One per subsystem that has list/collection loops.
	CodeAnnoRowScan      Code = "TIP-ANNO-001"
	CodeDlgRowScan       Code = "TIP-DLG-001"
	CodeUttRowScan       Code = "TIP-UTT-001"
	CodeBookRowScan      Code = "TIP-BOOK-001"
	CodeMovieRowScan     Code = "TIP-MOVIE-001"
	CodePeopleRowScan    Code = "TIP-PEOPLE-001"
	CodeReviewRowScan    Code = "TIP-REVIEW-001"
	CodeReviewRecallLog  Code = "TIP-REVIEW-002"
	CodeReviewFacesQuery Code = "TIP-REVIEW-003"
	CodeExportRowScan    Code = "TIP-EXPORT-001"
	CodeBulkRowScan      Code = "TIP-BULK-001"
	CodeTagRowScan       Code = "TIP-TAG-001"
	CodeBoardRowScan     Code = "TIP-BOARD-001"
	CodeAnthologyRowScan Code = "TIP-ANTH-001"
	CodeStatsRowScan     Code = "TIP-STATS-001"
	CodeStickerRowScan   Code = "TIP-STICKER-001"
	CodeAdminRowScan     Code = "TIP-ADMIN-001"
	CodeMetaRowScan      Code = "TIP-META-001"

	// Specific genuine-failure codes (were silently swallowed before).
	CodeStickerSeed      Code = "TIP-STICKER-002" // a starter sticker could not be copied into a user's library
	CodeMetaKeyRead      Code = "TIP-META-002"    // provider key/settings read failed (degrades to no-key)
	CodeMetaGenrePersist Code = "TIP-META-010"    // genre write not persisted (tx begin/commit failed)
	CodePeopleOrphanGC   Code = "TIP-PEOPLE-010"  // orphan-people garbage collection failed
	CodeBookCover        Code = "TIP-BOOK-002"    // book cover fetch failed on create (cover dropped, book kept)
	CodeMovieCover       Code = "TIP-MOVIE-002"   // movie poster fetch failed on create/update (dropped)
	CodeCoverFetch       Code = "TIP-COVER-001"   // on-demand image download failed (cover/poster refetch, role picture, headshot)
	CodeCoverThumb       Code = "TIP-COVER-002"   // a cover thumbnail could not be made or kept (original served, or answered uncached)
	CodeKOReader         Code = "TIP-KO-001"      // a KOReader's sent notes could not be recorded (the next send may stage them again)
	CodeCoverOwner       Code = "TIP-COVER-003"   // the lookup of whose picture a file is failed (answered 404)

	// User-supplied cover/poster/image URL fetch failed on an edit — the whole
	// save is rejected (502), unlike the create-time CodeBookCover/CodeMovieCover
	// paths, which are non-fatal. These log the real cause since the client only
	// ever sees a generic "couldn't fetch that image" message.
	CodeBookCoverUpdate  Code = "TIP-BOOK-003"
	CodeABSPush          Code = "TIP-ABS-001" // an edit saved here could not be sent on to the linked Audiobookshelf item
	CodeMovieCoverUpdate Code = "TIP-MOVIE-003"
	CodePeopleImageFetch Code = "TIP-PEOPLE-002"

	// META — force-fetch & re-verify (review before apply, ROADMAP §2).
	CodeMetaReverifyFetch Code = "TIP-META-011" // a provider lookup failed during a re-verify preview (item reported fetch_failed)
	CodeMetaReverifyApply Code = "TIP-META-012" // an approved re-verify write failed for one item
	CodeMetaReverifyImage Code = "TIP-META-013" // an approved cover/poster/portrait fetch failed on apply (text fields kept)
	CodeMetaFillField     Code = "TIP-META-015" // one fetched field could not be encoded during a fill-the-gaps run (field skipped)
	// An ensemble dialogue whose character and actor lists do not line up, so a
	// remap rewrote the character and deliberately left the actor alone. Logged
	// because the alternative — guessing a slot — would pair the wrong actor with
	// the wrong character invisibly, and the user would read it as their own data.
	CodeMetaRemapUnaligned Code = "TIP-META-016"

	// On-demand provider lookups (book/movie/person) that failed and were
	// surfaced to the client as a 502. The client only ever sees a generic
	// "lookup failed" message, so these log the real provider cause (a rejected
	// key, a quota, a bad status) — otherwise the failure is invisible in the logs.
	CodeMetaLookupFailed   Code = "TIP-META-014"   // a book/movie provider lookup failed (Google Books / Open Library / TMDB / TheTVDB)
	CodePeopleLookupFailed Code = "TIP-PEOPLE-003" // a person link/portrait lookup failed (Open Library / TMDB)

	// GAMES (0040). Two codes because the two failures need different answers:
	// the first is the operator's key, the second is nobody's fault at all.
	CodeMetaIGDBLookup Code = "TIP-META-017" // an IGDB game lookup failed (rejected Twitch credentials, quota, or a bad status)
	CodeMetaGameNoCast Code = "TIP-META-018" // no Wikidata item claims a game's IGDB slug, so no voice cast could be fetched

	// A shelf cap was asked for a media type nothing recognises. Warned rather
	// than defaulted silently — see shelfCap in internal/httpapi/shelf.go.
	CodeShelfMediaType Code = "TIP-SHELF-001"

	// IMPORT — the staging queue a bulk import lands in before it is approved.
	CodeImportStage    Code = "TIP-IMPORT-001" // a parsed import could not be staged, or its upload kept or read back for its job; nothing was staged
	CodeImportRowScan  Code = "TIP-IMPORT-002" // a staged batch/work/quote row could not be scanned while listing the queue
	CodeImportApprove  Code = "TIP-IMPORT-003" // approving staged quotes failed; the work it failed on rolled back, and it and every work after it are still queued
	CodeImportStagedOp Code = "TIP-IMPORT-004" // a staging-queue mutation (bulk edit, retarget or discard) failed; the queue is unchanged
	CodeImportUnknown  Code = "TIP-IMPORT-005" // no signature matched and no parser claimed the upload; nothing was staged and the reader is offered "Read this as…"

	// TRASH — the bin (0031): a 30-day undo for anything deleted.
	CodeTrashWrite   Code = "TIP-TRASH-001" // a delete could not be binned; the delete was refused rather than made final
	CodeTrashFile    Code = "TIP-TRASH-002" // a binned image could not be parked, restored or purged
	CodeTrashRestore Code = "TIP-TRASH-003" // a restore failed; the bin entry is left intact
	CodeTrashPurge   Code = "TIP-TRASH-004" // the retention sweep failed; nothing was removed
	CodeTrashRowScan Code = "TIP-TRASH-005" // a bin list row failed to scan; dropped from the list

	// CAST — a work's character-to-actor mapping (0048): one row per character,
	// with the actor beside it, seeded by a provider and editable by the reader.
	CodeCastRowScan   Code = "TIP-CAST-001" // a work_cast row failed to scan; dropped from the list
	CodeCastKeyFold   Code = "TIP-CAST-002" // a cast lookup key could not be re-folded at boot; the row keeps its old key
	CodeIMDbFetch     Code = "TIP-CAST-003" // an on-demand IMDb cast pass failed; the work's cast is unchanged
	CodeTVDBCastFetch Code = "TIP-CAST-004" // an on-demand TheTVDB cast re-pull failed; the work's cast is unchanged
	CodeCastArt       Code = "TIP-CAST-005" // a work page's picture pass could not read its cast or store a picture; the rest went on

	// CLEANUP — the Settings sweep that reads every quote and reports what a page
	// left behind in it (stray spaces, reference marks, pronunciation glosses). Its
	// own subsystem rather than CAST's: it reads quotes, changes nothing, and has
	// no relation to a work's cast.
	CodeCleanupRowScan Code = "TIP-CLEANUP-001" // a quote failed to scan during the sweep; skipped, the rest is reported
	CodeCleanupApply   Code = "TIP-CLEANUP-002" // an accepted correction failed to write; the batch rolled back and every quote is unchanged
	CodeCleanupIgnore  Code = "TIP-CLEANUP-003" // an ignored finding could not be read or written; the answer was not recorded
	// quote is carrying, and the reader's answer to each suggestion (0049).

	// BOOK-004 is the one book read that belongs to no bigger group.
	CodeBookChapters Code = "TIP-BOOK-004" // a book's chapter list could not be read; the locator fields offer nothing

	// BACKUP — server-side backup & restore (Settings, admin).
	CodeBackupSnapshot Code = "TIP-BACKUP-001" // database snapshot (VACUUM INTO) failed; no archive produced
	CodeBackupArchive  Code = "TIP-BACKUP-002" // the backup archive could not be written/promoted
	CodeBackupExtract  Code = "TIP-BACKUP-003" // restore extraction to staging failed (server-side I/O)
	CodeBackupSwap     Code = "TIP-BACKUP-004" // restore swap failed; the previous data was rolled back intact
	CodeBackupRollback Code = "TIP-BACKUP-005" // restore rollback failed; the server exited for a clean boot
	CodeBackupCleanup  Code = "TIP-BACKUP-006" // cleanup of backup/restore temp files failed (leftovers consume disk)
	CodeBackupUpload   Code = "TIP-BACKUP-007" // an uploaded restore archive could not be spooled to disk
	CodeBackupStrip    Code = "TIP-BACKUP-008" // the job history and logs could not be left out of the snapshot; no archive produced
	CodeBackupCarry    Code = "TIP-BACKUP-009" // a restore could not carry the job history and logs over; it starts with none
	CodeBackupStalled  Code = "TIP-BACKUP-010" // an uploaded restore stopped arriving and was given up; nothing changed

	// AUTH — single sign-on (OpenID Connect).
	CodeOIDC Code = "TIP-AUTH-001" // an OIDC sign-in could not start or its answer failed validation
	// AUTH — sign-in by the reverse proxy (forward-auth, ADR-0965).
	CodeForwardAuth Code = "TIP-AUTH-002" // forward-auth could not be switched on, or a request it should have trusted was refused
	// AUTH — a session or a device token that could not be read (not one that ended).
	CodeAuthUnreadable Code = "TIP-AUTH-003" // a request's session or device token could not be read from the database; answered 503, not 401

	// NOTIFY — Pushover messages.
	CodeNotifySend Code = "TIP-NOTIFY-001" // a Pushover message was not accepted

	// LOG — the logbook, which keeps the system log and every job's log in the
	// database (internal/jobs). Its own failures go to stderr and never into the
	// log it failed to write.
	CodeLogPanic    Code = "TIP-LOG-001" // the log writer stopped on an internal error and restarted; the lines in hand were not kept
	CodeLogWrite    Code = "TIP-LOG-002" // a batch of log lines could not be written to the database; those lines were not kept
	CodeLogDropped  Code = "TIP-LOG-003" // log lines arrived faster than they could be written, and some were not kept
	CodeLogPrune    Code = "TIP-LOG-004" // the 30-day prune of old jobs and log lines failed; it is tried again later
	CodeLogShutdown Code = "TIP-LOG-005" // at shutdown, log lines still waiting after the flush's budget were not kept in the database

	// JOBS — the queue that runs a reader's bulk routines on the server.
	CodeJobPanic     Code = "TIP-JOBS-001" // a job stopped on an internal error (a panic); it was marked failed and the queue went on
	CodeJobRecord    Code = "TIP-JOBS-002" // a job's record (its state, progress or result) could not be written to the database
	CodeJobRead      Code = "TIP-JOBS-003" // Settings › Jobs could not read the job history, a job's log or the system log, or an export of one was cut short
	CodeJobQueueBusy Code = "TIP-JOBS-004" // a job could not be queued in time because the database or the queue was busy; the press was answered 503 and nothing was queued

	// SYNC — the phone's incremental sync, GET /sync/changes (ADR-0950).
	CodeSyncChanges Code = "TIP-SYNC-001"   // GET /sync/changes could not read the change log or build the changed rows; answered 500
	CodeSyncPrune   Code = "TIP-SYNC-002"   // old tombstones could not be pruned; the sync went on and the prune is retried on the next one
	CodeSyncState   Code = "TIP-SYNC-003"   // the phones' sync cursors could not be cleared after a restore or recovery
	CodeFontStore   Code = "TIP-FONT-001"   // a reader's uploaded font could not be stored, listed, served or deleted
	CodeReaderSync  Code = "TIP-READER-001" // a saved word, bookmark or reading place could not be read or written
)

// Registry maps every Code to a one-line description. It is the machine-readable
// source of truth paired with docs/wiki/Troubleshooting.md (human-readable cause+fix).
// Keep this and the doc in lockstep — the sync test enforces it.
var Registry = map[Code]string{
	CodeHTTPInternal:       "Unclassified internal server error (generic 500 fallback).",
	CodeHTTPTLSReload:      "The TLS certificate/key pair changed on disk but failed to re-load; the previously loaded pair is still being served.",
	CodeHTTPNoConnection:   "An API request waited its limit for a database connection and none came free, so it was answered 503 and changed nothing.",
	CodeHTTPStillRunning:   "A request was still running after the server's 60s write deadline; it is named once, with its request id.",
	CodeHTTPPanic:          "A request's handler panicked. net/http recovered it and closed that one connection, and the server went on; the line carries the stack.",
	CodeHealthNoConnection: "The health check could not get a database connection within its budget; three failed checks in a row mark the container unhealthy.",
	CodeHealthNoAnswer:     "The health check got a connection but the database did not answer its read (closed during a restore or reset, or failing).",

	CodeUpdateEngine: "A Docker Engine API call failed during self-update (identify self, pull image, or launch the recreater).",

	CodeStoreIntegrityRun:  "SQLite PRAGMA quick_check could not run — the database file may be unreadable.",
	CodeStoreCorruption:    "quick_check found page-level corruption in the database file.",
	CodeStoreFTSRebuild:    "A full-text index could not be reconstructed in place from its content table.",
	CodeStoreRecoverFailed: "Whole-database recovery (rebuild from intact content) failed.",
	CodeStoreCheckpoint:    "WAL checkpoint on shutdown failed, or could not finish because another connection was still writing (the WAL is still valid and replays on reopen).",
	CodeStoreResetDelete:   "Factory reset could not delete a database file.",
	CodeStoreOneTimePass:   "A one-time upgrade pass failed. It was skipped and left unrecorded, so the next start tries it again; the app boots either way.",

	CodeSearchQuery:   "A full-text search query failed at runtime (often a corrupt or drifted FTS index).",
	CodeSearchRepair:  "A corrupt FTS index could not be reconstructed while serving a search.",
	CodeSearchRowScan: "A search result row failed to scan and was dropped from the results.",
	CodeSearchVocab:   "A fuzzy-search vocabulary read failed; typo correction was skipped and the exact (empty) result was returned.",

	CodeLocaleDuplicate: "Two files in data/Locales resolve to the same language code; only one of them is loaded.",

	CodeAnnoRowScan:      "An annotation list row failed to scan (SELECT/struct drift); dropped from the list.",
	CodeDlgRowScan:       "A dialogue list row failed to scan (SELECT/struct drift); dropped from the list.",
	CodeUttRowScan:       "A quote list row failed to scan (SELECT/struct drift); dropped from the list.",
	CodeBookRowScan:      "A book list row failed to scan (SELECT/struct drift); dropped from the list.",
	CodeMovieRowScan:     "A movie list row failed to scan (SELECT/struct drift); dropped from the list.",
	CodePeopleRowScan:    "A people list row failed to scan (SELECT/struct drift); dropped from the list.",
	CodeReviewRowScan:    "A review/quiz candidate row failed to scan; dropped from the set.",
	CodeReviewFacesQuery: "The photographs for the credits on Settings \u2192 Review \u2192 Never asked about could not be read. The list itself is unaffected \u2014 every chip draws its stand-in instead of a face.",
	CodeReviewRecallLog:  "An answer could not be written to the recall history (0064's item_recalls). The grade itself was saved — the log is beside the schedule, not part of it — so the card is scheduled correctly and one row is missing from what the review popup can draw.",
	CodeExportRowScan:    "An export row failed to scan; omitted from the export.",
	CodeBulkRowScan:      "A bulk-selection id row failed to scan; omitted from the operation.",
	CodeTagRowScan:       "A genre/tag row failed to scan; dropped from the list.",
	CodeBoardRowScan:     "A quote-board row failed to scan; dropped from the list.",
	CodeAnthologyRowScan: "An anthology or one of its entries failed to scan; dropped from the list.",
	CodeStatsRowScan:     "A stats aggregate row failed to scan; omitted from the totals.",
	CodeStickerRowScan:   "A sticker list row failed to scan; dropped from the list.",
	CodeAdminRowScan:     "A user list row failed to scan; dropped from the admin list.",
	CodeMetaRowScan:      "A metadata console/library row failed to scan; dropped from the result.",

	CodeStickerSeed:      "A starter sticker could not be copied into a user's library; the rest of the set still went in.",
	CodeMetaKeyRead:      "A metadata provider key/setting could not be read; lookups degrade to unconfigured.",
	CodeMetaGenrePersist: "Genres failed to persist (transaction begin/commit error) although the request returned OK.",
	CodePeopleOrphanGC:   "Garbage-collecting orphaned people rows/images failed; orphans may remain.",
	CodeBookCover:        "A book cover image could not be fetched on create; the book was saved without a cover.",
	CodeMovieCover:       "A movie poster could not be fetched on create/update; saved without a poster.",
	CodeCoverFetch:       "An on-demand image download failed: a cover or poster refetch, a role's picture, or a person's headshot.",
	CodeKOReader:         "Notes a KOReader sent were staged, but Tippani could not record that it had them, so the next send may stage the same notes again.",
	CodeCoverOwner:       "The lookup of whose picture a requested file is (GET /covers/{file}) failed, so the file was refused as not found.",
	CodeCoverThumb:       "A small copy of a stored picture (GET /covers/{file}?w=) could not be made or kept; the original or an uncached copy was answered.",

	CodeBookCoverUpdate:  "A user-supplied cover URL failed to fetch on edit; the save was rejected.",
	CodeABSPush:          "An edit saved here could not be sent on to the linked Audiobookshelf item; the edit is kept here.",
	CodeMovieCoverUpdate: "A user-supplied poster URL failed to fetch on edit; the save was rejected.",
	CodePeopleImageFetch: "A user-supplied person image URL failed to fetch; the save was rejected.",

	CodeMetaReverifyFetch: "A provider lookup failed while previewing a re-verify; the item was reported fetch_failed.",
	CodeMetaReverifyApply: "Writing an approved re-verify change failed for one item; the rest of the batch continued.",
	CodeMetaReverifyImage: "An approved cover/poster/portrait failed to download on re-verify apply; text fields were kept.",
	CodeMetaFillField:     "A fetched field could not be encoded during a fill-the-gaps run; that one field was skipped and the rest of the item was still written.",

	CodeMetaRemapUnaligned: "A speaker remap rewrote a film line's character and left its actor alone, because the line names a different number of characters than actors.",
	CodeMetaLookupFailed:   "An on-demand book/movie lookup failed at the provider (Google Books / Open Library / TMDB / TheTVDB); the client saw a generic 502.",
	CodePeopleLookupFailed: "An on-demand person link/portrait lookup failed at the provider (Open Library / TMDB); the client saw a generic 502.",

	CodeMetaIGDBLookup: "An IGDB game lookup failed — most often the Twitch client id or secret is wrong or expired; the client saw a generic 502 or a missing-key 503.",
	CodeMetaGameNoCast: "No Wikidata item claims this game's IGDB slug, so no voice cast could be fetched. Expected for most games and not an error: the cast is left blank for you to type in.",

	CodeShelfMediaType: "A shelf cap was requested for an unrecognised media_type; the tightest (film) cap was used. Indicates a media type reached the shelf that shelfCap was never taught.",

	CodeImportStage:    "A parsed import could not be written into the staging tables, or its upload could not be kept or read back for its job; nothing was staged.",
	CodeImportRowScan:  "A staged batch, work or quote row could not be scanned while listing the import queue; that row was left out of the response.",
	CodeImportApprove:  "Approving staged quotes failed; the work it failed on rolled back, and the queue still holds it and every work after it (the works before it were approved).",
	CodeImportStagedOp: "A staging-queue mutation (bulk edit, retarget or discard) failed; the queue is unchanged.",
	CodeImportUnknown:  "No signature matched and no parser claimed the upload; nothing was staged, and the row offers \u201cRead this as\u2026\u201d so the format can be named by hand.",

	CodeCastRowScan:    "A work's cast row failed to scan (SELECT/struct drift); that character was left out of the list.",
	CodeCastKeyFold:    "A cast row's folded lookup keys could not be rewritten during the boot-time repair; the row keeps the keys it had.",
	CodeCleanupRowScan: "A quote could not be read during the Settings cleanup sweep. It is skipped and every other quote is still reported.",
	CodeCleanupApply:   "An accepted correction could not be written. The whole batch rolled back, so every quote still holds exactly the words it had.",
	CodeCleanupIgnore:  "A finding you ignored could not be recorded, or the set of ignored findings could not be read. In the second case the list is not shown at all rather than shown without it, because that would re-offer everything you have dismissed.",
	CodeIMDbFetch:      "A requested IMDb cast fetch failed (network, an unexpected page, or the write). The work's existing cast is unchanged; nothing partial is stored, because the merge runs in one transaction.",
	CodeTVDBCastFetch:  "A requested TheTVDB cast re-pull failed (network, an expired key, or the write). The work's existing cast is unchanged; nothing partial is stored, because the merge runs in one transaction.",
	CodeCastArt:        "A work page's picture pass could not read the work's cast, or could not store a role's picture or a headshot it fetched; that picture is missing and the rest of the pass went on.",

	CodeBookChapters: "A book's own chapter list could not be read, so the chapter number and name fields offered no suggestions. Typing them by hand still works.",

	CodeTrashWrite:   "A delete could not be written to the bin, so the delete was refused and nothing was removed.",
	CodeTrashFile:    "A binned cover/poster could not be parked, restored or purged; the row itself is unaffected.",
	CodeTrashRestore: "A restore from the bin failed and rolled back; the bin entry is still there to retry.",
	CodeTrashPurge:   "The bin's retention sweep failed; expired entries and their files are still on disk.",
	CodeTrashRowScan: "A bin list row failed to scan; that entry was left out of the list.",

	CodeBackupSnapshot: "The backup's database snapshot (VACUUM INTO) failed; no archive was produced.",
	CodeBackupArchive:  "The backup archive could not be written or promoted into the backups directory, or a safety copy could not be sealed or its download was cut short.",
	CodeBackupExtract:  "Restore could not extract the backup archive to staging (server-side I/O).",
	CodeBackupSwap:     "The restore swap failed; the previous data directory was rolled back intact.",
	CodeBackupRollback: "The restore rollback failed; the server exited so Docker restarts it cleanly — previous data is in .pre-restore-<ts>.",
	CodeBackupCleanup:  "Backup/restore temporary files, or a safety copy's file, could not be cleaned up; leftovers consume disk space.",
	CodeBackupUpload:   "An uploaded restore archive could not be spooled to disk (server-side I/O, or the disk is full).",
	CodeBackupStrip:    "The backup could not leave the job history and system log out of its database snapshot; no archive was produced.",
	CodeBackupCarry:    "A restore could not carry the job history and system log over from the database it replaced; the restore itself went ahead, with no history.",
	CodeBackupStalled:  "An uploaded restore archive stopped arriving (nothing came for a minute), so the upload was given up; nothing was changed, and jobs can start again.",

	CodeForwardAuth:    "Forward-auth (sign-in by the reverse proxy) was configured but not switched on (it needs TIPPANI_TRUSTED_PROXY=1 and a TIPPANI_FORWARD_AUTH_PROXIES list), or a proxy named a reader Tippani could not sign in. The line says which; no header value is ever logged.",
	CodeAuthUnreadable: "A request's session or device token could not be read from the database. It was answered 503, changed nothing, and nobody was signed out.",
	CodeOIDC:           "A single sign-on could not start (provider unreachable, discovery mismatch) or its answer failed validation (issuer, audience, expiry, nonce).",
	CodeNotifySend:     "A Pushover message was not accepted (network, TIPPANI_OFFLINE, or a bad user key / app token). The action that triggered it still completed.",

	CodeLogPanic:    "The log writer stopped on an internal error and restarted; the lines it was writing at the time were not kept in the database (stdout and stderr still have them).",
	CodeLogWrite:    "A batch of log lines could not be written to the database (the write lock was held past every retry, or the write failed); those lines were not kept there, and stdout and stderr still have them.",
	CodeLogDropped:  "Log lines arrived faster than the database could take them, so some were not kept there; request and file lines go first, job lines and errors last.",
	CodeLogPrune:    "The prune that removes jobs and log lines older than 30 days failed; nothing was lost, the old lines stay until the next prune succeeds.",
	CodeLogShutdown: "At shutdown, the log lines still waiting to be written when the flush's budget (one second, or what was left of Docker's grace) ran out were not kept in the database; stdout and stderr still have them.",

	CodeJobPanic:     "A job stopped on an internal error (a panic). It was marked failed, its log kept, and the next job in the queue started.",
	CodeJobRecord:    "A job's record — its state, its progress or its result — could not be written to the database, so Settings → Jobs may show it out of date.",
	CodeJobRead:      "Settings → Jobs could not read the job history, a job's log or the system log from the database (answered 500), or a Markdown export of one stopped before its end.",
	CodeJobQueueBusy: "A job could not be queued within its time limit because the database was locked or busy, so the press was answered 503 and nothing was started.",

	CodeSyncChanges: "A phone asked what changed since its last sync and the server could not read the change log or build the changed rows, so it answered 500 and the phone will ask again on its next sync. Nothing was changed.",
	CodeSyncPrune:   "Deletions older than the retention window could not be pruned from the change log. The sync itself went on; the prune is tried again on the next sync, and until then the log is only larger.",
	CodeFontStore:   "A reader's uploaded font could not be written to the database or the MediaCover directory, read back, or removed, so the request was answered 500 (or, for a digest that could not be recorded, the list went on without it).",
	CodeReaderSync:  "A reader's saved word, bookmark or reading place could not be read from or written to the database, so the request was answered 500 and nothing was changed. The app tries again on its next sync.",
	CodeSyncState:   "After a restore or a recovery the phones' sync cursors could not be cleared. A phone holding a cursor from before may then miss what the restore changed until it next does a full sync.",
}
