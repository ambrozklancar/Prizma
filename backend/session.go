package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	sessionLifetime   = 30 * 24 * time.Hour
	minPasswordLength = 10
	maxPasswordLength = 200
)

// unknownUserHash makes a login with an unknown name take as long as one with a
// wrong password, so the response time does not reveal which names exist.
const unknownUserHash = "pbkdf2-sha256$310000$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

// guestEnabled tells whether the public read-only demo profile is available.
func guestEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("GUEST_ENABLED"))) {
	case "0", "false", "no", "off":
		return false
	}
	return true
}

func (s *memoryStore) authOptions(w http.ResponseWriter, _ *http.Request) {
	language, _ := defaultLanguage()
	writeJSON(w, http.StatusOK, map[string]any{"login": s.database != nil, "guest": s.database != nil && guestEnabled(), "language": language})
}

func (s *memoryStore) login(w http.ResponseWriter, r *http.Request) {
	if s.database == nil {
		writeError(w, http.StatusServiceUnavailable, "Prijava zahteva MySQL podatkovno bazo.")
		return
	}
	var input loginInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	username := strings.TrimSpace(strings.ToLower(input.Username))
	if username == "" || input.Password == "" {
		writeError(w, http.StatusUnprocessableEntity, "Vnesi uporabniško ime in geslo.")
		return
	}
	if len(username) > 100 || len(input.Password) > maxPasswordLength || (isGuestUsername(username) && !guestEnabled()) {
		writeError(w, http.StatusUnauthorized, "Napačno uporabniško ime ali geslo.")
		return
	}
	ip := clientIP(r)
	if wait := s.logins.begin(username, ip, time.Now()); wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf("Preveč neuspešnih prijav. Poskusi znova čez %d min.", int(math.Ceil(wait.Minutes()))))
		return
	}
	var profile UserProfile
	err := s.database.QueryRowContext(r.Context(), `SELECT id, username, display_name, initials, default_currency, language, timezone, is_admin, password_hash FROM users WHERE username=?`, username).Scan(&profile.ID, &profile.Username, &profile.DisplayName, &profile.Initials, &profile.DefaultCurrency, &profile.Language, &profile.Timezone, &profile.IsAdmin, &profile.PasswordHash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.logins.succeed(username, ip) // Not a guess, the database is unavailable.
		fmt.Printf("login: %v\n", err)
		writeError(w, http.StatusServiceUnavailable, "Prijava trenutno ni mogoča. Poskusi znova.")
		return
	}
	encoded := profile.PasswordHash
	if err != nil || encoded == "" {
		encoded = unknownUserHash
	}
	if !verifyPassword(input.Password, encoded) || err != nil {
		writeError(w, http.StatusUnauthorized, "Napačno uporabniško ime ali geslo.")
		return
	}
	s.logins.succeed(username, ip)
	expires := time.Now().Add(sessionLifetime)
	token, err := s.startSession(r.Context(), profile.ID, expires)
	if err != nil {
		fmt.Printf("start session: %v\n", err)
		writeError(w, http.StatusInternalServerError, "Seje ni bilo mogoče ustvariti.")
		return
	}
	http.SetCookie(w, sessionCookie(r, token, expires))
	writeJSON(w, http.StatusOK, profile)
}

func sessionHash(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

// startSession stores only the hash of the token: a database backup therefore
// contains nothing that could be used to sign in.
func (s *memoryStore) startSession(ctx context.Context, userID int64, expires time.Time) (string, error) {
	token, err := newSessionToken()
	if err != nil {
		return "", err
	}
	if _, err := s.database.ExecContext(ctx, `DELETE FROM user_sessions WHERE expires_at <= UTC_TIMESTAMP()`); err != nil {
		return "", err
	}
	_, err = s.database.ExecContext(ctx, `INSERT INTO user_sessions (token_hash,user_id,created_at,expires_at) VALUES (?,?,UTC_TIMESTAMP(),?)`, sessionHash(token), userID, expires.UTC())
	return token, err
}

func (s *memoryStore) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" && s.database != nil {
		if _, err := s.database.ExecContext(r.Context(), `DELETE FROM user_sessions WHERE token_hash=?`, sessionHash(cookie.Value)); err != nil {
			fmt.Printf("logout: %v\n", err)
			writeError(w, http.StatusServiceUnavailable, "Odjava ni uspela. Poskusi znova.")
			return
		}
	}
	http.SetCookie(w, sessionCookie(r, "", time.Unix(0, 0)))
	w.WriteHeader(http.StatusNoContent)
}

// userIDFromSession returns 0 for a missing or expired session. An error means
// that the session could not be checked, which must not sign the user out.
func (s *memoryStore) userIDFromSession(r *http.Request) (int64, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" || s.database == nil {
		return 0, nil
	}
	var userID int64
	err = s.database.QueryRowContext(r.Context(), `SELECT user_id FROM user_sessions WHERE token_hash=? AND expires_at > UTC_TIMESTAMP()`, sessionHash(cookie.Value)).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return userID, err
}

func (s *memoryStore) sessionUserID(r *http.Request) (int64, bool) {
	userID, err := s.userIDFromSession(r)
	return userID, err == nil && userID != 0
}

func validatePassword(password string) error {
	if len([]rune(password)) < minPasswordLength || len(password) > maxPasswordLength {
		return fmt.Errorf("Geslo mora imeti od %d do %d znakov.", minPasswordLength, maxPasswordLength)
	}
	return nil
}

// changePassword also ends all other sessions of the user.
func (s *memoryStore) changePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.sessionUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Prijavi se za spremembo gesla.")
		return
	}
	var input struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	if err := validatePassword(input.NewPassword); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.mu.RLock()
	username := s.profile.Username
	s.mu.RUnlock()
	// A stolen session must not be able to guess the current password either.
	ip := clientIP(r)
	if wait := s.logins.begin(username, ip, time.Now()); wait > 0 {
		writeError(w, http.StatusTooManyRequests, "Preveč neuspešnih poskusov. Poskusi znova pozneje.")
		return
	}
	var current string
	if err := s.database.QueryRowContext(r.Context(), `SELECT password_hash FROM users WHERE id=?`, userID).Scan(&current); err != nil {
		writeError(w, http.StatusInternalServerError, "Gesla ni bilo mogoče preveriti.")
		return
	}
	if len(input.CurrentPassword) > maxPasswordLength || !verifyPassword(input.CurrentPassword, current) {
		writeError(w, http.StatusUnprocessableEntity, "Trenutno geslo ni pravilno.")
		return
	}
	s.logins.succeed(username, ip)
	encoded, err := passwordHash(input.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gesla ni bilo mogoče zaščititi.")
		return
	}
	expires := time.Now().Add(sessionLifetime)
	token, err := s.replacePassword(r.Context(), userID, encoded, expires)
	if err != nil {
		fmt.Printf("change password of user %d: %v\n", userID, err)
		writeError(w, http.StatusInternalServerError, "Gesla ni bilo mogoče spremeniti.")
		return
	}
	http.SetCookie(w, sessionCookie(r, token, expires))
	w.WriteHeader(http.StatusNoContent)
}

func (s *memoryStore) replacePassword(ctx context.Context, userID int64, encoded string, expires time.Time) (string, error) {
	token, err := newSessionToken()
	if err != nil {
		return "", err
	}
	tx, err := s.database.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash=? WHERE id=?`, encoded, userID); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE user_id=?`, userID); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_sessions (token_hash,user_id,created_at,expires_at) VALUES (?,?,UTC_TIMESTAMP(),?)`, sessionHash(token), userID, expires.UTC()); err != nil {
		return "", err
	}
	return token, tx.Commit()
}

// requireAdmin also refuses local file mode, where there are no users to manage.
func (s *memoryStore) requireAdmin(w http.ResponseWriter) bool {
	if s.database == nil {
		writeError(w, http.StatusServiceUnavailable, "Uporabniki zahtevajo MySQL podatkovno bazo.")
		return false
	}
	s.mu.RLock()
	admin := s.profile.IsAdmin
	s.mu.RUnlock()
	if !admin {
		writeError(w, http.StatusForbidden, "Samo skrbnik lahko ureja uporabnike.")
	}
	return admin
}

type userListItem struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	IsAdmin     bool   `json:"isAdmin"`
}

func (s *memoryStore) listUsers(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w) {
		return
	}
	rows, err := s.database.QueryContext(r.Context(), `SELECT id,username,display_name,is_admin FROM users WHERE username<>? ORDER BY id`, guestUsername)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Uporabnikov ni bilo mogoče naložiti.")
		return
	}
	defer rows.Close()
	items := []userListItem{}
	for rows.Next() {
		var item userListItem
		if err := rows.Scan(&item.ID, &item.Username, &item.DisplayName, &item.IsAdmin); err != nil {
			writeError(w, http.StatusInternalServerError, "Uporabnikov ni bilo mogoče naložiti.")
			return
		}
		items = append(items, item)
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "Uporabnikov ni bilo mogoče naložiti.")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// deleteUser removes the user with all their records; the foreign keys cascade.
// Archived bank documents on the disk are left alone.
func (s *memoryStore) deleteUser(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Neveljaven ID uporabnika.")
		return
	}
	result, err := s.database.ExecContext(r.Context(), `DELETE FROM users WHERE id=? AND is_admin=FALSE`, id)
	if err != nil {
		fmt.Printf("delete user %d: %v\n", id, err)
		writeError(w, http.StatusInternalServerError, "Uporabnika ni bilo mogoče izbrisati.")
		return
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		writeError(w, http.StatusNotFound, "Uporabnik ne obstaja ali je skrbnik, ki ga ni mogoče izbrisati.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
