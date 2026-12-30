package main

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

//go:embed migrations/001_initial_schema.sql
var initialSchema string

// enableMySQLPersistence makes MySQL the source of truth while preserving the
// existing HTTP handlers and their response formats. The in-memory structure is
// only a short-lived working copy for one API request.
func (s *memoryStore) enableMySQLPersistence(dsn string) (err error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("open MySQL: %w", err)
	}
	defer func() {
		if err != nil { // The caller tries again with a new connection.
			_ = db.Close()
			s.database = nil
		}
	}()
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("connect to MySQL: %w", err)
	}
	if err := applySQLStatements(ctx, db, initialSchema); err != nil {
		return fmt.Errorf("create MySQL schema: %w", err)
	}
	if err := ensureAuthenticationSchema(ctx, db); err != nil {
		return fmt.Errorf("upgrade user schema: %w", err)
	}
	if err := ensureFuelPriceSchema(ctx, db); err != nil {
		return fmt.Errorf("upgrade fuel price schema: %w", err)
	}
	if err := ensureSharedExpenseSchema(ctx, db); err != nil {
		return fmt.Errorf("upgrade shared expense schema: %w", err)
	}
	s.database, s.persisted = db, nil

	var users int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		return err
	}
	if users == 0 {
		username, hash, err := initialAdmin()
		if err != nil {
			return err
		}
		id := s.profile.ID
		s.profile = starterProfile(username)
		s.profile.ID, s.profile.IsAdmin, s.profile.PasswordHash = id, true, hash
		s.recalculateBalancesLocked()
		if err := s.saveMySQL(); err != nil {
			return fmt.Errorf("seed MySQL database: %w", err)
		}
		if err := s.importInitialJSONIfNeeded(ctx); err != nil {
			return err
		}
	} else if err := s.loadMySQL(); err != nil {
		return err
	}
	if err := s.ensureInitialAdminPassword(ctx); err != nil {
		return err
	}
	if err := s.ensureGuestDemoUser(ctx); err != nil {
		return fmt.Errorf("seed guest demo user: %w", err)
	}
	if err := ensureMissingSystemCategories(ctx, db); err != nil {
		return fmt.Errorf("seed missing system categories: %w", err)
	}
	if err := s.loadMySQL(); err != nil {
		return err
	}
	return s.importInitialJSONIfNeeded(ctx)
}

func ensureMissingSystemCategories(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `SELECT id FROM users WHERE username <> ? ORDER BY id`, guestUsername)
	if err != nil {
		return err
	}
	userIDs := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		userIDs = append(userIDs, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, userID := range userIDs {
		for _, category := range []Category{
			{Name: "Naložba", Type: "investment", Color: "#2563eb", Active: true, System: true},
			{Name: "Prenos", Type: "transfer", Color: "#475569", Active: true, System: true},
		} {
			var exists int
			if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories WHERE user_id=? AND type=?`, userID, category.Type).Scan(&exists); err != nil {
				return err
			}
			if exists != 0 {
				continue
			}
			id, err := nextDatabaseID(ctx, db, "categories")
			if err != nil {
				return err
			}
			var order int
			if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(sort_order),0)+1 FROM categories WHERE user_id=?`, userID).Scan(&order); err != nil {
				return err
			}
			if _, err := db.ExecContext(ctx, `INSERT INTO categories (id,user_id,name,type,color,active,sort_order,is_system) VALUES (?,?,?,?,?,TRUE,?,TRUE)`, id, userID, category.Name, category.Type, category.Color, order); err != nil {
				return err
			}
		}
	}
	return nil
}

func ensureSharedExpenseSchema(ctx context.Context, db *sql.DB) error {
	columns := []struct{ name, definition string }{
		{"shared_expense", "BOOLEAN NOT NULL DEFAULT FALSE"},
		{"reimbursement_amount", "DECIMAL(16,2) NOT NULL DEFAULT 0"},
		{"reimbursement_account_name", "VARCHAR(150) NOT NULL DEFAULT ''"},
		{"category_splits", "JSON NULL"},
	}
	for _, column := range columns {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name='transactions' AND column_name=?`, column.name).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			if _, err := db.ExecContext(ctx, "ALTER TABLE transactions ADD COLUMN "+column.name+" "+column.definition); err != nil {
				return err
			}
		}
	}
	return nil
}

// importInitialJSONIfNeeded handles the case where MySQL finished its initial
// setup after the first backend attempt. A metadata marker makes the operation
// safe across restarts and prevents duplicate historical transactions.
func (s *memoryStore) importInitialJSONIfNeeded(ctx context.Context) error {
	path := strings.TrimSpace(os.Getenv("DASHBOARD_IMPORT_FILE"))
	if path == "" {
		return nil
	}
	var completed int
	if err := s.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_metadata WHERE metadata_key = 'initial_json_import'`).Scan(&completed); err != nil {
		return err
	}
	if completed > 0 {
		return nil
	}

	s.mu.RLock()
	hasTransactions := len(s.transactions) > 0
	s.mu.RUnlock()
	if hasTransactions {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		fmt.Printf("initial JSON import skipped: cannot open %s: %v\n", path, err)
		return nil
	}
	defer file.Close()
	var imported []Transaction
	if err := json.NewDecoder(file).Decode(&imported); err != nil {
		fmt.Printf("initial JSON import skipped: cannot parse %s: %v\n", path, err)
		return nil
	}
	if len(imported) == 0 {
		fmt.Printf("initial JSON import skipped: %s contains no transactions\n", path)
		return nil
	}

	s.mu.Lock()
	s.transactions = imported
	s.nextID = nextTransactionID(imported)
	s.recalculateBalancesLocked()
	s.mu.Unlock()
	if err := s.saveMySQL(); err != nil {
		return fmt.Errorf("save initial JSON import: %w", err)
	}
	if _, err := s.database.ExecContext(ctx, `INSERT INTO schema_metadata (metadata_key, metadata_value) VALUES ('initial_json_import', ?)`, path); err != nil {
		return err
	}
	fmt.Printf("initial JSON import completed: %d transactions from %s\n", len(imported), path)
	return nil
}

func applySQLStatements(ctx context.Context, db *sql.DB, script string) error {
	for _, statement := range strings.Split(script, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func nextTransactionID(items []Transaction) int64 {
	next := int64(1)
	for _, item := range items {
		if item.ID >= next {
			next = item.ID + 1
		}
	}
	return next
}

func (s *memoryStore) withMySQL(next http.Handler) http.Handler {
	if s.database == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/health", "/api/auth/options", "/api/auth/login", "/api/auth/logout":
			next.ServeHTTP(w, r)
			return
		case "/api/shortcut/transactions":
			// This endpoint authenticates its own bearer key and activates the key owner.
			next.ServeHTTP(w, r)
			return
		}
		userID, err := s.userIDFromSession(r)
		if err != nil {
			fmt.Printf("check session: %v\n", err)
			writeError(w, http.StatusServiceUnavailable, "Podatkovna baza trenutno ni dosegljiva. Poskusi znova.")
			return
		}
		if userID == 0 {
			writeError(w, http.StatusUnauthorized, "Prijavi se za dostop do podatkov.")
			return
		}
		// The body is received before the lock and the answer is sent after it, so
		// a slow connection of one client cannot block the others.
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeError(w, http.StatusRequestEntityTooLarge, "Zahteva je prevelika ali je bila prekinjena.")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		s.serveUser(userID, r, next).flush(w)
	})
}

// serveUser runs one request on the working copy of the user. One copy is kept
// in memory; serialising requests here prevents two signed-in users from ever
// observing each other's data. MySQL remains the durable source of truth, the
// copy is a read cache for the single API instance.
func (s *memoryStore) serveUser(userID int64, r *http.Request, next http.Handler) *responseBuffer {
	s.databaseMu.Lock()
	defer s.databaseMu.Unlock()
	buffer := newResponseBuffer()
	fail := func(action, message string, err error) *responseBuffer {
		fmt.Printf("%s for user %d: %v\n", action, userID, err)
		failure := newResponseBuffer()
		writeError(failure, http.StatusInternalServerError, message)
		return failure
	}
	if err := s.activateMySQLUser(userID); err != nil {
		return fail("load data", "Uporabniških podatkov ni bilo mogoče naložiti.", err)
	}
	isWrite := r.Method != http.MethodGet && r.Method != http.MethodHead
	if isWrite && s.blockGuestWrite(buffer) {
		return buffer
	}
	s.mu.RLock()
	userTimezone := s.profile.Timezone
	s.mu.RUnlock()
	userNow := time.Now()
	if location, err := time.LoadLocation(userTimezone); err == nil {
		userNow = userNow.In(location)
	}
	if s.materializeRecurring(userNow) {
		if err := s.saveMySQL(); err != nil {
			s.reloadUserAfterSaveFailure(userID)
			return fail("save recurring", "Mesečnega urnika ni bilo mogoče shraniti.", err)
		}
	}
	next.ServeHTTP(buffer, r)
	if !isWrite || !needsSnapshotSave(r) {
		return buffer
	}
	if buffer.status >= 400 {
		s.reloadUserAfterSaveFailure(userID)
		return buffer
	}
	if err := s.saveMySQL(); err != nil {
		s.reloadUserAfterSaveFailure(userID)
		return fail("save changes", "Spremembe ni bilo mogoče shraniti. Poskusi znova.", err)
	}
	return buffer
}

func (s *memoryStore) reloadUserAfterSaveFailure(userID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.loadMySQLForUser(ctx, userID); err != nil {
		fmt.Printf("reload MySQL user %d after failed write: %v\n", userID, err)
		s.mu.Lock()
		s.activeUserID = 0
		s.mu.Unlock()
	}
}

func (s *memoryStore) loadMySQL() error {
	if s.database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var userID int64
	err := s.database.QueryRowContext(ctx, `SELECT id FROM users WHERE username <> ? ORDER BY id LIMIT 1`, guestUsername).Scan(&userID)
	if err != nil {
		return err
	}
	return s.loadMySQLForUser(ctx, userID)
}

func (s *memoryStore) loadMySQLForUser(ctx context.Context, userID int64) error {
	profile := UserProfile{}
	var importSettings sql.NullString
	err := s.database.QueryRowContext(ctx, `SELECT id, username, display_name, initials, default_currency, language, timezone, is_admin, password_hash, import_settings FROM users WHERE id=?`, userID).Scan(
		&profile.ID, &profile.Username, &profile.DisplayName, &profile.Initials, &profile.DefaultCurrency, &profile.Language, &profile.Timezone, &profile.IsAdmin, &profile.PasswordHash, &importSettings,
	)
	if err != nil {
		return err
	}
	if importSettings.Valid {
		if err := json.Unmarshal([]byte(importSettings.String), &profile.ImportSettings); err != nil {
			return fmt.Errorf("read import settings: %w", err)
		}
	}
	accounts, err := loadAccounts(ctx, s.database, profile.ID)
	if err != nil {
		return err
	}
	categories, err := loadCategories(ctx, s.database, profile.ID)
	if err != nil {
		return err
	}
	assets, err := loadAssets(ctx, s.database, profile.ID)
	if err != nil {
		return err
	}
	recurring, err := loadRecurring(ctx, s.database, profile.ID)
	if err != nil {
		return err
	}
	transactions, err := loadTransactions(ctx, s.database, profile.ID)
	if err != nil {
		return err
	}
	debts, err := loadDebts(ctx, s.database, profile.ID)
	if err != nil {
		return err
	}
	fuel, err := loadFuelPrices(ctx, s.database, profile.ID)
	if err != nil {
		return err
	}
	// IDs are primary keys for the entire database, not just one user.  Loading
	// only this user's rows and deriving the next ID from that subset caused a
	// second user to reuse IDs already owned by the first user.
	nextTransactionID, err := nextDatabaseID(ctx, s.database, "transactions")
	if err != nil {
		return err
	}
	nextAssetID, err := nextDatabaseID(ctx, s.database, "assets")
	if err != nil {
		return err
	}
	nextCategoryID, err := nextDatabaseID(ctx, s.database, "categories")
	if err != nil {
		return err
	}
	nextRecurringID, err := nextDatabaseID(ctx, s.database, "recurring_transactions")
	if err != nil {
		return err
	}
	nextDebtID, err := nextDatabaseID(ctx, s.database, "debt_entries")
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.profile, s.accounts, s.categories, s.assets = profile, accounts, categories, assets
	s.recurring, s.transactions, s.fuelPrices, s.debts = recurring, transactions, fuel, debts
	s.nextID = nextTransactionID
	s.nextAssetID, s.nextCategoryID, s.nextRecurringID = nextAssetID, nextCategoryID, nextRecurringID
	s.nextFuelPriceID = nextFuelID(fuel)
	s.nextDebtID = nextDebtID
	s.recalculateBalancesLocked()
	s.activeUserID = 0 // Set only when the stored state is known as well.
	s.mu.Unlock()
	if err := s.rememberPersisted(); err != nil {
		return err
	}
	s.mu.Lock()
	s.activeUserID = userID
	s.mu.Unlock()
	return nil
}

func (s *memoryStore) activateMySQLUser(userID int64) error {
	if s.activeUserID == userID {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.loadMySQLForUser(ctx, userID)
}

func loadAccounts(ctx context.Context, db *sql.DB, userID int64) ([]Account, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name, type, currency, opening_balance, COALESCE(DATE_FORMAT(tracking_from, '%Y-%m-%d'), ''), active, sort_order FROM accounts WHERE user_id=? ORDER BY sort_order, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Account{}
	for rows.Next() {
		var x Account
		if err := rows.Scan(&x.ID, &x.Name, &x.Type, &x.Currency, &x.OpeningBalance, &x.TrackingFrom, &x.Active, &x.Order); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func loadCategories(ctx context.Context, db *sql.DB, userID int64) ([]Category, error) {
	rows, err := db.QueryContext(ctx, `SELECT id,name,type,color,active,sort_order,is_system FROM categories WHERE user_id=? ORDER BY sort_order,id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Category{}
	for rows.Next() {
		var x Category
		if err := rows.Scan(&x.ID, &x.Name, &x.Type, &x.Color, &x.Active, &x.Order, &x.System); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func loadAssets(ctx context.Context, db *sql.DB, userID int64) ([]Asset, error) {
	rows, err := db.QueryContext(ctx, `SELECT id,name,symbol,isin,currency,active,provider,asset_class,market,distribution_policy,expense_ratio,risk_level,current_value,current_units,average_buy_in,COALESCE(DATE_FORMAT(valuation_date, '%Y-%m-%d'), ''),valuation_source,catalog_only,user_id IS NULL FROM assets WHERE user_id=? OR user_id IS NULL ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Asset{}
	for rows.Next() {
		var x Asset
		if err := rows.Scan(&x.ID, &x.Name, &x.Symbol, &x.ISIN, &x.Currency, &x.Active, &x.Provider, &x.AssetClass, &x.Market, &x.DistributionPolicy, &x.ExpenseRatio, &x.RiskLevel, &x.CurrentValue, &x.CurrentUnits, &x.AverageBuyIn, &x.ValuationDate, &x.ValuationSource, &x.CatalogOnly, &x.Shared); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func loadRecurring(ctx context.Context, db *sql.DB, userID int64) ([]RecurringTransaction, error) {
	rows, err := db.QueryContext(ctx, `SELECT id,name,type,amount,day_of_month,category_name,account_name,active,start_month,COALESCE(end_month,''),COALESCE(last_generated_month,''),investment_source,asset_name,from_account_name,to_account_name FROM recurring_transactions WHERE user_id=? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RecurringTransaction{}
	for rows.Next() {
		var x RecurringTransaction
		if err := rows.Scan(&x.ID, &x.Name, &x.Type, &x.Amount, &x.DayOfMonth, &x.Category, &x.Account, &x.Active, &x.StartMonth, &x.EndMonth, &x.LastGeneratedMonth, &x.InvestmentSource, &x.Asset, &x.FromAccount, &x.ToAccount); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func loadDebts(ctx context.Context, db *sql.DB, userID int64) ([]DebtEntry, error) {
	rows, err := db.QueryContext(ctx, `SELECT id,person_name,amount,note,DATE_FORMAT(entry_date,'%Y-%m-%d'),currency,DATE_FORMAT(created_at,'%Y-%m-%dT%H:%i:%sZ') FROM debt_entries WHERE user_id=? ORDER BY entry_date DESC,id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []DebtEntry{}
	for rows.Next() {
		var item DebtEntry
		if err := rows.Scan(&item.ID, &item.Person, &item.Amount, &item.Note, &item.Date, &item.Currency, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func loadTransactions(ctx context.Context, db *sql.DB, userID int64) ([]Transaction, error) {
	rows, err := db.QueryContext(ctx, `SELECT id,external_id,DATE_FORMAT(transaction_date,'%Y-%m-%d'),type,category_name,account_name,from_account_name,to_account_name,investment_source,asset_name,asset_isin,asset_class,quantity,unit_price,fee,note,amount,currency,source,COALESCE(recurring_id,0),shared_expense,reimbursement_amount,reimbursement_account_name,COALESCE(category_splits, JSON_ARRAY()),DATE_FORMAT(created_at,'%Y-%m-%dT%H:%i:%sZ'),DATE_FORMAT(updated_at,'%Y-%m-%dT%H:%i:%sZ') FROM transactions WHERE user_id=? ORDER BY transaction_date DESC,id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Transaction{}
	for rows.Next() {
		var x Transaction
		var splitsJSON []byte
		if err := rows.Scan(&x.ID, &x.ExternalID, &x.Date, &x.Type, &x.Category, &x.Account, &x.FromAccount, &x.ToAccount, &x.InvestmentSource, &x.Asset, &x.AssetISIN, &x.AssetClass, &x.Quantity, &x.UnitPrice, &x.Fee, &x.Note, &x.Amount, &x.Currency, &x.Source, &x.RecurringID, &x.SharedExpense, &x.ReimbursementAmount, &x.ReimbursementAccount, &splitsJSON, &x.CreatedAt, &x.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(splitsJSON, &x.CategorySplits); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func loadFuelPrices(ctx context.Context, db *sql.DB, userID int64) ([]FuelPrice, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, DATE_FORMAT(price_date,'%Y-%m-%d'), petrol_95, diesel, 'gov.si' AS source, 0 AS personal
		FROM fuel_prices WHERE source = 'gov.si'
		UNION ALL
		SELECT -id, DATE_FORMAT(price_date,'%Y-%m-%d'), petrol_95, diesel, 'manual' AS source, 1 AS personal
		FROM manual_fuel_prices WHERE user_id = ?
		ORDER BY 2 DESC, 6 DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []FuelPrice{}
	seenDates := map[string]bool{}
	for rows.Next() {
		var x FuelPrice
		var personal int
		if err := rows.Scan(&x.ID, &x.Date, &x.Petrol95, &x.Diesel, &x.Source, &personal); err != nil {
			return nil, err
		}
		// A personal value replaces the official value for the same date.
		if seenDates[x.Date] {
			continue
		}
		seenDates[x.Date] = true
		items = append(items, x)
	}
	return items, rows.Err()
}

func ensureFuelPriceSchema(ctx context.Context, db *sql.DB) error {
	if err := applySQLStatements(ctx, db, `
		CREATE TABLE IF NOT EXISTS manual_fuel_prices (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			user_id BIGINT NOT NULL,
			price_date DATE NOT NULL,
			petrol_95 DECIMAL(8,3) NOT NULL DEFAULT 0,
			diesel DECIMAL(8,3) NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			UNIQUE KEY manual_fuel_prices_user_date_unique (user_id, price_date),
			CONSTRAINT manual_fuel_prices_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`); err != nil {
		return err
	}

	// Before multi-user support, manually entered rows lived next to GOV.SI rows.
	// Preserve them for the original (first) user, then keep the shared table
	// exclusively for the official feed.
	var firstUserID int64
	if err := db.QueryRowContext(ctx, `SELECT id FROM users ORDER BY id LIMIT 1`).Scan(&firstUserID); err != nil {
		// A newly created database has no user yet. There is no legacy personal
		// fuel-price row to migrate; seeding the first user happens immediately
		// after schema setup.
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO manual_fuel_prices (user_id,price_date,petrol_95,diesel)
		SELECT ?,price_date,petrol_95,diesel FROM fuel_prices WHERE source <> 'gov.si'
		ON DUPLICATE KEY UPDATE petrol_95=VALUES(petrol_95), diesel=VALUES(diesel)`, firstUserID); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `DELETE FROM fuel_prices WHERE source <> 'gov.si'`)
	return err
}

// saveOfficialFuelPrices stores the GOV.SI feed once for the whole instance.
// It deliberately has no user_id: personal prices live in manual_fuel_prices.
func (s *memoryStore) saveOfficialFuelPrices(ctx context.Context, items []FuelPrice) ([]FuelPrice, error) {
	nextID, err := nextDatabaseID(ctx, s.database, "fuel_prices")
	if err != nil {
		return nil, err
	}
	tx, err := s.database.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	fail := func(e error) ([]FuelPrice, error) { _ = tx.Rollback(); return nil, e }
	for index := range items {
		items[index].Source = "gov.si"
		var id int64
		err = tx.QueryRowContext(ctx, `SELECT id FROM fuel_prices WHERE price_date=? AND source='gov.si'`, items[index].Date).Scan(&id)
		if err == sql.ErrNoRows {
			id = nextID
			nextID++
			_, err = tx.ExecContext(ctx, `INSERT INTO fuel_prices (id,price_date,petrol_95,diesel,source) VALUES (?,?,?,?, 'gov.si')`, id, items[index].Date, items[index].Petrol95, items[index].Diesel)
		} else if err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE fuel_prices SET petrol_95=?,diesel=? WHERE id=?`, items[index].Petrol95, items[index].Diesel, id)
		}
		if err != nil {
			return fail(err)
		}
		items[index].ID = id
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *memoryStore) saveManualFuelPrice(ctx context.Context, userID int64, input FuelPrice) (FuelPrice, error) {
	_, err := s.database.ExecContext(ctx, `
		INSERT INTO manual_fuel_prices (user_id,price_date,petrol_95,diesel) VALUES (?,?,?,?)
		ON DUPLICATE KEY UPDATE petrol_95=VALUES(petrol_95),diesel=VALUES(diesel)`, userID, input.Date, input.Petrol95, input.Diesel)
	if err != nil {
		return FuelPrice{}, err
	}
	input.Source = "manual"
	if err := s.database.QueryRowContext(ctx, `SELECT -id FROM manual_fuel_prices WHERE user_id=? AND price_date=?`, userID, input.Date).Scan(&input.ID); err != nil {
		return FuelPrice{}, err
	}
	return input, nil
}

func (s *memoryStore) deleteManualFuelPrice(ctx context.Context, userID, id int64) (bool, error) {
	result, err := s.database.ExecContext(ctx, `DELETE FROM manual_fuel_prices WHERE id=? AND user_id=?`, id, userID)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func (s *memoryStore) reloadFuelPricesForUser(ctx context.Context, userID int64) error {
	items, err := loadFuelPrices(ctx, s.database, userID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.fuelPrices = items
	s.nextFuelPriceID = nextFuelID(items)
	s.mu.Unlock()
	return nil
}

func nextAssetID(items []Asset) int64 {
	n := int64(1)
	for _, x := range items {
		if x.ID >= n {
			n = x.ID + 1
		}
	}
	return n
}
func nextCategoryID(items []Category) int64 {
	n := int64(1)
	for _, x := range items {
		if x.ID >= n {
			n = x.ID + 1
		}
	}
	return n
}
func nextRecurringID(items []RecurringTransaction) int64 {
	n := int64(1)
	for _, x := range items {
		if x.ID >= n {
			n = x.ID + 1
		}
	}
	return n
}
func nextFuelID(items []FuelPrice) int64 {
	n := int64(1)
	for _, x := range items {
		if x.ID >= n {
			n = x.ID + 1
		}
	}
	return n
}

func nullString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
func nullInt(value int64) any {
	if value == 0 {
		return nil
	}
	return value
}
func parseStoredTime(value string) (time.Time, error) {
	if value == "" {
		return time.Now().UTC(), nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

func (s *memoryStore) closeMySQL() error {
	if s.database == nil {
		return nil
	}
	return s.database.Close()
}
