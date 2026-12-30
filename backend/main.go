package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Transaction struct {
	ID                   int64           `json:"id"`
	ExternalID           string          `json:"externalId,omitempty"`
	Date                 string          `json:"date"`
	Type                 string          `json:"type"`
	Category             string          `json:"category"`
	Account              string          `json:"account"`
	FromAccount          string          `json:"fromAccount,omitempty"`
	ToAccount            string          `json:"toAccount,omitempty"`
	InvestmentSource     string          `json:"investmentSource,omitempty"`
	Asset                string          `json:"asset,omitempty"`
	AssetISIN            string          `json:"assetIsin,omitempty"`
	AssetClass           string          `json:"assetClass,omitempty"`
	Quantity             float64         `json:"quantity,omitempty"`
	UnitPrice            float64         `json:"unitPrice,omitempty"`
	Fee                  Money           `json:"fee,omitempty"`
	Note                 string          `json:"note"`
	Amount               Money           `json:"amount"`
	Currency             string          `json:"currency"`
	Source               string          `json:"source"`
	CreatedAt            string          `json:"createdAt"`
	UpdatedAt            string          `json:"updatedAt"`
	RecurringID          int64           `json:"recurringId,omitempty"`
	SharedExpense        bool            `json:"sharedExpense,omitempty"`
	ReimbursementAmount  Money           `json:"reimbursementAmount,omitempty"`
	ReimbursementAccount string          `json:"reimbursementAccount,omitempty"`
	CategorySplits       []CategorySplit `json:"categorySplits,omitempty"`
}

type CategorySplit struct {
	Category string `json:"category"`
	Amount   Money  `json:"amount"`
}

type Asset struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	Symbol             string  `json:"symbol"`
	ISIN               string  `json:"isin"`
	Currency           string  `json:"currency"`
	Active             bool    `json:"active"`
	Provider           string  `json:"provider,omitempty"`
	AssetClass         string  `json:"assetClass,omitempty"`
	Market             string  `json:"market,omitempty"`
	DistributionPolicy string  `json:"distributionPolicy,omitempty"`
	ExpenseRatio       float64 `json:"expenseRatio,omitempty"`
	RiskLevel          int     `json:"riskLevel,omitempty"`
	CurrentValue       Money   `json:"currentValue,omitempty"`
	CurrentUnits       float64 `json:"currentUnits,omitempty"`
	AverageBuyIn       float64 `json:"averageBuyIn,omitempty"`
	ValuationDate      string  `json:"valuationDate,omitempty"`
	ValuationSource    string  `json:"valuationSource,omitempty"`
	CatalogOnly        bool    `json:"catalogOnly,omitempty"`
	Shared             bool    `json:"shared,omitempty"`
}

type RecurringTransaction struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Type               string `json:"type"`
	Amount             Money  `json:"amount"`
	DayOfMonth         int    `json:"dayOfMonth"`
	Category           string `json:"category"`
	Account            string `json:"account"`
	Active             bool   `json:"active"`
	StartMonth         string `json:"startMonth"`
	EndMonth           string `json:"endMonth,omitempty"`
	LastGeneratedMonth string `json:"lastGeneratedMonth,omitempty"`
	InvestmentSource   string `json:"investmentSource,omitempty"`
	Asset              string `json:"asset,omitempty"`
	FromAccount        string `json:"fromAccount,omitempty"`
	ToAccount          string `json:"toAccount,omitempty"`
}

type UserProfile struct {
	ID              int64          `json:"id"`
	Username        string         `json:"username"`
	DisplayName     string         `json:"displayName"`
	Initials        string         `json:"initials"`
	DefaultCurrency string         `json:"defaultCurrency"`
	Language        string         `json:"language"`
	Timezone        string         `json:"timezone"`
	IsAdmin         bool           `json:"isAdmin"`
	PasswordHash    string         `json:"-"`
	ImportSettings  ImportSettings `json:"-"`
}

type Account struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Currency       string `json:"currency"`
	Balance        Money  `json:"balance"`
	OpeningBalance Money  `json:"openingBalance"`
	TrackingFrom   string `json:"trackingFrom"`
	Active         bool   `json:"active"`
	Order          int    `json:"order"`
}

type AccountReconciliation struct {
	Balance Money  `json:"balance"`
	Date    string `json:"date"`
}

type Category struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Color  string `json:"color"`
	Active bool   `json:"active"`
	Order  int    `json:"order"`
	System bool   `json:"system"`
}

type MonthSummary struct {
	Key         string  `json:"key"`
	Label       string  `json:"label"`
	Income      Money   `json:"income"`
	Expenses    Money   `json:"expenses"`
	Investments Money   `json:"investments"`
	NetCashFlow Money   `json:"netCashFlow"`
	SavingsRate float64 `json:"savingsRate"`
}

type CategoryTotal struct {
	Name   string `json:"name"`
	Amount Money  `json:"amount"`
	Color  string `json:"color"`
}

type Dashboard struct {
	Period        string          `json:"period"`
	Income        Money           `json:"income"`
	Expenses      Money           `json:"expenses"`
	Investments   Money           `json:"investments"`
	NetCashFlow   Money           `json:"netCashFlow"`
	SavingsRate   float64         `json:"savingsRate"`
	CashBalance   Money           `json:"cashBalance"`
	BankBalance   Money           `json:"bankBalance"`
	InvestedValue Money           `json:"investedValue"`
	NetWorth      Money           `json:"netWorth"`
	Monthly       []MonthSummary  `json:"monthly"`
	Categories    []CategoryTotal `json:"categories"`
}

// FuelPrice stores the nationwide reference price valid on one date. It is kept
// separately from transactions so the historical price context is not lost.
type FuelPrice struct {
	ID       int64   `json:"id"`
	Date     string  `json:"date"`
	Petrol95 float64 `json:"petrol95"`
	Diesel   float64 `json:"diesel"`
	Source   string  `json:"source"`
}

// DebtEntry is a private ledger entry. A positive amount means the person owes
// the user; a negative amount means the user owes the person. It deliberately
// never affects accounts, income, expenses or the dashboard.
type DebtEntry struct {
	ID        int64  `json:"id"`
	Person    string `json:"person"`
	Amount    Money  `json:"amount"`
	Note      string `json:"note"`
	Date      string `json:"date"`
	Currency  string `json:"currency"`
	CreatedAt string `json:"createdAt"`
}

type memoryStore struct {
	mu                    sync.RWMutex
	databaseMu            sync.Mutex
	database              *sql.DB
	activeUserID          int64
	persisted             *persistedState // guarded by databaseMu
	logins                *loginLimiter
	fuelSyncMu            sync.Mutex
	lastFuelSyncAttempt   time.Time
	fuelSyncWasSuccessful bool
	transactions          []Transaction
	accounts              []Account
	categories            []Category
	assets                []Asset
	nextID                int64
	nextAssetID           int64
	nextCategoryID        int64
	recurring             []RecurringTransaction
	nextRecurringID       int64
	profile               UserProfile
	dataPath              string
	fuelPrices            []FuelPrice
	nextFuelPriceID       int64
	fuelDataPath          string
	debts                 []DebtEntry
	nextDebtID            int64
	debtDataPath          string
}

func (s *memoryStore) dashboard(w http.ResponseWriter, r *http.Request) {
	if s.database == nil {
		s.materializeRecurring(time.Now())
	}
	rangeKey := r.URL.Query().Get("range")
	if rangeKey != "year" {
		rangeKey = "month"
	}
	period := strings.TrimSpace(r.URL.Query().Get("period"))
	if period == "" {
		if rangeKey == "month" {
			period = time.Now().Format("2006-01")
		} else {
			period = time.Now().Format("2006")
		}
	}
	if rangeKey == "month" {
		if _, err := time.Parse("2006-01", period); err != nil {
			writeError(w, http.StatusBadRequest, "Mesec mora biti v obliki LLLL-MM.")
			return
		}
	} else {
		year, err := strconv.Atoi(period)
		if err != nil || year < 2000 || year > 2100 {
			writeError(w, http.StatusBadRequest, "Leto mora biti med 2000 in 2100.")
			return
		}
	}

	s.mu.RLock()
	transactions := append([]Transaction(nil), s.transactions...)
	accounts := append([]Account(nil), s.accounts...)
	categories := append([]Category(nil), s.categories...)
	s.mu.RUnlock()

	result := Dashboard{Monthly: []MonthSummary{}, Categories: []CategoryTotal{}}
	if rangeKey == "month" {
		parsed, _ := time.Parse("2006-01", period)
		monthNames := []string{"Januar", "Februar", "Marec", "April", "Maj", "Junij", "Julij", "Avgust", "September", "Oktober", "November", "December"}
		result.Period = fmt.Sprintf("%s %d", monthNames[int(parsed.Month())-1], parsed.Year())
	} else {
		result.Period = "Leto " + period
	}

	categoryColors := make(map[string]string, len(categories))
	for _, category := range categories {
		categoryColors[category.Name] = category.Color
	}
	categoryAmounts := map[string]Money{}
	buckets := map[string]*MonthSummary{}
	monthLabels := []string{"Jan", "Feb", "Mar", "Apr", "Maj", "Jun", "Jul", "Avg", "Sep", "Okt", "Nov", "Dec"}
	for _, item := range transactions {
		if len(item.Date) != 10 || !strings.HasPrefix(item.Date, period) || item.Type == "transfer" {
			continue
		}
		var bucketKey, bucketLabel string
		if rangeKey == "month" {
			bucketKey = item.Date
			bucketLabel = strings.TrimLeft(item.Date[8:10], "0")
		} else {
			bucketKey = item.Date[:7]
			monthNumber, _ := strconv.Atoi(item.Date[5:7])
			bucketLabel = monthLabels[monthNumber-1]
		}
		bucket := buckets[bucketKey]
		if bucket == nil {
			bucket = &MonthSummary{Key: bucketKey, Label: bucketLabel}
			buckets[bucketKey] = bucket
		}

		switch item.Type {
		case "income":
			result.Income += item.Amount
			bucket.Income += item.Amount
		case "expense":
			netAmount := netExpense(item)
			result.Expenses += netAmount
			bucket.Expenses += netAmount
			for category, amount := range expenseCategoryAmounts(item) {
				categoryAmounts[category] += amount
			}
		case "investment":
			result.Investments += item.Amount
			bucket.Investments += item.Amount
		}
	}

	result.NetCashFlow = result.Income - result.Expenses
	if result.Income > 0 {
		result.SavingsRate = result.NetCashFlow.Float() / result.Income.Float() * 100
	}
	for _, bucket := range buckets {
		bucket.NetCashFlow = bucket.Income - bucket.Expenses
		if bucket.Income > 0 {
			bucket.SavingsRate = bucket.NetCashFlow.Float() / bucket.Income.Float() * 100
		}
		if bucket.Income != 0 || bucket.Expenses != 0 || bucket.Investments != 0 {
			result.Monthly = append(result.Monthly, *bucket)
		}
	}
	sort.Slice(result.Monthly, func(i, j int) bool { return result.Monthly[i].Key < result.Monthly[j].Key })

	for name, amount := range categoryAmounts {
		result.Categories = append(result.Categories, CategoryTotal{Name: name, Amount: amount, Color: categoryColors[name]})
	}
	sort.Slice(result.Categories, func(i, j int) bool { return result.Categories[i].Amount > result.Categories[j].Amount })

	for _, account := range accounts {
		result.NetWorth += account.Balance
		switch account.Type {
		case "cash":
			result.CashBalance += account.Balance
		case "bank":
			result.BankBalance += account.Balance
		case "investment":
			result.InvestedValue += account.Balance
		}
	}

	writeJSON(w, http.StatusOK, result)
}

func (s *memoryStore) listTransactions(w http.ResponseWriter, r *http.Request) {
	if s.database == nil {
		s.materializeRecurring(time.Now())
	}
	s.mu.RLock()
	// A newly created user has no transactions yet. Return [] rather than null
	// so every API consumer can safely filter and iterate the collection.
	items := append([]Transaction{}, s.transactions...)
	s.mu.RUnlock()

	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))
	typeFilter := r.URL.Query().Get("type")
	categoryFilter := r.URL.Query().Get("category")
	accountFilter := r.URL.Query().Get("account")

	filtered := items[:0]
	for _, item := range items {
		searchable := item.Note + " " + item.Category + " " + item.Account + " " + item.FromAccount + " " + item.ToAccount + " " + item.Asset
		if query != "" && !strings.Contains(strings.ToLower(searchable), query) {
			continue
		}
		if typeFilter != "" && item.Type != typeFilter {
			continue
		}
		if categoryFilter != "" && item.Category != categoryFilter {
			continue
		}
		if accountFilter != "" && item.Account != accountFilter && item.FromAccount != accountFilter && item.ToAccount != accountFilter && item.ReimbursementAccount != accountFilter {
			continue
		}
		filtered = append(filtered, item)
	}

	sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].Date > filtered[j].Date })
	writeJSON(w, http.StatusOK, filtered)
}

func (s *memoryStore) createTransaction(w http.ResponseWriter, r *http.Request) {
	var input Transaction
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	if input.Type == "investment" || input.Type == "transfer" {
		input.Category = s.categoryForType(input.Type, input.Category)
	}
	normalizeTransaction(&input)
	if err := validateTransaction(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	s.mu.Lock()
	if err := s.validateReferencesLocked(input, nil); err != nil {
		s.mu.Unlock()
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	input.ID = s.nextID
	input.RecurringID = 0 // Only the scheduler links a record to its plan.
	s.nextID++
	now := time.Now().UTC().Format(time.RFC3339)
	input.CreatedAt, input.UpdatedAt = now, now
	if input.Source == "" {
		input.Source = "web"
	}
	s.transactions = append([]Transaction{input}, s.transactions...)
	s.recalculateBalancesLocked()
	if err := s.persistTransactionsLocked(); err != nil {
		s.transactions = s.transactions[1:]
		s.nextID--
		s.recalculateBalancesLocked()
		s.mu.Unlock()
		writeError(w, http.StatusInternalServerError, "Transakcije ni bilo mogoče shraniti v lokalno datoteko.")
		return
	}
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, input)
}

func (s *memoryStore) updateTransaction(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID.")
		return
	}
	var input Transaction
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	if input.Type == "investment" || input.Type == "transfer" {
		input.Category = s.categoryForType(input.Type, input.Category)
	}
	normalizeTransaction(&input)
	if err := validateTransaction(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for i, item := range s.transactions {
		if item.ID == id {
			previous := item
			if err := s.validateReferencesLocked(input, &previous); err != nil {
				writeError(w, http.StatusUnprocessableEntity, err.Error())
				return
			}
			input.ID = id
			input.CreatedAt = item.CreatedAt
			input.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			// Clients do not have to send the links back. Losing them would let the
			// next import add the same bank record again.
			input.RecurringID = item.RecurringID
			if input.ExternalID == "" {
				input.ExternalID = item.ExternalID
			}
			if input.Source == "" {
				input.Source = item.Source
			}
			s.transactions[i] = input
			s.recalculateBalancesLocked()
			if err := s.persistTransactionsLocked(); err != nil {
				s.transactions[i] = previous
				s.recalculateBalancesLocked()
				writeError(w, http.StatusInternalServerError, "Spremembe ni bilo mogoče shraniti v lokalno datoteko.")
				return
			}
			writeJSON(w, http.StatusOK, input)
			return
		}
	}
	writeError(w, http.StatusNotFound, "Transakcija ne obstaja.")
}

func (s *memoryStore) deleteTransaction(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID.")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for i, item := range s.transactions {
		if item.ID == id {
			previous := append([]Transaction(nil), s.transactions...)
			s.transactions = append(s.transactions[:i], s.transactions[i+1:]...)
			s.recalculateBalancesLocked()
			if err := s.persistTransactionsLocked(); err != nil {
				s.transactions = previous
				s.recalculateBalancesLocked()
				writeError(w, http.StatusInternalServerError, "Brisanja ni bilo mogoče shraniti v lokalno datoteko.")
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeError(w, http.StatusNotFound, "Transakcija ne obstaja.")
}

func (s *memoryStore) listDebts(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	items := append([]DebtEntry{}, s.debts...)
	s.mu.RUnlock()
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Date > items[j].Date || (items[i].Date == items[j].Date && items[i].ID > items[j].ID)
	})
	writeJSON(w, http.StatusOK, items)
}

func (s *memoryStore) createDebt(w http.ResponseWriter, r *http.Request) {
	var input DebtEntry
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	input.Person = strings.TrimSpace(input.Person)
	input.Note = strings.TrimSpace(input.Note)
	if input.Person == "" {
		writeError(w, http.StatusUnprocessableEntity, "Vnesi ime osebe.")
		return
	}
	if input.Amount == 0 {
		writeError(w, http.StatusUnprocessableEntity, "Znesek ne sme biti 0.")
		return
	}
	if input.Date == "" {
		input.Date = time.Now().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", input.Date); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "Datum ni veljaven.")
		return
	}
	if input.Currency == "" {
		input.Currency = "EUR"
	}
	s.mu.Lock()
	input.ID, input.CreatedAt = s.nextDebtID, time.Now().UTC().Format(time.RFC3339)
	s.nextDebtID++
	s.debts = append(s.debts, input)
	if err := s.persistDebtsLocked(); err != nil {
		s.debts = s.debts[:len(s.debts)-1]
		s.nextDebtID--
		s.mu.Unlock()
		writeError(w, http.StatusInternalServerError, "Dolga ni bilo mogoče shraniti.")
		return
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, input)
}

func (s *memoryStore) deleteDebt(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, item := range s.debts {
		if item.ID == id {
			previous := append([]DebtEntry(nil), s.debts...)
			s.debts = append(s.debts[:i], s.debts[i+1:]...)
			if err := s.persistDebtsLocked(); err != nil {
				s.debts = previous
				writeError(w, http.StatusInternalServerError, "Brisanja ni bilo mogoče shraniti.")
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeError(w, http.StatusNotFound, "Zapis dolga ne obstaja.")
}

func (s *memoryStore) settleDebt(w http.ResponseWriter, r *http.Request) {
	person := strings.TrimSpace(r.PathValue("person"))
	if person == "" {
		writeError(w, http.StatusBadRequest, "Manjka oseba.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	previous := append([]DebtEntry(nil), s.debts...)
	filtered := s.debts[:0]
	for _, item := range s.debts {
		if !strings.EqualFold(item.Person, person) {
			filtered = append(filtered, item)
		}
	}
	s.debts = filtered
	if err := s.persistDebtsLocked(); err != nil {
		s.debts = previous
		writeError(w, http.StatusInternalServerError, "Poravnave ni bilo mogoče shraniti.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *memoryStore) listAccounts(w http.ResponseWriter, _ *http.Request) {
	if s.database == nil {
		s.materializeRecurring(time.Now())
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.accounts)
}

func normalizeAccount(account *Account) {
	account.Name = strings.TrimSpace(account.Name)
	account.Currency = "EUR"
	account.Active = true
}

func validateAccount(account Account) error {
	if account.Name == "" || len([]rune(account.Name)) > 80 {
		return errors.New("Ime računa je obvezno in je lahko dolgo največ 80 znakov.")
	}
	switch account.Type {
	case "cash", "bank", "investment":
		return nil
	default:
		return errors.New("Tip računa ni podprt.")
	}
}

func (s *memoryStore) createAccount(w http.ResponseWriter, r *http.Request) {
	var input Account
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	normalizeAccount(&input)
	if err := validateAccount(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.accounts {
		if strings.EqualFold(item.Name, input.Name) {
			writeError(w, http.StatusConflict, "Račun s tem imenom že obstaja.")
			return
		}
	}
	if s.database != nil {
		id, err := nextDatabaseID(r.Context(), s.database, "accounts")
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Računa ni bilo mogoče ustvariti.")
			return
		}
		input.ID = id
	} else {
		for _, item := range s.accounts {
			if item.ID >= input.ID {
				input.ID = item.ID + 1
			}
		}
		if input.ID == 0 {
			input.ID = 1
		}
	}
	input.Order = len(s.accounts) + 1
	input.Balance = input.OpeningBalance
	s.accounts = append(s.accounts, input)
	writeJSON(w, http.StatusCreated, input)
}

func (s *memoryStore) deleteAccount(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID računa.")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	for i, account := range s.accounts {
		if account.ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		writeError(w, http.StatusNotFound, "Račun ne obstaja.")
		return
	}
	account := s.accounts[index]
	for _, item := range s.transactions {
		if item.Account == account.Name || item.FromAccount == account.Name || item.ToAccount == account.Name || item.ReimbursementAccount == account.Name {
			writeError(w, http.StatusConflict, "Račun je v uporabi pri transakcijah in ga ni mogoče odstraniti.")
			return
		}
	}
	for _, item := range s.recurring {
		if item.Account == account.Name || item.FromAccount == account.Name || item.ToAccount == account.Name {
			writeError(w, http.StatusConflict, "Račun je v uporabi pri tekočih zapisih in ga ni mogoče odstraniti.")
			return
		}
	}
	if account.Type != "investment" {
		liquid := 0
		for _, item := range s.accounts {
			if item.Type != "investment" && item.Active {
				liquid++
			}
		}
		if liquid <= 1 {
			writeError(w, http.StatusConflict, "Ostati mora vsaj en denarni račun.")
			return
		}
	}
	s.accounts = append(s.accounts[:index], s.accounts[index+1:]...)
	for i := range s.accounts {
		s.accounts[i].Order = i + 1
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (s *memoryStore) reconcileAccount(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID.")
		return
	}
	var input AccountReconciliation
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	if _, err := time.Parse("2006-01-02", input.Date); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "Datum uskladitve mora biti v obliki LLLL-MM-DD.")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.accounts {
		if s.accounts[i].ID != id {
			continue
		}
		s.accounts[i].OpeningBalance = input.Balance
		s.accounts[i].TrackingFrom = input.Date
		s.recalculateBalancesLocked()
		writeJSON(w, http.StatusOK, s.accounts[i])
		return
	}
	writeError(w, http.StatusNotFound, "Račun ne obstaja.")
}

func (s *memoryStore) recalculateBalancesLocked() {
	accountsByName := make(map[string][]int, len(s.accounts))
	for i := range s.accounts {
		account := &s.accounts[i]
		account.Balance = account.OpeningBalance
		accountsByName[account.Name] = append(accountsByName[account.Name], i)
	}
	for _, transaction := range s.transactions {
		apply := func(name string) {
			for _, index := range accountsByName[name] {
				account := &s.accounts[index]
				if account.TrackingFrom == "" || transaction.Date >= account.TrackingFrom {
					account.Balance += transactionImpact(transaction, name)
				}
			}
		}
		switch transaction.Type {
		case "income", "expense":
			apply(transaction.Account)
			if transaction.Type == "expense" && transaction.SharedExpense && transaction.ReimbursementAccount != transaction.Account {
				apply(transaction.ReimbursementAccount)
			}
		case "transfer", "investment":
			apply(transaction.FromAccount)
			if transaction.ToAccount != transaction.FromAccount {
				apply(transaction.ToAccount)
			}
		}
	}
}

func transactionImpact(transaction Transaction, accountName string) Money {
	switch transaction.Type {
	case "income":
		if transaction.Account == accountName {
			return transaction.Amount
		}
	case "expense":
		if transaction.Account == accountName {
			impact := -transaction.Amount
			if transaction.SharedExpense && transaction.ReimbursementAccount == accountName {
				impact += transaction.ReimbursementAmount
			}
			return impact
		}
		if transaction.SharedExpense && transaction.ReimbursementAccount == accountName {
			return transaction.ReimbursementAmount
		}
	case "transfer":
		if transaction.FromAccount == accountName {
			return -transaction.Amount
		}
		if transaction.ToAccount == accountName {
			return transaction.Amount
		}
	case "investment":
		if transaction.FromAccount == accountName {
			return -(transaction.Amount + transaction.Fee)
		}
		if transaction.ToAccount == accountName {
			return transaction.Amount
		}
	}
	return 0
}

func (s *memoryStore) listCategories(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	categories := append([]Category(nil), s.categories...)
	sort.SliceStable(categories, func(i, j int) bool { return categories[i].Order < categories[j].Order })
	writeJSON(w, http.StatusOK, categories)
}

var categoryColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func normalizeCategory(category *Category) {
	category.Name = strings.TrimSpace(category.Name)
	category.Type = strings.TrimSpace(category.Type)
	category.Color = strings.ToLower(strings.TrimSpace(category.Color))
}

func validateCategory(category Category) error {
	if category.Name == "" {
		return errors.New("Ime kategorije je obvezno.")
	}
	switch category.Type {
	case "income", "expense", "investment", "transfer":
	default:
		return errors.New("Tip kategorije ni podprt.")
	}
	if !categoryColorPattern.MatchString(category.Color) {
		return errors.New("Barva mora biti zapisana kot #RRGGBB.")
	}
	return nil
}

func (s *memoryStore) createCategory(w http.ResponseWriter, r *http.Request) {
	var input Category
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	normalizeCategory(&input)
	if err := validateCategory(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, category := range s.categories {
		if strings.EqualFold(category.Name, input.Name) {
			writeError(w, http.StatusConflict, "Kategorija s tem imenom že obstaja.")
			return
		}
	}
	input.ID = s.nextCategoryID
	s.nextCategoryID++
	input.System = false
	if input.Order <= 0 {
		input.Order = len(s.categories) + 1
	}
	s.categories = append(s.categories, input)
	writeJSON(w, http.StatusCreated, input)
}

func (s *memoryStore) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID kategorije.")
		return
	}
	var input Category
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	normalizeCategory(&input)
	if err := validateCategory(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	for i, category := range s.categories {
		if category.ID == id {
			index = i
		} else if strings.EqualFold(category.Name, input.Name) {
			writeError(w, http.StatusConflict, "Kategorija s tem imenom že obstaja.")
			return
		}
	}
	if index < 0 {
		writeError(w, http.StatusNotFound, "Kategorija ne obstaja.")
		return
	}

	current := s.categories[index]
	if current.System && (input.Name != current.Name || input.Type != current.Type || !input.Active) {
		writeError(w, http.StatusConflict, "Sistemski kategoriji lahko spremeniš samo barvo in vrstni red.")
		return
	}
	input.ID = current.ID
	input.System = current.System
	if input.Order <= 0 {
		input.Order = current.Order
	}
	if input.Name != current.Name {
		for i := range s.transactions {
			if s.transactions[i].Category == current.Name {
				s.transactions[i].Category = input.Name
			}
			for j := range s.transactions[i].CategorySplits {
				if s.transactions[i].CategorySplits[j].Category == current.Name {
					s.transactions[i].CategorySplits[j].Category = input.Name
				}
			}
		}
		for i := range s.recurring {
			if s.recurring[i].Category == current.Name {
				s.recurring[i].Category = input.Name
			}
		}
	}
	s.categories[index] = input
	writeJSON(w, http.StatusOK, input)
}

func (s *memoryStore) categoryInUseLocked(name string) bool {
	for _, transaction := range s.transactions {
		if transaction.Category == name {
			return true
		}
		for _, split := range transaction.CategorySplits {
			if split.Category == name {
				return true
			}
		}
	}
	for _, item := range s.recurring {
		if item.Category == name {
			return true
		}
	}
	return false
}

func (s *memoryStore) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID kategorije.")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for i, category := range s.categories {
		if category.ID != id {
			continue
		}
		if category.System {
			writeError(w, http.StatusConflict, "Sistemske kategorije ni mogoče izbrisati.")
			return
		}
		if s.categoryInUseLocked(category.Name) {
			writeError(w, http.StatusConflict, "Kategorija je v uporabi. Namesto brisanja jo skrij.")
			return
		}
		s.categories = append(s.categories[:i], s.categories[i+1:]...)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeError(w, http.StatusNotFound, "Kategorija ne obstaja.")
}

func (s *memoryStore) listAssets(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.assets)
}

func (s *memoryStore) createAsset(w http.ResponseWriter, r *http.Request) {
	var input Asset
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}

	if err := normalizeAssetInput(&input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	input.Active = true
	input.CatalogOnly = false
	input.Shared = false

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, asset := range s.assets {
		if strings.EqualFold(asset.Name, input.Name) {
			writeError(w, http.StatusConflict, "Instrument s tem imenom že obstaja.")
			return
		}
	}
	input.ID = s.nextAssetID
	s.nextAssetID++
	s.assets = append(s.assets, input)
	writeJSON(w, http.StatusCreated, input)
}

func (s *memoryStore) listRecurring(w http.ResponseWriter, _ *http.Request) {
	if s.database == nil {
		s.materializeRecurring(time.Now())
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.recurring)
}

func normalizeRecurring(item *RecurringTransaction) {
	item.Name = strings.TrimSpace(item.Name)
	item.Type = strings.TrimSpace(item.Type)
	item.Category = strings.TrimSpace(item.Category)
	item.Account = strings.TrimSpace(item.Account)
	item.StartMonth = strings.TrimSpace(item.StartMonth)
	item.EndMonth = strings.TrimSpace(item.EndMonth)
	item.Asset = strings.TrimSpace(item.Asset)
	item.FromAccount = strings.TrimSpace(item.FromAccount)
	item.ToAccount = strings.TrimSpace(item.ToAccount)
	if item.Type == "investment" {
		if item.Category == "" {
			item.Category = "Naložbe"
		}
		item.InvestmentSource = "monthly_plan"
		item.Account = item.FromAccount
	} else {
		item.InvestmentSource = ""
		item.Asset = ""
		item.FromAccount = ""
		item.ToAccount = ""
	}
}

func validateRecurring(item RecurringTransaction) error {
	if item.Name == "" {
		return errors.New("Ime je obvezno.")
	}
	if item.Type != "income" && item.Type != "expense" && item.Type != "investment" {
		return errors.New("Ponavljajoči zapis mora biti prihodek, odhodek ali naložba.")
	}
	if item.Type == "investment" {
		if item.Asset == "" || item.FromAccount == "" || item.ToAccount == "" || item.FromAccount == item.ToAccount {
			return errors.New("Pri saving planu izberi instrument ter različna izvorni račun in portfolio.")
		}
	} else if item.Category == "" || item.Account == "" {
		return errors.New("Kategorija in račun sta obvezna.")
	}
	if item.Amount <= 0 || item.DayOfMonth < 1 || item.DayOfMonth > 31 {
		return errors.New("Znesek mora biti pozitiven, dan pa med 1 in 31.")
	}
	if _, err := time.Parse("2006-01", item.StartMonth); err != nil {
		return errors.New("Začetni mesec mora biti v obliki LLLL-MM.")
	}
	if item.EndMonth != "" {
		if _, err := time.Parse("2006-01", item.EndMonth); err != nil || item.EndMonth < item.StartMonth {
			return errors.New("Končni mesec mora biti veljaven in ne sme biti pred začetnim.")
		}
	}
	return nil
}

// asTransaction describes the records the plan will create.
func (item RecurringTransaction) asTransaction() Transaction {
	return Transaction{Type: item.Type, Category: item.Category, Account: item.Account, FromAccount: item.FromAccount, ToAccount: item.ToAccount}
}

func (s *memoryStore) createRecurring(w http.ResponseWriter, r *http.Request) {
	var input RecurringTransaction
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	if input.Type == "investment" {
		input.Category = s.categoryForType(input.Type, input.Category)
	}
	normalizeRecurring(&input)
	if err := validateRecurring(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.mu.Lock()
	if err := s.validateReferencesLocked(input.asTransaction(), nil); err != nil {
		s.mu.Unlock()
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	input.ID = s.nextRecurringID
	s.nextRecurringID++
	input.LastGeneratedMonth = ""
	if now := time.Now(); input.StartMonth <= now.Format("2006-01") {
		// A new plan starts with the current month; older months are not backfilled.
		input.LastGeneratedMonth = previousMonth(now)
	}
	s.recurring = append(s.recurring, input)
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, input)
}

func (s *memoryStore) updateRecurring(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID tekočega zapisa.")
		return
	}
	var input RecurringTransaction
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	if input.Type == "investment" {
		input.Category = s.categoryForType(input.Type, input.Category)
	}
	normalizeRecurring(&input)
	if err := validateRecurring(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, item := range s.recurring {
		if item.ID == id {
			previous := item.asTransaction()
			if err := s.validateReferencesLocked(input.asTransaction(), &previous); err != nil {
				writeError(w, http.StatusUnprocessableEntity, err.Error())
				return
			}
			input.ID = id
			input.LastGeneratedMonth = item.LastGeneratedMonth
			if resumed := previousMonth(time.Now()); input.Active && !item.Active && input.LastGeneratedMonth < resumed {
				// The months during which the plan was paused stay empty.
				input.LastGeneratedMonth = resumed
			}
			s.recurring[i] = input
			writeJSON(w, http.StatusOK, input)
			return
		}
	}
	writeError(w, http.StatusNotFound, "Tekoči zapis ne obstaja.")
}

func (s *memoryStore) deleteRecurring(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID tekočega zapisa.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, item := range s.recurring {
		if item.ID == id {
			s.recurring = append(s.recurring[:i], s.recurring[i+1:]...)
			// Generated records remain as history, but must not point to a deleted plan.
			for j := range s.transactions {
				if s.transactions[j].RecurringID == id {
					s.transactions[j].RecurringID = 0
				}
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeError(w, http.StatusNotFound, "Tekoči zapis ne obstaja.")
}

func previousMonth(now time.Time) string {
	return time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01")
}

// materializeRecurring also creates the months missed while the server was off.
// A plan that has never run starts with the current month.
func (s *memoryStore) materializeRecurring(now time.Time) bool {
	period := now.Format("2006-01")
	s.mu.Lock()
	defer s.mu.Unlock()
	if isGuestUsername(s.profile.Username) {
		return false
	}
	created := false
	for i := range s.recurring {
		item := &s.recurring[i]
		if !item.Active {
			continue
		}
		month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		if last, err := time.ParseInLocation("2006-01", item.LastGeneratedMonth, now.Location()); err == nil {
			month = last.AddDate(0, 1, 0)
		}
		if start, err := time.ParseInLocation("2006-01", item.StartMonth, now.Location()); err == nil && start.After(month) {
			month = start
		}
		for ; ; month = month.AddDate(0, 1, 0) {
			key := month.Format("2006-01")
			if key > period || (item.EndMonth != "" && key > item.EndMonth) {
				break
			}
			day := min(item.DayOfMonth, month.AddDate(0, 1, -1).Day())
			if key == period && now.Day() < day {
				break
			}
			timestamp := now.UTC().Format(time.RFC3339)
			currency := s.profile.DefaultCurrency
			if currency == "" {
				currency = "EUR"
			}
			transaction := Transaction{ID: s.nextID, Date: fmt.Sprintf("%s-%02d", key, day), Type: item.Type, Category: item.Category, Account: item.Account, Note: item.Name, Amount: item.Amount, Currency: currency, Source: "recurring", CreatedAt: timestamp, UpdatedAt: timestamp, RecurringID: item.ID, InvestmentSource: item.InvestmentSource, Asset: item.Asset, FromAccount: item.FromAccount, ToAccount: item.ToAccount}
			s.nextID++
			s.transactions = append([]Transaction{transaction}, s.transactions...)
			item.LastGeneratedMonth = key
			created = true
		}
	}
	if created {
		s.recalculateBalancesLocked()
	}
	return created
}

func (s *memoryStore) runRecurringScheduler() {
	s.materializeRecurringForAll(time.Now())
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for now := range ticker.C {
		s.materializeRecurringForAll(now)
	}
}

func (s *memoryStore) materializeRecurringForAll(now time.Time) {
	if s.database == nil {
		s.materializeRecurring(now)
		return
	}
	s.databaseMu.Lock()
	defer s.databaseMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rows, err := s.database.QueryContext(ctx, `SELECT id, timezone FROM users WHERE username <> ? ORDER BY id`, guestUsername)
	if err != nil {
		fmt.Printf("list users for recurring scheduler: %v\n", err)
		return
	}
	type scheduledUser struct {
		id       int64
		timezone string
	}
	users := []scheduledUser{}
	for rows.Next() {
		var user scheduledUser
		if err := rows.Scan(&user.id, &user.timezone); err != nil {
			rows.Close()
			fmt.Printf("scan user for recurring scheduler: %v\n", err)
			return
		}
		users = append(users, user)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		fmt.Printf("read users for recurring scheduler: %v\n", err)
		return
	}
	for _, user := range users {
		userCtx, userCancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := s.loadMySQLForUser(userCtx, user.id)
		userCancel()
		if err != nil {
			fmt.Printf("load user %d for recurring scheduler: %v\n", user.id, err)
			continue
		}
		localNow := now
		if location, err := time.LoadLocation(user.timezone); err == nil {
			localNow = now.In(location)
		}
		if !s.materializeRecurring(localNow) {
			continue
		}
		if err := s.saveMySQL(); err != nil {
			fmt.Printf("save recurring for user %d: %v\n", user.id, err)
			s.reloadUserAfterSaveFailure(user.id)
		}
	}
}

// GOV.SI prices are stored directly in MySQL; serialize the sync with requests.
func (s *memoryStore) runDatabaseTask(task func()) {
	if s.database == nil {
		task()
		return
	}
	s.databaseMu.Lock()
	defer s.databaseMu.Unlock()
	task()
}

func (s *memoryStore) getProfile(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.profile)
}

func (s *memoryStore) updateProfile(w http.ResponseWriter, r *http.Request) {
	var input UserProfile
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.Initials = strings.ToUpper(strings.TrimSpace(input.Initials))
	if input.DisplayName == "" || input.Username == "" || len([]rune(input.Initials)) < 1 || len([]rune(input.Initials)) > 3 {
		writeError(w, http.StatusUnprocessableEntity, "Ime, uporabniško ime in 1–3 začetnice so obvezni.")
		return
	}
	if input.DefaultCurrency == "" {
		input.DefaultCurrency = "EUR"
	}
	input.DefaultCurrency = strings.ToUpper(strings.TrimSpace(input.DefaultCurrency))
	if len(input.DefaultCurrency) != 3 {
		writeError(w, http.StatusUnprocessableEntity, "Valuta mora biti trimestna koda.")
		return
	}
	if input.Language != "en" {
		input.Language = "sl"
	}
	if input.Timezone == "" {
		input.Timezone = "Europe/Ljubljana"
	}
	if _, err := time.LoadLocation(input.Timezone); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "Časovni pas ni veljaven.")
		return
	}
	s.mu.RLock()
	current := s.profile
	s.mu.RUnlock()
	if input.Username != current.Username {
		// The login compares lower-case names.
		input.Username = strings.ToLower(input.Username)
		if !validUsername(input.Username) || isGuestUsername(input.Username) {
			writeError(w, http.StatusUnprocessableEntity, invalidUsernameMessage)
			return
		}
		if s.database != nil {
			if taken, err := s.usernameTaken(r.Context(), input.Username, current.ID); err != nil {
				writeError(w, http.StatusInternalServerError, "Uporabniškega imena ni bilo mogoče preveriti.")
				return
			} else if taken {
				writeError(w, http.StatusConflict, "Uporabnik s tem imenom že obstaja.")
				return
			}
		}
	}
	s.mu.Lock()
	input.ID = s.profile.ID
	input.IsAdmin = s.profile.IsAdmin
	input.PasswordHash = s.profile.PasswordHash
	input.ImportSettings = s.profile.ImportSettings
	s.profile = input
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, input)
}

func categoryNameForType(categories []Category, kind, preferred string) string {
	fallback := ""
	for _, category := range categories {
		if !category.Active || category.Type != kind {
			continue
		}
		if category.Name == preferred {
			return category.Name
		}
		if fallback == "" {
			fallback = category.Name
		}
	}
	if fallback != "" {
		return fallback
	}
	if preferred != "" {
		return preferred
	}
	if kind == "investment" {
		return "Naložbe"
	}
	if kind == "transfer" {
		return "Prenos"
	}
	return ""
}

func (s *memoryStore) categoryForType(kind, preferred string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return categoryNameForType(s.categories, kind, preferred)
}

func normalizeTransaction(item *Transaction) {
	item.Date = strings.TrimSpace(item.Date)
	item.Type = strings.TrimSpace(item.Type)
	item.Category = strings.TrimSpace(item.Category)
	item.Account = strings.TrimSpace(item.Account)
	item.FromAccount = strings.TrimSpace(item.FromAccount)
	item.ToAccount = strings.TrimSpace(item.ToAccount)
	item.InvestmentSource = strings.TrimSpace(item.InvestmentSource)
	item.Asset = strings.TrimSpace(item.Asset)
	item.AssetISIN = strings.TrimSpace(item.AssetISIN)
	item.AssetClass = strings.TrimSpace(item.AssetClass)
	item.Note = strings.TrimSpace(item.Note)
	item.ReimbursementAccount = strings.TrimSpace(item.ReimbursementAccount)
	for i := range item.CategorySplits {
		item.CategorySplits[i].Category = strings.TrimSpace(item.CategorySplits[i].Category)
	}

	switch item.Type {
	case "transfer":
		if item.Category == "" {
			item.Category = "Prenos"
		}
		item.Account = item.FromAccount
		item.InvestmentSource = ""
		item.Asset = ""
		item.AssetISIN = ""
		item.AssetClass = ""
		item.Quantity = 0
		item.UnitPrice = 0
		item.Fee = 0
		item.SharedExpense = false
		item.ReimbursementAmount = 0
		item.ReimbursementAccount = ""
		item.CategorySplits = nil
	case "investment":
		if item.Category == "" {
			item.Category = "Naložbe"
		}
		if item.InvestmentSource == "saveback" {
			item.FromAccount = ""
			item.Account = item.ToAccount
		} else {
			item.Account = item.FromAccount
		}
		item.SharedExpense = false
		item.ReimbursementAmount = 0
		item.ReimbursementAccount = ""
		item.CategorySplits = nil
	default:
		item.FromAccount = ""
		item.ToAccount = ""
		item.InvestmentSource = ""
		item.Asset = ""
		item.AssetISIN = ""
		item.AssetClass = ""
		item.Quantity = 0
		item.UnitPrice = 0
		item.Fee = 0
		if item.Type != "expense" {
			item.SharedExpense = false
			item.ReimbursementAmount = 0
			item.ReimbursementAccount = ""
			item.CategorySplits = nil
		}
	}

	if item.Currency == "" {
		item.Currency = "EUR"
	}
}

func validateTransaction(item Transaction) error {
	if item.Date == "" || item.Type == "" {
		return errors.New("Datum in tip sta obvezna.")
	}
	if _, err := time.Parse("2006-01-02", item.Date); err != nil {
		return errors.New("Datum mora biti v obliki LLLL-MM-DD.")
	}
	if item.Amount <= 0 {
		return errors.New("Znesek mora biti večji od 0.")
	}
	switch item.Type {
	case "income", "expense":
		if item.Category == "" || item.Account == "" {
			return errors.New("Kategorija in račun sta obvezna.")
		}
		if item.Type == "expense" && item.SharedExpense {
			if item.ReimbursementAmount < 0 || item.ReimbursementAmount > item.Amount {
				return errors.New("Povračilo mora biti med 0 in zneskom odhodka.")
			}
			if item.ReimbursementAmount > 0 && item.ReimbursementAccount == "" {
				return errors.New("Izberi račun, na katerega si prejel povračilo.")
			}
		}
		if item.Type == "expense" && len(item.CategorySplits) > 0 {
			total := Money(0)
			for _, split := range item.CategorySplits {
				if split.Category == "" || split.Amount <= 0 {
					return errors.New("Vsaka razčlenjena kategorija potrebuje ime in znesek večji od 0.")
				}
				total += split.Amount
			}
			if total != netExpense(item) {
				return errors.New("Vsota razčlenjenih kategorij mora biti enaka tvojemu dejanskemu strošku.")
			}
		}
		return nil
	case "transfer":
		if item.FromAccount == "" || item.ToAccount == "" {
			return errors.New("Pri prenosu sta izvorni in ciljni račun obvezna.")
		}
		if item.FromAccount == item.ToAccount {
			return errors.New("Izvorni in ciljni račun morata biti različna.")
		}
		return nil
	case "investment":
		if item.ToAccount == "" || item.Asset == "" {
			return errors.New("Portfelj in instrument sta obvezna.")
		}
		switch item.InvestmentSource {
		case "saveback":
			if item.FromAccount != "" {
				return errors.New("Saveback nima odliva z denarnega računa.")
			}
		case "monthly_plan", "round_up", "manual":
			if item.FromAccount == "" {
				return errors.New("Za to vrsto naložbe je izvorni račun obvezen.")
			}
			if item.FromAccount == item.ToAccount {
				return errors.New("Izvorni račun in portfelj morata biti različna.")
			}
		default:
			return errors.New("Izvor naložbe ni podprt.")
		}
		if item.Quantity < 0 || item.UnitPrice < 0 || item.Fee < 0 {
			return errors.New("Količina, cena in strošek ne smejo biti negativni.")
		}
		return nil
	default:
		return fmt.Errorf("tip %q ni podprt", item.Type)
	}
}

func netExpense(item Transaction) Money {
	if item.Type == "expense" && item.SharedExpense {
		return item.Amount - item.ReimbursementAmount
	}
	return item.Amount
}

func expenseCategoryAmounts(item Transaction) map[string]Money {
	if item.Type != "expense" {
		return nil
	}
	if len(item.CategorySplits) == 0 || item.Amount == 0 {
		return map[string]Money{item.Category: netExpense(item)}
	}
	result := make(map[string]Money, len(item.CategorySplits))
	for _, split := range item.CategorySplits {
		result[split.Category] += split.Amount
	}
	return result
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
