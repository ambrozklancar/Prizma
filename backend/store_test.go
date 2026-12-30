package main

const testAdminUsername = "skrbnik"

// newTestStore has more accounts, categories and instruments than a new profile,
// including the names that the bank imports recognise.
func newTestStore() *memoryStore {
	store := &memoryStore{
		nextID:          1,
		nextAssetID:     8,
		nextCategoryID:  16,
		nextRecurringID: 1,
		nextFuelPriceID: 1,
		nextDebtID:      1,
		profile:         UserProfile{ID: 1, Username: testAdminUsername, DisplayName: "Skrbnik", Initials: "SK", DefaultCurrency: "EUR", Language: "sl", Timezone: "Europe/Ljubljana", IsAdmin: true},
		logins:          newLoginLimiter(),
		accounts: []Account{
			{ID: 1, Name: "Gotovina", Type: "cash", Currency: "EUR", Active: true, Order: 1},
			{ID: 2, Name: "OTP", Type: "bank", Currency: "EUR", Active: true, Order: 2},
			{ID: 3, Name: "Revolut", Type: "bank", Currency: "EUR", Active: true, Order: 3},
			{ID: 4, Name: "Broker Cash", Type: "bank", Currency: "EUR", Active: true, Order: 4},
			{ID: 5, Name: "Portfolio", Type: "investment", Currency: "EUR", Active: true, Order: 5},
		},
		assets: []Asset{
			{ID: 1, Name: "All-World ETF", Symbol: "LYY0", ISIN: "LU1829220216", Currency: "EUR", Active: true, Provider: "Amundi", AssetClass: "Delniški UCITS ETF", Market: "MSCI ACWI · razviti in rastoči trgi", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.45, RiskLevel: 4},
			{ID: 3, Name: "Vanguard FTSE All-World UCITS ETF (Acc)", Symbol: "VWCE", ISIN: "IE00BK5BQT80", Currency: "EUR", Active: true, Provider: "Vanguard", AssetClass: "Delniški UCITS ETF", Market: "FTSE All-World", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.22, RiskLevel: 6, CatalogOnly: true},
			{ID: 4, Name: "iShares Core MSCI World UCITS ETF (Acc)", Symbol: "EUNL", ISIN: "IE00B4L5Y983", Currency: "EUR", Active: true, Provider: "iShares", AssetClass: "Delniški UCITS ETF", Market: "MSCI World", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.20, RiskLevel: 6, CatalogOnly: true},
			{ID: 5, Name: "iShares Core S&P 500 UCITS ETF (Acc)", Symbol: "SXR8", ISIN: "IE00B5BMR087", Currency: "EUR", Active: true, Provider: "iShares", AssetClass: "Delniški UCITS ETF", Market: "S&P 500", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.07, RiskLevel: 6, CatalogOnly: true},
			{ID: 6, Name: "Vanguard FTSE All-World UCITS ETF (Dist)", Symbol: "VWRL", ISIN: "IE00B3RBWM25", Currency: "EUR", Active: true, Provider: "Vanguard", AssetClass: "Delniški UCITS ETF", Market: "FTSE All-World", DistributionPolicy: "Distribucijski", ExpenseRatio: 0.22, RiskLevel: 6, CatalogOnly: true},
			{ID: 7, Name: "SPDR MSCI ACWI IMI UCITS ETF (Acc)", Symbol: "SPYI", ISIN: "IE00B3YLTY66", Currency: "EUR", Active: true, Provider: "SPDR", AssetClass: "Delniški UCITS ETF", Market: "MSCI ACWI IMI", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.17, RiskLevel: 6, CatalogOnly: true},
		},
		recurring: []RecurringTransaction{},
		categories: []Category{
			{ID: 1, Name: "Prihodek", Type: "income", Color: "#16a072", Active: true, Order: 1},
			{ID: 2, Name: "Avto", Type: "expense", Color: "#f97316", Active: true, Order: 2},
			{ID: 3, Name: "Dom", Type: "expense", Color: "#8b5cf6", Active: true, Order: 3},
			{ID: 4, Name: "Živila", Type: "expense", Color: "#22a06b", Active: true, Order: 4},
			{ID: 5, Name: "Malica", Type: "expense", Color: "#eab308", Active: true, Order: 5},
			{ID: 6, Name: "Osebna nega", Type: "expense", Color: "#ec4899", Active: true, Order: 6},
			{ID: 7, Name: "Restavracije", Type: "expense", Color: "#ef4444", Active: true, Order: 7},
			{ID: 8, Name: "Potovanja", Type: "expense", Color: "#0ea5e9", Active: true, Order: 8},
			{ID: 9, Name: "Zabava", Type: "expense", Color: "#6366f1", Active: true, Order: 9},
			{ID: 10, Name: "Darila", Type: "expense", Color: "#d946ef", Active: true, Order: 10},
			{ID: 11, Name: "Naročnine", Type: "expense", Color: "#64748b", Active: true, Order: 11},
			{ID: 12, Name: "Naložbe", Type: "investment", Color: "#2563eb", Active: true, Order: 12, System: true},
			{ID: 13, Name: "Prenos", Type: "transfer", Color: "#475569", Active: true, Order: 13, System: true},
			{ID: 14, Name: "Obresti", Type: "income", Color: "#0f9f76", Active: true, Order: 14},
			{ID: 15, Name: "Drugo", Type: "expense", Color: "#94a3b8", Active: true, Order: 15},
		},
		transactions: []Transaction{},
	}

	store.recalculateBalancesLocked()

	return store
}
