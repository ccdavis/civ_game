// Package store keeps players, their sign-ins and their saved games in one SQLite file.
//
// A game belongs to an account, and an account is an email address: whoever can read mail sent to
// the address can sign in and see its games. Sign-in links and session cookies are kept only as
// hashes, so the file alone does not let anyone in.
package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // the driver, in pure Go, so that the game remains a single file
)

const (
	LinkLife    = 15 * time.Minute    // how long a sign-in link may be used
	SessionLife = 30 * 24 * time.Hour // how long a browser stays signed in

	linksPerEmail  = 5  // in an hour, and twice that in a day
	linksPerSender = 10 // in an hour, whatever the addresses asked for
	linksPerDay    = 60 // in all; the mail service's allowance is shared with other sites
	linksForNew    = 40 // of those, to addresses without an account, so that a flood of them cannot keep players out

	// MaxGames is the most games one account may keep.
	MaxGames = 500

	maxBytes = 1 << 30 // no new games are kept once the file is this large, so that the disk never fills

	localUserID = "local"
)

var (
	// ErrNotFound means there is no such thing, or that it belongs to someone else.
	ErrNotFound = errors.New("not found")
	// ErrTooMany means that a limit has been reached.
	ErrTooMany = errors.New("too many")
	// ErrFull means that there is no room for another game.
	ErrFull = errors.New("the store is full")
)

// User is a player's account.
type User struct {
	ID        string
	Email     string // empty for the one local player of a game that needs no sign-in
	RulerName string // the name last ruled under, offered again for the next game
}

// Game is one saved game.
type Game struct {
	ID        string
	RulerName string
	Realm     string
	Year      int
	MaxYears  int // 0 once the player has chosen to rule on without end
	Over      bool
	Outcome   string // how the chronicle judged the reign, once it is over
	Created   time.Time
	Updated   time.Time
	// Phase, World and Summary are the saved state: the screen the player was at, the world, and the
	// year-end chronicle if the player has not yet turned its last page. The last two are JSON.
	// ListGames fills in none of them.
	Phase   string
	World   []byte
	Summary []byte
}

// Store is the database.
type Store struct {
	db   *sql.DB
	now  func() time.Time
	most int64 // bytes
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	email TEXT UNIQUE NOT NULL,
	ruler_name TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sign_in_links (
	token_hash TEXT PRIMARY KEY,
	email TEXT NOT NULL,
	sender_hash TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	used INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS games (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	ruler_name TEXT NOT NULL,
	realm TEXT NOT NULL,
	year INTEGER NOT NULL,
	max_years INTEGER NOT NULL,
	over INTEGER NOT NULL,
	outcome TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	phase TEXT NOT NULL,
	world BLOB NOT NULL,
	summary BLOB
);
CREATE INDEX IF NOT EXISTS games_by_user ON games(user_id, updated_at DESC);
CREATE TABLE IF NOT EXISTS save_files (
	content_hash TEXT PRIMARY KEY,
	game_id TEXT NOT NULL
);`

// Open opens the database file, making it if need be.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	opts := url.Values{"_txlock": {"immediate"}, "_pragma": {
		"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(NORMAL)", "foreign_keys(ON)",
	}}
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: abs, RawQuery: opts.Encode()}).String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite writes one at a time in any case
	s := &Store{db: db, now: time.Now, most: maxBytes}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	return s, nil
}

// Close closes the database file.
func (s *Store) Close() error { return s.db.Close() }

func hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// NewID returns a name for a game that nobody could guess.
func NewID() string { return strings.ToLower(rand.Text()) }

// ---------- Accounts and signing in ----------

// CleanEmail puts an address in the one form accounts are kept under; false if it is not an address.
func CleanEmail(raw string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(raw))
	name, domain, ok := strings.Cut(email, "@")
	if !ok || name == "" || len(email) > 254 || strings.ContainsAny(email, " \t\r\n<>,;\"") ||
		strings.Contains(domain, "@") || !strings.Contains(strings.Trim(domain, "."), ".") || strings.Trim(domain, ".") != domain {
		return "", false
	}
	return email, true
}

// LocalUser returns the account of the one player of a game that needs no sign-in.
func (s *Store) LocalUser() (User, error) {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO users (id, email, created_at) VALUES (?, '', ?)`, localUserID, s.now().Unix())
	if err != nil {
		return User{}, err
	}
	return scanUser(s.db.QueryRow(`SELECT id, email, ruler_name FROM users WHERE id = ?`, localUserID))
}

func scanUser(row *sql.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.RulerName)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

// CreateLink makes a sign-in token for a cleaned email address, or ErrTooMany when too many have been
// asked for. sender is whatever identifies the asker, such as a network address.
func (s *Store) CreateLink(email, sender string) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	now := s.now()
	day, hour := now.Add(-24*time.Hour).Unix(), now.Add(-time.Hour).Unix()
	if _, err := tx.Exec(`DELETE FROM sign_in_links WHERE created_at <= ?`, day); err != nil {
		return "", err
	}
	senderHash := hash(sender)
	var byEmail, byEmailToday, bySender, all, known, unknown int
	err = tx.QueryRow(`SELECT
		(SELECT COUNT(*) FROM sign_in_links WHERE email = ? AND created_at > ?),
		(SELECT COUNT(*) FROM sign_in_links WHERE sender_hash = ? AND created_at > ?),
		(SELECT COUNT(*) FROM sign_in_links WHERE email = ?),
		(SELECT COUNT(*) FROM sign_in_links),
		(SELECT COUNT(*) FROM users WHERE email = ?),
		(SELECT COUNT(*) FROM sign_in_links WHERE email NOT IN (SELECT email FROM users))`,
		email, hour, senderHash, hour, email, email).Scan(&byEmail, &bySender, &byEmailToday, &all, &known, &unknown)
	if err != nil {
		return "", err
	}
	if byEmail >= linksPerEmail || byEmailToday >= 2*linksPerEmail || bySender >= linksPerSender ||
		all >= linksPerDay || (known == 0 && unknown >= linksForNew) {
		return "", ErrTooMany
	}
	token := rand.Text()
	if _, err := tx.Exec(`INSERT INTO sign_in_links (token_hash, email, sender_hash, created_at) VALUES (?, ?, ?, ?)`,
		hash(token), email, senderHash, now.Unix()); err != nil {
		return "", err
	}
	return token, tx.Commit()
}

const liveLink = `SELECT email FROM sign_in_links WHERE token_hash = ? AND used = 0 AND created_at > ?`

// LinkEmail says whom a sign-in token is for, without using it up.
func (s *Store) LinkEmail(token string) (string, error) {
	var email string
	err := s.db.QueryRow(liveLink, hash(token), s.now().Add(-LinkLife).Unix()).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return email, err
}

// SignIn uses up a sign-in token and returns a session token for the account, which is made if new.
func (s *Store) SignIn(token string) (session string, u User, err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", User{}, err
	}
	defer tx.Rollback()
	now := s.now()
	var email string
	err = tx.QueryRow(liveLink, hash(token), now.Add(-LinkLife).Unix()).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", User{}, ErrNotFound
	}
	if err != nil {
		return "", User{}, err
	}
	if _, err = tx.Exec(`UPDATE sign_in_links SET used = 1 WHERE token_hash = ?`, hash(token)); err != nil {
		return "", User{}, err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO users (id, email, created_at) VALUES (?, ?, ?)`, NewID(), email, now.Unix()); err != nil {
		return "", User{}, err
	}
	if u, err = scanUser(tx.QueryRow(`SELECT id, email, ruler_name FROM users WHERE email = ?`, email)); err != nil {
		return "", User{}, err
	}
	if _, err = tx.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		return "", User{}, err
	}
	session = rand.Text()
	if _, err = tx.Exec(`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		hash(session), u.ID, now.Add(SessionLife).Unix()); err != nil {
		return "", User{}, err
	}
	return session, u, tx.Commit()
}

// SessionUser returns the account a session token belongs to.
func (s *Store) SessionUser(session string) (User, error) {
	return scanUser(s.db.QueryRow(`SELECT u.id, u.email, u.ruler_name FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`, hash(session), s.now().Unix()))
}

// SignOut ends a session.
func (s *Store) SignOut(session string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hash(session))
	return err
}

// SetRulerName remembers the name a player last ruled under.
func (s *Store) SetRulerName(userID, name string) error {
	_, err := s.db.Exec(`UPDATE users SET ruler_name = ? WHERE id = ?`, name, userID)
	return err
}

// ---------- Games ----------

// CreateGame keeps a new game for a player, or returns ErrTooMany or ErrFull.
func (s *Store) CreateGame(userID string, g Game) error {
	var size int64
	if err := s.db.QueryRow(`SELECT page_count * page_size FROM pragma_page_count(), pragma_page_size()`).Scan(&size); err != nil {
		return err
	}
	if size >= s.most {
		return ErrFull
	}
	when := g.Updated
	if when.IsZero() {
		when = s.now()
	}
	res, err := s.db.Exec(`INSERT INTO games
		(id, user_id, ruler_name, realm, year, max_years, over, outcome, created_at, updated_at, phase, world, summary)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ? WHERE (SELECT COUNT(*) FROM games WHERE user_id = ?) < ?`,
		g.ID, userID, g.RulerName, g.Realm, g.Year, g.MaxYears, g.Over, g.Outcome, when.Unix(), when.Unix(), g.Phase, g.World, g.Summary,
		userID, MaxGames)
	return oneRow(res, err, ErrTooMany)
}

// SaveGame records how a player's game now stands.
func (s *Store) SaveGame(userID string, g Game) error {
	res, err := s.db.Exec(`UPDATE games SET year = ?, max_years = ?, over = ?, outcome = ?, updated_at = ?, phase = ?, world = ?, summary = ?
		WHERE id = ? AND user_id = ?`,
		g.Year, g.MaxYears, g.Over, g.Outcome, s.now().Unix(), g.Phase, g.World, g.Summary, g.ID, userID)
	return oneRow(res, err, ErrNotFound)
}

func oneRow(res sql.Result, err, otherwise error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n != 1 {
		err = otherwise
	}
	return err
}

const gameColumns = `id, ruler_name, realm, year, max_years, over, outcome, created_at, updated_at`

func scanGame(scan func(...any) error, more ...any) (Game, error) {
	var g Game
	var created, updated int64
	err := scan(append([]any{&g.ID, &g.RulerName, &g.Realm, &g.Year, &g.MaxYears, &g.Over, &g.Outcome, &created, &updated}, more...)...)
	g.Created, g.Updated = time.Unix(created, 0), time.Unix(updated, 0)
	return g, err
}

// LoadGame returns one of a player's games with its saved state. Another player's game is ErrNotFound.
func (s *Store) LoadGame(userID, id string) (Game, error) {
	var phase string
	var world, summary []byte
	g, err := scanGame(s.db.QueryRow(`SELECT `+gameColumns+`, phase, world, summary FROM games WHERE id = ? AND user_id = ?`, id, userID).Scan, &phase, &world, &summary)
	if errors.Is(err, sql.ErrNoRows) {
		return Game{}, ErrNotFound
	}
	g.Phase, g.World, g.Summary = phase, world, summary
	return g, err
}

// ListGames returns a player's games, the last played first, without their saved state.
func (s *Store) ListGames(userID string) ([]Game, error) {
	rows, err := s.db.Query(`SELECT `+gameColumns+` FROM games WHERE user_id = ? ORDER BY updated_at DESC, rowid DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	games := []Game{}
	for rows.Next() {
		g, err := scanGame(rows.Scan)
		if err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}

// ---------- Save files, shared with the terminal game ----------

// FileGame returns the game a save file with this content became, or came from.
func (s *Store) FileGame(content []byte) (string, error) {
	var id string
	err := s.db.QueryRow(`SELECT game_id FROM save_files WHERE content_hash = ?`, hash(string(content))).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// NoteFile remembers that a save file with this content is already among the games.
func (s *Store) NoteFile(content []byte, gameID string) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO save_files (content_hash, game_id) VALUES (?, ?)`, hash(string(content)), gameID)
	return err
}
