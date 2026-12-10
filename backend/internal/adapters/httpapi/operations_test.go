package server

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	pgauth "smart_budget/internal/adapters/postgres/auth"
	pgfinance "smart_budget/internal/adapters/postgres/finance"
	"smart_budget/internal/adapters/tbankcsv"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/app/importer"
	"smart_budget/internal/testutil"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestOperationsCategoryHTTP(t *testing.T) {
	db := testutil.Database(t)
	ctx := t.Context()
	_, err := db.Exec(ctx, `INSERT INTO app.users(id,email,password_hash,timezone) VALUES
		('a','a@example.test','unused','Asia/Novosibirsk'),('b','b@example.test','unused','UTC');
		INSERT INTO app.auth_sessions(id,user_id,refresh_hash,expires_at) VALUES
		('session-a','a','unused-a',now()+interval '1 day'),('session-b','b','unused-b',now()+interval '1 day')`)
	if err != nil {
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

	access := make(map[string]string)

	for _, user := range []string{"a", "b"} {
		access[user], err = tokens.Issue(user, "session-"+user, time.Now())
		if err != nil {
			t.Fatal(err)
		}
	}

	const origin = "http://localhost:3000"

	srv := &Server{Ready: db.Ping, Auth: service, Imports: importer.New(pgfinance.New(db), tbankcsv.Parse), Origins: []string{origin}}
	handler := srv.Handler()
	request := func(user, method, path, body, contentType string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: accessCookie, Value: access[user]})
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Account-ID", user)
		req.Header.Set("X-CSRF-Protection", "1")
		req.Header.Set("Content-Type", contentType)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)

		return response
	}

	call := func(user, method, path, body string, status int, target any) {
		t.Helper()

		response := request(user, method, path, body, "application/json")
		if response.Code != status {
			t.Fatalf("%s %s: status %d, body %s", method, path, response.Code, response.Body)
		}

		if target != nil {
			if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
				t.Fatal(err)
			}
		}
	}

	csv := "Имя счёта;Номер карты;Дата операции;Сумма в валюте счёта;Валюта счёта;Статус;Категория по-умолчанию;MCC;Описание;Учёт в аналитике\n" +
		"Счёт;*1234;31.10.2026 22:00:00;-1250;RUB;Ок;Продукты;5411;Магазин;Да\n" +
		"Счёт;*1234;31.10.2026 19:59:59;-10;RUB;Ок;Продукты;5411;До полуночи;Да\n" +
		"Счёт;*1234;31.10.2026 22:04:00;-10;RUB;Ок;Переводы;;Перевод;Да\n" +
		"Счёт;*1234;31.10.2026 22:03:00;300;RUB;Ок;Продукты;;Доход;Да\n"

	var file bytes.Buffer

	writer := multipart.NewWriter(&file)
	part, err := writer.CreateFormFile("file", "operations.csv")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := part.Write([]byte(csv)); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	upload := func() *httptest.ResponseRecorder {
		return request("a", http.MethodPost, "/api/v1/imports/tbank", file.String(), writer.FormDataContentType())
	}

	if response := upload(); response.Code != http.StatusCreated {
		t.Fatalf("import: %d %s", response.Code, response.Body)
	}

	var categories CategoriesResponse

	call("a", "GET", "/api/v1/categories", "", 200, &categories)
	if len(categories.Data) != 33 {
		t.Fatalf("categories: %+v", categories.Data)
	}

	const (
		list    = "/api/v1/operations?month=2026-11"
		summary = "/api/v1/expenses/by-category?month=2026-11"
	)

	var page OperationsResponse

	call("a", "GET", list, "", 200, &page)
	if len(page.Data) != 1 || page.Data[0].CategoryID == nil || *page.Data[0].CategoryID != "groceries" || page.NextCursor != nil {
		t.Fatalf("initial operations: %+v", page)
	}

	id := page.Data[0].ID
	patch := "/api/v1/operations/" + id + "/category"

	assertSummary := func(category string) {
		t.Helper()

		var expenses MonthlyExpensesResponse

		call("a", "GET", summary, "", 200, &expenses)
		if expenses.Data.Total != "125000" || len(expenses.Data.Items) != 1 || expenses.Data.Items[0].Amount != "125000" {
			t.Fatalf("summary: %+v", expenses.Data)
		}

		got := expenses.Data.Items[0].CategoryID
		if (category == "" && got != nil) || (category != "" && (got == nil || *got != category)) {
			t.Fatalf("summary category: %v, want %q", got, category)
		}
	}

	assertSummary("groceries")

	for _, tc := range []struct {
		origin, csrf, account string
		status                int
	}{
		{"https://other.example", "1", "a", 403},
		{origin, "", "a", 403},
		{origin, "1", "b", 409},
	} {
		req := httptest.NewRequestWithContext(ctx, http.MethodPatch, patch, strings.NewReader(`{"categoryId":"groceries"}`))
		req.AddCookie(&http.Cookie{Name: accessCookie, Value: access["a"]})
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-CSRF-Protection", tc.csrf)
		req.Header.Set("X-Account-ID", tc.account)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != tc.status {
			t.Fatalf("PATCH guard: status %d, want %d", response.Code, tc.status)
		}
	}

	call("a", "PATCH", patch, `{}`, 400, nil)
	call("a", "PATCH", patch, `{"categoryId":"unknown"}`, 400, nil)
	call("b", "PATCH", patch, `{"categoryId":"groceries"}`, 404, nil)

	var changed OperationResponse

	call("a", "PATCH", patch, `{"categoryId":"groceries"}`, 200, &changed)
	if changed.Data.CategoryID == nil || *changed.Data.CategoryID != "groceries" {
		t.Fatalf("updated operation: %+v", changed.Data)
	}

	assertSummary("groceries")

	if response := upload(); response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"duplicateRows":2`) {
		t.Fatalf("reimport: %d %s", response.Code, response.Body)
	}

	call("a", "GET", list+"&categoryId=groceries", "", 200, &page)
	if len(page.Data) != 1 || page.Data[0].ID != id {
		t.Fatalf("category filter after reimport: %+v", page)
	}

	call("a", "PATCH", patch, `{"categoryId":"health"}`, 200, nil)
	assertSummary("health")
	call("a", "PATCH", patch, `{"categoryId":null}`, 200, nil)
	assertSummary("")
	call("a", "PATCH", patch, `{"categoryId":null}`, 200, nil)
	call("a", "GET", list+"&categoryId=uncategorized", "", 200, &page)
	if len(page.Data) != 1 || page.Data[0].CategoryID != nil {
		t.Fatalf("uncategorized filter: %+v", page)
	}

	var race sync.WaitGroup

	for _, category := range []string{"shopping", "transport"} {
		race.Go(func() {
			response := request("a", "PATCH", patch, fmt.Sprintf(`{"categoryId":%q}`, category), "application/json")
			if response.Code != 200 {
				t.Errorf("concurrent patch: %d %s", response.Code, response.Body)
			}
		})
	}

	race.Wait()

	var audits int

	var chained bool

	err = db.QueryRow(ctx, `SELECT count(*),
		count(*) FILTER (WHERE old_value->>'categoryId' IN ('shopping','transport')) = 1
		FROM app.audit_log WHERE entity_id=$1 AND actor_id='a' AND action='operation.category_changed'`, id).Scan(&audits, &chained)
	if err != nil || audits != 5 || !chained {
		t.Fatalf("category audits: count %d, concurrent updates chained %v, error %v", audits, chained, err)
	}

	var empty MonthlyExpensesResponse

	call("b", "GET", summary, "", 200, &empty)
	if empty.Data.Total != "0" || empty.Data.Items == nil || len(empty.Data.Items) != 0 {
		t.Fatalf("other account summary: %+v", empty.Data)
	}

	_, err = db.Exec(ctx, `UPDATE app.operations SET amount_kopecks = '-9223372036854775808' WHERE id=$1`, id)
	if err != nil {
		t.Fatal(err)
	}

	call("a", "GET", summary, "", 422, nil)
}

func TestOperationsPagination(t *testing.T) {
	db := testutil.Database(t)
	ctx := t.Context()
	_, err := db.Exec(ctx, `INSERT INTO app.users(id,email,password_hash) VALUES
		('a','a@example.test','unused'),('b','b@example.test','unused');
		INSERT INTO app.imports(id,user_id,file_name,file_hash) VALUES ('import-a','a','test.csv','hash');
		INSERT INTO app.operations
			(id,user_id,import_id,external_id,occurred_at,month,amount_kopecks,currency,merchant,row_hash,category_id)
		SELECT lpad(n::text, 3, '0'), 'a', 'import-a', n::text, '2026-11-20T00:00:00Z',
			'2026-11-01', CASE WHEN n % 2 = 0 THEN -100 ELSE -20 END, 'RUB', 'store', 'hash',
			CASE n % 3 WHEN 0 THEN 'health' WHEN 1 THEN 'groceries' END
		FROM generate_series(1, 113) AS n`)
	if err != nil {
		t.Fatal(err)
	}

	service := importer.New(pgfinance.New(db), tbankcsv.Parse)

	for _, sort := range []string{"occurredAt", "amount", "category"} {
		for _, order := range []string{"asc", "desc"} {
			t.Run(sort+"/"+order, func(t *testing.T) {
				query := importer.OperationQuery{Month: "2026-11", Sort: sort, Order: order, Limit: 100}
				first, next, err := service.OperationsPage(t.Context(), "a", query)
				if err != nil || len(first) != 100 || next == nil {
					t.Fatalf("first page: %d rows, cursor %v, error %v", len(first), next, err)
				}

				query.Cursor = *next
				if _, _, err := service.OperationsPage(t.Context(), "b", query); !errors.Is(err, importer.ErrInvalidCursor) {
					t.Fatalf("another account cursor: %v", err)
				}

				second, end, err := service.OperationsPage(t.Context(), "a", query)
				if err != nil || len(second) != 13 || end != nil {
					t.Fatalf("last page: %d rows, cursor %v, error %v", len(second), end, err)
				}

				seen := make(map[string]bool)

				ordered := append(first, second...)

				for i, operation := range ordered {
					if seen[operation.ID] {
						t.Fatalf("duplicate operation %s", operation.ID)
					}

					seen[operation.ID] = true
					if i > 0 {
						assertOperationOrder(t, ordered[i-1], operation, sort, order)
					}
				}
			})
		}
	}

	_, _, err = service.OperationsPage(ctx, "a", importer.OperationQuery{Sort: "occurredAt", Order: "desc", Limit: 10, Cursor: "invalid"})
	if !errors.Is(err, importer.ErrInvalidCursor) {
		t.Fatalf("invalid cursor: %v", err)
	}

	_, err = db.Exec(ctx, `INSERT INTO app.operations
		(id,user_id,import_id,external_id,occurred_at,month,amount_kopecks,currency,merchant,row_hash)
		VALUES ('income','a','import-a','income','2026-11-20T00:00:00Z','2026-11-01',1000,'RUB','source','hash'),
		       ('foreign','a','import-a','foreign','2026-11-20T00:00:00Z','2026-11-01',-1000,'USD','store','hash')`)
	if err != nil {
		t.Fatal(err)
	}

	summary, err := service.ExpensesByCategory(ctx, "a", time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || summary.Total != "6740" || len(summary.Items) != 3 ||
		summary.Items[0].CategoryID == nil || *summary.Items[0].CategoryID != "groceries" || summary.Items[0].Amount != "2280" ||
		summary.Items[1].CategoryID != nil || summary.Items[1].Amount != "2280" ||
		summary.Items[2].CategoryID == nil || *summary.Items[2].CategoryID != "health" || summary.Items[2].Amount != "2180" {
		t.Fatalf("grouped expenses: %+v, %v", summary, err)
	}
}

func assertOperationOrder(t *testing.T, previous, current importer.Operation, sort, order string) {
	t.Helper()

	keyOrder := 0

	switch sort {
	case "amount":
		a, _ := strconv.ParseInt(previous.Amount, 10, 64)
		b, _ := strconv.ParseInt(current.Amount, 10, 64)
		keyOrder = cmp.Compare(a, b)

	case "category":
		if previous.CategoryID == nil && current.CategoryID != nil {
			t.Fatal("categorized operation after uncategorized operation")
		}

		if previous.CategoryID != nil && current.CategoryID == nil {
			return
		}

		if previous.CategoryID != nil {
			names := map[string]string{"groceries": "Супермаркеты", "health": "Здоровье"}
			keyOrder = strings.Compare(names[*previous.CategoryID], names[*current.CategoryID])
		}
	}

	if keyOrder == 0 {
		keyOrder = strings.Compare(previous.ID, current.ID)
	}

	if (order == "asc" && keyOrder >= 0) || (order == "desc" && keyOrder <= 0) {
		t.Fatalf("wrong order for %s %s: %+v then %+v", sort, order, previous, current)
	}
}
