package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestImportSettingsRecogniseTheStatementAccount(t *testing.T) {
	store := newTestStore()
	settings := store.importSettingsLocked()
	if name := store.accountNameLocked(settings.StatementAccount); name != "OTP" || settings.Storage != storageServer {
		t.Fatalf("unexpected defaults: %q %+v", name, settings)
	}
	store.accounts = []Account{
		{ID: 11, Name: "NLB", Type: "bank", Currency: "EUR", Active: true},
		{ID: 12, Name: "Skupni račun", Type: "bank", Currency: "EUR", Active: true},
	}
	if settings := store.importSettingsLocked(); settings.StatementAccount != 0 {
		t.Fatalf("an unknown account must be asked for, not guessed: %+v", settings)
	}
	if response := call(t, store.updateImportSettings, "PUT", "", `{"statementAccountId":12}`); response.Code != http.StatusOK {
		t.Fatalf("settings were refused: %s", response.Body.String())
	}
	if settings := store.importSettingsLocked(); settings.StatementAccount != 12 {
		t.Fatalf("the chosen account must be used: %+v", settings)
	}
	store.accounts[1].Active = false
	if settings := store.importSettingsLocked(); settings.StatementAccount != 0 {
		t.Fatalf("a removed account must not be used: %+v", settings)
	}
}

func TestImportSettingsAreValidated(t *testing.T) {
	store := newTestStore()
	for body, status := range map[string]int{
		`{"statementAccountId":999}`:                http.StatusUnprocessableEntity,
		`{"statementAccountId":5}`:                  http.StatusUnprocessableEntity,
		`{"storage":"elsewhere"}`:                   http.StatusUnprocessableEntity,
		`{"storage":"none","statementAccountId":3}`: http.StatusOK,
	} {
		if response := call(t, store.updateImportSettings, "PUT", "", body); response.Code != status {
			t.Fatalf("%s: expected %d, got %d", body, status, response.Code)
		}
	}
	var view importSettingsView
	if err := json.Unmarshal(call(t, store.getImportSettings, "GET", "", "").Body.Bytes(), &view); err != nil || view.Storage != storageNone || view.StatementAccount != 3 {
		t.Fatalf("unexpected settings: %+v %v", view, err)
	}
	store.profile.ImportSettings.Storage = "folder" // no longer offered
	if settings := store.importSettingsLocked(); settings.Storage != storageServer {
		t.Fatalf("an unknown storage must fall back to the default: %+v", settings)
	}
}

func TestBankImportsAreOnlyForTheAdministrator(t *testing.T) {
	store := newTestStore()
	store.profile.IsAdmin = false
	for name, code := range map[string]int{
		"otp-pdf":  uploadPDF(t, store.importOTPPDF, "%PDF").Code,
		"settings": call(t, store.updateImportSettings, "PUT", "", `{"statementAccountId":3}`).Code,
	} {
		if code != http.StatusForbidden {
			t.Fatalf("%s: expected 403, got %d", name, code)
		}
	}
	if len(store.transactions) != 0 || store.profile.ImportSettings != (ImportSettings{}) {
		t.Fatal("a refused request must not change anything")
	}
	if settings := store.importSettingsLocked(); settings.Storage != storageNone {
		t.Fatalf("other users have no archive on the server: %+v", settings)
	}
}

func TestImportSettingsSurviveRestartAndProfileChange(t *testing.T) {
	store, dsn := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	admin.expect(http.StatusOK, "PUT", "/api/import-settings", `{"statementAccountId":3,"storage":"none"}`)
	admin.expect(http.StatusOK, "PUT", "/api/profile", `{"username":"skrbnik","displayName":"Novo ime","initials":"NI"}`)
	again := signIn(t, startStore(t, dsn), testAdminUsername, testAdminPassword)
	var view importSettingsView
	if err := json.Unmarshal(again.expect(http.StatusOK, "GET", "/api/import-settings", ""), &view); err != nil {
		t.Fatal(err)
	}
	if view.StatementAccount != 3 || view.Storage != storageNone {
		t.Fatalf("settings were lost: %+v", view)
	}
}
