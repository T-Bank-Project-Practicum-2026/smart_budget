package kafka

import (
	"context"
	"smart_budget/internal/adapters/pushwire"
	domain "smart_budget/internal/domain/push"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	client *kgo.Client
	topic  string
}

func NewProducer(client *kgo.Client, topic string) *Producer {
	return &Producer{client: client, topic: topic}
}

func (p *Producer) Publish(ctx context.Context, event domain.Event) error {
	payload, err := push.Marshal(event)
	if err != nil {
		return err
	}

	return p.client.ProduceSync(ctx, &kgo.Record{Topic: p.topic, Key: []byte(event.UserID), Value: payload}).FirstErr()
}
