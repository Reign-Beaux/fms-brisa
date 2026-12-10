package domain

import (
	"context"
	"github.com/google/uuid"
)

type MovementType struct {
	ID                  uuid.UUID `json:"id"`
	Name                string    `json:"name"`
	AppliesTo           string    `json:"applies_to"`
	Direction           string    `json:"direction"`
	IsCreditCardPayment bool      `json:"is_credit_card_payment"`
}
type Repository interface {
	List(context.Context, string) ([]MovementType, error)
	Get(context.Context, uuid.UUID) (MovementType, error)
	Create(context.Context, MovementType) (MovementType, error)
	Update(context.Context, MovementType) (MovementType, error)
	Delete(context.Context, uuid.UUID) error
	HasMovements(context.Context, uuid.UUID) (bool, error)
}
