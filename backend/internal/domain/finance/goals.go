package finance

import (
	"errors"
	"strconv"
	"time"
)

const (
	MaxTargetKopecks = 100_000_000
	monthsPerYear    = 12
)

var ErrInvalidGoalAmount = errors.New("invalid_goal_amount")

func ParseGoalAmount(value string) (int64, error) {
	amount, err := strconv.ParseUint(value, 10, 64)
	if err != nil || amount == 0 || amount > MaxTargetKopecks {
		return 0, ErrInvalidGoalAmount
	}

	return int64(amount), nil
}

func RecommendedMonthly(goal Goal, now time.Time) *string {
	remaining := goal.TargetKopecks - goal.CurrentKopecks
	if remaining == 0 {
		return new("0")
	}

	if goal.Deadline == nil {
		return nil
	}

	deadline := goal.Deadline.In(now.Location())
	if CalendarDate(deadline).Before(CalendarDate(now)) {
		return nil
	}

	months := int64((deadline.Year()-now.Year())*monthsPerYear + int(deadline.Month()-now.Month()) + 1)

	return new(strconv.FormatInt((remaining+months-1)/months, 10))
}
