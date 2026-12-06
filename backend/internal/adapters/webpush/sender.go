package webpush

import (
	"context"
	"encoding/json"
	"smart_budget/internal/domain/push"
	"strings"

	wire "github.com/SherClockHolmes/webpush-go"
	"github.com/google/uuid"
)

type Sender struct {
	HTTPClient wire.HTTPClient
	PublicKey  string
	PrivateKey string
	Subject    string
}

func (s *Sender) Send(ctx context.Context, subscription push.Subscription, event push.Event, ttl int) (int, string, error) {
	sub := wire.Subscription{Endpoint: subscription.Endpoint, Keys: wire.Keys{P256dh: subscription.P256dh, Auth: subscription.Auth}}

	// Push может прийти после выхода. Подробности доступны после входа.
	body, _ := json.Marshal(map[string]string{"id": event.ID, "title": "Умный бюджет", "body": "У вас новое уведомление. Откройте приложение, чтобы прочитать его.", "url": "/"})
	sendCtx, cancel := context.WithTimeout(ctx, requestTimeout)

	defer cancel()

	response, err := wire.SendNotificationWithContext(sendCtx, body, &sub, &wire.Options{
		HTTPClient: s.HTTPClient, Subscriber: s.Subject, VAPIDPublicKey: s.PublicKey, VAPIDPrivateKey: s.PrivateKey,
		TTL: ttl, Topic: topic(event.ID),
	})
	if response == nil {
		return 0, "", err
	}

	defer func() { _ = response.Body.Close() }()

	return response.StatusCode, response.Header.Get("Retry-After"), err
}

func topic(id string) string {
	if parsed, err := uuid.Parse(id); err == nil && parsed.Version() == 4 && parsed.String() == id {
		return strings.ReplaceAll(id, "-", "")
	}

	return id
}
