package logs

import (
	"errors"
	"fmt"
	"log/slog"
)

// Error опускает текст ошибки, потому что в нём могут быть SQL или секреты.
func Error(operation string, err error) {
	var pgErr interface{ SQLState() string }

	code := ""
	if errors.As(err, &pgErr) {
		code = pgErr.SQLState()
	}

	slog.Error("operation failed", "operation", operation, "error_type", fmt.Sprintf("%T", err), "sqlstate", code)
}
