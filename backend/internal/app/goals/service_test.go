package goals

import (
	"errors"
	pgfinance "smart_budget/internal/adapters/postgres/finance"
	domain "smart_budget/internal/domain/finance"
	"smart_budget/internal/testutil"
	"smart_budget/migrations"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestCalendarRecommendation(t *testing.T) {
	location := time.FixedZone("UTC+7", 7*60*60)
	now := time.Date(2026, 10, 31, 22, 0, 0, 0, location)
	sameDay := now.Add(-time.Hour)
	nextMonth := now.Add(3 * time.Hour)
	december := time.Date(2026, 12, 1, 0, 0, 0, 0, location)
	yesterday := now.AddDate(0, 0, -1)

	for _, tc := range []struct {
		name     string
		deadline *time.Time
		current  int64
		want     *string
	}{
		{"calendar months", &december, 0, new("300000")},
		{"same local day", &sameDay, 0, new("900000")},
		{"local midnight", &nextMonth, 1, new("450000")},
		{"past", &yesterday, 0, nil},
		{"no deadline", nil, 0, nil},
		{"complete", &yesterday, 900000, new("0")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := domain.RecommendedMonthly(domain.Goal{TargetKopecks: 900000, CurrentKopecks: tc.current, Deadline: tc.deadline}, now)
			if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
				t.Fatalf("recommendation: got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGoalContributionAndConcurrentLimit(t *testing.T) {
	pool := testutil.Database(t)
	ctx := t.Context()
	db := stdlib.OpenDBFromPool(pool)

	defer func() { _ = db.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := provider.DownTo(ctx, 7); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, `INSERT INTO app.users(id,email,password_hash) VALUES ('u','u@example.test','unused');
INSERT INTO app.goals(id,user_id,name,target_kopecks,current_kopecks) VALUES ('existing','u','Existing',2000,750)`); err != nil {
		t.Fatal(err)
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}

	var amount int64

	if err := pool.QueryRow(ctx, "SELECT amount_kopecks FROM app.goal_contributions WHERE goal_id='existing' AND request_key IS NULL").Scan(&amount); err != nil || amount != 750 {
		t.Fatalf("initial balance: %d, %v", amount, err)
	}

	svc := New(pgfinance.New(pool))

	const key = "contribution-key-1"

	var group sync.WaitGroup

	for range 2 {
		group.Go(func() {
			goal, err := svc.AddProgress(ctx, "u", "existing", key, ProgressInput{AmountKopecks: "1250"})
			if err != nil || goal.CurrentKopecks != "2000" {
				t.Errorf("contribution: %+v, %v", goal, err)
			}
		})
	}

	group.Wait()

	if _, err := svc.AddProgress(ctx, "u", "existing", key, ProgressInput{AmountKopecks: "1"}); !errors.Is(err, ErrContributionConflict) {
		t.Fatalf("conflicting amount: %v", err)
	}

	var entries int

	if err := pool.QueryRow(ctx, "SELECT count(*) FROM app.audit_log WHERE action='goal.contribution_added' AND entity_id='existing'").Scan(&entries); err != nil || entries != 1 {
		t.Fatalf("audit: %d, %v", entries, err)
	}

	for range 8 {
		if _, err := svc.Create(ctx, "u", CreateInput{Name: "Savings", TargetKopecks: "1000"}); err != nil {
			t.Fatal(err)
		}
	}

	results := make(chan error, 2)

	for range 2 {
		group.Go(func() {
			_, err := svc.Create(ctx, "u", CreateInput{Name: "Savings", TargetKopecks: "1000"})

			results <- err
		})
	}

	group.Wait()
	close(results)

	var created int

	for err := range results {
		if err == nil {
			created++
		} else if !errors.Is(err, ErrMaxGoalsReached) {
			t.Fatal(err)
		}
	}

	if created != 1 {
		t.Fatalf("created %d goals, want 1", created)
	}
}
