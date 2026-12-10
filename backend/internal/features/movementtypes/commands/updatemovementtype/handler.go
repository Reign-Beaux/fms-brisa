package updatemovementtype

import (
	"context"
	"fms/internal/features/movementtypes/commands/createmovementtype"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, value string, m domain.MovementType) (domain.MovementType, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return m, kernel.NotFound("Tipo de movimiento no encontrado")
	}
	m, err = createmovementtype.Validate(m)
	if err != nil {
		return m, err
	}
	old, err := r.Get(ctx, id)
	if err != nil {
		return m, err
	}
	if old.AppliesTo != m.AppliesTo || old.Direction != m.Direction {
		if old.IsCreditCardPayment {
			return m, kernel.Conflict("El tipo de pago a TDC solo permite cambiar el nombre", nil)
		}
		used, err := r.HasMovements(ctx, id)
		if err != nil {
			return m, err
		}
		if used {
			return m, kernel.Conflict("El tipo ya tiene movimientos", nil)
		}
	}
	m.ID = id
	return r.Update(ctx, m)
}
