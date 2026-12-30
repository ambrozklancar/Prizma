package main

import (
	"bytes"
	"net/http"
	"strings"
)

// A write response is held until its MySQL snapshot has committed.
type responseBuffer struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func newResponseBuffer() *responseBuffer      { return &responseBuffer{header: make(http.Header)} }
func (b *responseBuffer) Header() http.Header { return b.header }
func (b *responseBuffer) WriteHeader(status int) {
	if b.status == 0 {
		b.status = status
	}
}
func (b *responseBuffer) Write(data []byte) (int, error) {
	if b.status == 0 {
		b.status = http.StatusOK
	}
	return b.body.Write(data)
}
func (b *responseBuffer) flush(w http.ResponseWriter) {
	for key, values := range b.header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	status := b.status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	_, _ = w.Write(b.body.Bytes())
}

func needsSnapshotSave(r *http.Request) bool {
	if r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodDelete {
		return false
	}
	switch r.URL.Path {
	case "/api/users", "/api/auth/password", "/api/fuel-prices", "/api/shortcut/keys":
		return false // These handlers write directly to MySQL.
	}
	if strings.HasPrefix(r.URL.Path, "/api/users/") {
		return false
	}
	if r.Method == http.MethodDelete {
		for _, prefix := range []string{"/api/fuel-prices/", "/api/shortcut/keys/"} {
			if strings.HasPrefix(r.URL.Path, prefix) {
				return false
			}
		}
	}
	return true
}
