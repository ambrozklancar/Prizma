package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMergeAssetsKeepsInvestmentAndRecurringLinks(t *testing.T) {
	store := newTestStore()
	store.assets = []Asset{
		{ID: 1, Name: "Ročno dodan ETF", Currency: "EUR", Active: true},
		{ID: 2, Name: "Uvožen ETF", ISIN: "IE123", Currency: "EUR", Active: true},
	}
	store.transactions = []Transaction{{ID: 1, Type: "investment", Asset: "Uvožen ETF", AssetISIN: "IE123"}}
	store.recurring = []RecurringTransaction{{ID: 1, Type: "investment", Asset: "Uvožen ETF"}}
	response := httptest.NewRecorder()
	store.mergeAssets(response, httptest.NewRequest("POST", "/api/assets/merge", strings.NewReader(`{"sourceId":2,"targetId":1}`)))
	if response.Code != 200 || len(store.assets) != 1 || store.assets[0].ISIN != "IE123" || store.transactions[0].Asset != "Ročno dodan ETF" || store.recurring[0].Asset != "Ročno dodan ETF" {
		t.Fatalf("merge lost asset data or links: status=%d assets=%+v transaction=%+v recurring=%+v", response.Code, store.assets, store.transactions, store.recurring)
	}
}

func TestDeleteLinkedAssetRequiresMerge(t *testing.T) {
	store := newTestStore()
	store.assets = []Asset{{ID: 1, Name: "ETF", Currency: "EUR", Active: true}}
	store.transactions = []Transaction{{ID: 1, Type: "investment", Asset: "ETF"}}
	request := httptest.NewRequest("DELETE", "/api/assets/1", nil)
	request.SetPathValue("id", "1")
	response := httptest.NewRecorder()
	store.deleteAsset(response, request)
	if response.Code != 409 || len(store.assets) != 1 {
		t.Fatalf("linked asset was deleted: status=%d assets=%+v", response.Code, store.assets)
	}
}

func TestMergeImportedInstrumentWithoutAssetRecord(t *testing.T) {
	store := newTestStore()
	store.assets = []Asset{{ID: 1, Name: "Moj svetovni ETF", Currency: "EUR", Active: true}}
	store.transactions = []Transaction{{ID: 1, Type: "investment", Asset: "Ime iz izvoza", AssetISIN: "IE123", AssetClass: "ETF"}}
	response := httptest.NewRecorder()
	store.mergeAssets(response, httptest.NewRequest("POST", "/api/assets/merge", strings.NewReader(`{"sourceName":"Ime iz izvoza","targetId":1}`)))
	if response.Code != 200 || store.assets[0].ISIN != "IE123" || store.transactions[0].Asset != "Moj svetovni ETF" {
		t.Fatalf("virtual asset merge failed: status=%d assets=%+v transaction=%+v", response.Code, store.assets, store.transactions)
	}
}

func TestSharedCatalogAssetCannotBeChangedThroughPersonalSnapshot(t *testing.T) {
	store := newTestStore()
	store.assets = []Asset{{ID: 7, Name: "Skupni ETF", Currency: "EUR", Active: true, Shared: true}}
	request := httptest.NewRequest("PUT", "/api/assets/7", strings.NewReader(`{"name":"Preimenovan ETF","currency":"EUR","active":true}`))
	request.SetPathValue("id", "7")
	response := httptest.NewRecorder()
	store.updateAsset(response, request)
	if response.Code != 403 || store.assets[0].Name != "Skupni ETF" {
		t.Fatalf("shared catalog asset changed: status=%d asset=%+v", response.Code, store.assets[0])
	}
}
