package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"smart_budget/internal/adapters/postgres"
	"smart_budget/migrations"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

const (
	appBaseline           = 4
	notificationsBaseline = 3
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down" && os.Args[1] != "status") {
		return errors.New("usage: migrate up|down|status")
	}

	command := os.Args[1]

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	ctx, cancel := context.WithTimeout(ctx, time.Minute)

	defer cancel()

	pool, err := postgres.NewPool(ctx, "")
	if err != nil {
		return err
	}
	defer pool.Close()

	db := stdlib.OpenDBFromPool(pool)

	defer func() { _ = db.Close() }()

	if err := requireCurrentHistory(ctx, db); err != nil {
		return err
	}

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}

	if command == "down" {
		applied, err := provider.Down(ctx)
		if err != nil {
			return fmt.Errorf("roll back app migration: %w", err)
		}

		log.Printf("rolled back app migration: %s", applied.Source.Path)

		return nil
	}

	if command == "up" {
		applied, err := provider.Up(ctx)
		if err != nil {
			return err
		}

		log.Printf("applied app migrations: %d", len(applied))
	}

	notificationFiles, err := fs.Sub(migrations.Files, "notifications")
	if err != nil {
		return err
	}

	notificationProvider, err := goose.NewProvider(goose.DialectPostgres, db, notificationFiles, goose.WithTableName("notifications.goose_db_version"), goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}

	if command == "up" {
		applied, err := notificationProvider.Up(ctx)
		if err != nil {
			return err
		}

		log.Printf("applied notifications migrations: %d", len(applied))

		for role, variable := range map[string]string{"budget_api": "API_DB_PASSWORD", "budget_worker": "WORKER_DB_PASSWORD", "budget_notifications": "NOTIFICATIONS_DB_PASSWORD"} {
			password := os.Getenv(variable)
			if password == "" {
				return fmt.Errorf("%s is required", variable)
			}

			var statement string

			if err := pool.QueryRow(ctx, "SELECT format('ALTER ROLE %I LOGIN PASSWORD %L', $1::text, $2::text)", role, password).Scan(&statement); err != nil {
				return errors.New("cannot configure database role")
			}

			if _, err := pool.Exec(ctx, statement); err != nil {
				return errors.New("cannot configure database role")
			}
		}

		return nil
	}

	for _, p := range []*goose.Provider{provider, notificationProvider} {
		status, err := p.Status(ctx)
		if err != nil {
			return err
		}

		for _, migration := range status {
			log.Printf("%s: %s", migration.Source.Path, migration.State)
		}
	}

	return nil
}

func requireCurrentHistory(ctx context.Context, db *sql.DB) error {
	for _, history := range []struct {
		table    string
		baseline int64
	}{
		{table: "public.goose_db_version", baseline: appBaseline},
		{table: "notifications.goose_db_version", baseline: notificationsBaseline},
	} {
		var exists bool

		if err := db.QueryRowContext(ctx, "SELECT to_regclass($1) IS NOT NULL", history.table).Scan(&exists); err != nil {
			return fmt.Errorf("check migration history %s: %w", history.table, err)
		}

		if !exists {
			continue
		}

		var old bool

		query := "SELECT EXISTS (SELECT 1 FROM " + history.table + " WHERE version_id > 0 AND version_id < $1)"
		if err := db.QueryRowContext(ctx, query, history.baseline).Scan(&old); err != nil {
			return fmt.Errorf("read migration history %s: %w", history.table, err)
		}

		if old {
			return fmt.Errorf("old migration history in %s: this release requires a fresh database (see README)", history.table)
		}
	}

	return nil
}
