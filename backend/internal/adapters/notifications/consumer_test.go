package notifications

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"smart_budget/internal/adapters/kafka"
	pgnotifications "smart_budget/internal/adapters/postgres/notifications"
	delivery "smart_budget/internal/app/notifications"
	"smart_budget/internal/testutil"
	"strings"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"
)

func TestConsumerCommitAfterQuarantine(t *testing.T) {
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		t.Skip("run make test for Kafka integration")
	}

	db := testutil.Database(t)
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)

	defer cancel()

	addresses := strings.Split(brokers, ",")
	topic := "budget-consumer-test-" + strings.ToLower(rand.Text())
	producer, err := kafka.NewClient(addresses)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	create := kmsg.NewPtrCreateTopicsRequest()
	create.Topics = []kmsg.CreateTopicsRequestTopic{{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}}
	created, err := create.RequestWith(ctx, producer)
	if err != nil || len(created.Topics) != 1 || created.Topics[0].ErrorCode != 0 {
		t.Fatalf("create topic: %+v, %v", created, err)
	}

	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)

		defer stop()

		remove := kmsg.NewPtrDeleteTopicsRequest()
		remove.TopicNames = []string{topic}
		if _, err := remove.RequestWith(cleanup, producer); err != nil {
			t.Error(err)
		}
	}()

	publish := func(records ...*kgo.Record) {
		t.Helper()

		for _, record := range records {
			record.Topic = topic
		}

		if err := producer.ProduceSync(ctx, records...).FirstErr(); err != nil {
			t.Fatal(err)
		}
	}

	publish(&kgo.Record{Value: []byte{0xff}}, eventRecord(t, "valid-before-restart", time.Now()))

	svc := delivery.New(pgnotifications.New(db), nil, nil, 0)
	consumeThrough := func(offset int64) {
		t.Helper()

		consumer, err := kafka.NewClient(addresses, kgo.ConsumerGroup(topic), kgo.ConsumeTopics(topic), kgo.DisableAutoCommit(), kgo.BlockRebalanceOnPoll())
		if err != nil {
			t.Fatal(err)
		}
		defer consumer.Close()

		runCtx, stop := context.WithCancel(ctx)
		finished := make(chan error, 1)

		go func() { finished <- Consume(svc, consumer)(runCtx) }()

		defer func() {
			stop()

			if err := <-finished; !errors.Is(err, context.Canceled) {
				t.Errorf("consumer: %v", err)
			}
		}()

		ticker := time.NewTicker(50 * time.Millisecond)

		defer ticker.Stop()

		for consumer.CommittedOffsets()[topic][0].Offset < offset {
			select {
			case <-ctx.Done():
				t.Fatalf("waiting for offset %d: %v", offset, ctx.Err())

			case <-ticker.C:
			}
		}
	}

	consumeThrough(2)
	if scalar(t, db, "SELECT count(*) FROM notifications.rejected_events") != 1 ||
		scalar(t, db, "SELECT count(*) FROM notifications.inbox") != 1 {
		t.Fatal("expected one quarantined and one accepted event")
	}

	publish(eventRecord(t, "valid-after-restart", time.Now()))
	consumeThrough(3)
	if scalar(t, db, "SELECT count(*) FROM notifications.inbox") != 2 {
		t.Fatal("consumer did not continue after restart")
	}
}
