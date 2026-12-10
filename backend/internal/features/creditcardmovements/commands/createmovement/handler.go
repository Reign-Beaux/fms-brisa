package createmovement

import (
	"context"
	"fms/internal/features/creditcardmovements/domain"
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
	if b.MovementTypeID == nil {
		return in, domain.Invalid("movement_type_id", "El tipo es obligatorio")
	}
	mt, e := parse(b.MovementTypeID, "movement_type_id")
	if e != nil {
		return in, e
	}
	in.MovementTypeID = *mt
	if in.ServiceID, e = parse(b.ServiceID, "service_id"); e != nil {
		return in, e
	}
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
		return domain.Movement{}, kernel.NotFound("TDC no encontrada")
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
