# ADR-0951: A cover can be asked for small, and the small copy is kept until its cover goes

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built (feature `cover-thumbnails`)

**Why.** The phone app draws a cover as a tile about 56 pixels wide, and it downloaded every original to do it: a scan 1,500 to 3,000 pixels across, often megabytes, per book. A first sync of a ten-thousand-book library moved gigabytes and threw nearly all of it away.

**What was decided.** `GET /covers/{file}` takes an optional `w`. Without it, nothing changes: the stored file, byte for byte, with the headers it always had.

| | |
|---|---|
| Widths | 120, 240 and 480 only. Any other positive `w` is rounded UP to the next of them. Above 480, zero, negative or not a number: the original. |
| Shape | The aspect ratio is kept; the height is the width scaled and rounded. A picture is never enlarged: one no wider than the width asked for is answered as the original. |
| Format | A JPEG stays a JPEG (quality 82). A PNG stays a PNG, transparency kept. A GIF becomes a PNG of its first frame. |
| The original instead | WebP, SVG and anything else the Go standard library cannot decode; a picture over 40 megapixels (refused from its header, before decoding); a JPEG whose EXIF orientation says to rotate it, because the original route sends the bytes and the client applies the rotation, and a re-encode would drop the tag. Never an error. |
| Headers | `Content-Type` of the small copy, the original's `Cache-Control: public, max-age=31536000, immutable`, `Last-Modified` (the original's time), and an `ETag` naming the picture, the width and that time. `If-None-Match` and `If-Modified-Since` answer `304`. |
| Who may ask | Exactly who may ask for the original: the same name check, the same 404 for a name the server did not make, the same sign-in. A small copy is never reachable where the original is not. |

**Kept, not recomputed.** The first request makes the copy and keeps it at `<data>/CoverThumbs/<width>/<name>`, written to a temp file in the same directory and renamed into place, so a request reading it never sees half a picture. Later requests are served from the file. Twenty requests at once for a copy nobody has made yet make it once: the first decodes, the rest wait for it. At most three pictures are decoded at a time across the server.

**A copy is current while its time matches its cover's.** It is stamped with the original's modification time when written, and one whose time differs is made again. Stored names are random and never reused, so a cover replaced through the app is a new name and this never fires in the ordinary course; it is for a picture put back under a name the cache has seen, by a bin restore, a backup restore or a hand.

**A copy goes with its cover.** Replacing or clearing a cover, purging it from the bin, deleting a signature, the `user del` command and a full reset all remove the copies with the file. A copy left behind anyway is unreachable, because the route asks for the original first.

**Derived data.** `CoverThumbs/` can be deleted at any time, and is rebuilt one picture at a time as clients ask. A backup leaves it out, and a restore moves it aside with the rest of the data directory, so a restored library starts with no copies.

**Nothing runs unless somebody asks.** A copy is made inside the request that asked for it. There is no pass that pre-makes them and no timer.

**For a client.** `/capabilities` lists `cover-thumbnails`. A server without it ignores `w` and answers the original, which is safe and is exactly the download this exists to avoid, so a client checks before it relies on the small size.

**Rejected.** Any width a client names: the cache would hold as many copies of a picture as there are clients and screens. Making the copies when a cover is stored: it would cost every upload and every fetched cover a decode for pictures most clients never ask for small, and would need a pass over existing libraries. A dependency for resizing (`golang.org/x/image/draw`): the area-averaging loop the standard library allows is enough for a reduction, which is the only direction this goes.

See also: [ADR-0166](ADR-0166-Covers-Are-Downloaded-Once-And-Served-Locally-Never-Hotlinked.md) · [ADR-0571](ADR-0571-An-Unauthenticated-Api-Capabilities-Handshake.md)
