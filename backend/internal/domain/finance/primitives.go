package finance

import "time"

const (
	KopecksPerRuble         = 100
	CurrencyRUB             = "RUB"
	MonthLayout             = "2006-01"
	minIdempotencyKeyLength = 16
	maxIdempotencyKeyLength = 100
)

func MonthStart(value time.Time, location *time.Location) time.Time {
	local := value.In(location)

	return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func CalendarDate(value time.Time) time.Time {
	year, month, day := value.Date()

	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func ValidIdempotencyKey(key string) bool {
	return len(key) >= minIdempotencyKeyLength && len(key) <= maxIdempotencyKeyLength
}
