// Package absfake is an Audiobookshelf server in memory, answering the way the owner's 2.37.2 does for the routes
// Tippani uses. It is for tests only (nothing outside a _test.go file imports it), and it is a real HTTP server on a
// loopback port, so the client under test goes through its real transport.
//
// Refresh tokens rotate: a refresh token works once, then it is spent. A client that refreshes twice with the same
// token gets 401, which is what a real server does and what a careless client trips over. Writes answer a bare OK,
// not JSON, as the real one does.
package absfake

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Item is a book on the fake server.
type Item struct {
	ID, LibraryID, Title, Author, Narrator string
	Series                                 string // "Name #2"
	Year                                   string
	ISBN, Description, Publisher           string
	PublishedDate                          string // ABS's free-text publishedDate, left out when empty
	Genres                                 []string
	Duration                               float64
	NoCover                                bool
}

// Prog is a listener's progress on one item.
type Prog struct {
	ID                    string
	CurrentTime, Duration float64
	Finished              bool
	StartedAt, FinishedAt int64
}

// Server is the fake. Fields are guarded by Mu; a test changes them through the methods or holds Mu.
type Server struct {
	*httptest.Server

	Mu sync.Mutex
	// Version is what /status says.
	Version string
	// IsABS false makes /status answer like some other program.
	IsABS                  bool
	User, Password, UserID string
	// LoginLimit is how many failed logins are allowed before 429.
	LoginLimit, FailedLogins int
	// Logins counts every POST /login, good or bad.
	Logins int
	// Libraries is what GET /api/libraries lists, in order.
	Libraries []Library
	items     []*Item
	progress  map[string]*Prog
	// Calls is every request as "METHOD path", in order.
	Calls []string
	// Patches is every body sent to PATCH /api/me/progress/{id}, with the item id under "_item".
	Patches []map[string]any
	// Media is every body sent to PATCH /api/items/{id}/media, with the item id under "_item"; CoverUploads is the
	// picture last uploaded to each item.
	Media        []map[string]any
	CoverUploads map[string][]byte
	// Forbid makes writes to items answer 403, as an account that may not update items gets.
	Forbid bool
	// Sessions counts playback sessions started; Bookmarks is every body sent to create one.
	Sessions  int
	Bookmarks []map[string]any
	// ExpireAccess makes the next authenticated request answer 401 once, as if the access token had just expired.
	ExpireAccess bool
	// Down makes every request answer 503.
	Down bool
	// Gate, when set, holds every library listing until it is closed: a sync that is running while the test acts.
	Gate chan struct{}
	// Redirect, when set, makes every request answer 302 to that address and the same path.
	Redirect string

	n         int
	access    string
	refresh   string
	spent     map[string]bool
	expired   map[string]bool
	Refreshes int
}

// Library is a library on the fake.
type Library struct{ ID, Name, MediaType string }

// New starts a fake with one books library, "lib-1", and the user test / 1234.
func New() *Server {
	s := &Server{Version: "2.37.2", IsABS: true, User: "test", Password: "1234", UserID: "u-test", LoginLimit: 10,
		Libraries: []Library{{"lib-1", "My Books", "book"}, {"lib-2", "Podcasts", "podcast"}},
		progress:  map[string]*Prog{}, spent: map[string]bool{}, expired: map[string]bool{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

// Add puts an item on the server. An empty LibraryID is lib-1 and a zero Duration is an hour.
func (s *Server) Add(it Item) *Item {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if it.LibraryID == "" {
		it.LibraryID = "lib-1"
	}
	if it.Duration == 0 {
		it.Duration = 3600
	}
	p := &it
	s.items = append(s.items, p)
	return p
}

// Remove takes an item off the server, as deleting it in ABS does.
func (s *Server) Remove(id string) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	for i, it := range s.items {
		if it.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return
		}
	}
}

// ExpireCurrent makes the access token now held stop working, for every call that carries it, while its refresh token
// stays good: the moment an access token's life ends.
func (s *Server) ExpireCurrent() {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.expired[s.access] = true
}

// SetProgress sets the listener's progress on an item, as listening to it does. finishedAt is milliseconds, 0 for none.
func (s *Server) SetProgress(id string, currentTime float64, finished bool, startedAt, finishedAt int64) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	d := 3600.0
	for _, it := range s.items {
		if it.ID == id {
			d = it.Duration
		}
	}
	if finished {
		currentTime = d
	}
	s.progress[id] = &Prog{ID: "pr-" + id, CurrentTime: currentTime, Duration: d, Finished: finished,
		StartedAt: startedAt, FinishedAt: finishedAt}
}

// ProgressOf is the listener's progress on an item now, or nil when there is no record.
func (s *Server) ProgressOf(id string) *Prog {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if p := s.progress[id]; p != nil {
		c := *p
		return &c
	}
	return nil
}

// CallsTo counts the requests whose "METHOD path" starts with prefix.
func (s *Server) CallsTo(prefix string) int {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	n := 0
	for _, c := range s.Calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

// Image is a PNG large enough to pass the server's placeholder check, the same bytes every time for one seed.
func Image(seed int64) []byte {
	r := rand.New(rand.NewSource(seed))
	img := image.NewRGBA(image.Rect(0, 0, 48, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 48; x++ {
			img.Set(x, y, color.RGBA{uint8(r.Intn(256)), uint8(r.Intn(256)), uint8(r.Intn(256)), 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func (s *Server) mint() string {
	s.n++
	s.access, s.refresh = fmt.Sprintf("access-%d", s.n), fmt.Sprintf("refresh-%d", s.n)
	b, _ := json.Marshal(map[string]any{"user": map[string]any{"id": s.UserID, "username": s.User, "type": "user",
		"accessToken": s.access, "refreshToken": s.refresh}})
	return string(b)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (it *Item) wire(expanded bool) map[string]any {
	meta := map[string]any{"title": it.Title, "authorName": it.Author, "narratorName": it.Narrator,
		"language": "English", "publishedYear": it.Year, "isbn": nil}
	if it.ISBN != "" {
		meta["isbn"] = it.ISBN
	}
	if it.Series != "" {
		meta["seriesName"] = it.Series
	}
	if it.PublishedDate != "" {
		meta["publishedDate"] = it.PublishedDate
	}
	if expanded {
		meta["description"] = it.Description
		meta["publisher"] = it.Publisher
		meta["genres"] = it.Genres
		if it.Series != "" {
			name, seq := it.Series, ""
			if i := strings.LastIndex(it.Series, " #"); i > 0 {
				name, seq = it.Series[:i], it.Series[i+2:]
			}
			meta["series"] = []any{map[string]any{"id": "se", "name": name, "sequence": seq}}
		}
	}
	return map[string]any{"id": it.ID, "libraryId": it.LibraryID, "media": map[string]any{"duration": it.Duration, "metadata": meta}}
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	path := r.URL.Path
	s.Calls = append(s.Calls, r.Method+" "+path)
	if s.Down {
		http.Error(w, "down", http.StatusServiceUnavailable)
		return
	}
	if s.Redirect != "" {
		http.Redirect(w, r, s.Redirect+path, http.StatusFound)
		return
	}
	switch {
	case path == "/status":
		app := "audiobookshelf"
		if !s.IsABS {
			app = "jellyfin"
		}
		writeJSON(w, map[string]any{"app": app, "serverVersion": s.Version, "isInit": true, "authMethods": []string{"local", "openid"}})
		return
	case path == "/login":
		s.Logins++
		if s.FailedLogins >= s.LoginLimit {
			http.Error(w, "Too many", http.StatusTooManyRequests)
			return
		}
		var b map[string]string
		_ = json.NewDecoder(r.Body).Decode(&b)
		if b["username"] != s.User || b["password"] != s.Password {
			s.FailedLogins++
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(s.mint()))
		return
	case path == "/auth/refresh":
		t := r.Header.Get("x-refresh-token")
		if t == "" || t != s.refresh || s.spent[t] {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		s.spent[t] = true
		s.Refreshes++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(s.mint()))
		return
	}

	// Everything below needs the current access token, covers included.
	bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.ExpireAccess {
		s.ExpireAccess = false
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if bearer == "" || bearer != s.access || s.expired[bearer] {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch {
	case path == "/api/libraries":
		var ls []any
		for _, l := range s.Libraries {
			ls = append(ls, map[string]any{"id": l.ID, "name": l.Name, "mediaType": l.MediaType})
		}
		writeJSON(w, map[string]any{"libraries": ls})
	case strings.HasPrefix(path, "/api/libraries/") && strings.HasSuffix(path, "/items"):
		if gate := s.Gate; gate != nil {
			s.Mu.Unlock()
			<-gate
			s.Mu.Lock()
		}
		lib := strings.TrimSuffix(strings.TrimPrefix(path, "/api/libraries/"), "/items")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 {
			limit = 100
		}
		var all []any
		for _, it := range s.items {
			if it.LibraryID == lib {
				all = append(all, it.wire(false))
			}
		}
		from, to := min(page*limit, len(all)), min((page+1)*limit, len(all))
		writeJSON(w, map[string]any{"results": all[from:to], "total": len(all), "page": page})
	case r.Method == "PATCH" && strings.HasPrefix(path, "/api/items/") && strings.HasSuffix(path, "/media"):
		if s.Forbid {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		meta, _ := b["metadata"].(map[string]any)
		if meta == nil {
			meta = map[string]any{}
		}
		meta["_item"] = strings.TrimSuffix(strings.TrimPrefix(path, "/api/items/"), "/media")
		s.Media = append(s.Media, meta)
		_, _ = w.Write([]byte("OK"))
	case r.Method == "POST" && strings.HasPrefix(path, "/api/items/") && strings.HasSuffix(path, "/cover"):
		if s.Forbid {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		f, _, err := r.FormFile("cover")
		if err != nil {
			http.Error(w, "no cover", http.StatusBadRequest)
			return
		}
		defer f.Close()
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(f)
		if s.CoverUploads == nil {
			s.CoverUploads = map[string][]byte{}
		}
		s.CoverUploads[strings.TrimSuffix(strings.TrimPrefix(path, "/api/items/"), "/cover")] = buf.Bytes()
		_, _ = w.Write([]byte("OK"))
	case strings.HasPrefix(path, "/api/items/") && strings.HasSuffix(path, "/cover"):
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/items/"), "/cover")
		for _, it := range s.items {
			if it.ID == id && !it.NoCover {
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write(Image(int64(len(id)) * 7))
				return
			}
		}
		http.NotFound(w, r)
	case strings.HasPrefix(path, "/api/items/") && !strings.HasSuffix(path, "/play"):
		id := strings.TrimPrefix(path, "/api/items/")
		for _, it := range s.items {
			if it.ID == id {
				writeJSON(w, it.wire(true))
				return
			}
		}
		http.NotFound(w, r)
	case path == "/api/me":
		var ps []any
		for id, p := range s.progress {
			ps = append(ps, map[string]any{"id": p.ID, "libraryItemId": id, "currentTime": p.CurrentTime, "duration": p.Duration,
				"isFinished": p.Finished, "startedAt": p.StartedAt, "finishedAt": p.FinishedAt})
		}
		writeJSON(w, map[string]any{"id": s.UserID, "username": s.User, "mediaProgress": ps})
	case strings.HasPrefix(path, "/api/me/progress/") && r.Method == http.MethodPatch:
		id := strings.TrimPrefix(path, "/api/me/progress/")
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		b["_item"] = id
		s.Patches = append(s.Patches, b)
		p := s.progress[id]
		if p == nil {
			d := 3600.0
			for _, it := range s.items {
				if it.ID == id {
					d = it.Duration
				}
			}
			p = &Prog{ID: "pr-" + id, Duration: d, StartedAt: time.Now().UnixMilli()}
			s.progress[id] = p
		}
		if f, ok := b["isFinished"].(bool); ok {
			p.Finished = f
			if f {
				p.CurrentTime, p.FinishedAt = p.Duration, time.Now().UnixMilli()
			} else {
				p.FinishedAt = 0
			}
		}
		if t, ok := b["currentTime"].(float64); ok {
			p.CurrentTime = t
		}
		_, _ = w.Write([]byte("OK"))
	case strings.HasPrefix(path, "/api/me/progress/") && r.Method == http.MethodDelete:
		pid := strings.TrimPrefix(path, "/api/me/progress/")
		for id, p := range s.progress {
			if p.ID == pid {
				delete(s.progress, id)
			}
		}
		_, _ = w.Write([]byte("OK"))
	case strings.HasPrefix(path, "/api/items/") && strings.HasSuffix(path, "/play") && r.Method == http.MethodPost:
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/items/"), "/play")
		s.Sessions++
		writeJSON(w, map[string]any{"id": "ses-" + id, "libraryItemId": id, "audioTracks": []any{map[string]any{
			"index": 1, "startOffset": 0, "duration": 3600, "contentUrl": "/audiobooks/" + id + "/1.m4b"}}})
	case strings.HasPrefix(path, "/api/session/") && r.Method == http.MethodPost:
		_, _ = w.Write([]byte("OK"))
	case strings.HasPrefix(path, "/api/me/item/") && strings.HasSuffix(path, "/bookmark") && r.Method == http.MethodPost:
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		s.Bookmarks = append(s.Bookmarks, b)
		writeJSON(w, b)
	default:
		http.NotFound(w, r)
	}
}

// CurrentAccess is the access token the fake accepts now.
func (s *Server) CurrentAccess() string {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	return s.access
}
