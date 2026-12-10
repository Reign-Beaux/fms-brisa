package domain

import (
	"context"
	"github.com/google/uuid"
	"time"
)

type BalanceCheck struct {
	ID            uuid.UUID `json:"id"`
	AccountID     uuid.UUID `json:"account_id"`
	Amount        string    `json:"amount"`
	CheckedAt     time.Time `json:"checked_at"`
	CreatedBy     uuid.UUID `json:"created_by"`
	CreatedByName string    `json:"created_by_name"`
}
type Item struct {
	AccountID         uuid.UUID  `json:"account_id"`
	AccountType       string     `json:"account_type"`
	BankName          *string    `json:"bank_name"`
	AccountNumber     *string    `json:"account_number"`
	UserName          *string    `json:"user_name"`
	CalculatedBalance string     `json:"calculated_balance"`
	RealBalance       *string    `json:"real_balance"`
	CheckedAt         *time.Time `json:"checked_at"`
	CheckedByName     *string    `json:"checked_by_name"`
	Difference        *string    `json:"difference"`
}
type Reconciliation struct {
	Items           []Item `json:"items"`
	CalculatedTotal string `json:"calculated_total"`
	RealTotal       string `json:"real_total"`
	DifferenceTotal string `json:"difference_total"`
}
type Repository interface {
	CreateBalanceCheck(context.Context, uuid.UUID, uuid.UUID, string) (BalanceCheck, error)
	GetReconciliation(context.Context) (Reconciliation, error)
}
