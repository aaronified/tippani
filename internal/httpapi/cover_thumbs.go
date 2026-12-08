package httpapi

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	_ "image/gif" // registers the GIF decoder: a GIF's thumbnail is its first frame, as a PNG
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"tippani/internal/olog"
)

// COVER THUMBNAILS (ADR-0951). GET /covers/{file}?w=N answers a picture no wider
// than one of thumbWidths, made from the stored original the first time somebody
// asks for it and kept under <DataDir>/CoverThumbs/<width>/<name>.
//
// The phone app draws a cover as a tile a few dozen pixels wide and used to
// download every original to do it — a 3000px scan, megabytes, per book — so a
// first sync of a large library moved gigabytes to throw nearly all of it away.
//
// A thumbnail is DERIVED DATA. It may be deleted at any time and is made again
// on the next request; the backup leaves the directory out and a restore moves
// it aside with everything else, so a restored library starts with no cache.
//
// Nothing makes one except a request for it: no pass over the library, no
// timer. Whatever cannot be shrunk honestly — a format the standard library
// cannot read (WebP, SVG), a picture already narrower than asked, one larger
// than thumbMaxPixels, a JPEG whose EXIF says to rotate it — is answered with the
// original, exactly as the route answers without `w`. Never an error: a client
// that asked for a small picture is better served by a big one than by none.

// thumbWidths are the only widths ever made. A request between two is rounded UP
// (the tile is never drawn from fewer pixels than it asked for); one above the
// largest is the original. A fixed set is what bounds the cache to three files
// per picture whatever widths clients invent.
var thumbWidths = []int{120, 240, 480}

const (
	thumbsDirName    = "CoverThumbs"
	thumbJPEGQuality = 82
	// thumbMaxPixels refuses to decode anything larger, checked from the header
	// before a byte of pixel data is read: a 40 MP picture is 160 MB decoded, and
	// a hostile header can claim far more than its file holds.
	thumbMaxPixels = 40_000_000
	// thumbTempPrefix marks a thumbnail still being written; CleanupDownloads
	// removes any a crash left behind.
	thumbTempPrefix = ".thumb-"
)

// thumbSlots bounds how many pictures are decoded and shrunk at once, across the
// whole process. A phone syncing ten thousand covers asks for many in parallel,
// and each decode holds a whole original in memory; the rest wait their turn.
var thumbSlots = make(chan struct{}, 3)

// thumbFlight makes the first request for a missing thumbnail the one that makes
// it; the others asking for the same file meanwhile wait and then read the cache,
// rather than each decoding the same original.
var thumbFlight = struct {
	sync.Mutex
	m map[string]chan struct{}
}{m: map[string]chan struct{}{}}

// thumbWidth is the width to serve for a `w` query value, or 0 for the original:
// absent, not a positive integer, or wider than the largest thumbnail.
func thumbWidth(q string) int {
	n, err := strconv.Atoi(q)
	if err != nil || n <= 0 {
		return 0
	}
	for _, w := range thumbWidths {
		if n <= w {
			return w
		}
	}
	return 0
}

func (s *Server) thumbsDir() string { return filepath.Join(s.DataDir, thumbsDirName) }

// thumbPath is where a picture's thumbnail at width w is kept. name has already
// matched coverFile and width is one of thumbWidths, so nothing a client sent
// reaches the path.
func (s *Server) thumbPath(width int, name string) string {
	return filepath.Join(s.thumbsDir(), strconv.Itoa(width), name)
}

// removeCoverThumbs deletes every thumbnail of a stored picture: called wherever
// the picture itself is deleted for good, so the cache never outlives what it was
// made from. Best-effort — a thumbnail left behind is unreachable (the route asks
// for the original first) and costs only its few kilobytes.
func (s *Server) removeCoverThumbs(name string) {
	RemoveCoverThumbs(s.DataDir, name)
}

// RemoveCoverThumbs is removeCoverThumbs for callers that hold only the data
// directory (the `user del` command).
func RemoveCoverThumbs(dataDir, name string) {
	if !coverFile.MatchString(name) {
		return
	}
	for _, w := range thumbWidths {
		_ = os.Remove(filepath.Join(dataDir, thumbsDirName, strconv.Itoa(w), name)) // best-effort, see above
	}
}

// sweepThumbTemps removes the half-written thumbnails a crash left behind.
func sweepThumbTemps(dataDir string) {
	for _, w := range thumbWidths {
		dir := filepath.Join(dataDir, thumbsDirName, strconv.Itoa(w))
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), thumbTempPrefix) {
				_ = os.Remove(filepath.Join(dir, e.Name())) // best-effort boot tidy
			}
		}
	}
}

// thumbType is the Content-Type a thumbnail of name is written in, "" when the
// standard library cannot read the original. A GIF's thumbnail is a PNG.
func thumbType(name string) string {
	switch filepath.Ext(name) {
	case ".jpg":
		return "image/jpeg"
	case ".png", ".gif":
		return "image/png"
	}
	return ""
}

// serveThumb answers a request for name at width from the cache, making the
// thumbnail first when the cache does not hold a current one. It reports false
// when the original should be served instead, having written nothing.
//
// A cached thumbnail is current when its modification time equals the
// original's: it is stamped with that time when written. Stored names are random
// and never reused, so a replaced cover is a new name and this never fires in
// the ordinary course — but a bin restore, a backup restore or a hand-copied file
// can put a different picture under a name the cache has seen, and a stale tile
// on the phone is the defect that would go unnoticed longest.
func (s *Server) serveThumb(w http.ResponseWriter, r *http.Request, name string, orig os.FileInfo, width int) bool {
	ctype := thumbType(name)
	if ctype == "" {
		return false
	}
	tp := s.thumbPath(width, name)
	if serveCachedThumb(w, r, tp, ctype, name, width, orig) {
		return true
	}
	key := tp
	thumbFlight.Lock()
	wait, busy := thumbFlight.m[key]
	if !busy {
		wait = make(chan struct{})
		thumbFlight.m[key] = wait
	}
	thumbFlight.Unlock()
	if busy {
		select {
		case <-wait:
		case <-r.Context().Done():
			return true // nobody is listening
		}
		if serveCachedThumb(w, r, tp, ctype, name, width, orig) {
			return true
		}
		// The first request decided on the original, or could not write the
		// cache: this one makes its own answer, in a slot like any other.
	} else {
		defer func() {
			thumbFlight.Lock()
			delete(thumbFlight.m, key)
			thumbFlight.Unlock()
			close(wait)
		}()
	}

	data, ok := s.makeThumb(r, filepath.Join(s.coversDir(), name), orig, width, ctype, tp)
	if !ok {
		return false
	}
	writeThumbHeaders(w, ctype, name, width, orig)
	http.ServeContent(w, r, "", orig.ModTime(), bytes.NewReader(data))
	return true
}

// serveCachedThumb serves the cached file at tp when it is current.
func serveCachedThumb(w http.ResponseWriter, r *http.Request, tp, ctype, name string, width int, orig os.FileInfo) bool {
	f, err := os.Open(tp)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.ModTime().Equal(orig.ModTime()) {
		return false
	}
	writeThumbHeaders(w, ctype, name, width, orig)
	http.ServeContent(w, r, "", orig.ModTime(), f)
	return true
}

// writeThumbHeaders: the original's cache rule (a stored name is never reused, so
// it is immutable), plus an ETag naming the picture, the width and the
// original's time, so a revalidating client gets a 304 for the same thumbnail and
// a full answer for any other.
func writeThumbHeaders(w http.ResponseWriter, ctype, name string, width int, orig os.FileInfo) {
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	h.Set("ETag", fmt.Sprintf(`"%s%s-w%d-%x"`, stem, filepath.Ext(name), width, orig.ModTime().UnixNano()))
}

// makeThumb decodes the original at path, shrinks it to width and encodes it,
// then keeps it at tp. It reports false when the original should be served
// instead. A cache that cannot be written is logged and the thumbnail is still
// answered from memory.
func (s *Server) makeThumb(r *http.Request, path string, orig os.FileInfo, width int, ctype, tp string) ([]byte, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	br := bufio.NewReader(f)
	head, _ := br.Peek(64 << 10) // a short file peeks short; the decoders see the rest
	cfg, _, err := image.DecodeConfig(bytes.NewReader(head))
	if err != nil {
		// The header did not fit the peek, or the format is not one the standard
		// library reads. Try the whole stream for the first case.
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil, false
		}
		if cfg, _, err = image.DecodeConfig(bufio.NewReader(f)); err != nil {
			return nil, false
		}
	}
	if cfg.Width <= width || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > thumbMaxPixels {
		return nil, false // never enlarged; never a decode bomb
	}
	if filepath.Ext(path) == ".jpg" && exifOrientation(head) > 1 {
		// The original route sends the bytes as stored and the client applies the
		// rotation; a re-encode would drop the tag and draw it on its side.
		return nil, false
	}

	select {
	case thumbSlots <- struct{}{}:
	case <-r.Context().Done():
		return nil, false
	}
	defer func() { <-thumbSlots }()

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, false
	}
	src, _, err := image.Decode(bufio.NewReader(f))
	if err != nil {
		olog.Warnf(olog.CodeCoverThumb, "[cover] thumbnail of %s: decode failed, original served: %v", filepath.Base(path), err)
		return nil, false
	}
	b := src.Bounds()
	dh := (b.Dy()*width + b.Dx()/2) / b.Dx()
	if dh < 1 {
		dh = 1
	}
	small := thumbDownscale(src, width, dh)

	var buf bytes.Buffer
	if ctype == "image/jpeg" {
		err = jpeg.Encode(&buf, small, &jpeg.Options{Quality: thumbJPEGQuality})
	} else {
		err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, small)
	}
	if err != nil {
		olog.Warnf(olog.CodeCoverThumb, "[cover] thumbnail of %s: encode failed, original served: %v", filepath.Base(path), err)
		return nil, false
	}
	if err := writeThumbFile(tp, buf.Bytes(), orig.ModTime()); err != nil {
		olog.Warnf(olog.CodeCoverThumb, "[cover] thumbnail of %s at %d: could not keep it, answered without caching: %v", filepath.Base(path), width, err)
	}
	return buf.Bytes(), true
}

// writeThumbFile writes data to tp whole or not at all — a temp file in the same
// directory, stamped with the original's time and renamed into place — so a
// request reading the cache can never see half a picture.
func writeThumbFile(tp string, data []byte, mtime time.Time) error {
	dir := filepath.Dir(tp)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, thumbTempPrefix+"*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chtimes(tmp.Name(), mtime, mtime)
	}
	if err == nil {
		err = os.Rename(tmp.Name(), tp)
	}
	if err != nil {
		_ = os.Remove(tmp.Name()) // best-effort: the temp is ours and unfinished
	}
	return err
}

// thumbDownscale shrinks src to dw×dh by area averaging: every destination pixel is
// the mean of the block of source pixels it covers, in premultiplied colour so a
// transparent edge does not bleed black. Only ever a reduction (dw ≤ width,
// dh ≤ height), so every block holds at least one pixel. Memory beyond the
// decoded source is one source row and one row of sums.
func thumbDownscale(src image.Image, dw, dh int) *image.RGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if dw > sw {
		dw = sw
	}
	if dh > sh {
		dh = sh
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	row := make([]uint8, sw*4)
	acc := make([]uint64, dw*4)
	xmap := make([]int, sw)
	xcount := make([]uint64, dw)
	for x := 0; x < sw; x++ {
		d := x * dw / sw
		xmap[x] = d
		xcount[d]++
	}
	sy := 0
	for dy := 0; dy < dh; dy++ {
		yEnd := (dy + 1) * sh / dh
		rows := uint64(yEnd - sy)
		clear(acc)
		for ; sy < yEnd; sy++ {
			thumbReadRow(src, b.Min.X, b.Min.Y+sy, row)
			for x := 0; x < sw; x++ {
				d, s := xmap[x]*4, x*4
				acc[d] += uint64(row[s])
				acc[d+1] += uint64(row[s+1])
				acc[d+2] += uint64(row[s+2])
				acc[d+3] += uint64(row[s+3])
			}
		}
		out := dst.Pix[dy*dst.Stride:]
		for dx := 0; dx < dw; dx++ {
			n := xcount[dx] * rows
			for c := 0; c < 4; c++ {
				out[dx*4+c] = uint8((acc[dx*4+c] + n/2) / n)
			}
		}
	}
	return dst
}

// thumbReadRow fills row with source row y as premultiplied 8-bit RGBA. The common
// decoded types are read straight from their buffers; the rest go through At.
func thumbReadRow(src image.Image, minX, y int, row []uint8) {
	sw := len(row) / 4
	switch im := src.(type) {
	case *image.YCbCr:
		for x := 0; x < sw; x++ {
			yi, ci := im.YOffset(minX+x, y), im.COffset(minX+x, y)
			r, g, b := color.YCbCrToRGB(im.Y[yi], im.Cb[ci], im.Cr[ci])
			row[x*4], row[x*4+1], row[x*4+2], row[x*4+3] = r, g, b, 0xff
		}
	case *image.RGBA:
		i := im.PixOffset(minX, y)
		copy(row, im.Pix[i:i+sw*4])
	case *image.NRGBA:
		i := im.PixOffset(minX, y)
		p := im.Pix[i : i+sw*4]
		for x := 0; x < sw; x++ {
			a := uint32(p[x*4+3])
			row[x*4] = uint8(uint32(p[x*4]) * a / 0xff)
			row[x*4+1] = uint8(uint32(p[x*4+1]) * a / 0xff)
			row[x*4+2] = uint8(uint32(p[x*4+2]) * a / 0xff)
			row[x*4+3] = uint8(a)
		}
	case *image.Gray:
		i := im.PixOffset(minX, y)
		for x := 0; x < sw; x++ {
			v := im.Pix[i+x]
			row[x*4], row[x*4+1], row[x*4+2], row[x*4+3] = v, v, v, 0xff
		}
	default:
		for x := 0; x < sw; x++ {
			r, g, b, a := im.At(minX+x, y).RGBA()
			row[x*4], row[x*4+1], row[x*4+2], row[x*4+3] = uint8(r>>8), uint8(g>>8), uint8(b>>8), uint8(a>>8)
		}
	}
}

// exifOrientation is the EXIF Orientation tag (1–8) of a JPEG whose first bytes
// are head, or 0 when it carries none that can be read from them.
func exifOrientation(head []byte) int {
	if len(head) < 4 || head[0] != 0xff || head[1] != 0xd8 {
		return 0
	}
	p := 2
	for p+4 <= len(head) {
		if head[p] != 0xff {
			return 0
		}
		marker := head[p+1]
		if marker == 0xda || marker == 0xd9 { // start of scan: no more metadata
			return 0
		}
		size := int(binary.BigEndian.Uint16(head[p+2:]))
		if size < 2 || p+2+size > len(head) {
			return 0
		}
		seg := head[p+4 : p+2+size]
		if marker == 0xe1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		p += 2 + size
	}
	return 0
}

func tiffOrientation(t []byte) int {
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 0
	}
	if len(t) < 8 {
		return 0
	}
	ifd := int(bo.Uint32(t[4:]))
	if ifd < 8 || ifd+2 > len(t) {
		return 0
	}
	n := int(bo.Uint16(t[ifd:]))
	for i := 0; i < n; i++ {
		e := ifd + 2 + i*12
		if e+12 > len(t) {
			return 0
		}
		if bo.Uint16(t[e:]) == 0x0112 {
			return int(bo.Uint16(t[e+8:]))
		}
	}
	return 0
}
