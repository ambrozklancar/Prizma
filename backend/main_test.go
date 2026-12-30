package main

import (
	"encoding/json"
	"math"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseFuelPriceCSV(t *testing.T) {
	input := "\xef\xbb\xbf" + `"Datum veljavnosti ","Maloprodajna cena NMB 95 (evro/liter)","Maloprodajna cena dizel goriva (evro/liter)"
"od 8. 9. do 14. 9. 2026","1.674","1.939"
"od 30. 12. 2025 do 12. 1. 2026","1,381","1,407"
"od 20. 12. do 3. 1. 2023","1.242","1.467"
"kmalu","1.5","1.6"
" 15. 12. 2026","1.523","1.669"`

	items, err := parseFuelPriceCSV(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 {
		t.Fatalf("expected 4 prices, got %d", len(items))
	}
	if items[0].Date != "2026-09-08" || items[1].Date != "2025-12-30" || items[2].Date != "2022-12-20" || items[3].Date != "2026-12-15" {
		t.Fatalf("unexpected parsed dates: %+v", items)
	}
	if math.Abs(items[1].Petrol95-1.381) > 0.0001 || math.Abs(items[1].Diesel-1.407) > 0.0001 {
		t.Fatalf("unexpected parsed prices: %+v", items[1])
	}
	if items[0].Source != "gov.si" {
		t.Fatalf("expected official source, got %q", items[0].Source)
	}
}

func TestOTPCandidatesOnlyImportsAgreedTransactions(t *testing.T) {
	text := `15.09.2026 15.09.2026 1000000001 SI56999900000000001 1.500,00 1.700,00 AVGUST Nakazilo plač na OSR
16.09.2026 16.09.2026 1000000002 SI56999900000000002 0,42 199,58 EB - PROVIZIJA ZA PLAČILO UPN
30.09.2026 30.09.2026 1000000003 SI56999900000000002 0,80 198,78 MESEČNI STROŠKI VODENJA
RAČUNA
30.09.2026 30.09.2026 1000000004 SI56999900000000002 2,10 196,68 VODENJE EB
30.09.2026 30.09.2026 1000000004 SI56999900000000002 18,40 178,28 DRUG STROŠEK`
	items := otpCandidates(text, "OTP")
	if len(items) != 4 {
		t.Fatalf("expected 3 eligible OTP transactions, got %+v", items)
	}
	if items[0].Type != "income" || items[0].Category != "Prihodek" || items[0].Note != "Plača" || items[0].Date != "2026-09-15" || items[0].Amount != eur(1500) {
		t.Fatalf("unexpected salary: %+v", items[0])
	}
	if items[1].Type != "expense" || items[1].Category != "Bančne storitve" || items[1].Note != "Provizija za plačilo" || items[1].Amount != eur(0.42) {
		t.Fatalf("unexpected payment fee: %+v", items[1])
	}
	if items[2].Note != "Vodenje računa" || items[2].ExternalID != "otp:1000000003" || items[2].Amount != eur(0.80) {
		t.Fatalf("unexpected account fee: %+v", items[2])
	}
	if items[3].Note != "Vodenje EB" || items[3].ExternalID != "otp:1000000004" || items[3].Amount != eur(2.10) {
		t.Fatalf("unexpected eb account fee: %+v", items[3])
	}
}

func TestRepeatedStatementImportAddsNothing(t *testing.T) {
	store := newTestStore()
	items := otpCandidates("15.09.2026 15.09.2026 1000000001 SI56999900000000001 1.500,00 1.700,00 AVGUST Nakazilo plač na OSR", "OTP")
	if result := store.importCandidatesLocked(items); result.Imported != 1 || result.Invalid != 0 {
		t.Fatalf("unexpected import: %+v", result)
	}
	if result := store.importCandidatesLocked(items); result.Imported != 0 || result.Skipped != 1 || len(store.transactions) != 1 {
		t.Fatalf("a repeated import must not add anything: %+v", result)
	}
}

func TestDashboardUsesRequestedPeriod(t *testing.T) {
	store := newTestStore()
	store.transactions = []Transaction{{ID: 1, Date: "2026-05-19", Type: "income", Category: "Prihodek", Account: "OTP", Note: "Plača", Amount: eur(1000), Currency: "EUR", Source: "test"}}

	t.Run("future year without entries is empty", func(t *testing.T) {
		request := httptest.NewRequest("GET", "/api/dashboard?range=year&period=2027", nil)
		response := httptest.NewRecorder()
		store.dashboard(response, request)

		var dashboard Dashboard
		if err := json.NewDecoder(response.Body).Decode(&dashboard); err != nil {
			t.Fatal(err)
		}
		if dashboard.Income != 0 || dashboard.Expenses != 0 || dashboard.Investments != 0 || len(dashboard.Monthly) != 0 {
			t.Fatalf("expected empty 2027 overview, got %+v", dashboard)
		}
	})

	t.Run("historical month is calculated from transactions", func(t *testing.T) {
		request := httptest.NewRequest("GET", "/api/dashboard?range=month&period=2026-05", nil)
		response := httptest.NewRecorder()
		store.dashboard(response, request)

		var dashboard Dashboard
		if err := json.NewDecoder(response.Body).Decode(&dashboard); err != nil {
			t.Fatal(err)
		}
		if dashboard.Period != "Maj 2026" || dashboard.Income == 0 || len(dashboard.Monthly) == 0 {
			t.Fatalf("expected populated May 2026 overview, got %+v", dashboard)
		}
	})
}

func TestReconcileAccount(t *testing.T) {
	store := newTestStore()
	request := httptest.NewRequest("PUT", "/api/accounts/2/reconcile", strings.NewReader(`{"balance":500,"date":"2027-01-01"}`))
	request.SetPathValue("id", "2")
	response := httptest.NewRecorder()
	store.reconcileAccount(response, request)

	if response.Code != 200 {
		t.Fatalf("expected status 200, got %d", response.Code)
	}
	var account Account
	if err := json.NewDecoder(response.Body).Decode(&account); err != nil {
		t.Fatal(err)
	}
	if account.OpeningBalance != eur(500) || account.Balance != eur(500) || account.TrackingFrom != "2027-01-01" {
		t.Fatalf("unexpected reconciled account: %+v", account)
	}
}

func TestAccountBalanceOnlyUsesTransactionsAfterReconciliation(t *testing.T) {
	store := &memoryStore{
		accounts: []Account{{ID: 1, Name: "OTP", OpeningBalance: eur(1000), TrackingFrom: "2027-01-01"}},
		transactions: []Transaction{
			{ID: 1, Date: "2025-06-01", Type: "expense", Account: "OTP", Amount: eur(900)},
			{ID: 2, Date: "2027-01-02", Type: "expense", Account: "OTP", Amount: eur(100)},
			{ID: 3, Date: "2027-01-03", Type: "income", Account: "OTP", Amount: eur(50)},
		},
	}

	store.recalculateBalancesLocked()
	if got := store.accounts[0].Balance; got != eur(950) {
		t.Fatalf("expected balance 950, got %s", got)
	}

	store.transactions[0].Amount = eur(5000)
	store.recalculateBalancesLocked()
	if got := store.accounts[0].Balance; got != eur(950) {
		t.Fatalf("editing a pre-reconciliation transaction changed balance to %s", got)
	}
}

func TestBalanceRecalculationMatchesPerAccountTransactionOrder(t *testing.T) {
	store := &memoryStore{
		accounts: []Account{
			{Name: "Cash", OpeningBalance: eur(200)},
			{Name: "Bank", OpeningBalance: eur(1000), TrackingFrom: "2026-01-01"},
			{Name: "Portfolio", OpeningBalance: eur(50)},
			{Name: "Bank", OpeningBalance: eur(10), TrackingFrom: "2026-02-01"},
		},
		transactions: []Transaction{
			{Date: "2025-12-31", Type: "income", Account: "Bank", Amount: eur(100)},
			{Date: "2026-01-05", Type: "income", Account: "Bank", Amount: eur(42.25)},
			{Date: "2026-01-10", Type: "expense", Account: "Cash", Amount: eur(5.50)},
			{Date: "2026-02-03", Type: "transfer", FromAccount: "Bank", ToAccount: "Cash", Amount: eur(20)},
			{Date: "2026-02-04", Type: "investment", FromAccount: "Bank", ToAccount: "Portfolio", Amount: eur(30), Fee: eur(1.25)},
			{Date: "2026-02-05", Type: "transfer", FromAccount: "Bank", ToAccount: "Bank", Amount: eur(2)},
		},
	}
	want := make([]Money, len(store.accounts))
	for i, account := range store.accounts {
		want[i] = account.OpeningBalance
		for _, transaction := range store.transactions {
			if account.TrackingFrom == "" || transaction.Date >= account.TrackingFrom {
				want[i] += transactionImpact(transaction, account.Name)
			}
		}
	}
	store.recalculateBalancesLocked()
	for i, account := range store.accounts {
		if account.Balance != want[i] {
			t.Fatalf("account %d (%s): got %s, want %s", i, account.Name, account.Balance, want[i])
		}
	}
}

func TestCategoryLifecycleAndRenameCascade(t *testing.T) {
	store := newTestStore()

	createRequest := httptest.NewRequest("POST", "/api/categories", strings.NewReader(`{"name":"Šport","type":"expense","color":"#f97316","active":true,"order":20}`))
	createResponse := httptest.NewRecorder()
	store.createCategory(createResponse, createRequest)
	if createResponse.Code != 201 {
		t.Fatalf("expected create status 201, got %d: %s", createResponse.Code, createResponse.Body.String())
	}
	var created Category
	if err := json.NewDecoder(createResponse.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	updateRequest := httptest.NewRequest("PUT", "/api/categories/2", strings.NewReader(`{"name":"Prevoz","type":"expense","color":"#f97316","active":true,"order":2}`))
	updateRequest.SetPathValue("id", "2")
	updateResponse := httptest.NewRecorder()
	store.updateCategory(updateResponse, updateRequest)
	if updateResponse.Code != 200 {
		t.Fatalf("expected update status 200, got %d: %s", updateResponse.Code, updateResponse.Body.String())
	}
	for _, transaction := range store.transactions {
		if transaction.Category == "Avto" {
			t.Fatal("expected renamed category to cascade to transactions")
		}
	}

	deleteRequest := httptest.NewRequest("DELETE", "/api/categories/20", nil)
	deleteRequest.SetPathValue("id", strconv.FormatInt(created.ID, 10))
	deleteResponse := httptest.NewRecorder()
	store.deleteCategory(deleteResponse, deleteRequest)
	if deleteResponse.Code != 204 {
		t.Fatalf("expected delete status 204, got %d: %s", deleteResponse.Code, deleteResponse.Body.String())
	}
}

func TestRecurringTransactionMaterializesOnceAndClampsDay(t *testing.T) {
	store := &memoryStore{
		nextID:    1,
		recurring: []RecurringTransaction{{ID: 1, Name: "Telefon", Type: "expense", Amount: eur(15), DayOfMonth: 31, Category: "Naročnine", Account: "OTP", Active: true, StartMonth: "2026-01"}},
	}
	date := time.Date(2026, time.February, 28, 12, 0, 0, 0, time.UTC)
	store.materializeRecurring(date)
	store.materializeRecurring(date)

	if len(store.transactions) != 1 {
		t.Fatalf("expected one generated transaction, got %d", len(store.transactions))
	}
	if got := store.transactions[0]; got.Date != "2026-02-28" || got.RecurringID != 1 || got.Source != "recurring" {
		t.Fatalf("unexpected generated transaction: %+v", got)
	}
}

func TestRecurringInvestmentCreatesPortfolioTransfer(t *testing.T) {
	store := &memoryStore{
		nextID:    1,
		recurring: []RecurringTransaction{{ID: 2, Name: "Saving plan", Type: "investment", Amount: eur(500), DayOfMonth: 2, Category: "Naložbe", Account: "Broker Cash", FromAccount: "Broker Cash", ToAccount: "Portfolio", InvestmentSource: "monthly_plan", Asset: "All-World ETF", Active: true, StartMonth: "2026-01"}},
	}
	store.materializeRecurring(time.Date(2026, time.March, 2, 12, 0, 0, 0, time.UTC))

	if len(store.transactions) != 1 {
		t.Fatalf("expected one investment, got %d", len(store.transactions))
	}
	got := store.transactions[0]
	if got.Type != "investment" || got.FromAccount != "Broker Cash" || got.ToAccount != "Portfolio" || got.Asset != "All-World ETF" || got.InvestmentSource != "monthly_plan" {
		t.Fatalf("unexpected recurring investment: %+v", got)
	}
}

func TestTransactionImportSkipsDuplicatesAndRejectsInvalidRows(t *testing.T) {
	store := newTestStore()
	body := `{
		"schemaVersion": 1,
		"transactions": [
			{"externalId":"march-1","date":"2026-03-01","type":"expense","category":"Živila","account":"OTP","note":"Lidl","amount":12.34,"currency":"EUR"},
			{"externalId":"march-1","date":"2026-03-01","type":"expense","category":"Živila","account":"OTP","note":"Lidl","amount":12.34,"currency":"EUR"},
			{"externalId":"march-2","date":"2026-03-02","type":"expense","category":"Neznano","account":"OTP","note":"Test","amount":1,"currency":"EUR"}
		]
	}`
	request := httptest.NewRequest("POST", "/api/import/transactions", strings.NewReader(body))
	response := httptest.NewRecorder()
	store.importTransactions(response, request)

	if response.Code != 200 {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	var result transactionImportResult
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Imported != 1 || result.Skipped != 1 || result.Invalid != 1 || len(result.Transactions) != 1 {
		t.Fatalf("unexpected import result: %+v", result)
	}

	secondRequest := httptest.NewRequest("POST", "/api/import/transactions", strings.NewReader(body))
	secondResponse := httptest.NewRecorder()
	store.importTransactions(secondResponse, secondRequest)
	var secondResult transactionImportResult
	if err := json.NewDecoder(secondResponse.Body).Decode(&secondResult); err != nil {
		t.Fatal(err)
	}
	if secondResult.Imported != 0 || secondResult.Skipped != 2 {
		t.Fatalf("expected repeated import to be skipped, got %+v", secondResult)
	}
}

func TestImportedTransactionsPersistAcrossRestart(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "transactions.json")
	t.Setenv("DASHBOARD_DATA_FILE", dataPath)

	store := newTestStore()
	if err := store.enableFilePersistence(); err != nil {
		t.Fatal(err)
	}
	body := `{"schemaVersion":1,"transactions":[{"externalId":"persist-1","date":"2026-03-01","type":"expense","category":"Živila","account":"OTP","note":"Lidl","amount":12.34,"currency":"EUR"}]}`
	request := httptest.NewRequest("POST", "/api/import/transactions", strings.NewReader(body))
	response := httptest.NewRecorder()
	store.importTransactions(response, request)
	if response.Code != 200 {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}

	reloaded := newTestStore()
	if err := reloaded.enableFilePersistence(); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, transaction := range reloaded.transactions {
		if transaction.ExternalID == "persist-1" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("imported transaction was not restored from the local data file")
	}
}

func TestTransactionImportAcceptsShortcutJSONL(t *testing.T) {
	store := newTestStore()
	body := "{\"externalId\":\"jsonl-1\",\"date\":\"2026-03-01\",\"type\":\"expense\",\"category\":\"Živila\",\"account\":\"OTP\",\"note\":\"Lidl\",\"amount\":12.34,\"currency\":\"EUR\"}\n" +
		"{\"externalId\":\"jsonl-2\",\"date\":\"2026-03-02\",\"type\":\"income\",\"category\":\"Prihodek\",\"account\":\"OTP\",\"note\":\"Vračilo\",\"amount\":20,\"currency\":\"EUR\"}\n"
	request := httptest.NewRequest("POST", "/api/import/transactions", strings.NewReader(body))
	response := httptest.NewRecorder()
	store.importTransactions(response, request)
	if response.Code != 200 {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	var result transactionImportResult
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Imported != 2 || result.Invalid != 0 {
		t.Fatalf("unexpected JSONL import result: %+v", result)
	}
}

func TestTransactionImportAcceptsSingleShortcutObject(t *testing.T) {
	store := newTestStore()
	body := `{"externalId":"single-1","date":"2026-03-01","type":"expense","category":"Živila","account":"OTP","note":"Lidl","amount":12.34,"currency":"EUR","source":"shortcut"}`
	request := httptest.NewRequest("POST", "/api/import/transactions", strings.NewReader(body))
	recorder := httptest.NewRecorder()

	store.importTransactions(recorder, request)

	if recorder.Code != 200 {
		t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var result transactionImportResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Total != 1 || result.Imported != 1 || len(result.Transactions) != 1 {
		t.Fatalf("unexpected single-object import result: %+v", result)
	}
}

func TestTransactionImportKeepsDistinctExternalTransactionsWithSameData(t *testing.T) {
	store := newTestStore()
	body := `{"schemaVersion":1,"transactions":[` +
		`{"externalId":"csv:expense:2026-09-17T10:00","date":"2026-09-17","type":"expense","category":"Živila","account":"OTP","note":"Malica","amount":8,"currency":"EUR"},` +
		`{"externalId":"csv:expense:2026-09-17T12:00","date":"2026-09-17","type":"expense","category":"Živila","account":"OTP","note":"Malica","amount":8,"currency":"EUR"}` +
		`]}`
	request := httptest.NewRequest("POST", "/api/import/transactions", strings.NewReader(body))
	recorder := httptest.NewRecorder()

	store.importTransactions(recorder, request)

	if recorder.Code != 200 {
		t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var result transactionImportResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Imported != 2 || result.Skipped != 0 {
		t.Fatalf("expected both timed transactions to be imported, got %+v", result)
	}
}

func TestTransactionImportRejectsForeignCurrencies(t *testing.T) {
	store := newTestStore()
	response := call(t, store.importTransactions, "POST", "", `{"schemaVersion":1,"transactions":[{"date":"2026-03-05","type":"income","category":"Prihodek","account":"OTP","amount":3,"currency":"USD"}]}`)
	var result transactionImportResult
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Imported != 0 || result.Invalid != 1 || len(store.transactions) != 0 {
		t.Fatalf("a foreign currency must not be summed as EUR: %+v", result)
	}
}
