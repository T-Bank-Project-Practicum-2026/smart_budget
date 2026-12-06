package outbox_test

import (
	"context"
	"crypto/rand"
	"os"
	"smart_budget/internal/adapters/kafka"
	"smart_budget/internal/adapters/notifications"
	pgfinance "smart_budget/internal/adapters/postgres/finance"
	pgnotifications "smart_budget/internal/adapters/postgres/notifications"
	pgoutbox "smart_budget/internal/adapters/postgres/outbox"
	"smart_budget/internal/adapters/pushwire"
	"smart_budget/internal/adapters/tbankcsv"
	"smart_budget/internal/app/budget"
	"smart_budget/internal/app/importer"
	delivery "smart_budget/internal/app/notifications"
	"smart_budget/internal/app/outbox"
	servicesv1 "smart_budget/internal/gen/smartbudget/services/v1"
	"smart_budget/internal/testutil"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"google.golang.org/protobuf/proto"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"
)

func TestQuarantinePublishReplayAndCleanup(t *testing.T) {
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		t.Skip("run make test for Kafka integration")
	}

	db := testutil.Database(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)

	defer cancel()

	topic := "budget-test-" + strings.ToLower(rand.Text())
	client, err := kafka.NewClient(strings.Split(brokers, ","))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	create := kmsg.NewPtrCreateTopicsRequest()
	create.Topics = []kmsg.CreateTopicsRequestTopic{{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}}
	response, err := create.RequestWith(ctx, client)
	if err != nil {
		t.Fatal(err)
	}

	for _, result := range response.Topics {
		if result.ErrorCode != 0 {
			t.Fatalf("create topic: %d", result.ErrorCode)
		}
	}

	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)

		defer stop()

		request := kmsg.NewPtrDeleteTopicsRequest()
		request.TopicNames = []string{topic}
		if _, err := request.RequestWith(cleanup, client); err != nil {
			t.Error(err)
		}
	}()

	consumer, err := kafka.NewClient(strings.Split(brokers, ","), kgo.ConsumePartitions(map[string]map[int32]kgo.Offset{topic: {0: kgo.NewOffset().AtStart()}}))
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	_, err = db.Exec(ctx, `INSERT INTO app.users(id,email,password_hash) VALUES('u','u@example.test','unused');
 INSERT INTO app.notifications(id,user_id,request_key,title,body) VALUES('bad','u','bad','t','b'),('good','u','good','t','b');
 INSERT INTO app.outbox(id,payload,created_at) VALUES('bad','{}',now()-interval '1 minute');
 INSERT INTO notifications.subscriptions(id,user_id,endpoint,p256dh,auth,session_id,expires_at)
 VALUES('sub','u','https://example.test/push','test','test','session',now()+interval '1 hour');`)
	if err != nil {
		t.Fatal(err)
	}

	payload, err := push.Encode(push.Event{ID: "good", UserID: "u", Title: "test", CreatedAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}

	if _, err = db.Exec(ctx, "INSERT INTO app.outbox(id,payload) VALUES('good',$1)", payload); err != nil {
		t.Fatal(err)
	}

	publisher := outbox.New(pgoutbox.New(db), kafka.NewProducer(client, topic))

	for range 2 {
		sent, err := publisher.PublishOne(ctx)
		if err != nil || !sent {
			t.Fatalf("publish: sent=%v err=%v", sent, err)
		}
	}

	var quarantined bool

	if err = db.QueryRow(ctx, "SELECT failed_at IS NOT NULL AND last_error='invalid_payload' FROM app.outbox WHERE id='bad'").Scan(&quarantined); err != nil || !quarantined {
		t.Fatalf("quarantine=%v err=%v", quarantined, err)
	}

	// Брокер уже принял событие, но worker упал до записи published_at.
	if _, err = db.Exec(ctx, "UPDATE app.outbox SET published_at=NULL WHERE id='good'"); err != nil {
		t.Fatal(err)
	}

	if sent, err := publisher.PublishOne(ctx); err != nil || !sent {
		t.Fatalf("republish: %v %v", sent, err)
	}

	svc := delivery.New(pgnotifications.New(db), nil, nil, 0)
	count := 0

	for count < 2 {
		fetches := consumer.PollRecords(ctx, 2)
		if errs := fetches.Errors(); len(errs) > 0 {
			t.Fatal(errs)
		}

		for _, record := range fetches.Records() {
			message := &servicesv1.NotificationRequested{}
			if err := proto.Unmarshal(record.Value, message); err != nil || message.Id != "good" || string(record.Key) != "u" {
				t.Fatalf("Kafka Protobuf contract: %v %v", message, err)
			}

			if err := notifications.Accept(ctx, svc, record); err != nil {
				t.Fatal(err)
			}

			count++
		}
	}

	var inbox, jobs int

	if err = db.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM notifications.inbox WHERE id='good'),
 (SELECT count(*) FROM notifications.jobs WHERE event_id='good' AND subscription_id='sub' AND state='pending')`).Scan(&inbox, &jobs); err != nil || inbox != 1 || jobs != 1 {
		t.Fatalf("inbox=%d jobs=%d err=%v", inbox, jobs, err)
	}

	if _, err = db.Exec(ctx, "UPDATE app.outbox SET published_at=now()-interval '31 days' WHERE id='good'"); err != nil {
		t.Fatal(err)
	}

	if err = publisher.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}

	var retained int

	if err = db.QueryRow(ctx, "SELECT count(*) FROM app.outbox").Scan(&retained); err != nil || retained != 1 {
		t.Fatalf("retain quarantine, remove published: %d %v", retained, err)
	}

	testBudgetPublishRecovery(t, ctx, db, client, consumer, topic)
}

func testBudgetPublishRecovery(t *testing.T, ctx context.Context, db *pgxpool.Pool, client, consumer *kgo.Client, topic string) {
	t.Helper()

	// At 90% exactly one new event is saved without a Kafka connection from the API.
	month := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	category := "groceries"
	_, err := budget.New(pgfinance.New(db)).Save(ctx, "u", month, budget.Input{
		PlannedIncomeKopecks: "10000", Mode: "fixed",
		Limits: []budget.LimitInput{{CategoryID: category, LimitKopecks: new("10000")}},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = importer.New(pgfinance.New(db), tbankcsv.Parse).CreateOperation(ctx, "u", "budget-outbox-test", importer.CreateOperationInput{
		OccurredAt: month, Amount: "-9000", Merchant: "Магазин", CategoryID: &category,
	})
	if err != nil {
		t.Fatal(err)
	}

	unavailable, err := kafka.NewClient([]string{"127.0.0.1:1"})
	if err != nil {
		t.Fatal(err)
	}

	unavailable.Close()
	publisher := outbox.New(pgoutbox.New(db), kafka.NewProducer(unavailable, topic))
	if sent, err := publisher.PublishOne(ctx); err != nil || sent {
		t.Fatalf("publish with unavailable broker: %v %v", sent, err)
	}

	var (
		id       string
		attempts int
	)

	err = db.QueryRow(ctx, `SELECT n.id, o.attempts
		FROM app.notifications n JOIN app.outbox o USING (id)
		WHERE n.kind='budget_threshold' AND o.published_at IS NULL`).Scan(&id, &attempts)
	if err != nil || attempts != 1 {
		t.Fatalf("pending budget event: %q, attempts=%d, %v", id, attempts, err)
	}

	if _, err := db.Exec(ctx, "UPDATE app.outbox SET next_at=now() WHERE id=$1", id); err != nil {
		t.Fatal(err)
	}

	publisher = outbox.New(pgoutbox.New(db), kafka.NewProducer(client, topic))
	if sent, err := publisher.PublishOne(ctx); err != nil || !sent {
		t.Fatalf("publish after recovery: %v %v", sent, err)
	}

	fetches := consumer.PollRecords(ctx, 1)
	if errs := fetches.Errors(); len(errs) != 0 {
		t.Fatal(errs)
	}

	records := fetches.Records()
	if len(records) != 1 {
		t.Fatalf("budget event records: %d", len(records))
	}

	event, err := push.Unmarshal(records[0].Value)
	if err != nil || event.ID != id || event.UserID != "u" || !strings.Contains(event.Body, "80%") {
		t.Fatalf("budget event: %+v, %v", event, err)
	}
}
