package main

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestMySQLAdminResetsForgottenPassword(t *testing.T) {
	store, dsn := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	maja := decode[userListItem](t, admin.expect(201, "POST", "/api/users", fmt.Sprintf(`{"username":"maja","password":%q}`, testUserPassword)))
	user := signIn(t, store, "maja", testUserPassword)
	path := fmt.Sprintf("/api/users/%d/password", maja.ID)

	guesser := &testClient{t: t, handler: store.handler()}
	for range maxFailuresPerClient {
		guesser.expect(401, "POST", "/api/auth/login", `{"username":"maja","password":"pozabljeno"}`)
	}
	user.expect(403, "PUT", path, `{"password":"novo-geslo-123"}`)
	admin.expect(422, "PUT", path, `{"password":"kratko"}`)
	admin.expect(404, "PUT", "/api/users/1/password", `{"password":"novo-geslo-123"}`)
	admin.expect(204, "PUT", path, `{"password":"novo-geslo-123"}`)
	user.expect(401, "GET", "/api/transactions", "")
	guesser.expect(401, "POST", "/api/auth/login", fmt.Sprintf(`{"username":"maja","password":%q}`, testUserPassword))
	signIn(t, store, "maja", "novo-geslo-123")
	admin.expect(200, "GET", "/api/users", "")

	if err := resetPasswordCommand(dsn, []string{testAdminUsername}); err != nil {
		t.Fatal(err)
	}
	admin.expect(401, "GET", "/api/users", "")
	guesser.expect(401, "POST", "/api/auth/login", fmt.Sprintf(`{"username":%q,"password":%q}`, testAdminUsername, testAdminPassword))
	for _, arguments := range [][]string{nil, {"nihče"}, {guestUsername}} {
		if resetPasswordCommand(dsn, arguments) == nil {
			t.Fatalf("%v was accepted", arguments)
		}
	}
}

func TestMySQLNewUserGetsLanguageOfAdmin(t *testing.T) {
	store, _ := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	admin.expect(http.StatusOK, "PUT", "/api/profile", `{"username":"skrbnik","displayName":"Admin","initials":"AD","defaultCurrency":"EUR","language":"en","timezone":"Europe/Ljubljana"}`)
	admin.expect(201, "POST", "/api/users", fmt.Sprintf(`{"username":"maja","password":%q}`, testUserPassword))
	user := signIn(t, store, "maja", testUserPassword)
	if profile := decode[UserProfile](t, user.expect(200, "GET", "/api/profile", "")); profile.Language != "en" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	user.expect(201, "POST", "/api/transactions", `{"date":"2026-03-01","type":"expense","category":"Groceries","account":"Bank account","amount":2}`)
}

func TestInitialAdminSettings(t *testing.T) {
	for _, item := range []struct {
		username, password, want string
		valid                    bool
	}{
		{"", "dovolj-dolgo", "admin", true},
		{" Miha ", "dovolj-dolgo", "miha", true},
		{guestUsername, "dovolj-dolgo", "", false},
		{"š", "dovolj-dolgo", "", false},
		{"miha", "kratko", "", false},
		{"miha", "CHANGE-ME-your-initial-login-password", "", false},
	} {
		t.Setenv("INITIAL_ADMIN_USERNAME", item.username)
		t.Setenv("INITIAL_ADMIN_PASSWORD", item.password)
		username, _, err := initialAdmin()
		if (err == nil) != item.valid || username != "" && item.valid && username != item.want || err != nil && !errors.Is(err, errSetup) {
			t.Fatalf("%q/%q: got %q, %v", item.username, item.password, username, err)
		}
	}
}
