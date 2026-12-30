package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func (s *memoryStore) enableFilePersistence() error {
	s.dataPath = defaultTransactionDataPath()
	s.fuelDataPath = filepath.Join(filepath.Dir(s.dataPath), "fuel_prices.json")
	s.debtDataPath = filepath.Join(filepath.Dir(s.dataPath), "debts.json")
	file, err := os.Open(s.dataPath)
	if errors.Is(err, os.ErrNotExist) {
		return s.loadAuxiliaryData()
	}
	if err != nil {
		return err
	}
	defer file.Close()

	var transactions []Transaction
	if err := json.NewDecoder(file).Decode(&transactions); err != nil {
		return err
	}
	if len(transactions) == 0 {
		return s.loadAuxiliaryData()
	}

	s.transactions = transactions
	s.nextID = 1
	for _, transaction := range transactions {
		if transaction.ID >= s.nextID {
			s.nextID = transaction.ID + 1
		}
	}
	s.recalculateBalancesLocked()
	return s.loadAuxiliaryData()
}

func (s *memoryStore) loadAuxiliaryData() error {
	if err := s.loadFuelPrices(); err != nil {
		return err
	}
	file, err := os.Open(s.debtDataPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	if err := json.NewDecoder(file).Decode(&s.debts); err != nil {
		return err
	}
	s.nextDebtID = 1
	for _, item := range s.debts {
		if item.ID >= s.nextDebtID {
			s.nextDebtID = item.ID + 1
		}
	}
	return nil
}

func (s *memoryStore) loadFuelPrices() error {
	file, err := os.Open(s.fuelDataPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	if err := json.NewDecoder(file).Decode(&s.fuelPrices); err != nil {
		return err
	}
	s.nextFuelPriceID = 1
	for _, item := range s.fuelPrices {
		if item.ID >= s.nextFuelPriceID {
			s.nextFuelPriceID = item.ID + 1
		}
	}
	return nil
}

func defaultTransactionDataPath() string {
	if configured := os.Getenv("DASHBOARD_DATA_FILE"); configured != "" {
		return configured
	}
	if info, err := os.Stat("backend"); err == nil && info.IsDir() {
		return filepath.Join("backend", "data", "transactions.json")
	}
	return filepath.Join("data", "transactions.json")
}

func (s *memoryStore) persistTransactionsLocked() error {
	if s.database != nil {
		return nil
	}
	if s.dataPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.dataPath), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.transactions, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(s.dataPath, data, 0o600)
}

func (s *memoryStore) persistFuelPricesLocked() error {
	if s.database != nil {
		return nil
	}
	if s.fuelDataPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.fuelDataPath), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.fuelPrices, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.fuelDataPath, append(data, '\n'), 0o600)
}

func (s *memoryStore) persistDebtsLocked() error {
	if s.database != nil || s.debtDataPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.debtDataPath), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.debts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.debtDataPath, append(data, '\n'), 0o600)
}
