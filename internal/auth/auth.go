// Package auth: password hashing and cookie-session management (PLAN §2).
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// BcryptCost 10 ≈ 60–100 ms on weak ARM: fine for a rare login event, and
// deliberately not memory-hard (argon2id's ~64 MB/hash is wrong on a shared NAS).
const BcryptCost = 10

const (
	SessionLifetime    = 30 * 24 * time.Hour // sliding idle window
	SessionMaxLifetime = 90 * 24 * time.Hour // absolute cap from creation (PLAN §2)
	sessionRefreshAt   = 15 * 24 * time.Hour // sliding: bump when less than this remains
)

var ErrInvalidSession = errors.New("invalid or expired session")

// ErrNoSuchDevice covers both "no such device" and "not yours" — the caller
// must not be able to tell those apart, or the revoke endpoint becomes an
// oracle for which device ids exist on other accounts.
var ErrNoSuchDevice = errors.New("no such device")

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), BcryptCost)
	return string(b), err
}

func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// dummyHash is compared against when the username doesn't exist, so login
// takes the same time either way.
var dummyHash, _ = HashPassword("tippani-timing-equalizer")

func CheckPasswordDummy(pw string) { _ = CheckPassword(dummyHash, pw) }

// NewToken returns a 256-bit random token (hex) and its sha256 (hex).
// Only the hash is stored; the raw token lives in the cookie.
func NewToken() (token, tokenHash string, err error) {
	raw := make([]byte, 32)
	if _, err = rand.Read(raw); err != nil {
		return "", "", err
	}
	token = hex.EncodeToString(raw)
	return token, HashToken(token), nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Sessions persists sessions in SQLite.
type Sessions struct{ DB *sql.DB }

// Create opens a session for userID and lazily purges expired rows
// (no cleanup cron; PLAN §2).
func (s Sessions) Create(userID int64) (token string, err error) {
	token, th, err := NewToken()
	if err != nil {
		return "", err
	}
	if _, err := s.DB.Exec(`DELETE FROM sessions WHERE expires_at < datetime('now')`); err != nil {
		return "", err
	}
	_, err = s.DB.Exec(
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, datetime('now', ?))`,
		th, userID, lifetimeModifier(SessionLifetime),
	)
	return token, err
}

// Validate resolves a cookie token to (userID, username, isAdmin), sliding the
// expiry forward when it has passed the halfway mark.
func (s Sessions) Validate(token string) (userID int64, username string, isAdmin bool, err error) {
	th := HashToken(token)
	var expires string
	var movable bool // the refresh below would change expires_at
	err = s.DB.QueryRow(`
		SELECT s.user_id, u.username, u.is_admin, s.expires_at,
		       s.expires_at <> min(datetime('now', ?), datetime(s.created_at, ?))
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at >= datetime('now')`,
		lifetimeModifier(SessionLifetime), lifetimeModifier(SessionMaxLifetime), th,
	).Scan(&userID, &username, &isAdmin, &expires, &movable)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, ErrInvalidSession
	}
	// A DATABASE THAT DID NOT ANSWER IS NOT A SESSION THAT ENDED (#49). Both used to
	// come back as ErrInvalidSession, so a read that failed under load answered 401,
	// and the app took a reader who was signed in to the sign-in form. The caller
	// decides what a failed read is; it is not this function's to call it a logout.
	if err != nil {
		return 0, "", false, fmt.Errorf("read session: %w", err)
	}
	if t, perr := time.Parse("2006-01-02 15:04:05", expires); perr == nil {
		if movable && time.Until(t) < sessionRefreshAt {
			// Slide the idle window forward, but never past the absolute cap
			// created_at + SessionMaxLifetime — so a token can't renew forever
			// (a stolen cookie stops working 90 d after login regardless of use).
			// Asked in the read above, and again in the UPDATE: once expiry is
			// pinned at the cap there is nothing to write, and an UPDATE that
			// matches no row still waits for SQLite's write lock, so every
			// request on a long-lived session stood behind whatever job was
			// writing (#243).
			_, _ = s.DB.Exec(
				`UPDATE sessions SET expires_at = min(datetime('now', ?), datetime(created_at, ?))
				 WHERE token_hash = ?
				   AND expires_at <> min(datetime('now', ?), datetime(created_at, ?))`,
				lifetimeModifier(SessionLifetime), lifetimeModifier(SessionMaxLifetime), th,
				lifetimeModifier(SessionLifetime), lifetimeModifier(SessionMaxLifetime),
			)
		}
	}
	return userID, username, isAdmin, nil
}

func (s Sessions) Delete(token string) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE token_hash = ?`, HashToken(token))
	return err
}

// DeleteAllForUser revokes every session a user has — called on password change
// so a leaked cookie can't outlive the password that (should have) protected it.
func (s Sessions) DeleteAllForUser(userID int64) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func lifetimeModifier(d time.Duration) string {
	return fmt.Sprintf("+%d hours", int(d.Hours())) // SQLite datetime modifier, e.g. "+720 hours"
}

// agoModifier is lifetimeModifier's backwards twin, for "older than d" checks:
// e.g. "-1 hours". Passing a negative duration to lifetimeModifier would give
// "+-1 hours", which SQLite rejects by returning NULL rather than erroring —
// so the comparison it feeds quietly evaluates to false forever.
func agoModifier(d time.Duration) string {
	return fmt.Sprintf("-%d hours", int(d.Hours()))
}

// ---- device tokens ----

// DeviceTokens persists the bearer credentials native clients carry (the
// Android app under mobile/), in their own table alongside Sessions.
//
// They are deliberately not sessions, in two ways:
//
//   - No expiry. A cookie session slides on use and dies at SessionMaxLifetime
//     regardless; a paired device lives until it is revoked from Settings.
//   - A password change does not revoke them. Sessions are swept by
//     DeleteAllForUser so a leaked cookie can't outlive the password that should
//     have protected it. Doing the same to devices would silently unpair every
//     phone on a routine rotation, with no signal on the device and no way to
//     tell that from a server outage. Revoking a device is its own explicit act.
//
// The credential itself is handled exactly as a session token is: 256 bits of
// randomness, sha256 at rest, the raw value returned once at pairing time.
type DeviceTokens struct{ DB *sql.DB }

// Device is one row of the Settings device list. It deliberately carries no
// token material.
type Device struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CreatedAt  string `json:"created_at"`
	LastSeenAt string `json:"last_seen_at"` // "" until first use
	// Scope is what the credential opens: ScopeApp (the whole API, the phone) or ScopeKOReader (/api/koreader/v1/ only).
	Scope string `json:"scope"`
	// Current is true on the one device whose own token made the request, so an app can tell which row is
	// itself. It is absent for a browser session, which is not a device.
	Current bool `json:"current,omitempty"`
}

// lastSeenInterval is how stale last_seen_at must be before a validation
// refreshes it. Writing on every request would turn each authenticated read
// into a write on the single SQLite writer (PLAN §8) — the same reason
// Sessions.Validate only slides its expiry past a threshold.
const lastSeenInterval = time.Hour

// What a device credential opens (ADR-0953). A token of one scope is not a credential for the other: the phone's opens
// the whole API, a KOReader's only /api/koreader/v1/.
const (
	ScopeApp      = "app"
	ScopeKOReader = "koreader"
)

// Create issues a phone's device token for userID and returns the raw token — the only
// time it exists outside the client.
func (d DeviceTokens) Create(userID int64, name string) (token string, err error) {
	return d.CreateScoped(userID, name, ScopeApp)
}

// CreateScoped is Create for a credential of the given scope.
func (d DeviceTokens) CreateScoped(userID int64, name, scope string) (token string, err error) {
	token, th, err := NewToken()
	if err != nil {
		return "", err
	}
	if scope == ScopeKOReader {
		// A reader's KOReaders and Readests each have a shelf named for them (ADR-0976), so two may not share a name.
		if name, err = d.uniqueName(userID, name, scope); err != nil {
			return "", err
		}
	}
	_, err = d.DB.Exec(
		`INSERT INTO device_tokens (token_hash, user_id, name, scope) VALUES (?, ?, ?, ?)`, th, userID, name, scope)
	if err != nil {
		return "", err
	}
	return token, nil
}

// uniqueName is name, or name with the first number from 2 that no other credential of this reader's and scope already
// wears ("Kobo", "Kobo 2"). Case is ignored, so "kobo" does not stand beside "Kobo". The result stays within the 64
// characters a name may have: the base is cut to make room for the number.
func (d DeviceTokens) uniqueName(userID int64, name, scope string) (string, error) {
	rows, err := d.DB.Query(`SELECT name FROM device_tokens WHERE user_id = ? AND scope = ?`, userID, scope)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	taken := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return "", err
		}
		taken[strings.ToLower(n)] = true
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if !taken[strings.ToLower(name)] {
		return name, nil
	}
	for i := 2; ; i++ {
		suffix := " " + strconv.Itoa(i)
		base := []rune(name)
		if len(base)+len(suffix) > 64 {
			base = base[:64-len(suffix)]
		}
		if cand := string(base) + suffix; !taken[strings.ToLower(cand)] {
			return cand, nil
		}
	}
}

// Validate resolves a phone's bearer token to (userID, username, isAdmin), refreshing
// last_seen_at at most once per lastSeenInterval. A token of another scope does not resolve.
func (d DeviceTokens) Validate(token string) (userID int64, username string, isAdmin bool, err error) {
	userID, username, isAdmin, _, err = d.ValidateScoped(token, ScopeApp)
	return
}

// ValidateScoped is Validate for a credential of the given scope; it also answers the device's row id.
func (d DeviceTokens) ValidateScoped(token, scope string) (userID int64, username string, isAdmin bool, deviceID int64, err error) {
	if token == "" {
		return 0, "", false, 0, ErrInvalidSession
	}
	th := HashToken(token)
	var stale bool // last_seen_at is due
	err = d.DB.QueryRow(`
		SELECT t.user_id, u.username, u.is_admin, t.id,
		       t.last_seen_at IS NULL OR t.last_seen_at < datetime('now', ?)
		FROM device_tokens t JOIN users u ON u.id = t.user_id
		WHERE t.token_hash = ? AND t.scope = ?`, agoModifier(lastSeenInterval), th, scope,
	).Scan(&userID, &username, &isAdmin, &deviceID, &stale)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, 0, ErrInvalidSession
	}
	if err != nil { // see Sessions.Validate: a failed read is not an unpaired phone
		return 0, "", false, 0, fmt.Errorf("read device token: %w", err)
	}
	// Written only when due: an UPDATE that matches no row still waits for
	// SQLite's write lock, which put every request behind a running job (#243).
	// The UPDATE keeps the same condition. Note the modifier is
	// built with agoModifier, not lifetimeModifier — the latter always emits a
	// leading '+', so a negative duration yields "+-1 hours", which SQLite
	// rejects, making datetime() NULL and the comparison silently never true.
	if stale {
		_, _ = d.DB.Exec(
			`UPDATE device_tokens SET last_seen_at = datetime('now')
			 WHERE token_hash = ?
			   AND (last_seen_at IS NULL OR last_seen_at < datetime('now', ?))`,
			th, agoModifier(lastSeenInterval))
	}
	return userID, username, isAdmin, deviceID, nil
}

// List returns userID's devices, newest first, without any token material.
func (d DeviceTokens) List(userID int64) ([]Device, error) {
	return d.ListMarking(userID, "")
}

// ListMarking is List with the device whose token hashes to currentHash marked Current. An empty hash marks
// none, which is what a browser session asks for.
func (d DeviceTokens) ListMarking(userID int64, currentHash string) ([]Device, error) {
	rows, err := d.DB.Query(`
		SELECT id, name, created_at, COALESCE(last_seen_at, ''), token_hash = ?, scope
		FROM device_tokens WHERE user_id = ?
		ORDER BY created_at DESC, id DESC`, currentHash, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	devices := []Device{}
	for rows.Next() {
		var dev Device
		if err := rows.Scan(&dev.ID, &dev.Name, &dev.CreatedAt, &dev.LastSeenAt, &dev.Current, &dev.Scope); err != nil {
			return nil, err
		}
		// An empty hash can never equal a stored one, but say so rather than lean on it.
		dev.Current = dev.Current && currentHash != ""
		devices = append(devices, dev)
	}
	return devices, rows.Err()
}

// Revoke removes one device. The user_id predicate is the authorization check,
// not a filter: without it, any signed-in user could revoke another's device by
// guessing an id.
func (d DeviceTokens) Revoke(userID, id int64) error {
	res, err := d.DB.Exec(`DELETE FROM device_tokens WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNoSuchDevice
	}
	return nil
}

// RevokeAllForUser unpairs every device — the "sign out all devices" button,
// and what a user reaches for if a phone is lost.
func (d DeviceTokens) RevokeAllForUser(userID int64) error {
	_, err := d.DB.Exec(`DELETE FROM device_tokens WHERE user_id = ?`, userID)
	return err
}

// ConstantTimeEqual is used for any future fixed-token comparisons.
func ConstantTimeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
