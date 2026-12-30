package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Content of a new profile: the first administrator of an empty database and
// every user the administrator creates later. Existing profiles never change.

func starterAccounts(language string) []Account {
	names := []string{"Gotovina", "Bančni račun", "Naložbe"}
	if language == "en" {
		names = []string{"Cash", "Bank account", "Investments"}
	}
	items := make([]Account, len(names))
	for index, kind := range []string{"cash", "bank", "investment"} {
		items[index] = Account{ID: int64(index + 1), Name: names[index], Type: kind, Currency: "EUR", Active: true, Order: index + 1}
	}
	return items
}

func starterCategories(language string) []Category {
	items := []Category{}
	for _, item := range []struct{ sl, en, kind, color string }{
		{"Prihodek", "Income", "income", "#16a072"},
		{"Živila", "Groceries", "expense", "#22a06b"},
		{"Dom", "Home", "expense", "#8b5cf6"},
		{"Prevoz", "Transport", "expense", "#f97316"},
		{"Restavracije", "Restaurants", "expense", "#ef4444"},
		{"Zdravje", "Health", "expense", "#ec4899"},
		{"Zabava", "Fun", "expense", "#6366f1"},
		{"Naročnine", "Subscriptions", "expense", "#0ea5e9"},
		{"Drugo", "Other", "expense", "#64748b"},
		{"Naložba", "Investment", "investment", "#2563eb"},
		{"Prenos", "Transfer", "transfer", "#475569"},
	} {
		name := item.sl
		if language == "en" {
			name = item.en
		}
		items = append(items, Category{ID: int64(len(items) + 1), Name: name, Type: item.kind, Color: item.color, Active: true, Order: len(items) + 1, System: item.kind == "investment" || item.kind == "transfer"})
	}
	return items
}

// starterAssets are suggestions in the instrument list, not holdings.
func starterAssets() []Asset {
	return []Asset{
		{ID: 1, Name: "Vanguard FTSE All-World UCITS ETF (Acc)", Symbol: "VWCE", ISIN: "IE00BK5BQT80", Currency: "EUR", Active: true, Provider: "Vanguard", AssetClass: "Delniški UCITS ETF", Market: "FTSE All-World", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.22, RiskLevel: 6, CatalogOnly: true},
		{ID: 2, Name: "iShares Core MSCI World UCITS ETF (Acc)", Symbol: "EUNL", ISIN: "IE00B4L5Y983", Currency: "EUR", Active: true, Provider: "iShares", AssetClass: "Delniški UCITS ETF", Market: "MSCI World", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.20, RiskLevel: 6, CatalogOnly: true},
		{ID: 3, Name: "iShares Core S&P 500 UCITS ETF (Acc)", Symbol: "SXR8", ISIN: "IE00B5BMR087", Currency: "EUR", Active: true, Provider: "iShares", AssetClass: "Delniški UCITS ETF", Market: "S&P 500", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.07, RiskLevel: 6, CatalogOnly: true},
		{ID: 4, Name: "Vanguard FTSE All-World UCITS ETF (Dist)", Symbol: "VWRL", ISIN: "IE00B3RBWM25", Currency: "EUR", Active: true, Provider: "Vanguard", AssetClass: "Delniški UCITS ETF", Market: "FTSE All-World", DistributionPolicy: "Distribucijski", ExpenseRatio: 0.22, RiskLevel: 6, CatalogOnly: true},
		{ID: 5, Name: "SPDR MSCI ACWI IMI UCITS ETF (Acc)", Symbol: "SPYI", ISIN: "IE00B3YLTY66", Currency: "EUR", Active: true, Provider: "SPDR", AssetClass: "Delniški UCITS ETF", Market: "MSCI ACWI IMI", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.17, RiskLevel: 6, CatalogOnly: true},
	}
}

// defaultLanguage reads DEFAULT_LANGUAGE (SLO or ENG): the language of the sign-in
// page, of the first user with their accounts and categories, and of the guest.
func defaultLanguage() (string, error) {
	switch strings.ToUpper(strings.TrimSpace(os.Getenv("DEFAULT_LANGUAGE"))) {
	case "", "SLO", "SL":
		return "sl", nil
	case "ENG", "EN":
		return "en", nil
	}
	return "sl", fmt.Errorf("%w: DEFAULT_LANGUAGE mora biti SLO ali ENG (must be SLO or ENG)", errSetup)
}

func starterProfile(username string) UserProfile {
	language, _ := defaultLanguage()
	initials := []rune(username)
	return UserProfile{Username: username, DisplayName: username, Initials: strings.ToUpper(string(initials[:min(3, len(initials))])), DefaultCurrency: "EUR", Language: language, Timezone: "Europe/Ljubljana"}
}

func newMemoryStore() *memoryStore {
	profile := starterProfile("admin")
	profile.ID, profile.IsAdmin = 1, true
	store := &memoryStore{
		profile:         profile,
		logins:          newLoginLimiter(),
		accounts:        starterAccounts(profile.Language),
		categories:      starterCategories(profile.Language),
		assets:          starterAssets(),
		recurring:       []RecurringTransaction{},
		transactions:    []Transaction{},
		nextID:          1,
		nextRecurringID: 1,
		nextFuelPriceID: 1,
		nextDebtID:      1,
	}
	store.nextCategoryID = int64(len(store.categories) + 1)
	store.nextAssetID = int64(len(store.assets) + 1)
	return store
}

// errSetup marks a wrong value in .env. Waiting for MySQL does not help there.
var errSetup = errors.New("nastavitve v .env")

// initialAdmin reads the sign-in of the first user. It is checked before
// anything is written, so a corrected .env starts with an empty database.
func initialAdmin() (username, hash string, err error) {
	username = strings.ToLower(strings.TrimSpace(os.Getenv("INITIAL_ADMIN_USERNAME")))
	if username == "" {
		username = "admin"
	}
	if !validUsername(username) || isGuestUsername(username) {
		return "", "", fmt.Errorf("%w: INITIAL_ADMIN_USERNAME naj vsebuje 3–40 črk brez šumnikov, številk, pik, vezajev ali podčrtajev in ne sme biti %q", errSetup, guestUsername)
	}
	hash, err = initialAdminPasswordHash()
	return username, hash, err
}

func initialAdminPasswordHash() (string, error) {
	password := os.Getenv("INITIAL_ADMIN_PASSWORD")
	if strings.HasPrefix(password, "CHANGE-ME") {
		return "", fmt.Errorf("%w: zamenjaj vzorčno vrednost INITIAL_ADMIN_PASSWORD", errSetup)
	}
	if validatePassword(password) != nil {
		return "", fmt.Errorf("%w: INITIAL_ADMIN_PASSWORD mora imeti od %d do %d znakov", errSetup, minPasswordLength, maxPasswordLength)
	}
	return passwordHash(password)
}
