package main

import (
	"crypto/sha256"
	"strings"
	"testing"
)

func TestShortcutKeysAreRandomAndHashed(t *testing.T) {
	first, firstHash, err := newShortcutKey()
	if err != nil {
		t.Fatal(err)
	}
	second, secondHash, err := newShortcutKey()
	if err != nil {
		t.Fatal(err)
	}
	if !validShortcutKey(first) || !validShortcutKey(second) || first == second || firstHash == secondHash {
		t.Fatal("expected two distinct valid shortcut keys")
	}
	if firstHash != sha256.Sum256([]byte(first)) || validShortcutKey("pzsk_invalid") || validShortcutKey("not-a-key") {
		t.Fatal("shortcut key hashing or validation failed")
	}
}

func TestShortcutTransactionsAreLimitedToIncomeAndExpense(t *testing.T) {
	store := newTestStore()
	store.categories = append(store.categories, Category{Name: "Trgovina", Type: "expense", Active: true})
	valid := shortcutTransactionInput{RequestID: "iphone:payment-1", Date: "2026-10-26", Type: "expense", Category: "Živila", Account: "Gotovina", Amount: 12.50}
	created, err := store.shortcutTransaction(valid)
	if err != nil {
		t.Fatal(err)
	}
	if created.Source != "shortcut" || created.ExternalID != "shortcut:iphone:payment-1" || created.Currency != "EUR" {
		t.Fatalf("unexpected normalized transaction: %+v", created)
	}
	minimal := shortcutTransactionInput{Category: "Trgovina", Account: "OTP", Amount: 12.50}
	expense, err := store.shortcutTransaction(minimal)
	if err != nil || expense.Type != "expense" || signedShortcutAmount(expense) != -eur(12.50) || transactionImpact(expense, "OTP") != -eur(12.50) {
		t.Fatalf("expected category-driven expense with negative effect, got %+v: %v", expense, err)
	}
	minimal.Category = "Prihodek"
	income, err := store.shortcutTransaction(minimal)
	if err != nil || income.Type != "income" || signedShortcutAmount(income) != eur(12.50) || transactionImpact(income, "OTP") != eur(12.50) {
		t.Fatalf("expected category-driven income with positive effect, got %+v: %v", income, err)
	}
	withoutID := valid
	withoutID.RequestID = ""
	first, err := store.shortcutTransaction(withoutID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.shortcutTransaction(withoutID)
	if err != nil || first.ExternalID == second.ExternalID || !strings.HasPrefix(first.ExternalID, "shortcut:") {
		t.Fatalf("expected distinct backend-generated request IDs, got %q and %q: %v", first.ExternalID, second.ExternalID, err)
	}
	withoutID.Account = "REVOLUT"
	created, err = store.shortcutTransaction(withoutID)
	if err != nil || created.Account != "Revolut" {
		t.Fatalf("expected case-insensitive account match, got %+v: %v", created, err)
	}

	cases := []struct {
		name   string
		change func(*shortcutTransactionInput)
	}{
		{"transfer", func(x *shortcutTransactionInput) { x.Type = "transfer" }},
		{"investment", func(x *shortcutTransactionInput) { x.Type = "investment" }},
		{"wrong category type", func(x *shortcutTransactionInput) { x.Category = "Prihodek" }},
		{"unknown account", func(x *shortcutTransactionInput) { x.Account = "Other user's account" }},
		{"investment account", func(x *shortcutTransactionInput) { x.Account = "Portfolio" }},
		{"bad request id", func(x *shortcutTransactionInput) { x.RequestID = "with spaces" }},
		{"fractional cents", func(x *shortcutTransactionInput) { x.Amount = 12.345 }},
		{"non-EUR currency", func(x *shortcutTransactionInput) { x.Currency = "USD" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := valid
			tc.change(&input)
			if _, err := store.shortcutTransaction(input); err == nil {
				t.Fatal("expected rejected shortcut transaction")
			}
		})
	}

	valid.Date = ""
	store.profile.Timezone = "Europe/Ljubljana"
	created, err = store.shortcutTransaction(valid)
	if err != nil || len(created.Date) != 10 || !strings.HasPrefix(created.Date, "20") {
		t.Fatalf("expected default date in profile timezone, got %+v, %v", created, err)
	}
}

func TestShortcutReplayRejectsChangedDetails(t *testing.T) {
	existing := Transaction{Date: "2026-10-26", Type: "expense", Category: "Živila", Account: "Gotovina", Amount: eur(12.50), Note: "Nakup"}
	if !sameShortcutTransaction(existing, existing, true) {
		t.Fatal("identical replay should be accepted")
	}
	changed := existing
	changed.Amount = eur(14)
	if sameShortcutTransaction(existing, changed, true) {
		t.Fatal("same request ID with a changed amount must conflict")
	}
	changed = existing
	changed.Date = "2026-10-27"
	if sameShortcutTransaction(existing, changed, true) || !sameShortcutTransaction(existing, changed, false) {
		t.Fatal("date must only be compared when the request supplied one")
	}
}
