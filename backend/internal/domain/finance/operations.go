package finance

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxOperationYear = 9999
	mccCodeLength    = 4
)

var ErrInvalidOperation = errors.New("invalid_operation")

func OperationTime(date time.Time) time.Time {
	return date.UTC().Truncate(time.Microsecond)
}

func OperationMonth(date time.Time, location *time.Location) (time.Time, error) {
	month := MonthStart(date, location)
	if date.IsZero() || date.Year() < 1 || date.Year() > maxOperationYear || month.Year() < 1 || month.Year() > maxOperationYear {
		return time.Time{}, ErrInvalidOperation
	}

	return month, nil
}

func OperationAmount(input string) (int64, error) {
	amount, err := strconv.ParseInt(input, 10, 64)
	if err != nil || amount == 0 || amount == math.MinInt64 {
		return 0, ErrInvalidOperation
	}

	return amount, nil
}

func ValidMerchant(merchant string) bool {
	return merchant != "" && utf8.ValidString(merchant) && !strings.ContainsRune(merchant, 0)
}

func IsMCCCode(value string) bool {
	if len(value) != mccCodeLength {
		return false
	}

	for i := range len(value) {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}

	return true
}

func ValidMCC(value string) bool {
	return value == "" || IsMCCCode(value)
}
