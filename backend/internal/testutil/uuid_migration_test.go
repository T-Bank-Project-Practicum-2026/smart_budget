package testutil_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	pgauth "smart_budget/internal/adapters/postgres/auth"
	pgfinance "smart_budget/internal/adapters/postgres/finance"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/app/importer"
	"smart_budget/internal/db/notificationsdb"
	"smart_budget/internal/testutil"
	"smart_budget/migrations"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestUUIDMigrationPreservesPublicIDsAndReferences(t *testing.T) {
	pool := testutil.Database(t)
	ctx := t.Context()
	db := stdlib.OpenDBFromPool(pool)

	defer func() { _ = db.Close() }()

	app, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files)
	if err != nil {
		t.Fatal(err)
	}

	files, err := fs.Sub(migrations.Files, "notifications")
	if err != nil {
		t.Fatal(err)
	}

	notifications, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithTableName("notifications.goose_db_version"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := notifications.DownTo(ctx, 3); err != nil {
		t.Fatal(err)
	}

	if _, err := app.DownTo(ctx, 12); err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, `
INSERT INTO app.users(id, email, password_hash) VALUES ('Legacy-User', 'legacy@example.test', 'hash');
INSERT INTO app.auth_sessions(id, user_id, refresh_hash, expires_at)
    VALUES ('Legacy-Session', 'Legacy-User', 'current-refresh', now() + interval '1 day');
INSERT INTO app.rotated_refresh_tokens(refresh_hash, session_id) VALUES ('old-refresh', 'Legacy-Session');
INSERT INTO app.ledger_periods(user_id, month, timezone) VALUES ('Legacy-User', DATE '2026-11-01', 'UTC');
INSERT INTO app.budgets(user_id, month, planned_income_kopecks, mode) VALUES ('Legacy-User', DATE '2026-11-01', 500, 'fixed');
INSERT INTO app.budget_limits(user_id, month, category_id, limit_kopecks) VALUES ('Legacy-User', DATE '2026-11-01', 'groceries', 200);
INSERT INTO app.imports(id, user_id, file_name, file_hash) VALUES ('Legacy-Import', 'Legacy-User', 'legacy.csv', 'hash');
INSERT INTO app.operations(id, user_id, import_id, external_id, occurred_at, month, amount_kopecks, currency, merchant, row_hash)
    VALUES ('Legacy-Operation', 'Legacy-User', 'Legacy-Import', 'bank-key', TIMESTAMPTZ '2026-11-01 00:00:00Z', DATE '2026-11-01', -150, 'RUB', 'Store', 'hash'),
 ('Second-Operation', 'Legacy-User', 'Legacy-Import', 'second-key', TIMESTAMPTZ '2026-11-01 00:00:00Z', DATE '2026-11-01', 1, 'RUB', 'Store', 'hash');
INSERT INTO app.audit_log(id, user_id, actor_id, entity_type, entity_id, action, new_value)
    VALUES ('Legacy-Audit', 'Legacy-User', 'Legacy-User', 'operation', 'Legacy-Operation', 'operation.created', '{"id":"Legacy-Operation"}');
INSERT INTO app.goals(id, user_id, name, target_kopecks) VALUES ('Legacy-Goal', 'Legacy-User', 'Goal', 300);
INSERT INTO app.goal_contributions(goal_id, request_key, amount_kopecks) VALUES ('Legacy-Goal', 'key', 10);
INSERT INTO app.notifications(id, user_id, request_key, title, body) VALUES ('EVNT2345', 'Legacy-User', 'legacy-event', 'title', 'body');
INSERT INTO app.outbox(id, payload) VALUES ('EVNT2345', '{"id":"EVNT2345","userId":"Legacy-User"}');
INSERT INTO notifications.subscriptions(id, user_id, endpoint, p256dh, auth, session_id, expires_at)
    VALUES ('Legacy-Subscription', 'Legacy-User', 'example.test', 'key', 'auth', 'Legacy-Session', now() + interval '1 day');
INSERT INTO notifications.inbox(id, payload) VALUES ('EVNT2345', '{"id":"EVNT2345","userId":"Legacy-User"}');
INSERT INTO notifications.jobs(event_id, subscription_id) VALUES ('EVNT2345', 'Legacy-Subscription')`)
	if err != nil {
		t.Fatal(err)
	}

	tokens, err := auth.NewTokens(strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}

	access, err := tokens.Issue("Legacy-User", "Legacy-Session", time.Now())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, "UPDATE app.auth_sessions SET refresh_hash=$1", auth.Hash("current-refresh")); err != nil {
		t.Fatal(err)
	}

	ops := importer.New(pgfinance.New(pool), nil)
	// Сериализуем курсор в формате, выпущенном API до миграции.
	scope, err := json.Marshal([]string{"Legacy-User", "", "", importer.SortOccurredAt, importer.OrderDescending})
	if err != nil {
		t.Fatal(err)
	}

	cursor, err := json.Marshal(struct {
		Scope         [sha256.Size]byte
		ID            string
		Time          time.Time
		Amount        int64
		Uncategorized bool
	}{
		Scope: sha256.Sum256(scope), ID: "Second-Operation",
		Time: time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC), Amount: 1, Uncategorized: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	query := importer.OperationQuery{
		Sort: importer.SortOccurredAt, Order: importer.OrderDescending, Limit: 1,
		Cursor: base64.RawURLEncoding.EncodeToString(cursor),
	}

	if _, err := app.Up(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := notifications.Up(ctx); err != nil {
		t.Fatal(err)
	}

	var ok bool

	if err := pool.QueryRow(ctx, `
SELECT u.id_uuid = '946746be-032f-502a-86be-f0eee60d92a3'::uuid
   AND n.id_uuid = 'ead650ac-a6c1-5348-928e-c5efe72bbf5a'::uuid
   AND b.category_id = 'groceries' AND e.amount = 150 AND c.amount_kopecks = 10
   AND op.external_id = 'bank-key' AND a.entity_id = op.id AND a.new_value->>'id' = op.id
   AND o.payload->>'id' = n.id AND o.payload->>'userId' = u.id
FROM app.users u
JOIN app.auth_sessions s ON u.id_uuid = s.user_id_uuid
JOIN app.rotated_refresh_tokens r ON r.session_id_uuid = s.id_uuid
JOIN app.ledger_periods l ON l.user_id_uuid = u.id_uuid
JOIN app.budgets p ON (p.user_id_uuid, p.month) = (l.user_id_uuid, l.month)
JOIN app.budget_limits b ON (b.user_id_uuid, b.month) = (p.user_id_uuid, p.month)
JOIN app.operations op ON op.user_id_uuid = u.id_uuid
JOIN app.budget_expenses e ON (e.user_id, e.month) = (op.user_id, op.month)
JOIN app.imports i ON i.id_uuid = op.import_id_uuid
JOIN app.audit_log a ON a.user_id_uuid = u.id_uuid AND a.actor_id_uuid = u.id_uuid
JOIN app.goals g ON g.user_id_uuid = u.id_uuid
JOIN app.goal_contributions c ON c.goal_id_uuid = g.id_uuid
JOIN app.notifications n ON n.user_id_uuid = u.id_uuid
JOIN app.outbox o ON o.id_uuid = n.id_uuid
JOIN notifications.inbox ni ON ni.id_uuid = n.id_uuid
JOIN notifications.jobs j ON j.event_id_uuid = ni.id_uuid
JOIN notifications.subscriptions ns ON ns.id_uuid = j.subscription_id_uuid AND ns.session_id_uuid = s.id_uuid AND ns.user_id_uuid = u.id_uuid
WHERE op.id = 'Legacy-Operation' AND u.id = 'Legacy-User' AND s.id = 'Legacy-Session' AND r.refresh_hash = 'old-refresh' AND i.id = 'Legacy-Import'`).Scan(&ok); err != nil || !ok {
		t.Fatalf("legacy references after migration: matched=%v err=%v", ok, err)
	}

	rows, _, err := ops.OperationsPage(ctx, "Legacy-User", query)
	if err != nil || len(rows) != 1 || rows[0].ID != "Legacy-Operation" {
		t.Fatalf("cursor after migration: %+v %v", rows, err)
	}

	authService := auth.NewService(pgauth.New(pool), tokens, auth.Passwords{})
	identity, err := authService.Identity(ctx, access)
	if err != nil || identity.ID != "Legacy-Session" || identity.UserID != "Legacy-User" {
		t.Fatalf("identity after migration: %+v %v", identity, err)
	}

	refreshed, err := authService.Refresh(ctx, "current-refresh")
	if err != nil || refreshed.Refresh == "" {
		t.Fatalf("refresh after migration: %v", err)
	}

	const newID = "6d181047-c21c-4d7e-b28e-05ecffe8a70c"

	if err := pool.QueryRow(ctx, `INSERT INTO app.users(id, email, password_hash) VALUES ($1, 'new@example.test', 'hash')
    RETURNING id_uuid::text = id`, newID).Scan(&ok); err != nil || !ok {
		t.Fatalf("new UUID must equal its public ID: matched=%v err=%v", ok, err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "SET LOCAL ROLE budget_notifications"); err != nil {
		t.Fatal(err)
	}

	q := notificationsdb.New(tx)
	if n, err := q.AcceptEvent(ctx, notificationsdb.AcceptEventParams{ID: "EVNT2345", Payload: []byte(`{}`)}); err != nil || n != 0 {
		t.Fatalf("legacy replay: inserted=%d err=%v", n, err)
	}

	if _, err := q.AcceptEvent(ctx, notificationsdb.AcceptEventParams{ID: "SECOND2345", Payload: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}

	if err := q.CreateDeliveryJobs(ctx, notificationsdb.CreateDeliveryJobsParams{EventID: "SECOND2345", UserID: "Legacy-User"}); err != nil {
		t.Fatal(err)
	}

	if _, err := tx.Exec(ctx, "DELETE FROM notifications.subscriptions WHERE id = 'Legacy-Subscription'"); err != nil {
		t.Fatal(err)
	}

	if err := tx.QueryRow(ctx, "SELECT NOT EXISTS (SELECT 1 FROM notifications.jobs)").Scan(&ok); err != nil || !ok {
		t.Fatalf("UUID foreign key must cascade on subscription deletion: matched=%v err=%v", ok, err)
	}

	_, err = pool.Exec(ctx, "INSERT INTO app.outbox(id, payload) VALUES ('unknown-notification', '{}')")

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) || pgErr.Code != "23503" || pgErr.ConstraintName != "outbox_id_uuid_fkey" {
		t.Fatalf("UUID foreign key must reject an unknown notification: %v", err)
	}
}
