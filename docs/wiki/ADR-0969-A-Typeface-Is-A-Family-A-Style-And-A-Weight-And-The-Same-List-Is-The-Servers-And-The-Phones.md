# ADR-0969: A typeface is a family, a style and a weight, and the same list is the server's and the phone's

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built (feature `fonts`, API revision 26). The owner: "there should be no difference between added in server or app, both synced seamlessly upon connection"; Libron, Atkinson Hyperlegible and Literata "will be available throughout the app and server".

**What was decided.**

1. **One list, extended.** [ADR-0562](ADR-0562-An-Uploaded-Font-Is-Stored-And-Never-Parsed-And-The-Script-Check.md)'s `user_fonts` table and `/fonts` routes are kept and migration 0107 adds `family`, `style` (`normal` or `italic`), `weight` (100 to 900), `size` and `sha256`. A second `fonts` table would have been two lists of one reader's typefaces, which is the disagreement this exists to prevent. The bytes stay in a file beside the covers, as ADR-0562 decided: the backup takes that directory, and a blob column would make every list query page past megabytes it never reads.
2. **The triple is the identity.** `(user, family, style, weight)` is unique. A second upload of the same triple replaces the first and keeps its id, so a preference naming `upload:<id>` still resolves and the phone and the server cannot hold two answers.
3. **`GET /fonts`** answers `{fonts:[{id, family, style, weight, format, size, sha256, created_at, name, token}]}` ordered by family, weight, style, never the bytes (`name` and `token` are what the web picker already read). **`POST /fonts`** is multipart: `file`, and optional `family` (default: the file's name without its extension), `style` (default `normal`) and `weight` (default 400); 201 with the same object; 400 for a bad family (1 to 80 characters, no control characters), style or weight, for bytes that are not a font, and for a file over 12 MiB. **`GET /fonts/{id}/file`** serves the bytes with `ETag: "<sha256>"`, `Cache-Control: private, no-cache` and 304 on a matching `If-None-Match`. **`DELETE /fonts/{id}`** is 204. Another reader's id is 404.
3. **No longer `immutable`.** The file route used to promise the bytes behind an id never change. Replacement changes them, so the promise became a revalidation: the digest is the ETag and a repeat costs a 304.
4. **Rows older than 0107** have no digest. They get one, from the file, the first time they are listed or served. A migration cannot read the file.
5. **The three ebook faces are built into the web app**, not uploaded and not deletable: Libron, Atkinson Hyperlegible and Literata, regular, italic, bold and bold italic, Latin subset, self-hosted woff2 under `web/frontend/src/fonts/builtin/` as ADR-0552 self-hosts its families, with the SIL OFL 1.1 notice beside them. Their files are over 4 KB so none is inlined as `data:`, and the CSP of [ADR-0553](ADR-0553-Font-Src-Allows-Data-And-The-Reason-Is-A-Silent-Failure.md) needed no change.
6. **Settings > Language and font has a Fonts card**: the built-in three, the reader's own each printed in its own typeface, upload through the file picker (family, style and weight pre-answered from the file's name), delete after a confirm.

**Deviations from the first brief, and why.** WOFF is still accepted beside TTF, OTF and WOFF2, because ADR-0562 shipped it and refusing it would break a reader's re-upload. The cap stays 12 MiB, not 8, for the same reason. Neither changes what the phone can send.

**What this does not do.** It does not read a font's real family name (the server still parses nothing), and the faces are not yet offered in the share picture's picker: the web app has no face picker to extend since ADR-0864.

**It builds on** [ADR-0562](ADR-0562-An-Uploaded-Font-Is-Stored-And-Never-Parsed-And-The-Script-Check.md) and [ADR-0552](ADR-0552-Five-Self-Hosted-Families-In-Semantic-Roles-And-A-Bengali-One.md).
