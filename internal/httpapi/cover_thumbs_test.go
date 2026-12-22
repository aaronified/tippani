package httpapi

// COVER THUMBNAILS, AS A PHONE ASKS FOR THEM (ADR-0951): a cover uploaded through
// the book's own route, then GET /covers/{file}?w=N, the answer decoded and its
// real pixels measured.
//
// WHAT THIS FILE KNOWS BEYOND THE SCREEN, AND WHY. A thumbnail's whole promise
// is about what the server KEEPS, so these tests look at the data directory:
// <DataDir>/MediaCover/<name> is where the upload put the original (to replace
// it in place, as a bin restore or a backup restore can, which no route does),
// and <DataDir>/CoverThumbs/<width>/<name> is the kept copy, whose presence is
// the only observable difference between "made once and kept" and "made on
// every request", and whose absence is what "deleted with its cover" means.
// Setup uses the API: POST /books, POST /books/{id}/cover, PUT /books/{id},
// DELETE /books/{id}, DELETE /trash/{id}, POST /admin/backup, POST /admin/restore.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// pictureBytes draws a w×h picture whose left half is left and right half is
// right, with a little deterministic grain so it compresses like a photograph
// rather than like a flat fill, and encodes it as format.
func pictureBytes(t *testing.T, format string, w, h int, left, right color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	seed := uint32(2463534242)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := left
			if x >= w/2 {
				c = right
			}
			seed ^= seed << 13
			seed ^= seed >> 17
			seed ^= seed << 5
			n := int(seed%33) - 16
			img.Pix[img.PixOffset(x, y)+0] = clamp8(int(c.R) + n)
			img.Pix[img.PixOffset(x, y)+1] = clamp8(int(c.G) + n)
			img.Pix[img.PixOffset(x, y)+2] = clamp8(int(c.B) + n)
			img.Pix[img.PixOffset(x, y)+3] = c.A
		}
	}
	var buf bytes.Buffer
	var err error
	switch format {
	case "jpeg":
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 92})
	case "png":
		err = png.Encode(&buf, img)
	case "gif":
		err = gif.Encode(&buf, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func clamp8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

var (
	red  = color.NRGBA{200, 30, 30, 255}
	blue = color.NRGBA{30, 30, 200, 255}
)

// uploadCoverBytes is the cover picker's "upload from disk": the stored name.
func uploadCoverBytes(t *testing.T, c *testClient, bookID int64, file string, data []byte) string {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", file)
	_, _ = fw.Write(data)
	_ = mw.Close()
	rec := c.doRaw("POST", fmt.Sprintf("/books/%d/cover", bookID), &buf, mw.FormDataContentType())
	if rec.Code != http.StatusOK {
		t.Fatalf("upload %s: %d %s", file, rec.Code, rec.Body)
	}
	var b struct {
		CoverPath string `json:"cover_path"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &b)
	if b.CoverPath == "" {
		t.Fatalf("upload %s answered no cover_path: %s", file, rec.Body)
	}
	return b.CoverPath
}

// getCover is GET /covers/{name}{query} with extra request headers.
func getCover(c *testClient, name, query string, hdr map[string]string) *httptest.ResponseRecorder {
	c.t.Helper()
	req := httptest.NewRequest("GET", "/api/covers/"+name+query, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

// decoded is the picture an answer holds, and its format.
func decoded(t *testing.T, rec *httptest.ResponseRecorder) (image.Image, string) {
	t.Helper()
	img, format, err := image.Decode(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatalf("answer is not a whole picture (%d, %s): %v", rec.Code, rec.Header().Get("Content-Type"), err)
	}
	return img, format
}

// rgbAt is a pixel as 8-bit colour.
func rgbAt(img image.Image, x, y int) (r, g, b uint8) {
	R, G, B, _ := img.At(img.Bounds().Min.X+x, img.Bounds().Min.Y+y).RGBA()
	return uint8(R >> 8), uint8(G >> 8), uint8(B >> 8)
}

func thumbFile(srv *Server, width int, name string) string {
	return filepath.Join(srv.DataDir, "CoverThumbs", fmt.Sprint(width), name)
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// A big JPEG and a big PNG come back small, the same shape, the same kind of
// file, and a fraction of the bytes — and still the same picture.
func TestACoverAskedForSmallComesBackSmall(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())

	bigJPEG := pictureBytes(t, "jpeg", 1600, 2400, red, blue)
	jpgName := uploadCoverBytes(t, c, createBook(t, c, "Tall Book"), "scan.jpg", bigJPEG)
	bigPNG := pictureBytes(t, "png", 1200, 900, red, blue)
	pngName := uploadCoverBytes(t, c, createBook(t, c, "Wide Book"), "scan.png", bigPNG)

	cases := []struct {
		name, w, ctype, format string
		orig                   []byte
		wantW, wantH           int
	}{
		{jpgName, "200", "image/jpeg", "jpeg", bigJPEG, 240, 360}, // 200 rounds UP to 240
		{jpgName, "120", "image/jpeg", "jpeg", bigJPEG, 120, 180},
		{jpgName, "1", "image/jpeg", "jpeg", bigJPEG, 120, 180},
		{jpgName, "480", "image/jpeg", "jpeg", bigJPEG, 480, 720},
		{pngName, "100", "image/png", "png", bigPNG, 120, 90},
		{pngName, "300", "image/png", "png", bigPNG, 480, 360},
	}
	for _, tc := range cases {
		rec := getCover(c, tc.name, "?w="+tc.w, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s?w=%s: %d %s", tc.name, tc.w, rec.Code, rec.Body)
		}
		if ct := rec.Header().Get("Content-Type"); ct != tc.ctype {
			t.Errorf("%s?w=%s: Content-Type %q, want %q", tc.name, tc.w, ct, tc.ctype)
		}
		img, format := decoded(t, rec)
		if format != tc.format {
			t.Errorf("%s?w=%s: a %s came back as %s", tc.name, tc.w, tc.format, format)
		}
		if b := img.Bounds(); b.Dx() != tc.wantW || b.Dy() != tc.wantH {
			t.Errorf("%s?w=%s: %dx%d, want %dx%d", tc.name, tc.w, b.Dx(), b.Dy(), tc.wantW, tc.wantH)
		}
		if got := rec.Body.Len(); got*4 > len(tc.orig) {
			t.Errorf("%s?w=%s: %d bytes against an original of %d — not a quarter", tc.name, tc.w, got, len(tc.orig))
		}
		// Still the same picture: red on the left, blue on the right.
		b := img.Bounds()
		if r, _, bl := rgbAt(img, b.Dx()/4, b.Dy()/2); r < 150 || bl > 80 {
			t.Errorf("%s?w=%s: the left half is not red (%d,_,%d)", tc.name, tc.w, r, bl)
		}
		if r, _, bl := rgbAt(img, 3*b.Dx()/4, b.Dy()/2); bl < 150 || r > 80 {
			t.Errorf("%s?w=%s: the right half is not blue (%d,_,%d)", tc.name, tc.w, r, bl)
		}
	}

	// A GIF's small copy is its first frame, as a PNG.
	gifName := uploadCoverBytes(t, c, createBook(t, c, "Animated"), "a.gif", pictureBytes(t, "gif", 600, 900, red, blue))
	rec := getCover(c, gifName, "?w=120", nil)
	if ct := rec.Header().Get("Content-Type"); rec.Code != 200 || ct != "image/png" {
		t.Fatalf("gif?w=120: %d %q", rec.Code, ct)
	}
	if img, format := decoded(t, rec); format != "png" || img.Bounds().Dx() != 120 || img.Bounds().Dy() != 180 {
		t.Fatalf("gif?w=120: a %s of %v", format, img.Bounds())
	}
}

// Without w, or with a w past the largest or not a number, the answer is the
// stored file to the byte — what every app before this asked for and still gets.
// A picture already narrower than asked is never enlarged, and a file the server
// cannot read is answered as it is, never as an error.
func TestACoverThatCannotBeShrunkIsTheOriginal(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())

	big := pictureBytes(t, "jpeg", 1000, 1500, red, blue)
	bigName := uploadCoverBytes(t, c, createBook(t, c, "Big"), "big.jpg", big)
	small := pictureBytes(t, "jpeg", 100, 150, red, blue)
	smallName := uploadCoverBytes(t, c, createBook(t, c, "Small"), "small.jpg", small)
	// A WebP: the header is enough for the upload to take it, and nothing in the
	// standard library can decode it.
	webp := append([]byte("RIFF\x00\x10\x00\x00WEBPVP8 "), bytes.Repeat([]byte{7}, 900)...)
	webpName := uploadCoverBytes(t, c, createBook(t, c, "Webp"), "w.webp", webp)
	// A camera's JPEG that says "rotate me": the stored bytes are sent and the
	// client turns it, which a re-encode would stop it doing.
	rotated := withEXIFOrientation(pictureBytes(t, "jpeg", 1200, 800, red, blue), 6)
	rotatedName := uploadCoverBytes(t, c, createBook(t, c, "Sideways"), "r.jpg", rotated)

	// Over 40 megapixels: refused from its header, never decoded. Grey and flat,
	// so the file is small and the test's own memory stays modest.
	var huge bytes.Buffer
	if err := png.Encode(&huge, image.NewGray(image.Rect(0, 0, 6500, 6200))); err != nil {
		t.Fatal(err)
	}
	hugeName := uploadCoverBytes(t, c, createBook(t, c, "Huge"), "huge.png", huge.Bytes())

	for _, tc := range []struct {
		name, query, ctype string
		want               []byte
	}{
		{bigName, "", "image/jpeg", big},
		{bigName, "?w=481", "image/jpeg", big},
		{bigName, "?w=0", "image/jpeg", big},
		{bigName, "?w=-120", "image/jpeg", big},
		{bigName, "?w=abc", "image/jpeg", big},
		{bigName, "?w=..%2F..%2Ftest.db", "image/jpeg", big},
		{smallName, "?w=120", "image/jpeg", small}, // 100 wide: 120 would enlarge it
		{smallName, "?w=480", "image/jpeg", small},
		{webpName, "?w=120", "image/webp", webp},
		{rotatedName, "?w=240", "image/jpeg", rotated},
		{hugeName, "?w=120", "image/png", huge.Bytes()},
	} {
		rec := getCover(c, tc.name, tc.query, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s%s: %d %s", tc.name, tc.query, rec.Code, rec.Body)
		}
		if !bytes.Equal(rec.Body.Bytes(), tc.want) {
			t.Errorf("%s%s: %d bytes, not the stored %d", tc.name, tc.query, rec.Body.Len(), len(tc.want))
		}
		if ct := rec.Header().Get("Content-Type"); ct != tc.ctype {
			t.Errorf("%s%s: Content-Type %q, want %q", tc.name, tc.query, ct, tc.ctype)
		}
	}
	for _, w := range []int{120, 240, 480} {
		if p := thumbFile(srv, w, smallName); exists(p) {
			t.Errorf("w=%d kept a copy of a picture it did not shrink: %s", w, p)
		}
	}
	if exists(thumbFile(srv, 120, webpName)) {
		t.Error("a picture that could not be read left a copy behind")
	}
}

// The first request keeps what it made; the next is answered from it, and a
// client that already holds it is told so with a 304.
func TestACoverThumbnailIsKeptAndRevalidated(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	name := uploadCoverBytes(t, c, createBook(t, c, "Kept"), "k.jpg", pictureBytes(t, "jpeg", 900, 1200, red, blue))

	first := getCover(c, name, "?w=240", nil)
	if first.Code != 200 {
		t.Fatalf("first: %d", first.Code)
	}
	kept, err := os.ReadFile(thumbFile(srv, 240, name))
	if err != nil {
		t.Fatalf("the first request kept nothing: %v", err)
	}
	if !bytes.Equal(kept, first.Body.Bytes()) {
		t.Fatal("what was kept is not what was answered")
	}
	second := getCover(c, name, "?w=240", nil)
	if !bytes.Equal(second.Body.Bytes(), kept) {
		t.Fatal("the second answer is not the kept copy")
	}

	etag := first.Header().Get("ETag")
	if etag == "" || first.Header().Get("Last-Modified") == "" {
		t.Fatalf("no validators: ETag %q, Last-Modified %q", etag, first.Header().Get("Last-Modified"))
	}
	if cc := first.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("Cache-Control %q", cc)
	}
	if rec := getCover(c, name, "?w=240", map[string]string{"If-None-Match": etag}); rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Errorf("If-None-Match with its own ETag: %d, %d bytes", rec.Code, rec.Body.Len())
	}
	if rec := getCover(c, name, "?w=240", map[string]string{"If-Modified-Since": first.Header().Get("Last-Modified")}); rec.Code != http.StatusNotModified {
		t.Errorf("If-Modified-Since: %d", rec.Code)
	}
	// Another width is another picture: its ETag differs, so the one above is
	// not a 304 for it.
	other := getCover(c, name, "?w=120", map[string]string{"If-None-Match": etag})
	if other.Code != 200 || other.Header().Get("ETag") == etag {
		t.Errorf("w=120 with w=240's ETag: %d, ETag %q", other.Code, other.Header().Get("ETag"))
	}
}

// A picture put back under a name the cache has seen — a bin restore, a backup
// restore, a file copied in by hand — is shrunk again, never answered from the
// copy of what used to be there. A cover replaced through the app takes a new
// name, and the old one's copies go with it; so does a cover cleared, and a
// binned book's cover once the bin is emptied.
func TestAReplacedOrDeletedCoverTakesItsThumbnailsWithIt(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	id := createBook(t, c, "Changing")
	name := uploadCoverBytes(t, c, id, "a.jpg", pictureBytes(t, "jpeg", 800, 1200, red, red))
	getCover(c, name, "?w=120", nil)
	getCover(c, name, "?w=240", nil)

	// In place: same name, different picture, a later time.
	orig := filepath.Join(srv.coversDir(), name)
	if err := os.WriteFile(orig, pictureBytes(t, "jpeg", 800, 1200, blue, blue), 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	_ = os.Chtimes(orig, later, later)
	img, _ := decoded(t, getCover(c, name, "?w=120", nil))
	if r, _, b := rgbAt(img, 60, 90); b < 150 || r > 80 {
		t.Fatalf("a picture replaced in place still answers its old copy (%d,_,%d)", r, b)
	}

	// Through the app: a new name, and the old name's copies are gone.
	newName := uploadCoverBytes(t, c, id, "b.jpg", pictureBytes(t, "jpeg", 800, 1200, red, blue))
	if newName == name {
		t.Fatal("a replaced cover kept its name")
	}
	for _, w := range []int{120, 240} {
		if exists(thumbFile(srv, w, name)) {
			t.Errorf("the replaced cover's %dpx copy is still kept", w)
		}
	}
	if rec := getCover(c, name, "?w=120", nil); rec.Code != http.StatusNotFound {
		t.Errorf("the replaced cover's thumbnail answers %d, want 404", rec.Code)
	}

	// Cleared.
	getCover(c, newName, "?w=240", nil)
	if !exists(thumbFile(srv, 240, newName)) {
		t.Fatal("setup: no copy kept")
	}
	c.mustDo("PUT", fmt.Sprintf("/books/%d", id), map[string]any{"title": "Changing", "clear_cover": true}, 200)
	if exists(thumbFile(srv, 240, newName)) {
		t.Error("a cleared cover's copy is still kept")
	}

	// Binned, then the bin emptied.
	id2 := createBook(t, c, "Binned")
	binned := uploadCoverBytes(t, c, id2, "c.jpg", pictureBytes(t, "jpeg", 800, 1200, red, blue))
	getCover(c, binned, "?w=480", nil)
	del := decode[struct {
		TrashID int64 `json:"trash_id"`
	}](t, c.mustDo("DELETE", fmt.Sprintf("/books/%d", id2), nil, 200))
	if rec := getCover(c, binned, "?w=480", nil); rec.Code != http.StatusNotFound {
		t.Errorf("a binned book's cover thumbnail answers %d, want 404", rec.Code)
	}
	c.mustDo("DELETE", fmt.Sprintf("/trash/%d", del.TrashID), nil, 200)
	if exists(thumbFile(srv, 480, binned)) {
		t.Error("a purged cover's copy is still kept")
	}
}

// A thumbnail is reachable exactly where its original is, by the same name rule:
// not signed in is a 401, a name the server did not make is a 404 however it is
// spelt, and another reader gets the same answer for the small copy as for the
// original.
func TestACoverThumbnailAnswersWhereItsOriginalDoes(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	bob := addUser(t, h, alice, "bob")
	name := uploadCoverBytes(t, alice, createBook(t, alice, "Alice's"), "a.jpg", pictureBytes(t, "jpeg", 800, 1200, red, blue))

	anon := &testClient{t: t, h: h}
	if rec := getCover(anon, name, "?w=120", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d, want 401", rec.Code)
	}
	if orig, small := getCover(bob, name, "", nil), getCover(bob, name, "?w=120", nil); (orig.Code == 200) != (small.Code == 200) {
		t.Errorf("another reader: original %d, thumbnail %d — the rule differs", orig.Code, small.Code)
	}
	for _, p := range []string{
		"..%2Ftest.db", "..%2F..%2Fetc%2Fpasswd", "%2e%2e%2Ftest.db", "CoverThumbs%2F120%2F" + name, "..%2FCoverThumbs%2F120%2F" + name,
		"..%5Ctest.db", "ffffffffffffffff.jpg", strings.ToUpper(name),
	} {
		rec := getCover(alice, p, "?w=120", nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s?w=120: %d, want 404", p, rec.Code)
		}
		if rec.Code == 200 || bytes.Contains(rec.Body.Bytes(), []byte("SQLite")) {
			t.Errorf("%s?w=120 served a file", p)
		}
	}
}

// Twenty requests at once for a copy nobody has made yet each get a whole
// picture, the same one, and nothing half-written is left behind.
func TestTwentyRequestsAtOnceForAMissingThumbnail(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	name := uploadCoverBytes(t, c, createBook(t, c, "Busy"), "busy.jpg", pictureBytes(t, "jpeg", 1200, 1800, red, blue))

	var wg sync.WaitGroup
	bodies := make([][]byte, 20)
	codes := make([]int, 20)
	for i := range bodies {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rec := getCover(c, name, "?w=240", nil)
			codes[i], bodies[i] = rec.Code, rec.Body.Bytes()
		}(i)
	}
	wg.Wait()
	for i := range bodies {
		if codes[i] != 200 {
			t.Fatalf("request %d: %d", i, codes[i])
		}
		img, _, err := image.Decode(bytes.NewReader(bodies[i]))
		if err != nil || img.Bounds().Dx() != 240 || img.Bounds().Dy() != 360 {
			t.Fatalf("request %d: not a whole 240x360 picture (%v)", i, err)
		}
		if !bytes.Equal(bodies[i], bodies[0]) {
			t.Errorf("request %d answered a different picture from request 0", i)
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(thumbFile(srv, 240, name)))
	if len(entries) != 1 || entries[0].Name() != name {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("the 240 directory holds %v, want only %s", names, name)
	}
}

// The kept copies are not the library: a backup leaves them out, and a restore
// starts without them and makes them again on request.
func TestCoverThumbnailsStayOutOfTheBackup(t *testing.T) {
	srv := newTestServer(t)
	admin := signupAdmin(t, srv.Handler())
	name := uploadCoverBytes(t, admin, createBook(t, admin, "Backed up"), "b.jpg", pictureBytes(t, "jpeg", 800, 1200, red, blue))
	getCover(admin, name, "?w=240", nil)
	if !exists(thumbFile(srv, 240, name)) {
		t.Fatal("setup: no copy kept")
	}

	backupNow(admin)
	archive := admin.mustDo("GET", "/admin/backup/download", nil, 200).Body.Bytes()
	names := tarNames(t, plaintextOf(t, archive, testPw))
	sawCover := false
	for _, n := range names {
		if strings.HasPrefix(n, "CoverThumbs") {
			t.Errorf("the backup carries %s", n)
		}
		sawCover = sawCover || n == "MediaCover/"+name
	}
	if !sawCover {
		t.Fatalf("the backup does not carry the cover itself: %v", names)
	}

	safetyBackup(t, admin)
	admin.mustDo("POST", "/admin/restore", map[string]any{"password": testPw}, 200)
	if exists(filepath.Join(srv.DataDir, "CoverThumbs")) {
		t.Error("a restored library came back with the old copies")
	}
	fresh := &testClient{t: t, h: srv.Handler()}
	lrec := fresh.do("POST", "/auth/login", map[string]string{"username": "alice", "password": "supersecret"})
	fresh.cookie = cookieOf(t, lrec)
	img, _ := decoded(t, getCover(fresh, name, "?w=240", nil))
	if img.Bounds().Dx() != 240 {
		t.Fatalf("after a restore: %v", img.Bounds())
	}
}

// The phone asks before it relies on ?w=: an older server ignores the parameter
// and answers the original, which is safe but is the download this exists to
// avoid.
func TestCapabilitiesAdvertiseCoverThumbnails(t *testing.T) {
	srv := newTestServer(t)
	anon := &testClient{t: t, h: srv.Handler()}
	got := decode[capabilitiesResp](t, anon.mustDo("GET", "/capabilities", nil, http.StatusOK))
	for _, f := range got.Features {
		if f == "cover-thumbnails" {
			return
		}
	}
	t.Errorf("capabilities does not advertise cover-thumbnails: %v", got.Features)
}

// withEXIFOrientation puts an EXIF block carrying Orientation=o straight after a
// JPEG's start marker, as a phone camera writes one.
func withEXIFOrientation(jpg []byte, o uint16) []byte {
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, // big-endian, IFD0 at 8
		0, 1, // one entry
		0x01, 0x12, 0, 3, 0, 0, 0, 1, byte(o >> 8), byte(o), 0, 0, // Orientation, SHORT, 1
		0, 0, 0, 0} // no next IFD
	seg := append([]byte("Exif\x00\x00"), tiff...)
	n := len(seg) + 2
	out := append([]byte{0xff, 0xd8, 0xff, 0xe1, byte(n >> 8), byte(n)}, seg...)
	return append(out, jpg[2:]...)
}
