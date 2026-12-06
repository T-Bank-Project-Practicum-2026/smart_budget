package budget

import (
	"errors"
	domain "smart_budget/internal/domain/finance"
)

var (
	ErrInvalidPlan     = domain.ErrInvalidPlan
	ErrUnknownCategory = errors.New("unknown_category")
	ErrExpenseOverflow = errors.New("expense_overflow")
)

type Input struct {
	PlannedIncomeKopecks string       `json:"plannedIncomeKopecks" example:"100000"`
	Mode                 string       `json:"mode" enums:"fixed,percent"`
	Limits               []LimitInput `json:"limits"`
}

type LimitInput = domain.LimitInput

type Plan struct {
	PlannedIncomeKopecks string  `json:"plannedIncomeKopecks"`
	Mode                 string  `json:"mode" enums:"fixed,percent"`
	Limits               []Limit `json:"limits"`
}

type Limit struct {
	CategoryID   string `json:"categoryId"`
	LimitKopecks string `json:"limitKopecks"`
	ShareBps     *int32 `json:"shareBps,omitempty" validate:"optional"`
}
