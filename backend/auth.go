package main

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const sessionCookieName = "prizma_session"

type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type createUserInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

const passwordRounds = 310000

func derivePasswordKey(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, passwordRounds, sha256.Size)
}

// Passwords are deliberately never stored in plain text: PBKDF2 with a unique
// random salt and 310k SHA-256 rounds per user.
func passwordHash(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash, err := derivePasswordKey(password, salt)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2-sha256$310000$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" || parts[1] != "310000" {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}
	actual, err := derivePasswordKey(password, salt)
	return err == nil && subtle.ConstantTimeCompare(actual, expected) == 1
}

func (s *memoryStore) createUser(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w) {
		return
	}
	var input createUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	username := strings.TrimSpace(strings.ToLower(input.Username))
	if !validUsername(username) {
		writeError(w, http.StatusUnprocessableEntity, invalidUsernameMessage)
		return
	}
	if err := validatePassword(input.Password); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if taken, err := s.usernameTaken(r.Context(), username, 0); err != nil {
		writeError(w, http.StatusInternalServerError, "Uporabniškega imena ni bilo mogoče preveriti.")
		return
	} else if taken {
		writeError(w, http.StatusConflict, "Uporabnik s tem imenom že obstaja.")
		return
	}
	hash, err := passwordHash(input.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gesla ni bilo mogoče zaščititi.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	userID, err := nextDatabaseID(ctx, s.database, "users")
	if err != nil {
		writeError(w, 500, "Uporabnika ni bilo mogoče ustvariti.")
		return
	}
	profile := starterProfile(username)
	profile.ID, profile.PasswordHash = userID, hash
	// A household usually shares these; everyone can change them in the profile.
	s.mu.RLock()
	profile.DefaultCurrency, profile.Language, profile.Timezone = s.profile.DefaultCurrency, s.profile.Language, s.profile.Timezone
	s.mu.RUnlock()
	tx, err := s.database.BeginTx(ctx, nil)
	if err != nil {
		writeError(w, 500, "Uporabnika ni bilo mogoče ustvariti.")
		return
	}
	fail := func() { _ = tx.Rollback(); writeError(w, 500, "Uporabnika ni bilo mogoče ustvariti.") }
	if _, err = tx.ExecContext(ctx, `INSERT INTO users (id,username,display_name,initials,default_currency,language,timezone,is_admin,password_hash) VALUES (?,?,?,?,?,?,?,FALSE,?)`, profile.ID, profile.Username, profile.DisplayName, profile.Initials, profile.DefaultCurrency, profile.Language, profile.Timezone, profile.PasswordHash); err != nil {
		fail()
		return
	}
	accountID, err := nextDatabaseID(ctx, s.database, "accounts")
	if err != nil {
		fail()
		return
	}
	for index, account := range starterAccounts(profile.Language) {
		if _, err = tx.ExecContext(ctx, `INSERT INTO accounts (id,user_id,name,type,currency,opening_balance,active,sort_order) VALUES (?,?,?,?,?,0,TRUE,?)`, accountID+int64(index), profile.ID, account.Name, account.Type, account.Currency, account.Order); err != nil {
			fail()
			return
		}
	}
	categoryID, err := nextDatabaseID(ctx, s.database, "categories")
	if err != nil {
		fail()
		return
	}
	for index, category := range starterCategories(profile.Language) {
		if _, err = tx.ExecContext(ctx, `INSERT INTO categories (id,user_id,name,type,color,active,sort_order,is_system) VALUES (?,?,?,?,?,?,?,?)`, categoryID+int64(index), profile.ID, category.Name, category.Type, category.Color, category.Active, category.Order, category.System); err != nil {
			fail()
			return
		}
	}
	if err = tx.Commit(); err != nil {
		writeError(w, 500, "Uporabnika ni bilo mogoče ustvariti.")
		return
	}
	// The new rows moved the next free IDs of the whole database, so the working
	// copy of the administrator has to be loaded again before its next change.
	s.mu.Lock()
	s.activeUserID = 0
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, profile)
}

func (s *memoryStore) ensureInitialAdminPassword(ctx context.Context) error {
	var id int64
	var hash string
	var isAdmin bool
	if err := s.database.QueryRowContext(ctx, `SELECT id, password_hash, is_admin FROM users WHERE username <> ? ORDER BY id LIMIT 1`, guestUsername).Scan(&id, &hash, &isAdmin); err != nil {
		return err
	}
	if hash != "" {
		// The original user is the owner of a migrated single-user database.
		// Older builds could already have set a password before is_admin existed.
		if !isAdmin {
			_, err := s.database.ExecContext(ctx, `UPDATE users SET is_admin=TRUE WHERE id=?`, id)
			return err
		}
		return nil
	}
	encoded, err := initialAdminPasswordHash()
	if err != nil {
		return err
	}
	_, err = s.database.ExecContext(ctx, `UPDATE users SET is_admin=TRUE, password_hash=? WHERE id=?`, encoded, id)
	return err
}

func ensureAuthenticationSchema(ctx context.Context, db *sql.DB) error {
	for _, column := range []struct{ name, definition string }{{"password_hash", "VARCHAR(255) NOT NULL DEFAULT ''"}, {"is_admin", "BOOLEAN NOT NULL DEFAULT FALSE"}, {"language", "VARCHAR(2) NOT NULL DEFAULT 'sl'"}, {"import_settings", "JSON NULL"}} {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND COLUMN_NAME = ?`, column.name).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			if _, err := db.ExecContext(ctx, "ALTER TABLE users ADD COLUMN "+column.name+" "+column.definition); err != nil {
				return err
			}
		}
	}
	return nil
}

func nextDatabaseID(ctx context.Context, db *sql.DB, table string) (int64, error) {
	// Table IDs are exposed by the API and are therefore not auto-incremented by
	// MySQL.  They must still be allocated globally: two users may both have an
	// otherwise independent transaction, category, asset or recurring rule.
	allowed := map[string]bool{
		"users":                  true,
		"accounts":               true,
		"categories":             true,
		"assets":                 true,
		"recurring_transactions": true,
		"transactions":           true,
		"debt_entries":           true,
		"fuel_prices":            true,
	}
	if !allowed[table] {
		return 0, fmt.Errorf("invalid table")
	}
	var id int64
	err := db.QueryRowContext(ctx, "SELECT COALESCE(MAX(id), 0) + 1 FROM "+table).Scan(&id)
	return id, err
}

const invalidUsernameMessage = "Uporabniško ime naj vsebuje 3–40 črk, številk, pik, vezajev ali podčrtajev."

func validUsername(value string) bool {
	if len(value) < 3 || len(value) > 40 {
		return false
	}
	for _, r := range value {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// usernameTaken ignores the user with the given ID, so a profile can keep its name.
func (s *memoryStore) usernameTaken(ctx context.Context, username string, exceptID int64) (bool, error) {
	var count int
	err := s.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE username=? AND id<>?`, username, exceptID).Scan(&count)
	return count > 0, err
}

func newSessionToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func sessionCookie(r *http.Request, value string, expires time.Time) *http.Cookie {
	return &http.Cookie{Name: sessionCookieName, Value: value, Path: "/", Expires: expires, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"}
}
