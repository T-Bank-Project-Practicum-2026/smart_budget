package server

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const metricsPath = "/metrics"

type Metrics struct {
	handler              http.Handler
	httpRequestsTotal    *prometheus.CounterVec
	httpRequestDuration  *prometheus.HistogramVec
	authEventsTotal      *prometheus.CounterVec
	goalsEventsTotal     *prometheus.CounterVec
	importsEventsTotal   *prometheus.CounterVec
	categoryChangesTotal prometheus.Counter
}

func NewMetrics() *Metrics {
	registry := prometheus.NewRegistry()
	registry.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	factory := promauto.With(registry)

	return &Metrics{
		handler: promhttp.HandlerFor(registry, promhttp.HandlerOpts{}),
		httpRequestsTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smart_budget_http_requests_total",
				Help: "Total number of HTTP requests processed.",
			},
			[]string{"method", "path", "status"},
		),

		httpRequestDuration: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "smart_budget_http_request_duration_seconds",
				Help:    "HTTP request duration in seconds.",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path"},
		),

		authEventsTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smart_budget_auth_events_total",
				Help: "Total authentication business events (register, login).",
			},
			[]string{"action"},
		),

		goalsEventsTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smart_budget_goals_events_total",
				Help: "Total savings goals business events (created, progress_added, deleted).",
			},
			[]string{"action"},
		),

		importsEventsTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smart_budget_imports_events_total",
				Help: "Total T-Bank statement imports by status (success, error).",
			},
			[]string{"status"},
		),

		categoryChangesTotal: factory.NewCounter(
			prometheus.CounterOpts{
				Name: "smart_budget_category_changes_total",
				Help: "Total manual operation category updates by users.",
			},
		),
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (m *Metrics) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == metricsPath {
			next.ServeHTTP(w, r)

			return
		}

		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}

		duration := time.Since(start).Seconds()

		m.httpRequestsTotal.WithLabelValues(r.Method, route, strconv.Itoa(rec.status)).Inc()
		m.httpRequestDuration.WithLabelValues(r.Method, route).Observe(duration)
	})
}

func (m *Metrics) authEvent(action string) {
	if m != nil {
		m.authEventsTotal.WithLabelValues(action).Inc()
	}
}

func (m *Metrics) goalEvent(action string) {
	if m != nil {
		m.goalsEventsTotal.WithLabelValues(action).Inc()
	}
}

func (m *Metrics) importEvent(status string) {
	if m != nil {
		m.importsEventsTotal.WithLabelValues(status).Inc()
	}
}

func (m *Metrics) categoryChanged() {
	if m != nil {
		m.categoryChangesTotal.Inc()
	}
}
