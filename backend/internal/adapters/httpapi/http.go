package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	app "smart_budget/internal/adapters/httpserver"
	"smart_budget/internal/adapters/tbankcsv"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/app/budget"
	"smart_budget/internal/app/goals"
	"smart_budget/internal/app/importer"
	"strconv"
	"time"
)

var errInvalidRequest = errors.New("invalid_request")

const maxJSONBytes = 4 << 10

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return errInvalidRequest
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errInvalidRequest
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeSuccess(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, SuccessResponse{Success: true, Data: data})
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, ErrorResponse{Success: false, Error: code})
}

func respondError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errInvalidRequest):
		writeError(w, http.StatusBadRequest, "invalid_request")

	case errors.Is(err, auth.ErrInvalidEmail):
		writeError(w, http.StatusBadRequest, "invalid_email")

	case errors.Is(err, auth.ErrInvalidPassword):
		writeError(w, http.StatusBadRequest, "invalid_password")

	case errors.Is(err, auth.ErrInvalidTimezone):
		writeError(w, http.StatusBadRequest, "invalid_timezone")

	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials")

	case errors.Is(err, auth.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "authentication_required")

	case errors.Is(err, auth.ErrAccountExists):
		writeError(w, http.StatusConflict, "account_exists")

	case errors.Is(err, auth.ErrAccountChanged):
		writeError(w, http.StatusConflict, "account_changed")

	case errors.Is(err, auth.ErrTooManyAttempts):
		w.Header().Set("Retry-After", strconv.Itoa(int(auth.AttemptWindow/time.Second)))
		writeError(w, http.StatusTooManyRequests, "too_many_attempts")

	case errors.Is(err, budget.ErrInvalidPlan):
		writeError(w, http.StatusBadRequest, "invalid_budget")

	case errors.Is(err, importer.ErrInvalidOperation):
		writeError(w, http.StatusBadRequest, "invalid_operation")

	case errors.Is(err, importer.ErrOperationNotFound):
		writeError(w, http.StatusNotFound, "operation_not_found")

	case errors.Is(err, importer.ErrUnknownCategory), errors.Is(err, budget.ErrUnknownCategory):
		writeError(w, http.StatusBadRequest, "unknown_category")

	case errors.Is(err, importer.ErrInvalidCursor):
		writeError(w, http.StatusBadRequest, "invalid_cursor")

	case errors.Is(err, importer.ErrExpenseOverflow), errors.Is(err, budget.ErrExpenseOverflow):
		writeError(w, http.StatusUnprocessableEntity, "expense_overflow")

	case errors.Is(err, importer.ErrFileTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "file_too_large")

	case errors.Is(err, importer.ErrInvalidIdempotencyKey), errors.Is(err, goals.ErrInvalidContributionKey):
		writeError(w, http.StatusBadRequest, "invalid_idempotency_key")

	case errors.Is(err, importer.ErrImportNotFound):
		writeError(w, http.StatusNotFound, "import_not_found")

	case errors.Is(err, importer.ErrImportInProgress):
		writeError(w, http.StatusConflict, "import_in_progress")

	case errors.Is(err, tbankcsv.ErrEmptyFile):
		writeError(w, http.StatusBadRequest, "empty_file")

	case errors.Is(err, tbankcsv.ErrInvalidHeader), errors.Is(err, tbankcsv.ErrInvalidCSV):
		writeError(w, http.StatusBadRequest, "invalid_tbank_csv")

	case errors.Is(err, goals.ErrInvalidGoalName):
		writeError(w, http.StatusBadRequest, "invalid_goal_name")

	case errors.Is(err, goals.ErrInvalidGoalAmount):
		writeError(w, http.StatusBadRequest, "invalid_goal_amount")

	case errors.Is(err, goals.ErrDeadlineInPast):
		writeError(w, http.StatusBadRequest, "deadline_in_past")

	case errors.Is(err, goals.ErrMaxGoalsReached):
		writeError(w, http.StatusBadRequest, "max_goals_reached")

	case errors.Is(err, goals.ErrGoalLimitExceeded):
		writeError(w, http.StatusBadRequest, "goal_limit_exceeded")

	case errors.Is(err, goals.ErrContributionConflict), errors.Is(err, importer.ErrCreateConflict):
		writeError(w, http.StatusConflict, "idempotency_conflict")

	case errors.Is(err, goals.ErrGoalNotFound):
		writeError(w, http.StatusNotFound, "goal_not_found")

	default:
		app.LogError("api.request", err)
		writeError(w, http.StatusServiceUnavailable, "service_unavailable")
	}
}
