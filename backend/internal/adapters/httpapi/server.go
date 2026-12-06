package server

import (
	"context"
	"net/http"
	"smart_budget/internal/adapters/rpc"
	"smart_budget/internal/adapters/swagger"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/app/budget"
	"smart_budget/internal/app/goals"
	"smart_budget/internal/app/importer"
	"smart_budget/internal/app/notifications"
	"smart_budget/internal/gen/smartbudget/services/v1/servicesv1connect"
	"strings"

	"connectrpc.com/connect"

	app "smart_budget/internal/adapters/httpserver"
)

type Server struct {
	Auth              *auth.Service
	Imports           *importer.Service
	Goals             *goals.Service
	Budget            *budget.Service
	NotificationQueue *notifications.Queue
	SecureCookies     bool
	Ready             func(context.Context) error
	Token, PublicKey  string
	Origins           []string
	Subscriptions     SubscriptionClient
	Metrics           *Metrics
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", app.Health("smart_budget"))
	mux.HandleFunc("GET /api/ready", app.Ready(s.Ready))
	if s.Metrics != nil {
		mux.Handle("GET "+metricsPath, s.Metrics.handler)
	}

	mux.HandleFunc("GET /swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	})
	mux.Handle("GET /swagger/", swagger.Handler())
	rpcPath, rpcHandler := servicesv1connect.NewAuthServiceHandler(s, connect.WithInterceptors(rpc.Authenticate(s.Token)), connect.WithReadMaxBytes(rpc.MaxMessageBytes))
	mux.HandleFunc("POST /api/v1/auth/register", s.register)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("POST /api/v1/auth/refresh", s.refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
	mux.HandleFunc("GET /api/v1/auth/me", s.me)
	mux.HandleFunc("POST /api/v1/imports/tbank", s.createTBankImport)
	mux.HandleFunc("GET /api/v1/imports", s.listImports)
	mux.HandleFunc("GET /api/v1/imports/{id}", s.getImport)
	mux.HandleFunc("GET /api/v1/operations", s.listOperations)
	mux.HandleFunc("POST /api/v1/operations", s.createOperation)
	mux.HandleFunc("GET /api/v1/operations/{id}", s.getOperation)
	mux.HandleFunc("PATCH /api/v1/operations/{id}", s.updateOperation)
	mux.HandleFunc("DELETE /api/v1/operations/{id}", s.deleteOperation)
	mux.HandleFunc("GET /api/v1/budgets/{month}", s.getBudget)
	mux.HandleFunc("PUT /api/v1/budgets/{month}", s.saveBudget)
	mux.HandleFunc("POST /api/v1/goals", s.createGoal)
	mux.HandleFunc("GET /api/v1/goals", s.listGoals)
	mux.HandleFunc("PATCH /api/v1/goals/{id}/progress", s.addGoalProgress)
	mux.HandleFunc("DELETE /api/v1/goals/{id}", s.deleteGoal)
	mux.HandleFunc("GET /api/v1/categories", s.listCategories)
	mux.HandleFunc("PATCH /api/v1/operations/{id}/category", s.changeOperationCategory)
	mux.HandleFunc("GET /api/v1/expenses/by-category", s.expensesByCategory)
	mux.HandleFunc("GET /api/v1/push/key", s.publicKey)
	mux.HandleFunc("PUT /api/v1/push/subscription", s.subscribe)
	mux.HandleFunc("DELETE /api/v1/push/subscription", s.unsubscribe)
	mux.HandleFunc("POST /api/v1/notifications/test", s.send)
	mux.HandleFunc("GET /api/v1/notifications", s.list)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if strings.HasPrefix(r.URL.Path, rpcPath) {
			r.Pattern = rpcPath
			rpcHandler.ServeHTTP(w, r)

			return
		}

		if r.Method != "GET" && r.Method != "HEAD" {
			allowed := false

			for _, origin := range s.Origins {
				if r.Header.Get("Origin") == origin {
					allowed = true
				}
			}

			if !allowed || r.Header.Get("X-CSRF-Protection") != "1" {
				writeError(w, http.StatusForbidden, "forbidden_origin")

				return
			}
		}

		mux.ServeHTTP(w, r)
	})

	if s.Metrics == nil {
		return handler
	}

	return s.Metrics.middleware(handler)
}
