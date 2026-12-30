package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// storedRow holds the column values of one record in the order of its table.
type storedRow struct {
	id     int64
	values []any
}

type storedTable struct {
	name    string
	columns []string
	rows    []storedRow
}

// persistedState describes what MySQL holds for the loaded user: for every
// table the stored values of each record by its ID. A save compares the working
// copy with it and writes only the differences.
type persistedState struct {
	userID  int64
	profile string
	tables  map[string]map[int64]string
}

// userTables lists the user's records with the tables other tables refer to first.
func (s *memoryStore) userTables() ([]storedTable, error) {
	accounts := storedTable{name: "accounts", columns: []string{"name", "type", "currency", "opening_balance", "tracking_from", "active", "sort_order"}}
	for _, x := range s.accounts {
		accounts.rows = append(accounts.rows, storedRow{x.ID, []any{x.Name, x.Type, x.Currency, x.OpeningBalance, nullString(x.TrackingFrom), x.Active, x.Order}})
	}
	categories := storedTable{name: "categories", columns: []string{"name", "type", "color", "active", "sort_order", "is_system"}}
	for _, x := range s.categories {
		categories.rows = append(categories.rows, storedRow{x.ID, []any{x.Name, x.Type, x.Color, x.Active, x.Order, x.System}})
	}
	assets := storedTable{name: "assets", columns: []string{"name", "symbol", "isin", "currency", "active", "provider", "asset_class", "market", "distribution_policy", "expense_ratio", "risk_level", "current_value", "current_units", "average_buy_in", "valuation_date", "valuation_source", "catalog_only"}}
	for _, x := range s.assets {
		if x.Shared {
			continue // Shared catalog rows have no owner and are never written here.
		}
		assets.rows = append(assets.rows, storedRow{x.ID, []any{x.Name, x.Symbol, x.ISIN, x.Currency, x.Active, x.Provider, x.AssetClass, x.Market, x.DistributionPolicy, x.ExpenseRatio, x.RiskLevel, x.CurrentValue, x.CurrentUnits, x.AverageBuyIn, nullString(x.ValuationDate), x.ValuationSource, x.CatalogOnly}})
	}
	recurring := storedTable{name: "recurring_transactions", columns: []string{"name", "type", "amount", "day_of_month", "category_name", "account_name", "active", "start_month", "end_month", "last_generated_month", "investment_source", "asset_name", "from_account_name", "to_account_name"}}
	for _, x := range s.recurring {
		recurring.rows = append(recurring.rows, storedRow{x.ID, []any{x.Name, x.Type, x.Amount, x.DayOfMonth, x.Category, x.Account, x.Active, x.StartMonth, nullString(x.EndMonth), nullString(x.LastGeneratedMonth), x.InvestmentSource, x.Asset, x.FromAccount, x.ToAccount}})
	}
	transactions := storedTable{name: "transactions", columns: []string{"external_id", "transaction_date", "type", "category_name", "account_name", "from_account_name", "to_account_name", "investment_source", "asset_name", "asset_isin", "asset_class", "quantity", "unit_price", "fee", "note", "amount", "currency", "source", "recurring_id", "shared_expense", "reimbursement_amount", "reimbursement_account_name", "category_splits", "created_at", "updated_at"}}
	for _, x := range s.transactions {
		created, err := parseStoredTime(x.CreatedAt)
		if err != nil {
			return nil, err
		}
		updated, err := parseStoredTime(x.UpdatedAt)
		if err != nil {
			return nil, err
		}
		var splits any
		if len(x.CategorySplits) > 0 {
			encoded, err := json.Marshal(x.CategorySplits)
			if err != nil {
				return nil, err
			}
			splits = string(encoded)
		}
		transactions.rows = append(transactions.rows, storedRow{x.ID, []any{x.ExternalID, x.Date, x.Type, x.Category, x.Account, x.FromAccount, x.ToAccount, x.InvestmentSource, x.Asset, x.AssetISIN, x.AssetClass, x.Quantity, x.UnitPrice, x.Fee, x.Note, x.Amount, x.Currency, x.Source, nullInt(x.RecurringID), x.SharedExpense, x.ReimbursementAmount, x.ReimbursementAccount, splits, created, updated}})
	}
	debts := storedTable{name: "debt_entries", columns: []string{"person_name", "amount", "note", "entry_date", "currency", "created_at"}}
	for _, x := range s.debts {
		created, err := parseStoredTime(x.CreatedAt)
		if err != nil {
			return nil, err
		}
		debts.rows = append(debts.rows, storedRow{x.ID, []any{x.Person, x.Amount, x.Note, x.Date, x.Currency, created}})
	}
	return []storedTable{accounts, categories, assets, recurring, transactions, debts}, nil
}

func profileValues(profile UserProfile) []any {
	return []any{profile.Username, profile.DisplayName, profile.Initials, profile.DefaultCurrency, profile.Language, profile.Timezone, profile.ImportSettings.databaseValue()}
}

func fingerprint(values []any) (string, error) {
	encoded, err := json.Marshal(values)
	return string(encoded), err
}

func newPersistedState(profile UserProfile, tables []storedTable) (*persistedState, error) {
	state := &persistedState{userID: profile.ID, tables: map[string]map[int64]string{}}
	var err error
	if state.profile, err = fingerprint(profileValues(profile)); err != nil {
		return nil, err
	}
	for _, table := range tables {
		rows := make(map[int64]string, len(table.rows))
		for _, row := range table.rows {
			if rows[row.id], err = fingerprint(row.values); err != nil {
				return nil, err
			}
		}
		state.tables[table.name] = rows
	}
	return state, nil
}

// rememberPersisted marks the current working copy as identical to MySQL.
func (s *memoryStore) rememberPersisted() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tables, err := s.userTables()
	if err != nil {
		return err
	}
	s.persisted, err = newPersistedState(s.profile, tables)
	return err
}

// saveMySQL writes the differences between the working copy and the last known
// database state in one transaction. Callers hold databaseMu.
func (s *memoryStore) saveMySQL() error {
	if s.database == nil {
		return nil
	}
	s.mu.RLock()
	profile := s.profile
	tables, err := s.userTables()
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	next, err := newPersistedState(profile, tables)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tx, err := s.database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // Does nothing after a commit.

	previous := s.persisted
	switch {
	case previous == nil:
		// A new database: everything is inserted. If records do exist, the insert
		// fails on their IDs instead of replacing them with an unverified copy.
		previous = &persistedState{tables: map[string]map[int64]string{}}
		if _, err := tx.ExecContext(ctx, `INSERT INTO users (id,username,display_name,initials,default_currency,language,timezone,import_settings,is_admin,password_hash) VALUES (?,?,?,?,?,?,?,?,?,?)`,
			append(append([]any{profile.ID}, profileValues(profile)...), profile.IsAdmin, profile.PasswordHash)...); err != nil {
			return err
		}
	case previous.userID != profile.ID:
		return fmt.Errorf("working copy of user %d does not match the stored state of user %d", profile.ID, previous.userID)
	case next.profile != previous.profile:
		// The password and the administrator flag are written only by their own
		// handlers; an old copy here must not bring back a previous password.
		if _, err := tx.ExecContext(ctx, `UPDATE users SET username=?,display_name=?,initials=?,default_currency=?,language=?,timezone=?,import_settings=? WHERE id=?`, append(profileValues(profile), profile.ID)...); err != nil {
			return err
		}
	}
	// Deletes come first and children before parents, so that a freed name can be
	// used again by an update or insert in the same save.
	for index := len(tables) - 1; index >= 0; index-- {
		name := tables[index].name
		for id := range previous.tables[name] {
			if _, exists := next.tables[name][id]; exists {
				continue
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+name+" WHERE id=? AND user_id=?", id, profile.ID); err != nil {
				return err
			}
		}
	}
	for _, table := range tables {
		added := []storedRow{}
		for _, row := range table.rows {
			before, exists := previous.tables[table.name][row.id]
			if !exists {
				added = append(added, row)
				continue
			}
			if before == next.tables[table.name][row.id] {
				continue
			}
			arguments := append(append([]any{}, row.values...), row.id, profile.ID)
			if _, err := tx.ExecContext(ctx, "UPDATE "+table.name+" SET "+strings.Join(table.columns, "=?,")+"=? WHERE id=? AND user_id=?", arguments...); err != nil {
				return err
			}
		}
		if err := insertRows(ctx, tx, table, profile.ID, added); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.persisted = next
	return nil
}

func insertRows(ctx context.Context, tx *sql.Tx, table storedTable, userID int64, rows []storedRow) error {
	const batch = 100
	placeholder := "(?,?" + strings.Repeat(",?", len(table.columns)) + ")"
	for len(rows) > 0 {
		count := min(batch, len(rows))
		arguments := make([]any, 0, count*(len(table.columns)+2))
		for _, row := range rows[:count] {
			arguments = append(append(arguments, row.id, userID), row.values...)
		}
		query := "INSERT INTO " + table.name + " (id,user_id," + strings.Join(table.columns, ",") + ") VALUES " + placeholder + strings.Repeat(","+placeholder, count-1)
		if _, err := tx.ExecContext(ctx, query, arguments...); err != nil {
			return err
		}
		rows = rows[count:]
	}
	return nil
}
