package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsUseRoutePatterns(t *testing.T) {
	metrics := NewMetrics()
	handler := (&Server{Metrics: metrics}).Handler()

	request := func(path string, want int) string {
		t.Helper()

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if response.Code != want {
			t.Fatalf("GET %s: status %d, want %d", path, response.Code, want)
		}

		return response.Body.String()
	}

	request("/api/health", http.StatusOK)
	request("/unknown-path", http.StatusNotFound)

	scrape := request(metricsPath, http.StatusOK)

	for _, series := range []string{
		`smart_budget_http_requests_total{method="GET",path="GET /api/health",status="200"} 1`,
		`smart_budget_http_requests_total{method="GET",path="unmatched",status="404"} 1`,
		"go_goroutines ",
	} {
		if !strings.Contains(scrape, series) {
			t.Errorf("missing metric %s", series)
		}
	}
}
