package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Where the original of an imported document is kept.
const (
	storageServer = "server" // BANK_ARCHIVE_ROOT
	storageNone   = "none"
)

// ImportSettings tells the bank import which of the user's accounts it books on.
// The account is stored by ID; zero means "not chosen", and then the account is
// recognised by its name. Only the administrator can change the settings.
type ImportSettings struct {
	StatementAccount int64  `json:"statementAccountId,omitempty"`
	Storage          string `json:"storage,omitempty"`
}

// importSettingsView is the API form. A missing account is 0, never left out.
type importSettingsView struct {
	StatementAccount int64  `json:"statementAccountId"`
	Storage          string `json:"storage"`
}

// databaseValue is NULL until the user changes something.
func (settings ImportSettings) databaseValue() any {
	if settings == (ImportSettings{}) {
		return nil
	}
	encoded, _ := json.Marshal(settings)
	return string(encoded)
}

// importSettingsLocked returns the settings that apply now: the chosen account
// while it exists, otherwise the one recognised by name. Without either the
// import asks for it, because a guess would book on the wrong account.
func (s *memoryStore) importSettingsLocked() ImportSettings {
	settings := s.profile.ImportSettings
	matching := func(matches func(Account) bool) int64 {
		for _, account := range s.accounts {
			if account.Active && account.Type != "investment" && matches(account) {
				return account.ID
			}
		}
		return 0
	}
	chosen := settings.StatementAccount
	settings.StatementAccount = matching(func(account Account) bool { return account.ID == chosen })
	if settings.StatementAccount == 0 {
		settings.StatementAccount = matching(func(account Account) bool { return strings.EqualFold(account.Name, "OTP") })
	}
	if settings.StatementAccount == 0 {
		settings.StatementAccount = matching(func(account Account) bool { return strings.Contains(strings.ToLower(account.Name), "otp") })
	}
	// The archive on the server is one folder that its owner can read, so only the
	// administrator's documents are stored there.
	if !s.profile.IsAdmin {
		settings.Storage = storageNone
	} else if settings.Storage != storageNone {
		settings.Storage = storageServer
	}
	return settings
}

func (s *memoryStore) accountNameLocked(id int64) string {
	for _, account := range s.accounts {
		if account.ID == id {
			return account.Name
		}
	}
	return ""
}

func (s *memoryStore) importSettingsViewLocked() importSettingsView {
	settings := s.importSettingsLocked()
	return importSettingsView{StatementAccount: settings.StatementAccount, Storage: settings.Storage}
}

func (s *memoryStore) getImportSettings(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.importSettingsViewLocked())
}

func (s *memoryStore) updateImportSettings(w http.ResponseWriter, r *http.Request) {
	if !s.mayImportBankDocuments(w) {
		return
	}
	var input ImportSettings
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	usable := func(id int64) bool {
		for _, account := range s.accounts {
			if account.ID == id {
				return account.Active && account.Type != "investment"
			}
		}
		return id == 0
	}
	switch {
	case !usable(input.StatementAccount):
		writeError(w, http.StatusUnprocessableEntity, "Izbrani račun ne obstaja ali ni prave vrste.")
	case input.Storage != "" && input.Storage != storageServer && input.Storage != storageNone:
		writeError(w, http.StatusUnprocessableEntity, "Način shranjevanja ni veljaven.")
	default:
		s.profile.ImportSettings = input
		writeJSON(w, http.StatusOK, s.importSettingsViewLocked())
	}
}
