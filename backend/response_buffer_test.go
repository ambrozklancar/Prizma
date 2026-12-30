package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResponseBufferOnlyFlushesAfterCommit(t *testing.T) {
	response := httptest.NewRecorder()
	buffer := newResponseBuffer()
	buffer.Header().Set("Content-Type", "application/json")
	buffer.WriteHeader(http.StatusCreated)
	_, _ = buffer.Write([]byte(`{"id":42}`))
	if response.Body.Len() != 0 || response.Code != 200 {
		t.Fatal("response was sent before persistence")
	}
	buffer.flush(response)
	if response.Code != http.StatusCreated || response.Body.String() != `{"id":42}` || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected flushed response: %d %q", response.Code, response.Body.String())
	}
}

func TestSnapshotSaveSkipsDirectDatabaseHandlers(t *testing.T) {
	for _, path := range []string{"/api/users", "/api/fuel-prices", "/api/shortcut/keys"} {
		if needsSnapshotSave(httptest.NewRequest(http.MethodPost, path, nil)) {
			t.Fatalf("%s writes directly to MySQL", path)
		}
	}
	for _, path := range []string{"/api/fuel-prices/4", "/api/shortcut/keys/4"} {
		if needsSnapshotSave(httptest.NewRequest(http.MethodDelete, path, nil)) {
			t.Fatalf("%s deletes directly from MySQL", path)
		}
	}
	for _, path := range []string{"/api/transactions", "/api/assets/merge", "/api/import/transactions"} {
		if !needsSnapshotSave(httptest.NewRequest(http.MethodPost, path, nil)) {
			t.Fatalf("%s must persist the snapshot", path)
		}
	}
}
