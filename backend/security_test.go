package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMoneyIsExact(t *testing.T) {
	for text, want := range map[string]Money{
		"0": 0, "12.5": 1250, "-0.05": -5, "1.005": 101, "-1.005": -101, "0.004": 0,
		"99999999999999.99": 9999999999999999, "1e2": 10000, "+3": 300,
	} {
		if got, err := parseMoney(text); err != nil || got != want {
			t.Fatalf("%s: got %d, %v", text, got, err)
		}
	}
	for _, text := range []string{"", "abc", "1,5", "1/3", "0x10", "1e400", "1e999999999", "100000000000000", "NaN", "Inf", "--1", "1_000"} {
		if got, err := parseMoney(text); err == nil {
			t.Fatalf("%q was read as %s", text, got)
		}
	}
	sum := Money(0)
	for range 1000 {
		sum += eur(0.10)
	}
	encoded, err := json.Marshal(sum)
	if err != nil || string(encoded) != "100.00" {
		t.Fatalf("unexpected JSON %s, %v", encoded, err)
	}
	var decoded struct{ Amount Money }
	if err := json.Unmarshal([]byte(`{"Amount":"12"}`), &decoded); err == nil {
		t.Fatal("text must not be accepted as an amount")
	}
}

// The hash was made by the previous implementation, so existing users can still
// sign in after the update.
func TestPasswordHashesOfTheOldVersionStayValid(t *testing.T) {
	const encoded = "pbkdf2-sha256$310000$IKQKAHiUMQ5n6AVViYN20w$j0S5dx80PzlhMGWROfjfCG4I5dDvnXSeQ83AO4+uRsM"
	if !verifyPassword("stara-koda-geslo", encoded) {
		t.Fatal("an existing password no longer works")
	}
	if verifyPassword("stara-koda-gesl", encoded) || verifyPassword("", unknownUserHash) || verifyPassword("x", "") {
		t.Fatal("a wrong password was accepted")
	}
}

func TestLoginLimiter(t *testing.T) {
	limiter, now := newLoginLimiter(), time.Now()
	for range maxFailuresPerClient {
		if limiter.begin("ana", "1.1.1.1", now) != 0 {
			t.Fatal("limited too early")
		}
	}
	if limiter.begin("ana", "1.1.1.1", now) == 0 {
		t.Fatal("the client limit does not work")
	}
	if limiter.begin("ana", "2.2.2.2", now) != 0 {
		t.Fatal("a stranger locked the owner out")
	}
	if limiter.begin("ana", "1.1.1.1", now.Add(loginWindow+time.Second)) != 0 {
		t.Fatal("the limit does not end")
	}
	for index := range maxFailuresPerIP {
		limiter.begin(string(rune('a'+index)), "3.3.3.3", now)
	}
	if limiter.begin("nov", "3.3.3.3", now) == 0 {
		t.Fatal("the address limit does not work")
	}
	for range 100 {
		if limiter.begin("bor", "4.4.4.4", now) != 0 {
			t.Fatal("successful logins must not count")
		}
		limiter.succeed("bor", "4.4.4.4")
	}
}

func TestClientIPTrustsOnlyThePrivateProxy(t *testing.T) {
	request := httptest.NewRequest("POST", "/", nil)
	request.Header.Set("X-Real-IP", "9.9.9.9")
	request.RemoteAddr = "8.8.8.8:1234"
	if got := clientIP(request); got != "8.8.8.8" {
		t.Fatalf("a public client forged its address: %s", got)
	}
	request.RemoteAddr = "172.18.0.5:1234"
	if got := clientIP(request); got != "9.9.9.9" {
		t.Fatalf("the address from the proxy was ignored: %s", got)
	}
}
