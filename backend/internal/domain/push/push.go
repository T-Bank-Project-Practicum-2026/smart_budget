package push

import (
	"errors"
	"time"
)

const Topic = "notifications.requested.v2"

var (
	ErrInvalidSubscription  = errors.New("invalid subscription")
	ErrSubscriptionConflict = errors.New("subscription conflict")
	ErrRateLimited          = errors.New("push rate limited")
)

type Event struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
}

type Subscription struct {
	ID        string
	UserID    string
	SessionID string
	ExpiresAt time.Time
	Endpoint  string
	P256dh    string
	Auth      string
}
