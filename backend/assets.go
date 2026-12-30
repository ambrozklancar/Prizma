package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func normalizeAssetInput(asset *Asset) error {
	asset.Name = strings.TrimSpace(asset.Name)
	asset.Symbol = strings.TrimSpace(asset.Symbol)
	asset.ISIN = strings.ToUpper(strings.TrimSpace(asset.ISIN))
	asset.Currency = strings.ToUpper(strings.TrimSpace(asset.Currency))
	asset.Provider = strings.TrimSpace(asset.Provider)
	asset.AssetClass = strings.TrimSpace(asset.AssetClass)
	asset.Market = strings.TrimSpace(asset.Market)
	asset.DistributionPolicy = strings.TrimSpace(asset.DistributionPolicy)
	asset.ValuationDate = strings.TrimSpace(asset.ValuationDate)
	asset.ValuationSource = strings.TrimSpace(asset.ValuationSource)
	if asset.Name == "" || len(asset.Name) > 255 {
		return errors.New("Ime instrumenta mora vsebovati 1–255 znakov.")
	}
	if asset.Currency == "" {
		asset.Currency = "EUR"
	}
	if len(asset.Currency) != 3 || len(asset.Symbol) > 40 || len(asset.ISIN) > 20 || len(asset.Provider) > 120 || len(asset.AssetClass) > 120 || len(asset.Market) > 255 || len(asset.DistributionPolicy) > 80 || len(asset.ValuationSource) > 120 {
		return errors.New("Eden od podatkov instrumenta je predolg ali valuta ni veljavna.")
	}
	if asset.ExpenseRatio < 0 || asset.ExpenseRatio > 100 || asset.RiskLevel < 0 || asset.RiskLevel > 7 || asset.CurrentValue < 0 || asset.CurrentUnits < 0 || asset.AverageBuyIn < 0 {
		return errors.New("Vrednosti instrumenta morajo biti veljavna nenegativna števila.")
	}
	if asset.ValuationDate != "" {
		if _, err := time.Parse("2006-01-02", asset.ValuationDate); err != nil {
			return errors.New("Datum vrednotenja mora biti v obliki LLLL-MM-DD.")
		}
	}
	return nil
}

func (s *memoryStore) updateAsset(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Neveljaven ID instrumenta.")
		return
	}
	var input Asset
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	if err := normalizeAssetInput(&input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	for i, asset := range s.assets {
		if asset.ID == id {
			index = i
		} else if strings.EqualFold(asset.Name, input.Name) {
			writeError(w, http.StatusConflict, "Instrument s tem imenom že obstaja. Za združitev uporabi dejanje Združi.")
			return
		}
	}
	if index < 0 {
		writeError(w, http.StatusNotFound, "Instrument ne obstaja.")
		return
	}
	previous := s.assets[index]
	if previous.Shared {
		writeError(w, http.StatusForbidden, "Skupnega kataloškega instrumenta ni mogoče urejati.")
		return
	}
	input.ID = id
	input.CatalogOnly = previous.CatalogOnly
	input.Shared = false
	s.assets[index] = input
	if previous.Name != input.Name {
		for i := range s.transactions {
			if s.transactions[i].Type == "investment" && s.transactions[i].Asset == previous.Name {
				s.transactions[i].Asset = input.Name
				if input.ISIN != "" {
					s.transactions[i].AssetISIN = input.ISIN
				}
			}
		}
		for i := range s.recurring {
			if s.recurring[i].Type == "investment" && s.recurring[i].Asset == previous.Name {
				s.recurring[i].Asset = input.Name
			}
		}
	}
	writeJSON(w, http.StatusOK, input)
}

func (s *memoryStore) deleteAsset(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Neveljaven ID instrumenta.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, asset := range s.assets {
		if asset.ID != id {
			continue
		}
		if asset.CatalogOnly || asset.Shared {
			writeError(w, http.StatusConflict, "Kataloškega instrumenta ni mogoče odstraniti.")
			return
		}
		for _, transaction := range s.transactions {
			if transaction.Type == "investment" && transaction.Asset == asset.Name {
				writeError(w, http.StatusConflict, "Instrument ima naložbe. Združi ga z drugim instrumentom, da ohraniš zapise.")
				return
			}
		}
		for _, recurring := range s.recurring {
			if recurring.Type == "investment" && recurring.Asset == asset.Name {
				writeError(w, http.StatusConflict, "Instrument uporablja mesečni urnik. Združi ga z drugim instrumentom.")
				return
			}
		}
		s.assets = append(s.assets[:i], s.assets[i+1:]...)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeError(w, http.StatusNotFound, "Instrument ne obstaja.")
}

type assetMergeInput struct {
	SourceID   int64  `json:"sourceId"`
	SourceName string `json:"sourceName"`
	TargetID   int64  `json:"targetId"`
}

func fillAssetDetails(target, source *Asset) {
	if target.Symbol == "" {
		target.Symbol = source.Symbol
	}
	if target.ISIN == "" {
		target.ISIN = source.ISIN
	}
	if target.Provider == "" {
		target.Provider = source.Provider
	}
	if target.AssetClass == "" {
		target.AssetClass = source.AssetClass
	}
	if target.Market == "" {
		target.Market = source.Market
	}
	if target.DistributionPolicy == "" {
		target.DistributionPolicy = source.DistributionPolicy
	}
	if target.ExpenseRatio == 0 {
		target.ExpenseRatio = source.ExpenseRatio
	}
	if target.RiskLevel == 0 {
		target.RiskLevel = source.RiskLevel
	}
	if target.CurrentValue == 0 {
		target.CurrentValue = source.CurrentValue
	}
	if target.CurrentUnits == 0 {
		target.CurrentUnits = source.CurrentUnits
	}
	if target.AverageBuyIn == 0 {
		target.AverageBuyIn = source.AverageBuyIn
	}
	if target.ValuationDate == "" {
		target.ValuationDate = source.ValuationDate
	}
	if target.ValuationSource == "" {
		target.ValuationSource = source.ValuationSource
	}
}

func (s *memoryStore) mergeAssets(w http.ResponseWriter, r *http.Request) {
	var input assetMergeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Neveljaven JSON.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	targetIndex, sourceIndex := -1, -1
	for i, asset := range s.assets {
		if asset.ID == input.TargetID {
			targetIndex = i
		}
		if input.SourceID > 0 && asset.ID == input.SourceID {
			sourceIndex = i
		}
	}
	if targetIndex < 0 || input.TargetID <= 0 {
		writeError(w, http.StatusNotFound, "Ciljni instrument ne obstaja.")
		return
	}
	if s.assets[targetIndex].Shared {
		writeError(w, http.StatusForbidden, "Skupnega kataloškega instrumenta ni mogoče spremeniti.")
		return
	}
	if input.SourceID > 0 && sourceIndex < 0 {
		writeError(w, http.StatusNotFound, "Izvorni instrument ne obstaja.")
		return
	}
	sourceName := strings.TrimSpace(input.SourceName)
	if sourceIndex >= 0 {
		if s.assets[sourceIndex].CatalogOnly || s.assets[sourceIndex].Shared {
			writeError(w, http.StatusConflict, "Kataloškega instrumenta ni mogoče združiti.")
			return
		}
		sourceName = s.assets[sourceIndex].Name
	}
	if sourceName == "" || strings.EqualFold(sourceName, s.assets[targetIndex].Name) {
		writeError(w, http.StatusUnprocessableEntity, "Izberi različna instrumenta.")
		return
	}
	used := false
	for _, transaction := range s.transactions {
		if transaction.Type == "investment" && transaction.Asset == sourceName {
			used = true
			break
		}
	}
	if !used {
		for _, recurring := range s.recurring {
			if recurring.Type == "investment" && recurring.Asset == sourceName {
				used = true
				break
			}
		}
	}
	if sourceIndex < 0 && !used {
		writeError(w, http.StatusNotFound, "Izvorni instrument ne obstaja.")
		return
	}
	target := &s.assets[targetIndex]
	if sourceIndex >= 0 {
		fillAssetDetails(target, &s.assets[sourceIndex])
	} else {
		for _, transaction := range s.transactions {
			if transaction.Type == "investment" && transaction.Asset == sourceName {
				if target.ISIN == "" {
					target.ISIN = transaction.AssetISIN
				}
				if target.AssetClass == "" {
					target.AssetClass = transaction.AssetClass
				}
				break
			}
		}
	}
	for i := range s.transactions {
		if s.transactions[i].Type == "investment" && s.transactions[i].Asset == sourceName {
			s.transactions[i].Asset = target.Name
			if target.ISIN != "" {
				s.transactions[i].AssetISIN = target.ISIN
			}
		}
	}
	for i := range s.recurring {
		if s.recurring[i].Type == "investment" && s.recurring[i].Asset == sourceName {
			s.recurring[i].Asset = target.Name
		}
	}
	merged := *target
	if sourceIndex >= 0 {
		s.assets = append(s.assets[:sourceIndex], s.assets[sourceIndex+1:]...)
	}
	writeJSON(w, http.StatusOK, merged)
}
