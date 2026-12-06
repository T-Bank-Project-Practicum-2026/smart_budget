package postgres_test

import (
	pgfinance "smart_budget/internal/adapters/postgres/finance"
	"smart_budget/internal/adapters/tbankcsv"
	"smart_budget/internal/app/importer"
	"smart_budget/internal/testutil"
	"smart_budget/migrations"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestCategoryMigrationPreservesOperations(t *testing.T) {
	pool := testutil.Database(t)
	ctx := t.Context()
	db := stdlib.OpenDBFromPool(pool)

	defer func() { _ = db.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := provider.DownTo(ctx, 6); err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, `INSERT INTO app.users(id,email,password_hash) VALUES ('a','a@example.test','unused');
		INSERT INTO app.imports(id,user_id,file_name,file_hash) VALUES ('import-a','a','test.csv','hash');
		INSERT INTO app.ledger_periods(user_id,month,timezone) VALUES ('a','2026-11-01','UTC');
		INSERT INTO app.operations
			(id,user_id,import_id,external_id,occurred_at,month,amount_kopecks,currency,merchant,row_hash)
		VALUES ('before-migration','a','import-a','external','2026-11-20T00:00:00Z','2026-11-01',-1250,'RUB','store','hash')`)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}

	service := importer.New(pgfinance.New(pool), tbankcsv.Parse)
	rows, err := service.ListOperations(ctx, "a")
	if err != nil || len(rows) != 1 || rows[0].ID != "before-migration" || rows[0].Amount != "-1250" || rows[0].CategoryID != nil {
		t.Fatalf("existing operations: %+v, %v", rows, err)
	}

	category := "groceries"
	changed, err := service.ChangeOperationCategory(ctx, "a", rows[0].ID, &category)
	if err != nil || changed.CategoryID == nil || *changed.CategoryID != category {
		t.Fatalf("categorize existing operation: %+v, %v", changed, err)
	}
}
