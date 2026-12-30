package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const shortcutKeyPrefix = "pzsk_"

var shortcutRequestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,100}$`)
var errInvalidShortcutKey = errors.New("invalid shortcut key")

type shortcutKey struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Prefix    string `json:"prefix"`
	CreatedAt string `json:"createdAt"`
	Key       string `json:"key,omitempty"` // Sent only in the creation response.
}

type shortcutTransactionInput struct {
	RequestID string  `json:"requestId"`
	Date      string  `json:"date"`
	Type      string  `json:"type"`
	Category  string  `json:"category"`
	Account   string  `json:"account"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Note      string  `json:"note"`
	Source    string  `json:"source"`
}

type shortcutTransactionResponse struct {
	Transaction  Transaction `json:"transaction"`
	RequestID    string      `json:"requestId"`
	SignedAmount Money       `json:"signedAmount"`
	Duplicate    bool        `json:"duplicate"`
}

func signedShortcutAmount(transaction Transaction) Money {
	if transaction.Type == "expense" {
		return -transaction.Amount
	}
	return transaction.Amount
}

func newShortcutRequestID() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func resolveShortcutAccount(accounts []Account, requested string) (string, bool) {
	for _, account := range accounts {
		if account.Active && (account.Type == "cash" || account.Type == "bank") && strings.EqualFold(account.Name, requested) {
			return account.Name, true
		}
	}
	return "", false
}

func newShortcutKey() (string, [32]byte, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", [32]byte{}, err
	}
	key := shortcutKeyPrefix + base64.RawURLEncoding.EncodeToString(secret)
	return key, sha256.Sum256([]byte(key)), nil
}

func validShortcutKey(key string) bool {
	if !strings.HasPrefix(key, shortcutKeyPrefix) {
		return false
	}
	secret, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(key, shortcutKeyPrefix))
	return err == nil && len(secret) == 32
}

func decodeShortcutJSON(w http.ResponseWriter, r *http.Request, value any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func (s *memoryStore) listShortcutKeys(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.sessionUserID(r)
	if !ok || s.database == nil {
		writeError(w, http.StatusUnauthorized, "Prijavi se za upravljanje ključev.")
		return
	}
	rows, err := s.database.QueryContext(r.Context(), `SELECT id,name,key_prefix,DATE_FORMAT(created_at,'%Y-%m-%dT%H:%i:%s') FROM shortcut_api_keys WHERE user_id=? ORDER BY id DESC`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ključev ni bilo mogoče naložiti.")
		return
	}
	defer rows.Close()
	keys := []shortcutKey{}
	for rows.Next() {
		var key shortcutKey
		if err := rows.Scan(&key.ID, &key.Name, &key.Prefix, &key.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "Ključev ni bilo mogoče naložiti.")
			return
		}
		keys = append(keys, key)
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "Ključev ni bilo mogoče naložiti.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, keys)
}

func (s *memoryStore) createShortcutKey(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.sessionUserID(r)
	if !ok || s.database == nil {
		writeError(w, http.StatusUnauthorized, "Prijavi se za upravljanje ključev.")
		return
	}
	if s.blockGuestWrite(w) {
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeShortcutJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 80 {
		writeError(w, http.StatusUnprocessableEntity, "Ime ključa mora vsebovati 1–80 znakov.")
		return
	}
	key, hash, err := newShortcutKey()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ključa ni bilo mogoče ustvariti.")
		return
	}
	prefix := key[:min(len(key), 12)]
	result, err := s.database.ExecContext(r.Context(), `INSERT INTO shortcut_api_keys (user_id,name,key_prefix,key_hash) VALUES (?,?,?,?)`, userID, name, prefix, hash[:])
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ključa ni bilo mogoče shraniti.")
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ključa ni bilo mogoče prebrati.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, shortcutKey{ID: id, Name: name, Prefix: prefix, CreatedAt: time.Now().UTC().Format("2006-01-02T15:04:05"), Key: key})
}

func (s *memoryStore) deleteShortcutKey(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.sessionUserID(r)
	if !ok || s.database == nil {
		writeError(w, http.StatusUnauthorized, "Prijavi se za upravljanje ključev.")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Neveljaven ID ključa.")
		return
	}
	result, err := s.database.ExecContext(r.Context(), `DELETE FROM shortcut_api_keys WHERE id=? AND user_id=?`, id, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ključa ni bilo mogoče preklicati.")
		return
	}
	count, err := result.RowsAffected()
	if err != nil || count == 0 {
		writeError(w, http.StatusNotFound, "Ključ ne obstaja.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (s *memoryStore) shortcutKeyUserID(r *http.Request) (int64, error) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || !validShortcutKey(parts[1]) || s.database == nil {
		return 0, errInvalidShortcutKey
	}
	hash := sha256.Sum256([]byte(parts[1]))
	var userID int64
	err := s.database.QueryRowContext(r.Context(), `SELECT user_id FROM shortcut_api_keys WHERE key_hash=?`, hash[:]).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errInvalidShortcutKey
	}
	return userID, err
}

func (s *memoryStore) shortcutTransaction(input shortcutTransactionInput) (Transaction, error) {
	requestID := strings.TrimSpace(input.RequestID)
	if requestID != "" && !shortcutRequestIDPattern.MatchString(requestID) {
		return Transaction{}, errors.New("requestId mora biti enoličen niz 1–100 črk, številk, pik, vezajev, podčrtajev ali dvopičij.")
	}
	if input.Type != "" && input.Type != "income" && input.Type != "expense" {
		return Transaction{}, errors.New("Bližnjica podpira samo prihodke in odhodke; type lahko izpustiš.")
	}
	if input.Currency != "" && input.Currency != "EUR" {
		return Transaction{}, errors.New("Bližnjica podpira samo EUR.")
	}
	if input.Source != "" && input.Source != "shortcut" {
		return Transaction{}, errors.New("Izvor mora biti shortcut.")
	}
	if input.Amount <= 0 || input.Amount >= 1e14 || math.Abs(input.Amount*100-math.Round(input.Amount*100)) > 1e-6 {
		return Transaction{}, errors.New("Znesek mora biti pozitiven in imeti največ dve decimalni mesti.")
	}
	category, account, note := strings.TrimSpace(input.Category), strings.TrimSpace(input.Account), strings.TrimSpace(input.Note)
	if len(category) > 150 || len(account) > 150 || len(note) > 5000 {
		return Transaction{}, errors.New("Kategorija, račun ali opomba je predolga.")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	transactionType := ""
	for _, existing := range s.categories {
		if existing.Name == category && existing.Active {
			transactionType = existing.Type
			break
		}
	}
	if transactionType != "income" && transactionType != "expense" {
		return Transaction{}, errors.New("Izberi aktivno kategorijo prihodkov ali odhodkov.")
	}
	if input.Type != "" && input.Type != transactionType {
		return Transaction{}, errors.New("Tip se ne ujema z izbrano kategorijo.")
	}
	account, accountFound := resolveShortcutAccount(s.accounts, account)
	if !accountFound {
		return Transaction{}, errors.New("Aktiven denarni ali bančni račun ne obstaja.")
	}
	date := strings.TrimSpace(input.Date)
	if date == "" {
		location, err := time.LoadLocation(s.profile.Timezone)
		if err != nil {
			location = time.UTC
		}
		date = time.Now().In(location).Format("2006-01-02")
	}
	if requestID == "" {
		var err error
		requestID, err = newShortcutRequestID()
		if err != nil {
			return Transaction{}, errors.New("ID-ja transakcije ni bilo mogoče ustvariti.")
		}
	}
	transaction := Transaction{ExternalID: "shortcut:" + requestID, Date: date, Type: transactionType, Category: category, Account: account, Amount: moneyFromFloat(input.Amount), Currency: "EUR", Note: note, Source: "shortcut"}
	if err := validateTransaction(transaction); err != nil {
		return Transaction{}, err
	}
	return transaction, nil
}

func sameShortcutTransaction(existing, requested Transaction, explicitDate bool) bool {
	return existing.Type == requested.Type && existing.Category == requested.Category && existing.Account == requested.Account && existing.Amount == requested.Amount && existing.Note == requested.Note && (!explicitDate || existing.Date == requested.Date)
}

func (s *memoryStore) createShortcutTransaction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	userID, err := s.shortcutKeyUserID(r)
	if errors.Is(err, errInvalidShortcutKey) {
		writeError(w, http.StatusUnauthorized, "Neveljaven API ključ.")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "API trenutno ni dosegljiv.")
		return
	}
	// The body is read before the lock, so a slow client cannot block the others.
	var input shortcutTransactionInput
	if err := decodeShortcutJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	s.databaseMu.Lock()
	defer s.databaseMu.Unlock()
	if err := s.activateMySQLUser(userID); err != nil {
		writeError(w, http.StatusInternalServerError, "Uporabniških podatkov ni bilo mogoče naložiti.")
		return
	}
	if s.blockGuestWrite(w) {
		return
	}
	transaction, err := s.shortcutTransaction(input)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.mu.Lock()
	for _, existing := range s.transactions {
		if existing.ExternalID == transaction.ExternalID && existing.Source == "shortcut" {
			s.mu.Unlock()
			if !sameShortcutTransaction(existing, transaction, input.Date != "") {
				writeError(w, http.StatusConflict, "requestId je že uporabljen za drugačen vnos.")
				return
			}
			writeJSON(w, http.StatusOK, shortcutTransactionResponse{Transaction: existing, RequestID: strings.TrimPrefix(existing.ExternalID, "shortcut:"), SignedAmount: signedShortcutAmount(existing), Duplicate: true})
			return
		}
	}
	transaction.ID = s.nextID
	s.nextID++
	now := time.Now().UTC().Format(time.RFC3339)
	transaction.CreatedAt, transaction.UpdatedAt = now, now
	s.transactions = append([]Transaction{transaction}, s.transactions...)
	s.recalculateBalancesLocked()
	s.mu.Unlock()
	if err := s.saveMySQL(); err != nil {
		fmt.Printf("save shortcut transaction of user %d: %v\n", userID, err)
		s.reloadUserAfterSaveFailure(userID)
		writeError(w, http.StatusInternalServerError, "Transakcije ni bilo mogoče shraniti.")
		return
	}
	writeJSON(w, http.StatusCreated, shortcutTransactionResponse{Transaction: transaction, RequestID: strings.TrimPrefix(transaction.ExternalID, "shortcut:"), SignedAmount: signedShortcutAmount(transaction), Duplicate: false})
}
