package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"smart_budget/internal/adapters/httpapi"
	"smart_budget/internal/adapters/postgres"
	pgauth "smart_budget/internal/adapters/postgres/auth"
	pgfinance "smart_budget/internal/adapters/postgres/finance"
	pgnotifications "smart_budget/internal/adapters/postgres/notifications"
	"smart_budget/internal/adapters/rpc"
	"smart_budget/internal/adapters/tbankcsv"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/app/budget"
	"smart_budget/internal/app/goals"
	"smart_budget/internal/app/importer"
	"smart_budget/internal/app/notifications"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	app "smart_budget/internal/adapters/httpserver"
)

const dbStartupTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	dbctx, cancel := context.WithTimeout(ctx, dbStartupTimeout)

	defer cancel()

	db, err := postgres.NewPool(dbctx, "")
	if err != nil {
		return err
	}
	defer db.Close()

	httpClient := rpc.NewHTTPClient()

	defer httpClient.CloseIdleConnections()

	srv, err := buildAPI(db, httpClient)
	if err != nil {
		return err
	}

	return app.Serve(ctx, srv.Handler())
}

func buildAPI(db *pgxpool.Pool, httpClient *http.Client) (*server.Server, error) {
	url, err := app.Required("NOTIFICATIONS_URL")
	if err != nil {
		return nil, err
	}

	token, err := app.Required("NOTIFICATIONS_TOKEN")
	if err != nil {
		return nil, err
	}

	key, err := app.Required("VAPID_PUBLIC_KEY")
	if err != nil {
		return nil, err
	}

	origins, err := app.Required("APP_ORIGINS")
	if err != nil {
		return nil, err
	}

	secret, err := app.Required("JWT_SECRET")
	if err != nil {
		return nil, err
	}

	tokens, err := auth.NewTokens(secret)
	if err != nil {
		return nil, err
	}

	passwords, err := auth.NewPasswords()
	if err != nil {
		return nil, err
	}

	service := auth.NewService(pgauth.New(db), tokens, passwords)

	finance := pgfinance.New(db)

	secure := false
	if value := os.Getenv("AUTH_COOKIE_SECURE"); value != "" {
		secure, err = strconv.ParseBool(value)
		if err != nil {
			return nil, errors.New("invalid AUTH_COOKIE_SECURE")
		}
	}

	allowedOrigins := strings.Split(origins, ",")

	for i, origin := range allowedOrigins {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			return nil, errors.New("APP_ORIGINS must not contain empty origins")
		}

		allowedOrigins[i] = origin
		if strings.HasPrefix(origin, "https://") && !secure {
			return nil, errors.New("HTTPS origins require AUTH_COOKIE_SECURE=true")
		}
	}

	return &server.Server{
		Auth: service, Imports: importer.New(finance, tbankcsv.Parse),
		Goals: goals.New(finance), Budget: budget.New(finance),
		SecureCookies: secure, Origins: allowedOrigins, Ready: db.Ping,
		Token: token, PublicKey: key, Subscriptions: rpc.NewSubscriptionsClient(httpClient, url, token),
		NotificationQueue: notifications.NewQueue(pgnotifications.NewQueue(db)),
		Metrics:           server.NewMetrics(),
	}, nil
}
