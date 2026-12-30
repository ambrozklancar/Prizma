package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func eur(value float64) Money { return moneyFromFloat(value) }

func call(t *testing.T, handler http.HandlerFunc, method, id, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, "/", strings.NewReader(body))
	request.SetPathValue("id", id)
	response := httptest.NewRecorder()
	handler(response, request)
	return response
}

func uploadPDF(t *testing.T, handler http.HandlerFunc, content string) *httptest.ResponseRecorder {
	t.Helper()
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	part, err := form.CreateFormFile("file", "statement.pdf")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte(content))
	_ = form.Close()
	request := httptest.NewRequest("POST", "/", body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	response := httptest.NewRecorder()
	handler(response, request)
	return response
}

func TestDeletedRecurringPlanIsUnlinked(t *testing.T) {
	store := newTestStore()
	store.recurring = []RecurringTransaction{{ID: 9, Name: "Telefon"}}
	store.transactions = []Transaction{{ID: 1, RecurringID: 9}, {ID: 2, RecurringID: 8}}
	if response := call(t, store.deleteRecurring, "DELETE", "9", ""); response.Code != http.StatusNoContent {
		t.Fatalf("unexpected status %d", response.Code)
	}
	if store.transactions[0].RecurringID != 0 || store.transactions[1].RecurringID != 8 {
		t.Fatalf("only links to the deleted plan must be cleared: %+v", store.transactions)
	}
}

func TestRecurringCatchesUpMissedMonths(t *testing.T) {
	plan := RecurringTransaction{ID: 1, Name: "Telefon", Type: "expense", Amount: eur(15), DayOfMonth: 31, Category: "Naročnine", Account: "OTP", Active: true, StartMonth: "2026-01", LastGeneratedMonth: "2025-12"}
	store := &memoryStore{nextID: 1, recurring: []RecurringTransaction{plan}}
	store.materializeRecurring(time.Date(2026, time.April, 5, 12, 0, 0, 0, time.UTC))
	dates := []string{}
	for _, item := range store.transactions {
		dates = append(dates, item.Date)
	}
	if strings.Join(dates, ",") != "2026-03-31,2026-02-28,2026-01-31" {
		t.Fatalf("unexpected generated dates: %v", dates)
	}
	if store.materializeRecurring(time.Date(2026, time.April, 6, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("nothing should be generated twice")
	}

	ended := plan
	ended.EndMonth = "2026-02"
	store = &memoryStore{nextID: 1, recurring: []RecurringTransaction{ended}}
	store.materializeRecurring(time.Date(2026, time.April, 5, 12, 0, 0, 0, time.UTC))
	if len(store.transactions) != 2 {
		t.Fatalf("the months before the end must be generated, got %d", len(store.transactions))
	}
}

func TestResumedRecurringPlanSkipsPausedMonths(t *testing.T) {
	store := newTestStore()
	store.recurring = []RecurringTransaction{{ID: 1, Name: "Telefon", Type: "expense", Amount: eur(15), DayOfMonth: 1, Category: "Naročnine", Account: "OTP", StartMonth: "2020-01", LastGeneratedMonth: "2020-03"}}
	body := `{"name":"Telefon","type":"expense","amount":15,"dayOfMonth":1,"category":"Naročnine","account":"OTP","active":true,"startMonth":"2020-01"}`
	if response := call(t, store.updateRecurring, "PUT", "1", body); response.Code != http.StatusOK {
		t.Fatalf("unexpected status %d: %s", response.Code, response.Body.String())
	}
	store.materializeRecurring(time.Now())
	if len(store.transactions) != 1 {
		t.Fatalf("expected only the current month, got %d", len(store.transactions))
	}
}

func TestCategoryRenameAndDeleteCoverSplitsAndPlans(t *testing.T) {
	store := newTestStore()
	store.transactions = []Transaction{{ID: 1, Type: "expense", Category: "Dom", Amount: eur(10), CategorySplits: []CategorySplit{{Category: "Avto", Amount: eur(10)}}}}
	store.recurring = []RecurringTransaction{{ID: 1, Category: "Avto"}}
	if response := call(t, store.updateCategory, "PUT", "2", `{"name":"Prevoz","type":"expense","color":"#f97316","active":true}`); response.Code != http.StatusOK {
		t.Fatalf("unexpected status %d", response.Code)
	}
	if store.transactions[0].CategorySplits[0].Category != "Prevoz" || store.recurring[0].Category != "Prevoz" {
		t.Fatalf("rename was not applied everywhere: %+v %+v", store.transactions, store.recurring)
	}
	if response := call(t, store.deleteCategory, "DELETE", "2", ""); response.Code != http.StatusConflict {
		t.Fatalf("a used category was deleted, status %d", response.Code)
	}
	store.transactions = nil
	if response := call(t, store.deleteCategory, "DELETE", "2", ""); response.Code != http.StatusConflict {
		t.Fatalf("a category used by a plan was deleted, status %d", response.Code)
	}
}

func TestReimbursementAccountCannotBeDeleted(t *testing.T) {
	store := newTestStore()
	store.transactions = []Transaction{{ID: 1, Type: "expense", Category: "Dom", Account: "OTP", Amount: eur(10), SharedExpense: true, ReimbursementAmount: eur(5), ReimbursementAccount: "Revolut"}}
	if response := call(t, store.deleteAccount, "DELETE", "3", ""); response.Code != http.StatusConflict {
		t.Fatalf("expected a conflict, got %d", response.Code)
	}
}

func TestTransactionReferencesAreValidated(t *testing.T) {
	store := newTestStore()
	for name, body := range map[string]string{
		"account":  `{"date":"2026-03-01","type":"expense","category":"Dom","account":"Neznan","amount":1}`,
		"category": `{"date":"2026-03-01","type":"expense","category":"Neznana","account":"OTP","amount":1}`,
		"type":     `{"date":"2026-03-01","type":"expense","category":"Prihodek","account":"OTP","amount":1}`,
	} {
		if response := call(t, store.createTransaction, "POST", "", body); response.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: expected 422, got %d", name, response.Code)
		}
	}
	// A record with a category that was hidden later must still be editable, and
	// an edit must not lose its links to the bank record and the plan.
	store.categories[2].Active = false
	store.transactions = []Transaction{{ID: 5, ExternalID: "otp:1", RecurringID: 7, Date: "2026-03-01", Type: "expense", Category: "Dom", Account: "OTP", Amount: eur(1), Currency: "EUR"}}
	response := call(t, store.updateTransaction, "PUT", "5", `{"date":"2026-03-01","type":"expense","category":"Dom","account":"OTP","amount":2}`)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	if got := store.transactions[0]; got.ExternalID != "otp:1" || got.RecurringID != 7 {
		t.Fatalf("links were lost: %+v", got)
	}
}
