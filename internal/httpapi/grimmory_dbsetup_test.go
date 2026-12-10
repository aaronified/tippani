package httpapi

// THE READ-ONLY DATABASE LOGIN, as a reader uses it through the API (ADR-0964): give a database administrator login once, Tippani
// makes its own SELECT-only user and keeps only that, a sync then reads the database, and a setup that does not work is told
// plainly and stays on the status while the API is used, until the reader tries again or dismisses it.
//
// WHAT IT KNOWS: the three routes and their JSON, and the sync's words. The two administrative acts and the database a sync reads
// are fakes behind the server's own hooks (grimProvision, grimDropUser, grimDBFor); the real statements are checked in
// internal/grimmory/gdb (setup_test.go), and the real ones ran by hand against the owner's MariaDB (ADR-0964). The files of the
// SQLite database are read to ask "was the administrator login kept" and "is the read-only password returned": no request can show it.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tippani/internal/grimmory/gdb"
	"tippani/internal/grimmory/grimmoryfake"
)

const (
	adminLogin    = "root"
	adminPassword = "rootsecret-9-never-kept"
)

// dbAdmin stands in for the database server: it records the administrative acts and answers the read.
type dbAdmin struct {
	db         *fakeGrimDB
	admins     []gdb.Admin
	drops      []string
	dropAdmins []gdb.Admin
	provErr    error
	dropErr    error
	verifyErr  error
	made       int
	readAs     []string
}

func (w *grimWorld) dbAdmin(db *fakeGrimDB) *dbAdmin {
	f := &dbAdmin{db: db}
	w.srv.grimProvision = func(ctx context.Context, a gdb.Admin) (gdb.Provisioned, error) {
		f.admins = append(f.admins, a)
		if f.provErr != nil {
			return gdb.Provisioned{}, f.provErr
		}
		f.made++
		port := a.Port
		if port == 0 {
			port = gdb.DefaultPort
		}
		return gdb.Provisioned{
			Config:   gdb.Config{Host: a.Host, Port: port, Name: gdb.DefaultName, User: gdb.ReadOnlyUser, Password: "ro-secret-" + itoa(int64(f.made))},
			UserHost: "172.18.0.%",
		}, nil
	}
	w.srv.grimDropUser = func(ctx context.Context, a gdb.Admin, userHost string) error {
		f.dropAdmins = append(f.dropAdmins, a)
		f.drops = append(f.drops, userHost)
		return f.dropErr
	}
	w.srv.grimDBFor = func(ctx context.Context, c *grimConn) (grimDBSource, func(), error) {
		if c.DBState != "ready" {
			return nil, nil, &gdb.Error{Kind: gdb.NotConfigured}
		}
		f.readAs = append(f.readAs, c.DBUser+"/"+c.DBPassword)
		if f.verifyErr != nil {
			return nil, nil, f.verifyErr
		}
		return f.db, func() {}, nil
	}
	return f
}

type dbStatusOut struct {
	Connected   bool   `json:"connected"`
	LastMessage string `json:"last_message"`
	DBState     string `json:"db_state"`
	DBWords     string `json:"db_words"`
	DBHost      string `json:"db_host"`
	DBPort      int    `json:"db_port"`
	DBName      string `json:"db_name"`
	DBUser      string `json:"db_user"`
	Words       string `json:"words"`
}

func (w *grimWorld) dbStatus() dbStatusOut {
	w.t.Helper()
	return decode[dbStatusOut](w.t, w.c.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK))
}

func (w *grimWorld) setupDB(host, user, password string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.c.do("PUT", "/integrations/grimmory/database", map[string]any{"host": host, "admin_user": user, "admin_password": password})
}

func (w *grimWorld) noFileHolds(secret string) {
	w.t.Helper()
	for _, f := range mustGlob(w.t, filepath.Join(w.srv.DataDir, "test.db*")) {
		b, err := os.ReadFile(f)
		if err != nil {
			w.t.Fatal(err)
		}
		if strings.Contains(string(b), secret) {
			w.t.Fatalf("%q was written to %s", secret, filepath.Base(f))
		}
	}
}

func TestGrimmoryDBSetupMakesTheUserKeepsOnlyItsLoginAndNeverTheAdministratorsOrReturnsEither(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	f := w.dbAdmin(duneAndSapiensInTheDatabase())
	w.connect()

	if st := w.dbStatus(); st.DBState != "not_set_up" || !strings.Contains(st.DBWords, "Syncs read Grimmory through its API") {
		t.Fatalf("before setup: %+v", st)
	}
	rec := w.setupDB("mariadb", adminLogin, adminPassword)
	if rec.Code != http.StatusOK {
		t.Fatalf("setup: %d %s", rec.Code, rec.Body)
	}
	if len(f.admins) != 1 || f.admins[0].User != adminLogin || f.admins[0].Password != adminPassword || f.admins[0].Host != "mariadb" {
		t.Fatalf("the provisioner was given %+v", f.admins)
	}
	st := decode[dbStatusOut](t, rec)
	if st.DBState != "ready" || st.DBHost != "mariadb" || st.DBPort != 3306 || st.DBName != "grimmory" || st.DBUser != "tippani_ro" || !strings.Contains(st.DBWords, "read-only user tippani_ro") {
		t.Fatalf("status after setup: %+v", st)
	}
	// Neither password is in any answer, and the administrator login is nowhere in the data directory.
	for _, body := range []string{rec.Body.String(), w.c.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK).Body.String()} {
		if strings.Contains(body, adminPassword) || strings.Contains(body, "ro-secret-1") || strings.Contains(body, adminLogin+`"`) {
			t.Fatalf("an answer carries a secret: %s", body)
		}
	}
	w.noFileHolds(adminPassword)
	if c, err := w.srv.grimConnOf(1); err != nil || c == nil || c.DBUser != "tippani_ro" || c.DBPassword != "ro-secret-1" || c.DBUserHost != "172.18.0.%" {
		t.Fatalf("what was kept: %+v err=%v", c, err)
	}

	// The next sync reads the database as that user, and the API is not asked for the books.
	w.sync()
	if len(f.readAs) < 2 || f.readAs[len(f.readAs)-1] != "tippani_ro/ro-secret-1" {
		t.Fatalf("the database was read as %v", f.readAs)
	}
	if msg := w.status().LastMessage; !strings.Contains(msg, "read from Grimmory's database") {
		t.Fatalf("the sync's words: %q", msg)
	}
	if n := w.fk.CallsTo("GET /api/v1/books/page"); n != 0 {
		t.Fatalf("the books were asked of the API %d times", n)
	}
	// Setting it up again is safe: a new password, still ready, the sync keeps working.
	if rec := w.setupDB("mariadb", adminLogin, adminPassword); rec.Code != http.StatusOK {
		t.Fatalf("second setup: %d %s", rec.Code, rec.Body)
	}
	if c, _ := w.srv.grimConnOf(1); c.DBPassword != "ro-secret-2" {
		t.Fatalf("the password was not renewed: %q", c.DBPassword)
	}
	w.sync()
}

func TestGrimmoryDBSetupThatFailsIsToldPlainlyStaysOnTheStatusAndTheAPIIsUsed(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	f := w.dbAdmin(duneAndSapiensInTheDatabase())
	w.connect()

	f.provErr = &gdb.Error{Kind: gdb.Unavailable, Detail: "mariadb:3306: it refused that login (check the name and the password)"}
	rec := w.setupDB("mariadb", adminLogin, "wrong-admin-pass")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("a refused administrator login: %d %s", rec.Code, rec.Body)
	}
	for _, want := range []string{"The database setup did not work", "it refused that login", "Grimmory's API is being used instead", "try the database setup again whenever you want", "administrator login again"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("the answer does not say %q: %s", want, rec.Body)
		}
	}
	if strings.Contains(rec.Body.String(), "wrong-admin-pass") {
		t.Fatalf("the answer repeats the password: %s", rec.Body)
	}
	// The message is on the status, in the same words, and stays there.
	want := w.dbStatus()
	if want.DBState != "failed" || !strings.Contains(want.DBWords, "try the database setup again") || want.DBUser != "" {
		t.Fatalf("status after a failed setup: %+v", want)
	}
	// Nothing breaks: the sync reads through the API, and nothing retries by itself.
	w.sync()
	w.sync()
	w.dbStatus()
	if w.bookCount() != 2 || w.fk.CallsTo("GET /api/v1/books/page") == 0 {
		t.Fatalf("the API did not carry the sync: %d books", w.bookCount())
	}
	if got := w.dbStatus(); got.DBState != "failed" || got.DBWords != want.DBWords {
		t.Fatalf("the failure did not stay on the status: %+v", got)
	}
	if len(f.admins) != 1 {
		t.Fatalf("the setup was tried %d times; it must be tried only when the reader asks", len(f.admins))
	}
	w.noFileHolds("wrong-admin-pass")
	w.noFileHolds(adminPassword)

	// The reader tries again, with the right login: it works, and the message goes.
	f.provErr = nil
	if rec := w.setupDB("mariadb", adminLogin, adminPassword); rec.Code != http.StatusOK {
		t.Fatalf("the retry: %d %s", rec.Code, rec.Body)
	}
	if st := w.dbStatus(); st.DBState != "ready" || strings.Contains(st.DBWords, "did not work") {
		t.Fatalf("after the retry: %+v", st)
	}
	// A later retry that fails does not take away what works.
	f.provErr = &gdb.Error{Kind: gdb.Unavailable, Detail: "mariadb:3306: it took too long to answer"}
	if rec := w.setupDB("mariadb", adminLogin, adminPassword); rec.Code != http.StatusBadGateway {
		t.Fatalf("a failing retry: %d %s", rec.Code, rec.Body)
	}
	st := w.dbStatus()
	if st.DBState != "ready" || !strings.Contains(st.DBWords, "The earlier one still works") || !strings.Contains(st.DBWords, "took too long") {
		t.Fatalf("a failed retry over a working setup: %+v", st)
	}
	f.provErr = nil
	w.sync()
	if msg := w.status().LastMessage; !strings.Contains(msg, "read from Grimmory's database") {
		t.Fatalf("the working setup was lost: %q", msg)
	}
}

func TestGrimmoryDBSetupDismissingAFailureClearsItAndTouchesNothingElse(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	f := w.dbAdmin(duneAndSapiensInTheDatabase())
	w.connect()
	f.provErr = &gdb.Error{Kind: gdb.Unavailable, Detail: "mariadb:3306: the connection was refused"}
	w.setupDB("mariadb", adminLogin, adminPassword)
	rec := w.c.mustDo("DELETE", "/integrations/grimmory/database", nil, http.StatusOK)
	if st := decode[dbStatusOut](t, rec); st.DBState != "not_set_up" || strings.Contains(st.DBWords, "did not work") || st.Words != "" {
		t.Fatalf("after dismissing: %+v", st)
	}
	if len(f.drops) != 0 || !w.dbStatus().Connected {
		t.Fatalf("dismissing a failure dropped %v or disconnected Grimmory", f.drops)
	}
}

func TestGrimmoryDBSetupWithAUserThatCannotReadIsRemovedAgainAndSaysSo(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	f := w.dbAdmin(duneAndSapiensInTheDatabase())
	w.connect()
	f.verifyErr = &gdb.Error{Kind: gdb.NoSuchUser}
	rec := w.setupDB("mariadb", adminLogin, adminPassword)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "no user by the name you connected with") {
		t.Fatalf("a user that cannot read: %d %s", rec.Code, rec.Body)
	}
	if len(f.drops) != 1 || f.drops[0] != "172.18.0.%" || f.dropAdmins[0].Password != adminPassword {
		t.Fatalf("the user that could not be used was not removed with the login in hand: %v %+v", f.drops, f.dropAdmins)
	}
	if st := w.dbStatus(); st.DBState != "failed" || st.DBUser != "" {
		t.Fatalf("status: %+v", st)
	}
	// If it cannot even be removed again, the reader is told which user to remove.
	f.dropErr = &gdb.Error{Kind: gdb.Unavailable, Detail: "mariadb:3306: it took too long to answer"}
	rec = w.setupDB("mariadb", adminLogin, adminPassword)
	if !strings.Contains(rec.Body.String(), "remove tippani_ro@172.18.0.% yourself") {
		t.Fatalf("the reader is not told what is left behind: %s", rec.Body)
	}
}

func TestGrimmoryDBTurningItOffDropsTheUserOnlyWhenTheLoginIsGivenAgainAndAlwaysSaysWhatBecameOfIt(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	f := w.dbAdmin(duneAndSapiensInTheDatabase())
	w.connect()
	w.setupDB("mariadb", adminLogin, adminPassword)

	// No login: nothing is dropped, and the reader is told it is still there and how to remove it.
	rec := w.c.mustDo("DELETE", "/integrations/grimmory/database", nil, http.StatusOK)
	st := decode[dbStatusOut](t, rec)
	if st.DBState != "not_set_up" || len(f.drops) != 0 ||
		!strings.Contains(st.Words, "still in your database") || !strings.Contains(st.Words, "DROP USER 'tippani_ro'@'172.18.0.%';") {
		t.Fatalf("turned off without the login: %+v drops %v", st, f.drops)
	}
	if c, _ := w.srv.grimConnOf(1); c.DBPassword != "" || c.DBUser != "" {
		t.Fatalf("the login was kept after turning it off: %+v", c)
	}
	w.sync()
	if w.fk.CallsTo("GET /api/v1/books/page") == 0 {
		t.Fatal("the API was not used after the database was turned off")
	}

	// With the login: the user is dropped.
	w.setupDB("mariadb", adminLogin, adminPassword)
	rec = w.c.mustDo("DELETE", "/integrations/grimmory/database", map[string]any{"admin_user": adminLogin, "admin_password": adminPassword}, http.StatusOK)
	st = decode[dbStatusOut](t, rec)
	if len(f.drops) != 1 || f.drops[0] != "172.18.0.%" || f.dropAdmins[0].Password != adminPassword || f.dropAdmins[0].Host != "mariadb" ||
		!strings.Contains(st.Words, "was removed from your database") {
		t.Fatalf("turned off with the login: %+v drops %v", st, f.drops)
	}
	w.noFileHolds(adminPassword)

	// A drop that does not work is said, with the statement to run by hand.
	w.setupDB("mariadb", adminLogin, adminPassword)
	f.dropErr = &gdb.Error{Kind: gdb.Unavailable, Detail: "mariadb:3306: it refused that login (check the name and the password)"}
	rec = w.c.mustDo("DELETE", "/integrations/grimmory/database", map[string]any{"admin_user": adminLogin, "admin_password": "typo"}, http.StatusOK)
	st = decode[dbStatusOut](t, rec)
	if !strings.Contains(st.Words, "could not be removed") || !strings.Contains(st.Words, "DROP USER 'tippani_ro'@'172.18.0.%';") || st.DBState != "not_set_up" {
		t.Fatalf("a failed drop: %+v", st)
	}
}

func TestGrimmoryDBDisconnectingSaysTheUserIsStillInTheDatabaseAndKeepsNothingOfIt(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	f := w.dbAdmin(duneAndSapiensInTheDatabase())
	w.connect()
	w.setupDB("mariadb", adminLogin, adminPassword)
	rec := w.c.mustDo("DELETE", "/integrations/grimmory", nil, http.StatusOK)
	st := decode[dbStatusOut](t, rec)
	if st.Connected || !strings.Contains(st.DBWords, "still in your database") || !strings.Contains(st.DBWords, "DROP USER 'tippani_ro'@'172.18.0.%';") {
		t.Fatalf("disconnect answer: %+v", st)
	}
	if len(f.drops) != 0 {
		t.Fatalf("a disconnect dropped a user with a login it does not have: %v", f.drops)
	}
	// The row is gone, so the login is no longer held by the table. (The bytes of a deleted row can linger in SQLite's own
	// free pages until they are reused, which is true of every deleted row and is not a copy the server reads.)
	if c, err := w.srv.grimConnOf(1); err != nil || c != nil {
		t.Fatalf("the connection and its database login are still held: %+v err=%v", c, err)
	}
	// Reconnecting starts with no setup.
	w.connect()
	if st := w.dbStatus(); st.DBState != "not_set_up" {
		t.Fatalf("after reconnecting: %+v", st)
	}
}

func TestGrimmoryDBAnotherGrimmoryServerForgetsTheLoginMadeForTheFirst(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.dbAdmin(duneAndSapiensInTheDatabase())
	w.connect()
	w.setupDB("mariadb", adminLogin, adminPassword)
	if w.dbStatus().DBState != "ready" {
		t.Fatal("not set up")
	}
	other := grimmoryfake.New()
	t.Cleanup(other.Close)
	other.Password = grimPassword
	other.Add(grimmoryfake.Book{ID: 5, Title: "Other", Authors: []string{"Someone"}, Primary: grimEpub("other")})
	w.c.mustDo("PUT", "/integrations/grimmory", map[string]any{"address": other.URL, "username": "test", "password": grimPassword}, http.StatusOK)
	if st := w.dbStatus(); st.DBState != "not_set_up" || st.DBHost != "" {
		t.Fatalf("the first server's database login followed the reader to another Grimmory: %+v", st)
	}
}

func TestGrimmoryDBSetupAsksForWhatItNeedsAndRefusesOfflineAndWithoutAConnection(t *testing.T) {
	w := newGrimWorld(t)
	f := w.dbAdmin(duneAndSapiensInTheDatabase())
	// not connected
	if rec := w.setupDB("mariadb", adminLogin, adminPassword); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Connect Grimmory first") {
		t.Fatalf("no connection: %d %s", rec.Code, rec.Body)
	}
	w.connect()
	for _, c := range []struct {
		body map[string]any
		say  string
	}{
		{map[string]any{"admin_user": "root"}, "database host"},
		{map[string]any{"host": "mariadb"}, "administrator login"},
		{map[string]any{"host": "mariadb", "admin_user": "root", "port": 70000}, "port number"},
	} {
		if rec := w.c.do("PUT", "/integrations/grimmory/database", c.body); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), c.say) {
			t.Fatalf("%v: %d %s", c.body, rec.Code, rec.Body)
		}
	}
	t.Setenv("TIPPANI_OFFLINE", "1")
	if rec := w.setupDB("mariadb", adminLogin, adminPassword); rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "offline mode") {
		t.Fatalf("offline: %d %s", rec.Code, rec.Body)
	}
	if len(f.admins) != 0 {
		t.Fatalf("the administrator login was used for a refused request: %+v", f.admins)
	}
}

func TestGrimmoryDBAServerWithNoDatabaseSetUpNeverTriesOne(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.connect()
	// the real hooks: nothing is set up, so nothing is opened, nothing is said, and the API carries the sync
	w.sync()
	if msg := w.status().LastMessage; strings.Contains(msg, "database") {
		t.Fatalf("a reader with no database setup is told about one: %q", msg)
	}
}

// The owner's phone sent "http://192.168.0.75" as the database address and the setup said the host name was not found
// (9 December 2026). A whole address is read as the host it names.
func TestAWholeAddressTypedAsTheDatabaseHostIsReadAsItsHost(t *testing.T) {
	for _, c := range []struct {
		in   string
		host string
		port int
	}{
		{"192.168.0.75", "192.168.0.75", 0},
		{"http://192.168.0.75", "192.168.0.75", 0},
		{"https://db.example.net/", "db.example.net", 0},
		{"http://192.168.0.75:3014/path?x=1", "192.168.0.75", 3014},
		{"mariadb:3306", "mariadb", 3306},
		{"  MariaDB  ", "MariaDB", 0},
		{"user:secret@db.internal", "db.internal", 0},
		{"[::1]:3306", "::1", 3306},
		{"fe80::1", "fe80::1", 0},
		{"", "", 0},
	} {
		host, port := cleanDBHost(c.in)
		if host != c.host || port != c.port {
			t.Errorf("cleanDBHost(%q) = %q, %d; want %q, %d", c.in, host, port, c.host, c.port)
		}
	}
}
