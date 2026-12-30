package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const fuelPriceCSVURL = "https://www.gov.si/teme/cene-naftnih-derivatov/element/162094/izvoz.csv"

var fuelDateNumbers = regexp.MustCompile(`\d+`)

// listFuelPrices returns the stored prices. The scheduler downloads new ones, so
// a slow government server never holds up a request.
func (s *memoryStore) listFuelPrices(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	items := append([]FuelPrice{}, s.fuelPrices...)
	s.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].Date > items[j].Date })
	writeJSON(w, http.StatusOK, items)
}

func (s *memoryStore) runFuelPriceScheduler() {
	if err := s.syncFuelPricesIfStale(); err != nil {
		log.Printf("initial fuel price sync: %v", err)
	}
	// Check hourly so a temporary network failure recovers without a restart;
	// syncFuelPricesIfStale still downloads at most once per day after success.
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		if err := s.syncFuelPricesIfStale(); err != nil {
			log.Printf("scheduled fuel price sync: %v", err)
		}
	}
}

func (s *memoryStore) syncFuelPricesIfStale() error {
	s.fuelSyncMu.Lock()
	defer s.fuelSyncMu.Unlock()
	retryAfter := time.Hour
	if s.fuelSyncWasSuccessful {
		retryAfter = 24 * time.Hour
	}
	if !s.lastFuelSyncAttempt.IsZero() && time.Since(s.lastFuelSyncAttempt) < retryAfter {
		return nil
	}
	// Remember the attempt as well as a success so an unavailable government
	// endpoint cannot slow down every API request.
	s.lastFuelSyncAttempt = time.Now()
	s.fuelSyncWasSuccessful = false

	client := &http.Client{Timeout: 12 * time.Second}
	response, err := client.Get(fuelPriceCSVURL)
	if err != nil {
		return fmt.Errorf("download GOV.SI CSV: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download GOV.SI CSV: status %s", response.Status)
	}

	items, err := parseFuelPriceCSV(io.LimitReader(response.Body, 5<<20))
	if err != nil {
		return fmt.Errorf("parse GOV.SI CSV: %w", err)
	}
	if len(items) == 0 {
		return fmt.Errorf("parse GOV.SI CSV: no price rows")
	}
	// Only the write waits for running requests, not the download.
	s.runDatabaseTask(func() { err = s.storeOfficialFuelPrices(items) })
	s.fuelSyncWasSuccessful = err == nil
	return err
}

func (s *memoryStore) storeOfficialFuelPrices(items []FuelPrice) error {
	if s.database != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if _, err := s.saveOfficialFuelPrices(ctx, items); err != nil {
			return fmt.Errorf("save GOV.SI prices: %w", err)
		}
		s.mu.RLock()
		userID := s.activeUserID
		s.mu.RUnlock()
		if userID != 0 {
			if err := s.reloadFuelPricesForUser(ctx, userID); err != nil {
				return fmt.Errorf("reload fuel prices: %w", err)
			}
		}
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	byDate := make(map[string]int, len(s.fuelPrices))
	for index, item := range s.fuelPrices {
		byDate[item.Date] = index
	}
	for _, item := range items {
		if index, exists := byDate[item.Date]; exists {
			item.ID = s.fuelPrices[index].ID
			s.fuelPrices[index] = item
			continue
		}
		item.ID = s.nextFuelPriceID
		s.nextFuelPriceID++
		byDate[item.Date] = len(s.fuelPrices)
		s.fuelPrices = append(s.fuelPrices, item)
	}
	return s.persistFuelPricesLocked()
}

func parseFuelPriceCSV(reader io.Reader) ([]FuelPrice, error) {
	buffered := bufio.NewReader(reader)
	if prefix, err := buffered.Peek(3); err == nil && string(prefix) == "\xef\xbb\xbf" {
		_, _ = buffered.Discard(3)
	}
	records, err := csv.NewReader(buffered).ReadAll()
	if err != nil {
		return nil, err
	}
	items := make([]FuelPrice, 0, len(records)-1)
	for row, record := range records {
		if row == 0 || len(record) < 3 {
			continue
		}
		date, dateErr := parseFuelValidityStart(record[0])
		petrol95, petrolErr := parseFuelDecimal(record[1])
		diesel, dieselErr := parseFuelDecimal(record[2])
		if err := errors.Join(dateErr, petrolErr, dieselErr); err != nil {
			// One unreadable row must not stop the update of all other prices.
			log.Printf("GOV.SI fuel price row %d skipped: %v", row+1, err)
			continue
		}
		items = append(items, FuelPrice{Date: date, Petrol95: petrol95, Diesel: diesel, Source: "gov.si"})
	}
	return items, nil
}

func parseFuelValidityStart(value string) (string, error) {
	// The current price may have only a start date ("15. 12. 2026"); older rows are
	// "od 8. 12. do 14. 12. 2026" or repeat the year in both dates.
	numbers := fuelDateNumbers.FindAllString(value, -1)
	if len(numbers) != 3 && len(numbers) != 5 && len(numbers) != 6 {
		return "", fmt.Errorf("unsupported validity period %q", value)
	}
	startDay, _ := strconv.Atoi(numbers[0])
	startMonth, _ := strconv.Atoi(numbers[1])
	var startYear int
	if len(numbers) != 5 {
		startYear, _ = strconv.Atoi(numbers[2])
	} else {
		endMonth, _ := strconv.Atoi(numbers[3])
		startYear, _ = strconv.Atoi(numbers[4])
		if startMonth > endMonth {
			startYear--
		}
	}
	date := time.Date(startYear, time.Month(startMonth), startDay, 0, 0, 0, 0, time.UTC)
	if date.Year() != startYear || int(date.Month()) != startMonth || date.Day() != startDay {
		return "", fmt.Errorf("invalid validity period %q", value)
	}
	return date.Format("2006-01-02"), nil
}

func parseFuelDecimal(value string) (float64, error) {
	return strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(value), ",", "."), 64)
}

func (s *memoryStore) createFuelPrice(w http.ResponseWriter, r *http.Request) {
	var input FuelPrice
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	input.Date = strings.TrimSpace(input.Date)
	if _, err := time.Parse("2006-01-02", input.Date); err != nil || (input.Petrol95 <= 0 && input.Diesel <= 0) {
		writeError(w, http.StatusUnprocessableEntity, "Vnesi veljaven datum in vsaj eno ceno goriva.")
		return
	}
	if s.database != nil {
		userID, ok := s.sessionUserID(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Prijavi se za dostop do podatkov.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		item, err := s.saveManualFuelPrice(ctx, userID, input)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Cene goriva ni bilo mogoče shraniti.")
			return
		}
		if err := s.reloadFuelPricesForUser(ctx, userID); err != nil {
			writeError(w, http.StatusInternalServerError, "Cen goriva ni bilo mogoče naložiti.")
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	input.Source = "manual"

	s.mu.Lock()
	defer s.mu.Unlock()
	for index, item := range s.fuelPrices {
		if item.Date == input.Date {
			input.ID = item.ID
			s.fuelPrices[index] = input
			if err := s.persistFuelPricesLocked(); err != nil {
				writeError(w, http.StatusInternalServerError, "Cen goriva ni bilo mogoče shraniti.")
				return
			}
			writeJSON(w, http.StatusOK, input)
			return
		}
	}
	input.ID = s.nextFuelPriceID
	s.nextFuelPriceID++
	s.fuelPrices = append(s.fuelPrices, input)
	if err := s.persistFuelPricesLocked(); err != nil {
		s.fuelPrices = s.fuelPrices[:len(s.fuelPrices)-1]
		s.nextFuelPriceID--
		writeError(w, http.StatusInternalServerError, "Cen goriva ni bilo mogoče shraniti.")
		return
	}
	writeJSON(w, http.StatusCreated, input)
}

func (s *memoryStore) deleteFuelPrice(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven ID cene goriva.")
		return
	}
	if s.database != nil {
		if id >= 0 {
			writeError(w, http.StatusForbidden, "Uradne GOV.SI cene niso izbrisljive.")
			return
		}
		userID, ok := s.sessionUserID(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Prijavi se za dostop do podatkov.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		deleted, err := s.deleteManualFuelPrice(ctx, userID, -id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Cene goriva ni bilo mogoče izbrisati.")
			return
		}
		if !deleted {
			writeError(w, http.StatusNotFound, "Tvoja ročna cena ne obstaja.")
			return
		}
		if err := s.reloadFuelPricesForUser(ctx, userID); err != nil {
			writeError(w, http.StatusInternalServerError, "Cen goriva ni bilo mogoče naložiti.")
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for index, item := range s.fuelPrices {
		if item.ID == id && item.Source == "manual" {
			s.fuelPrices = append(s.fuelPrices[:index], s.fuelPrices[index+1:]...)
			if err := s.persistFuelPricesLocked(); err != nil {
				writeError(w, http.StatusInternalServerError, "Cene goriva ni bilo mogoče izbrisati.")
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeError(w, http.StatusNotFound, "Tvoja ročna cena ne obstaja.")
}
