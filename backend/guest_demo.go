package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	guestUsername    = "guest"
	guestDemoVersion = "2"
)

func isGuestUsername(username string) bool { return username == guestUsername }

func (s *memoryStore) isReadOnlyGuest() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return isGuestUsername(s.profile.Username)
}

// ensureGuestDemoUser creates one isolated, deliberately fictional profile.
// Bumping guestDemoVersion safely rebuilds only this disposable demo dataset.
func (s *memoryStore) ensureGuestDemoUser(ctx context.Context) error {
	if !guestEnabled() {
		// Only fictional data; the profile is created again when it is enabled.
		_, err := s.database.ExecContext(ctx, `DELETE FROM users WHERE username=?`, guestUsername)
		return err
	}
	var existing int
	if err := s.database.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE username=?", guestUsername).Scan(&existing); err != nil {
		return err
	}
	language, _ := defaultLanguage()
	var version string
	err := s.database.QueryRowContext(ctx, `SELECT metadata_value FROM schema_metadata WHERE metadata_key='guest_demo_version'`).Scan(&version)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if existing > 0 && version == guestDemoVersion {
		_, err := s.database.ExecContext(ctx, `UPDATE users SET is_admin=FALSE, language=? WHERE username=?`, language, guestUsername)
		return err
	}

	password, err := passwordHash("guest")
	if err != nil {
		return err
	}
	// Negative IDs keep immutable demo data out of the positive ID ranges used
	// by every real user, whose in-memory counters are user-scoped.
	const userID int64 = -1
	const accountID int64 = -100
	const categoryID int64 = -200
	const assetID int64 = -300
	const recurringID int64 = -400
	var transactionID int64 = -1000

	tx, err := s.database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	fail := func(err error) error { _ = tx.Rollback(); return err }
	if existing > 0 {
		if _, err = tx.ExecContext(ctx, `DELETE FROM users WHERE username=?`, guestUsername); err != nil {
			return fail(err)
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO users (id,username,display_name,initials,default_currency,language,timezone,is_admin,password_hash) VALUES (?,?,?,?,?,?,?,FALSE,?)`, userID, guestUsername, "Demo uporabnik", "DU", "EUR", language, "Europe/Ljubljana", password); err != nil {
		return fail(err)
	}

	accounts := []Account{
		{ID: accountID, Name: "Glavni račun", Type: "bank", Currency: "EUR", Active: true, Order: 1},
		{ID: accountID + 1, Name: "Demo Cash", Type: "bank", Currency: "EUR", Active: true, Order: 2},
		{ID: accountID + 2, Name: "Demo Portfolio", Type: "investment", Currency: "EUR", Active: true, Order: 3},
	}
	for _, account := range accounts {
		if _, err = tx.ExecContext(ctx, `INSERT INTO accounts (id,user_id,name,type,currency,opening_balance,tracking_from,active,sort_order) VALUES (?,?,?,?,?,?,?,?,?)`, account.ID, userID, account.Name, account.Type, account.Currency, 0, "2024-01-01", true, account.Order); err != nil {
			return fail(err)
		}
	}

	categories := []Category{
		{ID: categoryID, Name: "Prihodek", Type: "income", Color: "#16a072", Active: true, Order: 1},
		{ID: categoryID + 1, Name: "Dom", Type: "expense", Color: "#8b5cf6", Active: true, Order: 2},
		{ID: categoryID + 2, Name: "Živila", Type: "expense", Color: "#22a06b", Active: true, Order: 3},
		{ID: categoryID + 3, Name: "Prevoz", Type: "expense", Color: "#0ea5e9", Active: true, Order: 4},
		{ID: categoryID + 4, Name: "Položnice", Type: "expense", Color: "#64748b", Active: true, Order: 5},
		{ID: categoryID + 5, Name: "Naročnine", Type: "expense", Color: "#64748b", Active: true, Order: 6},
		{ID: categoryID + 6, Name: "Prosti čas", Type: "expense", Color: "#f97316", Active: true, Order: 7},
		{ID: categoryID + 7, Name: "Zdravje", Type: "expense", Color: "#ec4899", Active: true, Order: 8},
		{ID: categoryID + 8, Name: "Potovanja", Type: "expense", Color: "#14b8a6", Active: true, Order: 9},
		{ID: categoryID + 9, Name: "Darila", Type: "expense", Color: "#d946ef", Active: true, Order: 10},
		{ID: categoryID + 10, Name: "Naložbe", Type: "investment", Color: "#2563eb", Active: true, Order: 11, System: true},
		{ID: categoryID + 11, Name: "Prenos", Type: "transfer", Color: "#475569", Active: true, Order: 12, System: true},
	}
	for _, category := range categories {
		if _, err = tx.ExecContext(ctx, `INSERT INTO categories (id,user_id,name,type,color,active,sort_order,is_system) VALUES (?,?,?,?,?,?,?,?)`, category.ID, userID, category.Name, category.Type, category.Color, true, category.Order, category.System); err != nil {
			return fail(err)
		}
	}
	asset := Asset{ID: assetID, Name: "Demo Global ETF", Symbol: "DGET", ISIN: "DEMO00000001", Currency: "EUR", Active: true, Provider: "Demo Markets", AssetClass: "Delniški ETF", Market: "Global", DistributionPolicy: "Akumulacijski", ExpenseRatio: 0.18, RiskLevel: 4, CurrentValue: moneyFromFloat(34886.40), CurrentUnits: 329.4, AverageBuyIn: 100, ValuationDate: "2026-10-21", ValuationSource: "Namišljen podatek"}
	if _, err = tx.ExecContext(ctx, `INSERT INTO assets (id,user_id,name,symbol,isin,currency,active,provider,asset_class,market,distribution_policy,expense_ratio,risk_level,current_value,current_units,average_buy_in,valuation_date,valuation_source,catalog_only) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, asset.ID, userID, asset.Name, asset.Symbol, asset.ISIN, asset.Currency, true, asset.Provider, asset.AssetClass, asset.Market, asset.DistributionPolicy, asset.ExpenseRatio, asset.RiskLevel, asset.CurrentValue, asset.CurrentUnits, asset.AverageBuyIn, asset.ValuationDate, asset.ValuationSource, false); err != nil {
		return fail(err)
	}

	for _, item := range []RecurringTransaction{
		{ID: recurringID, Name: "Najemnina", Type: "expense", Amount: moneyFromFloat(1450), DayOfMonth: 6, Category: "Dom", Account: "Glavni račun", Active: true, StartMonth: "2024-01", LastGeneratedMonth: "2026-10"},
		{ID: recurringID + 1, Name: "Demo investing plan", Type: "investment", Amount: moneyFromFloat(900), DayOfMonth: 22, Category: "Naložbe", Account: "Demo Cash", Active: true, StartMonth: "2024-01", LastGeneratedMonth: "2026-10", InvestmentSource: "monthly_plan", Asset: asset.Name, FromAccount: "Demo Cash", ToAccount: "Demo Portfolio"},
	} {
		if _, err = tx.ExecContext(ctx, `INSERT INTO recurring_transactions (id,user_id,name,type,amount,day_of_month,category_name,account_name,active,start_month,last_generated_month,investment_source,asset_name,from_account_name,to_account_name) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, item.ID, userID, item.Name, item.Type, item.Amount, item.DayOfMonth, item.Category, item.Account, item.Active, item.StartMonth, item.LastGeneratedMonth, item.InvestmentSource, item.Asset, item.FromAccount, item.ToAccount); err != nil {
			return fail(err)
		}
	}

	insert := func(date, kind, category, account, from, to, investmentSource, note string, amount, quantity float64) error {
		stamp := time.Date(2026, time.October, 21, 12, 0, 0, 0, time.UTC)
		_, err := tx.ExecContext(ctx, `INSERT INTO transactions (id,user_id,external_id,transaction_date,type,category_name,account_name,from_account_name,to_account_name,investment_source,asset_name,asset_isin,asset_class,quantity,unit_price,fee,note,amount,currency,source,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, transactionID, userID, fmt.Sprintf("guest:%d", transactionID), date, kind, category, account, from, to, func() string {
			if kind == "investment" {
				return investmentSource
			}
			return ""
		}(), func() string {
			if kind == "investment" {
				return asset.Name
			}
			return ""
		}(), func() string {
			if kind == "investment" {
				return asset.ISIN
			}
			return ""
		}(), func() string {
			if kind == "investment" {
				return asset.AssetClass
			}
			return ""
		}(), quantity, func() float64 {
			if kind == "investment" {
				return 100
			}
			return 0
		}(), 0, note, moneyFromFloat(amount), "EUR", "guest_demo", stamp, stamp)
		transactionID++
		return err
	}
	salary := []float64{4800, 4950, 5050, 4900, 5100, 5000, 4850, 5100, 4950, 5000, 5050, 5250}
	groceries := []float64{590, 640, 615, 690, 625, 710, 680, 735, 650, 625, 700, 820}
	utilities := []float64{280, 260, 230, 195, 175, 165, 170, 180, 205, 225, 250, 295}
	transport := []float64{150, 175, 140, 210, 165, 190, 220, 145, 180, 155, 205, 170}
	leisure := []float64{240, 190, 310, 420, 365, 520, 460, 580, 275, 340, 390, 610}
	health := []float64{40, 0, 85, 55, 0, 120, 45, 0, 95, 210, 65, 30}
	investments := []float64{800, 900, 1050, 750, 1100, 950, 700, 650, 1050, 1200, 900, 1250}
	roundUps := []float64{18.40, 24.70, 17.80, 31.20, 22.60, 35.10, 28.90, 41.30, 19.50, 27.80, 23.40, 38.60}
	for year := 2024; year <= 2026; year++ {
		lastMonth := 12
		if year == 2026 {
			lastMonth = 10
		}
		for month := 1; month <= lastMonth; month++ {
			prefix := fmt.Sprintf("%04d-%02d", year, month)
			index := month - 1
			for _, row := range []struct {
				day                                                       int
				kind, category, account, from, to, investmentSource, note string
				amount, quantity                                          float64
			}{
				{5, "income", "Prihodek", "Glavni račun", "", "", "", "Plača", salary[index], 0},
				{6, "expense", "Dom", "Glavni račun", "", "", "", "Najemnina", 1450, 0},
				{8, "expense", "Položnice", "Glavni račun", "", "", "", "Položnice", utilities[index], 0},
				{10, "expense", "Živila", "Glavni račun", "", "", "", "Nakup živil", groceries[index], 0},
				{12, "expense", "Prevoz", "Glavni račun", "", "", "", "Prevoz", transport[index], 0},
				{15, "expense", "Naročnine", "Glavni račun", "", "", "", "Naročnine", 65, 0},
				{18, "expense", "Prosti čas", "Glavni račun", "", "", "", "Prosti čas", leisure[index], 0},
				{20, "expense", "Zdravje", "Glavni račun", "", "", "", "Zdravje", health[index], 0},
				{21, "transfer", "Prenos", "Glavni račun", "Glavni račun", "Demo Cash", "", "Prenos na naložbeni račun", investments[index] + roundUps[index] + 100, 0},
				{22, "investment", "Naložbe", "Demo Cash", "Demo Cash", "Demo Portfolio", "monthly_plan", "Demo investing plan", investments[index], investments[index] / 100},
				{24, "investment", "Naložbe", "Demo Cash", "Demo Cash", "Demo Portfolio", "round_up", "Round-up", roundUps[index], roundUps[index] / 100},
			} {
				if err = insert(fmt.Sprintf("%s-%02d", prefix, row.day), row.kind, row.category, row.account, row.from, row.to, row.investmentSource, row.note, row.amount, row.quantity); err != nil {
					return fail(err)
				}
			}
			if month == 7 {
				if err = insert(fmt.Sprintf("%s-26", prefix), "expense", "Potovanja", "Glavni račun", "", "", "", "Poletne počitnice", 1250+float64((year-2024)*150), 0); err != nil {
					return fail(err)
				}
			}
			if month == 12 {
				if err = insert(fmt.Sprintf("%s-18", prefix), "expense", "Darila", "Glavni račun", "", "", "", "Praznična darila", 420+float64((year-2024)*40), 0); err != nil {
					return fail(err)
				}
			}
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO schema_metadata (metadata_key,metadata_value) VALUES ('guest_demo_version',?) ON DUPLICATE KEY UPDATE metadata_value=VALUES(metadata_value)`, guestDemoVersion); err != nil {
		return fail(err)
	}
	return tx.Commit()
}

func (s *memoryStore) blockGuestWrite(w http.ResponseWriter) bool {
	if !s.isReadOnlyGuest() {
		return false
	}
	writeError(w, 403, "Demo profil je samo za ogled.")
	return true
}
