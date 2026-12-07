package notifications

import (
	"context"
	"smart_budget/internal/adapters/pushwire"
	delivery "smart_budget/internal/app/notifications"

	"github.com/twmb/franz-go/pkg/kgo"
)

const consumerBatchSize = 100

func Accept(ctx context.Context, svc *delivery.Service, record *kgo.Record) error {
	event, err := push.Unmarshal(record.Value)

	return svc.Accept(ctx, delivery.Position{Topic: record.Topic, Partition: record.Partition, Offset: record.Offset}, event, err)
}

func Consume(svc *delivery.Service, client *kgo.Client) func(context.Context) error {
	return func(ctx context.Context) error {
		defer client.AllowRebalance()

		for {
			fetches := client.PollRecords(ctx, consumerBatchSize)
			if ctx.Err() != nil {
				return ctx.Err()
			}

			if errs := fetches.Errors(); len(errs) > 0 {
				client.AllowRebalance()

				return errs[0].Err
			}

			for _, record := range fetches.Records() {
				if err := Accept(ctx, svc, record); err != nil {
					client.AllowRebalance()

					return err
				}

				if err := client.CommitRecords(ctx, record); err != nil {
					client.AllowRebalance()

					return err
				}
			}

			client.AllowRebalance()
		}
	}
}
