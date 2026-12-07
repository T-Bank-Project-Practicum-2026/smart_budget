package runtime

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReadyChecksDependenciesAndRecovers(t *testing.T) {
	offline := errors.New("offline")

	var (
		databaseErr, brokerErr error
		deadline               time.Time
	)

	ready := Ready(func(ctx context.Context) error {
		deadline, _ = ctx.Deadline()

		return databaseErr
	}, func(ctx context.Context) error {
		if got, ok := ctx.Deadline(); !ok || got != deadline {
			t.Fatalf("broker check deadline = %v, want shared deadline %v", got, deadline)
		}

		return brokerErr
	})
	live := Health("notifications")

	check := func(handler http.HandlerFunc, expected int) {
		t.Helper()

		w := httptest.NewRecorder()
		handler(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
		if w.Code != expected {
			t.Fatalf("status = %d, want %d: %s", w.Code, expected, w.Body.String())
		}
	}

	check(ready, http.StatusOK)
	brokerErr = offline

	check(ready, http.StatusServiceUnavailable)
	check(live, http.StatusOK)
	brokerErr = nil
	databaseErr = offline

	check(ready, http.StatusServiceUnavailable)
	check(live, http.StatusOK)
	databaseErr = nil

	check(ready, http.StatusOK)
}
