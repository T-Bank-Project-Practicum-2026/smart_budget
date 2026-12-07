package finance

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
)

const (
	BudgetFixed   = "fixed"
	BudgetPercent = "percent"
	fullShare     = 10_000
)

var ErrInvalidPlan = errors.New("invalid_budget")

type LimitInput struct {
	CategoryID   string  `json:"categoryId" example:"groceries"`
	LimitKopecks *string `json:"limitKopecks,omitempty" validate:"optional" example:"10000"`
	ShareBps     *int32  `json:"shareBps,omitempty" validate:"optional" minimum:"0" maximum:"10000"`
}

type BudgetAllocation struct {
	CategoryID   string
	LimitKopecks int64
	ShareBps     *int32
	remainder    int64
}

func AllocateBudget(rawIncome, mode string, items []LimitInput) (int64, []BudgetAllocation, error) {
	income, err := ParseKopecks(rawIncome)
	if err != nil || items == nil || (mode != BudgetFixed && mode != BudgetPercent) {
		return 0, nil, ErrInvalidPlan
	}

	seen := make(map[string]bool, len(items))
	limits := make([]BudgetAllocation, 0, len(items))
	remainingIncome := income
	remainingShare := int64(fullShare)

	for _, item := range items {
		if item.CategoryID == "" || seen[item.CategoryID] {
			return 0, nil, ErrInvalidPlan
		}

		seen[item.CategoryID] = true
		entry := BudgetAllocation{CategoryID: item.CategoryID}
		if mode == BudgetFixed {
			if item.LimitKopecks == nil || item.ShareBps != nil {
				return 0, nil, ErrInvalidPlan
			}

			amount, err := ParseKopecks(*item.LimitKopecks)
			if err != nil || amount > remainingIncome {
				return 0, nil, ErrInvalidPlan
			}

			entry.LimitKopecks = amount
			remainingIncome -= amount
		} else {
			if item.ShareBps == nil || item.LimitKopecks != nil || *item.ShareBps < 0 || int64(*item.ShareBps) > remainingShare {
				return 0, nil, ErrInvalidPlan
			}

			share := int64(*item.ShareBps)
			// Разложение дохода на частное и остаток исключает переполнение.
			fraction := (income % fullShare) * share
			entry.LimitKopecks = (income/fullShare)*share + fraction/fullShare
			entry.remainder = fraction % fullShare
			entry.ShareBps = item.ShareBps
			remainingShare -= share
			remainingIncome -= entry.LimitKopecks
		}

		limits = append(limits, entry)
	}

	if mode == BudgetPercent {
		if remainingShare != 0 {
			return 0, nil, ErrInvalidPlan
		}

		slices.SortFunc(limits, func(a, b BudgetAllocation) int {
			if order := cmp.Compare(b.remainder, a.remainder); order != 0 {
				return order
			}

			return cmp.Compare(a.CategoryID, b.CategoryID)
		})

		for i := range int(remainingIncome) {
			limits[i].LimitKopecks++
		}
	}

	return income, limits, nil
}

func ParseKopecks(raw string) (int64, error) {
	value, err := strconv.ParseUint(raw, 10, 63)
	if err != nil {
		return 0, ErrInvalidPlan
	}

	return int64(value), nil
}
