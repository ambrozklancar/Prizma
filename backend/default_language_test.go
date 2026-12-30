package main

import (
	"errors"
	"testing"
)

func TestDefaultLanguageComesFromEnv(t *testing.T) {
	for value, want := range map[string]string{"": "sl", "SLO": "sl", " slo ": "sl", "ENG": "en", "eng": "en", "en": "en"} {
		t.Setenv("DEFAULT_LANGUAGE", value)
		got, err := defaultLanguage()
		if err != nil || got != want {
			t.Fatalf("%q: got %q, %v", value, got, err)
		}
	}
	t.Setenv("DEFAULT_LANGUAGE", "GER")
	if _, err := defaultLanguage(); !errors.Is(err, errSetup) {
		t.Fatalf("a wrong value was accepted: %v", err)
	}
	t.Setenv("DEFAULT_LANGUAGE", "ENG")
	if store := newMemoryStore(); store.profile.Language != "en" || store.accounts[0].Name != "Cash" || store.categories[0].Name != "Income" {
		t.Fatalf("the first user did not start in English: %+v", store.profile)
	}
}

func TestMySQLUsesDefaultLanguageOnlyForNewUsers(t *testing.T) {
	t.Setenv("DEFAULT_LANGUAGE", "ENG")
	store, dsn := openTestStore(t)
	check := func(store *memoryStore, admin, guest string) {
		t.Helper()
		client := signIn(t, store, testAdminUsername, testAdminPassword)
		if got := decode[UserProfile](t, client.expect(200, "GET", "/api/profile", "")).Language; got != admin {
			t.Fatalf("administrator: got %q, want %q", got, admin)
		}
		if got := decode[UserProfile](t, signIn(t, store, guestUsername, guestUsername).expect(200, "GET", "/api/profile", "")).Language; got != guest {
			t.Fatalf("guest: got %q, want %q", got, guest)
		}
		if got := decode[map[string]any](t, client.expect(200, "GET", "/api/auth/options", ""))["language"]; got != guest {
			t.Fatalf("sign-in page: got %v, want %q", got, guest)
		}
	}
	check(store, "en", "en")
	t.Setenv("DEFAULT_LANGUAGE", "SLO")
	check(startStore(t, dsn), "en", "sl")
}
