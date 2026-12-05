package server

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "smart_budget_http_requests_total",
			Help: "Total number of HTTP requests processed.",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "smart_budget_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	authEventsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "smart_budget_auth_events_total",
			Help: "Total authentication business events (register, login).",
		},
		[]string{"action"},
	)

	goalsEventsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "smart_budget_goals_events_total",
			Help: "Total savings goals business events (created, progress_added, deleted).",
		},
		[]string{"action"},
	)

	importsEventsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "smart_budget_imports_events_total",
			Help: "Total T-Bank statement imports by status (success, error).",
		},
		[]string{"status"},
	)

	categoryChangesTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "smart_budget_category_changes_total",
			Help: "Total manual operation category updates by users.",
		},
	)
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)

			return
		}

		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		route := r.Pattern
		if route == "" {
			route = r.URL.Path
		}

		duration := time.Since(start).Seconds()

		httpRequestsTotal.WithLabelValues(r.Method, route, strconv.Itoa(rec.status)).Inc()
		httpRequestDuration.WithLabelValues(r.Method, route).Observe(duration)
	})
}

func metricsHandler() http.Handler {
	return promhttp.Handler()
}
