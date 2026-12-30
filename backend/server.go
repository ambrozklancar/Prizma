package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	maxRequestBody = 1 << 20
	maxImportBody  = maxBankDocumentSize + 1<<20
)

func main() {
	if runCommand(os.Args[1:]) {
		return
	}
	if _, err := defaultLanguage(); err != nil {
		fail(err)
	}
	store := newMemoryStore()
	address := ":8080"
	if dsn := strings.TrimSpace(os.Getenv("DATABASE_DSN")); dsn != "" {
		if err := store.enableMySQLWithRetry(dsn); err != nil {
			fail(err)
		}
		defer store.closeMySQL()
	} else {
		// Without MySQL there is no login, so the API must not leave this computer.
		address = "127.0.0.1:8080"
		if err := store.enableFilePersistence(); err != nil {
			fail(err)
		}
	}
	if configured := strings.TrimSpace(os.Getenv("LISTEN_ADDR")); configured != "" {
		address = configured
	}
	go store.runRecurringScheduler()
	go store.runFuelPriceScheduler()

	server := &http.Server{
		Addr:              address,
		Handler:           store.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-stop.Done()
		// Let a running save finish before the container stops.
		ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}()
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fail(err)
	}
	<-stopped
}

// fail ends the program with a readable reason in the log.
func fail(err error) {
	fmt.Fprintf(os.Stderr, "Prizma se ni zagnala: %v\n", err)
	os.Exit(1)
}

func (s *memoryStore) enableMySQLWithRetry(dsn string) error {
	deadline := time.Now().Add(2 * time.Minute)
	var lastErr error
	for {
		if err := s.enableMySQLPersistence(dsn); err == nil {
			return nil
		} else if errors.Is(err, errSetup) {
			return err
		} else {
			lastErr = err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("MySQL ni dosegljiv po dveh minutah: %w", lastErr)
		}
		fmt.Printf("MySQL še ni pripravljen, nov poskus čez 2 sekundi: %v\n", lastErr)
		time.Sleep(2 * time.Second)
	}
}

func (s *memoryStore) handler() http.Handler {
	return protectAPI(s.withMySQL(s.routes()))
}

// protectAPI limits the request size and keeps private answers out of caches.
func protectAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		limit := int64(maxRequestBody)
		if strings.HasPrefix(r.URL.Path, "/api/import/") {
			limit = maxImportBody
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

// health also checks MySQL, because the application is useless without it.
func (s *memoryStore) health(w http.ResponseWriter, r *http.Request) {
	if s.database != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := s.database.PingContext(ctx); err != nil {
			fmt.Printf("health check: %v\n", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "database unavailable"})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *memoryStore) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/auth/options", s.authOptions)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.HandleFunc("GET /api/auth/me", s.getProfile)
	mux.HandleFunc("PUT /api/auth/password", s.changePassword)
	mux.HandleFunc("GET /api/users", s.listUsers)
	mux.HandleFunc("POST /api/users", s.createUser)
	mux.HandleFunc("PUT /api/users/{id}/password", s.resetUserPassword)
	mux.HandleFunc("DELETE /api/users/{id}", s.deleteUser)
	mux.HandleFunc("GET /api/dashboard", s.dashboard)
	mux.HandleFunc("GET /api/transactions", s.listTransactions)
	mux.HandleFunc("POST /api/transactions", s.createTransaction)
	mux.HandleFunc("PUT /api/transactions/{id}", s.updateTransaction)
	mux.HandleFunc("DELETE /api/transactions/{id}", s.deleteTransaction)
	mux.HandleFunc("GET /api/import-settings", s.getImportSettings)
	mux.HandleFunc("PUT /api/import-settings", s.updateImportSettings)
	mux.HandleFunc("POST /api/import/transactions", s.importTransactions)
	mux.HandleFunc("POST /api/import/otp-pdf", s.importOTPPDF)
	mux.HandleFunc("GET /api/fuel-prices", s.listFuelPrices)
	mux.HandleFunc("POST /api/fuel-prices", s.createFuelPrice)
	mux.HandleFunc("DELETE /api/fuel-prices/{id}", s.deleteFuelPrice)
	mux.HandleFunc("GET /api/debts", s.listDebts)
	mux.HandleFunc("POST /api/debts", s.createDebt)
	mux.HandleFunc("DELETE /api/debts/{id}", s.deleteDebt)
	mux.HandleFunc("DELETE /api/debts/person/{person}", s.settleDebt)
	mux.HandleFunc("GET /api/accounts", s.listAccounts)
	mux.HandleFunc("POST /api/accounts", s.createAccount)
	mux.HandleFunc("DELETE /api/accounts/{id}", s.deleteAccount)
	mux.HandleFunc("PUT /api/accounts/{id}/reconcile", s.reconcileAccount)
	mux.HandleFunc("GET /api/categories", s.listCategories)
	mux.HandleFunc("POST /api/categories", s.createCategory)
	mux.HandleFunc("PUT /api/categories/{id}", s.updateCategory)
	mux.HandleFunc("DELETE /api/categories/{id}", s.deleteCategory)
	mux.HandleFunc("GET /api/assets", s.listAssets)
	mux.HandleFunc("POST /api/assets", s.createAsset)
	mux.HandleFunc("PUT /api/assets/{id}", s.updateAsset)
	mux.HandleFunc("DELETE /api/assets/{id}", s.deleteAsset)
	mux.HandleFunc("POST /api/assets/merge", s.mergeAssets)
	mux.HandleFunc("GET /api/recurring", s.listRecurring)
	mux.HandleFunc("POST /api/recurring", s.createRecurring)
	mux.HandleFunc("PUT /api/recurring/{id}", s.updateRecurring)
	mux.HandleFunc("DELETE /api/recurring/{id}", s.deleteRecurring)
	mux.HandleFunc("GET /api/profile", s.getProfile)
	mux.HandleFunc("PUT /api/profile", s.updateProfile)
	mux.HandleFunc("GET /api/shortcut/keys", s.listShortcutKeys)
	mux.HandleFunc("POST /api/shortcut/keys", s.createShortcutKey)
	mux.HandleFunc("DELETE /api/shortcut/keys/{id}", s.deleteShortcutKey)
	mux.HandleFunc("POST /api/shortcut/transactions", s.createShortcutTransaction)
	return mux
}
