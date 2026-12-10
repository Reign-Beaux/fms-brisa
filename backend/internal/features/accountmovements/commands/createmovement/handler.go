package createmovement

import (
	"context"
	"fms/internal/features/accountmovements/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"regexp"
	"strings"
	"time"
)

type Body struct {
	Amount         string  `json:"amount"`
	OccurredAt     string  `json:"occurred_at"`
	MovementTypeID *string `json:"movement_type_id"`
	CreditCardID   *string `json:"credit_card_id"`
	ServiceID      *string `json:"service_id"`
	Description    *string `json:"description"`
}

var amountPattern = regexp.MustCompile(`^-?\d{1,12}(\.\d{1,2})?$`)

func Validate(b Body) (domain.Input, error) {
	var in domain.Input
	if !amountPattern.MatchString(b.Amount) || strings.Trim(b.Amount, "-0.") == "" {
		return in, domain.Invalid("amount", "El monto debe ser válido y distinto de 0")
	}
	in.Amount = b.Amount
	d, e := time.Parse("2006-01-02", b.OccurredAt)
	if e != nil || d.Format("2006-01-02") != b.OccurredAt {
		return in, domain.Invalid("occurred_at", "La fecha es inválida")
	}
	in.OccurredAt = d
	parse := func(s *string, field string) (*uuid.UUID, error) {
		if s == nil {
			return nil, nil
		}
		id, e := uuid.Parse(*s)
		if e != nil {
			return nil, domain.Invalid(field, "Identificador inválido")
		}
		return &id, nil
	}
	if in.MovementTypeID, e = parse(b.MovementTypeID, "movement_type_id"); e != nil {
		return in, e
	}
	in.CreditCardID, in.CreditCardError = parse(b.CreditCardID, "credit_card_id")
	in.ServiceID, in.ServiceError = parse(b.ServiceID, "service_id")
	if b.Description != nil {
		v := strings.TrimSpace(*b.Description)
		if v != "" {
			in.Description = &v
		}
	}
	return in, nil
}
func Handle(ctx context.Context, r domain.Repository, id string, b Body) (domain.Movement, error) {
	account, e := uuid.Parse(id)
	if e != nil {
		return domain.Movement{}, kernel.NotFound("Cuenta no encontrada")
	}
	actor, ok := kernel.ActorFrom(ctx)
	if !ok {
		return domain.Movement{}, kernel.Unauthorized("Selecciona un usuario")
	}
	in, e := Validate(b)
	if e != nil {
		return domain.Movement{}, e
	}
	return r.CreateMovement(ctx, account, actor.UserID, in)
}
