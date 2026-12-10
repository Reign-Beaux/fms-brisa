package domain

import (
	"context"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"strings"
	"time"
)

type Movement struct {
	ID                uuid.UUID  `json:"id"`
	CreditCardID      uuid.UUID  `json:"credit_card_id"`
	Amount            string     `json:"amount"`
	OccurredAt        string     `json:"occurred_at"`
	MovementTypeID    uuid.UUID  `json:"movement_type_id"`
	MovementTypeName  string     `json:"movement_type_name"`
	ServiceID         *uuid.UUID `json:"service_id"`
	ServiceName       *string    `json:"service_name"`
	Description       *string    `json:"description"`
	CreatedBy         uuid.UUID  `json:"created_by"`
	CreatedByName     string     `json:"created_by_name"`
	AccountMovementID *uuid.UUID `json:"account_movement_id"`
}
type Input struct {
	Amount         string
	OccurredAt     time.Time
	MovementTypeID uuid.UUID
	ServiceID      *uuid.UUID
	Description    *string
}
type MovementType struct{ AppliesTo, Direction string }
type Repository interface {
	ListMovements(context.Context, uuid.UUID, time.Time, time.Time) ([]Movement, string, string, error)
	CreateMovement(context.Context, uuid.UUID, uuid.UUID, Input) (Movement, error)
	UpdateMovement(context.Context, uuid.UUID, Input) (Movement, error)
	DeleteMovement(context.Context, uuid.UUID) error
}

func Invalid(field, msg string) error { return kernel.Invalid(msg, map[string]any{"field": field}) }
func CheckRules(mt MovementType, in Input) error {
	if mt.AppliesTo != "credit_card" {
		return Invalid("movement_type_id", "El tipo no aplica a TDC")
	}
	if mt.Direction == "income" && strings.HasPrefix(in.Amount, "-") {
		return Invalid("amount", "Un pago debe tener monto positivo")
	}
	if mt.Direction == "expense" && !strings.HasPrefix(in.Amount, "-") {
		return Invalid("amount", "Un cargo debe tener monto negativo")
	}
	return nil
}
