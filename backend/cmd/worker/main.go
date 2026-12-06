package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	app "smart_budget/internal/adapters/httpserver"
	"smart_budget/internal/adapters/kafka"
	"smart_budget/internal/adapters/postgres"
	pgoutbox "smart_budget/internal/adapters/postgres/outbox"
	"smart_budget/internal/app/outbox"
	"smart_budget/internal/domain/push"
	"strings"
	"syscall"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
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

	brokers, err := app.Required("KAFKA_BROKERS")
	if err != nil {
		return err
	}

	client, err := kafka.NewClient(strings.Split(brokers, ","), kgo.ClientID("worker"))
	if err != nil {
		return err
	}
	defer client.Close()

	publisher := outbox.New(pgoutbox.New(db), kafka.NewProducer(client, push.Topic))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", app.Health("worker"))
	mux.HandleFunc("GET /api/ready", app.Ready(db.Ping, client.Ping))

	return app.Serve(ctx, mux, publisher.Run, publisher.Maintain)
}
