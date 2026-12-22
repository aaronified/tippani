package httpapi

// The fonts both apps share.
//
// A reader's typeface is a family, a style and a weight, and the list a phone syncs
// is the list the web page draws. The journey: upload, list, download, replace by
// uploading the same face again, a second reader who cannot see any of it, delete.

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func uploadFace(t *testing.T, c *testClient, fields map[string]string, filename string, data []byte, want int) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("file", filename)
	_, _ = fw.Write(data)
	mw.Close()
	rec := c.doRaw("POST", "/fonts", &body, mw.FormDataContentType())
	if rec.Code != want {
		t.Fatalf("POST /fonts %v = %d, want %d: %s", fields, rec.Code, want, rec.Body)
	}
	return rec
}

func listFonts(t *testing.T, c *testClient) []fontRow {
	t.Helper()
	return decode[struct {
		Fonts []fontRow `json:"fonts"`
	}](t, c.mustDo("GET", "/fonts", nil, http.StatusOK)).Fonts
}

func TestFontsAreOneListForTheAppAndTheServer(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	owner := signupAdmin(t, h)

	caps := decode[capabilitiesResp](t, owner.mustDo("GET", "/capabilities", nil, http.StatusOK))
	found := false
	for _, f := range caps.Features {
		found = found || f == "fonts"
	}
	if !found {
		t.Fatalf("capabilities do not advertise fonts: %v", caps.Features)
	}

	regular := fontBytes("\x00\x01\x00\x00")
	italic := append(fontBytes("OTTO"), 7)
	if got := listFonts(t, owner); len(got) != 0 {
		t.Fatalf("a new reader has %d fonts", len(got))
	}
	a := decode[fontRow](t, uploadFace(t, owner, map[string]string{"family": "Literata"}, "whatever.bin", regular, http.StatusCreated))
	if a.Family != "Literata" || a.Style != "normal" || a.Weight != 400 || a.Format != "ttf" || a.Size != int64(len(regular)) || len(a.Sha256) != 64 {
		t.Fatalf("created = %+v", a)
	}
	uploadFace(t, owner, map[string]string{"family": "Literata", "style": "italic", "weight": "700"}, "x.otf", italic, http.StatusCreated)
	uploadFace(t, owner, map[string]string{"family": "Atkinson"}, "x.woff2", fontBytes("wOF2"), http.StatusCreated)
	// No family: the file name without its extension.
	nameless := decode[fontRow](t, uploadFace(t, owner, nil, "Libron.woff2", fontBytes("wOF2"), http.StatusCreated))
	if nameless.Family != "Libron" {
		t.Fatalf("family from file name = %q", nameless.Family)
	}

	list := listFonts(t, owner)
	var order []string
	for _, f := range list {
		order = append(order, f.Family+"/"+itoa(int64(f.Weight))+"/"+f.Style)
	}
	if got := strings.Join(order, ","); got != "Atkinson/400/normal,Libron/400/normal,Literata/400/normal,Literata/700/italic" {
		t.Fatalf("order = %s", got)
	}
	if strings.Contains(owner.mustDo("GET", "/fonts", nil, http.StatusOK).Body.String(), `"data"`) {
		t.Error("the list carries bytes")
	}

	// The bytes come back as they went in, typed from the magic and not from the name.
	rec := owner.mustDo("GET", "/fonts/"+itoa(a.ID)+"/file", nil, http.StatusOK)
	if !bytes.Equal(rec.Body.Bytes(), regular) || rec.Header().Get("Content-Type") != "font/ttf" {
		t.Fatalf("download = %d bytes as %q", rec.Body.Len(), rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("ETag") != `"`+a.Sha256+`"` || !strings.Contains(rec.Header().Get("Cache-Control"), "private") {
		t.Fatalf("headers = %v", rec.Header())
	}
	req := httptest.NewRequest("GET", apiPath("/fonts/"+itoa(a.ID)+"/file"), nil)
	req.AddCookie(owner.cookie)
	req.Header.Set("If-None-Match", rec.Header().Get("ETag"))
	again := httptest.NewRecorder()
	h.ServeHTTP(again, req)
	if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
		t.Fatalf("If-None-Match = %d with %d bytes", again.Code, again.Body.Len())
	}

	// The same family, style and weight again replaces the first and keeps its id.
	fresh := append(fontBytes("OTTO"), 9, 9)
	b := decode[fontRow](t, uploadFace(t, owner, map[string]string{"family": "Literata", "weight": "400"}, "n.otf", fresh, http.StatusCreated))
	if b.ID != a.ID || b.Format != "otf" || b.Sha256 == a.Sha256 {
		t.Fatalf("replace gave %+v after %+v", b, a)
	}
	if n := len(listFonts(t, owner)); n != 4 {
		t.Fatalf("a replaced face left %d fonts, want 4", n)
	}
	if got := owner.mustDo("GET", "/fonts/"+itoa(a.ID)+"/file", nil, http.StatusOK); !bytes.Equal(got.Body.Bytes(), fresh) {
		t.Fatal("the old bytes are still served")
	}

	// A second reader sees nothing and can touch nothing: 404, never 403.
	other := addUser(t, h, owner, "second")
	if n := len(listFonts(t, other)); n != 0 {
		t.Fatalf("a second reader lists %d of the first's fonts", n)
	}
	other.mustDo("GET", "/fonts/"+itoa(a.ID)+"/file", nil, http.StatusNotFound)
	other.mustDo("DELETE", "/fonts/"+itoa(a.ID), nil, http.StatusNotFound)
	// Their own same-named face is their own row.
	mine := decode[fontRow](t, uploadFace(t, other, map[string]string{"family": "Literata"}, "m.woff2", fontBytes("wOF2"), http.StatusCreated))
	if mine.ID == a.ID {
		t.Fatal("two readers share a row")
	}
	if got := owner.mustDo("GET", "/fonts/"+itoa(a.ID)+"/file", nil, http.StatusOK); !bytes.Equal(got.Body.Bytes(), fresh) {
		t.Fatal("a second reader's upload replaced the first reader's face")
	}

	owner.mustDo("DELETE", "/fonts/"+itoa(a.ID), nil, http.StatusNoContent)
	owner.mustDo("GET", "/fonts/"+itoa(a.ID)+"/file", nil, http.StatusNotFound)
	owner.mustDo("DELETE", "/fonts/"+itoa(a.ID), nil, http.StatusNotFound)
	if n := len(listFonts(t, owner)); n != 3 {
		t.Fatalf("after delete %d fonts, want 3", n)
	}
}

func TestFontUploadRefusesBadInput(t *testing.T) {
	srv := newTestServer(t)
	owner := signupAdmin(t, srv.Handler())

	// The name says font and the bytes say zip.
	uploadFace(t, owner, map[string]string{"family": "X"}, "x.ttf", []byte("PK\x03\x04 zip"), http.StatusBadRequest)
	good := fontBytes("wOF2")
	for _, bad := range []map[string]string{
		{"family": "Fine", "style": "oblique"},
		{"family": "Fine", "weight": "50"},
		{"family": "Fine", "weight": "heavy"},
		{"family": "Tab\there"},
		{"family": strings.Repeat("x", 81)},
	} {
		uploadFace(t, owner, bad, "x.woff2", good, http.StatusBadRequest)
	}
	// Over the cap, whatever the bytes begin with.
	big := append([]byte("wOF2"), make([]byte, maxFontUpload+1)...)
	if rec := uploadFace(t, owner, map[string]string{"family": "Big"}, "big.woff2", big, http.StatusBadRequest); rec.Code != http.StatusBadRequest {
		t.Fatal("oversize accepted")
	}
	if n := len(listFonts(t, owner)); n != 0 {
		t.Fatalf("refused uploads left %d fonts", n)
	}
}
