package rpc

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"time"

	"connectrpc.com/connect"
)

func Authenticate(token string) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if token == "" || subtle.ConstantTimeCompare([]byte(req.Header().Get("Authorization")), []byte(bearer+token)) != 1 {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("invalid service credential"))
			}

			return next(ctx, req)
		}
	}
}

const (
	Timeout          = 3 * time.Second
	MaxMessageBytes  = 8 << 10
	maxPublicIDBytes = 100
	bearer           = "Bearer "
)

func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: Timeout, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
}

func ValidID(id string) bool { return id != "" && len(id) <= maxPublicIDBytes }
