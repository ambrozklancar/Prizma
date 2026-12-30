package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	testAdminPassword = "skrbnik-geslo-1"
	testUserPassword  = "uporabnik-geslo-1"
)

// openTestStore starts the application on an empty MySQL database. The tests run
// only when TEST_MYSQL_DSN is set. All tables are dropped first, so a database
// whose name does not end with _test is refused.
func openTestStore(t *testing.T) (*memoryStore, string) {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEST_MYSQL_DSN is not set")
	}
	config, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(config.DBName, "_test") {
		t.Fatalf("refusing to clear database %q", config.DBName)
	}
	config.MultiStatements = true
	db, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT table_name FROM information_schema.tables WHERE table_schema=DATABASE()`)
	if err != nil {
		t.Fatal(err)
	}
	drop := "SET FOREIGN_KEY_CHECKS=0;"
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		drop += "DROP TABLE `" + name + "`;"
	}
	rows.Close()
	if _, err := db.Exec(drop + "SET FOREIGN_KEY_CHECKS=1;"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("INITIAL_ADMIN_USERNAME", testAdminUsername)
	t.Setenv("INITIAL_ADMIN_PASSWORD", testAdminPassword)
	t.Setenv("DASHBOARD_IMPORT_FILE", "")
	return startStore(t, dsn), dsn
}

func startStore(t *testing.T, dsn string) *memoryStore {
	t.Helper()
	store := newTestStore()
	if err := store.enableMySQLPersistence(dsn); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.closeMySQL() })
	return store
}

type testClient struct {
	t       *testing.T
	handler http.Handler
	cookie  *http.Cookie
}

func (c *testClient) request(method, path, body string) *httptest.ResponseRecorder {
	c.t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if c.cookie != nil {
		request.AddCookie(c.cookie)
	}
	response := httptest.NewRecorder()
	c.handler.ServeHTTP(response, request)
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookieName {
			c.cookie = cookie
		}
	}
	return response
}

func (c *testClient) expect(status int, method, path, body string) []byte {
	c.t.Helper()
	response := c.request(method, path, body)
	if response.Code != status {
		c.t.Fatalf("%s %s: expected %d, got %d: %s", method, path, status, response.Code, response.Body.String())
	}
	return response.Body.Bytes()
}

func signIn(t *testing.T, store *memoryStore, username, password string) *testClient {
	t.Helper()
	client := &testClient{t: t, handler: store.handler()}
	client.expect(http.StatusOK, "POST", "/api/auth/login", fmt.Sprintf(`{"username":%q,"password":%q}`, username, password))
	return client
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("%v: %s", err, data)
	}
	return value
}

func count(t *testing.T, store *memoryStore, query string, arguments ...any) int {
	t.Helper()
	var result int
	if err := store.database.QueryRow(query, arguments...).Scan(&result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestMySQLKeepsDataAndSessionsAcrossRestart(t *testing.T) {
	store, dsn := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	created := decode[Transaction](t, admin.expect(201, "POST", "/api/transactions",
		`{"date":"2026-03-01","type":"expense","category":"Živila","account":"OTP","amount":100.10,"sharedExpense":true,"reimbursementAmount":40.05,"reimbursementAccount":"Revolut","categorySplits":[{"category":"Živila","amount":20.05},{"category":"Dom","amount":40}],"note":"Šopek čebule"}`))
	second := decode[Transaction](t, admin.expect(201, "POST", "/api/transactions",
		`{"date":"2026-03-02","type":"investment","category":"Naložbe","fromAccount":"Broker Cash","toAccount":"Portfolio","investmentSource":"manual","asset":"All-World ETF","quantity":0.62493221,"unitPrice":400.1234,"fee":1,"amount":250.05}`))
	admin.expect(200, "PUT", fmt.Sprintf("/api/transactions/%d", second.ID),
		`{"date":"2026-03-02","type":"investment","category":"Naložbe","fromAccount":"Broker Cash","toAccount":"Portfolio","investmentSource":"manual","asset":"All-World ETF","quantity":0.62493221,"unitPrice":400.1234,"fee":1,"amount":251.05}`)
	admin.expect(201, "POST", "/api/debts", `{"person":"Maja","amount":-12.35,"date":"2026-03-03","currency":"EUR"}`)

	restarted := startStore(t, dsn)
	again := &testClient{t: t, handler: restarted.handler(), cookie: admin.cookie}
	items := decode[[]Transaction](t, again.expect(200, "GET", "/api/transactions", ""))
	if len(items) != 2 || items[0].Amount != eur(251.05) || items[0].Quantity != 0.62493221 || items[0].UnitPrice != 400.1234 {
		t.Fatalf("unexpected stored transactions: %+v", items)
	}
	if got := items[1]; got.ID != created.ID || got.Note != "Šopek čebule" || got.Amount != eur(100.10) || got.ReimbursementAmount != eur(40.05) || len(got.CategorySplits) != 2 || got.CategorySplits[0].Amount != eur(20.05) {
		t.Fatalf("the shared expense changed: %+v", got)
	}
	got := map[string]string{}
	for _, account := range decode[[]Account](t, again.expect(200, "GET", "/api/accounts", "")) {
		got[account.Name] = account.Balance.String()
	}
	if got["OTP"] != "-100.10" || got["Revolut"] != "40.05" {
		t.Fatalf("unexpected balances: %v", got)
	}
	debts := decode[[]DebtEntry](t, again.expect(200, "GET", "/api/debts", ""))
	if len(debts) != 1 || debts[0].Amount != -eur(12.35) {
		t.Fatalf("unexpected debts: %+v", debts)
	}
}

// Only changed records may be written: a full rewrite once meant that every
// small edit replaced the whole database content of the user.
func TestMySQLSaveWritesOnlyDifferences(t *testing.T) {
	store, _ := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	ids := []int64{}
	for day := 1; day <= 3; day++ {
		created := decode[Transaction](t, admin.expect(201, "POST", "/api/transactions", fmt.Sprintf(`{"date":"2026-03-0%d","type":"expense","category":"Dom","account":"OTP","amount":%d}`, day, day)))
		ids = append(ids, created.ID)
	}
	// A direct change of an untouched record shows whether the save rewrote it.
	if _, err := store.database.Exec(`UPDATE transactions SET note='zunanja sprememba' WHERE id=?`, ids[0]); err != nil {
		t.Fatal(err)
	}
	admin.expect(200, "PUT", fmt.Sprintf("/api/transactions/%d", ids[1]), `{"date":"2026-03-02","type":"expense","category":"Dom","account":"OTP","amount":20}`)
	admin.expect(204, "DELETE", fmt.Sprintf("/api/transactions/%d", ids[2]), "")
	if got := count(t, store, `SELECT COUNT(*) FROM transactions WHERE id=? AND note='zunanja sprememba'`, ids[0]); got != 1 {
		t.Fatal("an unchanged record was written again")
	}
	if got := count(t, store, `SELECT COUNT(*) FROM transactions WHERE id=? AND amount=20.00`, ids[1]); got != 1 {
		t.Fatal("the changed record was not written")
	}
	if got := count(t, store, `SELECT COUNT(*) FROM transactions WHERE user_id=1`); got != 2 {
		t.Fatalf("expected 2 records, got %d", got)
	}
}

func TestMySQLFailedSaveLeavesNothingBehind(t *testing.T) {
	store, _ := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	// The note does not fit in the column, so MySQL refuses the whole save.
	admin.expect(500, "POST", "/api/transactions", fmt.Sprintf(`{"date":"2026-03-01","type":"expense","category":"Dom","account":"OTP","amount":1,"note":%q}`, strings.Repeat("a", 70000)))
	if items := decode[[]Transaction](t, admin.expect(200, "GET", "/api/transactions", "")); len(items) != 0 {
		t.Fatalf("a refused record is still visible: %d", len(items))
	}
	admin.expect(201, "POST", "/api/transactions", `{"date":"2026-03-01","type":"expense","category":"Dom","account":"OTP","amount":1}`)
}

func TestMySQLDeletedRecurringPlanKeepsItsTransactions(t *testing.T) {
	store, _ := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	plan := decode[RecurringTransaction](t, admin.expect(201, "POST", "/api/recurring",
		fmt.Sprintf(`{"name":"Telefon","type":"expense","amount":15,"dayOfMonth":1,"category":"Naročnine","account":"OTP","active":true,"startMonth":%q}`, time.Now().Format("2006-01"))))
	items := decode[[]Transaction](t, admin.expect(200, "GET", "/api/transactions", ""))
	if len(items) != 1 || items[0].RecurringID != plan.ID {
		t.Fatalf("expected one generated transaction: %+v", items)
	}
	admin.expect(204, "DELETE", fmt.Sprintf("/api/recurring/%d", plan.ID), "")
	admin.expect(201, "POST", "/api/transactions", `{"date":"2026-03-01","type":"expense","category":"Dom","account":"OTP","amount":1}`)
	if got := count(t, store, `SELECT COUNT(*) FROM transactions WHERE user_id=1 AND recurring_id IS NULL`); got != 2 {
		t.Fatalf("expected 2 records without a plan, got %d", got)
	}
}

func TestMySQLUsersAreSeparated(t *testing.T) {
	store, _ := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	foreign := decode[Transaction](t, admin.expect(201, "POST", "/api/transactions", `{"date":"2026-03-01","type":"expense","category":"Dom","account":"OTP","amount":1}`))
	maja := decode[userListItem](t, admin.expect(201, "POST", "/api/users", fmt.Sprintf(`{"username":"maja","password":%q}`, testUserPassword)))
	admin.expect(409, "POST", "/api/users", fmt.Sprintf(`{"username":"Maja","password":%q}`, testUserPassword))
	admin.expect(422, "POST", "/api/users", `{"username":"kratko","password":"kratko"}`)

	user := signIn(t, store, "maja", testUserPassword)
	other := signIn(t, store, "maja", testUserPassword)
	if items := decode[[]Transaction](t, user.expect(200, "GET", "/api/transactions", "")); len(items) != 0 {
		t.Fatalf("a new user sees foreign records: %+v", items)
	}
	// Changes of both users interleave; the IDs are shared by the whole database.
	user.expect(201, "POST", "/api/transactions", `{"date":"2026-03-01","type":"expense","category":"Dom","account":"Gotovina","amount":2}`)
	admin.expect(201, "POST", "/api/transactions", `{"date":"2026-03-02","type":"expense","category":"Dom","account":"OTP","amount":3}`)
	user.expect(404, "DELETE", fmt.Sprintf("/api/transactions/%d", foreign.ID), "")
	user.expect(403, "GET", "/api/users", "")
	user.expect(403, "DELETE", "/api/users/1", "")
	user.expect(403, "POST", "/api/import/otp-pdf", "")
	if got := count(t, store, `SELECT COUNT(*) FROM transactions WHERE user_id=1`); got != 2 {
		t.Fatalf("expected 2 records of the administrator, got %d", got)
	}

	user.expect(422, "PUT", "/api/auth/password", `{"currentPassword":"napačno geslo","newPassword":"novo-geslo-123"}`)
	user.expect(204, "PUT", "/api/auth/password", fmt.Sprintf(`{"currentPassword":%q,"newPassword":"novo-geslo-123"}`, testUserPassword))
	user.expect(200, "GET", "/api/transactions", "")
	other.expect(401, "GET", "/api/transactions", "")
	// A later save of the profile must not bring back the old password.
	user.expect(200, "PUT", "/api/profile", `{"username":"maja","displayName":"Maja","initials":"MA","defaultCurrency":"EUR","language":"sl","timezone":"Europe/Ljubljana"}`)
	signIn(t, store, "maja", "novo-geslo-123")

	admin.expect(404, "DELETE", "/api/users/1", "")
	admin.expect(204, "DELETE", fmt.Sprintf("/api/users/%d", maja.ID), "")
	user.expect(401, "GET", "/api/transactions", "")
	if got := count(t, store, `SELECT COUNT(*) FROM transactions WHERE user_id=?`, maja.ID); got != 0 {
		t.Fatalf("%d records of the deleted user are left", got)
	}

	cookie := admin.cookie
	admin.expect(204, "POST", "/api/auth/logout", "")
	admin.cookie = cookie
	admin.expect(401, "GET", "/api/transactions", "")
}

func TestMySQLLoginIsLimited(t *testing.T) {
	store, _ := openTestStore(t)
	client := &testClient{t: t, handler: store.handler()}
	for range maxFailuresPerClient {
		client.expect(401, "POST", "/api/auth/login", `{"username":"skrbnik","password":"napačno"}`)
	}
	response := client.request("POST", "/api/auth/login", fmt.Sprintf(`{"username":"skrbnik","password":%q}`, testAdminPassword))
	if response.Code != http.StatusTooManyRequests || response.Header().Get("Retry-After") == "" {
		t.Fatalf("expected the login to be limited, got %d", response.Code)
	}
}

func TestMySQLGuestIsReadOnlyAndOptional(t *testing.T) {
	store, dsn := openTestStore(t)
	guest := signIn(t, store, guestUsername, guestUsername)
	assets := decode[[]Asset](t, guest.expect(200, "GET", "/api/assets", ""))
	if len(assets) != 1 || assets[0].CurrentValue != eur(34886.40) {
		t.Fatalf("unexpected demo assets: %+v", assets)
	}
	plans := decode[[]RecurringTransaction](t, guest.expect(200, "GET", "/api/recurring", ""))
	if len(plans) != 2 || plans[0].Amount != eur(1450) || plans[1].Amount != eur(900) {
		t.Fatalf("unexpected demo plans: %+v", plans)
	}
	if got := count(t, store, `SELECT COUNT(*) FROM transactions t JOIN users u ON u.id=t.user_id WHERE u.username='guest' AND t.note='Plača' AND t.transaction_date='2024-01-05' AND t.amount=4800.00`); got != 1 {
		t.Fatal("the demo salary is wrong")
	}
	guest.expect(403, "POST", "/api/transactions", `{"date":"2026-03-01","type":"expense","category":"Dom","account":"Glavni račun","amount":1}`)
	guest.expect(403, "PUT", "/api/auth/password", `{"currentPassword":"guest","newPassword":"novo-geslo-123"}`)

	t.Setenv("GUEST_ENABLED", "false")
	restarted := startStore(t, dsn)
	if got := count(t, restarted, `SELECT COUNT(*) FROM users WHERE username='guest'`); got != 0 {
		t.Fatal("the disabled demo profile still exists")
	}
	client := &testClient{t: t, handler: restarted.handler()}
	client.expect(401, "POST", "/api/auth/login", `{"username":"guest","password":"guest"}`)
	if options := decode[map[string]any](t, client.expect(200, "GET", "/api/auth/options", "")); options["guest"] != false {
		t.Fatal("the disabled demo profile is still offered")
	}
}

func TestMySQLShortcutKeyWritesOnce(t *testing.T) {
	store, _ := openTestStore(t)
	admin := signIn(t, store, testAdminUsername, testAdminPassword)
	key := decode[shortcutKey](t, admin.expect(201, "POST", "/api/shortcut/keys", `{"name":"iPhone"}`))
	send := func(authorization, body string) int {
		request := httptest.NewRequest("POST", "/api/shortcut/transactions", strings.NewReader(body))
		request.Header.Set("Authorization", authorization)
		response := httptest.NewRecorder()
		store.handler().ServeHTTP(response, request)
		return response.Code
	}
	body := `{"requestId":"r1","category":"Živila","account":"OTP","amount":12.5}`
	if first, repeated := send("Bearer "+key.Key, body), send("Bearer "+key.Key, body); first != 201 || repeated != 200 {
		t.Fatalf("unexpected statuses %d and %d", first, repeated)
	}
	if status := send("Bearer pzsk_invalid", body); status != 401 {
		t.Fatalf("an invalid key was accepted: %d", status)
	}
	if got := count(t, store, `SELECT COUNT(*) FROM transactions WHERE amount=12.50`); got != 1 {
		t.Fatalf("expected one stored record, got %d", got)
	}
}
