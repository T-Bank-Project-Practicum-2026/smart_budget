package rpc

import (
	"context"
	"errors"
	"smart_budget/internal/domain/push"
	servicesv1 "smart_budget/internal/gen/smartbudget/services/v1"
	"smart_budget/internal/gen/smartbudget/services/v1/servicesv1connect"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SubscriptionsClient struct {
	client servicesv1connect.SubscriptionsServiceClient
	token  string
}

func NewSubscriptionsClient(httpClient connect.HTTPClient, url, token string) *SubscriptionsClient {
	return &SubscriptionsClient{client: servicesv1connect.NewSubscriptionsServiceClient(httpClient, url), token: token}
}

func (c *SubscriptionsClient) Upsert(ctx context.Context, sub push.Subscription) error {
	ctx, cancel := context.WithTimeout(ctx, Timeout)

	defer cancel()

	req := connect.NewRequest(&servicesv1.UpsertSubscriptionRequest{
		UserId: sub.UserID, SessionId: sub.SessionID, SessionExpiresAt: timestamppb.New(sub.ExpiresAt),
		Endpoint: sub.Endpoint, P256Dh: sub.P256dh, Auth: sub.Auth,
	})
	req.Header().Set("Authorization", bearer+c.token)
	_, err := c.client.UpsertSubscription(ctx, req)

	return subscriptionError(err)
}

func (c *SubscriptionsClient) Delete(ctx context.Context, sub push.Subscription) error {
	ctx, cancel := context.WithTimeout(ctx, Timeout)

	defer cancel()

	req := connect.NewRequest(&servicesv1.DeleteSubscriptionRequest{UserId: sub.UserID, SessionId: sub.SessionID, Endpoint: sub.Endpoint})
	req.Header().Set("Authorization", bearer+c.token)
	_, err := c.client.DeleteSubscription(ctx, req)

	return subscriptionError(err)
}

func subscriptionError(err error) error {
	switch connect.CodeOf(err) {
	case connect.CodeInvalidArgument:
		return push.ErrInvalidSubscription

	case connect.CodeAlreadyExists:
		return push.ErrSubscriptionConflict

	default:
		return err
	}
}

type AuthClient struct {
	client servicesv1connect.AuthServiceClient
	token  string
}

func NewAuthClient(httpClient connect.HTTPClient, url, token string) *AuthClient {
	return &AuthClient{client: servicesv1connect.NewAuthServiceClient(httpClient, url), token: token}
}

func (c *AuthClient) CheckSession(ctx context.Context, userID, sessionID string) (bool, error) {
	if sessionID == "" || c.token == "" {
		return false, errors.New("session check is not configured")
	}

	ctx, cancel := context.WithTimeout(ctx, Timeout)

	defer cancel()

	req := connect.NewRequest(&servicesv1.CheckSessionRequest{UserId: userID, SessionId: sessionID})
	req.Header().Set("Authorization", bearer+c.token)
	response, err := c.client.CheckSession(ctx, req)
	if err != nil {
		return false, err
	}

	return response.Msg.Active, nil
}
