package httpapi

// A PICTURE IS ITS OWNER'S (ADR-0952): a reader who knows another reader's cover
// file name is told 404, the same as for a file that does not exist, and the owner
// is still served. Setup uses the API: POST /admin/users, POST /books,
// POST /books/{id}/cover, POST /auth/me/avatar. The file name is read from the
// cover upload's answer, the only place a client ever learns it.

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"testing"
)

func TestAnotherReadersCoverIsNotFound(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	bob := addUser(t, h, alice, "bob")

	name := uploadCoverBytes(t, alice, createBook(t, alice, "Alice's Book"),
		"scan.jpg", pictureBytes(t, "jpeg", 400, 600, red, blue))

	if rec := getCover(alice, name, "", nil); rec.Code != http.StatusOK {
		t.Fatalf("the owner's own cover: %d", rec.Code)
	}
	if rec := getCover(alice, name, "?w=120", nil); rec.Code != http.StatusOK {
		t.Fatalf("the owner's own cover, small: %d", rec.Code)
	}
	missing := getCover(bob, "0123456789abcdef.jpg", "", nil)
	for _, q := range []string{"", "?w=120", "?w=480"} {
		rec := getCover(bob, name, q, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("another reader's cover%s: %d, want 404", q, rec.Code)
		}
		if rec.Body.String() != missing.Body.String() {
			t.Errorf("another reader's cover%s tells a stranger it exists: %q against %q", q, rec.Body, missing.Body)
		}
	}
}

// An admin is a reader like any other for a cover; only avatars are visible to them,
// because the user list shows every account's.
func TestAnAdminDoesNotSeeAReadersCoverButDoesSeeTheirAvatar(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	admin := signupAdmin(t, h)
	bob := addUser(t, h, admin, "bob")

	cover := uploadCoverBytes(t, bob, createBook(t, bob, "Bob's Book"),
		"scan.jpg", pictureBytes(t, "jpeg", 400, 600, red, blue))
	if rec := getCover(admin, cover, "", nil); rec.Code != http.StatusNotFound {
		t.Errorf("an admin reading a reader's cover: %d, want 404", rec.Code)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "me.png")
	_, _ = fw.Write(pictureBytes(t, "png", 200, 200, red, blue))
	_ = mw.Close()
	rec := bob.doRaw("POST", "/auth/me/avatar", &buf, mw.FormDataContentType())
	if rec.Code != http.StatusOK {
		t.Fatalf("avatar upload: %d %s", rec.Code, rec.Body)
	}
	var out struct {
		AvatarPath string `json:"avatar_path"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.AvatarPath == "" {
		t.Fatalf("avatar upload answered no path: %s", rec.Body)
	}
	if rec := getCover(bob, out.AvatarPath, "", nil); rec.Code != http.StatusOK {
		t.Errorf("a reader's own avatar: %d", rec.Code)
	}
	if rec := getCover(admin, out.AvatarPath, "", nil); rec.Code != http.StatusOK {
		t.Errorf("an admin reading a reader's avatar: %d, want 200", rec.Code)
	}
	carol := addUser(t, h, admin, "carol")
	if rec := getCover(carol, out.AvatarPath, "", nil); rec.Code != http.StatusNotFound {
		t.Errorf("a reader reading another reader's avatar: %d, want 404", rec.Code)
	}
}
