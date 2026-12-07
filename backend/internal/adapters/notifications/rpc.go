package notifications

import (
	"context"
	"errors"
	app "smart_budget/internal/adapters/httpserver"
	"smart_budget/internal/adapters/rpc"
	delivery "smart_budget/internal/app/notifications"
	"smart_budget/internal/domain/push"
	servicesv1 "smart_budget/internal/gen/smartbudget/services/v1"
	"time"

	"github.com/google/uuid"

	"connectrpc.com/connect"
)

type subscriptionHandler struct{ svc *delivery.Service }

func (s subscriptionHandler) UpsertSubscription(ctx context.Context, req *connect.Request[servicesv1.UpsertSubscriptionRequest]) (*connect.Response[servicesv1.UpsertSubscriptionResponse], error) {
	m := req.Msg
	sub := push.Subscription{ID: uuid.NewString(), UserID: m.UserId, SessionID: m.SessionId, ExpiresAt: m.SessionExpiresAt.AsTime(), Endpoint: m.Endpoint, P256dh: m.P256Dh, Auth: m.Auth}
	if !rpc.ValidID(m.UserId) || !rpc.ValidID(m.SessionId) || m.SessionExpiresAt.CheckValid() != nil || !m.SessionExpiresAt.AsTime().After(time.Now()) || push.ValidateSubscription(sub) != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid subscription"))
	}

	if err := s.svc.Upsert(ctx, sub); err != nil {
		if errors.Is(err, push.ErrSubscriptionConflict) {
			return nil, connect.NewError(connect.CodeAlreadyExists, err)
		}

		app.LogError("subscriptions.upsert", err)

		return nil, connect.NewError(connect.CodeUnavailable, errors.New("subscription unavailable"))
	}

	return connect.NewResponse(&servicesv1.UpsertSubscriptionResponse{}), nil
}

func (s subscriptionHandler) DeleteSubscription(ctx context.Context, req *connect.Request[servicesv1.DeleteSubscriptionRequest]) (*connect.Response[servicesv1.DeleteSubscriptionResponse], error) {
	m := req.Msg
	if !rpc.ValidID(m.UserId) || !rpc.ValidID(m.SessionId) || m.Endpoint == "" || len(m.Endpoint) > push.MaxEndpointBytes {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid subscription"))
	}

	if err := s.svc.Delete(ctx, push.Subscription{UserID: m.UserId, Endpoint: m.Endpoint, SessionID: m.SessionId}); err != nil {
		app.LogError("subscriptions.delete", err)

		return nil, connect.NewError(connect.CodeUnavailable, errors.New("subscription unavailable"))
	}

	return connect.NewResponse(&servicesv1.DeleteSubscriptionResponse{}), nil
}
