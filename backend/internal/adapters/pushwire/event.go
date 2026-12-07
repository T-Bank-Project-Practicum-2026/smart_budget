package push

import (
	"errors"
	domain "smart_budget/internal/domain/push"
	servicesv1 "smart_budget/internal/gen/smartbudget/services/v1"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const Topic = domain.Topic

type Event = domain.Event

// Encode готовит ProtoJSON для хранения в outbox.
const (
	maxPayloadBytes = 8 << 10
	maxIDBytes      = 100
	maxTitleBytes   = 200
	maxBodyBytes    = 1000
)

func Encode(event Event) ([]byte, error) {
	message := eventMessage(event)
	if err := validate(message); err != nil {
		return nil, err
	}

	return protojson.Marshal(message)
}

func Decode(data []byte) (Event, error) {
	message := &servicesv1.NotificationRequested{}
	if len(data) > maxPayloadBytes {
		return Event{}, errors.New("invalid push event")
	}

	if err := protojson.Unmarshal(data, message); err != nil {
		return Event{}, errors.New("invalid push event")
	}

	return fromMessage(message)
}

// Marshal готовит бинарное Protobuf-сообщение для Kafka.
func Marshal(event Event) ([]byte, error) {
	message := eventMessage(event)
	if err := validate(message); err != nil {
		return nil, err
	}

	return proto.Marshal(message)
}

func Unmarshal(data []byte) (Event, error) {
	message := &servicesv1.NotificationRequested{}
	if len(data) > maxPayloadBytes || proto.Unmarshal(data, message) != nil {
		return Event{}, errors.New("invalid push event")
	}

	return fromMessage(message)
}

func eventMessage(event Event) *servicesv1.NotificationRequested {
	return &servicesv1.NotificationRequested{Id: event.ID, UserId: event.UserID, Title: event.Title, Body: event.Body, CreatedAt: timestamppb.New(event.CreatedAt)}
}

func fromMessage(message *servicesv1.NotificationRequested) (Event, error) {
	if err := validate(message); err != nil {
		return Event{}, err
	}

	return Event{ID: message.Id, UserID: message.UserId, Title: message.Title, Body: message.Body, CreatedAt: message.CreatedAt.AsTime()}, nil
}

func validate(message *servicesv1.NotificationRequested) error {
	if message.Id == "" || len(message.Id) > maxIDBytes || message.UserId == "" || len(message.UserId) > maxIDBytes || message.Title == "" || len(message.Title) > maxTitleBytes || len(message.Body) > maxBodyBytes || message.CreatedAt.CheckValid() != nil || message.CreatedAt.AsTime().IsZero() {
		return errors.New("invalid push event")
	}

	for _, field := range []string{message.Id, message.UserId, message.Title, message.Body} {
		if !utf8.ValidString(field) || strings.ContainsRune(field, 0) {
			return errors.New("invalid push event")
		}
	}

	return nil
}
