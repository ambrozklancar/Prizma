package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type transactionImportDocument struct {
	SchemaVersion int           `json:"schemaVersion"`
	Month         string        `json:"month,omitempty"`
	Transactions  []Transaction `json:"transactions"`
}

type transactionImportIssue struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

type transactionImportResult struct {
	Total        int                      `json:"total"`
	Imported     int                      `json:"imported"`
	Skipped      int                      `json:"skipped"`
	Invalid      int                      `json:"invalid"`
	Issues       []transactionImportIssue `json:"issues"`
	Transactions []Transaction            `json:"transactions"`
}

func (s *memoryStore) importTransactions(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Datoteke ni bilo mogoče prebrati.")
		return
	}
	document, err := decodeTransactionImportDocument(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if document.SchemaVersion != 0 && document.SchemaVersion != 1 {
		writeError(w, http.StatusUnprocessableEntity, "Različica uvoznega formata ni podprta.")
		return
	}
	if len(document.Transactions) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "Uvozni dokument ne vsebuje transakcij.")
		return
	}

	result := transactionImportResult{Total: len(document.Transactions), Issues: []transactionImportIssue{}, Transactions: []Transaction{}}
	s.mu.Lock()
	defer s.mu.Unlock()

	knownExternal := make(map[string]struct{}, len(s.transactions)+len(document.Transactions))
	knownLegacyData := make(map[string]struct{}, len(s.transactions))
	knownData := make(map[string]struct{}, len(s.transactions)+len(document.Transactions))
	for _, transaction := range s.transactions {
		dataKey := transactionImportDataKey(transaction)
		knownData[dataKey] = struct{}{}
		if externalKey := transactionImportExternalKey(transaction); externalKey != "" {
			knownExternal[externalKey] = struct{}{}
		} else {
			knownLegacyData[dataKey] = struct{}{}
		}
	}
	before := append([]Transaction(nil), s.transactions...)
	beforeNextID := s.nextID
	now := time.Now().UTC().Format(time.RFC3339)

	for index, transaction := range document.Transactions {
		transaction.ID = 0
		transaction.CreatedAt = ""
		transaction.UpdatedAt = ""
		s.prepareImportedLocked(&transaction)
		if transaction.Currency == "" {
			transaction.Currency = "EUR"
		}
		transaction.Source = "import"
		if err := validateTransaction(transaction); err != nil {
			result.Invalid++
			result.Issues = append(result.Issues, transactionImportIssue{Row: index + 1, Message: err.Error()})
			continue
		}
		if err := s.validateImportReferencesLocked(transaction); err != nil {
			result.Invalid++
			result.Issues = append(result.Issues, transactionImportIssue{Row: index + 1, Message: err.Error()})
			continue
		}
		externalKey := transactionImportExternalKey(transaction)
		dataKey := transactionImportDataKey(transaction)
		duplicate := false
		if externalKey != "" {
			_, duplicate = knownExternal[externalKey]
			if !duplicate {
				_, duplicate = knownLegacyData[dataKey]
			}
		} else {
			_, duplicate = knownData[dataKey]
		}
		if duplicate {
			result.Skipped++
			continue
		}

		transaction.ID = s.nextID
		s.nextID++
		transaction.CreatedAt = now
		transaction.UpdatedAt = now
		s.transactions = append([]Transaction{transaction}, s.transactions...)
		result.Transactions = append(result.Transactions, transaction)
		result.Imported++
		knownData[dataKey] = struct{}{}
		if externalKey != "" {
			knownExternal[externalKey] = struct{}{}
		} else {
			knownLegacyData[dataKey] = struct{}{}
		}
	}

	if result.Imported > 0 {
		s.recalculateBalancesLocked()
		if err := s.persistTransactionsLocked(); err != nil {
			s.transactions = before
			s.nextID = beforeNextID
			s.recalculateBalancesLocked()
			writeError(w, http.StatusInternalServerError, "Uvoza ni bilo mogoče shraniti v lokalno datoteko.")
			return
		}
	}

	writeJSON(w, http.StatusOK, result)
}

func decodeTransactionImportDocument(body []byte) (transactionImportDocument, error) {
	var document transactionImportDocument
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return document, errors.New("Datoteka je prazna.")
	}

	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal(body, &document.Transactions); err == nil {
			document.SchemaVersion = 1
			return document, nil
		}
	} else {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(body, &object); err == nil {
			if _, isDocument := object["transactions"]; isDocument {
				if err := json.Unmarshal(body, &document); err == nil {
					return document, nil
				}
			} else {
				var transaction Transaction
				if err := json.Unmarshal(body, &transaction); err == nil {
					document.SchemaVersion = 1
					document.Transactions = []Transaction{transaction}
					return document, nil
				}
			}
		}
	}

	document.SchemaVersion = 1
	for index, line := range strings.Split(trimmed, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var transaction Transaction
		if err := json.Unmarshal([]byte(line), &transaction); err != nil {
			return transactionImportDocument{}, fmt.Errorf("Vrstica %d v JSONL datoteki ni veljavna.", index+1)
		}
		document.Transactions = append(document.Transactions, transaction)
	}
	if len(document.Transactions) == 0 {
		return transactionImportDocument{}, errors.New("Datoteka ne vsebuje veljavnega JSON-a ali JSONL zapisov.")
	}
	return document, nil
}

// validateImportReferencesLocked also rejects foreign currencies: balances are
// plain sums without conversion, so a USD row would silently count as EUR.
func (s *memoryStore) validateImportReferencesLocked(transaction Transaction) error {
	if currency := strings.ToUpper(transaction.Currency); currency != "" && currency != "EUR" && currency != s.profile.DefaultCurrency {
		return fmt.Errorf("Valuta %s ni podprta, ker se zneski ne preračunavajo. Vnesi znesek v EUR.", currency)
	}
	return s.validateReferencesLocked(transaction, nil)
}

// validateReferencesLocked prevents records that point to a missing account or
// category. References already used by the previous version of an edited record
// stay valid, so a transaction with a hidden category can still be corrected.
func (s *memoryStore) validateReferencesLocked(item Transaction, previous *Transaction) error {
	known := map[string]bool{"": true}
	knownCategories := map[string]bool{}
	remember := func(record Transaction) {
		knownCategories[record.Category] = true
		for _, split := range record.CategorySplits {
			knownCategories[split.Category] = true
		}
		for _, name := range []string{record.Account, record.FromAccount, record.ToAccount, record.ReimbursementAccount} {
			known[name] = true
		}
	}
	if previous != nil {
		remember(*previous)
	}
	for _, category := range s.categories {
		if category.Active && category.Type == item.Type {
			knownCategories[category.Name] = true
		}
	}
	for _, account := range s.accounts {
		if account.Active {
			known[account.Name] = true
		}
	}
	categories := []string{item.Category}
	for _, split := range item.CategorySplits {
		categories = append(categories, split.Category)
	}
	for _, name := range categories {
		if !knownCategories[name] {
			return fmt.Errorf("Kategorija »%s« ne obstaja, ni aktivna ali ni prave vrste.", name)
		}
	}
	for _, name := range []string{item.Account, item.FromAccount, item.ToAccount, item.ReimbursementAccount} {
		if !known[name] {
			return fmt.Errorf("Račun »%s« ne obstaja ali ni aktiven.", name)
		}
	}
	return nil
}

func transactionImportExternalKey(transaction Transaction) string {
	if id := strings.TrimSpace(transaction.ExternalID); id != "" {
		return "external:" + strings.ToLower(id)
	}
	return ""
}

func transactionImportDataKey(transaction Transaction) string {
	return fmt.Sprintf("data:%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%.8f|%.8f|%s|%s|%s",
		transaction.Date,
		transaction.Type,
		transaction.Amount,
		strings.ToLower(strings.TrimSpace(transaction.Category)),
		strings.ToLower(strings.TrimSpace(transaction.Account)),
		strings.ToLower(strings.TrimSpace(transaction.FromAccount)),
		strings.ToLower(strings.TrimSpace(transaction.ToAccount)),
		strings.ToLower(strings.TrimSpace(transaction.InvestmentSource)),
		strings.ToLower(strings.TrimSpace(transaction.Asset)),
		strings.ToLower(strings.TrimSpace(transaction.AssetISIN)),
		strings.ToLower(strings.TrimSpace(transaction.AssetClass)),
		transaction.Quantity,
		transaction.UnitPrice,
		transaction.Fee,
		strings.ToLower(strings.TrimSpace(transaction.Currency)),
		strings.ToLower(strings.TrimSpace(transaction.Note)),
	)
}
