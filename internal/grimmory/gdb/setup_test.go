package gdb

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
)

// recorder is the administrative connection a test supplies: it keeps every statement it was asked to run.
type recorder struct {
	seen    string // where the connection "comes from", as USER() says
	grants  []string
	failOn  string // a statement that fails (a prefix), with err
	err     error
	execs   []string
	args    [][]any
	queries []string
}

func (r *recorder) Exec(ctx context.Context, q string, args ...any) error {
	r.execs = append(r.execs, q)
	r.args = append(r.args, args)
	if r.failOn != "" && strings.HasPrefix(q, r.failOn) {
		return r.err
	}
	return nil
}

func (r *recorder) Query(ctx context.Context, q string, args ...any) ([]string, error) {
	r.queries = append(r.queries, q)
	switch {
	case strings.HasPrefix(q, "SELECT SUBSTRING_INDEX"):
		return []string{r.seen}, nil
	case strings.HasPrefix(q, "SHOW GRANTS"):
		return r.grants, nil
	}
	return nil, errors.New("an unexpected query: " + q)
}

func withAdmin(t *testing.T, r *recorder) *int {
	t.Helper()
	opened := 0
	was := openAdmin
	openAdmin = func(a Admin) (adminConn, func(), error) { opened++; return r, func() {}, nil }
	t.Cleanup(func() { openAdmin = was })
	return &opened
}

func goodGrants(host string) []string {
	return []string{
		"GRANT USAGE ON *.* TO `tippani_ro`@`" + host + "` IDENTIFIED BY PASSWORD '*ABCDEF'",
		"GRANT SELECT ON `grimmory`.* TO `tippani_ro`@`" + host + "`",
	}
}

var admin = Admin{Host: "mariadb", Port: 3306, User: "root", Password: "rootsecret-9"}

func TestProvisionMakesOneUserWithSelectOnTheOneDatabaseAndNothingElse(t *testing.T) {
	rec := &recorder{seen: "172.18.0.7", grants: goodGrants("172.18.0.%")}
	withAdmin(t, rec)
	p, err := Provision(context.Background(), admin)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"DROP USER IF EXISTS ?@?", "CREATE USER ?@? IDENTIFIED BY ?", "GRANT SELECT ON `grimmory`.* TO ?@?"}
	if strings.Join(rec.execs, "|") != strings.Join(want, "|") {
		t.Fatalf("statements = %q\nwant       %q", rec.execs, want)
	}
	for i, a := range rec.args {
		if a[0] != ReadOnlyUser || a[1] != "172.18.0.%" {
			t.Fatalf("statement %d names %v; want the one user at the narrowest host", i, a)
		}
	}
	if pw, _ := rec.args[1][2].(string); len(pw) != 32 || pw != p.Password {
		t.Fatalf("the password given to the database and the one returned differ, or are not 32 long")
	}
	if p.Host != "mariadb" || p.Port != 3306 || p.Name != "grimmory" || p.User != ReadOnlyUser || p.UserHost != "172.18.0.%" {
		t.Fatalf("provisioned = %+v", p)
	}
	if strings.Contains(p.String(), p.Password) || strings.Contains(p.String(), "root") {
		t.Fatalf("the result prints a secret: %q", p.String())
	}
}

func TestProvisionPasswordsAreLongRandomAndDifferEveryTime(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		pw, err := randomPassword(32)
		if err != nil || len(pw) != 32 || seen[pw] || strings.Trim(pw, passwordAlphabet) != "" {
			t.Fatalf("password %q err=%v", pw, err)
		}
		seen[pw] = true
	}
}

func TestProvisionAUserWithMorePrivilegesThanSelectIsRemovedAgainAndRefused(t *testing.T) {
	for _, extra := range []string{
		"GRANT INSERT ON `grimmory`.* TO `tippani_ro`@`%`",
		"GRANT SELECT ON `other`.* TO `tippani_ro`@`%`",
		"GRANT SELECT ON `grimmory`.* TO `tippani_ro`@`%` WITH GRANT OPTION",
		"GRANT ALL PRIVILEGES ON *.* TO `tippani_ro`@`%`",
	} {
		rec := &recorder{seen: "somehost", grants: []string{"GRANT USAGE ON *.* TO `tippani_ro`@`%`", extra}}
		withAdmin(t, rec)
		_, err := Provision(context.Background(), admin)
		if KindOf(err) != Failed || !strings.Contains(Words(err), "more than read access") {
			t.Fatalf("%q: err = %v", extra, err)
		}
		if last := rec.execs[len(rec.execs)-1]; last != "DROP USER IF EXISTS ?@?" {
			t.Fatalf("%q: the user was left behind; last statement %q", extra, last)
		}
	}
}

func TestProvisionFailuresAreToldInOurOwnWordsWithNoSecretAndTheHalfMadeUserGoes(t *testing.T) {
	for _, c := range []struct {
		name string
		err  error
		say  string
	}{
		{"wrong login", &mysql.MySQLError{Number: 1045, Message: "Access denied for user 'root'@'172.18.0.7' (using password: YES)"}, "refused that login"},
		{"no right to make users", &mysql.MySQLError{Number: 1227, Message: "Access denied; you need the CREATE USER privilege, for root"}, "not allowed to make users"},
		{"refused", errors.New("dial tcp 10.0.0.5:3306: connect: connection refused"), "connection was refused"},
		{"slow", errors.New("i/o timeout"), "took too long"},
		{"no host", errors.New("lookup mariadb: no such host"), "host name was not found"},
	} {
		t.Run(c.name, func(t *testing.T) {
			rec := &recorder{seen: "172.18.0.7", failOn: "CREATE USER", err: c.err}
			withAdmin(t, rec)
			_, err := Provision(context.Background(), admin)
			if err == nil {
				t.Fatal("a failure was not reported")
			}
			w := Words(err) + " | " + err.Error()
			if !strings.Contains(w, c.say) {
				t.Fatalf("words %q do not say %q", w, c.say)
			}
			for _, secret := range []string{"rootsecret-9", "'root'", "using password", "10.0.0.5"} {
				if strings.Contains(w, secret) {
					t.Fatalf("the words %q give away %q", w, secret)
				}
			}
			if last := rec.execs[len(rec.execs)-1]; last != "DROP USER IF EXISTS ?@?" {
				t.Fatalf("a half-made user was left behind; last statement %q", last)
			}
		})
	}
}

func TestProvisionAskedForSomethingThatIsNotADatabaseNameSendsNothing(t *testing.T) {
	rec := &recorder{seen: "x"}
	opened := withAdmin(t, rec)
	for _, bad := range []string{"grimmory`; DROP DATABASE grimmory; --", "a b", "x.y", "grim'mory"} {
		a := admin
		a.Name = bad
		if _, err := Provision(context.Background(), a); err == nil {
			t.Fatalf("%q was accepted as a database name", bad)
		}
	}
	for _, a := range []Admin{{User: "root"}, {Host: "mariadb"}} {
		if _, err := Provision(context.Background(), a); err == nil {
			t.Fatalf("%+v was accepted", a)
		}
	}
	if *opened != 0 || len(rec.execs) != 0 {
		t.Fatalf("something was sent for a refused request: opened %d, statements %q", *opened, rec.execs)
	}
}

func TestHostPatternIsTheNarrowestThatSurvivesAContainerMoving(t *testing.T) {
	for in, want := range map[string]string{
		"172.18.0.7": "172.18.0.%", "10.0.5.200": "10.0.5.%", "localhost": "localhost",
		"": "%", "tippani.lan": "%", "fe80::1": "%", "999.1.1": "%", " 192.168.1.20 ": "192.168.1.%",
	} {
		if got := HostPattern(in); got != want {
			t.Errorf("HostPattern(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDropUserSendsOneStatementAndOnlyThat(t *testing.T) {
	rec := &recorder{}
	withAdmin(t, rec)
	if err := DropUser(context.Background(), admin, "172.18.0.%"); err != nil {
		t.Fatal(err)
	}
	if len(rec.execs) != 1 || rec.execs[0] != "DROP USER IF EXISTS ?@?" || rec.args[0][0] != ReadOnlyUser || rec.args[0][1] != "172.18.0.%" {
		t.Fatalf("statements = %q %v", rec.execs, rec.args)
	}
	bad := &recorder{failOn: "DROP USER", err: &mysql.MySQLError{Number: 1045, Message: "Access denied for user 'root'"}}
	withAdmin(t, bad)
	if err := DropUser(context.Background(), admin, ""); err == nil || strings.Contains(Words(err)+err.Error(), "root") {
		t.Fatalf("a refused drop: %v", err)
	}
}

// TestSetupIsTheOnlyFileThatIsNotARead reads setup.go's own string literals: the only statements it may send are the three
// that make and remove Tippani's one user, and no literal anywhere names another privilege, a grant option or a data change.
func TestSetupIsTheOnlyFileThatIsNotARead(t *testing.T) {
	b, err := os.ReadFile("setup.go")
	if err != nil {
		t.Fatal(err)
	}
	var code []string
	for _, l := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "//") {
			code = append(code, l)
		}
	}
	lit := regexp.MustCompile("\"([^\"\\n]*)\"")
	banned := regexp.MustCompile(`(?i)\b(insert|update|delete|alter|truncate|replace|revoke|create table|drop table|drop database)\b`)
	verb := regexp.MustCompile(`(?i)^\s*(drop|create|grant|set|call|lock)\b`)
	allowed := []string{"DROP USER IF EXISTS ", "CREATE USER ", "GRANT SELECT ON `", "GRANT USAGE ON *.* TO"}
	for _, m := range lit.FindAllStringSubmatch(strings.Join(code, "\n"), -1) {
		s := m[1]
		if banned.MatchString(s) {
			t.Errorf("setup.go has a string with a forbidden word: %q", s)
		}
		// "WITH GRANT OPTION" appears once, as the text onlySelectOn refuses; a statement that grants may not carry it.
		if verb.MatchString(s) && regexp.MustCompile(`(?i)(^|[^a-z])(option|privileges|all)([^a-z]|$)`).MatchString(s) {
			t.Errorf("setup.go has a statement that grants more than SELECT: %q", s)
		}
		if verb.MatchString(s) {
			ok := false
			for _, a := range allowed {
				if strings.HasPrefix(s, a) {
					ok = true
				}
			}
			if !ok {
				t.Errorf("setup.go has a statement that is not one of the three: %q", s)
			}
		}
	}
}
