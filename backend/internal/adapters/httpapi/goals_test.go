package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	pgauth "smart_budget/internal/adapters/postgres/auth"
	pgfinance "smart_budget/internal/adapters/postgres/finance"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/app/goals"
	"smart_budget/internal/testutil"
	"strings"
	"testing"
	"time"
)

func TestGoalsHTTPContract(t *testing.T) {
	db := testutil.Database(t)
	ctx := t.Context()
	if _, err := db.Exec(ctx, `INSERT INTO app.users(id,email,password_hash) VALUES ('u','u@example.test','unused');
		INSERT INTO app.auth_sessions(id,user_id,refresh_hash,expires_at) VALUES ('session','u','unused',now()+interval '1 day')`); err != nil {
		t.Fatal(err)
	}

	tokens, err := auth.NewTokens(strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}

	passwords, err := auth.NewPasswords()
	if err != nil {
		t.Fatal(err)
	}

	service := auth.NewService(pgauth.New(db), tokens, passwords)

	access, err := tokens.Issue("u", "session", time.Now())
	if err != nil {
		t.Fatal(err)
	}

	const origin = "http://localhost:3000"

	handler := (&Server{Ready: db.Ping, Auth: service, Goals: goals.New(pgfinance.New(db)), Origins: []string{origin}}).Handler()
	call := func(method, path, body, key string, status int) *httptest.ResponseRecorder {
		t.Helper()

		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: accessCookie, Value: access})
		req.Header.Set("Origin", origin)
		req.Header.Set("X-CSRF-Protection", "1")
		req.Header.Set("Idempotency-Key", key)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)

		if response.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, response.Code, response.Body)
		}

		return response
	}

	const path = "/api/v1/goals"

	call(http.MethodPost, path, `{"name":"Trip","targetKopecks":100}`, "", http.StatusBadRequest)
	created := call(http.MethodPost, path, `{"name":"Trip","targetKopecks":"100"}`, "", http.StatusCreated)

	var goal GoalResponse

	if err := json.Unmarshal(created.Body.Bytes(), &goal); err != nil || !goal.Success ||
		goal.Data.TargetKopecks != "100" || goal.Data.CurrentKopecks != "0" ||
		!strings.Contains(created.Body.String(), `"recommendedMonthlyKopecks":null`) {
		t.Fatalf("create: %s, %v", created.Body, err)
	}

	progress := path + "/" + goal.Data.ID + "/progress"
	call(http.MethodPatch, progress, `{"amountKopecks":"30"}`, "", http.StatusBadRequest)
	call(http.MethodPatch, progress, `{"amountKopecks":"30"}`, "test-contribution", http.StatusOK)
	call(http.MethodPatch, progress, `{"amountKopecks":"31"}`, "test-contribution", http.StatusConflict)

	listed := call(http.MethodGet, path, "", "", http.StatusOK)

	var list GoalsResponse

	if err := json.Unmarshal(listed.Body.Bytes(), &list); err != nil || !list.Success ||
		len(list.Data) != 1 || list.Data[0].CurrentKopecks != "30" {
		t.Fatalf("list: %s, %v", listed.Body, err)
	}

	deleted := call(http.MethodDelete, path+"/"+goal.Data.ID, "", "", http.StatusOK)
	if strings.TrimSpace(deleted.Body.String()) != `{"success":true,"data":null}` {
		t.Fatalf("delete: %s", deleted.Body)
	}
}
