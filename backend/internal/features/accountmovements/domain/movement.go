package domain

import (
	"context"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"strings"
	"time"
)

type Movement struct {
	ID               uuid.UUID  `json:"id"`
	AccountID        uuid.UUID  `json:"account_id"`
	Amount           string     `json:"amount"`
	OccurredAt       string     `json:"occurred_at"`
	MovementTypeID   *uuid.UUID `json:"movement_type_id"`
	MovementTypeName *string    `json:"movement_type_name"`
	ServiceID        *uuid.UUID `json:"service_id"`
	ServiceName      *string    `json:"service_name"`
	Description      *string    `json:"description"`
	CreditCardID     *uuid.UUID `json:"credit_card_id"`
	CreditCardName   *string    `json:"credit_card_name"`
	CreatedBy        uuid.UUID  `json:"created_by"`
	CreatedByName    string     `json:"created_by_name"`
}
type Input struct {
	Amount                                  string
	OccurredAt                              time.Time
	MovementTypeID, ServiceID, CreditCardID *uuid.UUID
	Description                             *string
	CreditCardError, ServiceError           error
}
type MovementType struct {
	AppliesTo, Direction string
	IsCreditCardPayment  bool
}
type Repository interface {
	ListMovements(context.Context, uuid.UUID, time.Time, time.Time) ([]Movement, string, error)
	CreateMovement(context.Context, uuid.UUID, uuid.UUID, Input) (Movement, error)
	UpdateMovement(context.Context, uuid.UUID, Input) (Movement, error)
	DeleteMovement(context.Context, uuid.UUID) error
}

func Invalid(field, msg string) error { return kernel.Invalid(msg, map[string]any{"field": field}) }
func CheckRules(accountType string, mt *MovementType, in Input) error {
	if accountType == "cash" {
		if in.MovementTypeID != nil {
			return Invalid("movement_type_id", "La Caja física no lleva tipo")
		}
		if in.CreditCardError != nil {
			return in.CreditCardError
		}
		if in.CreditCardID != nil {
			return Invalid("credit_card_id", "La Caja física no lleva TDC")
		}
		if in.ServiceError != nil {
			return in.ServiceError
		}
		if in.ServiceID != nil {
			return Invalid("service_id", "La Caja física no lleva servicio")
		}
		if in.Description == nil || strings.TrimSpace(*in.Description) == "" {
			return Invalid("description", "La descripción es obligatoria")
		}
		return nil
	}
	if mt == nil {
		return Invalid("movement_type_id", "El tipo es obligatorio")
	}
	if mt.AppliesTo != "account" {
		return Invalid("movement_type_id", "El tipo no aplica a cuentas")
	}
	if mt.Direction == "income" && strings.HasPrefix(in.Amount, "-") {
		return Invalid("amount", "Un ingreso debe tener monto positivo")
	}
	if mt.Direction == "expense" && !strings.HasPrefix(in.Amount, "-") {
		return Invalid("amount", "Un egreso debe tener monto negativo")
	}
	if in.CreditCardError != nil {
		return in.CreditCardError
	}
	if mt.IsCreditCardPayment && in.CreditCardID == nil {
		return Invalid("credit_card_id", "La TDC es obligatoria para un pago a TDC")
	}
	if !mt.IsCreditCardPayment && in.CreditCardID != nil {
		return Invalid("credit_card_id", "La TDC solo se permite en pagos a TDC")
	}
	if in.ServiceError != nil {
		return in.ServiceError
	}
	return nil
}
