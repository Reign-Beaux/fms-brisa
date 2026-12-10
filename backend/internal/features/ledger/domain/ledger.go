package domain

import (
	"context"
	"github.com/google/uuid"
	"time"
)

type Movement struct {
	ID               uuid.UUID `json:"id"`
	AccountID        uuid.UUID `json:"account_id"`
	AccountType      string    `json:"account_type"`
	BankName         *string   `json:"bank_name"`
	AccountNumber    *string   `json:"account_number"`
	AccountUserName  *string   `json:"account_user_name"`
	Amount           string    `json:"amount"`
	MovementTypeName *string   `json:"movement_type_name"`
	ServiceName      *string   `json:"service_name"`
	Description      *string   `json:"description"`
	CreditCardName   *string   `json:"credit_card_name"`
	CreatedByName    string    `json:"created_by_name"`
}
type Day struct {
	Date         string     `json:"date"`
	Movements    []Movement `json:"movements"`
	IncomeTotal  string     `json:"income_total"`
	ExpenseTotal string     `json:"expense_total"`
}
type CreditCard struct {
	CreditCardID uuid.UUID `json:"credit_card_id"`
	Name         string    `json:"name"`
	BankName     string    `json:"bank_name"`
	UserName     string    `json:"user_name"`
	ChargesTotal string    `json:"charges_total"`
}
type Ledger struct {
	Month        string       `json:"month"`
	Days         []Day        `json:"days"`
	IncomeTotal  string       `json:"income_total"`
	ExpenseTotal string       `json:"expense_total"`
	NetTotal     string       `json:"net_total"`
	CreditCards  []CreditCard `json:"credit_cards"`
}
type Repository interface {
	GetLedger(context.Context, time.Time, time.Time) (Ledger, error)
}
