package server

import (
	"encoding/json"
	"smart_budget/internal/adapters/pushwire"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/app/budget"
	"smart_budget/internal/app/goals"
	"smart_budget/internal/app/importer"
	"time"
)

type SuccessResponse struct {
	Success bool `json:"success" example:"true"`
	Data    any  `json:"data"`
}

type ErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Error   string `json:"error" example:"invalid_request"`
}

type UserResponse struct {
	Success bool      `json:"success" example:"true"`
	Data    auth.User `json:"data"`
}

type ImportResponse struct {
	Success bool            `json:"success" example:"true"`
	Data    importer.Import `json:"data"`
}

type ImportsResponse struct {
	Success bool              `json:"success" example:"true"`
	Data    []importer.Import `json:"data"`
}

type OperationsResponse struct {
	Success    bool                 `json:"success" example:"true"`
	Data       []importer.Operation `json:"data"`
	NextCursor *string              `json:"nextCursor" extensions:"x-nullable"`
}

type CategoriesResponse struct {
	Success bool                `json:"success" example:"true"`
	Data    []importer.Category `json:"data"`
}

type OperationResponse struct {
	Success bool               `json:"success" example:"true"`
	Data    importer.Operation `json:"data"`
}

type OperationCategoryInput struct {
	CategoryID json.RawMessage `json:"categoryId" swaggertype:"string" extensions:"x-nullable" example:"groceries"`
}

type MonthlyExpensesResponse struct {
	Success bool                     `json:"success" example:"true"`
	Data    importer.MonthlyExpenses `json:"data"`
}

type PublicKeySuccessResponse struct {
	Success bool              `json:"success" example:"true"`
	Data    PublicKeyResponse `json:"data"`
}

type QueuedSuccessResponse struct {
	Success bool           `json:"success" example:"true"`
	Data    QueuedResponse `json:"data"`
}

type NotificationsResponse struct {
	Success bool         `json:"success" example:"true"`
	Data    []push.Event `json:"data"`
}

type PublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}

type QueuedResponse struct {
	ID     string `json:"id"`
	Status string `json:"status" enums:"queued"`
}

type SubscriptionInput struct {
	Endpoint string `json:"endpoint" format:"uri" maxLength:"4096"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

type UnsubscribeInput struct {
	Endpoint string `json:"endpoint" format:"uri"`
}

type GoalResponse struct {
	Success bool       `json:"success" example:"true"`
	Data    goals.Goal `json:"data"`
}

type GoalsResponse struct {
	Success bool         `json:"success" example:"true"`
	Data    []goals.Goal `json:"data"`
}

type BudgetResponse struct {
	Success bool           `json:"success" example:"true"`
	Data    budget.Summary `json:"data"`
}

type OperationPatchInput struct {
	OccurredAt *time.Time      `json:"occurredAt,omitempty" validate:"optional" format:"date-time"`
	Amount     *string         `json:"amount,omitempty" validate:"optional" example:"-12500"`
	Merchant   *string         `json:"merchant,omitempty" validate:"optional"`
	MCC        *string         `json:"mcc,omitempty" validate:"optional"`
	CategoryID json.RawMessage `json:"categoryId,omitempty" validate:"optional" swaggertype:"string" extensions:"x-nullable"`
	Ignored    *bool           `json:"ignored,omitempty" validate:"optional"`
}
