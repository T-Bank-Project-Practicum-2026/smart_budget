package notifications

import (
	"context"
	"net/http"
	app "smart_budget/internal/adapters/httpserver"
	"smart_budget/internal/adapters/rpc"
	delivery "smart_budget/internal/app/notifications"
	"smart_budget/internal/gen/smartbudget/services/v1/servicesv1connect"

	"connectrpc.com/connect"
)

func Handler(svc *delivery.Service, token string, checks ...func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", app.Health("notifications"))
	mux.HandleFunc("GET /api/ready", app.Ready(checks...))
	mux.Handle(servicesv1connect.NewSubscriptionsServiceHandler(subscriptionHandler{svc}, connect.WithInterceptors(rpc.Authenticate(token)), connect.WithReadMaxBytes(rpc.MaxMessageBytes)))

	return mux
}
