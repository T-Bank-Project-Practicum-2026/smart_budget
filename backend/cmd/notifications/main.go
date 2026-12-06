package main

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"log"
	"os"
	"os/signal"
	app "smart_budget/internal/adapters/httpserver"
	"smart_budget/internal/adapters/kafka"
	"smart_budget/internal/adapters/notifications"
	"smart_budget/internal/adapters/postgres"
	pgnotifications "smart_budget/internal/adapters/postgres/notifications"
	"smart_budget/internal/adapters/pushwire"
	"smart_budget/internal/adapters/rpc"
	"smart_budget/internal/adapters/webpush"
	delivery "smart_budget/internal/app/notifications"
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

	settings := map[string]string{}

	for _, key := range []string{"KAFKA_BROKERS", "NOTIFICATIONS_TOKEN", "VAPID_PUBLIC_KEY", "VAPID_PRIVATE_KEY", "VAPID_SUBJECT", "AUTH_API_URL"} {
		value, err := app.Required(key)
		if err != nil {
			return err
		}

		settings[key] = value
	}

	privateBytes, err := base64.RawURLEncoding.DecodeString(settings["VAPID_PRIVATE_KEY"])
	if err != nil {
		return errors.New("invalid VAPID private key")
	}

	private, err := ecdh.P256().NewPrivateKey(privateBytes)
	if err != nil {
		return errors.New("invalid VAPID private key")
	}

	if base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes()) != settings["VAPID_PUBLIC_KEY"] {
		return errors.New("VAPID keys do not match")
	}

	dbctx, cancel := context.WithTimeout(ctx, dbStartupTimeout)

	defer cancel()

	db, err := postgres.NewPool(dbctx, "")
	if err != nil {
		return err
	}
	defer db.Close()

	client, err := kafka.NewClient(strings.Split(settings["KAFKA_BROKERS"], ","), kgo.ClientID("notifications"), kgo.ConsumerGroup("notifications-v2"), kgo.ConsumeTopics(push.Topic), kgo.DisableAutoCommit(), kgo.BlockRebalanceOnPoll())
	if err != nil {
		return err
	}
	defer client.Close()

	token := settings["NOTIFICATIONS_TOKEN"]
	rpcClient := rpc.NewHTTPClient()

	defer rpcClient.CloseIdleConnections()

	pushClient := webpush.NewHTTPClient()

	defer pushClient.CloseIdleConnections()

	sender := &webpush.Sender{HTTPClient: pushClient, PublicKey: settings["VAPID_PUBLIC_KEY"], PrivateKey: settings["VAPID_PRIVATE_KEY"], Subject: settings["VAPID_SUBJECT"]}
	svc := delivery.New(pgnotifications.New(db), rpc.NewAuthClient(rpcClient, settings["AUTH_API_URL"], token), sender, 0)

	return app.Serve(ctx, notifications.Handler(svc, token, db.Ping, client.Ping), notifications.Consume(svc, client), svc.Deliver, svc.Maintain)
}
