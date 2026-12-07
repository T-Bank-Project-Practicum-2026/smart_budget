package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	pgauth "smart_budget/internal/adapters/postgres/auth"
	pgfinance "smart_budget/internal/adapters/postgres/finance"
	pgnotifications "smart_budget/internal/adapters/postgres/notifications"
	"smart_budget/internal/adapters/tbankcsv"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/app/budget"
	"smart_budget/internal/app/importer"
	"smart_budget/internal/app/notifications"
	"smart_budget/internal/testutil"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestBudgetOperationsHTTP(t *testing.T) {
	db := testutil.Database(t)
	ctx := t.Context()
	_, err := db.Exec(ctx, `INSERT INTO app.users(id,email,password_hash,timezone) VALUES
		('a','a@example.test','unused','Asia/Novosibirsk'),('b','b@example.test','unused','UTC');
		INSERT INTO app.auth_sessions(id,user_id,refresh_hash,expires_at) VALUES
		('session-a','a','unused-a',now()+interval '1 day'),('session-b','b','unused-b',now()+interval '1 day')`)
	if err != nil {
		t.Fatal(err)
	}

	config := db.Config()
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE budget_api")

		return err
	}
	apiDB, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer apiDB.Close()

	tokens, err := auth.NewTokens(strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}

	passwords, err := auth.NewPasswords()
	if err != nil {
		t.Fatal(err)
	}

	service := auth.NewService(pgauth.New(apiDB), tokens, passwords)

	access := make(map[string]string)

	for _, user := range []string{"a", "b"} {
		access[user], err = tokens.Issue(user, "session-"+user, time.Now())
		if err != nil {
			t.Fatal(err)
		}
	}

	const origin = "http://localhost:3000"

	srv := &Server{Ready: apiDB.Ping, Auth: service, Imports: importer.New(pgfinance.New(apiDB), tbankcsv.Parse), Budget: budget.New(pgfinance.New(apiDB)), NotificationQueue: notifications.NewQueue(pgnotifications.NewQueue(apiDB)), Origins: []string{origin}}
	handler := srv.Handler()

	request := func(user, method, path, body, key string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: accessCookie, Value: access[user]})
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Account-ID", user)
		req.Header.Set("X-CSRF-Protection", "1")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		return w
	}

	call := func(user, method, path, body, key string, status int, target any) {
		t.Helper()

		response := request(user, method, path, body, key)
		if response.Code != status {
			t.Fatalf("%s %s: got %d %s, want %d", method, path, response.Code, response.Body, status)
		}

		if target != nil {
			if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
				t.Fatal(err)
			}
		}
	}

	const (
		ops      = "/api/v1/operations"
		nov      = "/api/v1/budgets/2026-11"
		oct      = "/api/v1/budgets/2026-10"
		expense  = `{"amount":"-70000","merchant":"Магазин","occurredAt":"2026-10-31T17:00:00Z","categoryId":"groceries"}`
		firstKey = "create-expense-001"
	)

	var first, second, replay OperationResponse

	call("a", "POST", ops, expense, firstKey, 201, &first)
	call("a", "POST", ops, expense, firstKey, 200, &replay)
	if first.Data.ID != replay.Data.ID || first.Data.Source != "manual" || first.Data.ImportID != nil || first.Data.Month != "2026-11" {
		t.Fatalf("operation/replay: %+v %+v", first, replay)
	}

	call("a", "POST", ops, strings.Replace(expense, "-70000", "-71000", 1), firstKey, 409, nil)
	call("a", "POST", ops, strings.Replace(expense, "-70000", "-30000", 1), "create-expense-002", 201, &second)
	call("a", "POST", ops, strings.Replace(expense, "-70000", "200000", 1), "create-income-0001", 201, nil)

	path := ops + "/" + first.Data.ID

	for _, method := range []string{"GET", "PATCH", "DELETE"} {
		call("b", method, path, `{"ignored":true}`, "", 404, nil)
	}

	assertActual := func(path, expected string) budget.Summary {
		t.Helper()

		var response BudgetResponse

		call("a", "GET", path, "", "", 200, &response)
		if response.Data.ActualKopecks != expected {
			t.Fatalf("summary: %+v, want fact %s", response, expected)
		}

		return response.Data
	}

	if current := assertActual(nov, "100000"); current.Plan != nil {
		t.Fatalf("unexpected plan: %+v", current.Plan)
	}

	call("a", "PATCH", path, `{"ignored":true}`, "", 200, nil)
	assertActual(nov, "30000")

	var page OperationsResponse

	call("a", "GET", ops+"?ignored=true", "", "", 200, &page)
	if len(page.Data) != 1 || page.Data[0].ID != first.Data.ID || !page.Data[0].Ignored {
		t.Fatalf("ignored page: %+v", page)
	}

	const plan = `{"plannedIncomeKopecks":"200001","mode":"percent","limits":[{"categoryId":"transport","shareBps":5000},{"categoryId":"groceries","shareBps":5000}]}`

	var saved BudgetResponse

	call("a", "PUT", nov, plan, "", 200, &saved)
	if saved.Data.Plan.Limits[0].LimitKopecks != "100001" || saved.Data.Plan.Limits[1].LimitKopecks != "100000" {
		t.Fatalf("remainder allocation: %+v", saved.Data.Plan)
	}

	call("a", "PUT", nov, strings.Replace(plan, "5000", "4999", 1), "", 400, nil)
	call("a", "PUT", nov, `{"plannedIncomeKopecks":"100000","mode":"fixed","limits":[{"categoryId":"groceries","limitKopecks":"100001"}]}`, "", 400, nil)
	call("a", "PUT", nov, `{"plannedIncomeKopecks":"100000","mode":"fixed","limits":[{"categoryId":"groceries","limitKopecks":"90000"}]}`, "", 200, nil)
	call("a", "PUT", oct, `{"plannedIncomeKopecks":"100000","mode":"fixed","limits":[{"categoryId":"groceries","limitKopecks":"0"}]}`, "", 200, nil)

	var group sync.WaitGroup

	for range 2 {
		group.Go(func() {
			response := request("a", "PATCH", path, `{"ignored":false}`, "")
			if response.Code != 200 {
				t.Errorf("restore: %d %s", response.Code, response.Body)
			}
		})
	}

	group.Wait()
	assertActual(nov, "100000")
	call("a", "PATCH", path, `{"occurredAt":"2026-10-31T16:59:59Z","merchant":"Правка"}`, "", 200, nil)
	assertActual(nov, "30000")
	if moved := assertActual(oct, "70000"); len(moved.Items) != 1 || !moved.Items[0].Unplanned {
		t.Fatalf("zero limit: %+v", moved)
	}

	call("a", "PATCH", path, `{"occurredAt":"2026-10-31T17:00:00Z"}`, "", 200, nil)
	call("a", "DELETE", path, "", "", 200, nil)
	call("a", "DELETE", path, "", "", 200, nil)
	call("a", "GET", path, "", "", 404, nil)
	call("a", "PATCH", path, `{"ignored":false}`, "", 404, nil)
	assertActual(nov, "30000")
	assertActual(oct, "0")

	var notifications, queued, deletes int

	err = db.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM app.notifications WHERE kind = 'budget_threshold'),
		(SELECT count(*) FROM app.outbox),
		(SELECT count(*) FROM app.audit_log WHERE entity_id=$1 AND action='operation.deleted')`, first.Data.ID).Scan(&notifications, &queued, &deletes)
	if err != nil || notifications != 2 || queued != 2 || deletes != 1 {
		t.Fatalf("notifications=%d queued=%d deletes=%d err=%v", notifications, queued, deletes, err)
	}

	// Saving a lower limit checks existing expenses even without a new operation.
	call("a", "PUT", nov, `{"plannedIncomeKopecks":"100000","mode":"fixed","limits":[{"categoryId":"transport","limitKopecks":"50000"}]}`, "", 200, nil)
	call("a", "PATCH", ops+"/"+second.Data.ID, `{"categoryId":"transport"}`, "", 200, nil)

	for range 2 {
		call("a", "PUT", nov, `{"plannedIncomeKopecks":"100000","mode":"fixed","limits":[{"categoryId":"transport","limitKopecks":"30000"}]}`, "", 200, nil)
	}

	var history NotificationsResponse

	call("a", "GET", "/api/v1/notifications", "", "", 200, &history)
	if len(history.Data) != 4 {
		t.Fatalf("history: %+v", history)
	}
}
