package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// setPassword also ends all sessions of the user.
func setPassword(ctx context.Context, db *sql.DB, userID int64, password string) error {
	encoded, err := passwordHash(password)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash=? WHERE id=?`, encoded, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE user_id=?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// resetUserPassword lets the administrator help a user who forgot the password.
// The administrator's own password needs the current one or the server command.
func (s *memoryStore) resetUserPassword(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Neveljaven ID uporabnika.")
		return
	}
	var input struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	if err := validatePassword(input.Password); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	var username string
	err = s.database.QueryRowContext(r.Context(), `SELECT username FROM users WHERE id=? AND is_admin=FALSE AND username<>?`, id, guestUsername).Scan(&username)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Uporabnik ne obstaja ali je skrbnik, ki geslo zamenja v svojem profilu.")
		return
	}
	if err == nil {
		err = setPassword(r.Context(), s.database, id, input.Password)
	}
	if err != nil {
		fmt.Printf("reset password of user %d: %v\n", id, err)
		writeError(w, http.StatusInternalServerError, "Gesla ni bilo mogoče spremeniti.")
		return
	}
	s.logins.forget(username)
	w.WriteHeader(http.StatusNoContent)
}

// resetPasswordCommand is the way back in for an administrator:
//
//	docker compose exec backend /prizma-api reset-password <username>
//
// It prints a random password, so none ends up in the shell history.
func resetPasswordCommand(dsn string, arguments []string) error {
	if dsn == "" {
		return errors.New("DATABASE_DSN ni nastavljen")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if len(arguments) == 1 {
		username := strings.ToLower(strings.TrimSpace(arguments[0]))
		var id int64
		err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE username=? AND username<>?`, username, guestUsername).Scan(&id)
		if err == nil {
			password, err := newSessionToken()
			if err != nil {
				return err
			}
			password = password[:16]
			if err := setPassword(ctx, db, id, password); err != nil {
				return err
			}
			fmt.Printf("Novo geslo za %s: %s\nPo prijavi ga zamenjaj v Profilu.\n", username, password)
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	names, err := usernames(ctx, db)
	if err != nil {
		return err
	}
	return fmt.Errorf("uporaba: reset-password <uporabniško ime>\nUporabniki: %s", strings.Join(names, ", "))
}

func usernames(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT username FROM users WHERE username<>? ORDER BY id`, guestUsername)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// runCommand returns false when the program should start as a server.
func runCommand(arguments []string) bool {
	if len(arguments) == 0 {
		return false
	}
	err := fmt.Errorf("neznan ukaz %q", arguments[0])
	if arguments[0] == "reset-password" {
		err = resetPasswordCommand(strings.TrimSpace(os.Getenv("DATABASE_DSN")), arguments[1:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return true
}
