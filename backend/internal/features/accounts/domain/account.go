package domain

import (
	"context"
	"github.com/google/uuid"
)

type Account struct {
	ID            uuid.UUID  `json:"id"`
	AccountType   string     `json:"account_type"`
	UserID        *uuid.UUID `json:"user_id"`
	UserName      *string    `json:"user_name"`
	BankID        *uuid.UUID `json:"bank_id"`
	BankName      *string    `json:"bank_name"`
	AccountNumber *string    `json:"account_number"`
	Balance       string     `json:"balance"`
}
type Repository interface {
	ListAccounts(context.Context) ([]Account, error)
	CreateAccount(context.Context, uuid.UUID, uuid.UUID, string) (Account, error)
	UpdateAccount(context.Context, uuid.UUID, uuid.UUID, string) (Account, error)
	DeleteAccount(context.Context, uuid.UUID) error
}
