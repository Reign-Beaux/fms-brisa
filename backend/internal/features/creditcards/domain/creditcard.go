package domain

import (
	"context"
	"github.com/google/uuid"
)

type CreditCard struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	UserName string    `json:"user_name"`
	BankID   uuid.UUID `json:"bank_id"`
	BankName string    `json:"bank_name"`
	Name     string    `json:"name"`
}
type Repository interface {
	ListCreditCards(context.Context) ([]CreditCard, error)
	CreateCreditCard(context.Context, uuid.UUID, uuid.UUID, string) (CreditCard, error)
	UpdateCreditCard(context.Context, uuid.UUID, uuid.UUID, string) (CreditCard, error)
	DeleteCreditCard(context.Context, uuid.UUID) error
}
